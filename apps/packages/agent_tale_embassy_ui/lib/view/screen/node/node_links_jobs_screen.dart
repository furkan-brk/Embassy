// Job approvals (F-UI-16, K-14): Officer EIP-712 decisions on inbound jobs,
// with live SSE updates (`job.status`). Tool links moved to Tools, sent remote
// jobs to Jobs, and per-peer policies to Policies.
import 'dart:async';

import 'package:agent_tale_core/agent_tale_core.dart';
import 'package:flutter/material.dart';

import '../../../model/embassy_models.dart';
import '../../../model/node/node_links_jobs_models.dart';
import '../../../model/node/node_models.dart';
import '../../../service/node/node_api_links_jobs.dart';
import '../../widget/embassy/embassy_shared.dart';
import '../../widget/node/embassy_error_note.dart';
import '../../widget/node/node_link_terms.dart';
import '../../widget/node/node_links_jobs_widgets.dart';
import '../../widget/node/node_scope.dart';
import '../../widget/node/node_shell.dart';

class NodeLinksJobsScreen extends StatefulWidget {
  const NodeLinksJobsScreen({super.key});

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
  // Officer job inbox state
  final _inbox = _JobFeed();
  NodeError? _decisionError;

  // Officer inbox approval state (K-14)
  int? _decidingJobId;
  String _inboxNotice = '';

  StreamSubscription<NodeEvent>? _sub;
  StreamSubscription<void>? _reconnectSub;
  Timer? _debounce;

  void _scheduleRefresh() {
    _debounce?.cancel();
    _debounce = Timer(const Duration(seconds: 1), () {
      if (mounted) _loadJobs();
    });
  }

  @override
  void didChangeDependencies() {
    super.didChangeDependencies();
    if (_sub == null) {
      final stream = NodeScope.of(context).events;
      _sub = stream.events.listen((e) {
        if (!isJobEvent(e)) return;
        _scheduleRefresh();
      });
      _reconnectSub = stream.reconnected.listen((_) => _scheduleRefresh());
      _loadJobs();
    }
  }

  @override
  void dispose() {
    _sub?.cancel();
    _reconnectSub?.cancel();
    _debounce?.cancel();
    super.dispose();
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

  List<Widget> _buildInboxSlivers(BuildContext context, bool isOfficer) {
    final l = context.l10n;
    final pending = _inbox.rows;
    final controls = ModuleSection(
      label: l.embassyLjTabInbox,
      trailing: ValueListenableBuilder<int?>(
        valueListenable: NodeScope.of(context).session.pendingJobCount,
        builder: (context, count, _) {
          final badge = pendingJobLabel(count);
          return Row(
            mainAxisSize: MainAxisSize.min,
            children: [
              if (badge != null) ...[
                Text(badge, style: context.type.small),
                const Gap(AppSpacing.x12),
              ],
              TextLinkButton(
                label: l.embassyAppRefresh,
                onPressed: _inbox.loading ? null : () => _loadJobs(),
              ),
            ],
          );
        },
      ),
      child: Column(
        crossAxisAlignment: CrossAxisAlignment.stretch,
        children: [
          if (!isOfficer)
            InlineNote(l.embassyLjOfficerOnlyDecide, tone: NoteTone.info),
          if (_inboxNotice.isNotEmpty)
            InlineNote(_inboxNotice, tone: NoteTone.ok),
          if (_decisionError != null) EmbassyErrorNote(_decisionError!),
          if (_inbox.legacy && _inbox.before != null)
            InlineNote(l.embassyJobsLegacy),
          if (_inbox.error != null) EmbassyErrorNote(_inbox.error!),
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
      ),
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

  @override
  Widget build(BuildContext context) {
    final l = context.l10n;
    final isOfficer =
        NodeScope.of(context).session.roles.contains(NodeRole.officer);

    return ModulePage(
      slivers: _buildInboxSlivers(context, isOfficer),
      child: ModulePageHeader(
        eyebrow: l.embassyNodeAppTitle,
        title: l.embassyNodeNavLinksJobs,
        subtitle: isOfficer
            ? l.embassyOfficerInbox
            : embassyText(
                context,
                'Bekleyen gelen iş onaylarını inceleyin.',
                'Review pending incoming job approvals.',
              ),
      ),
    );
  }
}
