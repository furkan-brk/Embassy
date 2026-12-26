import 'package:agent_tale_core/tokens/ui.dart';
import 'package:agent_tale_core/utils/animations.dart';
import 'package:agent_tale_core/widgets/widgets.dart';
import 'package:flutter/gestures.dart';
import 'package:flutter/material.dart';
import 'package:flutter/services.dart';
import 'package:flutter_test/flutter_test.dart';

Widget _host(Widget child) => MaterialApp(
      theme: AppTheme.darkTheme,
      home: Scaffold(body: Center(child: SizedBox(width: 360, child: child))),
    );

Color? _fill(WidgetTester t) => (t
        .widget<AnimatedContainer>(
          find.descendant(
            of: find.byType(ListRow),
            matching: find.byType(AnimatedContainer),
          ),
        )
        .decoration as BoxDecoration)
    .color;

void main() {
  testWidgets('status labels remain legible on the page and hovered rows',
      (t) async {
    for (final theme in [
      AppTheme.lightTheme,
      AppTheme.midnightTheme,
      AppTheme.darkTheme,
    ]) {
      late AppColors palette;
      late List<Color> colors;
      await t.pumpWidget(
        MaterialApp(
          theme: theme,
          themeAnimationDuration: Duration.zero,
          home: Builder(
            builder: (context) {
              palette = context.colors;
              colors = [
                palette.success,
                palette.error,
                palette.warning,
                palette.info,
                palette.textM,
              ];
              return Column(
                children: [
                  for (var i = 0; i < colors.length; i++)
                    StatusPill(label: '$i', color: colors[i]),
                ],
              );
            },
          ),
        ),
      );
      for (var i = 0; i < colors.length; i++) {
        final label = t.widget<Text>(find.text('$i')).style!.color!;
        final box = t.widget<Container>(
          find
              .ancestor(of: find.text('$i'), matching: find.byType(Container))
              .first,
        );
        final tint = (box.decoration! as BoxDecoration).color!;
        for (final base in [palette.bg, palette.surface, palette.card2]) {
          final ratio = (label.computeLuminance() + .05) /
              (Color.alphaBlend(tint, base).computeLuminance() + .05);
          expect(
            ratio < 1 ? 1 / ratio : ratio,
            greaterThanOrEqualTo(4.5),
            reason: '$label on $base',
          );
        }
      }
    }
  });

  group('ListRow', () {
    testWidgets('title, subtitle, leading and trailing in one row', (t) async {
      await t.pumpWidget(
        _host(
          const ListRow(
            leading: LineIcon(LineIconGlyph.star),
            title: 'Reduce motion',
            subtitle: 'Fewer animations',
            trailing: Text('ON'),
          ),
        ),
      );
      expect(find.text('Reduce motion'), findsOneWidget);
      expect(find.text('Fewer animations'), findsOneWidget);
      expect(
        find.byWidgetPredicate(
          (w) => w is LineIcon && w.glyph == LineIconGlyph.star,
        ),
        findsOneWidget,
      );
      expect(find.text('ON'), findsOneWidget);
    });

    testWidgets('a static row does not react to hover', (t) async {
      await t.pumpWidget(_host(const ListRow(title: 'Static')));
      final idle = _fill(t);
      final mouse = await t.createGesture(kind: PointerDeviceKind.mouse);
      await mouse.addPointer(location: Offset.zero);
      addTearDown(mouse.removePointer);
      await mouse.moveTo(t.getCenter(find.byType(ListRow)));
      await t.pumpAndSettle();
      expect(_fill(t), idle);
    });

    testWidgets('a tappable row tints on hover, taps and activates on Enter',
        (t) async {
      var taps = 0;
      await t.pumpWidget(_host(ListRow(title: 'Open', onTap: () => taps++)));
      final idle = _fill(t);
      final mouse = await t.createGesture(kind: PointerDeviceKind.mouse);
      await mouse.addPointer(location: Offset.zero);
      addTearDown(mouse.removePointer);
      await mouse.moveTo(t.getCenter(find.byType(ListRow)));
      await t.pump(AppAnimations.hoverDuration ~/ 2);
      final mid = _fill(t);
      await t.pumpAndSettle();
      final lit = _fill(t);
      expect(lit, isNot(idle));
      // Mid-hover transition must fade alpha on the target tint (never darken
      // RGB toward transparent black on light surfaces).
      expect(mid!.r, closeTo(lit!.r, 0.02));
      expect(mid.g, closeTo(lit.g, 0.02));
      expect(mid.b, closeTo(lit.b, 0.02));

      await t.tap(find.byType(ListRow));
      expect(taps, 1);
      await t.sendKeyEvent(LogicalKeyboardKey.tab);
      await t.pump();
      await t.sendKeyEvent(LogicalKeyboardKey.enter);
      await t.pump();
      expect(taps, 2);
    });

    testWidgets('a hairline tint reaches past the text without moving it',
        (t) async {
      await t.pumpWidget(_host(ListRow(title: 'Open', onTap: () {})));
      final row = t.getRect(find.byType(ListRow));
      final text = t.getRect(find.text('Open'));
      expect(text.left, row.left);
      final mouse = await t.createGesture(kind: PointerDeviceKind.mouse);
      await mouse.addPointer(location: Offset.zero);
      addTearDown(mouse.removePointer);
      await mouse.moveTo(row.center);
      await t.pumpAndSettle();
      final tint = t.getRect(find.byType(AnimatedContainer));
      expect(tint.left, row.left - ListRow.hairlineBleed);
      expect(tint.right, row.right + ListRow.hairlineBleed);
      expect(tint.top, row.top);
      expect(tint.bottom, row.bottom);
      expect(t.getRect(find.byType(ListRow)), row);
      expect(t.getRect(find.text('Open')), text);
    });

    testWidgets('a hairline row with its own side padding keeps the tint in',
        (t) async {
      await t.pumpWidget(
        _host(
          ListRow(
            title: 'Open',
            padding: const EdgeInsets.all(AppSpacing.x12),
            onTap: () {},
          ),
        ),
      );
      expect(
        t.getRect(find.byType(AnimatedContainer)),
        t.getRect(find.byType(ListRow)),
      );
    });

    testWidgets('hoverTrailing replaces trailing while hovered', (t) async {
      await t.pumpWidget(
        _host(
          ListRow(
            title: 'Project',
            style: ListRowStyle.tile,
            onTap: () {},
            trailing: const Text('3'),
            hoverTrailing: const Text('actions'),
          ),
        ),
      );
      expect(find.text('3'), findsOneWidget);
      expect(find.text('actions'), findsNothing);
      final mouse = await t.createGesture(kind: PointerDeviceKind.mouse);
      await mouse.addPointer(location: Offset.zero);
      addTearDown(mouse.removePointer);
      await mouse.moveTo(t.getCenter(find.byType(ListRow)));
      await t.pumpAndSettle();
      expect(find.text('3'), findsNothing);
      expect(find.text('actions'), findsOneWidget);
    });

    testWidgets('a selected tile shows hoverTrailing and its accent',
        (t) async {
      await t.pumpWidget(
        _host(
          ListRow(
            title: 'Project',
            style: ListRowStyle.tile,
            selected: true,
            selectedAccent: const Color(0xFF3366FF),
            onTap: () {},
            hoverTrailing: const Text('actions'),
          ),
        ),
      );
      expect(find.text('actions'), findsOneWidget);
      expect(_fill(t), const Color(0xFF3366FF).withValues(alpha: 0.12));
    });

    testWidgets('selected rows announce selection', (t) async {
      final handle = t.ensureSemantics();
      await t.pumpWidget(
        _host(
          ListRow(
            title: 'Hit',
            semanticLabel: 'Hit',
            selected: true,
            onTap: () {},
          ),
        ),
      );
      final node = t.getSemantics(find.byType(ListRow));
      expect(node, containsSemantics(isButton: true, isSelected: true));
      handle.dispose();
    });
  });

  group('AppBadge', () {
    testWidgets('reads as its label, or as its tooltip when given', (t) async {
      final handle = t.ensureSemantics();
      await t.pumpWidget(_host(const Center(child: AppBadge(label: 'Mine'))));
      expect(find.bySemanticsLabel('Mine'), findsOneWidget);

      await t.pumpWidget(
        _host(
          const Center(
            child: AppBadge(label: 'search', tooltip: 'Tool used: search'),
          ),
        ),
      );
      expect(find.bySemanticsLabel('Tool used: search'), findsOneWidget);
      handle.dispose();
    });
  });

  group('KickerChip', () {
    testWidgets('kicker and name in one node; taps when interactive',
        (t) async {
      final handle = t.ensureSemantics();
      var taps = 0;
      await t.pumpWidget(
        _host(
          Center(
            child: KickerChip(
              kicker: 'RW',
              label: 'handbook',
              accent: Colors.teal,
              onTap: () => taps++,
            ),
          ),
        ),
      );
      expect(find.bySemanticsLabel('RW handbook'), findsOneWidget);
      await t.tap(find.byType(KickerChip));
      expect(taps, 1);
      handle.dispose();
    });
  });
}
