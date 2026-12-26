import 'package:agent_tale_core/agent_tale_core.dart';
import 'package:flutter/material.dart';
import 'package:flutter/services.dart';
import 'package:flutter_test/flutter_test.dart';

Widget _host(Widget child) => MaterialApp(
      theme: ThemeData(extensions: const [AppColors.light]),
      home: Scaffold(body: Center(child: child)),
    );

FilterMenuButton<String?> _rarity(String? value, ValueChanged<String?> on) =>
    FilterMenuButton<String?>(
      label: 'Rarity',
      value: value,
      active: value != null,
      onSelected: on,
      options: const [
        FilterMenuOption(null, 'All'),
        FilterMenuOption('epic', 'Epic', dot: AppColors.transparent),
        FilterMenuOption('rare', 'Rare'),
      ],
    );

BoxDecoration _decoration(WidgetTester t) => t
    .widget<Container>(
      find
          .ancestor(of: find.text('Rarity'), matching: find.byType(Container))
          .first,
    )
    .decoration! as BoxDecoration;

void main() {
  testWidgets('shows label and current value on one control', (t) async {
    await t.pumpWidget(_host(_rarity(null, (_) {})));
    expect(find.text('Rarity'), findsOneWidget);
    expect(find.text('All'), findsOneWidget);
    expect(find.bySemanticsLabel('Rarity: All'), findsOneWidget);
  });

  testWidgets('opens a menu and reports the picked option', (t) async {
    String? picked = 'unset';
    await t.pumpWidget(_host(_rarity(null, (v) => picked = v)));
    await t.tap(find.text('Rarity'));
    await t.pumpAndSettle();
    expect(find.text('Epic'), findsOneWidget);
    await t.tap(find.text('Epic'));
    await t.pumpAndSettle();
    expect(picked, 'epic');
    expect(find.text('Rare'), findsNothing, reason: 'menu closes');
  });

  testWidgets('opens from the keyboard', (t) async {
    await t.pumpWidget(_host(_rarity(null, (_) {})));
    await t.sendKeyEvent(LogicalKeyboardKey.tab);
    await t.pump();
    await t.sendKeyEvent(LogicalKeyboardKey.enter);
    await t.pumpAndSettle();
    expect(find.text('Rare'), findsOneWidget);
  });

  testWidgets('web Enter opens the filter and only the chosen item fires',
      (t) async {
    final picks = <String?>[];
    final webFilter = Shortcuts(
      shortcuts: const {
        SingleActivator(LogicalKeyboardKey.enter): ButtonActivateIntent(),
      },
      child: _rarity(null, picks.add),
    );
    await t.pumpWidget(_host(webFilter));

    Future<void> press(LogicalKeyboardKey key) async {
      await t.sendKeyEvent(key);
      await t.pumpAndSettle();
    }

    await press(LogicalKeyboardKey.tab);
    await press(LogicalKeyboardKey.enter);
    expect(find.text('Epic'), findsOneWidget);
    expect(picks, isEmpty);
    await press(LogicalKeyboardKey.arrowDown);
    await press(LogicalKeyboardKey.arrowDown);
    await press(LogicalKeyboardKey.enter);
    expect(picks, ['epic']);
    expect(find.text('Epic'), findsNothing);
  });

  testWidgets('an active filter gets the gold border', (t) async {
    await t.pumpWidget(_host(_rarity(null, (_) {})));
    final idle = (_decoration(t).border! as Border).top.color;
    await t.pumpWidget(_host(_rarity('epic', (_) {})));
    final active = (_decoration(t).border! as Border).top.color;
    expect(idle, AppColors.light.border);
    expect(active, AppColors.light.gold);
    expect(find.text('Epic'), findsOneWidget);
  });
}
