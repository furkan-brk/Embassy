// Top bar of the signed-in node app: the pages this wallet's roles open,
// live-updates state, the wallet and sign-out.
import 'package:agent_tale_core/agent_tale_core.dart';
import 'package:flutter/material.dart';

import '../../../model/node/node_links_jobs_models.dart';
import '../../../model/node/node_models.dart';
import '../../../service/node/node_event_stream.dart';
import '../../../service/node/node_session.dart';
import 'node_live_status.dart';
import 'node_role_labels.dart';
import 'node_scope.dart';

/// A page in the node app and the roles that open it (same matrix as the
/// gateway's rbac.go; the node enforces it, this only hides dead links).
class NodePage {
  const NodePage(this.path, this.roles);
  final String path;
  final Set<NodeRole> roles;

  bool openFor(Set<NodeRole> r) => roles.any(r.contains);
}

const kNodePages = [
  NodePage('/dashboard', {NodeRole.owner, NodeRole.operator}),
  NodePage('/tools', {NodeRole.operator}),
  NodePage('/approvals', {NodeRole.officer}),
  NodePage(
    '/agreements',
    {NodeRole.operator, NodeRole.officer, NodeRole.auditor},
  ),
  NodePage('/runs', {NodeRole.operator, NodeRole.officer, NodeRole.auditor}),
  NodePage('/delivery', {NodeRole.operator, NodeRole.officer}),
  NodePage('/links-jobs', {NodeRole.operator, NodeRole.officer}),
  NodePage('/audit', {
    NodeRole.owner,
    NodeRole.operator,
    NodeRole.officer,
    NodeRole.auditor,
  }),
  NodePage('/settings', {NodeRole.owner, NodeRole.operator}),
];

String nodePageLabel(BuildContext context, String path) {
  final l = context.l10n;
  return switch (path) {
    '/dashboard' => l.embassyNodeNavDashboard,
    '/tools' => l.embassyNodeNavTools,
    '/approvals' => l.embassyNodeNavApprovals,
    '/agreements' => l.embassyNodeNavAgreements,
    '/runs' => l.embassyNodeNavRuns,
    '/delivery' => l.embassyNodeNavDelivery,
    '/links-jobs' => l.embassyNodeNavLinksJobs,
    '/audit' => l.embassyNodeNavAudit,
    '/settings' => l.embassyNodeNavSettings,
    _ => path,
  };
}

String? pendingJobLabel(int? n) => n == null || n <= 0
    ? null
    : n > 99
        ? '99+'
        : '$n';

class NodeShell extends StatefulWidget {
  const NodeShell({
    super.key,
    required this.location,
    required this.child,
    this.trailing,
  });
  final String location;
  final Widget child;
  final Widget? trailing;

  @override
  State<NodeShell> createState() => _NodeShellState();
}

class _NodeShellState extends State<NodeShell> {
  NodeLiveRefresher? _live;
  NodeSession? _session;
  NodeEventStream? _events;
  String? _address;

  @override
  void didChangeDependencies() {
    super.didChangeDependencies();
    final scope = NodeScope.of(context);
    final session = scope.session;
    final allowed = kNodePages
        .firstWhere((p) => p.path == '/links-jobs')
        .openFor(session.roles);
    if (_session == session &&
        _events == scope.events &&
        _address == session.address &&
        allowed == (_live != null)) {
      return;
    }
    _live?.cancel();
    _live = null;
    _session = session;
    _address = session.address;
    _events = scope.events;
    if (allowed) {
      _live = NodeLiveRefresher(
        stream: scope.events,
        matches: isJobEvent,
        onRefresh: session.refreshPendingCount,
      );
      session.refreshPendingCount();
    }
  }

  @override
  void dispose() {
    _live?.cancel();
    super.dispose();
  }

  @override
  Widget build(BuildContext context) {
    final location = widget.location;
    final trailing = widget.trailing;
    final child = widget.child;
    final scope = NodeScope.of(context);
    final s = scope.session;
    final pages = [
      for (final p in kNodePages)
        if (p.openFor(s.roles)) p,
    ];
    final selected = pages.indexWhere(
      (p) =>
          location.startsWith(p.path) ||
          (p.path == '/delivery' &&
              (location.startsWith('/outbox') ||
                  location.startsWith('/inbound'))) ||
          (p.path == '/links-jobs' &&
              (location.startsWith('/links') ||
                  location.startsWith('/jobs'))) ||
          (p.path == '/settings' && location.startsWith('/officers')),
    );
    final c = context.colors;
    final who = '${shortAddress(s.address ?? '')} · '
        '${nodeRolesLabel(context, s.roles)}';
    return Column(
      crossAxisAlignment: CrossAxisAlignment.stretch,
      children: [
        Container(
          decoration: BoxDecoration(
            border: Border(bottom: BorderSide(color: c.hairline)),
          ),
          padding: const EdgeInsets.symmetric(horizontal: AppSpacing.x16),
          child: LayoutBuilder(
            builder: (context, box) {
              final compact = AppBreakpoints.isMedium(
                box.maxWidth / MediaQuery.textScalerOf(context).scale(1),
              );
              final l = context.l10n;
              return Column(
                crossAxisAlignment: CrossAxisAlignment.stretch,
                children: [
                  Padding(
                    padding:
                        const EdgeInsets.symmetric(vertical: AppSpacing.x4),
                    child: Row(
                      children: [
                        if (!compact) ...[
                          Text(
                            l.embassyNodeAppTitle,
                            style: context.type.eyebrow,
                          ),
                          const Gap(AppSpacing.x16),
                        ],
                        if (compact)
                          Expanded(
                            child: Align(
                              alignment: Alignment.centerLeft,
                              child: NodeLiveStatus(stream: scope.events),
                            ),
                          )
                        else
                          NodeLiveStatus(stream: scope.events),
                        const Gap(AppSpacing.x8),
                        if (compact) ...[
                          if (trailing != null) Flexible(child: trailing),
                          AppIconButton(
                            icon: LineIconGlyph.user,
                            tooltip: l.embassyNodeAccount,
                            size: AppIconButtonSize.lg,
                            onPressed: () => AppSheet.show<void>(
                              context,
                              builder: (ctx) => AppSheet(
                                title: l.embassyNodeAccount,
                                child: Column(
                                  crossAxisAlignment: CrossAxisAlignment.start,
                                  children: [
                                    SelectableText(
                                      s.address ?? '',
                                      style: context.type.mono,
                                    ),
                                    Text(
                                      nodeRolesLabel(
                                        context,
                                        s.roles,
                                      ),
                                      style: context.type.body,
                                    ),
                                    const Gap(AppSpacing.x16),
                                    TextLinkButton(
                                      label: l.embassyNodeSignOut,
                                      onPressed: () {
                                        Navigator.pop(ctx);
                                        s.signOut();
                                      },
                                    ),
                                  ],
                                ),
                              ),
                            ),
                          ),
                        ] else ...[
                          Expanded(
                            flex: 2,
                            child: Text(
                              who,
                              textAlign: TextAlign.end,
                              style: context.type.small,
                            ),
                          ),
                          const Gap(AppSpacing.x12),
                          TextLinkButton(
                            label: l.embassyNodeSignOut,
                            onPressed: s.signOut,
                          ),
                          if (trailing != null) Flexible(child: trailing),
                        ],
                      ],
                    ),
                  ),
                  ValueListenableBuilder<int?>(
                    valueListenable: s.pendingJobCount,
                    builder: (context, count, _) => AppTabs(
                      revealSelected: true,
                      tabs: [
                        for (final p in pages)
                          AppTab(
                            label: nodePageLabel(context, p.path),
                            countLabel: p.path == '/links-jobs'
                                ? pendingJobLabel(count)
                                : null,
                          ),
                      ],
                      selected: selected < 0 ? 0 : selected,
                      onChanged: (i) => context.goNode(pages[i].path),
                    ),
                  ),
                ],
              );
            },
          ),
        ),
        NodeReconnectBanner(stream: scope.events),
        Expanded(child: child),
      ],
    );
  }
}
