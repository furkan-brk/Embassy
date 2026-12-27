// Inbound remote tool job approvals (F-UI-16, K-14): Officer EIP-712
// decisions on inbound jobs (`GET /api/v1/jobs/approvals/pending`), with live
// SSE updates (`job.status`). Hosted inside the unified Approvals screen.
import 'dart:async';

import 'package:agent_tale_core/agent_tale_core.dart';
import 'package:flutter/material.dart';

import '../../../../model/embassy_models.dart';
import '../../../../model/node/node_links_jobs_models.dart';
import '../../../../model/node/node_models.dart';
import '../../../../service/node/node_api_links_jobs.dart';
import '../../embassy/embassy_shared.dart';
import '../common/embassy_error_note.dart';
import '../common/node_feedback.dart';
import '../shell/node_scope.dart';
import 'node_links_jobs_widgets.dart';

class _JobFeed {
  List<EmbassyJob>? rows;
  NodeError? error;
  int? before;
  int request = 0;
  int pages = 0;
  bool loading = false;
  bool legacy = false;
}

class NodeJobApprovalsView extends StatefulWidget {
  const NodeJobApprovalsView({super.key, this.loadingListenable});

  final ValueNotifier<bool>? loadingListenable;

  @override
  State<NodeJobApprovalsView> createState() => NodeJobApprovalsViewState();
}

class NodeJobApprovalsViewState extends State<NodeJobApprovalsView> {
  final _inbox = _JobFeed();
  int? _decidingJobId;

  StreamSubscription<NodeEvent>? _sub;
  StreamSubscription<void>? _reconnectSub;
  Timer? _debounce;

  Future<void> reload() => _loadJobs();

  void _setLoading(bool loading) {
    _inbox.loading = loading;
    final notifier = widget.loadingListenable;
    if (notifier == null || notifier.value == loading) return;
    WidgetsBinding.instance.addPostFrameCallback((_) {
      if (mounted && notifier.value != _inbox.loading) {
        notifier.value = _inbox.loading;
      }
    });
  }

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
    setState(() => _setLoading(true));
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
        // "Load more" was asked for: a repeated failure shows again.
        final previous = more ? null : feed.error;
        setState(() {
          _setLoading(false);
          feed.error = res.error;
        });
        if (feed.rows != null) {
          showEmbassyRefreshError(context, res.error, previous: previous);
        }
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
          _setLoading(false);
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
    NodeError? error;
    setState(() => _decidingJobId = job.id);
    final done = await runNodeJobDecision(
      context,
      job: job,
      approve: approve,
      reasonCode: choice.reasonCode,
      note: choice.note,
      onError: (e) => error = e,
    );
    if (!mounted) return;
    setState(() => _decidingJobId = null);
    final l = context.l10n;
    if (error case final e?) showEmbassyError(context, e);
    if (done != null) {
      final statusLabel = done.status.isNotEmpty
          ? jobStateLabel(context, done.status)
          : (approve ? l.embassyJobStateAccepted : l.embassyJobStateRejected);
      done.status == 'waiting_approval'
          ? AppSnackBar.info(context, l.embassyPendingOnChain)
          : AppSnackBar.success(
              context,
              l.embassyLjDecisionApplied(statusLabel),
            );
    }
    if (done != null || error?.status == 409) {
      setState(
        () => _inbox.rows =
            _inbox.rows?.where((row) => row.id != job.id).toList(),
      );
      await _loadJobs();
    }
  }

  @override
  Widget build(BuildContext context) {
    final l = context.l10n;
    final isOfficer =
        NodeScope.of(context).session.roles.contains(NodeRole.officer);
    final pending = _inbox.rows;

    return Column(
      crossAxisAlignment: CrossAxisAlignment.stretch,
      children: [
        if (!isOfficer)
          InlineNote(l.embassyLjOfficerOnlyDecide, tone: NoteTone.info),
        if (_inbox.legacy && _inbox.before != null)
          InlineNote(l.embassyJobsLegacy),
        if (_inbox.error != null && pending == null)
          EmbassyErrorNote(_inbox.error!, onRetry: _loadJobs),
        if (pending == null && _inbox.error == null)
          const ModuleStateView(kind: ModuleStateKind.loading, eyebrow: '')
        else if (pending != null && pending.isEmpty && _inbox.before == null)
          ModuleStateView(
            kind: ModuleStateKind.empty,
            eyebrow: '',
            message: l.embassyInboxEmpty,
            showMark: false,
          )
        else if (pending != null && pending.isNotEmpty) ...[
          for (final job in pending)
            NodeJobInboxRow(
              key: ValueKey('inbox-${job.id}'),
              job: job,
              isOfficer: isOfficer,
              busy: _decidingJobId != null,
              onApprove: () => _decideInboundJob(job, approve: true),
              onReject: () => _decideInboundJob(job, approve: false),
            ),
        ],
        if (_inbox.before != null) ...[
          const Gap(AppSpacing.x12),
          Align(
            alignment: Alignment.centerLeft,
            child: SecondaryButton(
              label: l.embassyLoadMore,
              onPressed: _inbox.loading ? null : () => _loadJobs(more: true),
            ),
          ),
        ],
      ],
    );
  }
}
