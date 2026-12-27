// Screen shown when a part of the page fails to build.
import 'package:agent_tale_core/tokens/ui.dart';
import 'package:agent_tale_core/widgets/line_icon.dart';
import 'package:flutter/foundation.dart';
import 'package:flutter/material.dart';
import 'package:flutter/services.dart';

/// The screen shown when a widget subtree fails to build.
///
/// CRITICAL CONSTRAINT: this widget is installed as `ErrorWidget.builder`, so
/// it can be mounted in place of ANY failing widget — including one above
/// `Localizations`, `Theme`, or `Directionality`, and including a failure
/// inside `MaterialApp` itself. It therefore must never assume an ancestor
/// exists. Every lookup below is best-effort with a const fallback, and the
/// whole tree is wrapped in its own `Directionality`.
///
/// This is also why the fallback copy is a plain const and not an l10n key:
/// when the thing that broke IS localization, `context.l10n` would throw and
/// the crash screen would recurse into a second crash. l10n is attempted first
/// and silently abandoned on failure. (The const strings below are exempt from
/// the hardcoded-string ratchet for this reason — see FRONTEND_RULES.md §5.)
class AppCrashScreen extends StatelessWidget {
  final FlutterErrorDetails details;
  final VoidCallback? onReload;

  const AppCrashScreen({super.key, required this.details, this.onReload});

  // Fallbacks used only when Localizations is unavailable/broken.
  static const _fallbackTitle = 'Something went wrong';
  static const _fallbackBody =
      'This screen failed to load. Reloading usually fixes it.';
  static const _fallbackDetails = 'Technical details';
  static const _fallbackCopy = 'Copy diagnostics';
  static const _fallbackReload = 'Reload';

  // Fallbacks used only when Theme/AppColors is unavailable.
  static const _fallbackBg = Color(0xFF12121A);
  static const _fallbackFg = Color(0xFFE8E8F0);
  static const _fallbackMuted = Color(0xFF9A9AB0);
  static const _fallbackAccent = Color(0xFFC9A227);

  /// Best-effort l10n: returns [fallback] if Localizations is missing or throws.
  String _t(
    BuildContext context,
    String Function(AppLocalizations l) pick,
    String fallback,
  ) {
    try {
      final l = Localizations.of<AppLocalizations>(context, AppLocalizations);
      if (l == null) return fallback;
      final v = pick(l);
      return v.trim().isEmpty ? fallback : v;
    } catch (_) {
      return fallback;
    }
  }

  /// Best-effort design tokens: falls back to consts when Theme is missing.
  ({Color bg, Color fg, Color muted, Color accent}) _palette(
    BuildContext context,
  ) {
    try {
      final c = Theme.of(context).extension<AppColors>();
      if (c == null) {
        return (
          bg: _fallbackBg,
          fg: _fallbackFg,
          muted: _fallbackMuted,
          accent: _fallbackAccent
        );
      }
      return (bg: c.bg, fg: c.textH, muted: c.textM, accent: c.primary);
    } catch (_) {
      return (
        bg: _fallbackBg,
        fg: _fallbackFg,
        muted: _fallbackMuted,
        accent: _fallbackAccent
      );
    }
  }

  String get _diagnostics {
    final b = StringBuffer()
      ..writeln('Agent Tale — crash diagnostics')
      ..writeln('exception: ${details.exception}')
      ..writeln('library: ${details.library ?? "unknown"}');
    final stack = details.stack;
    if (stack != null) b.writeln('stack:\n$stack');
    return b.toString();
  }

  @override
  Widget build(BuildContext context) {
    final p = _palette(context);
    final title = _t(context, (l) => l.crashTitle, _fallbackTitle);
    final body = _t(context, (l) => l.crashBody, _fallbackBody);
    final detailsLabel = _t(context, (l) => l.crashDetails, _fallbackDetails);
    final copyLabel = _t(context, (l) => l.crashCopy, _fallbackCopy);
    final reloadLabel = _t(context, (l) => l.crashReload, _fallbackReload);

    // Drawn without the shared buttons: this screen must survive a broken theme.
    final buttonStyle = ButtonStyle(
      backgroundColor: WidgetStatePropertyAll(p.accent.withValues(alpha: 0.12)),
    );

    return Directionality(
      textDirection: TextDirection.ltr,
      child: Material(
        color: p.bg,
        child: SafeArea(
          child: Center(
            child: SingleChildScrollView(
              padding: const EdgeInsets.all(24),
              child: ConstrainedBox(
                constraints: const BoxConstraints(maxWidth: 520),
                child: Column(
                  mainAxisSize: MainAxisSize.min,
                  crossAxisAlignment: CrossAxisAlignment.start,
                  children: [
                    LineIcon(
                      LineIconGlyph.alertCircle,
                      size: 40,
                      color: p.accent,
                    ),
                    const SizedBox(height: 16),
                    Text(
                      title,
                      style: TextStyle(
                        fontSize: 20,
                        fontWeight: FontWeight.w700,
                        color: p.fg,
                      ),
                    ),
                    const SizedBox(height: 8),
                    Text(
                      body,
                      style: TextStyle(
                        fontSize: 14,
                        height: 1.5,
                        color: p.muted,
                      ),
                    ),
                    const SizedBox(height: 20),
                    Row(
                      spacing: 8,
                      children: [
                        if (onReload != null)
                          TextButton(
                            style: buttonStyle,
                            onPressed: onReload,
                            child: Text(
                              reloadLabel,
                              style: TextStyle(color: p.accent),
                            ),
                          ),
                        TextButton(
                          style: buttonStyle,
                          onPressed: () => Clipboard.setData(
                            ClipboardData(text: _diagnostics),
                          ),
                          child:
                              Text(copyLabel, style: TextStyle(color: p.muted)),
                        ),
                      ],
                    ),
                    const SizedBox(height: 8),
                    // Collapsed by default: gives on-call a real signal without
                    // putting a stack trace in a normal user's face.
                    //
                    // Hand-rolled rather than ExpansionTile: ExpansionTile
                    // requires MaterialLocalizations, which is exactly what is
                    // missing in the ancestor-less ErrorWidget.builder case —
                    // using it made the crash screen itself crash.
                    _DetailsDisclosure(
                      label: detailsLabel,
                      diagnostics: _diagnostics,
                      fg: p.muted,
                    ),
                  ],
                ),
              ),
            ),
          ),
        ),
      ),
    );
  }
}

/// Localization-free collapsible disclosure. Every widget used here works
/// without a MaterialLocalizations ancestor.
class _DetailsDisclosure extends StatefulWidget {
  final String label;
  final String diagnostics;
  final Color fg;
  const _DetailsDisclosure({
    required this.label,
    required this.diagnostics,
    required this.fg,
  });

  @override
  State<_DetailsDisclosure> createState() => _DetailsDisclosureState();
}

class _DetailsDisclosureState extends State<_DetailsDisclosure> {
  bool _open = false;

  @override
  Widget build(BuildContext context) {
    return Column(
      crossAxisAlignment: CrossAxisAlignment.start,
      children: [
        Semantics(
          button: true,
          expanded: _open,
          label: widget.label,
          child: GestureDetector(
            behavior: HitTestBehavior.opaque,
            onTap: () => setState(() => _open = !_open),
            child: Padding(
              padding: const EdgeInsets.symmetric(vertical: 8),
              child: Row(
                mainAxisSize: MainAxisSize.min,
                children: [
                  LineIcon(
                    _open ? LineIconGlyph.caretUp : LineIconGlyph.caret,
                    size: 18,
                    color: widget.fg,
                  ),
                  const SizedBox(width: 6),
                  Text(
                    widget.label,
                    style: TextStyle(fontSize: 13, color: widget.fg),
                  ),
                ],
              ),
            ),
          ),
        ),
        if (_open)
          Container(
            width: double.infinity,
            padding: const EdgeInsets.all(12),
            color: Colors.black.withValues(alpha: 0.3),
            child: SelectableText(
              widget.diagnostics,
              style: TextStyle(
                fontSize: 11,
                height: 1.4,
                color: widget.fg,
                fontFamily: 'monospace',
              ),
            ),
          ),
      ],
    );
  }
}

/// Renders [AppCrashScreen] without requiring any ancestor at all — used as
/// the `ErrorWidget.builder`, where the failing widget may sit above
/// MaterialApp. Debug builds keep Flutter's red screen, which carries more
/// detail and is what developers expect locally.
Widget buildCrashWidget(FlutterErrorDetails details) {
  if (kDebugMode) return ErrorWidget(details.exception);
  return AppCrashScreen(details: details);
}
