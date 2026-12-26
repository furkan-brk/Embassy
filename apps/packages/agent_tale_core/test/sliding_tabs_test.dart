import 'package:agent_tale_core/agent_tale_core.dart';
import 'package:flutter/material.dart';
import 'package:flutter_test/flutter_test.dart';

Widget _host(Widget child, {bool reduced = false}) => MaterialApp(
      theme: ThemeData(extensions: const [AppColors.dark]),
      home: MediaQuery(
        data: MediaQueryData(disableAnimations: reduced),
        child: Scaffold(body: Center(child: child)),
      ),
    );

const _labels = ['Documents', 'Memory', 'Skills', 'Map'];

Widget _segmented(int i, {bool reduced = false}) => _host(
      SegmentedTabs(
        tabs: [for (final l in _labels) SegmentedTab(label: l)],
        selectedIndex: i,
        onSelected: (_) {},
      ),
      reduced: reduced,
    );

Widget _underline(int i) => _host(
      UnderlineTabs(
        tabs: [for (final l in _labels) UnderlineTab(label: l)],
        selected: i,
        onChanged: (_) {},
      ),
    );

AnimatedPositioned _marker(WidgetTester t) =>
    t.widget<AnimatedPositioned>(find.byType(AnimatedPositioned));

/// Left edge of the tab labelled [label], in the tab row's frame.
double _tabLeft(WidgetTester t, String label) {
  final row = t.getTopLeft(
    find.ancestor(of: find.text(label), matching: find.byType(Row)).last,
  );
  final tab = t.getTopLeft(
    find.ancestor(of: find.text(label), matching: find.byType(Semantics)).first,
  );
  return tab.dx - row.dx;
}

void main() {
  group('SegmentedTabs', () {
    testWidgets('the pill slides to the selected segment', (t) async {
      await t.pumpWidget(_segmented(0));
      await t.pumpAndSettle();
      final start = _marker(t).left!;

      await t.pumpWidget(_segmented(2));
      await t.pump();
      expect(_marker(t).duration, AppAnimations.transitionDuration);
      await t.pumpAndSettle();
      expect(_marker(t).left, greaterThan(start));
      expect(_marker(t).left, closeTo(_tabLeft(t, 'Skills'), 0.01));
    });

    testWidgets('reduced motion jumps instead of sliding', (t) async {
      await t.pumpWidget(_segmented(0, reduced: true));
      await t.pumpAndSettle();
      await t.pumpWidget(_segmented(3, reduced: true));
      await t.pump();
      expect(_marker(t).duration, Duration.zero);
    });

    testWidgets('selecting a segment does not move the others', (t) async {
      await t.pumpWidget(_segmented(0));
      await t.pumpAndSettle();
      final before = _tabLeft(t, 'Map');
      await t.pumpWidget(_segmented(1));
      await t.pumpAndSettle();
      expect(_tabLeft(t, 'Map'), before);
    });
  });

  group('UnderlineTabs', () {
    testWidgets('the line slides under the active tab', (t) async {
      await t.pumpWidget(_underline(0));
      await t.pumpAndSettle();
      final start = _marker(t).left!;

      await t.pumpWidget(_underline(3));
      await t.pumpAndSettle();
      final m = _marker(t);
      expect(m.left, greaterThan(start));
      expect(m.height, 2);
      expect(m.left, closeTo(_tabLeft(t, 'Map'), 0.01));
    });
  });
}
