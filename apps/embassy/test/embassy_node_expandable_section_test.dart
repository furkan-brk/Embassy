// The fold used for "Technical details": the whole row is the control.
import 'package:agent_tale_core/agent_tale_core.dart';
import 'package:agent_tale_core/widgets/app_pressable.dart';
import 'package:agent_tale_embassy_ui/view/widget/node/common/node_design.dart';
import 'package:agent_tale_embassy_ui/view/widget/node/common/node_expandable_section.dart';
import 'package:flutter/material.dart';
import 'package:flutter/services.dart';
import 'package:flutter_test/flutter_test.dart';

const _label = 'Technical details';

Future<void> _pump(WidgetTester t, {bool compactOnly = false}) => t.pumpWidget(
      MaterialApp(
        localizationsDelegates: AppLocalizations.localizationsDelegates,
        supportedLocales: AppLocalizations.supportedLocales,
        home: Scaffold(
          body: SingleChildScrollView(
            child: NodeExpandableSection(
              label: _label,
              initiallyOpen: false,
              compactOnly: compactOnly,
              child: const Text('content'),
            ),
          ),
        ),
      ),
    );

void main() {
  final row = find.descendant(
    of: find.byType(NodeExpandableSection),
    matching: find.byType(AppPressable),
  );

  for (final width in [375.0, 1200.0]) {
    testWidgets('label, empty space and sign all toggle at $width', (t) async {
      t.view.physicalSize = Size(width, 800);
      t.view.devicePixelRatio = 1;
      addTearDown(t.view.reset);
      await _pump(t);
      expect(find.text('content'), findsNothing);
      final box = t.getRect(row);
      expect(box.height, greaterThanOrEqualTo(AppSizing.minTapTarget));

      await t.tap(find.text(_label));
      await t.pumpAndSettle();
      expect(find.text('content'), findsOneWidget);

      await t.tapAt(box.center);
      await t.pumpAndSettle();
      expect(find.text('content'), findsNothing);

      await t.tap(find.descendant(of: row, matching: find.byType(LineIcon)));
      await t.pumpAndSettle();
      expect(find.text('content'), findsOneWidget);
      expect(t.takeException(), isNull);
    });
  }

  testWidgets('one keyboard stop, announced with its state', (t) async {
    final semantics = t.ensureSemantics();
    await _pump(t);
    expect(
      t.getSemantics(row),
      containsSemantics(
        isButton: true,
        hasExpandedState: true,
        isExpanded: false,
      ),
    );
    await t.sendKeyEvent(LogicalKeyboardKey.tab);
    await t.sendKeyEvent(LogicalKeyboardKey.enter);
    await t.pumpAndSettle();
    expect(find.text('content'), findsOneWidget);
    expect(
      t.getSemantics(row),
      containsSemantics(
        isButton: true,
        hasExpandedState: true,
        isExpanded: true,
      ),
    );
    semantics.dispose();
  });

  testWidgets('compact-only section stays a plain heading when wide',
      (t) async {
    t.view.physicalSize = const Size(1200, 800);
    t.view.devicePixelRatio = 1;
    addTearDown(t.view.reset);
    await _pump(t, compactOnly: true);
    expect(row, findsNothing);
    expect(find.text('content'), findsOneWidget);
  });

  testWidgets('card footer: last, edge to edge, and nothing above it moves',
      (t) async {
    await t.pumpWidget(
      const MaterialApp(
        localizationsDelegates: AppLocalizations.localizationsDelegates,
        supportedLocales: AppLocalizations.supportedLocales,
        home: Scaffold(
          body: SingleChildScrollView(
            child: NodePanel(
              footer: NodeExpandableSection.footer(
                label: _label,
                child: Text('content'),
              ),
              child: Text('action'),
            ),
          ),
        ),
      ),
    );
    final card = t.getRect(find.byType(NodePanel));
    final action = t.getRect(find.text('action'));
    final strip = t.getRect(row);
    expect(strip.top, greaterThan(action.bottom));
    // Only the card's 1px border lies outside the strip.
    expect(strip.left, card.left + 1);
    expect(strip.right, card.right - 1);
    expect(strip.bottom, card.bottom - 1);
    expect(find.text('content'), findsNothing);

    await t.tap(find.text(_label));
    await t.pumpAndSettle();
    expect(find.text('content'), findsOneWidget);
    expect(t.getRect(find.text('action')), action);
    expect(t.getRect(row), strip);
    expect(t.takeException(), isNull);
  });
}
