// Shared dialog chrome — consistent icon/title/content/footer layout for all
// AlertDialog-style modals. Replaces ad-hoc `AlertDialog` setups so radius,
// border, background (`context.colors.elevated`), typography and action layout
// stay uniform.

import 'package:agent_tale_core/tokens/ui.dart';
import 'package:agent_tale_core/utils/animations.dart';
import 'package:agent_tale_core/widgets/app_buttons.dart';
import 'package:agent_tale_core/widgets/app_icon_button.dart';
import 'package:agent_tale_core/widgets/line_icon.dart';
import 'package:flutter/material.dart';

/// Opens a modal dialog with the app's one transition ([AppTransitions.dialog])
/// instead of Material's default zoom, so dialogs enter like pages and tabs
/// do. Use instead of `showDialog`; the builder usually returns an
/// [AppDialog].
Future<T?> showAppDialog<T>({
  required BuildContext context,
  required WidgetBuilder builder,
  bool barrierDismissible = true,
  Color? barrierColor,
}) {
  return showGeneralDialog<T>(
    context: context,
    barrierDismissible: barrierDismissible,
    barrierLabel: MaterialLocalizations.of(context).modalBarrierDismissLabel,
    barrierColor: barrierColor ?? AppColors.scrim,
    transitionDuration: AppAnimations.transitionDuration,
    transitionBuilder: AppTransitions.dialog,
    pageBuilder: (ctx, _, __) => SafeArea(child: Builder(builder: builder)),
  );
}

/// Opens a side sheet anchored to the trailing edge: full height, [width]
/// wide (the whole screen on phones), on the elevated surface with a close
/// button. Used for a card's details (Discover's agent / Tale / Mission /
/// guild sheet) so the grid stays in view behind it.
Future<T?> showAppSideSheet<T>({
  required BuildContext context,
  required WidgetBuilder builder,
  double width = 440,
}) {
  return showGeneralDialog<T>(
    context: context,
    barrierDismissible: true,
    barrierLabel: MaterialLocalizations.of(context).modalBarrierDismissLabel,
    barrierColor: AppColors.scrim,
    transitionDuration: AppAnimations.transitionDuration,
    transitionBuilder: AppTransitions.sheet,
    pageBuilder: (ctx, _, __) {
      final c = ctx.colors;
      final screen = MediaQuery.sizeOf(ctx).width;
      return Align(
        alignment: AlignmentDirectional.centerEnd,
        child: Material(
          color: c.elevated,
          child: Container(
            width: screen < width + AppSpacing.x48 ? screen : width,
            height: double.infinity,
            decoration: BoxDecoration(
              border: BorderDirectional(start: BorderSide(color: c.border)),
              boxShadow: AppShadows.lg(ctx),
            ),
            child: SafeArea(
              child: Stack(
                children: [
                  Positioned.fill(child: Builder(builder: builder)),
                  PositionedDirectional(
                    top: AppSpacing.x12,
                    end: AppSpacing.x12,
                    child: AppIconButton(
                      icon: LineIconGlyph.close,
                      tooltip: MaterialLocalizations.of(ctx).closeButtonTooltip,
                      onPressed: () => Navigator.of(ctx).maybePop(),
                    ),
                  ),
                ],
              ),
            ),
          ),
        ),
      );
    },
  );
}

/// A single footer action. `isPrimary` renders a filled button (destructive
/// when `isDestructive`), otherwise a low-emphasis text button.
class DialogAction {
  final String label;
  final VoidCallback? onPressed;
  final bool isPrimary;
  final bool isDestructive;
  final bool isLoading;
  const DialogAction({
    required this.label,
    required this.onPressed,
    this.isPrimary = false,
    this.isDestructive = false,
    this.isLoading = false,
  });
}

class AppDialog extends StatelessWidget {
  final String title;
  final LineIconGlyph? icon;
  final Color? iconColor;
  final Widget content;
  final List<DialogAction> actions;
  final double maxWidth;

  const AppDialog({
    super.key,
    required this.title,
    required this.content,
    this.actions = const [],
    this.icon,
    this.iconColor,
    this.maxWidth = 420,
  });

  @override
  Widget build(BuildContext context) {
    final c = context.colors;
    return AlertDialog(
      backgroundColor: c.elevated,
      shape: RoundedRectangleBorder(
        borderRadius: BorderRadius.circular(AppRadius.xl),
        side: BorderSide(color: c.border),
      ),
      icon: icon != null
          ? LineIcon(icon!, color: iconColor ?? c.gold, size: 28)
          : null,
      title: Semantics(
        header: true,
        child: Text(
          title,
          style: context.text.titleLarge!.copyWith(color: c.textH),
        ),
      ),
      content: ConstrainedBox(
        constraints: BoxConstraints(
          maxWidth: AppBreakpoints.dialogWidth(context, max: maxWidth),
        ),
        child: DefaultTextStyle.merge(
          style:
              context.text.bodyMedium!.copyWith(color: c.textB, height: 1.45),
          child: content,
        ),
      ),
      actionsOverflowButtonSpacing: AppSpacing.x8,
      actions: [for (final a in actions) _buildAction(context, a)],
    );
  }

  Widget _buildAction(BuildContext context, DialogAction a) {
    if (!a.isPrimary) {
      return TextLinkButton(
        label: a.label,
        onPressed: a.onPressed,
        destructive: a.isDestructive,
        isLoading: a.isLoading,
      );
    }
    return a.isDestructive
        ? DestructiveButton(
            label: a.label,
            onPressed: a.onPressed,
            isLoading: a.isLoading,
          )
        : PrimaryButton(
            label: a.label,
            onPressed: a.onPressed,
            isLoading: a.isLoading,
          );
  }
}
