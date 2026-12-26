// Shared in-content search box. Extracted from discover_store_screen.dart
// (where it was `_DiscoverSearchField`) when Guilds gained search in v3.44 —
// the two screens need identical behaviour, and the InputBorder workaround
// below is subtle enough that duplicating it would be a liability.
//
// Decoupled from any specific controller: it takes the observable it should
// mirror plus an onChanged callback, so Store, Guilds and any future search
// surface can share one implementation.

import 'package:agent_tale_core/tokens/ui.dart';
import 'package:agent_tale_core/widgets/app_form_fields.dart';
import 'package:agent_tale_core/widgets/app_search_frame.dart';
import 'package:agent_tale_core/widgets/line_icon.dart';
import 'package:flutter/material.dart';
import 'package:get/get.dart';

class AppSearchField extends StatefulWidget {
  /// Hint text. Callers pass a localized string (`context.l10n.*`).
  final String placeholder;

  /// The controller-owned search term. Mirrored one-way into the text field
  /// so external edits (e.g. the global top-bar field, or a "clear filters"
  /// action) show up here without fighting the user's caret.
  final RxString value;

  /// Called on every keystroke. Debouncing belongs in the controller, not
  /// here — see GuildController/StoreController, which both debounce before
  /// hitting the API.
  final ValueChanged<String> onChanged;

  const AppSearchField({
    super.key,
    required this.placeholder,
    required this.value,
    required this.onChanged,
  });

  @override
  State<AppSearchField> createState() => _AppSearchFieldState();
}

class _AppSearchFieldState extends State<AppSearchField> {
  late final TextEditingController _tc;
  late final Worker _worker;

  @override
  void initState() {
    super.initState();
    _tc = TextEditingController(text: widget.value.value);
    _worker = ever(widget.value, (String v) {
      if (_tc.text != v) _tc.text = v;
    });
  }

  @override
  void dispose() {
    _worker.dispose();
    _tc.dispose();
    super.dispose();
  }

  @override
  Widget build(BuildContext context) {
    final c = context.colors;
    return AppSearchFrame(
      height: AppSizing.toolbarControl,
      decoration: BoxDecoration(
        color: c.card,
        borderRadius: BorderRadius.circular(AppRadius.lg),
        border: Border.all(color: c.border),
      ),
      icon: LineIcon(LineIconGlyph.search, color: c.textM, size: 18),
      gap: AppSpacing.x10,
      field: AppTextField(
        controller: _tc,
        onChanged: widget.onChanged,
        fieldStyle: AppFieldStyle.bare,
        hint: widget.placeholder,
        style: context.text.bodyMedium!.copyWith(color: c.textH),
      ),
    );
  }
}
