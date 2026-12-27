// The one transition used for pages, tabs and dialogs.
import 'package:agent_tale_core/utils/animations.dart';
import 'package:flutter/material.dart';
import 'package:flutter_animate/flutter_animate.dart';
import 'package:go_router/go_router.dart';

/// THE single transition of the app. Every page, tab-content and dialog
/// transition goes through this file (enforced by the `raw-transition` gate in
/// `tool/check_conventions.sh`) so the whole product moves the same way.
///
/// Look: non-directional "come into focus" — fade + a barely-there scale +
/// a soft blur that resolves. Built on `flutter_animate`; the host's own
/// [Animation] (route / AnimatedSwitcher) drives it, so entering plays forward
/// and leaving plays the same effect in reverse.
class AppTransitions {
  AppTransitions._();

  static const _scaleFrom = Offset(0.985, 0.985);
  static const _blurFrom = Offset(4, 4);

  /// The shared effect. Reduced-motion → child untouched.
  ///
  /// [blur] = false drops the blur layer and keeps the fade + scale. Use it
  /// for large, image-heavy subtrees (card grids): an animated blur over a
  /// whole grid is a full-area offscreen filter every frame, which drops
  /// frames on web.
  static Widget effect(
    BuildContext context,
    Animation<double> animation,
    Widget child, {
    bool blur = true,
  }) {
    if (MediaQuery.maybeOf(context)?.disableAnimations ?? false) return child;
    return _DrivenEffect(animation: animation, blur: blur, child: child);
  }

  /// Declarative (go_router) page.
  ///
  /// `reverseTransitionDuration: Duration.zero` is load-bearing: GoRouter's
  /// declarative `Navigator(pages: […])` plays a page's own transitionsBuilder
  /// in reverse when the page leaves the list (not just on pop), so a non-zero
  /// reverse duration made the OUTGOING page animate out while the incoming
  /// one animated in — two pages moving against each other read as janky.
  /// Zero removes the old page instantly; only the entrance is visible.
  static CustomTransitionPage<void> page(GoRouterState state, Widget child) {
    return CustomTransitionPage<void>(
      key: state.pageKey,
      child: child,
      transitionDuration: AppAnimations.routeTransition,
      reverseTransitionDuration: Duration.zero,
      transitionsBuilder: (context, animation, _, child) =>
          effect(context, animation, child),
    );
  }

  /// Declarative full-screen "popup" page — a route mounted OUTSIDE the app
  /// shell that covers the whole viewport (the Tale editor). Same entrance and
  /// the same zero reverse duration as [page] (see its note); it is a separate
  /// entry point so editor-style routes read as intent and can diverge later
  /// without touching every shell page.
  static CustomTransitionPage<void> fullscreenPage(
    GoRouterState state,
    Widget child,
  ) =>
      page(state, child);

  /// Imperative `Navigator.push` route (overlays, full-screen sheets).
  static Route<T> route<T>(
    WidgetBuilder builder, {
    bool fullscreenDialog = false,
    RouteSettings? settings,
  }) {
    return PageRouteBuilder<T>(
      settings: settings,
      fullscreenDialog: fullscreenDialog,
      transitionDuration: AppAnimations.routeTransition,
      reverseTransitionDuration: AppAnimations.hoverDuration,
      pageBuilder: (context, _, __) => builder(context),
      transitionsBuilder: (context, animation, _, child) =>
          effect(context, animation, child),
    );
  }

  /// Side sheet (`showAppSideSheet`): slides in from the trailing edge
  /// with the shared fade. The one directional transition, because the sheet
  /// is anchored to that edge.
  static Widget sheet(
    BuildContext context,
    Animation<double> animation,
    Animation<double> secondaryAnimation,
    Widget child,
  ) {
    if (MediaQuery.maybeOf(context)?.disableAnimations ?? false) return child;
    final curved =
        CurvedAnimation(parent: animation, curve: AppAnimations.enterCurve);
    return FadeTransition(
      opacity: curved,
      child: SlideTransition(
        position: Tween(begin: const Offset(0.08, 0), end: Offset.zero)
            .animate(curved),
        child: child,
      ),
    );
  }

  /// `showGeneralDialog(transitionBuilder: AppTransitions.dialog)`.
  static Widget dialog(
    BuildContext context,
    Animation<double> animation,
    Animation<double> secondaryAnimation,
    Widget child,
  ) =>
      effect(context, animation, child);
}

/// `ThemeData.pageTransitionsTheme` hook — any stray Material route gets the
/// same effect instead of the platform default.
class AppPageTransitionsBuilder extends PageTransitionsBuilder {
  const AppPageTransitionsBuilder();

  @override
  Widget buildTransitions<T>(
    PageRoute<T> route,
    BuildContext context,
    Animation<double> animation,
    Animation<double> secondaryAnimation,
    Widget child,
  ) =>
      AppTransitions.effect(context, animation, child);
}

/// Drop-in for `AnimatedSwitcher` — swap [child] (give it a distinct key) and
/// the new content comes in with [AppTransitions.effect] (the old one leaves
/// at once; see [exitImmediately]). Top-aligned
/// stacking avoids the vertical jolt of the default centred layout;
/// [animateSize] interpolates the height when the contents differ in size.
class AppContentSwitcher extends StatelessWidget {
  final Widget child;
  final Duration? duration;
  final bool animateSize;

  /// Fill the parent's (tight) constraints — for switchers inside `Expanded`.
  final bool expand;

  /// The old child is removed on the frame the new one arrives; only the
  /// entrance animates. The default since faz 4 (2026-10-28): a cross-fade
  /// draws two layouts on top of each other, and a fade-through (old out,
  /// then new in) leaves the area blank for half the switch; both read as a
  /// flicker rather than a transition. `false` keeps the old cross-fade.
  final bool exitImmediately;

  /// See [AppTransitions.effect]. Turn off for large card grids.
  final bool blur;

  const AppContentSwitcher({
    super.key,
    required this.child,
    this.duration,
    this.animateSize = false,
    this.expand = false,
    this.exitImmediately = true,
    this.blur = true,
  });

  @override
  Widget build(BuildContext context) {
    final reduced = MediaQuery.maybeOf(context)?.disableAnimations ?? false;
    final d = reduced
        ? Duration.zero
        : (duration ?? AppAnimations.transitionDuration);
    final switcher = AnimatedSwitcher(
      duration: d,
      switchInCurve: AppAnimations.transitionCurve,
      switchOutCurve: AppAnimations.transitionCurve,
      // exitImmediately: leaving the outgoing children out of the layout
      // unmounts them now; AnimatedSwitcher still owns their entries and
      // drops them when their (invisible) reverse animation ends.
      layoutBuilder: (current, previous) => Stack(
        alignment: Alignment.topCenter,
        fit: expand ? StackFit.expand : StackFit.loose,
        children: [
          if (!exitImmediately) ...previous,
          if (current != null) current,
        ],
      ),
      transitionBuilder: (c, animation) => AppTransitions.effect(
        context,
        animation,
        c,
        blur: blur,
      ),
      child: child,
    );
    if (!animateSize) return switcher;
    return AnimatedSize(
      duration: d,
      curve: AppAnimations.enterCurve,
      alignment: Alignment.topCenter,
      child: switcher,
    );
  }
}

/// Bridges a host [Animation] into `flutter_animate`'s effects.
///
/// Deliberately NOT `child.animate(...)`: the `Animate` widget opens a
/// zero-duration `Future.delayed` Timer on every mount (even with an adapter
/// and no delay), which leaves a pending Timer in any widget test that ends
/// right after a route/switcher mounts. The effects' public `build` API gives
/// the identical widget tree without that Timer.
class _DrivenEffect extends StatefulWidget {
  final Animation<double> animation;
  final bool blur;
  final Widget child;
  const _DrivenEffect({
    required this.animation,
    required this.blur,
    required this.child,
  });

  @override
  State<_DrivenEffect> createState() => _DrivenEffectState();
}

class _DrivenEffectState extends State<_DrivenEffect>
    with SingleTickerProviderStateMixin {
  static const _curve = AppAnimations.transitionCurve;
  static const _duration = AppAnimations.transitionDuration;

  // Never `forward`ed — its value just mirrors the host animation.
  late final AnimationController _controller =
      AnimationController(vsync: this, duration: _duration);

  // Only ever used as `EffectEntry.owner`; never mounted, so it has no State
  // and therefore no Timer.
  static final _owner = Animate();

  static final List<EffectEntry> _entries = _build(withBlur: true);
  static final List<EffectEntry> _entriesNoBlur = _build(withBlur: false);

  static List<EffectEntry> _build({required bool withBlur}) => [
        for (final e in <Effect>[
          const FadeEffect(begin: 0, end: 1),
          const ScaleEffect(
            begin: AppTransitions._scaleFrom,
            end: Offset(1, 1),
          ),
          if (withBlur)
            const BlurEffect(begin: AppTransitions._blurFrom, end: Offset.zero),
        ])
          EffectEntry(
            effect: e,
            delay: Duration.zero,
            duration: _duration,
            curve: _curve,
            owner: _owner,
          ),
      ];

  void _sync() => _controller.value = widget.animation.value;

  @override
  void initState() {
    super.initState();
    _sync();
    widget.animation.addListener(_sync);
  }

  @override
  void didUpdateWidget(_DrivenEffect old) {
    super.didUpdateWidget(old);
    if (old.animation != widget.animation) {
      old.animation.removeListener(_sync);
      widget.animation.addListener(_sync);
      _sync();
    }
  }

  @override
  void dispose() {
    widget.animation.removeListener(_sync);
    _controller.dispose();
    super.dispose();
  }

  @override
  Widget build(BuildContext context) {
    var child = widget.child;
    for (final entry in widget.blur ? _entries : _entriesNoBlur) {
      child = entry.effect.build(context, child, _controller, entry);
    }
    return child;
  }
}
