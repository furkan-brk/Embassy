// Top bar of the signed-in node app: the pages this wallet's roles open,
// live-updates state, the wallet and sign-out.
import 'package:agent_tale_core/agent_tale_core.dart';
import 'package:flutter/material.dart';

import '../../../model/node/node_models.dart';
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

class NodeShell extends StatelessWidget {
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
  Widget build(BuildContext context) {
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
          child: Wrap(
            crossAxisAlignment: WrapCrossAlignment.center,
            spacing: AppSpacing.x16,
            runSpacing: AppSpacing.x4,
            children: [
              Text(
                context.l10n.embassyNodeAppTitle,
                style: context.type.eyebrow,
              ),
              AppTabs(
                tabs: [
                  for (final p in pages)
                    AppTab(label: nodePageLabel(context, p.path)),
                ],
                selected: selected < 0 ? 0 : selected,
                onChanged: (i) => context.goNode(pages[i].path),
              ),
              NodeLiveStatus(stream: scope.events),
              Text(who, style: context.type.small),
              TextLinkButton(
                label: context.l10n.embassyNodeSignOut,
                onPressed: s.signOut,
              ),
              if (trailing != null) trailing!,
            ],
          ),
        ),
        NodeReconnectBanner(stream: scope.events),
        Expanded(child: child),
      ],
    );
  }
}
