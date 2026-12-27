// Durations and curves.
import 'package:flutter/material.dart';

/// Centralised animation tokens. Prefer these over ad-hoc Duration literals
/// so we keep timing consistent across hover, page transition, sidebar nav,
/// and chip pulse interactions.
class AppAnimations {
  /// Card / button hover state changes. Short and snappy (also used for
  /// sidebar nav-item highlight transitions).
  static const hoverDuration = Duration(milliseconds: 180);

  /// Page-level fade — slightly longer than hover so the
  /// route transition reads as a distinct motion (see [routeTransition]).
  static const transitionDuration = Duration(milliseconds: 250);

  /// Sidebar nav-item background transition. Mirrors hoverDuration but
  /// named for clarity at call-site.
  static const navItemDuration = Duration(milliseconds: 180);

  /// Route transition inside AppShell — consumed by the shared `AppTransitions.page`
  /// CustomTransitionPage in `router.dart`. This is the ONLY page entrance
  /// animation; screens must not add their own body-level entrance motion.
  static const routeTransition = Duration(milliseconds: 250);

  /// Chip pulse / activation feedback (e.g. filter chip toggle).
  static const chipPulse = Duration(milliseconds: 180);

  /// Section/inner-content entrance (fade + slide-up). NOT for whole screen
  /// bodies — the route-level `AppTransitions.page` already animates those.
  static const pageEnter = Duration(milliseconds: 360);

  /// Per-item stagger delay for list/grid entrance choreography.
  static const stagger = Duration(milliseconds: 45);

  /// Delay before a tooltip shows on hover — long enough that sweeping the
  /// pointer across a row of icons does not flash every label.
  static const tooltipWait = Duration(milliseconds: 200);

  /// Tactile press feedback (scale-down on tap).
  static const pressDuration = Duration(milliseconds: 110);

  // ── Small state changes ──────────────────────────────────────────────────

  /// Toggle knobs, segment indicators, step dots — the quickest visible move.
  static const fast = Duration(milliseconds: 150);

  /// Sidebar width collapse/expand and its floating toggle.
  static const collapse = Duration(milliseconds: 180);

  /// Side panels and overlays sliding in (notifications, assistant, terms).
  static const medium = Duration(milliseconds: 200);

  /// Tome card turning over to its back on hover.
  static const cardFlip = Duration(milliseconds: 420);

  /// Chat lists scrolling to the newest message, canvas pan/zoom jumps.
  static const scrollToEnd = Duration(milliseconds: 250);

  // ── Looping animations (one cycle) ───────────────────────────────────────

  /// Live/pending dots pulsing (`repeat(reverse: true)`), typing indicators.
  static const pulseLoop = Duration(milliseconds: 1000);

  /// Loading-screen logo breathing.
  static const breatheLoop = Duration(milliseconds: 1100);

  /// Skeleton shimmer sweep.
  static const shimmerLoop = Duration(milliseconds: 1300);

  /// Legend canvas marching-ants dash along connections.
  static const dashLoop = Duration(milliseconds: 800);

  /// Dungeon Master "thinking" status advancing one step.
  static const thinkingStep = Duration(milliseconds: 1400);

  // ── Timing (not motion, but shared) ──────────────────────────────────────

  /// Search-as-you-type debounce (global search, store and guild filters).
  static const inputDebounce = Duration(milliseconds: 300);

  /// Step of a running clock.
  static const clockTick = Duration(seconds: 1);

  /// Minimum time the boot splash stays up so it never just flashes.
  static const bootMinimum = Duration(milliseconds: 700);

  /// How long a success or info snackbar stays (SnackBarService).
  static const snackBar = Duration(seconds: 3);

  /// Same for warnings, errors and snackbars with an action.
  static const snackBarLong = Duration(seconds: 6);

  static const hoverCurve = Curves.easeInOut;
  static const transitionCurve = Curves.easeOutCubic;

  /// Expressive entrance curve — gentle overshoot-free deceleration.
  static const enterCurve = Curves.easeOutCubic;

  /// Emphasized curve for larger movements.
  static const emphasized = Cubic(0.2, 0.0, 0.0, 1.0);
}
