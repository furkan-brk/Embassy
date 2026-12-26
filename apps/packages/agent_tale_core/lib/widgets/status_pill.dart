// Shared status pill — a small dot + uppercase label chip used for state
// badges across the app (mission status, wallet connected, toolset
// online/offline). Consolidates the ad-hoc `color-mix(color 14%)` background /
// `40%` border pattern from the design spec.

import 'package:agent_tale_core/tokens/ui.dart';
import 'package:agent_tale_core/utils/animations.dart';
import 'package:flutter/material.dart';

class StatusPill extends StatelessWidget {
  final String label;

  /// Accent that tints the background (14%), border (40%) and text/dot.
  final Color color;

  /// Show the leading status dot. Defaults to true.
  final bool showDot;

  /// Pulse the dot (e.g. "running"). Defaults to false.
  final bool pulse;

  const StatusPill({
    super.key,
    required this.label,
    required this.color,
    this.showDot = true,
    this.pulse = false,
  });

  @override
  Widget build(BuildContext context) {
    final c = context.colors;
    // Keep the label above 4.5:1 even on a hovered list row.
    final boostContrast =
        c.isDark ? color == c.error : color == c.warning || color == c.textM;
    final ink = boostContrast
        ? Color.alphaBlend(c.textH.withValues(alpha: .18), color)
        : color;
    return Semantics(
      label: label,
      container: true,
      excludeSemantics: true,
      child: Container(
        padding: const EdgeInsets.symmetric(
          horizontal: AppSpacing.x10,
          vertical: AppSpacing.x4,
        ),
        decoration: BoxDecoration(
          color: color.withValues(alpha: 0.14),
          borderRadius: BorderRadius.circular(AppRadius.sm),
          border: Border.all(color: color.withValues(alpha: 0.40)),
        ),
        child: Row(
          mainAxisSize: MainAxisSize.min,
          children: [
            if (showDot) ...[
              _Dot(color: color, pulse: pulse),
              const SizedBox(width: AppSpacing.x6),
            ],
            Flexible(
              child: Text(
                context.upper(label),
                style: context.text.labelSmall!.copyWith(
                  color: ink,
                  fontWeight: FontWeight.w700,
                  letterSpacing: 0.5,
                ),
              ),
            ),
          ],
        ),
      ),
    );
  }
}

class _Dot extends StatefulWidget {
  final Color color;
  final bool pulse;
  const _Dot({required this.color, required this.pulse});

  @override
  State<_Dot> createState() => _DotState();
}

class _DotState extends State<_Dot> with SingleTickerProviderStateMixin {
  AnimationController? _ctrl;

  @override
  void initState() {
    super.initState();
    if (widget.pulse) {
      _ctrl = AnimationController(
        vsync: this,
        duration: AppAnimations.pulseLoop,
      )..repeat(reverse: true);
    }
  }

  @override
  void dispose() {
    _ctrl?.dispose();
    super.dispose();
  }

  @override
  Widget build(BuildContext context) {
    final dot = Container(
      width: 7,
      height: 7,
      decoration: BoxDecoration(color: widget.color, shape: BoxShape.circle),
    );
    if (_ctrl == null) return dot;
    return FadeTransition(
      opacity: Tween(begin: 0.5, end: 1.0).animate(_ctrl!),
      child: dot,
    );
  }
}
