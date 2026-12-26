// One "label – value" grid for a reader page: every section starts its labels
// and its values at the same two points.
import 'package:agent_tale_core/agent_tale_core.dart';
import 'package:flutter/material.dart';

class NodeDetailRow extends StatelessWidget {
  const NodeDetailRow({
    super.key,
    required this.label,
    this.value = '',
    this.icon,
    this.iconColor,
    this.valueColor,
    this.note = '',
    this.trailing,
    this.action,
    this.below,
    this.selectable = false,
  });

  final String label;
  final String value;

  /// State of a check, before its [label].
  final LineIconGlyph? icon;
  final Color? iconColor;
  final Color? valueColor;

  /// Small text under the value.
  final String note;

  /// A link at the row's right edge.
  final Widget? trailing;

  /// A button at the row's right edge, instead of [trailing].
  final Widget? action;

  /// Content under the value, such as a form.
  final Widget? below;
  final bool selectable;

  static const labelWidth = 232.0;

  /// Where values start, measured from the left edge.
  static const valueStart = labelWidth + AppSpacing.x16;

  /// Whether labels go above their values in [width].
  static bool stacks(BuildContext context, double width) =>
      width / MediaQuery.textScalerOf(context).scale(1) < valueStart * 2;

  @override
  Widget build(BuildContext context) {
    final c = context.colors;
    final isCheck = icon != null;
    final labelText = Text(
      label,
      style: context.type.body.copyWith(color: isCheck ? c.textH : c.textM),
    );
    final labelView = !isCheck
        ? labelText
        : Row(
            crossAxisAlignment: CrossAxisAlignment.start,
            children: [
              Padding(
                padding: const EdgeInsets.only(top: AppSpacing.x2),
                child: ExcludeSemantics(
                  child: LineIcon(icon!, size: _icon, color: iconColor),
                ),
              ),
              const Gap(AppSpacing.x8),
              Expanded(child: labelText),
            ],
          );
    final end = action ?? trailing;
    final valueStyle = context.type.body.copyWith(color: valueColor ?? c.textH);
    final text = value.isEmpty ? '—' : value;
    final valueView = Column(
      crossAxisAlignment: CrossAxisAlignment.start,
      children: [
        if (selectable)
          SelectableText(text, style: valueStyle)
        else
          Text(text, style: valueStyle),
        if (note.isNotEmpty) Text(note, style: context.type.small),
      ],
    );
    return LayoutBuilder(
      builder: (context, box) {
        final Widget row;
        final stacked = stacks(context, box.maxWidth);
        final indent = isCheck ? _icon + AppSpacing.x8 : 0.0;
        if (stacked) {
          row = Column(
            crossAxisAlignment: CrossAxisAlignment.stretch,
            children: [
              labelView,
              const Gap(AppSpacing.x2),
              Padding(
                padding: EdgeInsets.only(left: indent),
                child: Wrap(
                  alignment: WrapAlignment.spaceBetween,
                  crossAxisAlignment: WrapCrossAlignment.center,
                  spacing: AppSpacing.x16,
                  children: [valueView, if (end != null) end],
                ),
              ),
            ],
          );
        } else {
          row = Row(
            crossAxisAlignment: CrossAxisAlignment.baseline,
            textBaseline: TextBaseline.alphabetic,
            children: [
              SizedBox(width: labelWidth, child: labelView),
              const Gap(AppSpacing.x16),
              Expanded(child: valueView),
              if (end != null) ...[const Gap(AppSpacing.x16), end],
            ],
          );
        }
        return Padding(
          // A button brings its own space above its text.
          padding: EdgeInsets.only(
            top: action != null && !stacked ? AppSpacing.x2 : AppSpacing.x10,
            bottom: AppSpacing.x10,
          ),
          child: below == null
              ? row
              : Column(
                  crossAxisAlignment: CrossAxisAlignment.stretch,
                  children: [
                    row,
                    const Gap(AppSpacing.x8),
                    Padding(
                      padding: EdgeInsets.only(
                        left: stacked ? indent : valueStart,
                      ),
                      child: below,
                    ),
                  ],
                ),
        );
      },
    );
  }

  static const _icon = 18.0;
}

/// Rows separated by hairlines.
class NodeDetailRows extends StatelessWidget {
  const NodeDetailRows(this.rows, {super.key});
  final List<Widget> rows;

  @override
  Widget build(BuildContext context) => Column(
        crossAxisAlignment: CrossAxisAlignment.stretch,
        children: [
          for (final (i, row) in rows.indexed) ...[
            if (i > 0) const HairlineRule(),
            row,
          ],
        ],
      );
}
