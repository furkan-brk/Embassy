// Catches unhandled errors and keeps the recent ones.
import 'package:agent_tale_core/utils/snack_bar_service.dart';
import 'package:agent_tale_core/widgets/app_crash_screen.dart';
import 'package:flutter/foundation.dart';
import 'package:flutter/material.dart';

/// Global error plumbing.
///
/// Before this existed, a single uncaught exception in a widget build produced
/// Flutter's default release-mode `ErrorWidget`: a bare grey box, with the
/// exception going nowhere a user or an on-call engineer could reach. A
/// narrow-viewport-only crash therefore looked, from the outside, exactly like
/// "the app is broken on mobile" with no further signal.
///
/// Three channels are installed:
///   * [FlutterError.onError]        — build/layout/paint errors
///   * [ErrorWidget.builder]         — what replaces the failed subtree
///   * [PlatformDispatcher.onError]  — uncaught async errors
///
/// `runZonedGuarded` is deliberately NOT used: the binding must be initialized
/// in the same zone it runs in, and wrapping `runApp` in a custom zone after
/// `ensureInitialized()` produces a zone mismatch that breaks the binding in
/// ways far worse than the errors it would catch. `PlatformDispatcher.onError`
/// covers the same async surface without that hazard.

/// One captured error, kept in memory for diagnostics.
class AppErrorRecord {
  final Object exception;
  final StackTrace? stack;
  final String? library;
  final DateTime at;

  AppErrorRecord(this.exception, this.stack, this.library)
      : at = DateTime.now();

  @override
  String toString() =>
      '[${at.toIso8601String()}] ${library ?? "app"}: $exception';
}

/// In-memory ring buffer of the most recent errors. Deliberately not persisted
/// and not transmitted anywhere — remote reporting plugs in via [onCaptured].
class AppErrorLog {
  static const maxEntries = 50;
  static final List<AppErrorRecord> _entries = <AppErrorRecord>[];

  static List<AppErrorRecord> get entries => List.unmodifiable(_entries);

  static void add(AppErrorRecord r) {
    _entries.add(r);
    if (_entries.length > maxEntries) _entries.removeAt(0);
  }

  static void clear() => _entries.clear();
}

/// Optional sink for remote reporting (Sentry et al.). Left unset on purpose:
/// this build captures locally only. Wiring a transport here is the single
/// change needed to start shipping errors off-device.
void Function(AppErrorRecord)? onCaptured;

// Guards against a crash inside the crash handler turning into infinite
// recursion (e.g. the crash screen itself throwing).
bool _handling = false;

void _capture(Object exception, StackTrace? stack, String? library) {
  final record = AppErrorRecord(exception, stack, library);
  AppErrorLog.add(record);
  try {
    onCaptured?.call(record);
  } catch (_) {
    // A broken reporter must never escalate into a second failure.
  }
}

/// google_fonts rethrows a failed download (offline, blocked CDN) into nobody's
/// hands. The text falls back to another font, so there is nothing to tell.
bool _isFontFailure(Object error) {
  final text = '$error';
  return text.contains('Failed to load font') || text.contains('GoogleFonts.');
}

/// Installs the global handlers. Call once, right after
/// `WidgetsFlutterBinding.ensureInitialized()`.
void installErrorHandlers() {
  final previousOnError = FlutterError.onError;

  FlutterError.onError = (FlutterErrorDetails details) {
    if (_handling) {
      previousOnError?.call(details);
      return;
    }
    _handling = true;
    try {
      _capture(details.exception, details.stack, details.library);
      // Keep the console output developers rely on locally.
      if (kDebugMode) {
        FlutterError.presentError(details);
      } else {
        debugPrint('FlutterError: ${details.exception}');
      }
    } finally {
      _handling = false;
    }
  };

  ErrorWidget.builder = buildCrashWidget;

  PlatformDispatcher.instance.onError = (Object error, StackTrace stack) {
    _capture(error, stack, 'async');
    debugPrint('Uncaught async error: $error');
    // Build errors already have the crash screen; these would be invisible.
    if (!_isFontFailure(error)) SnackBarService.uncaught(error);
    // true = handled; returning false would re-throw into the platform and
    // take the whole app down for an error we have already recorded.
    return true;
  };
}
