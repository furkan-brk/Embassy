import 'package:agent_tale_core/agent_tale_core.dart';
import 'package:flutter/material.dart';

class NodeDesign extends StatelessWidget {
  const NodeDesign({super.key, required this.child});
  final Widget child;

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
    final theme = Theme.of(context);
    final c = theme.brightness == Brightness.light
        ? context.colors.copyWith(
            bg: const Color(0xfff6f2e9),
            surface: const Color(0xfffbf8f0),
            card: const Color(0xfffbf8f0),
            card2: const Color(0xfff0eadd),
            elevated: const Color(0xfffdfaf3),
            hairline: const Color(0xffded8ca),
            border: const Color(0xffd8d0be),
            border2: const Color(0xffc2b8a3),
            borderStrong: const Color(0xff8f8470),
            primary: const Color(0xffb23322),
            primaryHover: const Color(0xff972a1d),
            primaryText: const Color(0xffa22d1e),
            onPrimary: Colors.white,
            focusRing: const Color(0xffb23322),
            gold: const Color(0xffb23322),
            textH: const Color(0xff251f19),
            textB: const Color(0xff40392f),
            textM: const Color(0xff706758),
            shadow: const Color(0x14251f19),
          )
        : context.colors;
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
