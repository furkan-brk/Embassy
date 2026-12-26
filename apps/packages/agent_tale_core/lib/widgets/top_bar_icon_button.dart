// Boxed icon control for the app-chrome top bar (theme toggle, assistant,
// notifications). One widget so the three read as a set: same box, same hover.
//
// header-v2 mock: 40x40, `card2` fill inside a `border2` outline, radius `md`.
// Hover tints the glyph gold, switches the outline to `primary` and lays a
// soft primary ring around the box — the same ring recipe GlobalSearchField
// uses for its focused state, so every control in the row reacts identically.

import 'package:agent_tale_core/tokens/ui.dart';
import 'package:agent_tale_core/utils/animations.dart';
import 'package:agent_tale_core/widgets/line_icon.dart';
import 'package:flutter/material.dart';

class TopBarIconButton extends StatefulWidget {
  final LineIconGlyph glyph;

  /// Accessible name; also the hover tooltip. It reaches assistive tech as
  /// the semantics node's `tooltip` (IconButton's own Tooltip supplies it) on
  /// a node that is already `isButton` + tappable — so no extra
  /// Semantics(label:) wrapper, which would just announce the same words a
  /// second time.
  final String label;

  final VoidCallback onPressed;

  /// Optional overlay pinned just outside the box's top-right corner — the
  /// notification bell's unread badge. Drawn unclipped, so it may bleed past
  /// the 40x40 box exactly as the mock's `top:-5;right:-5` badge does.
  final Widget? badge;

  const TopBarIconButton({
    super.key,
    required this.glyph,
    required this.label,
    required this.onPressed,
    this.badge,
  });

  @override
  State<TopBarIconButton> createState() => _TopBarIconButtonState();
}

class _TopBarIconButtonState extends State<TopBarIconButton> {
  bool _hover = false;

  @override
  Widget build(BuildContext context) {
    final c = context.colors;
    final badge = widget.badge;

    return MouseRegion(
      cursor: SystemMouseCursors.click,
      onEnter: (_) => setState(() => _hover = true),
      onExit: (_) => setState(() => _hover = false),
      child: AnimatedContainer(
        duration: AppAnimations.hoverDuration,
        width: AppSizing.topBarControl,
        height: AppSizing.topBarControl,
        decoration: BoxDecoration(
          color: c.card2,
          borderRadius: BorderRadius.circular(AppRadius.md),
          border: Border.all(color: _hover ? c.primary : c.border2),
          boxShadow: _hover
              ? [
                  BoxShadow(
                    color: c.primary.withValues(alpha: 0.18),
                    spreadRadius: 3,
                  ),
                ]
              : null,
        ),
        child: Stack(
          clipBehavior: Clip.none,
          alignment: Alignment.center,
          children: [
            IconButton(
              icon: LineIcon(
                widget.glyph,
                color: _hover ? c.gold : c.textB,
                size: 18,
              ),
              // The box is already a 40x40 tap target; without this the
              // IconButton's own 48px Material target would inflate the row.
              padding: EdgeInsets.zero,
              tooltip: widget.label,
              onPressed: widget.onPressed,
              // The outer AnimatedContainer already draws the hover state
              // (border + glow); IconButton's own circular hover/splash
              // overlay would double up as a pale disc behind the icon.
              style: ButtonStyle(
                overlayColor: WidgetStateProperty.all(AppColors.transparent),
              ),
            ),
            if (badge != null)
              Positioned(
                top: -AppSpacing.x5,
                right: -AppSpacing.x5,
                child: badge,
              ),
          ],
        ),
      ),
    );
  }
}
