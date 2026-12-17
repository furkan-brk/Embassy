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
            if (x is! AppColors) x,
          c
        ],
        colorScheme: theme.colorScheme.copyWith(
            primary: c.primary, onPrimary: c.onPrimary, surface: c.card),
        scaffoldBackgroundColor: c.bg,
        textTheme: type.copyWith(
            displayLarge: type.displayLarge
                ?.copyWith(fontWeight: FontWeight.w800, fontSize: 30),
            headlineLarge: type.headlineLarge
                ?.copyWith(fontSize: 23, fontWeight: FontWeight.w700)),
      ),
      child: Material(color: c.bg, child: child),
    );
  }
}

class NodePanel extends StatelessWidget {
  const NodePanel(
      {super.key, required this.child, this.padding = AppSpacing.x20});
  final Widget child;
  final double padding;
  @override
  Widget build(BuildContext context) => Container(
        padding: EdgeInsets.all(padding),
        decoration: BoxDecoration(
            color: context.colors.card,
            borderRadius: BorderRadius.circular(14),
            border: Border.all(color: context.colors.hairline)),
        child: child,
      );
}

class NodeMetrics extends StatelessWidget {
  const NodeMetrics(this.values, {super.key});
  final Map<String, Object?> values;
  @override
  Widget build(BuildContext context) => LayoutBuilder(
        builder: (context, b) {
          final w = b.maxWidth / MediaQuery.textScalerOf(context).scale(1);
          final cols = AppBreakpoints.isMobile(w) ? 2 : values.length;
          const gap = AppSpacing.x12;
          return Padding(
            padding: const EdgeInsets.only(bottom: AppSpacing.x20),
            child: Wrap(
              spacing: gap,
              runSpacing: gap,
              children: [
                for (final item in values.entries)
                  SizedBox(
                    width: (b.maxWidth - gap * (cols - 1)) / cols,
                    child: NodePanel(
                      padding: AppSpacing.x16,
                      child: Column(
                        crossAxisAlignment: CrossAxisAlignment.start,
                        children: [
                          Text(item.key,
                              style: context.type.small,
                              maxLines: 2,
                              overflow: TextOverflow.ellipsis),
                          const Gap(AppSpacing.x8),
                          FittedBox(
                              fit: BoxFit.scaleDown,
                              child: Text('${item.value ?? "—"}',
                                  style: context.type.h1)),
                        ],
                      ),
                    ),
                  ),
              ],
            ),
          );
        },
      );
}
