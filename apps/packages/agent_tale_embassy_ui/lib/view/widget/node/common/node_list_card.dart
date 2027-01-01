// A list in a card: a header bar, column names and rows that fill the card's
// width. Narrow boxes stack a row's first and last cells.
import 'package:agent_tale_core/agent_tale_core.dart';
import 'package:agent_tale_core/widgets/app_pressable.dart';
import 'package:flutter/material.dart';

import 'node_table.dart';

/// The card behind a [NodeListCard]. [builder] gets whether its box is too
/// narrow for columns.
class NodeCardFrame extends StatelessWidget {
  const NodeCardFrame({super.key, required this.builder});
  final List<Widget> Function(BuildContext context, bool narrow) builder;

  @override
  Widget build(BuildContext context) {
    final c = context.colors;
    return Container(
      decoration: BoxDecoration(
        color: c.card,
        borderRadius: BorderRadius.circular(AppRadius.lg),
        border: Border.all(color: c.hairline),
      ),
      clipBehavior: Clip.antiAlias,
      child: LayoutBuilder(
        builder: (context, box) => Column(
          crossAxisAlignment: CrossAxisAlignment.stretch,
          children: builder(
            context,
            AppBreakpoints.isMobile(
              box.maxWidth / MediaQuery.textScalerOf(context).scale(1),
            ),
          ),
        ),
      ),
    );
  }
}

/// A full-width part of a [NodeCardFrame], under a hairline.
class NodeCardBand extends StatelessWidget {
  const NodeCardBand({
    super.key,
    this.vertical = AppSpacing.x14,
    this.color,
    this.ruled = true,
    required this.child,
  });
  final double vertical;
  final Color? color;

  /// False for the first part, which has the card's own edge above it.
  final bool ruled;
  final Widget child;

  @override
  Widget build(BuildContext context) => Container(
        width: double.infinity,
        padding: EdgeInsets.symmetric(
          horizontal: AppSpacing.x16,
          vertical: vertical,
        ),
        decoration: BoxDecoration(
          color: color,
          border: ruled
              ? Border(top: BorderSide(color: context.colors.hairline))
              : null,
        ),
        child: child,
      );
}

/// A named part of a [NodeCardFrame]: a tinted heading across the card, then
/// its content. Put a [HairlineRule] between two of them.
class NodeCardSection extends StatelessWidget {
  const NodeCardSection({
    super.key,
    required this.title,
    this.trailing,
    required this.child,
  });
  final String title;
  final Widget? trailing;
  final Widget child;

  @override
  Widget build(BuildContext context) {
    final c = context.colors;
    return Column(
      crossAxisAlignment: CrossAxisAlignment.stretch,
      children: [
        NodeCardBand(
          // A button brings its own height.
          vertical: trailing == null ? AppSpacing.x10 : AppSpacing.x4,
          color: c.card2,
          ruled: false,
          child: Row(
            children: [
              Expanded(
                child: Semantics(
                  header: true,
                  child: Text(
                    title,
                    style: context.type.body.copyWith(
                      color: c.textH,
                      fontWeight: FontWeight.w600,
                    ),
                  ),
                ),
              ),
              if (trailing != null) ...[const Gap(AppSpacing.x12), trailing!],
            ],
          ),
        ),
        NodeCardBand(vertical: AppSpacing.x4, child: child),
      ],
    );
  }
}

/// One line of cells under the same [columns] as the lines around it.
class NodeCardColumns extends StatelessWidget {
  const NodeCardColumns({
    super.key,
    required this.columns,
    required this.cells,
    this.end,
  });
  final List<NodeColumn> columns;
  final List<Widget> cells;

  /// After the last cell: the arrow that marks a row as clickable. The column
  /// names above such rows keep its place empty.
  final Widget? end;

  /// The column names.
  static Widget names(
    BuildContext context,
    List<NodeColumn> columns, {
    Widget? end,
  }) =>
      NodeCardBand(
        vertical: AppSpacing.x10,
        child: NodeCardColumns(
          columns: columns,
          cells: [
            for (final column in columns)
              Text(
                column.label,
                style: context.type.small.copyWith(
                  fontWeight: FontWeight.w600,
                ),
              ),
          ],
          end: end,
        ),
      );

  @override
  Widget build(BuildContext context) => Row(
        children: [
          for (var i = 0; i < columns.length; i++)
            Expanded(
              flex: columns[i].flex,
              child: Padding(
                padding: const EdgeInsets.only(right: AppSpacing.x10),
                child: Align(
                  alignment: AlignmentDirectional.centerStart,
                  heightFactor: 1,
                  child: cells[i],
                ),
              ),
            ),
          if (end != null) end!,
        ],
      );
}

class NodeListCardRow {
  const NodeListCardRow({
    this.key,
    required this.title,
    required this.sub,
    this.narrowSub = '',
    required this.cells,
    required this.state,
    required this.onTap,
    this.selected,
    this.mono = false,
  });
  final Key? key;
  final String title;
  final String sub;

  /// What the hidden middle cells say, for narrow boxes.
  final String narrowSub;

  /// The cells between the first column and the state.
  final List<String> cells;
  final Widget state;
  final VoidCallback onTap;

  /// Null in a list whose rows open a page instead of being selected.
  final bool? selected;

  /// The title is an identifier.
  final bool mono;
}

class NodeListCard extends StatelessWidget {
  const NodeListCard({
    super.key,
    required this.header,
    required this.columns,
    required this.rows,
    this.placeholder,
  });
  final Widget header;

  /// First column, the middle cells, then the state.
  final List<NodeColumn> columns;
  final List<NodeListCardRow> rows;

  /// Shown instead of the column names and rows.
  final Widget? placeholder;

  static const double _chevron = 16;

  Widget _row(BuildContext context, NodeListCardRow row, bool narrow) {
    final c = context.colors;
    final quiet = context.type.small;
    final first = Column(
      crossAxisAlignment: CrossAxisAlignment.start,
      children: [
        Text(
          row.title,
          style: row.mono
              ? context.type.mono.copyWith(color: c.textH)
              : context.type.body.copyWith(
                  color: c.textH,
                  fontWeight: FontWeight.w600,
                ),
        ),
        if (row.sub.isNotEmpty) ...[
          const Gap(AppSpacing.x2),
          Text(row.sub, style: quiet),
        ],
        if (narrow && row.narrowSub.isNotEmpty)
          Text(row.narrowSub, style: quiet),
      ],
    );
    final chevron = LineIcon(
      LineIconGlyph.chevronRight,
      size: _chevron,
      color: c.textM,
    );
    return AppPressable(
      key: row.key,
      onTap: row.onTap,
      radius: 0,
      // Inside the card, which clips.
      ringGap: -kFocusRingWidth,
      selected: row.selected,
      builder: (_, hovered) => NodeCardBand(
        color: row.selected ?? false
            ? c.card2
            : hovered
                ? c.card2.withValues(alpha: 0.55)
                : null,
        child: narrow
            ? Row(
                children: [
                  Expanded(
                    child: Column(
                      crossAxisAlignment: CrossAxisAlignment.start,
                      children: [first, const Gap(AppSpacing.x6), row.state],
                    ),
                  ),
                  const Gap(AppSpacing.x8),
                  chevron,
                ],
              )
            : NodeCardColumns(
                columns: columns,
                cells: [
                  first,
                  for (final cell in row.cells)
                    Text(
                      cell,
                      style: context.type.body.copyWith(color: c.textB),
                    ),
                  row.state,
                ],
                end: chevron,
              ),
      ),
    );
  }

  @override
  Widget build(BuildContext context) => NodeCardFrame(
        builder: (context, narrow) => [
          NodeCardBand(vertical: AppSpacing.x12, ruled: false, child: header),
          if (placeholder != null)
            Padding(
              padding: const EdgeInsets.fromLTRB(
                AppSpacing.x16,
                0,
                AppSpacing.x16,
                AppSpacing.x16,
              ),
              child: placeholder,
            )
          else ...[
            if (!narrow)
              NodeCardColumns.names(
                context,
                columns,
                end: const SizedBox(width: _chevron),
              ),
            for (final row in rows) _row(context, row, narrow),
          ],
        ],
      );
}

/// The count that heads a [NodeListCard].
class NodeListCount extends StatelessWidget {
  const NodeListCount(this.label, {super.key});
  final String label;

  @override
  Widget build(BuildContext context) => Text(
        label,
        style: context.type.body.copyWith(
          color: context.colors.textH,
          fontWeight: FontWeight.w600,
        ),
      );
}
