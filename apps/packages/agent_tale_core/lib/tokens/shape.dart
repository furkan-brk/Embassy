// Shape tokens — corner radii and elevation shadows.

import 'package:flutter/material.dart';

import 'colors.dart';

/// Corner radius scale. Every rounded corner in a view uses one of these —
/// a numeric literal in `BorderRadius.circular(…)` is a CI ratchet violation
/// (`raw-radius`). Snap a design value to the nearest step: 5–7 → [xs],
/// 8–9 → [sm], 10–12 → [md], 13–18 → [lg], 20+ → [xl]. Tail & Tale scale:
/// sm-6 badge box ([xs]), md-10 input/button ([md]), lg-16 card / page
/// frame ([lg]), xl-24 dark block / hero ([xl]), pill.
class AppRadius {
  /// Thin bars and tiny dots (progress tracks, legend swatches).
  static const hair = 2.0;

  /// The square-ish corner of a chat bubble tail, scrollbar thumbs.
  static const xxs = 4.0;
  static const xs = 6.0;
  static const sm = 8.0;
  static const md = 10.0;
  static const lg = 16.0;
  static const xl = 24.0;
  static const pill = 999.0;
}

/// Elevation shadows keyed to the theme's `shadow` token. Tail & Tale has a
/// single depth step — `shadow-float` (0 8px 24px, Midnight @ 6 %) — and only
/// floating surfaces (menus, popovers, flyouts) should cast it; cards use a
/// hairline edge instead. [sm] / [md] / [lg] are kept for existing callers
/// and all resolve to (or just under) that one float.
class AppShadows {
  /// shadow-float — 0 8px 24px, `shadow`.
  static List<BoxShadow> float(BuildContext ctx) => [
        BoxShadow(
          color: ctx.colors.shadow,
          blurRadius: 24,
          offset: const Offset(0, 8),
        ),
      ];

  static List<BoxShadow> sm(BuildContext ctx) => [
        BoxShadow(
          color: ctx.colors.shadow,
          blurRadius: 12,
          offset: const Offset(0, 4),
        ),
      ];

  static List<BoxShadow> md(BuildContext ctx) => float(ctx);

  static List<BoxShadow> lg(BuildContext ctx) => float(ctx);

  /// Halo cast by high-emphasis primary CTAs (e.g. the auth Sign-In button),
  /// toned down to the float level and tinted by `primary`.
  static List<BoxShadow> primaryGlow(BuildContext ctx) => [
        BoxShadow(
          color: ctx.colors.primary.withValues(alpha: 0.12),
          blurRadius: 24,
          offset: const Offset(0, 8),
        ),
      ];
}
