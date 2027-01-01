// One-line filter control (Discover filter-area decision K1): a bordered
// button showing "Label  Value ▾" that opens a menu of options. Discover and
// Collection put archetype, rarity and sort on one row of these instead of
// three chip rows, so the card grid starts higher.
//
// A non-default choice is marked by a gold border, so an active filter is
// visible without opening the menu.

import 'package:agent_tale_core/tokens/ui.dart';
import 'package:agent_tale_core/widgets/app_focus_ring.dart';
import 'package:agent_tale_core/widgets/line_icon.dart';
import 'package:flutter/material.dart';

/// One entry of a [FilterMenuButton]. [dot] draws a small colour swatch
/// (archetype accent, rarity colour) before the label.
class FilterMenuOption<T> {
  final T value;
  final String label;
  final Color? dot;
  const FilterMenuOption(this.value, this.label, {this.dot});
}

class FilterMenuButton<T> extends StatefulWidget {
  /// Muted prefix ("Archetype"); null shows the value alone (sort).
  final String? label;

  /// Leading glyph, e.g. [LineIconGlyph.sort].
  final LineIconGlyph? icon;

  final List<FilterMenuOption<T>> options;
  final T value;
  final ValueChanged<T> onSelected;

  /// True when [value] is not the default; draws the gold border.
  final bool active;

  /// False drops the box, for a control that already sits inside one.
  final bool bordered;

  const FilterMenuButton({
    super.key,
    this.label,
    this.icon,
    required this.options,
    required this.value,
    required this.onSelected,
    this.active = false,
    this.bordered = true,
  });

  @override
  State<FilterMenuButton<T>> createState() => _FilterMenuButtonState<T>();
}

class _FilterMenuButtonState<T> extends State<FilterMenuButton<T>> {
  final _menu = MenuController();

  FilterMenuOption<T>? get _current {
    for (final o in widget.options) {
      if (o.value == widget.value) return o;
    }
    return null;
  }

  void _toggle() => _menu.isOpen ? _menu.close() : _menu.open();

  @override
  Widget build(BuildContext context) {
    final c = context.colors;
    final current = _current;
    final valueLabel = current?.label ?? '';
    final label = widget.label;
    final icon = widget.icon;

    final button = Container(
      height: AppSizing.filterControl,
      padding: EdgeInsets.symmetric(
        horizontal: widget.bordered ? AppSpacing.x12 : AppSpacing.x8,
      ),
      decoration: !widget.bordered
          ? null
          : BoxDecoration(
              color: c.card,
              borderRadius: BorderRadius.circular(AppRadius.md),
              border: Border.all(color: widget.active ? c.gold : c.border),
            ),
      child: Row(
        mainAxisSize: MainAxisSize.min,
        children: [
          if (icon != null) ...[
            LineIcon(icon, size: 15, color: c.textM),
            const SizedBox(width: AppSpacing.x6),
          ],
          if (label != null) ...[
            Text(
              label,
              style: context.text.labelMedium!.copyWith(color: c.textM),
            ),
            const SizedBox(width: AppSpacing.x6),
          ],
          if (current?.dot != null) ...[
            _Dot(current!.dot!),
            const SizedBox(width: AppSpacing.x6),
          ],
          Flexible(
            child: Text(
              valueLabel,
              maxLines: 1,
              overflow: TextOverflow.ellipsis,
              style: context.text.labelMedium!
                  .copyWith(color: c.textH, fontWeight: FontWeight.w600),
            ),
          ),
          const SizedBox(width: AppSpacing.x4),
          LineIcon(LineIconGlyph.caret, size: 14, color: c.textM),
        ],
      ),
    );

    return MenuAnchor(
      controller: _menu,
      alignmentOffset: const Offset(0, AppSpacing.x4),
      style: MenuStyle(
        backgroundColor: WidgetStatePropertyAll(c.elevated),
        surfaceTintColor: const WidgetStatePropertyAll(AppColors.transparent),
        shape: WidgetStatePropertyAll(
          RoundedRectangleBorder(
            borderRadius: BorderRadius.circular(AppRadius.md),
            side: BorderSide(color: c.border),
          ),
        ),
      ),
      menuChildren: [
        for (final o in widget.options)
          MenuItemButton(
            onPressed: () => widget.onSelected(o.value),
            leadingIcon: o.dot == null ? null : _Dot(o.dot!),
            trailingIcon: o.value == widget.value
                ? LineIcon(LineIconGlyph.check, size: 14, color: c.textH)
                : null,
            child: Text(
              o.label,
              style: context.text.labelMedium!.copyWith(
                color: o.value == widget.value ? c.textH : c.textB,
              ),
            ),
          ),
      ],
      builder: (context, _, __) => Semantics(
        button: true,
        label: label == null ? valueLabel : '$label: $valueLabel',
        onTap: _toggle,
        excludeSemantics: true,
        // Web maps Enter to ButtonActivateIntent. Space and native Enter
        // use the ActivateIntent already handled by AppFocusRing.
        child: Actions(
          actions: {
            ButtonActivateIntent: CallbackAction<ButtonActivateIntent>(
              onInvoke: (_) {
                _toggle();
                return null;
              },
            ),
          },
          child: AppFocusRing(onTap: _toggle, child: button),
        ),
      ),
    );
  }
}

class _Dot extends StatelessWidget {
  final Color color;
  const _Dot(this.color);

  @override
  Widget build(BuildContext context) => Container(
        width: 8,
        height: 8,
        decoration: BoxDecoration(
          color: color,
          borderRadius: BorderRadius.circular(AppRadius.hair),
        ),
      );
}
