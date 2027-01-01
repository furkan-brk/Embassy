// Shared form inputs. Text fields and selects use the same widgets so
// the frame, fill, focus ring, label and error styling
// come from one place: the app theme's InputDecorationTheme
// (tokens/app_theme.dart). Screens pass content (label, hint, helper, error)
// and behaviour, never borders, fills or paddings.
//
// `AppFieldStyle.bare` is the one exception to the boxed look: an inline,
// frameless input (an editable headline, a chat composer inside its own
// container, a search box drawn by its parent).

import 'dart:math' as math;

import 'package:agent_tale_core/tokens/ui.dart';
import 'package:agent_tale_core/utils/animations.dart';
import 'package:agent_tale_core/widgets/app_focus_ring.dart';
import 'package:agent_tale_core/widgets/line_icon.dart';
import 'package:flutter/material.dart';
import 'package:flutter/services.dart';

/// Compact, leading checkbox. The label and control share one tap target
/// and one semantics node, including when the field is disabled.
class AppCheckboxRow extends StatelessWidget {
  const AppCheckboxRow({
    super.key,
    required this.value,
    required this.onChanged,
    required this.title,
    this.subtitle,
  });

  final bool value;
  final ValueChanged<bool>? onChanged;
  final Widget title;
  final Widget? subtitle;

  @override
  // Its own Material: the tile paints hover and ripple on the nearest one, and
  // a tinted panel in between would hide them.
  Widget build(BuildContext context) => Material(
        type: MaterialType.transparency,
        child: CheckboxListTile(
          dense: true,
          contentPadding: EdgeInsets.zero,
          controlAffinity: ListTileControlAffinity.leading,
          value: value,
          onChanged: onChanged == null ? null : (v) => onChanged!(v ?? false),
          title: title,
          subtitle: subtitle,
        ),
      );
}

enum AppFieldStyle {
  /// Theme frame and fill (the default).
  boxed,

  /// No frame, no fill, no padding: the parent draws the container.
  bare,
}

class AppTextField extends StatelessWidget {
  final TextEditingController? controller;

  /// Starting text when the caller keeps no controller (read back through
  /// [onChanged]). Ignored when [controller] is set.
  final String? initialValue;
  final FocusNode? focusNode;

  /// Floating label inside the frame.
  final String? label;
  final FloatingLabelBehavior? floatingLabelBehavior;
  final String? hint;

  /// Supporting line under the field (wraps to three lines).
  final String? helper;

  /// Error line under the field; also turns the frame red.
  final String? errorText;

  final Widget? prefixIcon;
  final Widget? suffixIcon;
  final String? prefixText;

  final int? maxLines;
  final int? minLines;
  final int? maxLength;
  final bool obscureText;
  final bool autofocus;
  final bool enabled;
  final bool readOnly;
  final bool expands;

  /// Tighter vertical padding for fields in dense panels and toolbars.
  final bool dense;

  final AppFieldStyle fieldStyle;

  /// Text style override (e.g. a headline-sized inline title).
  final TextStyle? style;
  final TextAlign textAlign;

  /// Vertical text placement inside a fixed-height frame.
  final TextAlignVertical? textAlignVertical;

  /// Off for keys, URLs and model ids.
  final bool autocorrect;
  final bool enableSuggestions;

  final TextInputType? keyboardType;
  final TextInputAction? textInputAction;
  final List<TextInputFormatter>? inputFormatters;
  final ValueChanged<String>? onChanged;
  final ValueChanged<String>? onSubmitted;
  final VoidCallback? onEditingComplete;
  final VoidCallback? onTap;

  /// Fires when a pointer goes down outside the field (commit-on-blur
  /// inspectors).
  final TapRegionCallback? onTapOutside;

  /// Accessible name when there is no visible [label].
  final String? semanticLabel;

  const AppTextField({
    super.key,
    this.controller,
    this.initialValue,
    this.focusNode,
    this.label,
    this.floatingLabelBehavior,
    this.hint,
    this.helper,
    this.errorText,
    this.prefixIcon,
    this.suffixIcon,
    this.prefixText,
    this.maxLines = 1,
    this.minLines,
    this.maxLength,
    this.obscureText = false,
    this.autofocus = false,
    this.enabled = true,
    this.readOnly = false,
    this.expands = false,
    this.dense = false,
    this.fieldStyle = AppFieldStyle.boxed,
    this.style,
    this.textAlign = TextAlign.start,
    this.textAlignVertical,
    this.autocorrect = true,
    this.enableSuggestions = true,
    this.keyboardType,
    this.textInputAction,
    this.inputFormatters,
    this.onChanged,
    this.onSubmitted,
    this.onEditingComplete,
    this.onTap,
    this.onTapOutside,
    this.semanticLabel,
  });

  @override
  Widget build(BuildContext context) {
    final c = context.colors;
    final field = TextFormField(
      controller: controller,
      initialValue: controller == null ? initialValue : null,
      focusNode: focusNode,
      maxLines: obscureText ? 1 : maxLines,
      minLines: minLines,
      maxLength: maxLength,
      obscureText: obscureText,
      autofocus: autofocus,
      enabled: enabled,
      readOnly: readOnly,
      expands: expands,
      textAlign: textAlign,
      textAlignVertical: textAlignVertical,
      autocorrect: autocorrect,
      enableSuggestions: enableSuggestions,
      keyboardType: keyboardType,
      textInputAction: textInputAction,
      inputFormatters: inputFormatters,
      onChanged: onChanged,
      onFieldSubmitted: onSubmitted,
      onEditingComplete: onEditingComplete,
      onTap: onTap,
      onTapOutside: onTapOutside,
      cursorColor: c.primary,
      style: style ?? context.type.body.copyWith(color: c.textH),
      decoration: appInputDecoration(
        context,
        label: label,
        floatingLabelBehavior: floatingLabelBehavior,
        hint: hint,
        helper: helper,
        errorText: errorText,
        prefixIcon: prefixIcon,
        suffixIcon: suffixIcon,
        prefixText: prefixText,
        dense: dense,
        fieldStyle: fieldStyle,
      ),
    );
    return semanticLabel == null
        ? field
        : Semantics(textField: true, label: semanticLabel, child: field);
  }
}

/// The decoration [AppTextField] and [AppDropdown] build on. Exposed for the
/// rare widget that must host a raw input itself (an autocomplete overlay
/// field) so it still reads as the shared field.
InputDecoration appInputDecoration(
  BuildContext context, {
  String? label,
  FloatingLabelBehavior? floatingLabelBehavior,
  String? hint,
  String? helper,
  String? errorText,
  Widget? prefixIcon,
  Widget? suffixIcon,
  String? prefixText,
  bool dense = false,
  AppFieldStyle fieldStyle = AppFieldStyle.boxed,
}) {
  if (fieldStyle == AppFieldStyle.bare) {
    return InputDecoration(
      hintText: hint,
      prefixIcon: prefixIcon,
      suffixIcon: suffixIcon,
      prefixText: prefixText,
      errorText: errorText,
      isDense: true,
      filled: false,
      contentPadding: EdgeInsets.zero,
      border: InputBorder.none,
      enabledBorder: InputBorder.none,
      focusedBorder: InputBorder.none,
      disabledBorder: InputBorder.none,
      counterText: '',
    );
  }
  return InputDecoration(
    labelText: label,
    floatingLabelBehavior: floatingLabelBehavior,
    hintText: hint,
    helperText: helper,
    helperMaxLines: 3,
    errorText: errorText,
    errorMaxLines: 3,
    prefixIcon: prefixIcon,
    prefixIconConstraints: dense
        ? const BoxConstraints(
            minWidth: AppSpacing.x32,
            minHeight: AppSpacing.x32,
          )
        : null,
    suffixIcon: suffixIcon,
    suffixIconConstraints: dense
        ? const BoxConstraints(
            minWidth: AppSpacing.x32,
            minHeight: AppSpacing.x32,
          )
        : null,
    prefixText: prefixText,
    isDense: dense,
    contentPadding: dense
        ? const EdgeInsets.symmetric(
            horizontal: AppSpacing.md,
            vertical: AppSpacing.x10,
          )
        : null,
  );
}

/// One option of an [AppDropdown].
class AppDropdownItem<T> {
  final T value;
  final String label;

  /// Optional custom row (icon + text); [label] stays the accessible name.
  final Widget? child;
  const AppDropdownItem(this.value, this.label, {this.child});
}

/// Controlled select in the shared field frame: [value] always reflects the
/// caller's state (a value missing from [items] shows the hint instead of
/// asserting), [onChanged] null disables it.
///
/// Opens a theme-matched [MenuAnchor] popover aligned directly below the field
/// with a hairline border, soft theme shadow, hover tint and an active check
/// indicator instead of Material's legacy borderless full-elevation popup.
/// The menu is exactly as wide as the field.
class AppDropdown<T> extends StatefulWidget {
  final T? value;
  final List<AppDropdownItem<T>> items;
  final ValueChanged<T?>? onChanged;
  final String? label;
  final String? hint;
  final String? helper;
  final String? errorText;
  final bool dense;

  /// [AppFieldStyle.bare] drops the frame for a select that sits inline in
  /// a row the parent already frames (a key/value line).
  final AppFieldStyle fieldStyle;

  /// Draws the caller's own frame around a [AppFieldStyle.bare] select. The
  /// frame becomes the click target and the box the menu lines up with; a
  /// frame placed outside the dropdown would leave the menu inset by its
  /// padding.
  final Widget Function(BuildContext context, Widget select)? frameBuilder;

  /// For selects sized to their current value: the menu starts at the field's
  /// width and grows to fit longer options instead of cutting them.
  final bool menuGrows;

  const AppDropdown({
    super.key,
    required this.value,
    required this.items,
    required this.onChanged,
    this.label,
    this.hint,
    this.helper,
    this.errorText,
    this.dense = true,
    this.fieldStyle = AppFieldStyle.boxed,
    this.frameBuilder,
    this.menuGrows = false,
  }) : assert(
          frameBuilder == null || fieldStyle == AppFieldStyle.bare,
          'frameBuilder replaces the shared frame, so the select must be bare',
        );

  @override
  State<AppDropdown<T>> createState() => _AppDropdownState<T>();
}

class _AppDropdownState<T> extends State<AppDropdown<T>> {
  static const double _maxMenuWidth = 360;

  final MenuController _menu = MenuController();
  final GlobalKey _anchorKey = GlobalKey();
  bool _open = false;
  bool _hovered = false;
  double? _menuWidth;

  AppDropdownItem<T>? get _selectedItem {
    for (final item in widget.items) {
      if (item.value == widget.value) return item;
    }
    return null;
  }

  void _toggle() {
    if (widget.onChanged == null) return;
    if (_menu.isOpen) {
      _menu.close();
      return;
    }
    final box = _anchorKey.currentContext?.findRenderObject() as RenderBox?;
    final width = (box != null && box.hasSize && box.size.width > 0)
        ? box.size.width
        : null;
    if (width != null && width != _menuWidth) {
      setState(() => _menuWidth = width);
    }
    _menu.open();
  }

  void _select(T value) {
    _menu.close();
    widget.onChanged?.call(value);
  }

  @override
  Widget build(BuildContext context) {
    final c = context.colors;
    final enabled = widget.onChanged != null;
    final selected = _selectedItem;
    final known = selected != null;
    final bare = widget.fieldStyle == AppFieldStyle.bare;

    final valueStyle = context.type.body.copyWith(
      color: enabled ? c.textH : c.textM,
    );
    final displayText = selected?.label ?? widget.hint ?? '';
    final Widget displayWidget = selected != null
        ? (selected.child ??
            Text(
              selected.label,
              maxLines: 1,
              overflow: TextOverflow.ellipsis,
              style: valueStyle,
            ))
        : (widget.hint != null
            ? Text(
                widget.hint!,
                maxLines: 1,
                overflow: TextOverflow.ellipsis,
                style: context.type.body.copyWith(color: c.textM),
              )
            : const SizedBox.shrink());

    final caretColor = _open
        ? c.primary
        : (enabled ? c.textM : c.textM.withValues(alpha: 0.4));

    final triggerRow = Row(
      children: [
        Expanded(
          child: DefaultTextStyle.merge(
            style: valueStyle,
            maxLines: 1,
            overflow: TextOverflow.ellipsis,
            child: displayWidget,
          ),
        ),
        const Gap(AppSpacing.x8),
        AnimatedRotation(
          turns: _open ? 0.5 : 0.0,
          duration: AppAnimations.fast,
          child: LineIcon(
            LineIconGlyph.caret,
            size: 16,
            color: caretColor,
          ),
        ),
      ],
    );

    final Widget triggerSurface = bare
        ? ConstrainedBox(
            constraints: BoxConstraints(
              minHeight: widget.dense ? AppSpacing.x24 : AppSpacing.x36,
            ),
            child: Align(
              alignment: AlignmentDirectional.centerStart,
              child: triggerRow,
            ),
          )
        : InputDecorator(
            isEmpty: !known && (widget.hint == null || widget.hint!.isEmpty),
            isFocused: _open,
            isHovering: _hovered && enabled,
            decoration: appInputDecoration(
              context,
              label: widget.label,
              helper: widget.helper,
              errorText: widget.errorText,
              dense: widget.dense,
            ).copyWith(
              enabled: enabled,
              fillColor: !enabled
                  ? c.card2
                  : (_hovered && !_open
                      ? c.card2.withValues(alpha: 0.45)
                      : null),
              contentPadding: EdgeInsets.symmetric(
                horizontal: AppSpacing.md,
                vertical: widget.dense ? AppSpacing.x10 : AppSpacing.md,
              ),
            ),
            child: triggerRow,
          );

    final semanticName = widget.label == null
        ? displayText
        : (displayText.isEmpty
            ? widget.label!
            : '${widget.label}: $displayText');

    final frame = widget.frameBuilder;
    final menuWidth = _menuWidth;
    final maxMenuWidth = menuWidth == null || widget.menuGrows
        ? math.max(menuWidth ?? 0, _maxMenuWidth)
        : menuWidth;

    return MenuAnchor(
      controller: _menu,
      alignmentOffset: Offset(
        0,
        bare && frame == null ? AppSpacing.x6 : AppSpacing.x4,
      ),
      // By default the size limits below reach only an invisible outer box
      // and the visible panel shrinks to its longest option.
      crossAxisUnconstrained: false,
      onOpen: () {
        if (mounted && !_open) setState(() => _open = true);
      },
      onClose: () {
        if (mounted && _open) setState(() => _open = false);
      },
      style: MenuStyle(
        // Compact density (web and desktop) takes 8 px off the minimum width.
        visualDensity: VisualDensity.standard,
        backgroundColor: WidgetStatePropertyAll(c.elevated),
        surfaceTintColor: const WidgetStatePropertyAll(AppColors.transparent),
        shadowColor: WidgetStatePropertyAll(c.shadow),
        elevation: const WidgetStatePropertyAll(3),
        padding: const WidgetStatePropertyAll(
          EdgeInsets.all(AppSpacing.x4),
        ),
        minimumSize: WidgetStatePropertyAll(Size(menuWidth ?? 180, 0)),
        maximumSize: WidgetStatePropertyAll(Size(maxMenuWidth, 320)),
        shape: WidgetStatePropertyAll(
          RoundedRectangleBorder(
            borderRadius: BorderRadius.circular(AppRadius.md),
            side: BorderSide(color: c.border),
          ),
        ),
      ),
      menuChildren: [
        for (final item in widget.items)
          // Full width, so the selected tint and check reach the panel edge.
          SizedBox(
            width: double.infinity,
            child: _buildMenuItem(
              context,
              item,
              known && item.value == widget.value,
            ),
          ),
      ],
      builder: (context, _, __) => KeyedSubtree(
        key: _anchorKey,
        child: MouseRegion(
          onEnter: (_) {
            if (!_hovered) setState(() => _hovered = true);
          },
          onExit: (_) {
            if (_hovered) setState(() => _hovered = false);
          },
          child: Semantics(
            button: true,
            enabled: enabled,
            label: semanticName,
            onTap: enabled ? _toggle : null,
            excludeSemantics: true,
            child: Actions(
              actions: {
                ButtonActivateIntent: CallbackAction<ButtonActivateIntent>(
                  onInvoke: (_) {
                    _toggle();
                    return null;
                  },
                ),
              },
              child: AppFocusRing(
                onTap: enabled ? _toggle : null,
                child: frame?.call(context, triggerSurface) ?? triggerSurface,
              ),
            ),
          ),
        ),
      ),
    );
  }

  Widget _buildMenuItem(
    BuildContext context,
    AppDropdownItem<T> item,
    bool isSelected,
  ) {
    final c = context.colors;
    final itemStyle = context.type.body.copyWith(
      color: isSelected ? c.textH : c.textB,
      fontWeight: isSelected ? FontWeight.w600 : FontWeight.w400,
    );
    return MenuItemButton(
      onPressed: () => _select(item.value),
      style: ButtonStyle(
        visualDensity: Theme.of(context).visualDensity,
        minimumSize: const WidgetStatePropertyAll(Size(0, AppSpacing.x36)),
        padding: const WidgetStatePropertyAll(
          EdgeInsets.symmetric(
            horizontal: AppSpacing.x10,
            vertical: AppSpacing.x6,
          ),
        ),
        shape: WidgetStatePropertyAll(
          RoundedRectangleBorder(
            borderRadius: BorderRadius.circular(AppRadius.sm),
          ),
        ),
        backgroundColor: WidgetStateProperty.resolveWith((states) {
          if (isSelected) return c.card2;
          if (states.contains(WidgetState.hovered) ||
              states.contains(WidgetState.focused)) {
            return c.card2.withValues(alpha: 0.65);
          }
          return AppColors.transparent;
        }),
        overlayColor: WidgetStatePropertyAll(
          c.primary.withValues(alpha: 0.06),
        ),
      ),
      trailingIcon: isSelected
          ? LineIcon(LineIconGlyph.check, size: 14, color: c.primary)
          : null,
      child: DefaultTextStyle.merge(
        style: itemStyle,
        maxLines: 1,
        overflow: TextOverflow.ellipsis,
        child: item.child ??
            Text(
              item.label,
              maxLines: 1,
              overflow: TextOverflow.ellipsis,
              style: itemStyle,
            ),
      ),
    );
  }
}
