import 'package:agent_tale_core/tokens/app_theme.dart';
import 'package:agent_tale_core/widgets/widgets.dart';
import 'package:flutter/gestures.dart';
import 'package:flutter/material.dart';
import 'package:flutter/rendering.dart';
import 'package:flutter/services.dart';
import 'package:flutter_test/flutter_test.dart';

Widget _host(Widget child) => MaterialApp(
      theme: AppTheme.darkTheme,
      home: Scaffold(body: Center(child: SizedBox(width: 240, child: child))),
    );

/// The card's vertical lift, read off its AnimatedContainer transform.
double _lift(WidgetTester t) {
  final box = t.widget<AnimatedContainer>(
    find.descendant(
      of: find.byType(HoverCard),
      matching: find.byType(AnimatedContainer),
    ),
  );
  return box.transform!.getTranslation().y;
}

void main() {
  group('HoverCard', () {
    testWidgets('lifts on hover and settles back on exit', (t) async {
      await t
          .pumpWidget(_host(HoverCard(onTap: () {}, child: const Text('x'))));
      await t.pump();
      t.takeException();
      expect(_lift(t), 0);

      final mouse = await t.createGesture(kind: PointerDeviceKind.mouse);
      await mouse.addPointer(location: Offset.zero);
      addTearDown(mouse.removePointer);
      await mouse.moveTo(t.getCenter(find.byType(HoverCard)));
      await t.pumpAndSettle();
      expect(_lift(t), -HoverCard.lift);

      await mouse.moveTo(Offset.zero);
      await t.pumpAndSettle();
      expect(_lift(t), 0);
    });

    testWidgets('keyboard focus lifts it and Enter activates it', (t) async {
      var taps = 0;
      await t.pumpWidget(
        _host(HoverCard(onTap: () => taps++, child: const Text('x'))),
      );
      await t.pump();
      t.takeException();

      await t.sendKeyEvent(LogicalKeyboardKey.tab);
      await t.pumpAndSettle();
      expect(_lift(t), -HoverCard.lift);

      await t.sendKeyEvent(LogicalKeyboardKey.enter);
      await t.pump();
      expect(taps, 1);

      await t.tap(find.byType(HoverCard));
      expect(taps, 2);
    });

    testWidgets('announces itself as one button led by the given label',
        (t) async {
      final handle = t.ensureSemantics();
      await t.pumpWidget(
        _host(
          HoverCard(
            onTap: () {},
            semanticLabel: 'Guild card',
            child: const Text('x'),
          ),
        ),
      );
      await t.pump();
      t.takeException();
      // One node: the label leads, the card's own text follows it.
      final node = t.getSemantics(find.byType(HoverCard));
      expect(node.label, startsWith('Guild card'));
      expect(node, containsSemantics(isButton: true));
      expect(node.getSemanticsData().hasAction(SemanticsAction.tap), isTrue);
      handle.dispose();
    });
  });

  group('ModuleStateView mark', () {
    testWidgets('shows the state mark except while loading', (t) async {
      await t.pumpWidget(
        _host(
          const ModuleStateView(
            kind: ModuleStateKind.empty,
            eyebrow: 'Guilds',
            message: 'None',
          ),
        ),
      );
      await t.pump();
      t.takeException();
      expect(find.byType(StateMark), findsOneWidget);

      await t.pumpWidget(
        _host(
          const ModuleStateView(
            kind: ModuleStateKind.loading,
            eyebrow: 'Guilds',
          ),
        ),
      );
      await t.pump();
      expect(find.byType(StateMark), findsNothing);

      await t.pumpWidget(
        _host(
          const ModuleStateView(
            kind: ModuleStateKind.empty,
            eyebrow: 'Guilds',
            message: 'None',
            showMark: false,
          ),
        ),
      );
      await t.pump();
      expect(find.byType(StateMark), findsNothing);
    });

    testWidgets('uses the module glyph when given, a per-kind one otherwise',
        (t) async {
      await t.pumpWidget(
        _host(
          const ModuleStateView(
            kind: ModuleStateKind.empty,
            eyebrow: 'Guilds',
            message: 'None',
            glyph: LineIconGlyph.guilds,
          ),
        ),
      );
      await t.pump();
      t.takeException();
      expect(
        t.widget<LineIcon>(find.byType(LineIcon)).glyph,
        LineIconGlyph.guilds,
      );

      await t.pumpWidget(
        _host(
          const ModuleStateView(
            kind: ModuleStateKind.error,
            eyebrow: 'Guilds',
            message: 'Failed',
          ),
        ),
      );
      await t.pump();
      expect(
        t.widget<LineIcon>(find.byType(LineIcon)).glyph,
        LineIconGlyph.alert,
      );
    });
  });
}
