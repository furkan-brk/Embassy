// Product name as a logo — the brand rule: the first word, then the family in a
// box. "Agent" + a FILLED "Tale" box for the main product; "Finter" + an
// OUTLINED "Tail" box. Embassy is its name alone, without a box.
// Inside a sentence the name stays plain text; use this only where the name
// stands as a logo (sidebar brand row, loading screen, sign-in headers).
//
// Every measure is a ratio of the name's font size (em), taken from the
// showcase's canonical definition (apps/showcase/src/styles/base.css `.tk`,
// table in apps/showcase/public/brand/README.md):
//   box padding   horizontal 0.22 em (≥ 4 px), top 0.02 em, bottom 0.06 em
//   corner        0.14 em (≥ 3 px)
//   name ↔ box    a real space character + 0.12 em (≥ 3 px)
//   Tail outline  0.06 em (≥ 1 px), drawn inside the box (box size = Tale's)
// Colours come from the surrounding palette, so the same widget is right on
// the page, inside a ShellScope (sidebar) and in the dark theme: name and Tale
// fill = textH, Tale letters = bg (hollow), Tail text = textM, Tail outline =
// borderStrong. `onDark` forces the dark palette for a dark surface that is
// not themed as one (Finter's always-midnight sidebar).

import 'dart:math' as math;

import 'package:agent_tale_core/tokens/ui.dart';
import 'package:agent_tale_core/widgets/brand_mark.dart';
import 'package:flutter/material.dart';

export 'package:agent_tale_core/widgets/brand_mark.dart' show BrandProduct;

/// Em ratios of the boxed family name (see the file header).
abstract final class BrandWordmarkMetrics {
  static const padX = 0.22;
  static const padTop = 0.02;
  static const padBottom = 0.06;
  static const radius = 0.14;
  static const gap = 0.12;
  static const outline = 0.06;
  static const letterSpacing = -0.02;

  static const minPadX = 4.0;
  static const minGap = 3.0;
  static const minRadius = 3.0;
  static const minOutline = 1.0;

  /// Mark height and mark ↔ name gap when [BrandWordmark.showMark] is set.
  static const mark = 1.3;
  static const markGap = 0.4;
}

typedef _M = BrandWordmarkMetrics;

class BrandWordmark extends StatelessWidget {
  final BrandProduct product;

  /// Font size of the name in logical pixels; defaults to the h3 role (20).
  final double? size;

  /// Force the dark-surface colours (light Tale fill, light-muted Tail).
  final bool onDark;

  /// Draw the product's mark on the left. Ignored for products without one in
  /// the app (see [BrandProduct.hasMark]).
  final bool showMark;

  /// Merged over the base style (Inter 600). Its colour, when set, overrides
  /// the name colour only.
  final TextStyle? style;

  const BrandWordmark({
    super.key,
    required this.product,
    this.size,
    this.onDark = false,
    this.showMark = false,
    this.style,
  });

  @override
  Widget build(BuildContext context) {
    final c = onDark ? AppColors.dark : context.colors;

    final base = context.type.h3.copyWith(fontWeight: FontWeight.w600);
    final merged = base.merge(style);
    final em = size ?? merged.fontSize!;
    final nameStyle =
        merged.apply(fontSizeFactor: em / (merged.fontSize!)).copyWith(
              color: style?.color ?? c.textH,
              letterSpacing: _M.letterSpacing * em,
            );

    final radius =
        BorderRadius.circular(math.max(_M.radius * em, _M.minRadius));
    final padX = math.max(_M.padX * em, _M.minPadX);
    final family = product.family;
    final boxText = Text(
      family ?? '',
      maxLines: 1,
      softWrap: false,
      textScaler: TextScaler.noScaling,
      style: nameStyle.copyWith(
        height: 1,
        leadingDistribution: TextLeadingDistribution.even,
        color: product.filled ? c.bg : c.textM,
      ),
    );
    final box = Container(
      padding:
          EdgeInsets.fromLTRB(padX, _M.padTop * em, padX, _M.padBottom * em),
      decoration: product.filled
          ? BoxDecoration(color: c.textH, borderRadius: radius)
          : null,
      // Foreground so the outline never changes the box size (CSS draws it
      // as an inset box-shadow).
      foregroundDecoration: product.filled
          ? null
          : BoxDecoration(
              borderRadius: radius,
              border: Border.all(
                color: c.borderStrong,
                width: math.max(_M.outline * em, _M.minOutline),
              ),
            ),
      child: boxText,
    );

    // "Agent " + box on one baseline, like the site's inline span.
    Widget word = Text.rich(
      TextSpan(
        style: nameStyle,
        children: [
          TextSpan(text: family == null ? product.first : '${product.first} '),
          if (family != null)
            WidgetSpan(
              alignment: PlaceholderAlignment.baseline,
              baseline: TextBaseline.alphabetic,
              child: Padding(
                padding:
                    EdgeInsets.only(left: math.max(_M.gap * em, _M.minGap)),
                child: box,
              ),
            ),
        ],
      ),
      maxLines: 1,
      softWrap: false,
      overflow: TextOverflow.clip,
      // A logotype keeps its size under text zoom (WCAG 1.4.4 exemption), so
      // it never wraps out of a fixed-height brand row.
      textScaler: TextScaler.noScaling,
    );

    if (showMark && product.hasMark) {
      word = Row(
        mainAxisSize: MainAxisSize.min,
        children: [
          BrandMark(size: _M.mark * em, product: product, onDark: onDark),
          SizedBox(width: _M.markGap * em),
          word,
        ],
      );
    }

    return Semantics(
      label: product.label,
      excludeSemantics: true,
      child: word,
    );
  }
}
