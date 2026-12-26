// Dungeon Master on the node: the platform's full-screen conversation, answered
// by the node's own model. The team is made of roles, not store agents, and
// nothing here starts work on the node.
import 'package:agent_tale_core/agent_tale_core.dart';
import 'package:agent_tale_core/dungeon_master/dungeon_master_parts.dart';
import 'package:agent_tale_core/dungeon_master/guild_session_exporter.dart';
import 'package:agent_tale_core/dungeon_master/guild_session_model.dart';
import 'package:agent_tale_core/dungeon_master/guild_suggestion_model.dart';
import 'package:flutter/material.dart';
import 'package:flutter/services.dart';

import '../../../model/node/node_models.dart';
import '../../../service/node/node_api_dungeon_master.dart';
import '../../../service/node/node_session.dart';
import '../../widget/node/embassy_error_note.dart';
import '../../widget/node/node_feedback.dart';
import '../../widget/node/node_guild_dialogs.dart';
import '../../widget/node/node_link_terms.dart';
import '../../widget/node/node_names.dart';
import '../../widget/node/node_scope.dart';

/// Longest message the node accepts.
const _messageMax = 2000;

/// [GmMentionBar]'s value for "every member".
const _wholeTeam = 0;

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
  GmWorkspaceMode _mode = GmWorkspaceMode.chat;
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
    _input.dispose();
    _focus.dispose();
    _scroll.dispose();
    super.dispose();
  }

  void _show(GuildSessionDetail? detail) {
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
        embassyText(
          context,
          'Bu düğümde yapay zekâ modeli yok. Eski sohbetleri okuyabilirsiniz, '
              'yeni mesaj gönderilemez.',
          'This node has no AI model. You can read past conversations, but '
              'not send new messages.',
        ),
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
    final res = await _session.api.guildSession(id);
    if (!mounted || view != _view) return;
    final detail = res.data;
    if (detail == null) return showEmbassyError(context, res.error!);
    setState(() => _show(detail));
    _toEnd();
  }

  void _new() {
    setState(() {
      _show(null);
      _mode = GmWorkspaceMode.chat;
    });
    _input.clear();
  }

  Future<void> _send([String? text]) async {
    final message = (text ?? _input.text).trim();
    if (message.isEmpty || _pending != null || !_hasModel) return;
    if (message.characters.length > _messageMax) {
      AppSnackBar.error(
        context,
        embassyText(
          context,
          'Mesaj en fazla $_messageMax karakter olabilir.',
          'A message can have at most $_messageMax characters.',
        ),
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
      _pending = (text: message, view: view);
      _clarify = null;
    });
    _toEnd();
    final res = await _session.api.guildTurn(
      message: message,
      sessionId: _open?.id,
      projectId: _projectId,
      target: target,
    );
    if (!mounted || owner != _owner) return;
    setState(() {
      _pending = null;
      if (view != _view) return;
      if (res.data case final turn?) {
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

  void _talkToTeam() {
    setState(() {
      _mode = GmWorkspaceMode.chat;
      _target = _wholeTeam;
    });
    _focus.requestFocus();
  }

  void _regenerate() {
    setState(() {
      _mode = GmWorkspaceMode.chat;
      _target = null;
    });
    _send(
      embassyText(
        context,
        'Aynı hedef için farklı bir ekip ve plan öner.',
        'Suggest a different team and plan for the same goal.',
      ),
    );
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

  /// Goals to plan, picked by this node's side of its agreements. Dungeon
  /// Master only advises here, so none of them asks it to run something.
  List<String> _starters(BuildContext context) {
    String t(String tr, String en) => embassyText(context, tr, en);
    final names = NodeNames.of(context);
    final requester = [
      t(
        'Ortağımızdan haftalık stok raporu almayı planla',
        'Plan how to get a weekly stock report from our partner',
      ),
      t(
        'Yeni bir anlaşma teklifini hazırlayacak ekip kur',
        'Build a team to prepare a new agreement proposal',
      ),
      t(
        'Gelen raporları kontrol edecek bir ekip kur',
        'Build a team to check the reports we receive',
      ),
      t(
        'Geciken teslimatlar için bir takip planı hazırla',
        'Make a follow-up plan for late deliveries',
      ),
    ];
    final provider = [
      t(
        'Ortağımıza haftalık stok raporu sunmayı planla',
        'Plan how to provide our partner a weekly stock report',
      ),
      t(
        'Raporları onaydan önce inceleyecek ekip kur',
        'Build a team to review reports before approval',
      ),
      t(
        'Gelen anlaşma tekliflerini değerlendirecek ekip kur',
        'Build a team to assess incoming agreement proposals',
      ),
      t(
        'Hangi verilerin paylaşılacağını belirleyecek ekip kur',
        'Build a team to decide which data we share',
      ),
    ];
    return switch ((names.requests, names.provides)) {
      (true, true) => [...requester.take(2), ...provider.take(2)],
      (true, false) => requester,
      (false, true) => provider,
      // No agreement yet, or this wallet's roles cannot read them.
      (false, false) => [
          t(
            'İlk ortağımızı seçmek için bir plan hazırla',
            'Make a plan for choosing our first partner',
          ),
          t(
            'İlk rapor şablonumuzu tasarlayacak ekip kur',
            'Build a team to design our first report template',
          ),
          t(
            'Raporlar için bir onay süreci planla',
            'Plan an approval process for reports',
          ),
          t(
            'Bizi denetime hazırlayacak bir ekip kur',
            'Build a team to get us ready for an audit',
          ),
        ],
    };
  }

  /// The history never loaded; anything later goes to the snackbar.
  Widget? _notice() => switch (_error) {
        final error? when !_loaded => EmbassyErrorNote(error, onRetry: _reload),
        _ => null,
      };

  /// Keeps the reason in view once the snackbar is gone.
  String? _inputHint(BuildContext context) => _hasModel
      ? null
      : embassyText(
          context,
          'Bu düğümde model yok',
          'This node has no model',
        );

  @override
  Widget build(BuildContext context) => LayoutBuilder(
        builder: (context, box) {
          final narrow = AppBreakpoints.isNarrow(box.maxWidth);
          final open = _open;
          final waiting = _pending != null && _pending!.view == _view;
          final suggestion = open?.suggestion;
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
                child: _mode == GmWorkspaceMode.work
                    ? GmWorkView(
                        project: _project,
                        onEditProject: _project == null
                            ? null
                            : () => _editProject(_project),
                        goal: open?.problem ?? '',
                        team: _team,
                        teamName: suggestion?.suggestedName ?? '',
                        teamSeed: 'gm-${open?.id}',
                        plan: suggestion?.plan,
                        risks: suggestion?.risks,
                        successCriteria: suggestion?.successCriteria,
                        planSummary: suggestion?.reasoning,
                        onTalkToTeam: _hasModel ? _talkToTeam : null,
                        onRegenerate: _hasModel ? _regenerate : null,
                        onStartOver: _new,
                        busy: _pending != null,
                        onSwitchToChat: () =>
                            setState(() => _mode = GmWorkspaceMode.chat),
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
                            subtitle: embassyText(
                              context,
                              'Ortaklarınızla yürüttüğünüz raporlar, '
                                  'anlaşmalar ve onaylar için ekip ve plan '
                                  'hazırlayın.',
                              'Prepare a team and a plan for the reports, '
                                  'agreements and approvals you run with your '
                                  'partners.',
                            ),
                          )
                        : _chat(context, waiting),
              ),
            ],
          );
          return ColoredBox(
            color: context.colors.bg,
            child:
                narrow ? main : Row(children: [_rail(), Expanded(child: main)]),
          );
        },
      );

  Widget _chat(BuildContext context, bool waiting) {
    final messages = _open?.messages ?? const <GuildSessionMessage>[];
    // The team sits under Dungeon Master's newest answer.
    final teamAt = _team.isEmpty
        ? -1
        : messages.lastIndexWhere(
            (m) => m.role != 'user' && m.agentTitle.isEmpty,
          );
    final suggestion = _open?.suggestion;
    final notice = _notice();
    return Column(
      crossAxisAlignment: CrossAxisAlignment.stretch,
      children: [
        Expanded(
          child: LayoutBuilder(
            builder: (context, box) => ListView(
              controller: _scroll,
              padding: EdgeInsets.symmetric(
                horizontal: AppSpacing.screenH(box.maxWidth),
                vertical: AppSpacing.x32,
              ),
              children: [
                for (final (i, m) in messages.indexed)
                  if (m.role == 'user')
                    GmUserMessage(text: m.content)
                  else
                    GmAiMessage(
                      rawText: m.content,
                      agentTitle: m.agentTitle.isEmpty ? null : m.agentTitle,
                      characterType: m.agentTitle.isEmpty
                          ? null
                          : m.agentTitle.toLowerCase(),
                      child: _clarify != null && i == messages.length - 1
                          ? GmClarifyQuestion(
                              question: _clarify!.question,
                              options: _clarify!.options,
                              onAnswer: _send,
                              onSkip: () => _send(
                                embassyText(
                                  context,
                                  'Sen karar ver.',
                                  'You decide.',
                                ),
                              ),
                            )
                          : Column(
                              crossAxisAlignment: CrossAxisAlignment.start,
                              children: [
                                GmMarkdownBody(data: m.content),
                                if (i == teamAt) ...[
                                  const Gap(AppSpacing.x16),
                                  GmGuildBlock(
                                    name: suggestion?.suggestedName ?? '',
                                    goal: suggestion?.goal ?? '',
                                    seed: 'gm-${_open?.id}',
                                    team: _team,
                                    onTalkToTeam:
                                        _hasModel ? _talkToTeam : null,
                                    onRegenerate:
                                        _hasModel ? _regenerate : null,
                                    busy: _pending != null,
                                  ),
                                ],
                              ],
                            ),
                    ),
                if (waiting) ...[
                  GmUserMessage(text: _pending!.text),
                  GmAiMessage(
                    child: Column(
                      crossAxisAlignment: CrossAxisAlignment.start,
                      children: [
                        const TypingDots(),
                        const Gap(AppSpacing.x8),
                        Text(
                          embassyText(
                            context,
                            'Düğümün kendi modeli yanıtlıyor. Bu, bir dakikayı '
                                'aşabilir.',
                            'The node\'s own model is answering. This can take '
                                'over a minute.',
                          ),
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
        if (_team.isNotEmpty && _hasModel)
          GmMentionBar(
            team: _team,
            selectedTarget: _target,
            onSelectTarget: (t) => setState(() => _target = t),
          ),
        GmChatComposer(
          controller: _input,
          focusNode: _focus,
          onSend: _send,
          enabled: _hasModel && _pending == null,
          hint: _inputHint(context),
          team: _hasModel ? _team : const [],
          selectedTarget: _target,
          onSelectTarget: (t) => setState(() => _target = t),
        ),
      ],
    );
  }
}
