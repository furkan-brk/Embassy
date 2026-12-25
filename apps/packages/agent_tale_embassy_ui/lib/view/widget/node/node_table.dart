// Hairline-ruled building blocks of the Embassy node design pages (Delivery &
// outbox, MCP tools, Agent runner, Remote jobs): a stat strip and a column
// table that stacks into label/value rows on narrow widths. No boxes.
import 'dart:math' as math;

import 'package:agent_tale_core/agent_tale_core.dart';
import 'package:agent_tale_core/widgets/app_pressable.dart';
import 'package:flutter/material.dart';

/// One figure in a [NodeStatStrip].
class NodeStat {
  const NodeStat(this.label, this.value, {this.caption, this.color});
  final String label;
  final String value;
  final String? caption;
  final Color? color;
}

/// Uppercase label, large figure and a one-line caption per stat, separated by
/// hairlines. Two columns on phones, one row otherwise.
class NodeStatStrip extends StatelessWidget {
  const NodeStatStrip(this.stats, {super.key});
  final List<NodeStat> stats;

  @override
  Widget build(BuildContext context) {
    final c = context.colors;
    Widget cell(NodeStat s, {required bool divider}) => Container(
          padding: const EdgeInsets.fromLTRB(
            AppSpacing.x16,
            AppSpacing.x12,
            AppSpacing.x16,
            AppSpacing.x12,
          ),
          decoration: BoxDecoration(
            border: Border(
              left: divider ? BorderSide(color: c.hairline) : BorderSide.none,
            ),
          ),
          child: Column(
            crossAxisAlignment: CrossAxisAlignment.start,
            children: [
              Text(
                s.label.toUpperCase(),
                maxLines: 1,
                overflow: TextOverflow.ellipsis,
                style: context.type.label,
              ),
              const Gap(AppSpacing.x8),
              FittedBox(
                fit: BoxFit.scaleDown,
                alignment: Alignment.centerLeft,
                child: Text(
                  s.value,
                  style: context.type.h1.copyWith(color: s.color),
                ),
              ),
              if (s.caption != null && s.caption!.isNotEmpty) ...[
                const Gap(AppSpacing.x4),
                Text(
                  s.caption!,
                  maxLines: 2,
                  overflow: TextOverflow.ellipsis,
                  style: context.type.small,
                ),
              ],
            ],
          ),
        );
    return Padding(
      padding: const EdgeInsets.only(top: AppSpacing.x20),
      child: LayoutBuilder(
        builder: (context, box) {
          final w = box.maxWidth / MediaQuery.textScalerOf(context).scale(1);
          final cols = AppBreakpoints.isMobile(w) ? 2 : stats.length;
          final rows = <List<NodeStat>>[
            for (var i = 0; i < stats.length; i += cols)
              stats.sublist(i, (i + cols).clamp(0, stats.length)),
          ];
          return DecoratedBox(
            decoration: BoxDecoration(
              border: Border.symmetric(
                horizontal: BorderSide(color: c.hairline),
              ),
            ),
            child: Column(
              children: [
                for (final (ri, row) in rows.indexed)
                  DecoratedBox(
                    decoration: BoxDecoration(
                      border: Border(
                        top: ri == 0
                            ? BorderSide.none
                            : BorderSide(color: c.hairline),
                      ),
                    ),
                    child: IntrinsicHeight(
                      child: Row(
                        crossAxisAlignment: CrossAxisAlignment.stretch,
                        children: [
                          for (var i = 0; i < cols; i++)
                            Expanded(
                              child: i < row.length
                                  ? cell(row[i], divider: i > 0)
                                  : const SizedBox.shrink(),
                            ),
                        ],
                      ),
                    ),
                  ),
              ],
            ),
          );
        },
      ),
    );
  }
}

/// A [NodeTable] column: header text and relative width.
class NodeColumn {
  const NodeColumn(this.label, {this.flex = 2});
  final String label;
  final int flex;
}

/// One [NodeTable] row. The first cell is the row's title when stacked.
class NodeTableRow {
  const NodeTableRow({
    required this.cells,
    this.trailing,
    this.onTap,
    this.key,
    this.selected = false,
  });
  final List<Widget> cells;
  final Widget? trailing;
  final VoidCallback? onTap;
  final Key? key;
  final bool selected;
}

/// Column table on hairlines. Below [stackBelow] logical px each row becomes a
/// title line followed by `Label  value` lines, so nothing scrolls sideways.
class NodeTable extends StatelessWidget {
  const NodeTable({
    super.key,
    required this.columns,
    required this.rows,
    this.trailingWidth = 0,
    this.stackBelow = 760,
    this.placeholder,
  });

  final List<NodeColumn> columns;
  final List<NodeTableRow> rows;

  /// Shown under the header when [rows] is empty (empty, loading, error), so
  /// the column frame stays visible.
  final Widget? placeholder;

  /// Width reserved for row actions on wide layouts (0 = no action column).
  final double trailingWidth;
  final double stackBelow;

  @override
  Widget build(BuildContext context) {
    return LayoutBuilder(
      builder: (context, box) {
        final w = box.maxWidth / MediaQuery.textScalerOf(context).scale(1);
        final stacked = w < stackBelow;
        final header = stacked
            ? const SizedBox.shrink()
            : _NodeTableHeader(columns: columns, trailingWidth: trailingWidth);
        return Column(
          crossAxisAlignment: CrossAxisAlignment.stretch,
          children: [
            header,
            if (rows.isEmpty && placeholder != null)
              DecoratedBox(
                decoration: BoxDecoration(
                  border: Border(
                    bottom: BorderSide(color: context.colors.border),
                  ),
                ),
                child: Padding(
                  padding: const EdgeInsets.symmetric(vertical: AppSpacing.x16),
                  child: placeholder,
                ),
              ),
            for (final r in rows)
              _NodeTableRowView(
                key: r.key,
                row: r,
                columns: columns,
                stacked: stacked,
                trailingWidth: trailingWidth,
              ),
          ],
        );
      },
    );
  }
}

/// [NodeTable] as a lazily built sliver for long lists (tool catalogues).
class NodeSliverTable extends StatelessWidget {
  const NodeSliverTable({
    super.key,
    required this.columns,
    required this.rowCount,
    required this.rowBuilder,
    this.trailingWidth = 0,
    this.stackBelow = 760,
  });

  final List<NodeColumn> columns;
  final int rowCount;
  final NodeTableRow Function(BuildContext, int) rowBuilder;
  final double trailingWidth;
  final double stackBelow;

  @override
  Widget build(BuildContext context) => SliverLayoutBuilder(
        builder: (context, constraints) {
          final w = constraints.crossAxisExtent /
              MediaQuery.textScalerOf(context).scale(1);
          final stacked = w < stackBelow;
          return SliverList.builder(
            itemCount: rowCount + 1,
            itemBuilder: (context, i) {
              if (i == 0) {
                return stacked
                    ? const SizedBox.shrink()
                    : _NodeTableHeader(
                        columns: columns,
                        trailingWidth: trailingWidth,
                      );
              }
              final r = rowBuilder(context, i - 1);
              return _NodeTableRowView(
                key: r.key,
                row: r,
                columns: columns,
                stacked: stacked,
                trailingWidth: trailingWidth,
              );
            },
          );
        },
      );
}

class _NodeTableHeader extends StatelessWidget {
  const _NodeTableHeader({required this.columns, required this.trailingWidth});
  final List<NodeColumn> columns;
  final double trailingWidth;

  @override
  Widget build(BuildContext context) => Container(
        padding: const EdgeInsets.symmetric(vertical: AppSpacing.x8),
        decoration: BoxDecoration(
          border: Border(bottom: BorderSide(color: context.colors.hairline)),
        ),
        child: Row(
          children: [
            for (final col in columns)
              Expanded(
                flex: col.flex,
                child: Padding(
                  padding: const EdgeInsets.only(right: AppSpacing.x12),
                  child: Text(
                    col.label.toUpperCase(),
                    maxLines: 1,
                    overflow: TextOverflow.ellipsis,
                    style: context.type.label,
                  ),
                ),
              ),
            if (trailingWidth > 0) SizedBox(width: trailingWidth),
          ],
        ),
      );
}

class _NodeTableRowView extends StatelessWidget {
  const _NodeTableRowView({
    super.key,
    required this.row,
    required this.columns,
    required this.stacked,
    required this.trailingWidth,
  });
  final NodeTableRow row;
  final List<NodeColumn> columns;
  final bool stacked;
  final double trailingWidth;

  @override
  Widget build(BuildContext context) {
    final c = context.colors;
    final cells = row.cells;
    Widget body;
    if (stacked) {
      body = Column(
        crossAxisAlignment: CrossAxisAlignment.start,
        children: [
          if (cells.isNotEmpty)
            DefaultTextStyle.merge(
              style: context.type.body.copyWith(fontWeight: FontWeight.w600),
              child: cells.first,
            ),
          for (var i = 1; i < cells.length && i < columns.length; i++) ...[
            const Gap(AppSpacing.x6),
            Row(
              crossAxisAlignment: CrossAxisAlignment.start,
              children: [
                SizedBox(
                  width: 120,
                  child: Text(columns[i].label, style: context.type.small),
                ),
                const Gap(AppSpacing.x8),
                Expanded(child: cells[i]),
              ],
            ),
          ],
          if (row.trailing != null) ...[
            const Gap(AppSpacing.x8),
            row.trailing!,
          ],
        ],
      );
    } else {
      body = Row(
        children: [
          for (var i = 0; i < columns.length; i++)
            Expanded(
              flex: columns[i].flex,
              child: Padding(
                padding: const EdgeInsets.only(right: AppSpacing.x12),
                child: i < cells.length ? cells[i] : const SizedBox.shrink(),
              ),
            ),
          if (trailingWidth > 0)
            SizedBox(
              width: trailingWidth,
              child: Align(
                alignment: Alignment.centerRight,
                child: row.trailing ?? const SizedBox.shrink(),
              ),
            ),
        ],
      );
    }
    Widget content(bool hovered) => Container(
          padding: const EdgeInsets.symmetric(vertical: AppSpacing.x12),
          decoration: BoxDecoration(
            color: row.selected || hovered ? c.surface : null,
            border: Border(bottom: BorderSide(color: c.hairline)),
          ),
          child: DefaultTextStyle.merge(
            style: context.type.small.copyWith(color: c.textB),
            child: body,
          ),
        );
    if (row.onTap == null) return content(false);
    return AppPressable(
      onTap: row.onTap,
      radius: 0,
      selected: row.selected,
      builder: (_, hovered) => content(hovered),
    );
  }
}

/// Bold primary line with an optional muted second line (table cell).
class NodeCellText extends StatelessWidget {
  const NodeCellText(this.title, {super.key, this.sub, this.mono = false});
  final String title;
  final String? sub;
  final bool mono;

  @override
  Widget build(BuildContext context) => Column(
        crossAxisAlignment: CrossAxisAlignment.start,
        mainAxisSize: MainAxisSize.min,
        children: [
          Text(
            title,
            style: mono
                ? context.type.mono
                : context.type.body.copyWith(
                    color: context.colors.textH,
                    fontWeight: FontWeight.w600,
                  ),
          ),
          if (sub != null && sub!.isNotEmpty) ...[
            const Gap(AppSpacing.x2),
            Text(sub!, style: context.type.small),
          ],
        ],
      );
}

/// One field frame for every Embassy filter and inline select: fixed height,
/// the theme's input border and fill, a focus ring while a descendant has
/// focus. Search and select sit inside it in their bare form, so a search box
/// and a select next to it are the same height.
class NodeFieldFrame extends StatefulWidget {
  const NodeFieldFrame({
    super.key,
    required this.child,
    this.height = kNodeFieldHeight,
    this.leading,
  });
  final Widget child;
  final double height;
  final Widget? leading;

  @override
  State<NodeFieldFrame> createState() => _NodeFieldFrameState();
}

/// Placeholder for a table cell without a value.
const String kNodeEmptyCell = '—';

/// Height of filter fields; [kNodeFieldHeightCompact] for selects in a row.
const double kNodeFieldHeight = 40;
const double kNodeFieldHeightCompact = 32;

class _NodeFieldFrameState extends State<NodeFieldFrame> {
  bool _focused = false;

  @override
  Widget build(BuildContext context) {
    final c = context.colors;
    final fill = Theme.of(context).inputDecorationTheme.fillColor ?? c.card;
    return Focus(
      canRequestFocus: false,
      skipTraversal: true,
      onFocusChange: (f) => setState(() => _focused = f),
      child: Container(
        height: math.max(
          AppBreakpoints.isMobile(MediaQuery.sizeOf(context).width)
              ? math.max(48.0, widget.height)
              : widget.height,
          MediaQuery.textScalerOf(context).scale(20) + AppSpacing.x12,
        ),
        padding: const EdgeInsets.symmetric(horizontal: AppSpacing.x12),
        decoration: BoxDecoration(
          color: fill,
          borderRadius: BorderRadius.circular(AppRadius.md),
          border: Border.all(
            color: _focused ? c.focusRing : c.borderStrong,
            width: _focused ? 2 : 1,
          ),
        ),
        child: Row(
          crossAxisAlignment: CrossAxisAlignment.stretch,
          children: [
            if (widget.leading != null) ...[
              widget.leading!,
              const Gap(AppSpacing.x8),
            ],
            Expanded(child: widget.child),
          ],
        ),
      ),
    );
  }
}

/// Label above a [NodeFieldFrame] child.
class NodeLabeledField extends StatelessWidget {
  const NodeLabeledField({
    super.key,
    required this.label,
    required this.child,
  });
  final String label;
  final Widget child;

  @override
  Widget build(BuildContext context) => Column(
        crossAxisAlignment: CrossAxisAlignment.stretch,
        mainAxisSize: MainAxisSize.min,
        children: [
          ExcludeSemantics(child: Text(label, style: context.type.label)),
          const Gap(AppSpacing.x6),
          child,
        ],
      );
}

/// Search box in the shared frame, magnifier on the left. The hint says what
/// it searches; [semanticLabel] names it for screen readers only.
class NodeSearchField extends StatelessWidget {
  const NodeSearchField({
    super.key,
    required this.controller,
    required this.semanticLabel,
    this.hint,
    this.onChanged,
    this.width,
  });
  final TextEditingController controller;
  final String semanticLabel;
  final String? hint;
  final ValueChanged<String>? onChanged;

  /// Null fills the parent (inside [NodeFilterBar]).
  final double? width;

  @override
  Widget build(BuildContext context) => SizedBox(
        width: width,
        child: NodeFieldFrame(
          leading: LineIcon(
            LineIconGlyph.search,
            size: 16,
            color: context.colors.textM,
          ),
          // Align does the centring. TextAlignVertical.center would push the
          // text 4 px down under the compact density of desktop browsers.
          child: Align(
            alignment: AlignmentDirectional.centerStart,
            child: MergeSemantics(
              child: AppTextField(
                controller: controller,
                semanticLabel: semanticLabel,
                hint: hint,
                fieldStyle: AppFieldStyle.bare,
                style: context.type.body.copyWith(
                  color: context.colors.textH,
                  height: 1.35,
                  leadingDistribution: TextLeadingDistribution.even,
                ),
                onChanged: onChanged,
              ),
            ),
          ),
        ),
      );
}

/// A bare select inside the shared frame ([compact] for table rows).
class NodeSelect extends StatelessWidget {
  const NodeSelect({
    super.key,
    required this.value,
    required this.items,
    required this.onChanged,
    this.label,
    this.compact = false,
  });
  final String value;
  final String? label;
  final List<AppDropdownItem<String>> items;
  final ValueChanged<String>? onChanged;
  final bool compact;

  @override
  Widget build(BuildContext context) => AppDropdown<String>(
        label: label,
        value: value,
        items: items,
        fieldStyle: AppFieldStyle.bare,
        frameBuilder: (_, select) => NodeFieldFrame(
          height: compact ? kNodeFieldHeightCompact : kNodeFieldHeight,
          child: select,
        ),
        onChanged: onChanged == null ? null : (v) => onChanged!(v ?? ''),
      );
}

/// A filter select with its label above the frame.
class NodeFilterSelect extends StatelessWidget {
  const NodeFilterSelect({
    super.key,
    required this.label,
    required this.value,
    required this.options,
    required this.allLabel,
    required this.onChanged,
    this.width,
  });
  final String label;
  final String value;
  final Map<String, String> options;
  final String allLabel;
  final ValueChanged<String> onChanged;

  /// Null fills the parent (inside [NodeFilterBar]).
  final double? width;

  @override
  Widget build(BuildContext context) => SizedBox(
        width: width,
        child: NodeLabeledField(
          label: label,
          child: NodeSelect(
            label: label,
            value: value,
            items: [
              AppDropdownItem('', allLabel),
              for (final e in options.entries) AppDropdownItem(e.key, e.value),
            ],
            onChanged: onChanged,
          ),
        ),
      );
}

/// Filter row: [search] stretches on the left, [selects] keep equal widths,
/// [trailing] (clear filters) sits at the right edge; wraps on narrow widths.
class NodeFilterBar extends StatelessWidget {
  const NodeFilterBar({
    super.key,
    this.search,
    this.selects = const [],
    this.trailing,
  });
  final Widget? search;
  final List<Widget> selects;
  final Widget? trailing;

  @override
  Widget build(BuildContext context) => LayoutBuilder(
        builder: (context, box) {
          final wide = box.maxWidth >= 760;
          if (!wide) {
            return Wrap(
              spacing: AppSpacing.x12,
              runSpacing: AppSpacing.x12,
              crossAxisAlignment: WrapCrossAlignment.end,
              children: [
                if (search != null)
                  SizedBox(width: box.maxWidth, child: search),
                for (final s in selects)
                  SizedBox(
                    width: AppBreakpoints.isMobile(box.maxWidth)
                        ? box.maxWidth
                        : 200,
                    child: s,
                  ),
                if (trailing != null) trailing!,
              ],
            );
          }
          return Row(
            crossAxisAlignment: CrossAxisAlignment.end,
            children: [
              if (search != null) Expanded(flex: 2, child: search!),
              for (final s in selects) ...[
                if (search != null || s != selects.first)
                  const Gap(AppSpacing.x12),
                search == null
                    ? SizedBox(width: 220, child: s)
                    : Expanded(child: s),
              ],
              if (trailing != null) ...[
                const Gap(AppSpacing.x12),
                SizedBox(
                  height: kNodeFieldHeight,
                  child: Center(child: trailing),
                ),
              ],
            ],
          );
        },
      );
}

/// Empty-table line: one sentence and an optional hint and action.
class NodeTableNote extends StatelessWidget {
  const NodeTableNote(this.message, {super.key, this.hint, this.action});
  final String message;
  final String? hint;
  final Widget? action;

  @override
  Widget build(BuildContext context) => Wrap(
        spacing: AppSpacing.x16,
        runSpacing: AppSpacing.x8,
        crossAxisAlignment: WrapCrossAlignment.center,
        children: [
          Column(
            crossAxisAlignment: CrossAxisAlignment.start,
            mainAxisSize: MainAxisSize.min,
            children: [
              Text(message, style: context.type.body),
              if (hint != null) ...[
                const Gap(AppSpacing.x4),
                Text(hint!, style: context.type.small),
              ],
            ],
          ),
          if (action != null) action!,
        ],
      );
}

/// Three faint rows while a table loads.
class NodeTableSkeleton extends StatelessWidget {
  const NodeTableSkeleton({super.key, this.rows = 3});
  final int rows;

  @override
  Widget build(BuildContext context) {
    final c = context.colors;
    return Semantics(
      label: context.l10n.commonLoading,
      child: Column(
        crossAxisAlignment: CrossAxisAlignment.start,
        children: [
          for (var i = 0; i < rows; i++) ...[
            if (i > 0) const Gap(AppSpacing.x12),
            FractionallySizedBox(
              widthFactor: 0.9 - i * 0.2,
              child: Container(
                height: AppSpacing.x12,
                decoration: BoxDecoration(
                  color: c.border,
                  borderRadius: BorderRadius.circular(AppRadius.sm),
                ),
              ),
            ),
          ],
        ],
      ),
    );
  }
}
