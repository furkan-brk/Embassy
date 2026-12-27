// Left menu of the standalone node app, drawn like Agent Tale's own sidebar:
// brand, node, page groups and the profile at the foot. It collapses to an icon
// rail; the shell keeps the state.
import 'package:agent_tale_core/agent_tale_core.dart';
import 'package:flutter/material.dart';

import '../common/node_design.dart';
import 'node_sidebar_foot.dart';

/// A page the signed-in wallet can open.
class NodeNavItem {
  const NodeNavItem({
    required this.path,
    required this.label,
    required this.icon,
  });
  final String path;
  final String label;
  final LineIconGlyph icon;
}

typedef NodeNavGroup = ({String title, List<NodeNavItem> items});

class NodeSidebar extends StatelessWidget {
  const NodeSidebar({
    super.key,
    required this.groups,
    required this.active,
    required this.collapsed,
    required this.homeLabel,
    required this.nodeName,
    required this.nodeSide,
    required this.nodeId,
    required this.waiting,
    required this.pendingCount,
    required this.onHome,
    required this.onNavigate,
    required this.foot,
  });

  final List<NodeNavGroup> groups;

  /// Path of the open page.
  final String active;
  final bool collapsed;
  final String homeLabel;
  final String nodeName;
  final String nodeSide;
  final String nodeId;

  /// Fires when a [pendingCount] may have changed.
  final Listenable waiting;
  final int? Function(String path) pendingCount;
  final VoidCallback onHome;
  final ValueChanged<String> onNavigate;
  final NodeSidebarFoot foot;

  static const double width = AppSizing.navSidebar;

  @override
  Widget build(BuildContext context) =>
      NodeDesign.shell(child: Builder(builder: _menu));

  Widget _menu(BuildContext context) {
    final w = collapsed ? AppSizing.navRail : width;
    return ClipRect(
      child: AnimatedContainer(
        duration: MediaQuery.disableAnimationsOf(context)
            ? Duration.zero
            : AppAnimations.collapse,
        curve: Curves.easeOut,
        width: w,
        // Laid out at its final width and clipped while the box animates,
        // so no text reflows on the way.
        child: OverflowBox(
          minWidth: 0,
          maxWidth: width,
          alignment: Alignment.topLeft,
          child: SizedBox(
            width: w,
            child: Semantics(
              container: true,
              explicitChildNodes: true,
              label: context.l10n.shellMainNav,
              child: Column(
                crossAxisAlignment: CrossAxisAlignment.stretch,
                children: [
                  _brand(),
                  _node(context),
                  Expanded(
                    child: ListenableBuilder(
                      listenable: waiting,
                      builder: (context, _) => _pages(context),
                    ),
                  ),
                  foot,
                ],
              ),
            ),
          ),
        ),
      ),
    );
  }

  Widget _brand() => ShellControl(
        onTap: onHome,
        semanticLabel: homeLabel,
        radius: 0,
        builder: (context, _) => Container(
          height: AppSizing.shellBar,
          padding:
              EdgeInsets.symmetric(horizontal: collapsed ? 0 : AppSpacing.x24),
          alignment: collapsed ? Alignment.center : Alignment.centerLeft,
          child: collapsed
              ? const BrandMark(product: BrandProduct.embassy)
              : const FittedBox(
                  fit: BoxFit.scaleDown,
                  child: BrandWordmark(
                    product: BrandProduct.embassy,
                    showMark: true,
                  ),
                ),
        ),
      );

  /// Which node this is; an icon with a tooltip on the rail.
  Widget _node(BuildContext context) {
    final c = context.colors;
    final icon = LineIcon(LineIconGlyph.db, color: c.textM, size: 18);
    if (collapsed) {
      final about = [
        nodeName,
        nodeSide,
        nodeId,
      ].where((part) => part.isNotEmpty).join('\n');
      return Tooltip(
        message: about,
        child: SizedBox(
          height: kShellRowHeight,
          child: Center(child: icon),
        ),
      );
    }
    return Padding(
      padding: const EdgeInsets.fromLTRB(
        AppSpacing.x24,
        0,
        AppSpacing.x24,
        AppSpacing.x12,
      ),
      child: Row(
        children: [
          icon,
          const Gap(AppSpacing.x12),
          Expanded(
            child: Column(
              crossAxisAlignment: CrossAxisAlignment.start,
              children: [
                if (nodeName.isNotEmpty)
                  Text(
                    nodeName,
                    maxLines: 1,
                    overflow: TextOverflow.ellipsis,
                    style: context.type.body.copyWith(
                      color: c.textH,
                      fontWeight: FontWeight.w600,
                    ),
                  ),
                if (nodeSide.isNotEmpty)
                  Text(nodeSide, style: context.type.small),
                Text(
                  nodeId,
                  overflow: TextOverflow.ellipsis,
                  style: context.type.monoSmall,
                ),
              ],
            ),
          ),
        ],
      ),
    );
  }

  Widget _pages(BuildContext context) => ListView(
        padding: const EdgeInsets.fromLTRB(
          AppSpacing.x12,
          AppSpacing.x4,
          AppSpacing.x12,
          AppSpacing.x12,
        ),
        children: [
          for (final (g, group) in groups.indexed) ...[
            if (g > 0) Gap(collapsed ? AppSpacing.x4 : AppSpacing.x16),
            if (collapsed && g > 0) const ShellGroupRule(),
            if (!collapsed && group.title.isNotEmpty)
              ShellGroupLabel(label: context.upper(group.title)),
            for (final (i, item) in group.items.indexed) ...[
              if (i > 0) const Gap(AppSpacing.x2),
              ShellNavTile(
                icon: item.icon,
                label: item.label,
                active: active == item.path,
                collapsed: collapsed,
                badgeCount: pendingCount(item.path),
                onTap: () => onNavigate(item.path),
              ),
            ],
          ],
        ],
      );
}
