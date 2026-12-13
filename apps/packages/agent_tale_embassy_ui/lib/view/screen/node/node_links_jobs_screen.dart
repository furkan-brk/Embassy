// Node Links & Jobs screen (F-UI-16, F-FED-12..15, K-14):
// Aligns tool links, remote job dispatch, and Officer EIP-712 inbound job
// approvals into the standalone Embassy node dashboard with live SSE updates
// (`link.status`, `job.status`) and zero GetX / platform dependencies.
import 'dart:async';

import 'package:agent_tale_core/agent_tale_core.dart';
import 'package:flutter/material.dart';

import '../../../model/embassy_logic.dart';
import '../../../model/embassy_models.dart';
import '../../../model/node/node_links_jobs_models.dart';
import '../../../model/node/node_models.dart';
import '../../../service/node/node_api_links_jobs.dart';
import '../../widget/embassy/embassy_shared.dart';
import '../../widget/node/embassy_error_note.dart';
import '../../widget/node/node_links_jobs_widgets.dart';
import '../../widget/node/node_scope.dart';

class NodeLinksJobsScreen extends StatefulWidget {
  const NodeLinksJobsScreen({super.key, this.initialTab = 0});

  /// `0` = Tool links, `1` = Remote jobs, `2` = Job approvals (Officer K-14).
  final int initialTab;

  @override
  State<NodeLinksJobsScreen> createState() => _NodeLinksJobsScreenState();
}

class _NodeLinksJobsScreenState extends State<NodeLinksJobsScreen> {
  late int _tab = widget.initialTab.clamp(0, 2);

  // Links state
  EmbassyLinks? _links;
  NodeError? _linksError;
  final _proposePeer = TextEditingController();
  final _proposeTools = TextEditingController();
  String? _peerError;
  String? _toolsError;
  bool _proposing = false;
  String _busyLinkKey = '';
  String _linksNotice = '';

  // Jobs state
  List<EmbassyJob>? _jobs;
  NodeError? _jobsError;
  String? _selectedPeer;
  String? _selectedTool;
  final _manualTool = TextEditingController();
  final _args = TextEditingController();
  String? _jobToolError;
  String? _jobArgsError;
  bool _submittingJob = false;
  String _jobsNotice = '';
  int? _expandedJobId;

  // Officer inbox approval state (K-14)
  int? _decidingJobId;
  String _inboxNotice = '';

  StreamSubscription<NodeEvent>? _sub;
  StreamSubscription<void>? _reconnectSub;
  Timer? _debounce;
  bool _dirtyLinks = false;
  bool _dirtyJobs = false;

  @override
  void didUpdateWidget(covariant NodeLinksJobsScreen oldWidget) {
    super.didUpdateWidget(oldWidget);
    if (oldWidget.initialTab != widget.initialTab) {
      _tab = widget.initialTab.clamp(0, 2);
    }
  }

  void _scheduleRefresh({bool links = false, bool jobs = false}) {
    _dirtyLinks = _dirtyLinks || links;
    _dirtyJobs = _dirtyJobs || jobs;
    _debounce?.cancel();
    _debounce = Timer(const Duration(seconds: 1), () {
      final doLinks = _dirtyLinks;
      final doJobs = _dirtyJobs;
      _dirtyLinks = false;
      _dirtyJobs = false;
      if (doLinks) _loadLinks();
      if (doJobs) _loadJobs();
    });
  }

  @override
  void didChangeDependencies() {
    super.didChangeDependencies();
    if (_sub == null) {
      final stream = NodeScope.of(context).events;
      _sub = stream.events.listen((e) {
        final links = isLinkEvent(e);
        final jobs = isJobEvent(e);
        if (!links && !jobs) return;
        _scheduleRefresh(links: links, jobs: jobs);
      });
      _reconnectSub = stream.reconnected.listen(
        (_) => _scheduleRefresh(links: true, jobs: true),
      );
      _loadLinks();
      _loadJobs();
    }
  }

  @override
  void dispose() {
    _sub?.cancel();
    _reconnectSub?.cancel();
    _debounce?.cancel();
    _proposePeer.dispose();
    _proposeTools.dispose();
    _manualTool.dispose();
    _args.dispose();
    super.dispose();
  }

  Future<void> _loadLinks() async {
    final res = await NodeScope.of(context).session.api.links();
    if (!mounted) return;
    setState(() {
      _linksError = res.error;
      if (res.ok) _links = res.data ?? const EmbassyLinks();
    });
  }

  Future<void> _loadJobs() async {
    final res = await NodeScope.of(context).session.api.jobs();
    if (!mounted) return;
    setState(() {
      _jobsError = res.error;
      if (res.ok) _jobs = res.data ?? const [];
    });
  }

  Future<void> _proposeLink() async {
    final l = context.l10n;
    final peer = _proposePeer.text.trim();
    final scope = parseScopeList(_proposeTools.text);
    setState(() {
      _peerError = isPeerAddress(peer) ? null : l.embassyAddressInvalid;
      _toolsError = scopeIssueText(context, scope);
      _linksError = null;
      _linksNotice = '';
    });
    if (_peerError != null || _toolsError != null) return;
    setState(() => _proposing = true);
    final res = await NodeScope.of(context)
        .session
        .api
        .createLink(peer: peer, tools: scope.tools);
    if (!mounted) return;
    setState(() {
      _proposing = false;
      _linksError = res.error;
      if (res.ok) {
        _proposePeer.clear();
        _proposeTools.clear();
        _linksNotice = (res.data?.pending ?? false)
            ? l.embassyPendingOnChain
            : l.embassyLinkSent;
      }
    });
    if (res.ok) await _loadLinks();
  }

  Future<void> _actOnLink(EmbassyLink link, LinkAction action) async {
    final l = context.l10n;
    final api = NodeScope.of(context).session.api;
    final key = '${link.peer}/${link.direction}';

    if (action == LinkAction.reject || action == LinkAction.revoke) {
      final ok = await ConfirmDialog.show(
        context,
        title: action == LinkAction.reject
            ? l.embassyLinkRejectTitle
            : l.embassyLinkRevokeTitle,
        message: action == LinkAction.reject
            ? l.embassyLinkRejectBody(link.peer)
            : l.embassyLinkRevokeBody(link.peer),
        confirmLabel: action == LinkAction.reject
            ? l.embassyLinkReject
            : l.embassyLinkRevoke,
        cancelLabel: l.commonCancel,
        isDestructive: true,
      );
      if (!ok || !mounted) return;
      setState(() {
        _busyLinkKey = key;
        _linksError = null;
        _linksNotice = '';
      });
      final res = action == LinkAction.reject
          ? await api.decideLink(
              peer: link.peer,
              decision: 'reject',
              direction: link.direction,
            )
          : await api.revokeLink(peer: link.peer, direction: link.direction);
      if (!mounted) return;
      setState(() {
        _busyLinkKey = '';
        _linksError = res.error;
        if (res.ok) {
          _linksNotice = (res.data?.pending ?? false)
              ? l.embassyPendingOnChain
              : l.embassyLinkSent;
        }
      });
      if (res.ok) await _loadLinks();
      return;
    }

    final tools = await showAppDialog<List<String>>(
      context: context,
      builder: (_) => NodeLinkScopeDialog(link: link, action: action),
    );
    if (tools == null || !mounted) return;
    setState(() {
      _busyLinkKey = key;
      _linksError = null;
      _linksNotice = '';
    });
    final res = action == LinkAction.grant
        ? await api.grantLink(peer: link.peer, tools: tools)
        : await api.decideLink(
            peer: link.peer,
            decision: linkDecisionWire(action),
            tools: tools,
            direction: link.direction,
          );
    if (!mounted) return;
    setState(() {
      _busyLinkKey = '';
      _linksError = res.error;
      if (res.ok) {
        _linksNotice = (res.data?.pending ?? false)
            ? l.embassyPendingOnChain
            : l.embassyLinkSent;
      }
    });
    if (res.ok) await _loadLinks();
  }

  Future<void> _submitJob(List<EmbassyLink> sendable) async {
    final l = context.l10n;
    EmbassyLink? link;
    for (final item in sendable) {
      if (item.peer == _selectedPeer) {
        link = item;
        break;
      }
    }
    link ??= sendable.isNotEmpty ? sendable.first : null;
    if (link == null) return;
    final scoped = link.effectiveTools ?? const <String>[];
    final tool = scoped.isNotEmpty
        ? (_selectedTool ?? scoped.first)
        : _manualTool.text.trim();
    final parsed = parseJobArgs(_args.text);
    setState(() {
      _jobsError = null;
      _jobsNotice = '';
      _jobToolError = isToolRef(tool) ? null : l.embassyToolInvalid;
      _jobArgsError = switch (parsed.issue) {
        null => null,
        ArgsIssue.notJson => l.embassyArgsNotJson,
        ArgsIssue.notObject => l.embassyArgsNotObject,
      };
    });
    if (_jobToolError != null || parsed.args == null) return;
    setState(() => _submittingJob = true);
    final res = await NodeScope.of(context).session.api.createJob(
          peer: link.peer,
          tool: tool,
          args: parsed.args!,
        );
    if (!mounted) return;
    setState(() {
      _submittingJob = false;
      _jobsError = res.error;
      if (res.ok) {
        _args.clear();
        _jobsNotice = l.embassyJobSubmitted;
      }
    });
    if (res.ok) await _loadJobs();
  }

  Future<void> _decideInboundJob(
    EmbassyJob job, {
    required bool approve,
  }) async {
    final choice = await showAppDialog<({int reasonCode, String note})>(
      context: context,
      builder: (_) => NodeJobDecisionDialog(job: job, approve: approve),
    );
    if (choice == null || !mounted) return;
    setState(() {
      _decidingJobId = job.id;
      _jobsError = null;
      _inboxNotice = '';
    });
    final done = await runNodeJobDecision(
      context,
      job: job,
      approve: approve,
      reasonCode: choice.reasonCode,
      note: choice.note,
      onError: (e) => _jobsError = e,
    );
    if (!mounted) return;
    setState(() {
      _decidingJobId = null;
      if (done != null) {
        final statusLabel = done.status.isNotEmpty
            ? jobStateLabel(context, done.status)
            : (approve
                ? context.l10n.embassyJobStateAccepted
                : context.l10n.embassyJobStateRejected);
        _inboxNotice = context.l10n.embassyLjDecisionApplied(statusLabel);
      }
    });
    if (done != null) await _loadJobs();
  }

  Widget _buildLinksTab(BuildContext context, bool isOperator) {
    final l = context.l10n;
    final view = _links;
    final list = view?.links;
    final self = view?.self ?? '';

    return Column(
      crossAxisAlignment: CrossAxisAlignment.stretch,
      children: [
        const Gap(AppSpacing.x12),
        if (!isOperator)
          InlineNote(l.embassyLjOperatorOnlyWrite, tone: NoteTone.info),
        if (_linksNotice.isNotEmpty)
          InlineNote(_linksNotice, tone: NoteTone.ok),
        if (_linksError != null) EmbassyErrorNote(_linksError!),
        Align(
          alignment: Alignment.centerLeft,
          child: SecondaryButton(
            label: l.embassyAppRefresh,
            icon: LineIconGlyph.refresh,
            onPressed: _loadLinks,
          ),
        ),
        const Gap(AppSpacing.x12),
        if (list == null && _linksError == null)
          const ModuleStateView(kind: ModuleStateKind.loading, eyebrow: '')
        else if (list != null && list.isEmpty)
          ModuleStateView(
            kind: ModuleStateKind.empty,
            eyebrow: l.embassyLjTabLinks,
            message: l.embassyLinksEmpty,
          )
        else if (list != null)
          for (final link in list)
            NodeLinkRow(
              key: ValueKey('${link.peer}/${link.direction}'),
              link: link,
              actions: isOperator ? linkActions(link, self) : const {},
              busy: _busyLinkKey == '${link.peer}/${link.direction}',
              onAction: isOperator ? (a) => _actOnLink(link, a) : null,
            ),
        if (isOperator)
          ModuleSection(
            label: l.embassyProposeTitle,
            child: Column(
              crossAxisAlignment: CrossAxisAlignment.stretch,
              children: [
                EmbassyField(
                  controller: _proposePeer,
                  label: l.embassyPeerAddressLabel,
                  errorText: _peerError,
                  enabled: !_proposing,
                ),
                const Gap(AppSpacing.x12),
                EmbassyScopeField(
                  controller: _proposeTools,
                  errorText: _toolsError,
                  enabled: !_proposing,
                ),
                const Gap(AppSpacing.x12),
                Align(
                  alignment: Alignment.centerLeft,
                  child: PrimaryButton(
                    label: l.embassyPropose,
                    isLoading: _proposing,
                    onPressed: _proposing ? null : _proposeLink,
                  ),
                ),
              ],
            ),
          ),
      ],
    );
  }

  Widget _buildJobsTab(BuildContext context, bool isOperator) {
    final l = context.l10n;
    final jobs = _jobs;
    final sendable = sendableLinks(_links?.links ?? const <EmbassyLink>[]);
    EmbassyLink? activeLink;
    for (final item in sendable) {
      if (item.peer == _selectedPeer) {
        activeLink = item;
        break;
      }
    }
    activeLink ??= sendable.isNotEmpty ? sendable.first : null;
    final scopedTools = activeLink?.effectiveTools ?? const <String>[];
    final pickedTool = scopedTools.contains(_selectedTool)
        ? _selectedTool
        : (scopedTools.isNotEmpty ? scopedTools.first : null);

    return Column(
      crossAxisAlignment: CrossAxisAlignment.stretch,
      children: [
        const Gap(AppSpacing.x12),
        if (_jobsNotice.isNotEmpty) InlineNote(_jobsNotice, tone: NoteTone.ok),
        if (_jobsError != null) EmbassyErrorNote(_jobsError!),
        if (isOperator)
          ModuleSection(
            label: l.embassySendTitle,
            child: sendable.isEmpty
                ? InlineNote(l.embassyNoSendablePeers, tone: NoteTone.info)
                : Column(
                    crossAxisAlignment: CrossAxisAlignment.stretch,
                    children: [
                      EmbassyDropdown<String>(
                        label: l.embassyPeerLabel,
                        value: activeLink?.peer,
                        items: [for (final s in sendable) s.peer],
                        itemLabel: (addr) {
                          final match = sendable.firstWhere(
                            (e) => e.peer == addr,
                            orElse: () => EmbassyLink(peer: addr),
                          );
                          return peerLabel(match.peerName, match.peer);
                        },
                        onChanged: (v) => setState(() {
                          _selectedPeer = v;
                          _selectedTool = null;
                        }),
                      ),
                      const Gap(AppSpacing.x12),
                      if (scopedTools.isNotEmpty)
                        EmbassyDropdown<String>(
                          label: l.embassyToolLabel,
                          value: pickedTool,
                          items: scopedTools,
                          itemLabel: (t) => t,
                          mono: true,
                          onChanged: (v) => setState(() => _selectedTool = v),
                        )
                      else
                        EmbassyField(
                          controller: _manualTool,
                          label: l.embassyToolLabel,
                          errorText: _jobToolError,
                          enabled: !_submittingJob,
                        ),
                      const Gap(AppSpacing.x12),
                      EmbassyField(
                        controller: _args,
                        label: l.embassyArgsLabel,
                        errorText: _jobArgsError,
                        maxLines: 3,
                        enabled: !_submittingJob,
                      ),
                      const Gap(AppSpacing.x12),
                      Align(
                        alignment: Alignment.centerLeft,
                        child: PrimaryButton(
                          label: l.embassySendAction,
                          icon: LineIconGlyph.send,
                          isLoading: _submittingJob,
                          onPressed: _submittingJob
                              ? null
                              : () => _submitJob(sendable),
                        ),
                      ),
                    ],
                  ),
          )
        else
          InlineNote(l.embassyLjOperatorOnlyWrite, tone: NoteTone.info),
        ModuleSection(
          label: l.embassyHistoryTitle,
          trailing: TextLinkButton(
            label: l.embassyAppRefresh,
            onPressed: _loadJobs,
          ),
          child: jobs == null && _jobsError == null
              ? const ModuleStateView(
                  kind: ModuleStateKind.loading,
                  eyebrow: '',
                )
              : (jobs != null && jobs.isEmpty)
                  ? ModuleStateView(
                      kind: ModuleStateKind.empty,
                      eyebrow: l.embassyLjTabJobs,
                      message: l.embassyLjNoJobs,
                    )
                  : Column(
                      crossAxisAlignment: CrossAxisAlignment.stretch,
                      children: [
                        for (final j in jobs ?? const <EmbassyJob>[])
                          NodeJobRow(
                            key: ValueKey('job-${j.id}'),
                            job: j,
                            expanded: _expandedJobId == j.id,
                            onToggle: () => setState(
                              () => _expandedJobId =
                                  _expandedJobId == j.id ? null : j.id,
                            ),
                          ),
                      ],
                    ),
        ),
      ],
    );
  }

  Widget _buildInboxTab(BuildContext context, bool isOfficer) {
    final l = context.l10n;
    final jobs = _jobs;
    final pending = jobs
        ?.where((j) => j.direction == 'in' && j.isWaitingApproval)
        .toList(growable: false);

    return Column(
      crossAxisAlignment: CrossAxisAlignment.stretch,
      children: [
        const Gap(AppSpacing.x12),
        if (!isOfficer)
          InlineNote(l.embassyLjOfficerOnlyDecide, tone: NoteTone.info),
        if (_inboxNotice.isNotEmpty)
          InlineNote(_inboxNotice, tone: NoteTone.ok),
        if (_jobsError != null) EmbassyErrorNote(_jobsError!),
        Align(
          alignment: Alignment.centerLeft,
          child: SecondaryButton(
            label: l.embassyAppRefresh,
            icon: LineIconGlyph.refresh,
            onPressed: _loadJobs,
          ),
        ),
        const Gap(AppSpacing.x12),
        if (pending == null && _jobsError == null)
          const ModuleStateView(kind: ModuleStateKind.loading, eyebrow: '')
        else if (pending != null && pending.isEmpty)
          ModuleStateView(
            kind: ModuleStateKind.empty,
            eyebrow: l.embassyLjTabInbox,
            message: l.embassyInboxEmpty,
          )
        else if (pending != null)
          for (final job in pending)
            NodeJobInboxRow(
              key: ValueKey('inbox-${job.id}'),
              job: job,
              isOfficer: isOfficer,
              busy: _decidingJobId == job.id,
              onApprove: () => _decideInboundJob(job, approve: true),
              onReject: () => _decideInboundJob(job, approve: false),
            ),
      ],
    );
  }

  @override
  Widget build(BuildContext context) {
    final l = context.l10n;
    final roles = NodeScope.of(context).session.roles;
    final isOperator = roles.contains(NodeRole.operator);
    final isOfficer = roles.contains(NodeRole.officer);
    final pendingCount = _jobs
            ?.where((j) => j.direction == 'in' && j.isWaitingApproval)
            .length ??
        0;

    return ModulePage(
      child: Column(
        crossAxisAlignment: CrossAxisAlignment.stretch,
        children: [
          ModulePageHeader(
            eyebrow: l.embassyNodeAppTitle,
            title: l.embassyNodeNavLinksJobs,
            subtitle: l.embassyLjLede,
          ),
          AppTabs(
            tabs: [
              AppTab(label: l.embassyLjTabLinks),
              AppTab(label: l.embassyLjTabJobs),
              AppTab(
                label: l.embassyLjTabInbox,
                count: pendingCount > 0 ? pendingCount : null,
              ),
            ],
            selected: _tab,
            onChanged: (i) => setState(() => _tab = i),
          ),
          if (_tab == 0)
            _buildLinksTab(context, isOperator)
          else if (_tab == 1)
            _buildJobsTab(context, isOperator)
          else
            _buildInboxTab(context, isOfficer),
        ],
      ),
    );
  }
}
