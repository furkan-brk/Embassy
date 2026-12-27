// Colours and fonts of the Embassy panel.
import 'package:agent_tale_core/agent_tale_core.dart';
import 'package:flutter/material.dart';

/// Agent Tale's palette with the fonts this package bundles.
class NodeDesign extends StatelessWidget {
  const NodeDesign({super.key, required this.child}) : shell = false;

  /// For widgets on the shell (side menu, Dungeon Master panel): the content
  /// tokens read the shell colours, as in Agent Tale's own ShellScope.
  const NodeDesign.shell({super.key, required this.child}) : shell = true;

  final Widget child;
  final bool shell;

  // One built theme per palette instance.
  static final _shellThemes = Expando<ThemeData>('nodeShellTheme');

  static const _family = 'packages/agent_tale_embassy_ui/Hanken';
  static const _fallback = ['packages/agent_tale_embassy_ui/HankenExt'];

  /// Build the root theme without initializing Google Fonts on the node.
  static ThemeData themeFor(AppColors colors) =>
      AppTheme.forColors(colors, fontFamily: _family);

  static TextStyle? _font(TextStyle? style) =>
      style?.copyWith(fontFamily: _family, fontFamilyFallback: _fallback);

  static ButtonStyle? _buttonFont(ButtonStyle? style) => style?.copyWith(
        textStyle: WidgetStateProperty.resolveWith(
          (states) => _font(style.textStyle?.resolve(states)),
        ),
      );

  @override
  Widget build(BuildContext context) {
    final base = context.colors;
    final theme = shell
        ? _shellThemes[base] ??= themeFor(base.shellScoped)
        : Theme.of(context);
    final c = shell ? theme.extension<AppColors>()! : base;
    final type = theme.textTheme.apply(
      fontFamily: _family,
      fontFamilyFallback: _fallback,
      bodyColor: c.textB,
      displayColor: c.textH,
    );
    final inputBorder = OutlineInputBorder(
      borderRadius: BorderRadius.circular(AppRadius.md),
      borderSide: BorderSide(color: c.borderStrong),
    );
    return Theme(
      data: theme.copyWith(
        extensions: [
          for (final x in theme.extensions.values)
            if (x is! AppColors && x is! AppMonoFont) x,
          c,
          const AppMonoFont('packages/agent_tale_embassy_ui/JetBrains'),
        ],
        colorScheme: theme.colorScheme.copyWith(
          primary: c.primary,
          onPrimary: c.onPrimary,
          surface: c.card,
          onSurface: c.textH,
          outline: c.border,
          outlineVariant: c.hairline,
          shadow: c.shadow,
        ),
        scaffoldBackgroundColor: c.bg,
        checkboxTheme: CheckboxThemeData(
          fillColor: WidgetStateProperty.resolveWith(
            (states) => states.contains(WidgetState.selected)
                ? c.primary
                : AppColors.transparent,
          ),
          checkColor: WidgetStatePropertyAll(c.onPrimary),
          side: BorderSide(color: c.borderStrong, width: 1.5),
          shape: RoundedRectangleBorder(
            borderRadius: BorderRadius.circular(AppRadius.xs),
          ),
        ),
        inputDecorationTheme: theme.inputDecorationTheme.copyWith(
          filled: true,
          fillColor: c.card,
          border: inputBorder,
          enabledBorder: inputBorder,
          focusedBorder: OutlineInputBorder(
            borderRadius: BorderRadius.circular(AppRadius.md),
            borderSide: BorderSide(color: c.focusRing, width: 1.5),
          ),
          errorBorder: OutlineInputBorder(
            borderRadius: BorderRadius.circular(AppRadius.md),
            borderSide: BorderSide(color: c.error),
          ),
          focusedErrorBorder: OutlineInputBorder(
            borderRadius: BorderRadius.circular(AppRadius.md),
            borderSide: BorderSide(color: c.error, width: 1.5),
          ),
          labelStyle: _font(TextStyle(color: c.textM)),
          floatingLabelStyle: _font(TextStyle(color: c.textM)),
          hintStyle: _font(TextStyle(color: c.textM)),
          errorStyle: _font(TextStyle(color: c.error, fontSize: 12)),
          prefixIconColor: c.textM,
          suffixIconColor: c.textM,
        ),
        // These styles replace the ambient text style and name no font, so
        // the web engine asks Google for Roboto, which the node's CSP blocks:
        // the text renders blank.
        chipTheme: theme.chipTheme.copyWith(
          labelStyle: _font(theme.chipTheme.labelStyle),
        ),
        tooltipTheme: theme.tooltipTheme.copyWith(
          textStyle: _font(theme.tooltipTheme.textStyle),
        ),
        popupMenuTheme: theme.popupMenuTheme.copyWith(
          textStyle: _font(theme.popupMenuTheme.textStyle),
        ),
        snackBarTheme: theme.snackBarTheme.copyWith(
          contentTextStyle: _font(theme.snackBarTheme.contentTextStyle),
        ),
        dialogTheme: theme.dialogTheme.copyWith(
          titleTextStyle: _font(theme.dialogTheme.titleTextStyle),
          contentTextStyle: _font(theme.dialogTheme.contentTextStyle),
        ),
        appBarTheme: theme.appBarTheme.copyWith(
          titleTextStyle: _font(theme.appBarTheme.titleTextStyle),
        ),
        tabBarTheme: theme.tabBarTheme.copyWith(
          labelStyle: _font(theme.tabBarTheme.labelStyle),
          unselectedLabelStyle: _font(theme.tabBarTheme.unselectedLabelStyle),
        ),
        elevatedButtonTheme: ElevatedButtonThemeData(
          style: _buttonFont(theme.elevatedButtonTheme.style),
        ),
        outlinedButtonTheme: OutlinedButtonThemeData(
          style: _buttonFont(theme.outlinedButtonTheme.style),
        ),
        textButtonTheme: TextButtonThemeData(
          style: _buttonFont(theme.textButtonTheme.style),
        ),
        textTheme: type.copyWith(
          displayLarge: type.displayLarge?.copyWith(
            fontWeight: FontWeight.w800,
            fontSize: 30,
          ),
          headlineLarge: type.headlineLarge?.copyWith(
            fontSize: 23,
            fontWeight: FontWeight.w700,
          ),
        ),
      ),
      child: Material(color: c.bg, child: child),
    );
  }
}
