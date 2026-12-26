// One card language for every clickable grid card (Discover, Collection,
// Guilds, Tales, Reflexes): the same lift, frame and shadow on hover AND on
// keyboard focus, the same timing. Before this each card hand-rolled its own
// MouseRegion + AnimatedContainer with a slightly different lift (-2/-3),
// shadow and curve, and the InkWell-based ones had no hover at all.
//
// Neutral cards frame in `border` → `border2` and rise from the `sm` to the
// `md` shadow. Pass [accent] for agent cards: the frame tints with the accent
// and the hover shadow becomes a soft accent glow.

import 'package:agent_tale_core/tokens/ui.dart';
import 'package:agent_tale_core/utils/animations.dart';
import 'package:flutter/material.dart';

class HoverCard extends StatefulWidget {
  final VoidCallback? onTap;
  final Widget child;

  /// Inner padding. Null for cards whose content is edge-to-edge (a plate on
  /// top), which then rely on the clip for the rounded corners.
  final EdgeInsetsGeometry? padding;

  /// Tints the frame and turns the hover shadow into an accent glow.
  final Color? accent;

  /// Card surface; defaults to `card`.
  final Color? color;

  /// Accessible name for the whole card (it is announced as one button).
  final String? semanticLabel;

  /// Corner radius; defaults to [AppRadius.lg] (grid cards).
  final double radius;

  const HoverCard({
    super.key,
    required this.child,
    this.onTap,
    this.padding,
    this.accent,
    this.color,
    this.semanticLabel,
    this.radius = AppRadius.lg,
  });

  /// How far a card rises on hover / focus.
  static const double lift = 3;

  @override
  State<HoverCard> createState() => _HoverCardState();
}

class _HoverCardState extends State<HoverCard> {
  bool _hovered = false;
  bool _focused = false;

  @override
  Widget build(BuildContext context) {
    final c = context.colors;
    final raised = _hovered || _focused;
    final accent = widget.accent;
    final frame = accent != null
        ? accent.withValues(alpha: raised ? 0.6 : 0.24)
        : (raised ? c.border2 : c.border);
    final shadow = !raised
        ? AppShadows.sm(context)
        : accent != null
            ? [
                BoxShadow(
                  color: accent.withValues(alpha: 0.22),
                  blurRadius: 24,
                  offset: const Offset(0, 8),
                ),
              ]
            : AppShadows.md(context);

    final card = AnimatedContainer(
      duration: AppAnimations.hoverDuration,
      curve: AppAnimations.hoverCurve,
      transform: Matrix4.translationValues(0, raised ? -HoverCard.lift : 0, 0),
      padding: widget.padding,
      clipBehavior: Clip.antiAlias,
      decoration: BoxDecoration(
        color: widget.color ?? c.card,
        borderRadius: BorderRadius.circular(widget.radius),
        border: Border.all(color: frame),
        boxShadow: shadow,
      ),
      child: widget.child,
    );

    final onTap = widget.onTap;
    return Semantics(
      button: onTap != null,
      label: widget.semanticLabel,
      container: true,
      child: FocusableActionDetector(
        enabled: onTap != null,
        mouseCursor:
            onTap != null ? SystemMouseCursors.click : MouseCursor.defer,
        onShowFocusHighlight: (v) => setState(() => _focused = v),
        actions: {
          ActivateIntent:
              CallbackAction<ActivateIntent>(onInvoke: (_) => onTap?.call()),
        },
        // Hover through a plain MouseRegion: the detector's own hover
        // highlight is gated on the focus highlight mode, which a mouse
        // move alone does not switch.
        child: MouseRegion(
          onEnter: (_) => setState(() => _hovered = true),
          onExit: (_) => setState(() => _hovered = false),
          child: GestureDetector(onTap: onTap, child: card),
        ),
      ),
    );
  }
}
