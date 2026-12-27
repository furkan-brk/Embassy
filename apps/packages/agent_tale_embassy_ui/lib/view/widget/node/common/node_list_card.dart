// A list in a card: a header bar, column names and rows that fill the card's
// width. Narrow boxes stack a row's first and last cells.
import 'package:agent_tale_core/agent_tale_core.dart';
import 'package:agent_tale_core/widgets/app_pressable.dart';
import 'package:flutter/material.dart';

import 'node_table.dart';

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

  static const _side = EdgeInsets.symmetric(horizontal: AppSpacing.x16);

  Widget _columns(List<Widget> cells) => Row(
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
        ],
      );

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
    return AppPressable(
      key: row.key,
      onTap: row.onTap,
      radius: 0,
      // Inside the card, which clips.
      ringGap: -kFocusRingWidth,
      selected: row.selected,
      builder: (_, hovered) => Container(
        width: double.infinity,
        padding: _side.copyWith(top: AppSpacing.x14, bottom: AppSpacing.x14),
        decoration: BoxDecoration(
          color: row.selected ?? false
              ? c.card2
              : hovered
                  ? c.card2.withValues(alpha: 0.55)
                  : null,
          border: Border(top: BorderSide(color: c.hairline)),
        ),
        child: narrow
            ? Column(
                crossAxisAlignment: CrossAxisAlignment.start,
                children: [first, const Gap(AppSpacing.x6), row.state],
              )
            : _columns([
                first,
                for (final cell in row.cells)
                  Text(
                    cell,
                    style: context.type.body.copyWith(color: c.textB),
                  ),
                row.state,
              ]),
      ),
    );
  }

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
        builder: (context, box) {
          final narrow = AppBreakpoints.isMobile(
            box.maxWidth / MediaQuery.textScalerOf(context).scale(1),
          );
          return Column(
            crossAxisAlignment: CrossAxisAlignment.stretch,
            children: [
              Padding(
                padding: _side.copyWith(
                  top: AppSpacing.x12,
                  bottom: AppSpacing.x12,
                ),
                child: header,
              ),
              if (placeholder != null)
                Padding(
                  padding: _side.copyWith(bottom: AppSpacing.x16),
                  child: placeholder,
                )
              else ...[
                if (!narrow)
                  Container(
                    padding: _side.copyWith(
                      top: AppSpacing.x10,
                      bottom: AppSpacing.x10,
                    ),
                    decoration: BoxDecoration(
                      border: Border(top: BorderSide(color: c.hairline)),
                    ),
                    child: _columns([
                      for (final column in columns)
                        Text(
                          column.label,
                          style: context.type.small.copyWith(
                            fontWeight: FontWeight.w600,
                          ),
                        ),
                    ]),
                  ),
                for (final row in rows) _row(context, row, narrow),
              ],
            ],
          );
        },
      ),
    );
  }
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
