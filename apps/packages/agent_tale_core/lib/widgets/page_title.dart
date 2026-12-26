// lib/view/widget/general/page_title.dart
//
// Per-route document title (browser tab / history entry / share-sheet).
//
// Flutter's own `Title` widget only writes the title when it builds, so a
// nested `Title` leaves its value behind after its route is gone (going from
// an agent page back to Discover would keep "Foo — Agent Tale" in the tab).
// `PageTitle` keeps every mounted instance on a small stack instead: the most
// recently mounted one owns the title, and when it unmounts the next one down
// (or the app default, `l10n.appTitle`) is re-applied.

import 'dart:async' show unawaited;

import 'package:agent_tale_core/tokens/ui.dart';
import 'package:flutter/material.dart';
import 'package:flutter/services.dart';

/// Ordered registry of the titles requested by mounted [PageTitle]s.
///
/// Pure Dart (no platform calls) so the ownership rules are unit-testable.
/// The last-registered owner wins; a `null` title means "this page has no
/// title yet" (e.g. still loading) and resolves to the fallback rather than
/// letting an older page's title leak through.
class PageTitleStack {
  final List<_Entry> _entries = [];

  /// Registers [owner] on top of the stack (or moves it there if present).
  void push(Object owner, String? title) {
    _entries
      ..removeWhere((e) => identical(e.owner, owner))
      ..add(_Entry(owner, title));
  }

  /// Changes [owner]'s title in place, keeping its stack position.
  void update(Object owner, String? title) {
    for (final e in _entries) {
      if (identical(e.owner, owner)) {
        e.title = title;
        return;
      }
    }
  }

  /// Drops [owner] from the stack; a no-op if it is not registered.
  void remove(Object owner) =>
      _entries.removeWhere((e) => identical(e.owner, owner));

  /// The title that should currently be shown.
  String resolve(String fallback) {
    if (_entries.isEmpty) return fallback;
    final top = _entries.last.title;
    return (top == null || top.trim().isEmpty) ? fallback : top;
  }

  bool get isEmpty => _entries.isEmpty;
}

class _Entry {
  _Entry(this.owner, this.title);
  final Object owner;
  String? title;
}

/// Sets the document title to [title] while this widget is mounted.
///
/// Pass `null` while the page's data is still loading: the app default
/// (`l10n.appTitle`) is shown until a real title arrives.
class PageTitle extends StatefulWidget {
  const PageTitle({super.key, required this.title, required this.child});

  final String? title;
  final Widget child;

  /// Shared by every [PageTitle] in the app.
  @visibleForTesting
  static final PageTitleStack stack = PageTitleStack();

  @override
  State<PageTitle> createState() => _PageTitleState();
}

class _PageTitleState extends State<PageTitle> {
  // Cached so dispose() can re-apply the fallback without touching inherited
  // widgets (l10n/Theme lookups are illegal once the element is unmounting).
  String _fallback = '';
  int _color = 0;

  @override
  void initState() {
    super.initState();
    PageTitle.stack.push(this, widget.title);
  }

  @override
  void didChangeDependencies() {
    super.didChangeDependencies();
    _fallback = context.l10n.appTitle;
    _color = Theme.of(context).colorScheme.primary.toARGB32();
    // Also runs after a theme switch, re-asserting this page's title over
    // the one MaterialApp's root `Title` just wrote.
    _apply();
  }

  @override
  void didUpdateWidget(covariant PageTitle oldWidget) {
    super.didUpdateWidget(oldWidget);
    if (oldWidget.title != widget.title) {
      PageTitle.stack.update(this, widget.title);
      _apply();
    }
  }

  @override
  void dispose() {
    PageTitle.stack.remove(this);
    _apply();
    super.dispose();
  }

  void _apply() {
    unawaited(
      SystemChrome.setApplicationSwitcherDescription(
        ApplicationSwitcherDescription(
          label: PageTitle.stack.resolve(_fallback),
          primaryColor: _color,
        ),
      ),
    );
  }

  @override
  Widget build(BuildContext context) => widget.child;
}
