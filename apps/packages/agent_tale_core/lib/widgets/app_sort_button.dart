// Sort control — a bordered "icon · current value · chevron" button that
// opens a menu of the options. Shared by Collection and Guilds, which each
// carried their own copy (same shape, drifting corner radius).

import 'package:agent_tale_core/tokens/ui.dart';
import 'package:agent_tale_core/widgets/line_icon.dart';
import 'package:flutter/material.dart';

class AppSortButton<T> extends StatelessWidget {
  final List<T> options;
  final T value;
  final ValueChanged<T> onChanged;

  /// Localized label of one option (drawn in the button and the menu).
  final String Function(BuildContext context, T option) labelOf;

  /// Localized "Sort" caption; the tooltip and the semantics prefix.
  final String caption;

  const AppSortButton({
    super.key,
    required this.options,
    required this.value,
    required this.onChanged,
    required this.labelOf,
    required this.caption,
  });

  @override
  Widget build(BuildContext context) {
    final c = context.colors;
    return Semantics(
      button: true,
      label: '$caption: ${labelOf(context, value)}',
      excludeSemantics: true,
      child: PopupMenuButton<T>(
        initialValue: value,
        onSelected: onChanged,
        tooltip: caption,
        color: c.elevated,
        shape: RoundedRectangleBorder(
          borderRadius: BorderRadius.circular(AppRadius.md),
          side: BorderSide(color: c.border),
        ),
        itemBuilder: (ctx) => [
          for (final o in options)
            PopupMenuItem<T>(
              value: o,
              child: Text(
                labelOf(ctx, o),
                style: ctx.text.labelMedium!.copyWith(
                  color: o == value ? ctx.colors.textH : ctx.colors.textB,
                ),
              ),
            ),
        ],
        child: Container(
          height: AppSizing.toolbarControl,
          padding: const EdgeInsets.symmetric(horizontal: AppSpacing.x14),
          decoration: BoxDecoration(
            color: c.card,
            borderRadius: BorderRadius.circular(AppRadius.md),
            border: Border.all(color: c.border),
          ),
          child: Row(
            mainAxisSize: MainAxisSize.min,
            children: [
              LineIcon(LineIconGlyph.sort, size: 16, color: c.textM),
              const Gap(AppSpacing.x8),
              Text(
                labelOf(context, value),
                style: context.text.labelMedium!.copyWith(color: c.textB),
              ),
              const Gap(AppSpacing.x6),
              LineIcon(LineIconGlyph.caret, size: 15, color: c.textM),
            ],
          ),
        ),
      ),
    );
  }
}
