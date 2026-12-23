// Approvals & policies (F-UI-16, K-14): Officer EIP-712 decisions on inbound
// jobs and the Operator's per-peer job policies, with live SSE updates
// (`link.status`, `job.status`). Tool links moved to the Tools page and sent
// remote jobs to the Jobs page.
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
import '../../widget/node/node_shell.dart';

class NodeLinksJobsScreen extends StatefulWidget {
  const NodeLinksJobsScreen({super.key, this.initialTab = 0});

  /// `2` = Job approvals (Officer K-14), `3` = Policies (Operator); older
  /// values open the approvals tab.
  final int initialTab;

  @override
  State<NodeLinksJobsScreen> createState() => _NodeLinksJobsScreenState();
}

class _JobFeed {
  List<EmbassyJob>? rows;
  NodeError? error;
  int? before;
  int request = 0;
  int pages = 0;
  bool loading = false;
  bool legacy = false;
}

class _NodeLinksJobsScreenState extends State<NodeLinksJobsScreen> {
  late int _tab = _initial;

  int get _initial => widget.initialTab == 3 ? 3 : 2;

  // Officer job inbox state
  final _inbox = _JobFeed();
  NodeError? _decisionError;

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
      final previous = _tab;
      _tab = _initial;
      if (_tab != previous) _loadActiveJobs();
      if (_tab == 3 && previous != 3) _loadPolicies();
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
      if (doLinks && _tab == 3) _loadPolicies();
      if (doJobs) _loadActiveJobs();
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
      _loadActiveJobs();
      if (_tab == 3) {
        _loadPolicies();
      }
    }
  }

  @override
  void dispose() {
    _sub?.cancel();
    _reconnectSub?.cancel();
    _debounce?.cancel();
    _policyPeer.dispose();
    _policyTool.dispose();
    super.dispose();
  }

  void _loadActiveJobs() {
    if (_tab == 2 ||
        (_tab == 3 &&
            !NodeScope.of(context).session.roles.contains(NodeRole.operator))) {
      _loadJobs();
    }
  }

  Future<void> _loadJobs({bool more = false}) async {
    final feed = _inbox;
    if (more && (feed.loading || feed.before == null)) return;
    final seq = ++feed.request;
    final session = NodeScope.of(context).session;
    final read = session.beginPendingRead();
    final api = session.api;
    setState(() => feed.loading = true);
    // Rebuild the loaded window on refresh so removed decisions disappear
    // without throwing the user back to page one.
    final depth = more || feed.pages == 0 ? 1 : feed.pages;
    var cursor = more ? feed.before : null;
    final rows = {
      if (more)
        for (final row in feed.rows ?? const <EmbassyJob>[]) row.id: row,
    };
    for (var i = 1; i <= depth; i++) {
      final res = await api.pendingJobs(before: cursor);
      if (!mounted || seq != feed.request) return;
      if (i == 1) {
        session.finishPendingRead(read, res.data?.pendingCount);
      }
      if (!res.ok) {
        setState(() {
          feed.loading = false;
          feed.error = res.error;
        });
        return;
      }
      final page = res.data!;
      for (final row in page.jobs) {
        if (row.needsOfficerDecision) {
          rows[row.id] = row;
        }
      }
      final next = page.nextBefore;
      cursor = next != null && (cursor == null || next < cursor) ? next : null;
      if (cursor == null || i == depth) {
        setState(() {
          feed.loading = false;
          feed.error = null;
          feed.legacy = page.pendingCount == null;
          feed.before = cursor;
          feed.pages = more ? feed.pages + 1 : i;
          feed.rows = rows.values.toList(growable: false);
        });
        break;
      }
    }
  }

  Widget _more(_JobFeed feed) => SliverToBoxAdapter(
        child: Align(
          alignment: Alignment.centerLeft,
          child: SecondaryButton(
            label: context.l10n.embassyLoadMore,
            onPressed: feed.loading ? null : () => _loadJobs(more: true),
          ),
        ),
      );
  Future<void> _decideInboundJob(
    EmbassyJob job, {
    required bool approve,
  }) async {
    if (_decidingJobId != null) return;
    final choice = await showAppDialog<({int reasonCode, String note})>(
      context: context,
      builder: (_) => NodeJobDecisionDialog(job: job, approve: approve),
    );
    if (choice == null || !mounted) return;
    setState(() {
      _decidingJobId = job.id;
      _decisionError = null;
      _inboxNotice = '';
    });
    final done = await runNodeJobDecision(
      context,
      job: job,
      approve: approve,
      reasonCode: choice.reasonCode,
      note: choice.note,
      onError: (e) => _decisionError = e,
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
        _inboxNotice = done.status == 'waiting_approval'
            ? context.l10n.embassyPendingOnChain
            : context.l10n.embassyLjDecisionApplied(statusLabel);
      }
    });
    if (done != null || _decisionError?.status == 409) {
      setState(
        () => _inbox.rows =
            _inbox.rows?.where((row) => row.id != job.id).toList(),
      );
      await _loadJobs();
    }
  }

  List<Widget> _buildInboxTab(BuildContext context, bool isOfficer) {
    final l = context.l10n;
    final pending = _inbox.rows;
    final controls = Column(
      crossAxisAlignment: CrossAxisAlignment.stretch,
      children: [
        const Gap(AppSpacing.x12),
        if (!isOfficer)
          InlineNote(l.embassyLjOfficerOnlyDecide, tone: NoteTone.info),
        if (_inboxNotice.isNotEmpty)
          InlineNote(_inboxNotice, tone: NoteTone.ok),
        if (_decisionError != null) EmbassyErrorNote(_decisionError!),
        if (_inbox.legacy && _inbox.before != null)
          InlineNote(l.embassyJobsLegacy),
        if (_inbox.error != null) EmbassyErrorNote(_inbox.error!),
        Align(
          alignment: Alignment.centerLeft,
          child: SecondaryButton(
            label: l.embassyAppRefresh,
            icon: LineIconGlyph.refresh,
            onPressed: () => _loadJobs(),
          ),
        ),
        const Gap(AppSpacing.x12),
        if (pending == null && _inbox.error == null)
          const ModuleStateView(kind: ModuleStateKind.loading, eyebrow: '')
        else if (_inbox.error == null &&
            pending != null &&
            pending.isEmpty &&
            _inbox.before == null)
          ModuleStateView(
            kind: ModuleStateKind.empty,
            eyebrow: l.embassyLjTabInbox,
            message: l.embassyInboxEmpty,
            showMark: false,
          ),
      ],
    );
    return [
      SliverToBoxAdapter(child: controls),
      if (pending != null && pending.isNotEmpty)
        SliverList.builder(
          itemCount: pending.length,
          itemBuilder: (_, index) {
            final job = pending[index];
            return NodeJobInboxRow(
              key: ValueKey('inbox-${job.id}'),
              job: job,
              isOfficer: isOfficer,
              busy: _decidingJobId != null,
              onApprove: () => _decideInboundJob(job, approve: true),
              onReject: () => _decideInboundJob(job, approve: false),
            );
          },
        ),
      if (_inbox.before != null) _more(_inbox),
    ];
  }

  final _policyPeer = TextEditingController();
  final _policyTool = TextEditingController();
  String _mode = 'approve';
  bool _writing = false;
  String? _policyNotice;
  List<EmbassyPolicy>? _policies;
  NodeError? _policyError;
  NodeError? _writeError;
  bool _loadingPolicies = false;
  int _policyRequest = 0;
  String? _policySuccess;
  Future<void> _loadPolicies() async {
    final session = NodeScope.of(context).session;
    if (!session.roles.contains(NodeRole.operator)) return;
    final request = ++_policyRequest;
    setState(() {
      _loadingPolicies = true;
      _policyError = null;
    });
    final result = await session.api.policies();
    if (mounted && request == _policyRequest) {
      setState(() {
        _loadingPolicies = false;
        _policyError = result.error;
        if (result.ok) _policies = result.data;
      });
    }
  }

  Future<void> _writePolicy([EmbassyPolicy? rule]) async {
    if (_writing) return;
    setState(() {
      _policySuccess = null;
      _writeError = null;
    });
    final peer = _policyPeer.text.trim(), tool = _policyTool.text.trim();
    final l = context.l10n;
    if (rule == null && (!isPolicyPeer(peer) || !isPolicyTool(tool))) {
      setState(
        () => _policyNotice = !isPolicyPeer(peer)
            ? l.embassyPolicyPeerInvalid
            : l.embassyPolicyToolInvalid,
      );
      return;
    }
    if (rule != null &&
        !await ConfirmDialog.show(
          context,
          title: l.embassyPolicyDeleteTitle,
          message: l.embassyPolicyDeleteBody(rule.peer, rule.tool),
          confirmLabel: l.commonDelete,
          cancelLabel: l.commonCancel,
          isDestructive: true,
        )) {
      return;
    }
    if (!mounted) return;
    setState(() {
      _writing = true;
      _policyNotice = null;
    });
    final api = NodeScope.of(context).session.api;
    final result = rule == null
        ? await api.putPolicy(peer, tool, _mode)
        : await api.deletePolicy(rule.id);
    if (!mounted) return;
    setState(() {
      _writing = false;
      _writeError = result.error;
      if (result.ok) {
        _policySuccess =
            rule == null ? l.embassyPolicySaved : l.embassyPolicyDeleted;
      }
    });
    if (result.ok) await _loadPolicies();
  }

  List<Widget> _policySlivers(BuildContext context) {
    final l = context.l10n;
    String label(String mode) =>
        mode == 'deny' ? l.embassyPolicyModeDeny : l.embassyPolicyModeApprove;
    return [
      SliverToBoxAdapter(
        child: ModuleSection(
          label: l.embassyPolicyAddTitle,
          trailing: TextLinkButton(
            label: l.embassyAppRefresh,
            onPressed: _loadingPolicies || _writing ? null : _loadPolicies,
          ),
          child: Column(
            crossAxisAlignment: CrossAxisAlignment.stretch,
            children: [
              Text(l.embassyPoliciesBlurb),
              const Gap(AppSpacing.x12),
              LayoutBuilder(
                builder: (context, box) {
                  final mobile = AppBreakpoints.isMobile(
                    box.maxWidth / MediaQuery.textScalerOf(context).scale(1),
                  );
                  double cap(double preferred) =>
                      mobile ? box.maxWidth : preferred.clamp(0, box.maxWidth);
                  return Wrap(
                    spacing: AppSpacing.x12,
                    runSpacing: AppSpacing.x12,
                    crossAxisAlignment: WrapCrossAlignment.center,
                    children: [
                      SizedBox(
                        width: cap(240),
                        child: EmbassyField(
                          controller: _policyPeer,
                          label: l.embassyPolicyPeerLabel,
                          hint: l.embassyPolicyPeerHint,
                          enabled: !_writing,
                        ),
                      ),
                      SizedBox(
                        width: cap(220),
                        child: EmbassyField(
                          controller: _policyTool,
                          label: l.embassyPolicyToolLabel,
                          hint: l.embassyPolicyToolHint,
                          enabled: !_writing,
                        ),
                      ),
                      SizedBox(
                        width: cap(210),
                        child: EmbassyDropdown<String>(
                          label: l.embassyPolicyModeLabel,
                          value: _mode,
                          items: EmbassyPolicy.modes,
                          itemLabel: label,
                          onChanged: _writing
                              ? null
                              : (v) => setState(() => _mode = v ?? _mode),
                        ),
                      ),
                      PrimaryButton(
                        label: l.embassyPolicySave,
                        isLoading: _writing,
                        onPressed: _writing ? null : () => _writePolicy(),
                      ),
                    ],
                  );
                },
              ),
              if (_writeError != null) ...[
                const Gap(AppSpacing.x12),
                EmbassyErrorNote(_writeError!),
              ],
              if (_policySuccess != null) ...[
                const Gap(AppSpacing.x12),
                Semantics(
                  liveRegion: true,
                  child: InlineNote(_policySuccess!, tone: NoteTone.ok),
                ),
              ],
              if (_policyNotice != null) ...[
                const Gap(AppSpacing.x12),
                InlineNote(_policyNotice!, tone: NoteTone.error),
              ],
              const Gap(AppSpacing.x12),
              if (_loadingPolicies)
                const ModuleStateView(
                  kind: ModuleStateKind.loading,
                  eyebrow: '',
                  skeletonRows: 2,
                )
              else if (_policyError != null)
                EmbassyErrorNote(_policyError!, onRetry: _loadPolicies)
              else if (_policies?.isEmpty == true) ...[
                InlineNote(l.embassyPoliciesEmpty, tone: NoteTone.info),
              ],
            ],
          ),
        ),
      ),
      SliverList.builder(
        itemCount: _policies?.length ?? 0,
        itemBuilder: (_, i) {
          final rule = _policies![i];
          return ListRow(
            adaptiveTrailing: true,
            key: ValueKey(rule.id),
            title: rule.tool,
            subtitle: '${rule.peer} · ${label(rule.mode)}',
            onTap: () {
              setState(() {
                _policyPeer.text = rule.peer;
                _policyTool.text = rule.tool;
                _mode = rule.mode;
              });
            },
            trailing: TextLinkButton(
              label: l.commonDelete,
              onPressed: _writing ? null : () => _writePolicy(rule),
            ),
          );
        },
      ),
    ];
  }

  @override
  Widget build(BuildContext context) {
    final l = context.l10n;
    final roles = NodeScope.of(context).session.roles;
    final isOperator = roles.contains(NodeRole.operator);
    final isOfficer = roles.contains(NodeRole.officer);

    return ModulePage(
      slivers: switch (_tab) {
        3 when isOperator => _policySlivers(context),
        _ => _buildInboxTab(context, isOfficer),
      },
      child: Column(
        crossAxisAlignment: CrossAxisAlignment.stretch,
        children: [
          ModulePageHeader(
            eyebrow: l.embassyNodeAppTitle,
            title: l.embassyNodeNavLinksJobs,
            subtitle: isOperator && isOfficer
                ? l.embassyLjLede
                : isOfficer
                    ? l.embassyOfficerInbox
                    : l.embassyOperatorInbox,
          ),
          ValueListenableBuilder<int?>(
            valueListenable: NodeScope.of(context).session.pendingJobCount,
            builder: (context, count, _) => AppTabs(
              revealSelected: true,
              tabs: [
                AppTab(
                  label: l.embassyLjTabInbox,
                  countLabel: pendingJobLabel(count),
                ),
                if (isOperator) AppTab(label: l.embassyTabPolicies),
              ],
              selected: _tab == 3 && isOperator ? 1 : 0,
              onChanged: (i) {
                final tab = const [2, 3][i];
                setState(() => _tab = tab);
                _loadActiveJobs();
                context.selectNodeTab(
                  '/links-jobs',
                  const ['inbox', 'policies'][i],
                );
                if (tab == 3) _loadPolicies();
              },
            ),
          ),
        ],
      ),
    );
  }
}
