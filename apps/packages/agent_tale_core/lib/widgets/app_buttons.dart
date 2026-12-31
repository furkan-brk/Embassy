// Shared button components — the single source of truth for button styling.
//
// Replaces scattered inline `FilledButton.styleFrom` / `OutlinedButton.styleFrom`
// setups. All variants share consistent padding, radius, typography
// (`context.text.labelLarge`), and theme tokens (`context.colors`), plus built-in
// `icon`, `isLoading` (spinner + hidden label), `expand` (full-width) and a
// compact `size`.

import 'package:agent_tale_core/tokens/ui.dart';
import 'package:agent_tale_core/widgets/app_focus_ring.dart';
import 'package:agent_tale_core/widgets/app_spinner.dart';
import 'package:agent_tale_core/widgets/line_icon.dart';
import 'package:flutter/material.dart';

enum AppButtonSize { normal, compact }

EdgeInsets _padding(AppButtonSize size) => size == AppButtonSize.compact
    ? const EdgeInsets.symmetric(
        horizontal: AppSpacing.md,
        vertical: AppSpacing.x8,
      )
    : const EdgeInsets.symmetric(
        horizontal: AppSpacing.xl,
        vertical: AppSpacing.x13,
      );

/// Shared content: spinner while loading, else optional icon + label.
class _ButtonContent extends StatelessWidget {
  final String label;
  final LineIconGlyph? icon;
  final bool isLoading;
  final Color foreground;
  const _ButtonContent({
    required this.label,
    required this.foreground,
    this.icon,
    this.isLoading = false,
  });

  @override
  Widget build(BuildContext context) {
    if (isLoading) {
      return AppSpinner(size: AppSpinnerSize.sm, color: foreground);
    }
    final text = Text(
      label,
      style: context.text.labelLarge!.copyWith(color: foreground),
    );
    if (icon == null) return text;
    return Row(
      mainAxisSize: MainAxisSize.min,
      children: [
        LineIcon(icon!, size: 18, color: foreground),
        const SizedBox(width: AppSpacing.x8),
        Flexible(child: text),
      ],
    );
  }
}

/// Filled, high-emphasis primary action.
class PrimaryButton extends StatelessWidget {
  final String label;
  final VoidCallback? onPressed;
  final LineIconGlyph? icon;
  final bool isLoading;
  final bool expand;
  final AppButtonSize size;
  const PrimaryButton({
    super.key,
    required this.label,
    required this.onPressed,
    this.icon,
    this.isLoading = false,
    this.expand = false,
    this.size = AppButtonSize.normal,
  });

  @override
  Widget build(BuildContext context) {
    final c = context.colors;
    final btn = FilledButton(
      onPressed: isLoading ? null : onPressed,
      style: FilledButton.styleFrom(
        backgroundColor: c.primary,
        foregroundColor: c.onPrimary,
        disabledBackgroundColor: c.primary.withValues(alpha: 0.4),
        disabledForegroundColor: c.onPrimary.withValues(alpha: 0.7),
        padding: _padding(size),
        shape: RoundedRectangleBorder(
          borderRadius: BorderRadius.circular(AppRadius.md),
        ),
      ).copyWith(side: _focusSide(c)),
      child: _ButtonContent(
        label: label,
        icon: icon,
        isLoading: isLoading,
        foreground: c.onPrimary,
      ),
    );
    return _semanticButton(
      label: label,
      enabled: onPressed != null && !isLoading,
      child: expand ? SizedBox(width: double.infinity, child: btn) : btn,
    );
  }
}

/// The shared keyboard-focus ring on Material buttons (see AppFocusRing): a
/// 2px gold outline while focused, [base] (or none) otherwise.
WidgetStateProperty<BorderSide?> _focusSide(AppColors c, [BorderSide? base]) =>
    WidgetStateProperty.resolveWith(
      (states) => states.contains(WidgetState.focused)
          ? BorderSide(color: c.gold, width: kFocusRingWidth)
          : base,
    );

/// Wraps a button widget with explicit button semantics. Makes the accessible
/// label and enabled state unambiguous (esp. icon-only and loading states),
/// merging with the underlying Material button's own semantics.
Widget _semanticButton({
  required String label,
  required bool enabled,
  required Widget child,
}) {
  return Semantics(
    button: true,
    enabled: enabled,
    label: label,
    container: true,
    child: child,
  );
}

/// Outlined, medium-emphasis secondary action.
class SecondaryButton extends StatelessWidget {
  final String label;
  final VoidCallback? onPressed;
  final LineIconGlyph? icon;
  final bool isLoading;
  final bool expand;
  final AppButtonSize size;
  final Color? color;
  const SecondaryButton({
    super.key,
    required this.label,
    required this.onPressed,
    this.icon,
    this.isLoading = false,
    this.expand = false,
    this.size = AppButtonSize.normal,
    this.color,
  });

  @override
  Widget build(BuildContext context) {
    final c = context.colors;
    final fg = color ?? c.primaryText;
    final btn = OutlinedButton(
      onPressed: isLoading ? null : onPressed,
      style: OutlinedButton.styleFrom(
        foregroundColor: fg,
        padding: _padding(size),
        shape: RoundedRectangleBorder(
          borderRadius: BorderRadius.circular(AppRadius.md),
        ),
      ).copyWith(
        side: _focusSide(c, BorderSide(color: fg.withValues(alpha: 0.6))),
      ),
      child: _ButtonContent(
        label: label,
        icon: icon,
        isLoading: isLoading,
        foreground: fg,
      ),
    );
    return _semanticButton(
      label: label,
      enabled: onPressed != null && !isLoading,
      child: expand ? SizedBox(width: double.infinity, child: btn) : btn,
    );
  }
}

/// Low-emphasis action: back, neutral cancel, row actions. Filled with the
/// soft button colour at rest, so it reads as a button without a pointer over
/// it. With [destructive] true it renders red-filled with white text.
class TextLinkButton extends StatelessWidget {
  final String label;
  final VoidCallback? onPressed;
  final LineIconGlyph? icon;
  final AppButtonSize size;

  /// Red fill with white text for a delete / remove / cancel action.
  final bool destructive;
  final bool isLoading;
  const TextLinkButton({
    super.key,
    required this.label,
    required this.onPressed,
    this.icon,
    this.size = AppButtonSize.compact,
    this.destructive = false,
    this.isLoading = false,
  });

  @override
  Widget build(BuildContext context) {
    final c = context.colors;
    final fg = destructive ? c.onButtonDanger : c.textH;
    final bg = destructive ? c.buttonDanger : c.buttonSoft;
    final bgHover = destructive ? c.buttonDangerHover : c.buttonSoftHover;
    final btn = TextButton(
      onPressed: isLoading ? null : onPressed,
      style: TextButton.styleFrom(
        foregroundColor: fg,
        padding: _padding(size),
        shape: RoundedRectangleBorder(
          borderRadius: BorderRadius.circular(AppRadius.md),
        ),
      ).copyWith(
        side: _focusSide(c),
        backgroundColor: WidgetStateProperty.resolveWith((states) {
          if (states.contains(WidgetState.disabled)) {
            return bg.withValues(alpha: 0.4);
          }
          return states.contains(WidgetState.hovered) ? bgHover : bg;
        }),
        overlayColor: const WidgetStatePropertyAll(AppColors.transparent),
      ),
      child: _ButtonContent(
        label: label,
        icon: icon,
        isLoading: isLoading,
        foreground: onPressed == null && !isLoading
            ? fg.withValues(alpha: destructive ? 0.7 : 0.5)
            : fg,
      ),
    );
    return _semanticButton(
      label: label,
      enabled: onPressed != null && !isLoading,
      child: btn,
    );
  }
}

/// Filled, destructive (delete/disconnect/cancel/reject) action.
class DestructiveButton extends StatelessWidget {
  final String label;
  final VoidCallback? onPressed;
  final LineIconGlyph? icon;
  final bool isLoading;
  final bool expand;
  final AppButtonSize size;
  const DestructiveButton({
    super.key,
    required this.label,
    required this.onPressed,
    this.icon,
    this.isLoading = false,
    this.expand = false,
    this.size = AppButtonSize.normal,
  });

  @override
  Widget build(BuildContext context) {
    final c = context.colors;
    final btn = FilledButton(
      onPressed: isLoading ? null : onPressed,
      style: FilledButton.styleFrom(
        backgroundColor: c.buttonDanger,
        foregroundColor: c.onButtonDanger,
        disabledBackgroundColor: c.buttonDanger.withValues(alpha: 0.4),
        disabledForegroundColor: c.onButtonDanger.withValues(alpha: 0.7),
        padding: _padding(size),
        shape: RoundedRectangleBorder(
          borderRadius: BorderRadius.circular(AppRadius.md),
        ),
      ).copyWith(
        side: _focusSide(c),
        backgroundColor: WidgetStateProperty.resolveWith((states) {
          if (states.contains(WidgetState.disabled)) {
            return c.buttonDanger.withValues(alpha: 0.4);
          }
          return states.contains(WidgetState.hovered)
              ? c.buttonDangerHover
              : c.buttonDanger;
        }),
      ),
      child: _ButtonContent(
        label: label,
        icon: icon,
        isLoading: isLoading,
        foreground: c.onButtonDanger,
      ),
    );
    return _semanticButton(
      label: label,
      enabled: onPressed != null && !isLoading,
      child: expand ? SizedBox(width: double.infinity, child: btn) : btn,
    );
  }
}
