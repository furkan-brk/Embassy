// The numbered step bar above the propose wizard.
part of 'node_agreement_dialogs.dart';

class _WizardStepperBar extends StatelessWidget {
  const _WizardStepperBar({
    required this.labels,
    required this.currentStep,
    required this.onSelectCompleted,
  });

  final List<String> labels;
  final int currentStep;
  final ValueChanged<int> onSelectCompleted;

  @override
  Widget build(BuildContext context) {
    final c = context.colors;
    return LayoutBuilder(
      builder: (context, box) {
        final compact = AppBreakpoints.isMobile(box.maxWidth);
        if (compact) {
          return Wrap(
            spacing: AppSpacing.x12,
            runSpacing: AppSpacing.x8,
            children: [
              for (var i = 0; i < labels.length; i++)
                _stepChip(context, i, labels[i], c),
            ],
          );
        }
        return Row(
          children: [
            for (var i = 0; i < labels.length; i++) ...[
              _stepChip(context, i, labels[i], c),
              if (i < labels.length - 1)
                Expanded(
                  child: Container(
                    height: AppSpacing.x1,
                    margin: const EdgeInsets.symmetric(
                      horizontal: AppSpacing.x10,
                    ),
                    color: i < currentStep ? c.success : c.hairline,
                  ),
                ),
            ],
          ],
        );
      },
    );
  }

  Widget _stepChip(BuildContext context, int i, String label, AppColors c) {
    final done = i < currentStep;
    final active = i == currentStep;
    final stepNum = '${i + 1}';
    final circle = Container(
      width: AppSpacing.x22,
      height: AppSpacing.x22,
      alignment: Alignment.center,
      decoration: BoxDecoration(
        shape: BoxShape.circle,
        color: done ? c.success : AppColors.transparent,
        border: Border.all(
          color: done ? c.success : (active ? c.primary : c.border2),
          width: active ? 1.5 : 1,
        ),
      ),
      child: done
          ? LineIcon(LineIconGlyph.check, size: 12, color: c.onPrimary)
          : Text(
              stepNum,
              style: context.type.monoMicro.copyWith(
                color: active ? c.primaryText : c.textM,
                fontWeight: FontWeight.w700,
              ),
            ),
    );
    final content = Row(
      mainAxisSize: MainAxisSize.min,
      children: [
        circle,
        const Gap(AppSpacing.x8),
        Text(
          label,
          style: context.text.bodySmall!.copyWith(
            color: active ? c.textH : c.textM,
            fontWeight: active ? FontWeight.w700 : FontWeight.w500,
          ),
        ),
      ],
    );
    if (!done) {
      return MergeSemantics(
        child: Semantics(selected: active, child: content),
      );
    }
    return AppFocusRing(
      radius: AppRadius.sm,
      onTap: () => onSelectCompleted(i),
      child: content,
    );
  }
}
