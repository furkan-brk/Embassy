// The one place snackbars are shown from.
import 'dart:async';
import 'dart:math' as math;

import 'package:agent_tale_core/tokens/ui.dart';
import 'package:agent_tale_core/utils/animations.dart';
import 'package:agent_tale_core/utils/error_reporting.dart';
import 'package:agent_tale_core/widgets/app_focus_ring.dart';
import 'package:agent_tale_core/widgets/line_icon.dart';
import 'package:agent_tale_core/widgets/page_float.dart';
import 'package:flutter/foundation.dart';
import 'package:flutter/material.dart';
import 'package:flutter/scheduler.dart';

/// Colour, icon and duration of a snackbar.
enum SnackBarKind {
  success(LineIconGlyph.checkCircle, AppAnimations.snackBar),
  error(LineIconGlyph.alertCircle, AppAnimations.snackBarLong),
  warning(LineIconGlyph.alert, AppAnimations.snackBarLong),
  info(LineIconGlyph.info, AppAnimations.snackBar);

  const SnackBarKind(this.icon, this.duration);

  final LineIconGlyph icon;
  final Duration duration;

  Color fill(AppColors c) => switch (this) {
        SnackBarKind.success => c.success,
        SnackBarKind.error => c.error,
        SnackBarKind.warning => c.warning,
        SnackBarKind.info => c.info,
      };

  /// Text and icon colour: whichever of the palette's ink and page colour
  /// reads better on [fill]. Fills are dark in the light themes and pale in
  /// the dark one, so a fixed white would fail there.
  Color ink(AppColors c) {
    final f = fill(c);
    return _contrast(c.textH, f) >= _contrast(c.bg, f) ? c.textH : c.bg;
  }
}

double _contrast(Color a, Color b) {
  final la = a.computeLuminance();
  final lb = b.computeLuminance();
  return (math.max(la, lb) + 0.05) / (math.min(la, lb) + 0.05);
}

/// The one place the apps show a message from: result of an action, a failure
/// or (in debug builds) a technical log line.
///
/// Needs no [BuildContext]: every app passes [messengerKey] to its
/// `MaterialApp`, so controllers and services can call it too. Screens that
/// have a context usually go through `AppSnackBar`, which ends up here.
///
/// One message is visible at a time: a new one replaces the old one, and a
/// message that is already on screen is not shown again.
class SnackBarService {
  SnackBarService._();

  static final messengerKey = GlobalKey<ScaffoldMessengerState>(
    debugLabel: 'SnackBarService',
  );

  static _Visible? _visible;

  static void success(String message, {SnackBarAction? action}) =>
      show(message, kind: SnackBarKind.success, action: action);

  static void error(String message, {SnackBarAction? action}) =>
      show(message, kind: SnackBarKind.error, action: action);

  static void warning(String message, {SnackBarAction? action}) =>
      show(message, kind: SnackBarKind.warning, action: action);

  static void info(String message, {SnackBarAction? action}) =>
      show(message, action: action);

  /// Takes the visible error away. Call it when the failed action is tried
  /// again, so a repeated failure is announced again.
  static void clearError() {
    final visible = _visible;
    if (visible == null || visible.kind != SnackBarKind.error) return;
    _visible = null;
    if (visible.isShowing) visible.messenger.removeCurrentSnackBar();
  }

  /// Shows [message]. With [context] its nearest messenger and theme are
  /// used; without, the app's own. Does nothing before the app is mounted.
  static void show(
    String message, {
    SnackBarKind kind = SnackBarKind.info,
    LineIconGlyph? icon,
    Duration? duration,
    SnackBarAction? action,
    BuildContext? context,
  }) =>
      _present(
        message,
        kind: kind,
        icon: icon,
        duration: duration,
        action: action,
        context: context,
      );

  /// Records a technical failure (console + [AppErrorLog]). Debug builds also
  /// show [message]; users of a release build never see it. Put response
  /// bodies and other raw data in [detail], which is never shown.
  static void log(String message, {Object? detail}) {
    final full = detail == null ? message : '$message — $detail';
    debugPrint(full);
    AppErrorLog.add(AppErrorRecord(full, null, 'log'));
    if (kDebugMode) {
      _background((_) => message, kind: SnackBarKind.warning);
    }
  }

  /// An async error nobody caught: a generic localized line, plus the raw
  /// error in debug builds. Recording it is up to the caller.
  static void uncaught(Object error) => _background(
        (context) => kDebugMode
            ? '${context.l10n.apiErrorGeneric} $error'
            : context.l10n.apiErrorGeneric,
        kind: SnackBarKind.error,
      );

  /// Messages no screen asked for. They never push out one that a screen
  /// did, and must not fail: they run inside error handlers.
  static void _background(
    String Function(BuildContext context) message, {
    required SnackBarKind kind,
  }) {
    void run() {
      final context = messengerKey.currentContext;
      if (context == null || !context.mounted) return;
      final visible = _visible;
      if (visible != null && visible.isShowing && !visible.background) return;
      try {
        _present(message(context), kind: kind, background: true);
      } catch (e) {
        // For example no Scaffold on screen yet.
        debugPrint('SnackBarService: could not show a message: $e');
      }
    }

    // An error can surface while the tree is being built.
    final scheduler = SchedulerBinding.instance;
    if (scheduler.schedulerPhase == SchedulerPhase.persistentCallbacks) {
      scheduler.addPostFrameCallback((_) => run());
    } else {
      run();
    }
  }

  static void _present(
    String message, {
    required SnackBarKind kind,
    LineIconGlyph? icon,
    Duration? duration,
    SnackBarAction? action,
    BuildContext? context,
    bool background = false,
  }) {
    final host = context ?? messengerKey.currentContext;
    final messenger = context != null
        ? ScaffoldMessenger.of(context)
        : messengerKey.currentState;
    if (host == null || messenger == null) return;

    final last = _visible;
    if (last != null &&
        last.isShowing &&
        last.messenger == messenger &&
        last.message == message &&
        last.kind == kind) {
      return;
    }

    messenger.removeCurrentSnackBar();
    final controller = messenger.showSnackBar(
      _build(
        host,
        messenger,
        message,
        kind: kind,
        icon: icon ?? kind.icon,
        duration: duration ??
            (action != null ? AppAnimations.snackBarLong : kind.duration),
        action: action,
      ),
    );
    final entry = _Visible(messenger, message, kind, background: background);
    _visible = entry;
    unawaited(
      controller.closed.then((_) {
        if (identical(_visible, entry)) _visible = null;
      }),
    );
  }

  static SnackBar _build(
    BuildContext context,
    ScaffoldMessengerState messenger,
    String message, {
    required SnackBarKind kind,
    required LineIconGlyph icon,
    required Duration duration,
    SnackBarAction? action,
  }) {
    final c = context.colors;
    final ink = kind.ink(c);
    final style = context.type.body.copyWith(color: ink);
    final actionStyle = style.copyWith(
      fontWeight: FontWeight.w600,
      decoration: TextDecoration.underline,
      decorationColor: ink,
    );

    double measure(String text, TextStyle style) {
      final painter = TextPainter(
        text: TextSpan(text: text, style: style),
        textDirection: Directionality.of(context),
        textScaler: MediaQuery.textScalerOf(context),
      )..layout();
      final width = painter.width;
      painter.dispose();
      return width.ceilToDouble() + 1;
    }

    // SnackBar takes a fixed width only, so the pill is measured to fit.
    var width = AppSpacing.x16 +
        _iconSize +
        AppSpacing.x10 +
        measure(message, style) +
        AppSpacing.x6 +
        _closeSize +
        AppSpacing.x6;
    final actionWidth = action == null
        ? 0.0
        : measure(action.label, actionStyle) + 2 * AppSpacing.x8;
    width += actionWidth;
    final natural = width;
    final screen = MediaQuery.sizeOf(context).width;
    final available = screen - 2 * AppSpacing.x16;
    width = math.max(0, math.min(width, math.min(available, _maxWidth)));
    // On a narrow screen the action would squeeze the message: put it below.
    final stacked = natural > width && actionWidth > width / 4;

    // Stay clear of the page's pinned footer and, where the pill would reach
    // the corner, of the round button floating there.
    final side = (screen - width) / 2;
    final float = PageFloat.read(context);
    final lift = float == null
        ? 0.0
        : float.footer.value + (side < PageFloat.extent ? PageFloat.extent : 0);

    void close() => messenger.hideCurrentSnackBar();

    final control = action == null
        ? null
        : _Control(
            label: action.label,
            ink: ink,
            onTap: () {
              close();
              action.onPressed();
            },
            child: Padding(
              padding: stacked
                  ? const EdgeInsets.symmetric(vertical: AppSpacing.x8)
                  : const EdgeInsets.all(AppSpacing.x8),
              child: Text(action.label, style: actionStyle),
            ),
          );

    return SnackBar(
      // SnackBar takes a width or a margin, not both.
      width: lift > 0 ? null : width,
      margin: lift > 0 ? EdgeInsets.fromLTRB(side, 0, side, lift) : null,
      behavior: SnackBarBehavior.floating,
      backgroundColor: kind.fill(c),
      shape: RoundedRectangleBorder(
        borderRadius: BorderRadius.circular(AppRadius.md),
      ),
      padding: const EdgeInsets.only(
        left: AppSpacing.x16,
        right: AppSpacing.x6,
        top: AppSpacing.x4,
        bottom: AppSpacing.x4,
      ),
      duration: duration,
      content: Row(
        children: [
          LineIcon(icon, color: ink, size: _iconSize),
          const SizedBox(width: AppSpacing.x10),
          Expanded(
            child: Padding(
              padding: const EdgeInsets.symmetric(vertical: AppSpacing.x6),
              child: Column(
                mainAxisSize: MainAxisSize.min,
                crossAxisAlignment: CrossAxisAlignment.start,
                children: [
                  Text(
                    message,
                    style: style,
                    maxLines: 5,
                    overflow: TextOverflow.ellipsis,
                  ),
                  if (stacked && control != null) control,
                ],
              ),
            ),
          ),
          if (!stacked && control != null) control,
          const SizedBox(width: AppSpacing.x6),
          _Control(
            label: context.l10n.commonClose,
            ink: ink,
            onTap: close,
            child: SizedBox.square(
              dimension: _closeSize,
              child: Center(
                child: LineIcon(
                  LineIconGlyph.close,
                  color: ink,
                  size: _iconSize,
                ),
              ),
            ),
          ),
        ],
      ),
    );
  }

  static const _iconSize = 18.0;
  static const _closeSize = 36.0;
  static const _maxWidth = 560.0;
}

class _Visible {
  _Visible(
    this.messenger,
    this.message,
    this.kind, {
    required this.background,
  });

  final ScaffoldMessengerState messenger;
  final String message;
  final SnackBarKind kind;
  final bool background;

  /// A messenger that left the tree never reports its snackbar as closed.
  bool get isShowing => messenger.mounted;
}

/// Button inside the snackbar. No [Tooltip]: the Embassy apps put their
/// Scaffold above the navigator, where there is no Overlay for one.
class _Control extends StatelessWidget {
  const _Control({
    required this.label,
    required this.ink,
    required this.onTap,
    required this.child,
  });

  final String label;
  final Color ink;
  final VoidCallback onTap;
  final Widget child;

  @override
  Widget build(BuildContext context) {
    return Semantics(
      button: true,
      label: label,
      onTap: onTap,
      excludeSemantics: true,
      child: AppFocusRing(
        onTap: onTap,
        color: ink,
        radius: AppRadius.sm,
        ringGap: -kFocusRingWidth,
        child: child,
      ),
    );
  }
}
