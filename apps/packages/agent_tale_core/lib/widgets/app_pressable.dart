// A tappable whose look depends on hover — pill buttons, chips, nav rows,
// selectable list rows — without each caller wiring its own MouseRegion +
// setState (ratchet `hand-hover`) or GestureDetector (`raw-gesture-tap`).
// Tap, Enter / Space and the keyboard focus ring come from [AppFocusRing];
// this widget adds the hover state and the button semantics, and hands both
// to [builder].

import 'package:agent_tale_core/tokens/ui.dart';
import 'package:agent_tale_core/widgets/app_focus_ring.dart';
import 'package:flutter/material.dart';

typedef AppPressableBuilder = Widget Function(
  BuildContext context,
  bool hovered,
);

class AppPressable extends StatefulWidget {
  /// Null disables the control (not focusable, no hover, no click).
  final VoidCallback? onTap;
  final FocusNode? focusNode;
  final AppPressableBuilder builder;

  /// Corner radius of the drawn child; the focus ring follows it.
  final double radius;

  /// Focus ring colour, width and gap — see [AppFocusRing].
  final Color? ringColor;
  final double ringWidth;
  final double ringGap;

  /// Accessible name; null lets the child's text speak.
  final String? semanticLabel;

  /// Announced as selected / pressed (toggle chips, the current nav row).
  final bool? selected;

  /// False for a link-like control (announced as a link, not a button).
  final bool button;

  const AppPressable({
    super.key,
    required this.onTap,
    this.focusNode,
    required this.builder,
    this.radius = AppRadius.md,
    this.ringColor,
    this.ringWidth = kFocusRingWidth,
    this.ringGap = kFocusRingGap,
    this.semanticLabel,
    this.selected,
    this.button = true,
  });

  @override
  State<AppPressable> createState() => _AppPressableState();
}

class _AppPressableState extends State<AppPressable> {
  bool _hovered = false;

  void _hover(bool v) {
    if (_hovered != v) setState(() => _hovered = v);
  }

  @override
  Widget build(BuildContext context) {
    final enabled = widget.onTap != null;
    return Semantics(
      button: widget.button,
      link: !widget.button,
      enabled: enabled,
      selected: widget.selected,
      label: widget.semanticLabel,
      child: MouseRegion(
        onEnter: (_) => _hover(true),
        onExit: (_) => _hover(false),
        child: AppFocusRing(
          focusNode: widget.focusNode,
          onTap: widget.onTap,
          radius: widget.radius,
          color: widget.ringColor,
          ringWidth: widget.ringWidth,
          ringGap: widget.ringGap,
          child: widget.builder(context, enabled && _hovered),
        ),
      ),
    );
  }
}
