// Responsive breakpoints — inline `width < <number>` comparisons are banned
// (ratchet `inline-breakpoint`); all layout decisions go through these.

import 'package:flutter/widgets.dart';

class AppBreakpoints {
  static const mobile = 600.0;

  /// "Narrow" — the cutoff AppShell uses to swap the desktop sidebar for the
  /// mobile bottom nav + More drawer (see `isNarrow(double)` below).
  static const narrow = 768.0;

  /// Mid cutoff for split/side-panel layouts (form+preview, detail sidebar)
  /// that need more room than `narrow` before going side-by-side.
  static const medium = 900.0;
  static const tablet = 1024.0;

  static bool isMobile(double w) => w < mobile;
  static bool isNarrow(double w) => w < narrow;
  static bool isMedium(double w) => w < medium;
  static bool isTablet(double w) => w >= mobile && w < tablet;
  static bool isDesktop(double w) => w >= tablet;

  /// Width from which the shell's assistant column starts OPEN by default:
  /// sidebar 256 + column 320 still leave a ~700px page. Below it (768 up to
  /// here) the column starts as its 64px rail.
  static const assistantColumn = 1280.0;
  static bool fitsAssistantColumn(double w) => w >= assistantColumn;

  /// Canonical dialog width: never wider than [max], never wider than the
  /// viewport minus [margin] on both sides. Single source for modal sizing so
  /// no dialog overflows at 375px. Reuse instead of ad-hoc `math.min(...)`.
  static double dialogWidth(
    BuildContext context, {
    double max = 480,
    double margin = 16,
  }) {
    final avail = MediaQuery.sizeOf(context).width - margin * 2;
    return avail < max ? avail : max;
  }
}
