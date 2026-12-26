// The one indeterminate progress indicator. Sizes and stroke widths are a
// fixed scale so a spinner in a search box, a button, a panel and a full
// waiting screen read as the same object; the colour defaults to primary.

import 'package:agent_tale_core/tokens/ui.dart';
import 'package:flutter/material.dart';

enum AppSpinnerSize {
  /// Inline with small text (status lines, chips).
  xs(12, 1.5),

  /// Inside a field, a button or next to a label.
  sm(14, 2),

  /// Search boxes and list rows.
  md(18, 2),

  /// Panel or section loading.
  lg(28, 2.5),

  /// A whole waiting screen.
  xl(44, 3);

  const AppSpinnerSize(this.dimension, this.stroke);
  final double dimension;
  final double stroke;
}

class AppSpinner extends StatelessWidget {
  final AppSpinnerSize size;

  /// Defaults to `primary`.
  final Color? color;

  /// Draws the hairline track under the arc (progress-like screens).
  final bool track;

  /// Accessible name; null keeps the spinner out of the semantics tree
  /// (when a nearby text already says what is loading).
  final String? semanticLabel;

  const AppSpinner({
    super.key,
    this.size = AppSpinnerSize.md,
    this.color,
    this.track = false,
    this.semanticLabel,
  });

  @override
  Widget build(BuildContext context) {
    final c = context.colors;
    final spinner = SizedBox.square(
      dimension: size.dimension,
      child: CircularProgressIndicator(
        strokeWidth: size.stroke,
        color: color ?? c.primary,
        backgroundColor: track ? c.hairline : null,
      ),
    );
    final label = semanticLabel;
    return label == null
        ? ExcludeSemantics(child: spinner)
        : Semantics(label: label, liveRegion: true, child: spinner);
  }
}
