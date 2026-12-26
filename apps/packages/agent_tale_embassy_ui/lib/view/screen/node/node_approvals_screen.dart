// Unified Approval queue (F-UI-13, F-UI-16, F-UI-18, SDD Fig 22):
// - Report approvals: paginated list of reports waiting for an Officer's
//   EIP-712 signature, live counter, and SSE refresh (strictly Officer-only).
// - Job approvals (K-14): inbound peer tool jobs waiting for Officer EIP-712
//   decisions, visible read-only to Operators.
import 'package:agent_tale_core/agent_tale_core.dart';
import 'package:flutter/foundation.dart';
import 'package:flutter/material.dart';

import '../../../model/node/node_approval_models.dart';
import '../../../model/node/node_models.dart';
import '../../../service/node/node_api_approvals.dart';
import '../../../service/node/node_event_stream.dart';
import '../../widget/node/embassy_error_note.dart';
import '../../widget/node/node_approval_widgets.dart';
import '../../widget/node/node_design.dart';
import '../../widget/node/node_devices_widgets.dart';
import '../../widget/node/node_feedback.dart';
import '../../widget/node/node_job_approvals_view.dart';
import '../../widget/node/node_link_terms.dart';
import '../../widget/node/node_scope.dart';
import '../../widget/node/node_shell.dart';

/// Events that change the pending approval queue.
class NodeApprovalsScreen extends StatefulWidget {
  const NodeApprovalsScreen({
    super.key,
    this.pageSize = 20,
    this.initialStatus = '',
    this.initialPage = 1,
    this.initialTab = 0,
    this.showPairDeviceAction = true,
    this.refreshTrigger,
  });
  final String initialStatus;
  final int pageSize;
  final int initialPage;

  /// `0` = Report approvals (Officer), `1` = Incoming job approvals (K-14).
  final int initialTab;

  /// Displays the "Pair mobile device" QR dialog action and web tabs on the
  /// Web dashboard. Disabled inside the Android mobile approver shell.
  final bool showPairDeviceAction;

  /// Optional external signal (e.g. zero-data FCM push arrival or notification
  /// tap in `main_mobile.dart`) that reloads the queue over the Officer's JWT.
  final ValueListenable<int>? refreshTrigger;

  @override
  State<NodeApprovalsScreen> createState() => _NodeApprovalsScreenState();
}

class _NodeApprovalsScreenState extends State<NodeApprovalsScreen> {
  final _jobsKey = GlobalKey<NodeJobApprovalsViewState>();
  final _jobsLoading = ValueNotifier<bool>(false);
  NodeApprovalPage? _page;
  NodeError? _error;
  bool _loading = false;
  late int _tab = widget.initialTab == 1 ? 1 : 0;
  late int _currentPage = widget.initialPage;
  int _request = 0;
  static const statuses = ['pending', 'approved', 'rejected'];
  late String _status = statuses.contains(widget.initialStatus)
      ? widget.initialStatus
      : 'pending';
  Map<String, String> get _filters => {
        if (_status != 'pending') 'status': _status,
        if (_currentPage > 1) 'page': '$_currentPage',
      };

  void _selectPage(int page) {
    // Asked for by hand: a repeated failure shows again.
    _error = null;
    _load(page);
    if (widget.showPairDeviceAction) {
      context.selectNodeList('/approvals', _filters);
    }
  }

  NodeLiveRefresher? _live;

  bool _isOfficer(BuildContext context) =>
      NodeScope.of(context).session.roles.contains(NodeRole.officer);

  bool _isOperator(BuildContext context) =>
      NodeScope.of(context).session.roles.contains(NodeRole.operator);

  int _effectiveTab(BuildContext context) {
    if (!widget.showPairDeviceAction) return 0;
    if (!_isOfficer(context) && _isOperator(context)) return 1;
    return _tab;
  }

  void _ensureReportsLoaded() {
    if (!_isOfficer(context)) return;
    if (_live == null) {
      _live = NodeLiveRefresher(
        stream: NodeScope.of(context).events,
        matches: isApprovalEvent,
        onRefresh: () => _load(_currentPage),
      );
      _load(_currentPage);
    } else if (_page == null && !_loading) {
      _load(_currentPage);
    }
  }

  @override
  void initState() {
    super.initState();
    widget.refreshTrigger?.addListener(_onExternalRefresh);
  }

  @override
  void didUpdateWidget(covariant NodeApprovalsScreen oldWidget) {
    super.didUpdateWidget(oldWidget);
    final nextTab = widget.initialTab == 1 ? 1 : 0;
    if (oldWidget.initialTab != widget.initialTab && nextTab != _tab) {
      _tab = nextTab;
      if (_effectiveTab(context) == 0) {
        _ensureReportsLoaded();
      }
    }
    if (widget.initialStatus != oldWidget.initialStatus &&
        (widget.initialStatus.isEmpty ? 'pending' : widget.initialStatus) !=
            _status) {
      _status = statuses.contains(widget.initialStatus)
          ? widget.initialStatus
          : 'pending';
      _page = null;
      if (_effectiveTab(context) == 0) _load(widget.initialPage);
    } else if (widget.initialPage != oldWidget.initialPage &&
        widget.initialPage != _currentPage &&
        _isOfficer(context) &&
        _effectiveTab(context) == 0) {
      _load(widget.initialPage);
    }
    if (oldWidget.refreshTrigger != widget.refreshTrigger) {
      oldWidget.refreshTrigger?.removeListener(_onExternalRefresh);
      widget.refreshTrigger?.addListener(_onExternalRefresh);
    }
  }

  void _onExternalRefresh() {
    if (!mounted || !_isOfficer(context) || _loading) return;
    if (_effectiveTab(context) == 0) _load(_currentPage);
  }

  @override
  void didChangeDependencies() {
    super.didChangeDependencies();
    if (_effectiveTab(context) == 0) {
      _ensureReportsLoaded();
    }
  }

  @override
  void dispose() {
    widget.refreshTrigger?.removeListener(_onExternalRefresh);
    _live?.cancel();
    _jobsLoading.dispose();
    super.dispose();
  }

  Future<void> _load(int page) async {
    final request = ++_request;
    setState(() {
      _loading = true;
      _currentPage = page;
    });
    final r = await NodeScope.of(context)
        .session
        .api
        .approvals(status: _status, page: page, size: widget.pageSize);
    if (!mounted || request != _request) return;
    if (r.ok &&
        page > 1 &&
        r.data!.items.isEmpty &&
        page > r.data!.totalPages) {
      final last = r.data!.totalPages;
      final target = last > 0 ? last : 1;
      if (ModalRoute.isCurrentOf(context) == true) {
        _selectPage(target);
      } else {
        await _load(target);
      }
      return;
    }
    final previous = _error;
    setState(() {
      _loading = false;
      _error = r.error;
      if (r.ok) _page = r.data;
      // The rows on screen are still the last page that loaded.
      _currentPage = _page?.page ?? _currentPage;
    });
    if (_page != null) {
      showEmbassyRefreshError(context, r.error, previous: previous);
    }
  }

  @override
  Widget build(BuildContext context) {
    final l = context.l10n;
    final c = context.colors;
    final session = NodeScope.of(context).session;
    final isOfficer = _isOfficer(context);
    final isOperator = _isOperator(context);
    final title = widget.showPairDeviceAction
        ? embassyText(context, 'Onaylar', 'Approvals')
        : l.embassyNodeNavApprovals;

    if (!isOfficer && (!widget.showPairDeviceAction || !isOperator)) {
      return ModulePage(
        maxWidth: AppSizing.pageMaxWide,
        child: Column(
          crossAxisAlignment: CrossAxisAlignment.stretch,
          children: [
            ModulePageHeader(
              eyebrow: '',
              title: title,
            ),
            const Gap(AppSpacing.x20),
            InlineNote(l.embassyAppOfficerOnly, tone: NoteTone.error),
          ],
        ),
      );
    }

    final activeTab = _effectiveTab(context);
    final page = _page;
    final statusLabels = [
      embassyText(context, 'Bekleyen', 'Pending'),
      embassyText(context, 'Onaylanan', 'Approved'),
      embassyText(context, 'Reddedilen', 'Rejected'),
    ];

    return ModulePage(
      maxWidth: AppSizing.pageMaxWide,
      child: Column(
        crossAxisAlignment: CrossAxisAlignment.stretch,
        children: [
          ModulePageHeader(
            eyebrow: '',
            title: title,
            // One line, the same for every filter: a longer lede would push the
            // tabs down when the filter changes.
            subtitle:
                activeTab == 1 ? l.embassyOfficerInbox : l.embassyAppQueueLede,
            actions: [
              if (activeTab == 0 && page != null && page.total > 0)
                NodeStatusLabel(
                  label: switch (_status) {
                    'approved' => l.embassyApprovedTotal(page.total),
                    'rejected' => l.embassyRejectedTotal(page.total),
                    _ => l.embassyAppQueueCount(page.total),
                  },
                  color: switch (_status) {
                    'approved' => c.success,
                    'rejected' => c.error,
                    _ => c.warning,
                  },
                ),
              if (activeTab == 0 && widget.showPairDeviceAction)
                SecondaryButton(
                  label: l.embassyDevicesPairButton,
                  icon: LineIconGlyph.link,
                  size: AppButtonSize.compact,
                  onPressed: () => NodePairDeviceDialog.show(
                    context,
                    api: session.api,
                  ),
                ),
              if (activeTab == 1)
                ValueListenableBuilder<bool>(
                  valueListenable: _jobsLoading,
                  builder: (context, jobsLoading, _) => SecondaryButton(
                    label: l.embassyAppRefresh,
                    icon: LineIconGlyph.refresh,
                    size: AppButtonSize.compact,
                    isLoading: jobsLoading,
                    onPressed: jobsLoading
                        ? null
                        : () => _jobsKey.currentState?.reload(),
                  ),
                )
              else
                SecondaryButton(
                  label: l.embassyAppRefresh,
                  icon: LineIconGlyph.refresh,
                  size: AppButtonSize.compact,
                  isLoading: _loading && page != null,
                  onPressed: _loading
                      ? null
                      : () {
                          // Asked for by hand: a repeated failure shows again.
                          _error = null;
                          _load(_currentPage);
                        },
                ),
            ],
          ),
          const Gap(AppSpacing.x20),
          if (widget.showPairDeviceAction && isOfficer) ...[
            ValueListenableBuilder<int?>(
              valueListenable: session.pendingJobCount,
              builder: (context, jobCount, _) => AppTabs(
                revealSelected: true,
                tabs: [
                  AppTab(label: l.embassyNodeNavApprovals),
                  AppTab(
                    label: l.embassyNodeNavLinksJobs,
                    countLabel: pendingJobLabel(jobCount),
                  ),
                ],
                selected: activeTab,
                onChanged: (i) {
                  if (_tab == i) return;
                  setState(() => _tab = i);
                  if (i == 0) {
                    _ensureReportsLoaded();
                    context.selectNodeList('/approvals', _filters);
                  } else {
                    context.selectNodeTab('/approvals', 'jobs');
                  }
                },
              ),
            ),
            const Gap(AppSpacing.x12),
          ],
          if (activeTab == 1)
            NodeJobApprovalsView(
              key: _jobsKey,
              loadingListenable: _jobsLoading,
            )
          else ...[
            if (widget.showPairDeviceAction) ...[
              Wrap(
                spacing: AppSpacing.x8,
                runSpacing: AppSpacing.x8,
                children: [
                  for (var i = 0; i < statuses.length; i++)
                    AppChip(
                      label: statusLabels[i],
                      selected: _status == statuses[i],
                      onTap: () {
                        if (_status == statuses[i]) return;
                        _status = statuses[i];
                        _page = null;
                        _selectPage(1);
                      },
                    ),
                ],
              ),
              const Gap(AppSpacing.x12),
            ],
            if (_error != null && page == null)
              EmbassyErrorNote(
                _error!,
                onRetry: () => _load(_currentPage),
              ),
            if (page == null && _error == null)
              const ModuleStateView(kind: ModuleStateKind.loading, eyebrow: '')
            else if (page != null && page.items.isEmpty)
              ModuleStateView(
                kind: ModuleStateKind.empty,
                eyebrow: l.embassyNodeNavApprovals,
                message: _status == 'pending'
                    ? l.embassyAppQueueEmpty
                    : l.embassyNodeFilteredEmpty,
                showMark: false,
              )
            else if (page != null) ...[
              for (final report in page.items)
                NodeApprovalRow(
                  report: report,
                  onTap: () => context.pushNode(
                    context.nodeListPath(
                      '/approvals/${Uri.encodeComponent(report.id)}',
                      _filters,
                    ),
                  ),
                ),
              if (page.totalPages > 1 || page.page > 1 || page.hasMore) ...[
                const Gap(AppSpacing.x16),
                Wrap(
                  spacing: AppSpacing.x12,
                  runSpacing: AppSpacing.x8,
                  alignment: WrapAlignment.spaceBetween,
                  crossAxisAlignment: WrapCrossAlignment.center,
                  children: [
                    Text(
                      l.embassyAppPageStatus(
                        page.page,
                        page.totalPages,
                        page.total,
                      ),
                      style: context.type.small,
                    ),
                    Wrap(
                      spacing: AppSpacing.x8,
                      runSpacing: AppSpacing.x8,
                      children: [
                        SecondaryButton(
                          label: l.embassyAppPrevPage,
                          size: AppButtonSize.compact,
                          onPressed: !_loading && page.page > 1
                              ? () => _selectPage(page.page - 1)
                              : null,
                        ),
                        SecondaryButton(
                          label: l.embassyAppNextPage,
                          size: AppButtonSize.compact,
                          onPressed: !_loading && page.hasMore
                              ? () => _selectPage(page.page + 1)
                              : null,
                        ),
                      ],
                    ),
                  ],
                ),
              ],
            ],
          ],
        ],
      ),
    );
  }
}
