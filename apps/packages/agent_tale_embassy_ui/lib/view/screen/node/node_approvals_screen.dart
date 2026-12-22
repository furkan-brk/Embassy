// Approval queue (F-UI-13, F-UI-18, SDD Fig 22): paginated list of reports
// waiting for an Officer's EIP-712 signature, live counter, and SSE refresh.
// Strictly Officer-only (gateway rbac.go:439).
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
import '../../widget/node/node_link_terms.dart';
import '../../widget/node/node_scope.dart';

/// Events that change the pending approval queue.
bool isApprovalEvent(NodeEvent e) =>
    e.type.startsWith('report') || e.type == 'run.finished';

class NodeApprovalsScreen extends StatefulWidget {
  const NodeApprovalsScreen({
    super.key,
    this.pageSize = 20,
    this.initialStatus = '',
    this.initialPage = 1,
    this.showPairDeviceAction = true,
    this.refreshTrigger,
  });
  final String initialStatus;
  final int pageSize;
  final int initialPage;

  /// Displays the "Pair mobile device" QR dialog action for Officers on the
  /// Web dashboard. Disabled inside the Android mobile approver shell.
  final bool showPairDeviceAction;

  /// Optional external signal (e.g. zero-data FCM push arrival or notification
  /// tap in `main_mobile.dart`) that reloads the queue over the Officer's JWT.
  final ValueListenable<int>? refreshTrigger;

  @override
  State<NodeApprovalsScreen> createState() => _NodeApprovalsScreenState();
}

class _NodeApprovalsScreenState extends State<NodeApprovalsScreen> {
  NodeApprovalPage? _page;
  NodeError? _error;
  bool _loading = false;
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
    _load(page);
    if (widget.showPairDeviceAction) {
      context.selectNodeList('/approvals', _filters);
    }
  }

  NodeLiveRefresher? _live;

  bool _isOfficer(BuildContext context) =>
      NodeScope.of(context).session.roles.contains(NodeRole.officer);

  @override
  void initState() {
    super.initState();
    widget.refreshTrigger?.addListener(_onExternalRefresh);
  }

  @override
  void didUpdateWidget(covariant NodeApprovalsScreen oldWidget) {
    super.didUpdateWidget(oldWidget);
    if (widget.initialStatus != oldWidget.initialStatus &&
        (widget.initialStatus.isEmpty ? 'pending' : widget.initialStatus) !=
            _status) {
      _status = statuses.contains(widget.initialStatus)
          ? widget.initialStatus
          : 'pending';
      _page = null;
      _load(widget.initialPage);
    } else if (widget.initialPage != oldWidget.initialPage &&
        widget.initialPage != _currentPage &&
        _isOfficer(context)) {
      _load(widget.initialPage);
    }
    if (oldWidget.refreshTrigger != widget.refreshTrigger) {
      oldWidget.refreshTrigger?.removeListener(_onExternalRefresh);
      widget.refreshTrigger?.addListener(_onExternalRefresh);
    }
  }

  void _onExternalRefresh() {
    if (!mounted || !_isOfficer(context) || _loading) return;
    _load(_currentPage);
  }

  @override
  void didChangeDependencies() {
    super.didChangeDependencies();
    if (_live == null && _isOfficer(context)) {
      _live = NodeLiveRefresher(
        stream: NodeScope.of(context).events,
        matches: isApprovalEvent,
        onRefresh: () => _load(_currentPage),
      );
      _load(_currentPage);
    }
  }

  @override
  void dispose() {
    widget.refreshTrigger?.removeListener(_onExternalRefresh);
    _live?.cancel();
    super.dispose();
  }

  Future<void> _load(int page) async {
    final request = ++_request;
    setState(() {
      _loading = true;
      _error = null;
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
    setState(() {
      _loading = false;
      _error = r.error;
      if (r.ok) _page = r.data;
    });
  }

  @override
  Widget build(BuildContext context) {
    final l = context.l10n;
    final c = context.colors;
    if (!_isOfficer(context)) {
      return ModulePage(
        child: Column(
          crossAxisAlignment: CrossAxisAlignment.stretch,
          children: [
            ModulePageHeader(
              eyebrow: l.embassyNodeAppTitle,
              title: l.embassyNodeNavApprovals,
            ),
            InlineNote(l.embassyAppOfficerOnly, tone: NoteTone.error),
          ],
        ),
      );
    }

    final page = _page;
    return ModulePage(
      child: Column(
        crossAxisAlignment: CrossAxisAlignment.stretch,
        children: [
          ModulePageHeader(
            eyebrow: l.embassyNodeAppTitle,
            title: l.embassyNodeNavApprovals,
            subtitle: switch (_status) {
              'approved' => l.embassyApprovedLede,
              'rejected' => l.embassyRejectedLede,
              _ => l.embassyAppQueueLede,
            },
            actions: [
              if (page != null && page.total > 0)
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
              if (widget.showPairDeviceAction)
                SecondaryButton(
                  label: l.embassyDevicesPairButton,
                  icon: LineIconGlyph.link,
                  size: AppButtonSize.compact,
                  onPressed: () => NodePairDeviceDialog.show(
                    context,
                    api: NodeScope.of(context).session.api,
                  ),
                ),
              SecondaryButton(
                label: l.embassyAppRefresh,
                icon: LineIconGlyph.refresh,
                size: AppButtonSize.compact,
                isLoading: _loading && page != null,
                onPressed: _loading ? null : () => _load(_currentPage),
              ),
            ],
          ),
          if (widget.showPairDeviceAction) ...[
            AppTabs(
              tabs: [
                AppTab(label: embassyText(context, 'Bekleyen', 'Pending')),
                AppTab(label: embassyText(context, 'Onaylanan', 'Approved')),
                AppTab(label: embassyText(context, 'Reddedilen', 'Rejected')),
              ],
              selected: statuses.indexOf(_status),
              onChanged: (i) {
                _status = statuses[i];
                _page = null;
                _selectPage(1);
              },
            ),
            const Gap(AppSpacing.x12),
          ],
          if (_error != null) EmbassyErrorNote(_error!),
          if (page == null && _error == null)
            const ModuleStateView(kind: ModuleStateKind.loading, eyebrow: '')
          else if (_error == null && page != null && page.items.isEmpty)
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
      ),
    );
  }
}
