// Scaffold above the app's Navigator, so snackbars cover dialogs and sheets.
import 'package:flutter/material.dart';

/// Wraps the Navigator in `MaterialApp.builder`. A snackbar is drawn by the
/// outermost Scaffold; were that a page's own, it would sit behind the barrier
/// of any open dialog.
class SnackBarHost extends StatelessWidget {
  const SnackBarHost({
    super.key,
    required this.child,
    this.resizeForKeyboard = false,
  });

  final Widget child;

  /// True shrinks the whole app above the on-screen keyboard. By default only
  /// the snackbar moves up and the pages' own Scaffolds handle the keyboard.
  final bool resizeForKeyboard;

  @override
  Widget build(BuildContext context) {
    if (resizeForKeyboard) return Scaffold(body: child);
    final media = MediaQuery.of(context);
    return Scaffold(
      body: OverflowBox(
        alignment: Alignment.topCenter,
        minHeight: media.size.height,
        maxHeight: media.size.height,
        // The Scaffold hides the keyboard inset from its body: hand it back.
        child: MediaQuery(data: media, child: child),
      ),
    );
  }
}
