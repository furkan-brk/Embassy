// One list-row language. Settings rows, Embassy rows, member lists, search
// hits and notifications all draw the same thing: optional leading mark, a
// title with an optional supporting line, an optional trailing control, a
// hairline under it. Before this each screen hand-built that Row inside its
// own Container + bottom BorderSide, and the clickable ones each wired their
// own MouseRegion hover with a slightly different fill.
//
// Clickable rows (onTap set) tint to `card2` on hover and keyboard focus and
// activate on Enter. `selected` marks the keyboard-highlighted row of a menu
// or result list: same tint plus a 2px primary edge, and the row scrolls
// itself into view when it becomes selected.
//
// [ListRowStyle.hairline] text lines up with the section heading, so its tint
// reaches [ListRow.hairlineBleed] past the row on both sides instead of
// starting at the first letter. A parent that clips at the row's own edge (a
// ListView) needs that much horizontal padding.
//
// [ListRowStyle.tile] is the rounded rail entry (Dungeon Master projects and
// chats): selected tiles carry a 1px border, and [hoverTrailing] swaps in
// row actions while the tile is hovered, focused or selected.

import 'package:agent_tale_core/tokens/ui.dart';
import 'package:agent_tale_core/utils/animations.dart';
import 'package:flutter/material.dart';

enum ListRowStyle {
  /// Hairline under the row, no side padding: rows stacked in a page
  /// section (Settings, Embassy, members).
  hairline,

  /// No divider, side padding: rows inside a menu or overlay (search
  /// results, notifications).
  plain,

  /// Rounded tile with a border when selected, no divider: entries of a
  /// side rail (Dungeon Master projects and chats).
  tile,
}

class ListRow extends StatefulWidget {
  final Widget? leading;

  /// Primary line. Ignored when [child] is set.
  final String? title;

  /// Supporting line under [title].
  final String? subtitle;

  /// Custom middle content in place of [title]/[subtitle].
  final Widget? child;

  final Widget? trailing;

  /// Put wide actions below the title when the row has little room.
  final bool adaptiveTrailing;

  /// Shown instead of [trailing] while the row is hovered, focused or
  /// selected (row actions such as rename/delete).
  final Widget? hoverTrailing;

  final VoidCallback? onTap;

  /// Keyboard-highlighted row of a list the user arrows through.
  final bool selected;

  final ListRowStyle style;

  /// [ListRowStyle.tile] only: tints the selected tile with this colour
  /// instead of `card2` and a neutral border.
  final Color? selectedAccent;

  /// Tighter vertical padding (menu rows).
  final bool dense;

  /// Overrides the style's padding.
  final EdgeInsetsGeometry? padding;

  final CrossAxisAlignment crossAxisAlignment;

  /// Accessible name for the whole row; when null the row's own text is read.
  final String? semanticLabel;

  /// How far a [ListRowStyle.hairline] tint reaches past the row's sides.
  /// Rows whose [padding] already insets the content keep the tint inside.
  static const double hairlineBleed = AppSpacing.x12;

  const ListRow({
    super.key,
    this.leading,
    this.title,
    this.subtitle,
    this.child,
    this.trailing,
    this.adaptiveTrailing = false,
    this.hoverTrailing,
    this.onTap,
    this.selected = false,
    this.style = ListRowStyle.hairline,
    this.selectedAccent,
    this.dense = false,
    this.padding,
    this.crossAxisAlignment = CrossAxisAlignment.center,
    this.semanticLabel,
  });

  @override
  State<ListRow> createState() => _ListRowState();
}

class _ListRowState extends State<ListRow> {
  bool _hovered = false;
  bool _focused = false;

  @override
  void didUpdateWidget(ListRow oldWidget) {
    super.didUpdateWidget(oldWidget);
    if (widget.selected && !oldWidget.selected) {
      WidgetsBinding.instance.addPostFrameCallback((_) {
        if (!mounted) return;
        Scrollable.ensureVisible(
          context,
          alignmentPolicy: ScrollPositionAlignmentPolicy.keepVisibleAtEnd,
        );
      });
    }
  }

  EdgeInsetsGeometry get _padding {
    final v = widget.dense ? AppSpacing.x7 : AppSpacing.x12;
    return widget.padding ??
        switch (widget.style) {
          ListRowStyle.plain =>
            EdgeInsets.symmetric(horizontal: AppSpacing.x16, vertical: v),
          ListRowStyle.tile =>
            EdgeInsets.symmetric(horizontal: AppSpacing.x12, vertical: v),
          ListRowStyle.hairline => EdgeInsets.symmetric(vertical: v),
        };
  }

  @override
  Widget build(BuildContext context) {
    final c = context.colors;
    final onTap = widget.onTap;
    final lit = widget.selected || (onTap != null && (_hovered || _focused));
    final leading = widget.leading;
    final trailing = (widget.hoverTrailing != null &&
            (widget.selected || _hovered || _focused))
        ? widget.hoverTrailing
        : widget.trailing;
    final tile = widget.style == ListRowStyle.tile;
    final accent = widget.selectedAccent;
    final litFill = (tile && widget.selected && accent != null)
        ? accent.withValues(alpha: 0.12)
        : c.card2;
    // Fade alpha on the target hue rather than lerping from transparent black
    // (0x00000000), which flashes muddy dark gray mid-hover on light surfaces.
    final fill = lit ? litFill : litFill.withValues(alpha: 0);
    final tileBorder = accent?.withValues(alpha: 0.4) ?? c.border;

    final middle = widget.child ??
        Column(
          crossAxisAlignment: CrossAxisAlignment.start,
          mainAxisSize: MainAxisSize.min,
          children: [
            if (widget.title != null)
              Text(
                widget.title!,
                maxLines: 2,
                overflow: TextOverflow.ellipsis,
                style: context.type.body
                    .copyWith(color: c.textH, fontWeight: FontWeight.w600),
              ),
            if (widget.subtitle != null) ...[
              const SizedBox(height: AppSpacing.x2),
              Text(widget.subtitle!, style: context.type.small),
            ],
          ],
        );

    Widget content(bool stack) => Row(
          crossAxisAlignment: widget.crossAxisAlignment,
          children: [
            if (leading != null) ...[
              leading,
              SizedBox(width: tile ? AppSpacing.x8 : AppSpacing.x12),
            ],
            Expanded(
              child: stack && trailing != null
                  ? Column(
                      crossAxisAlignment: CrossAxisAlignment.start,
                      children: [middle, const Gap(AppSpacing.x8), trailing],
                    )
                  : middle,
            ),
            if (!stack && trailing != null) ...[
              SizedBox(width: tile ? AppSpacing.x8 : AppSpacing.x16),
              trailing,
            ],
          ],
        );
    final body = widget.adaptiveTrailing && trailing != null
        ? LayoutBuilder(
            builder: (context, box) => content(
              AppBreakpoints.isMobile(
                box.maxWidth / MediaQuery.textScalerOf(context).scale(1),
              ),
            ),
          )
        : content(false);
    final padding = _padding;
    final bleed = padding.horizontal == 0 ? ListRow.hairlineBleed : 0.0;
    final row = widget.style == ListRowStyle.hairline
        ? Stack(
            clipBehavior: Clip.none,
            fit: StackFit.passthrough,
            children: [
              Positioned(
                left: -bleed,
                right: -bleed,
                top: 0,
                bottom: 0,
                child: AnimatedContainer(
                  duration: AppAnimations.hoverDuration,
                  curve: AppAnimations.hoverCurve,
                  decoration: BoxDecoration(
                    color: fill,
                    borderRadius: BorderRadius.circular(AppRadius.sm),
                  ),
                ),
              ),
              Container(
                padding: padding,
                decoration: BoxDecoration(
                  border: Border(bottom: BorderSide(color: c.hairline)),
                ),
                child: body,
              ),
            ],
          )
        : AnimatedContainer(
            duration: AppAnimations.hoverDuration,
            curve: AppAnimations.hoverCurve,
            padding: padding,
            decoration: tile
                ? BoxDecoration(
                    color: fill,
                    borderRadius: BorderRadius.circular(AppRadius.sm),
                    border: Border.all(
                      color: widget.selected
                          ? tileBorder
                          : tileBorder.withValues(alpha: 0),
                    ),
                  )
                : BoxDecoration(
                    color: fill,
                    border: Border(
                      left: BorderSide(
                        color: widget.selected
                            ? c.primary
                            : c.primary.withValues(alpha: 0),
                        width: 2,
                      ),
                    ),
                  ),
            child: body,
          );

    if (onTap == null) {
      return widget.semanticLabel == null
          ? row
          : Semantics(
              label: widget.semanticLabel,
              container: true,
              child: row,
            );
    }
    return Semantics(
      button: true,
      selected: widget.selected,
      label: widget.semanticLabel,
      container: true,
      child: FocusableActionDetector(
        mouseCursor: SystemMouseCursors.click,
        onShowFocusHighlight: (v) => setState(() => _focused = v),
        actions: {
          ActivateIntent:
              CallbackAction<ActivateIntent>(onInvoke: (_) => onTap()),
        },
        // Hover through MouseRegion (see HoverCard).
        child: MouseRegion(
          onEnter: (_) => setState(() => _hovered = true),
          onExit: (_) => setState(() => _hovered = false),
          child: GestureDetector(
            behavior: HitTestBehavior.opaque,
            onTap: onTap,
            child: row,
          ),
        ),
      ),
    );
  }
}
