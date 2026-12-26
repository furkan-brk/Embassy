// Spacing tokens — the SINGLE source of truth for padding/margins/gaps.
// Magic-number spacing is banned in views (FRONTEND_RULES.md); every value
// used in a layout must come from [AppSpacing] (or [Gap] for inter-widget
// gaps). Component dimensions (icon 21, avatar 34…) are NOT spacing — they
// belong to AppSizing or the component itself.

import 'package:flutter/widgets.dart';

import 'breakpoints.dart';

class AppSpacing {
  // ── Semantic scale (preferred for new layouts) ────────────────────────────
  static const xs = 4.0;
  static const sm = 8.0;
  static const md = 12.0;
  static const lg = 16.0;
  static const xl = 24.0;
  static const xxl = 32.0;
  static const xxxl = 48.0;

  // ── Pixel-fidelity scale ──────────────────────────────────────────────────
  // The dc.html design uses a denser step set than the semantic scale
  // (2,3,4,6,7,8,9,10,11,12,13,14,16,18,20,24…). These named steps keep the
  // design pixel-perfect while remaining a single tunable source. Prefer the
  // semantic aliases above when the exact design value matches one.
  static const x1 = 1.0;
  static const x2 = 2.0;
  static const x3 = 3.0;
  static const x4 = 4.0;
  static const x5 = 5.0;
  static const x6 = 6.0;
  static const x7 = 7.0;
  static const x8 = 8.0;
  static const x9 = 9.0;
  static const x10 = 10.0;
  static const x11 = 11.0;
  static const x12 = 12.0;
  static const x13 = 13.0;
  static const x14 = 14.0;
  static const x15 = 15.0;
  static const x16 = 16.0;
  static const x18 = 18.0;
  static const x20 = 20.0;
  static const x22 = 22.0;
  static const x24 = 24.0;
  static const x28 = 28.0;
  static const x32 = 32.0;
  static const x40 = 40.0;
  static const x48 = 48.0;
  static const x60 = 60.0;
  // Extra design steps surfaced by the settings/store/create-agent screens.
  static const x17 = 17.0;
  static const x19 = 19.0;
  static const x26 = 26.0;
  static const x30 = 30.0;
  static const x36 = 36.0;
  static const x49 = 49.0;
  static const x64 = 64.0;
  static const x96 = 96.0;
  static const x120 = 120.0;

  /// Canonical horizontal screen padding by viewport width.
  static double screenH(double width) =>
      width < AppBreakpoints.mobile ? lg : xl;
}

/// Fixed-size gap between widgets in a Row/Column/Flex — reads as intent
/// (`const Gap.sm()`) instead of a bare `SizedBox` height. Direction-agnostic:
/// it sizes both axes, and the parent flex direction picks the one that
/// matters.
class Gap extends StatelessWidget {
  final double size;
  const Gap(this.size, {super.key});

  const Gap.xs({super.key}) : size = AppSpacing.xs;
  const Gap.sm({super.key}) : size = AppSpacing.sm;
  const Gap.md({super.key}) : size = AppSpacing.md;
  const Gap.lg({super.key}) : size = AppSpacing.lg;
  const Gap.xl({super.key}) : size = AppSpacing.xl;
  const Gap.xxl({super.key}) : size = AppSpacing.xxl;

  @override
  Widget build(BuildContext context) => SizedBox(width: size, height: size);
}
