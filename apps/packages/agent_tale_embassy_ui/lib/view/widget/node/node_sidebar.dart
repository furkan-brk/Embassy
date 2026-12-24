// Left menu of the standalone node app: brand, node card, page groups and the
// profile at the foot. It collapses to an icon rail; the shell keeps the state.
import 'package:agent_tale_core/agent_tale_core.dart';
import 'package:flutter/material.dart';

import 'node_design.dart';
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
    required this.pendingLabel,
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

  /// Fires when a [pendingLabel] may have changed.
  final Listenable waiting;
  final String? Function(String path) pendingLabel;
  final VoidCallback onHome;
  final ValueChanged<String> onNavigate;
  final NodeSidebarFoot foot;

  static const double width = 236;

  @override
  Widget build(BuildContext context) {
    final c = context.colors;
    final theme = Theme.of(context);
    final w = collapsed ? AppSizing.navRail : width;
    // The shared shell controls read the shell tokens; here they take the
    // node's own surface colours.
    final colors = c.copyWith(
      shellBg: c.surface,
      shellRaised: c.card2,
      shellHover: c.card2,
      shellHairline: c.hairline,
      onShell: c.textH,
      onShellMuted: c.textM,
      shellAccent: c.primaryText,
      shellDanger: c.error,
    );
    return Theme(
      data: theme.copyWith(
        extensions: [
          for (final x in theme.extensions.values)
            if (x is! AppColors) x,
          colors,
        ],
      ),
      child: ClipRect(
        child: AnimatedContainer(
          duration: MediaQuery.disableAnimationsOf(context)
              ? Duration.zero
              : AppAnimations.collapse,
          curve: Curves.easeOut,
          width: w,
          color: c.surface,
          foregroundDecoration: BoxDecoration(
            border: Border(right: BorderSide(color: c.hairline)),
          ),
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
                    _brand(context),
                    _nodeCard(context),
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
      ),
    );
  }

  Widget _brand(BuildContext context) => Padding(
        padding: EdgeInsets.all(collapsed ? AppSpacing.x12 : AppSpacing.x16),
        child: Semantics(
          button: true,
          label: homeLabel,
          child: AppFocusRing(
            radius: AppRadius.sm,
            onTap: onHome,
            child: Padding(
              padding: const EdgeInsets.all(AppSpacing.x4),
              child: Align(
                alignment: collapsed ? Alignment.center : Alignment.centerLeft,
                child: collapsed
                    ? const BrandMark(product: BrandProduct.embassyTail)
                    : const FittedBox(
                        fit: BoxFit.scaleDown,
                        child: BrandWordmark(
                          product: BrandProduct.embassyTail,
                          showMark: true,
                        ),
                      ),
              ),
            ),
          ),
        ),
      );

  Widget _nodeCard(BuildContext context) {
    final c = context.colors;
    final icon = LineIcon(LineIconGlyph.db, color: c.textM, size: 18);
    if (collapsed) {
      final about = [nodeName, nodeSide, nodeId]
          .where((part) => part.isNotEmpty)
          .join('\n');
      return Tooltip(
        message: about,
        child: SizedBox(height: kShellRowHeight, child: Center(child: icon)),
      );
    }
    return Padding(
      padding: const EdgeInsets.symmetric(horizontal: AppSpacing.x12),
      child: NodePanel(
        padding: AppSpacing.x12,
        child: Row(
          children: [
            icon,
            const Gap(AppSpacing.x8),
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
      ),
    );
  }

  Widget _pages(BuildContext context) => ListView(
        padding: const EdgeInsets.all(AppSpacing.x12),
        children: [
          for (final (i, group) in groups.indexed) ...[
            if (collapsed && i > 0)
              const Padding(
                padding: EdgeInsets.symmetric(vertical: AppSpacing.x8),
                child: HairlineRule(),
              ),
            if (!collapsed && group.title.isNotEmpty)
              Padding(
                padding: const EdgeInsets.fromLTRB(
                  AppSpacing.x12,
                  AppSpacing.x20,
                  AppSpacing.x4,
                  AppSpacing.x8,
                ),
                child: Text(
                  context.upper(group.title),
                  style: context.type.micro,
                ),
              ),
            for (final item in group.items) _row(context, item),
          ],
        ],
      );

  Widget _row(BuildContext context, NodeNavItem item) {
    final c = context.colors;
    final selected = active == item.path;
    final count = pendingLabel(item.path);
    final color = selected ? c.primaryText : c.textB;
    final icon = LineIcon(item.icon, size: 19, color: color);
    return ShellControl(
      onTap: () => onNavigate(item.path),
      semanticLabel: count == null ? item.label : '${item.label}, $count',
      selected: selected,
      tooltip: collapsed ? item.label : null,
      radius: AppRadius.sm,
      builder: (context, s) => AnimatedContainer(
        duration: AppAnimations.hoverDuration,
        curve: AppAnimations.hoverCurve,
        width: double.infinity,
        constraints: const BoxConstraints(minHeight: kShellRowHeight),
        padding: EdgeInsets.symmetric(
          horizontal: collapsed ? 0 : AppSpacing.x12,
          vertical: AppSpacing.x4,
        ),
        decoration: BoxDecoration(
          color: selected
              ? c.primary.withValues(alpha: 0.09)
              : (s.lit ? c.shellHover : AppColors.transparent),
          borderRadius: BorderRadius.circular(AppRadius.sm),
        ),
        child: collapsed
            ? SizedBox(
                height: AppSpacing.x32,
                child: Stack(
                  alignment: Alignment.center,
                  children: [
                    icon,
                    if (count != null)
                      Positioned(
                        top: 0,
                        right: AppSpacing.x2,
                        child: ShellCountPill(text: count),
                      ),
                  ],
                ),
              )
            : Row(
                children: [
                  icon,
                  const Gap(AppSpacing.x10),
                  Expanded(
                    child: Text(
                      item.label,
                      style: context.type.small.copyWith(
                        fontWeight: FontWeight.w600,
                        color: color,
                      ),
                    ),
                  ),
                  if (count != null)
                    Text(
                      count,
                      style: context.type.small.copyWith(color: color),
                    ),
                ],
              ),
      ),
    );
  }
}
