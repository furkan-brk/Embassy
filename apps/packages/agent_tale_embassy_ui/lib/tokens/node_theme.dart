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
            hairline: const Color(0xffded8ca),
            border: const Color(0xffd8d0be),
            primary: const Color(0xffb23322),
            primaryHover: const Color(0xff972a1d),
            primaryText: const Color(0xffa22d1e),
            onPrimary: Colors.white,
            textH: const Color(0xff251f19),
            textB: const Color(0xff40392f),
            textM: const Color(0xff706758),
          )
        : context.colors;
    final type = theme.textTheme.apply(
      fontFamily: 'packages/agent_tale_embassy_ui/Hanken',
      fontFamilyFallback: const ['packages/agent_tale_embassy_ui/HankenExt'],
      bodyColor: c.textB,
      displayColor: c.textH,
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
        ),
        scaffoldBackgroundColor: c.bg,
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
