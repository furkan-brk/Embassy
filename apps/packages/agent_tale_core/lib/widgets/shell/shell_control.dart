// The one interactive primitive of the Kenar Notu shell: every sidebar row,
// shell icon button and account-menu item is a ShellControl. It gives the
// control its keyboard focus (Tab, Enter / Space), its accessible name, an
// optional tooltip, and reports hover / press / focus to [builder] so each
// control paints its own fill.
//
// Focus ring: the design's `outline: 3px solid <accent>; outline-offset: -3px`
// — drawn INSIDE the control in `shellAccent`, because the content ring
// (`focusRing`, ink) disappears on the Midnight shell.

import 'package:agent_tale_core/agent_tale_core.dart';
import 'package:flutter/material.dart';

/// Ring thickness of a focused shell control (design: 3px outline).
const double kShellFocusRingWidth = 3;

/// Height of a shell row: nav item, search button, menu row (design: 40).
const double kShellRowHeight = 40;

/// Interaction state handed to [ShellControl.builder].
class ShellControlState {
  final bool hovered;
  final bool pressed;
  final bool focused;
  const ShellControlState({
    this.hovered = false,
    this.pressed = false,
    this.focused = false,
  });

  /// Pointer is over the control or pressing it — the "hover fill" moment.
  bool get lit => hovered || pressed;
}

class ShellControl extends StatefulWidget {
  /// Tap / Enter / Space. Null disables the control.
  final VoidCallback? onTap;

  /// Keyboard activation (Enter / Space) when it should differ from a tap —
  /// e.g. a menu button that also moves focus into its menu. Defaults to
  /// [onTap].
  final VoidCallback? onKeyActivate;

  /// Accessible name. The child's own text is excluded from semantics so the
  /// name is read once.
  final String semanticLabel;
  final bool? selected;

  /// Hover tooltip (collapsed rail items, icon-only buttons).
  final String? tooltip;

  /// Corner radius of the control; the focus ring follows it.
  final double radius;
  final FocusNode? focusNode;

  final Widget Function(BuildContext context, ShellControlState state) builder;

  const ShellControl({
    super.key,
    required this.onTap,
    required this.semanticLabel,
    required this.builder,
    this.onKeyActivate,
    this.selected,
    this.tooltip,
    this.radius = AppRadius.md,
    this.focusNode,
  });

  @override
  State<ShellControl> createState() => _ShellControlState();
}

class _ShellControlState extends State<ShellControl> {
  bool _hovered = false;
  bool _pressed = false;
  bool _focused = false;

  void _set({bool? hovered, bool? pressed, bool? focused}) {
    if (!mounted) return;
    setState(() {
      _hovered = hovered ?? _hovered;
      _pressed = pressed ?? _pressed;
      _focused = focused ?? _focused;
    });
  }

  @override
  Widget build(BuildContext context) {
    final c = context.colors;
    final onTap = widget.onTap;
    final enabled = onTap != null;
    final state = ShellControlState(
      hovered: _hovered && enabled,
      pressed: _pressed && enabled,
      focused: _focused,
    );

    Widget body = Stack(
      children: [
        widget.builder(context, state),
        Positioned.fill(
          child: IgnorePointer(
            child: AnimatedOpacity(
              opacity: _focused ? 1 : 0,
              duration: AppAnimations.fast,
              child: DecoratedBox(
                decoration: BoxDecoration(
                  borderRadius: BorderRadius.circular(widget.radius),
                  border: Border.all(
                    color: c.shellAccent,
                    width: kShellFocusRingWidth,
                  ),
                ),
              ),
            ),
          ),
        ),
      ],
    );

    body = FocusableActionDetector(
      enabled: enabled,
      focusNode: widget.focusNode,
      mouseCursor: enabled ? SystemMouseCursors.click : MouseCursor.defer,
      onShowHoverHighlight: (v) => _set(hovered: v),
      onShowFocusHighlight: (v) => _set(focused: v),
      actions: {
        ActivateIntent: CallbackAction<ActivateIntent>(
          onInvoke: (_) => (widget.onKeyActivate ?? onTap)?.call(),
        ),
      },
      child: GestureDetector(
        behavior: HitTestBehavior.opaque,
        onTapDown: enabled ? (_) => _set(pressed: true) : null,
        onTapUp: enabled ? (_) => _set(pressed: false) : null,
        onTapCancel: enabled ? () => _set(pressed: false) : null,
        onTap: onTap,
        child: body,
      ),
    );

    final tip = widget.tooltip;
    if (tip != null && tip.isNotEmpty) {
      body = Tooltip(
        message: tip,
        waitDuration: AppAnimations.tooltipWait,
        excludeFromSemantics: true,
        child: body,
      );
    }

    return Semantics(
      container: true,
      button: true,
      enabled: enabled,
      selected: widget.selected,
      label: widget.semanticLabel,
      onTap: onTap,
      excludeSemantics: true,
      child: body,
    );
  }
}

/// Square icon-only shell button (design: 44×44, radius 10): the search,
/// settings, bell, open/close-assistant controls. Idle = transparent (or a
/// hairline frame when [framed]), hover = `shellHover`.
class ShellIconButton extends StatelessWidget {
  final LineIconGlyph icon;

  /// Drawn in place of [icon], e.g. a brand mark.
  final Widget? mark;
  final String label;
  final VoidCallback? onTap;
  final Color? iconColor;
  final bool framed;

  /// The page this button opens is the current one; null for plain actions.
  final bool? selected;

  /// Overlay pinned in the box's top-right corner (the bell's unread pill).
  final Widget? badge;

  /// Show [label] as a hover tooltip too.
  final bool tooltip;

  const ShellIconButton({
    super.key,
    required this.icon,
    required this.label,
    required this.onTap,
    this.mark,
    this.iconColor,
    this.framed = false,
    this.selected,
    this.badge,
    this.tooltip = true,
  });

  static const double size = AppSizing.minTapTarget;

  @override
  Widget build(BuildContext context) {
    final c = context.colors;
    final b = badge;
    return ShellControl(
      onTap: onTap,
      semanticLabel: label,
      selected: selected,
      tooltip: tooltip ? label : null,
      builder: (context, s) => AnimatedContainer(
        duration: AppAnimations.hoverDuration,
        curve: AppAnimations.hoverCurve,
        width: size,
        height: size,
        decoration: BoxDecoration(
          color: selected ?? false
              ? c.shellRaised
              : (s.lit ? c.shellHover : AppColors.transparent),
          borderRadius: BorderRadius.circular(AppRadius.md),
          border: Border.all(
            color: framed ? c.shellHairline : AppColors.transparent,
          ),
        ),
        child: Stack(
          clipBehavior: Clip.none,
          alignment: Alignment.center,
          children: [
            mark ??
                LineIcon(
                  icon,
                  size: 18,
                  color: iconColor ??
                      (selected ?? false ? c.shellAccent : c.onShellMuted),
                ),
            if (b != null)
              Positioned(top: AppSpacing.x6, right: AppSpacing.x5, child: b),
          ],
        ),
      ),
    );
  }
}

/// The bell's unread pill on the shell (design: 16px, Bone on Midnight,
/// mono 10).
class ShellCountPill extends StatelessWidget {
  final String text;

  /// Fill and text; the shell's own ink by default.
  final Color? color;
  final Color? textColor;
  const ShellCountPill({
    super.key,
    required this.text,
    this.color,
    this.textColor,
  });

  @override
  Widget build(BuildContext context) {
    final c = context.colors;
    return ExcludeSemantics(
      child: Container(
        constraints: const BoxConstraints(
          minWidth: AppSpacing.x16,
          minHeight: AppSpacing.x16,
        ),
        padding: const EdgeInsets.symmetric(horizontal: AppSpacing.x4),
        alignment: Alignment.center,
        decoration: BoxDecoration(
          color: color ?? c.onShell,
          borderRadius: BorderRadius.circular(AppRadius.pill),
        ),
        child: Text(
          text,
          textScaler: TextScaler.noScaling,
          style: context.type.monoMicro.copyWith(color: textColor ?? c.shellBg),
        ),
      ),
    );
  }
}
