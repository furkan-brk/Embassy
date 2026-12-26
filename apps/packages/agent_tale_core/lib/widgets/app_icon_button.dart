// Small icon-only action (close, delete, edit, history, retry …). One widget
// so every inline icon control has the same box, hover fill, tooltip and
// accessible name, instead of raw IconButtons with hand-tuned padding and
// constraints. The top bar's boxed controls stay [TopBarIconButton].

import 'package:agent_tale_core/tokens/ui.dart';
import 'package:agent_tale_core/utils/animations.dart';
import 'package:agent_tale_core/widgets/line_icon.dart';
import 'package:flutter/material.dart';

enum AppIconButtonSize {
  /// 24px box, 14px icon — actions inside a list tile's title line.
  xs(24, 14),

  /// 28px box, 16px icon — dense rows, chips, field suffixes.
  sm(28, 16),

  /// 32px box, 18px icon — panel headers, list actions.
  md(32, 18),

  /// 40px box, 20px icon — standalone actions next to a field.
  lg(40, 20);

  const AppIconButtonSize(this.box, this.icon);
  final double box;
  final double icon;
}

enum AppIconButtonTone { neutral, primary, danger, warning }

class AppIconButton extends StatefulWidget {
  final LineIconGlyph icon;

  /// Tooltip and accessible name. Required: an icon-only control must say
  /// what it does.
  final String tooltip;

  /// Null disables the button (dimmed, no hover).
  final VoidCallback? onPressed;

  final AppIconButtonSize size;
  final AppIconButtonTone tone;

  /// Card fill + hairline frame, for a standalone control at the start of a
  /// toolbar (a page's back button) rather than one inside a row.
  final bool framed;

  const AppIconButton({
    super.key,
    required this.icon,
    required this.tooltip,
    required this.onPressed,
    this.size = AppIconButtonSize.md,
    this.tone = AppIconButtonTone.neutral,
    this.framed = false,
  });

  @override
  State<AppIconButton> createState() => _AppIconButtonState();
}

class _AppIconButtonState extends State<AppIconButton> {
  bool _hovered = false;
  bool _focused = false;

  @override
  Widget build(BuildContext context) {
    final c = context.colors;
    final enabled = widget.onPressed != null;
    final toneColor = switch (widget.tone) {
      AppIconButtonTone.neutral => null,
      AppIconButtonTone.primary => c.primary,
      AppIconButtonTone.danger => c.error,
      AppIconButtonTone.warning => c.warning,
    };
    final lit = _hovered || _focused;
    final fg = !enabled
        ? c.textM.withValues(alpha: 0.5)
        : toneColor ?? (lit ? c.textH : c.textM);
    final framed = widget.framed;
    final bg = enabled && lit
        ? (toneColor?.withValues(alpha: 0.12) ?? c.card2)
        : (framed ? c.card : AppColors.transparent);
    final s = widget.size;

    // One node named by the tooltip text: the Tooltip itself stays out of
    // the semantics tree so the label is not announced twice.
    return Semantics(
      button: true,
      enabled: enabled,
      label: widget.tooltip,
      onTap: widget.onPressed,
      child: Tooltip(
        message: widget.tooltip,
        waitDuration: AppAnimations.tooltipWait,
        excludeFromSemantics: true,
        child: FocusableActionDetector(
          enabled: enabled,
          mouseCursor:
              enabled ? SystemMouseCursors.click : SystemMouseCursors.basic,
          onShowFocusHighlight: (v) => setState(() => _focused = v),
          actions: {
            ActivateIntent: CallbackAction<ActivateIntent>(
              onInvoke: (_) => widget.onPressed?.call(),
            ),
          },
          // Hover via MouseRegion: the detector's hover highlight waits for
          // the keyboard focus-highlight mode (see HoverCard).
          child: MouseRegion(
            onEnter: (_) => setState(() => _hovered = true),
            onExit: (_) => setState(() => _hovered = false),
            child: GestureDetector(
              behavior: HitTestBehavior.opaque,
              onTap: widget.onPressed,
              child: AnimatedContainer(
                duration: AppAnimations.hoverDuration,
                curve: AppAnimations.hoverCurve,
                width: s.box,
                height: s.box,
                alignment: Alignment.center,
                decoration: BoxDecoration(
                  color: bg,
                  borderRadius: BorderRadius.circular(AppRadius.sm),
                  border: framed
                      ? Border.all(color: lit ? c.border2 : c.border)
                      : null,
                ),
                child: LineIcon(widget.icon, size: s.icon, color: fg),
              ),
            ),
          ),
        ),
      ),
    );
  }
}
