// The one keyboard-focus language for custom tappables (chips, tab pills,
// toggles, top-bar chips). A bare GestureDetector is never reached by Tab, so
// these controls were mouse-only. AppFocusRing makes the child focusable,
// activates it on Enter / Space, and draws a 2px gold ring 2px outside it —
// only while the user navigates by keyboard, never on a mouse click.
//
// Material buttons get the same ring through `_focusSide` in app_buttons.dart;
// HoverCard and ListRow keep their own (lift / fill) focus treatment.

import 'dart:math' as math;

import 'package:agent_tale_core/tokens/ui.dart';
import 'package:agent_tale_core/utils/animations.dart';
import 'package:flutter/material.dart';

/// Ring thickness and its gap from the child's edge.
const double kFocusRingWidth = 2;
const double kFocusRingGap = 2;

class AppFocusRing extends StatefulWidget {
  /// Called on tap and on Enter / Space. Null disables the control: it is
  /// neither focusable nor clickable.
  final VoidCallback? onTap;
  final FocusNode? focusNode;

  /// Corner radius of the child; the ring follows it at [kFocusRingGap].
  final double radius;

  final MouseCursor? cursor;

  /// Ring colour; defaults to the content ring (`gold`). Pass `shellAccent`
  /// on shell surfaces, where the content ring would not show.
  final Color? color;

  /// Ring thickness; defaults to [kFocusRingWidth].
  final double ringWidth;

  /// Gap between the child's edge and the ring; defaults to [kFocusRingGap].
  /// A negative gap draws the ring inside the child (CSS `outline-offset`
  /// < 0): `-ringWidth` puts it flush inside the edge.
  final double ringGap;

  final Widget child;

  const AppFocusRing({
    super.key,
    required this.child,
    required this.onTap,
    this.focusNode,
    this.radius = AppRadius.md,
    this.cursor,
    this.color,
    this.ringWidth = kFocusRingWidth,
    this.ringGap = kFocusRingGap,
  });

  @override
  State<AppFocusRing> createState() => _AppFocusRingState();
}

class _AppFocusRingState extends State<AppFocusRing> {
  bool _focused = false;

  @override
  Widget build(BuildContext context) {
    final c = context.colors;
    final onTap = widget.onTap;
    final outset = widget.ringWidth + widget.ringGap;
    return FocusableActionDetector(
      focusNode: widget.focusNode,
      enabled: onTap != null,
      mouseCursor: widget.cursor ??
          (onTap != null ? SystemMouseCursors.click : MouseCursor.defer),
      onShowFocusHighlight: (v) => setState(() => _focused = v),
      actions: {
        ActivateIntent:
            CallbackAction<ActivateIntent>(onInvoke: (_) => onTap?.call()),
      },
      child: GestureDetector(
        onTap: onTap,
        child: Stack(
          clipBehavior: Clip.none,
          children: [
            widget.child,
            Positioned(
              left: -outset,
              top: -outset,
              right: -outset,
              bottom: -outset,
              // The ring has no text. Without IgnoreBaseline, a baseline-aligned
              // Row measured under IntrinsicHeight asks this childless box for
              // a dry baseline, which asserts on some Flutter versions
              // ("RenderDecoratedBox does not implement computeDryBaseline").
              child: IgnoreBaseline(
                child: IgnorePointer(
                  child: AnimatedOpacity(
                    opacity: _focused ? 1 : 0,
                    duration: AppAnimations.fast,
                    child: DecoratedBox(
                      decoration: BoxDecoration(
                        borderRadius: BorderRadius.circular(
                          math.max(0.0, widget.radius + outset),
                        ),
                        border: Border.all(
                          color: widget.color ?? c.gold,
                          width: widget.ringWidth,
                        ),
                      ),
                    ),
                  ),
                ),
              ),
            ),
          ],
        ),
      ),
    );
  }
}
