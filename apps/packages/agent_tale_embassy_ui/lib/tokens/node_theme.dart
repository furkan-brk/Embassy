import 'package:agent_tale_core/agent_tale_core.dart';
import 'package:flutter/material.dart';

class NodeDesign extends StatelessWidget {
  const NodeDesign({super.key, required this.child});
  final Widget child;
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
      fontFamily: 'packages/agent_tale_embassy_ui/Hanken',
      fontFamilyFallback: const ['packages/agent_tale_embassy_ui/HankenExt'],
      bodyColor: c.textB,
      displayColor: c.textH,
    );
    final inputBorder = OutlineInputBorder(
      borderRadius: BorderRadius.circular(AppRadius.md),
      borderSide: BorderSide(color: c.border),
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
          labelStyle: TextStyle(color: c.textM),
          floatingLabelStyle: TextStyle(color: c.textM),
          hintStyle: TextStyle(color: c.textM),
          errorStyle: TextStyle(color: c.error, fontSize: 12),
          prefixIconColor: c.textM,
          suffixIconColor: c.textM,
        ),
        textTheme: type.copyWith(
          displayLarge: type.displayLarge
              ?.copyWith(fontWeight: FontWeight.w800, fontSize: 30),
          headlineLarge: type.headlineLarge
              ?.copyWith(fontSize: 23, fontWeight: FontWeight.w700),
        ),
      ),
      child: Material(color: c.bg, child: child),
    );
  }
}
