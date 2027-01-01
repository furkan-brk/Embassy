// Dungeon Master on the node: the platform's full-screen conversation, answered
// by the node's own model. The team is made of roles, not store agents. Plan
// only talks; Work runs the plan one step at a time, and a change on the node
// happens only after the user approves it.
import 'dart:async';

import 'package:agent_tale_core/agent_tale_core.dart';
import 'package:agent_tale_core/dungeon_master/dungeon_master_parts.dart';
import 'package:agent_tale_core/dungeon_master/guild_session_exporter.dart';
import 'package:agent_tale_core/dungeon_master/guild_session_model.dart';
import 'package:agent_tale_core/dungeon_master/guild_suggestion_model.dart';
import 'package:agent_tale_forge/agent_tale_forge.dart';
import 'package:flutter/material.dart';
import 'package:flutter/services.dart';

import '../../../../model/node/node_models.dart';
import '../../../../service/node/node_api.dart';
import '../../../../service/node/node_api_dungeon_master.dart';
import '../../../../service/node/node_session.dart';
import '../../../widget/node/common/embassy_error_note.dart';
import '../../../widget/node/common/node_feedback.dart';
import '../../../widget/node/common/node_names.dart';
import '../../../widget/node/dungeon_master/node_activity.dart';
import '../../../widget/node/dungeon_master/node_chat_actions.dart';
import '../../../widget/node/dungeon_master/node_chat_editor.dart';
import '../../../widget/node/dungeon_master/node_guild_dialogs.dart';
import '../../../widget/node/dungeon_master/node_work_message.dart';
import '../../../widget/node/shell/node_scope.dart';

/// Longest message the node accepts.
const _messageMax = 2000;

/// The composer's target for "every member".
const _wholeTeam = 0;

/// A node's members are roles, so each type has one fixed character.
Widget _portrait(
  BuildContext context, {
  required int agentId,
  required String type,
  required Size size,
  required GmPortraitCrop crop,
  required Widget fallback,
}) =>
    ForgeRolePortrait(
      type: type,
      size: size,
      bust: crop == GmPortraitCrop.bust,
      fallback: fallback,
    );

class NodeDungeonMasterScreen extends StatefulWidget {
  const NodeDungeonMasterScreen({super.key});
  @override
  State<NodeDungeonMasterScreen> createState() =>
      _NodeDungeonMasterScreenState();
}

class _NodeDungeonMasterScreenState extends State<NodeDungeonMasterScreen> {
  final _input = TextEditingController();
  final _focus = FocusNode();
  final _scroll = ScrollController();

  (NodeSession, String?)? _owner;
  List<GuildSessionListItem> _sessions = const [];
  List<DungeonMasterProject> _projects = const [];
  bool _hasModel = true;
  bool _loaded = false;
  bool _collapsed = false;
  GmWorkspaceMode _mode = GmWorkspaceMode.plan;
  int? _projectId;

  GuildSessionDetail? _open;
  GuildClarification? _clarify;
  int? _target;
  NodeError? _error;

  /// Bumped whenever another conversation comes on screen, so a late answer
  /// never lands in the wrong one.
  int _view = 0;

  /// The message being answered and the view it was sent from. The node
  /// answers one turn per wallet at a time.
  ({String text, int view})? _pending;

  /// The run in progress; completing it drops the step being worked on.
  Completer<void>? _run;
  NodeError? _workError;

  /// What the turn or step being answered did so far, by event id.
  final _live = <int, GuildActivityEvent>{};

  /// A change is being applied or its decision stored.
  bool _deciding = false;

  /// Edited fields, and the answer of changes the node already made but whose
  /// decision is not stored yet, so a retry never applies one twice.
  final _edits = <(int, int), Map<String, dynamic>>{};
  final _applied = <(int, int), String>{};

  bool get _busy => _pending != null || _run != null || _deciding;
  NodeSession get _session => _owner!.$1;
  List<SuggestedMember> get _team => _open?.suggestion?.team ?? const [];
  DungeonMasterProject? get _project {
    final id = _open != null ? _open!.projectId : _projectId;
    return _projects.where((p) => p.id == id).firstOrNull;
  }

  @override
  void didChangeDependencies() {
    super.didChangeDependencies();
    final session = NodeScope.of(context).session;
    final owner = (session, session.address);
    if (_owner == owner) return;
    _owner = owner;
    _sessions = const [];
    _projects = const [];
    _projectId = null;
    _pending = null;
    _hasModel = true;
    _loaded = false;
    _error = null;
    _show(null);
    _reload();
  }

  @override
  void dispose() {
    _endRun();
    _input.dispose();
    _focus.dispose();
    _scroll.dispose();
    super.dispose();
  }

  void _show(GuildSessionDetail? detail) {
    _endRun();
    _workError = null;
    _deciding = false;
    _edits.clear();
    _applied.clear();
    _live.clear();
    _view++;
    _open = detail;
    _clarify = null;
    _target = null;
  }

  Future<void> _reload() async {
    final owner = _owner;
    final api = _session.api;
    final (sessions, projects) =
        await (api.guildSessions(), api.guildProjects()).wait;
    if (!mounted || owner != _owner) return;
    final previous = _error;
    final hadModel = _hasModel;
    setState(() {
      if (sessions.data case final data?) {
        _sessions = data.sessions;
        _hasModel = data.model;
        _loaded = true;
      }
      _projects = projects.data ?? _projects;
      _error = sessions.error ?? projects.error;
    });
    if (_loaded) {
      showEmbassyRefreshError(context, _error, previous: previous);
    }
    if (hadModel && !_hasModel) {
      AppSnackBar.warning(
        context,
        context.l10n.embassyDungeonMasterUnavailable,
      );
    }
  }

  /// Runs a list change and reloads, or shows why it failed.
  Future<bool> _change(Future<NodeResult<void>> request) async {
    final owner = _owner;
    final res = await request;
    if (!mounted || owner != _owner) return false;
    if (!res.ok) {
      AppSnackBar.error(context, embassyErrorCopy(context, res.error!).$1);
      return false;
    }
    await _reload();
    return mounted;
  }

  Future<void> _openSession(int id) async {
    if (_open?.id == id) return;
    final view = ++_view;
    setState(() {
      _endRun();
      _deciding = false;
    });
    final res = await _session.api.guildSession(id);
    if (!mounted || view != _view) return;
    final detail = res.data;
    if (detail == null) return showEmbassyError(context, res.error!);
    setState(() {
      _show(detail);
      // A plan under way is answered in Work, where a message cannot replace
      // it by accident.
      final started = (detail.suggestion?.workAt ?? 0) > 0;
      _mode = started ? GmWorkspaceMode.work : GmWorkspaceMode.plan;
    });
    _toEnd();
  }

  void _new() {
    setState(() {
      _show(null);
      _mode = GmWorkspaceMode.plan;
    });
    _input.clear();
  }

  Future<void> _send([String? text]) async {
    final message = (text ?? _input.text).trim();
    if (message.isEmpty || _busy || !_hasModel) return;
    if (message.characters.length > _messageMax) {
      AppSnackBar.error(
        context,
        context.l10n.embassyDungeonMasterMessageTooLong(_messageMax),
      );
      return;
    }
    final owner = _owner;
    final view = _view;
    final target = switch (_target) {
      null => '',
      _wholeTeam => 'team',
      final id =>
        _team.where((m) => m.agentId == id).firstOrNull?.characterType ?? '',
    };
    if (text == null) _input.clear();
    setState(() {
      _live.clear();
      _pending = (text: message, view: view);
      _clarify = null;
    });
    _toEnd();
    final res = await _session.api.guildTurn(
      message: message,
      sessionId: _open?.id,
      projectId: _projectId,
      target: target,
      work: _mode == GmWorkspaceMode.work && _open != null,
      onEvent: (e) {
        if (mounted && owner == _owner && view == _view) _onEvent(e);
      },
    );
    if (!mounted || owner != _owner) return;
    setState(() {
      _pending = null;
      if (view != _view) return;
      if (res.data case final turn?) {
        // A new plan starts over; edits belong to the old one.
        if (turn.session.suggestion?.workAt == 0) {
          _workError = null;
          _edits.clear();
          _applied.clear();
        }
        _open = turn.session;
        _clarify = turn.clarify;
      } else {
        // Nothing was stored: hand the text back.
        if (_input.text.isEmpty) _input.text = message;
      }
    });
    _toEnd();
    if (!res.ok) return showEmbassyError(context, res.error!);
    await _reload();
  }

  /// The next message goes to Dungeon Master, who changes the plan with it.
  void _changePlan() {
    setState(() {
      _mode = GmWorkspaceMode.plan;
      _target = null;
    });
    _focus.requestFocus();
  }

  void _regenerate() {
    setState(() {
      _mode = GmWorkspaceMode.plan;
      _target = null;
    });
    _send(
      context.l10n.embassyDungeonMasterRegenerate,
    );
  }

  // ── Work ────────────────────────────────────────────────────────────────

  void _endRun() {
    if (_run case final run? when !run.isCompleted) run.complete();
    _run = null;
  }

  /// Runs the remaining steps one request at a time, until one needs an
  /// approval, fails or the user stops. The node stores every finished step.
  Future<void> _work() async {
    if (_open == null || _busy || !_hasModel) return;
    final owner = _owner;
    final view = _view;
    final run = Completer<void>();
    final start = context.l10n.embassyWorkStart;
    setState(() {
      _mode = GmWorkspaceMode.work;
      _target = null;
      _clarify = null;
      _workError = null;
      _run = run;
    });
    _toEnd();
    NodeError? error;
    while (true) {
      final open = _open!;
      final next = open.suggestion?.nextStep;
      if (next == null || next.status == GuildStepStatus.waiting) break;
      setState(_live.clear);
      final res = await _session.api.runGuildStep(
        sessionId: open.id,
        step: next.step,
        message: open.suggestion!.workAt == 0 ? start : '',
        abort: run.future,
        onEvent: (e) {
          if (mounted && owner == _owner && view == _view && _run == run) {
            _onEvent(e);
          }
        },
      );
      if (!mounted || owner != _owner || view != _view || _run != run) return;
      if (!res.ok) {
        error = res.error;
        break;
      }
      setState(() => _open = res.data);
      _toEnd();
    }
    setState(() {
      _run = null;
      _workError = error;
    });
    _toEnd();
    await _reload();
  }

  Future<void> _stop() async {
    setState(_endRun);
    // The step may have been stored just before the connection dropped.
    if (_open case final open?) await _refreshOpen(open.id);
  }

  Map<String, dynamic> _argsOf(GuildPlanStep s, int i) =>
      _edits[(s.step, i)] ?? s.proposals[i].args;

  /// Applies an approved change through the node's normal routes, stores the
  /// decision and lets the team go on.
  Future<void> _decide(
    GuildPlanStep s,
    int i, {
    required bool approve,
  }) async {
    if (_busy) return;
    final scope = NodeScope.of(context);
    final owner = _owner;
    final view = _view;
    final key = (s.step, i);
    final args = _argsOf(s, i);
    setState(() => _deciding = true);
    bool gone() => !mounted || owner != _owner || view != _view;
    NodeError? error;
    try {
      if (approve && !_applied.containsKey(key)) {
        _applied[key] = await executeNodeAction(
          context,
          NodeChatAction(s.proposals[i].name, args),
        );
        if (gone()) return;
        scope.events.refreshViews();
      }
      // A change the node already made cannot be rejected any more.
      final applied = _applied.containsKey(key);
      final res = await _session.api.decideGuildStep(
        sessionId: _open!.id,
        step: s.step,
        index: i,
        applied: applied,
        note: _applied[key] ?? '',
        args: _edits[key],
      );
      if (gone()) return;
      error = res.error;
      if (res.data case final session?) {
        _open = session;
        _edits.remove(key);
        _applied.remove(key);
      }
    } catch (e) {
      if (gone()) return;
      error = e is NodeError
          ? e
          : const NodeError(status: 400, code: 'BAD_REQUEST');
    }
    if (!mounted) return;
    setState(() => _deciding = false);
    if (error != null) return showEmbassyError(context, error);
    final next = _open!.suggestion?.nextStep;
    if (next != null && next.status != GuildStepStatus.waiting) await _work();
  }

  Future<void> _editChange(GuildPlanStep s, int i) async {
    if (_busy) return;
    final view = _view;
    setState(() => _deciding = true);
    final res = await _session.api.send<Map<String, dynamic>>(
      'POST',
      '/api/v1/assistant/chat',
      body: const {'catalog': true},
      parse: NodeApi.map,
    );
    if (!mounted || view != _view) return;
    setState(() => _deciding = false);
    if (!res.ok) return showEmbassyError(context, res.error!);
    final edited = await editChatStep(
      context,
      NodeApi.map(res.data?['catalog']),
      step: NodeChatAction(s.proposals[i].name, _argsOf(s, i)),
    );
    if (!mounted || view != _view || edited == null) return;
    setState(() => _edits[(s.step, i)] = edited.args);
  }

  /// Keeps the newest line in view, unless the user scrolled up to read.
  void _onEvent(GuildActivityEvent e) {
    setState(() => _live[e.id] = e);
    if (_scroll.hasClients && _scroll.position.extentAfter < 160) _toEnd();
  }

  void _toEnd() => WidgetsBinding.instance.addPostFrameCallback((_) {
        if (!_scroll.hasClients) return;
        _scroll.animateTo(
          _scroll.position.maxScrollExtent,
          duration: AppAnimations.scrollToEnd,
          curve: Curves.easeOut,
        );
      });

  // ── Sessions and projects ───────────────────────────────────────────────

  Future<void> _rename(GuildSessionListItem s) async {
    final title = await askGuildSessionTitle(context, s.title);
    if (title == null || !mounted) return;
    await _change(_session.api.updateGuildSession(s.id, title: title));
  }

  Future<void> _delete(GuildSessionListItem s) async {
    final l = context.l10n;
    final ok = await ConfirmDialog.show(
      context,
      title: l.dungeonMasterSessionsDeleteTitle,
      message: l.dungeonMasterSessionsDeleteMessage,
      confirmLabel: l.commonDelete,
      cancelLabel: l.commonCancel,
      isDestructive: true,
      icon: LineIconGlyph.trash,
    );
    if (!ok || !mounted) return;
    if (await _change(_session.api.deleteGuildSession(s.id)) &&
        _open?.id == s.id) {
      _new();
    }
  }

  Future<void> _move(GuildSessionListItem s) async {
    final id = await pickGuildProject(context, _projects, s.projectId);
    if (id == null || !mounted) return;
    if (await _change(_session.api.updateGuildSession(s.id, projectId: id))) {
      _refreshOpen(s.id);
    }
  }

  /// Reads the open conversation again after its project changed.
  Future<void> _refreshOpen(int id) async {
    if (_open?.id != id) return;
    final view = _view;
    final res = await _session.api.guildSession(id);
    if (mounted && view == _view && res.data != null) {
      setState(() => _open = res.data);
    }
  }

  Future<void> _editProject([DungeonMasterProject? project]) async {
    final edit = await askGuildProject(context, project);
    if (edit == null || !mounted) return;
    await _change(
      _session.api.saveGuildProject(
        id: project?.id,
        name: edit.name,
        description: edit.instructions,
      ),
    );
  }

  Future<void> _deleteProject(DungeonMasterProject p) async {
    final l = context.l10n;
    final ok = await ConfirmDialog.show(
      context,
      title: l.gmDeleteProject,
      message: l.gmDeleteProjectConfirm,
      confirmLabel: l.commonDelete,
      cancelLabel: l.commonCancel,
      isDestructive: true,
      icon: LineIconGlyph.trash,
    );
    if (!ok || !mounted) return;
    if (!await _change(_session.api.deleteGuildProject(p.id))) return;
    if (_projectId == p.id) setState(() => _projectId = null);
    if (_open case final open? when open.projectId == p.id) {
      await _refreshOpen(open.id);
    }
  }

  Future<void> _export() async {
    final open = _open!;
    await Clipboard.setData(
      ClipboardData(
        text: GuildSessionExporter.generateMarkdown(
          title: open.title,
          sessionId: open.id,
          projectName: _project?.name,
          goal: open.problem,
          suggestion: open.suggestion,
          messages: open.messages,
        ),
      ),
    );
    if (mounted) AppSnackBar.success(context, context.l10n.gmExportSuccess);
  }

  // ── Layout ──────────────────────────────────────────────────────────────

  /// The rail; inside the narrow sheet every action closes the sheet first.
  Widget _rail({VoidCallback? close}) {
    void run(VoidCallback action) {
      close?.call();
      action();
    }

    return GmSessionRail(
      sessions: _sessions,
      projects: _projects,
      activeId: _open?.id,
      selectedProjectId: _projectId,
      collapsed: close == null && _collapsed,
      onToggleCollapse: close ?? () => setState(() => _collapsed = true),
      onOpen: (id) => run(() => _openSession(id)),
      onNew: () => run(_new),
      onTogglePin: (s) => run(
        () => _change(
          _session.api.updateGuildSession(s.id, pinned: !s.pinned),
        ),
      ),
      onRename: (s) => run(() => _rename(s)),
      onDelete: (s) => run(() => _delete(s)),
      onMoveToProject: (s) => run(() => _move(s)),
      onSelectProject: (id) => run(() => setState(() => _projectId = id)),
      onCreateProject: () => run(_editProject),
      onEditProject: (p) => run(() => _editProject(p)),
      onDeleteProject: (p) => run(() => _deleteProject(p)),
    );
  }

  void _showHistory() => AppSheet.show<void>(
        context,
        maxHeightFactor: 0.75,
        builder: (ctx) => SafeArea(
          top: false,
          child: _rail(close: () => Navigator.pop(ctx)),
        ),
      );

  /// Goals to plan, picked by this node's side of its agreements. A
  /// conversation starts in Plan, so none of them asks to run something.
  List<String> _starters(BuildContext context) {
    final names = NodeNames.of(context);
    final requester = [
      context.l10n.embassyDungeonMasterRequestWeekly,
      context.l10n.embassyDungeonMasterPropose,
      context.l10n.embassyDungeonMasterBuildATeamToCheckTheReportsWeReceive,
      context.l10n.embassyDungeonMasterMakeAFollowUpPlanForLateDeliveries,
    ];
    final provider = [
      context.l10n.embassyDungeonMasterProvideWeekly,
      context.l10n.embassyDungeonMasterReview,
      context.l10n.embassyDungeonMasterAssess,
      context.l10n.embassyDungeonMasterBuildATeamToDecideWhichDataWeShare,
    ];
    return switch ((names.requests, names.provides)) {
      (true, true) => [...requester.take(2), ...provider.take(2)],
      (true, false) => requester,
      (false, true) => provider,
      // No agreement yet, or this wallet's roles cannot read them.
      (false, false) => [
          context.l10n.embassyDungeonMasterMakeAPlanForChoosingOurFirstPartner,
          context.l10n.embassyDungeonMasterDesign,
          context.l10n.embassyDungeonMasterPlanAnApprovalProcessForReports,
          context.l10n.embassyDungeonMasterBuildATeamToGetUsReadyForAnAudit,
        ],
    };
  }

  /// The history never loaded; anything later goes to the snackbar.
  Widget? _notice() => switch (_error) {
        final error? when !_loaded => EmbassyErrorNote(error, onRetry: _reload),
        _ => null,
      };

  /// Keeps the reason in view once the snackbar is gone.
  String? _inputHint(BuildContext context) => !_hasModel
      ? context.l10n.embassyDungeonMasterThisNodeHasNoModel
      : _run != null
          ? context.l10n.embassyWorkStopFirst
          : _team.isEmpty
              ? null
              : _mode == GmWorkspaceMode.work
                  ? context.l10n.embassyWorkAsk
                  : _target == null
                      ? context.l10n.gmChangePlanHint
                      : null;

  @override
  Widget build(BuildContext context) => LayoutBuilder(
        builder: (context, box) {
          final narrow = AppBreakpoints.isNarrow(box.maxWidth);
          final open = _open;
          final waiting = _pending != null && _pending!.view == _view;
          final main = Column(
            children: [
              GmTitleBar(
                sessionTitle: open == null
                    ? null
                    : _sessions
                            .where((s) => s.id == open.id)
                            .firstOrNull
                            ?.title ??
                        open.title,
                onHistory: narrow ? _showHistory : null,
                mode: _mode,
                onModeChanged: (m) => setState(() => _mode = m),
                sidebarCollapsed: !narrow && _collapsed,
                onToggleSidebar: () => setState(() => _collapsed = false),
                activeProject: _project,
                onClearProject: open == null && _projectId != null
                    ? () => setState(() => _projectId = null)
                    : null,
                onExportMarkdown: open == null ? null : _export,
              ),
              Expanded(
                child: _mode == GmWorkspaceMode.work &&
                        !waiting &&
                        (open?.suggestion?.plan ?? const []).isEmpty
                    ? GmWorkView(
                        project: _project,
                        onEditProject: _project == null
                            ? null
                            : () => _editProject(_project),
                        goal: open?.problem ?? '',
                        team: const [],
                        onSwitchToPlan: () =>
                            setState(() => _mode = GmWorkspaceMode.plan),
                      )
                    : open == null && !waiting
                        ? GmEmptyChatPrompt(
                            controller: _input,
                            onSend: _hasModel && _pending == null
                                ? (_) => _send()
                                : null,
                            notice: _notice(),
                            hint: _inputHint(context),
                            examples: _starters(context),
                            subtitle: context.l10n.embassyDungeonMasterIntro,
                          )
                        : _chat(context, waiting),
              ),
            ],
          );
          return GmPortraits(
            builder: _portrait,
            child: ColoredBox(
              color: context.colors.bg,
              child: narrow
                  ? main
                  : Row(children: [_rail(), Expanded(child: main)]),
            ),
          );
        },
      );

  Widget _chat(BuildContext context, bool waiting) {
    final messages = _open?.messages ?? const <GuildSessionMessage>[];
    final suggestion = _open?.suggestion;
    bool byMaster(GuildSessionMessage m) =>
        m.role != 'user' && m.agentTitle.isEmpty;
    // The team sits under the answer that proposed it.
    var teamAt = -1;
    if (_team.isNotEmpty) {
      teamAt = messages.lastIndexWhere(
        (m) => byMaster(m) && m.content.trim() == suggestion?.reasoning,
      );
      if (teamAt < 0) teamAt = messages.lastIndexWhere(byMaster);
    }
    final workAt = suggestion?.workAt ?? 0;
    final work = suggestion == null || suggestion.plan.isEmpty
        ? null
        : NodeWorkMessage(
            suggestion: suggestion,
            running: _run != null,
            error: _workError,
            live: _live.values.toList(),
            argsOf: _argsOf,
            onContinue: _busy || !_hasModel ? null : _work,
            onBackToPlan: _changePlan,
            onDecide: _busy ? null : _decide,
            onEdit: _busy ? null : _editChange,
          );
    final notice = _notice();
    return Column(
      crossAxisAlignment: CrossAxisAlignment.stretch,
      children: [
        Expanded(
          child: LayoutBuilder(
            builder: (context, box) => ListView(
              controller: _scroll,
              padding: EdgeInsets.symmetric(
                horizontal: gmChatPadding(box.maxWidth),
                vertical: AppSpacing.x32,
              ),
              children: [
                for (final (i, m) in messages.indexed) ...[
                  if (m.role == 'user')
                    GmUserMessage(text: m.content)
                  else
                    GmAiMessage(
                      rawText: m.content,
                      agentTitle: m.agentTitle.isEmpty ? null : m.agentTitle,
                      characterType: m.agentTitle.isEmpty
                          ? null
                          : m.agentTitle.toLowerCase(),
                      role: _team
                              .where((x) => x.title == m.agentTitle)
                              .firstOrNull
                              ?.role ??
                          '',
                      child: _clarify != null && i == messages.length - 1
                          ? GmClarifyQuestion(
                              question: _clarify!.question,
                              options: _clarify!.options,
                              onAnswer: _send,
                              onSkip: () => _send(
                                context.l10n.embassyDungeonMasterYouDecide,
                              ),
                            )
                          : Column(
                              crossAxisAlignment: CrossAxisAlignment.start,
                              children: [
                                if (m.events.isNotEmpty)
                                  NodeActivitySummary(m.events),
                                GmMarkdownBody(data: m.content),
                                if (i == teamAt) ...[
                                  const Gap(AppSpacing.x20),
                                  GmProposal(
                                    name: suggestion?.suggestedName ?? '',
                                    team: _team,
                                    plan: suggestion?.plan ?? const [],
                                    risks: suggestion?.risks ?? const [],
                                    successCriteria:
                                        suggestion?.successCriteria ?? const [],
                                    onStartWork: _hasModel &&
                                            workAt == 0 &&
                                            (suggestion?.plan ?? const [])
                                                .isNotEmpty
                                        ? _work
                                        : null,
                                    onChangePlan:
                                        _hasModel ? _changePlan : null,
                                    onRegenerate:
                                        _hasModel ? _regenerate : null,
                                    busy: _busy,
                                  ),
                                ],
                              ],
                            ),
                    ),
                  if (work != null && workAt > 0 && i == workAt) work,
                ],
                // The first step is not stored yet.
                if (work != null &&
                    workAt == 0 &&
                    (_run != null || _workError != null)) ...[
                  GmUserMessage(text: context.l10n.embassyWorkStart),
                  work,
                ],
                if (waiting) ...[
                  GmUserMessage(text: _pending!.text),
                  GmAiMessage(
                    child: Column(
                      crossAxisAlignment: CrossAxisAlignment.start,
                      children: [
                        if (_live.isNotEmpty) ...[
                          NodeActivity(_live.values.toList()),
                          const Gap(AppSpacing.x12),
                        ],
                        const TypingDots(),
                        const Gap(AppSpacing.x8),
                        Text(
                          context.l10n.embassyDungeonMasterWaiting,
                          style: context.type.small,
                        ),
                      ],
                    ),
                  ),
                ],
              ],
            ),
          ),
        ),
        if (notice != null)
          Padding(
            padding: const EdgeInsets.symmetric(
              horizontal: AppSpacing.x18,
              vertical: AppSpacing.x8,
            ),
            child: Align(alignment: Alignment.centerLeft, child: notice),
          ),
        GmChatComposer(
          controller: _input,
          focusNode: _focus,
          onSend: _send,
          enabled: _hasModel && !_busy,
          onStop: _run == null ? null : _stop,
          status: switch (suggestion?.nextStep) {
            final next? => context.l10n.gmWorkProgress(next.step),
            _ => '',
          },
          hint: _inputHint(context),
          team: _hasModel ? _team : const [],
          selectedTarget: _target,
          onSelectTarget: (t) => setState(() => _target = t),
        ),
      ],
    );
  }
}
