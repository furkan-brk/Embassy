// Shared loading-skeleton primitive — a rounded box with a highlight band
// sweeping across it, the Flutter equivalent of the design spec's `atshimmer`
// keyframe. Screens compose these into a card-shaped placeholder so the grid's
// geometry is visible while data loads, instead of a bare spinner.
//
// Self-animating on purpose: a skeleton is short-lived and callers should not
// have to own a ticker just to draw one.

import 'package:agent_tale_core/tokens/ui.dart';
import 'package:agent_tale_core/utils/animations.dart';
import 'package:flutter/material.dart';

class SkeletonBox extends StatefulWidget {
  final double? width;
  final double? height;

  /// Fraction of the parent's width, for bars that should scale with the card
  /// (e.g. a 75%-wide title placeholder). Ignored when [width] is set.
  final double? widthFactor;

  final double radius;

  /// Base surface. Defaults to the card tone; pass `context.colors.plate` for
  /// image/plate placeholders.
  final Color? base;

  const SkeletonBox({
    super.key,
    this.width,
    this.height,
    this.widthFactor,
    this.radius = AppRadius.xs,
    this.base,
  });

  @override
  State<SkeletonBox> createState() => _SkeletonBoxState();
}

class _SkeletonBoxState extends State<SkeletonBox>
    with SingleTickerProviderStateMixin {
  late final AnimationController _c = AnimationController(
    vsync: this,
    duration: AppAnimations.shimmerLoop,
  )..repeat();

  @override
  void dispose() {
    _c.dispose();
    super.dispose();
  }

  @override
  Widget build(BuildContext context) {
    final colors = context.colors;
    final base = widget.base ?? colors.card;
    final highlight = colors.hairline;

    Widget box = AnimatedBuilder(
      animation: _c,
      builder: (context, _) {
        // -1 → 2 keeps the band fully off-screen at both ends of the cycle, so
        // the sweep reads as a pass rather than a pulse.
        final t = _c.value * 3 - 1;
        return DecoratedBox(
          decoration: BoxDecoration(
            borderRadius: BorderRadius.circular(widget.radius),
            gradient: LinearGradient(
              begin: Alignment(t - 1, 0),
              end: Alignment(t + 1, 0),
              colors: [base, highlight, base],
            ),
          ),
        );
      },
    );

    if (widget.width != null || widget.height != null) {
      box = SizedBox(width: widget.width, height: widget.height, child: box);
    }
    if (widget.widthFactor != null) {
      box = SizedBox(
        height: widget.height,
        child: FractionallySizedBox(
          alignment: Alignment.centerLeft,
          widthFactor: widget.widthFactor,
          child: box,
        ),
      );
    }
    return ExcludeSemantics(child: box);
  }
}
