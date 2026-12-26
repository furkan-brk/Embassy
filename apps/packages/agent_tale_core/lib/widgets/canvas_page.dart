// Full-bleed frame for canvas / editor screens (Legend editor, the Reflexes
// builder). Ordinary module screens use [ModulePage] — a centred, scrolling
// column; a canvas instead fills the whole content area edge to edge and lays
// out its own toolbar, panels and overlays. Before this each editor built its
// own Scaffold (ratchet `pkg-raw-scaffold`).

import 'package:agent_tale_core/tokens/ui.dart';
import 'package:flutter/material.dart';

class CanvasPage extends StatelessWidget {
  final Widget child;

  /// Page surface; defaults to the theme's `bg`.
  final Color? background;

  const CanvasPage({super.key, required this.child, this.background});

  @override
  Widget build(BuildContext context) {
    // A Scaffold (not a bare Material) so snack bars, the keyboard inset and
    // descendant `Scaffold.of` lookups behave exactly as they did.
    return Scaffold(
      backgroundColor: background ?? context.colors.bg,
      body: child,
    );
  }
}
