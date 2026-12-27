// Building blocks of forms: section, row, action bar and steps.
import 'package:agent_tale_core/tokens/ui.dart';
import 'package:agent_tale_core/widgets/confirm_dialog.dart';
import 'package:agent_tale_core/widgets/line_icon.dart';
import 'package:agent_tale_core/widgets/list_row.dart';
import 'package:agent_tale_core/widgets/module_page.dart';
import 'package:flutter/material.dart';

/// A labelled group of form controls aligned to the module page.
class FormSection extends StatelessWidget {
  const FormSection({
    super.key,
    required this.label,
    this.description,
    this.trailing,
    this.topGap = AppSpacing.x28,
    required this.child,
  });

  final String label;
  final String? description;
  final Widget? trailing;
  final double topGap;
  final Widget child;

  @override
  Widget build(BuildContext context) => ModuleSection(
        label: label,
        trailing: trailing,
        topGap: topGap,
        child: Column(
          crossAxisAlignment: CrossAxisAlignment.stretch,
          children: [
            if (description case final description?) ...[
              Text(description, style: context.type.small),
              const Gap(AppSpacing.x12),
            ],
            child,
          ],
        ),
      );
}

/// A preference or account item with an aligned label, description and control.
class SettingsRow extends StatelessWidget {
  const SettingsRow({
    super.key,
    required this.label,
    this.description,
    this.icon,
    this.control,
    this.onTap,
    this.details = const [],
    this.controlBelow = false,
  });

  final String label;
  final String? description;
  final Widget? icon;
  final Widget? control;
  final VoidCallback? onTap;
  final List<Widget> details;

  /// Keep wide controls, such as a segmented selector, below the label.
  final bool controlBelow;

  @override
  Widget build(BuildContext context) {
    final action = control;
    return ListRow(
      crossAxisAlignment: details.isEmpty
          ? CrossAxisAlignment.center
          : CrossAxisAlignment.start,
      leading: icon == null
          ? null
          : SizedBox(
              width: AppSpacing.x20,
              child: Center(child: icon),
            ),
      onTap: onTap,
      trailing: controlBelow ? null : action,
      child: Column(
        crossAxisAlignment: CrossAxisAlignment.start,
        mainAxisSize: MainAxisSize.min,
        children: [
          Text(
            label,
            style: context.type.body.copyWith(
              color: context.colors.textH,
              fontWeight: FontWeight.w600,
            ),
          ),
          if (description case final description?) ...[
            const Gap(AppSpacing.x2),
            Text(description, style: context.type.small),
          ],
          ...details,
          if (controlBelow && action != null) ...[
            const Gap(AppSpacing.x8),
            action,
          ],
        ],
      ),
    );
  }
}

/// Layout for a form's primary action and optional secondary action or status.
/// Place it outside the scrolling form body to keep actions within reach.
class FormActionBar extends StatelessWidget {
  const FormActionBar({
    super.key,
    required this.primary,
    this.secondary,
    this.status,
  });

  final Widget primary;
  final Widget? secondary;
  final Widget? status;

  @override
  Widget build(BuildContext context) => Container(
        padding: const EdgeInsets.symmetric(vertical: AppSpacing.x10),
        decoration: BoxDecoration(
          border: Border(top: BorderSide(color: context.colors.hairline)),
        ),
        child: Column(
          crossAxisAlignment: CrossAxisAlignment.stretch,
          children: [
            if (status case final status?) ...[
              status,
              const Gap(AppSpacing.x8),
            ],
            Wrap(
              alignment: secondary == null
                  ? WrapAlignment.end
                  : WrapAlignment.spaceBetween,
              spacing: AppSpacing.x12,
              runSpacing: AppSpacing.x8,
              crossAxisAlignment: WrapCrossAlignment.center,
              children: [
                if (secondary case final secondary?) secondary,
                primary,
              ],
            ),
          ],
        ),
      );
}

/// A read-only, responsive progress marker. Navigation stays with the form.
class StepIndicator extends StatelessWidget {
  const StepIndicator({
    super.key,
    required this.labels,
    required this.currentIndex,
    this.completedIndices,
  });

  final List<String> labels;
  final int currentIndex;

  /// Explicit completion for steps that can finish out of order.
  final Set<int>? completedIndices;

  @override
  Widget build(BuildContext context) {
    assert(currentIndex >= 0 && currentIndex < labels.length);
    final colors = context.colors;
    return Wrap(
      spacing: AppSpacing.x16,
      runSpacing: AppSpacing.x8,
      children: [
        for (var i = 0; i < labels.length; i++)
          Semantics(
            selected: i == currentIndex,
            child: Row(
              mainAxisSize: MainAxisSize.min,
              children: [
                ExcludeSemantics(
                  child: Container(
                    width: AppSpacing.x28,
                    height: AppSpacing.x28,
                    alignment: Alignment.center,
                    decoration: BoxDecoration(
                      shape: BoxShape.circle,
                      color: i == currentIndex ? colors.primary : colors.card2,
                    ),
                    child: (completedIndices?.contains(i) ?? i < currentIndex)
                        ? LineIcon(
                            LineIconGlyph.check,
                            size: 14,
                            color: i == currentIndex
                                ? colors.onPrimary
                                : colors.primary,
                          )
                        : Text(
                            '${i + 1}',
                            style: context.type.small.copyWith(
                              color: i == currentIndex
                                  ? colors.onPrimary
                                  : colors.textM,
                            ),
                          ),
                  ),
                ),
                const Gap(AppSpacing.x8),
                Flexible(
                  child: Text(
                    labels[i],
                    style: context.type.label.copyWith(
                      color: i == currentIndex ? colors.textH : colors.textM,
                    ),
                  ),
                ),
              ],
            ),
          ),
      ],
    );
  }
}

/// Shared confirmation for editors with an unsaved draft.
Future<bool> confirmFormDiscard(BuildContext context) => ConfirmDialog.show(
      context,
      title: context.l10n.formDiscardTitle,
      message: context.l10n.formDiscardMessage,
      confirmLabel: context.l10n.formDiscardAction,
      cancelLabel: context.l10n.commonCancel,
      isDestructive: true,
    );
