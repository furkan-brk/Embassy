// One entry of the side menu.
import 'package:agent_tale_core/agent_tale_core.dart';
import 'package:flutter/material.dart';

/// One navigation entry of the Kenar Notu shell (`KSidebar`), shared by the
/// desktop sidebar (expanded and collapsed rail) and the mobile "More" sheet.
///
/// 40px row, radius 10, icon 18 + label 14/500. Idle = transparent; hover =
/// `shellHover`; active = `shellRaised` fill inside a `shellHairline` edge with
/// a `shellAccent` icon. Optional mono "PLANNED" tag and a count badge (a dot
/// on the collapsed rail). Keyboard focus = the shell's inner accent ring.
///
/// Router-free on purpose (takes `active` + `onTap`), like [ShellBottomNav],
/// so it can be mounted in a plain VM widget test.
class ShellNavTile extends StatelessWidget {
  final LineIconGlyph icon;
  final String label;
  final bool active;
  final VoidCallback onTap;

  /// Icon-only rail tile (label moves to a tooltip).
  final bool collapsed;

  /// Tile height: [ShellNavTile.desktopHeight] on desktop,
  /// [ShellNavTile.touchHeight] in the touch sheet.
  final double height;

  /// Module not built yet — shows the mono "PLANNED" tag.
  final bool planned;

  /// Pending count; null or 0 = no badge. Pass only real counts.
  final int? badgeCount;

  const ShellNavTile({
    super.key,
    required this.icon,
    required this.label,
    required this.active,
    required this.onTap,
    this.collapsed = false,
    this.height = ShellNavTile.desktopHeight,
    this.planned = false,
    this.badgeCount,
  });

  /// One height for every sidebar entry, expanded or collapsed (design: 40).
  static const double desktopHeight = kShellRowHeight;

  /// Touch-friendly height for the mobile sheet (the 44px tap target).
  static const double touchHeight = AppSizing.minTapTarget;

  /// Diameter of the collapsed rail's badge dot (design: 7px + a 2px ring).
  static const double _dot = 7;
  static const double _dotRing = 2;

  @override
  Widget build(BuildContext context) {
    final c = context.colors;
    final l10n = context.l10n;
    final count = badgeCount ?? 0;
    final hasBadge = count > 0;
    final semantic = hasBadge
        ? l10n.shellNavBadgeSemantics(label, count)
        : (planned ? l10n.shellNavPlannedSemantics(label) : label);

    return ShellControl(
      onTap: onTap,
      semanticLabel: semantic,
      selected: active,
      tooltip: collapsed ? label : null,
      builder: (context, s) {
        final bg = active
            ? c.shellRaised
            : (s.lit ? c.shellHover : AppColors.transparent);
        final iconColor = active ? c.shellAccent : c.onShellMuted;
        final iconWidget = LineIcon(icon, size: 18, color: iconColor);
        return AnimatedContainer(
          duration: AppAnimations.navItemDuration,
          curve: AppAnimations.hoverCurve,
          height: height,
          // Collapsed: fill the rail slot. ShellControl's Stack hands its
          // child loose constraints, so without a width the tile shrank to
          // the 18px icon and sat top-left (narrow, off-centre highlight).
          width: collapsed ? double.infinity : null,
          padding:
              EdgeInsets.symmetric(horizontal: collapsed ? 0 : AppSpacing.x12),
          decoration: BoxDecoration(
            color: bg,
            borderRadius: BorderRadius.circular(AppRadius.md),
            border: Border.all(
              color: active ? c.shellHairline : AppColors.transparent,
            ),
          ),
          child: collapsed
              ? Stack(
                  clipBehavior: Clip.none,
                  alignment: Alignment.center,
                  children: [
                    Center(child: iconWidget),
                    if (hasBadge)
                      Positioned(
                        // Design: 7px dot at top/right 7 with a 2px ring in
                        // the shell colour (box-shadow) — the ring is drawn
                        // as the dot's border, so the box starts 2px earlier.
                        top: AppSpacing.x5,
                        right: AppSpacing.x5,
                        child: Container(
                          width: _dot + _dotRing * 2,
                          height: _dot + _dotRing * 2,
                          decoration: BoxDecoration(
                            color: c.shellAccent,
                            shape: BoxShape.circle,
                            border:
                                Border.all(color: c.shellBg, width: _dotRing),
                          ),
                        ),
                      ),
                  ],
                )
              : Row(
                  children: [
                    iconWidget,
                    const Gap(AppSpacing.x12),
                    Expanded(
                      child: Text(
                        label,
                        maxLines: 1,
                        overflow: TextOverflow.ellipsis,
                        style: context.text.labelLarge!.copyWith(
                          color: c.onShell,
                          fontWeight: FontWeight.w500,
                        ),
                      ),
                    ),
                    if (planned)
                      Text(
                        l10n.phaseTagPlanned.toUpperCase(),
                        maxLines: 1,
                        style: context.type.monoCaps.copyWith(
                          color: c.onShellMuted,
                          letterSpacing: 0.4,
                        ),
                      ),
                    if (hasBadge) ShellNavBadge(count: count),
                  ],
                ),
        );
      },
    );
  }
}

/// Count pill at the end of an expanded nav row (design: 20px, Steel fill,
/// Midnight mono 11).
class ShellNavBadge extends StatelessWidget {
  final int count;
  const ShellNavBadge({super.key, required this.count});

  @override
  Widget build(BuildContext context) {
    final c = context.colors;
    return Container(
      constraints: const BoxConstraints(
        minWidth: AppSpacing.x20,
        minHeight: AppSpacing.x20,
      ),
      padding: const EdgeInsets.symmetric(horizontal: AppSpacing.x6),
      decoration: BoxDecoration(
        color: c.shellAccent,
        borderRadius: BorderRadius.circular(AppRadius.pill),
      ),
      // The factors keep the pill at its own height inside a taller row.
      child: Center(
        widthFactor: 1,
        heightFactor: 1,
        child: Text(
          count > 99 ? '99+' : count.toString(),
          style: context.type.monoCaps
              .copyWith(color: c.shellBg, letterSpacing: 0),
        ),
      ),
    );
  }
}

/// Mono group heading above a run of [ShellNavTile]s (design: 11px Fira Code,
/// `padding: 8px 12px 6px`, muted). Spacing between groups is the parent's.
class ShellGroupLabel extends StatelessWidget {
  final String label;
  const ShellGroupLabel({super.key, required this.label});

  @override
  Widget build(BuildContext context) => Padding(
        padding: const EdgeInsets.fromLTRB(
          AppSpacing.x12,
          AppSpacing.x8,
          AppSpacing.x12,
          AppSpacing.x6,
        ),
        child: Text(
          label.toUpperCase(),
          maxLines: 1,
          overflow: TextOverflow.ellipsis,
          style: context.type.monoCaps
              .copyWith(color: context.colors.onShellMuted),
        ),
      );
}

/// Hairline between groups on the collapsed rail (design: 1px, margin 6 8).
class ShellGroupRule extends StatelessWidget {
  const ShellGroupRule({super.key});

  @override
  Widget build(BuildContext context) => Padding(
        padding: const EdgeInsets.symmetric(
          vertical: AppSpacing.x6,
          horizontal: AppSpacing.x8,
        ),
        child: SizedBox(
          height: 1,
          child: ColoredBox(color: context.colors.shellHairline),
        ),
      );
}
