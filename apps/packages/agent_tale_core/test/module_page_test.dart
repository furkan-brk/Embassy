import 'package:agent_tale_core/tokens/ui.dart';
import 'package:agent_tale_core/widgets/widgets.dart';
import 'package:flutter/material.dart';
import 'package:flutter_test/flutter_test.dart';

Widget _host(Widget child) => MaterialApp(home: child);

Future<void> _setViewport(WidgetTester t, Size size) async {
  t.view.physicalSize = size;
  t.view.devicePixelRatio = 1;
  addTearDown(t.view.reset);
}

void main() {
  testWidgets('every page starts at the same left edge, whatever its maxWidth',
      (t) async {
    await _setViewport(t, const Size(1920, 1000));
    final lefts = <double>[];
    for (final maxWidth in [
      AppSizing.pageMaxWide,
      AppSizing.pageMax,
      820.0,
    ]) {
      await t.pumpWidget(
        _host(
          ModulePage(
            maxWidth: maxWidth,
            child: const Text('head', key: Key('head')),
          ),
        ),
      );
      lefts.add(t.getTopLeft(find.byKey(const Key('head'))).dx);
      // The page's own cap only trims the right side.
      expect(
        t.getSize(find.byType(SizedBox).first).width,
        lessThanOrEqualTo(maxWidth),
      );
    }
    expect(lefts.toSet(), hasLength(1), reason: 'lefts: $lefts');
  });

  testWidgets('a page always opens at the top and scrollToTop rewinds it',
      (t) async {
    await _setViewport(t, const Size(1200, 800));
    Widget page(String id) => ModulePage(
          key: ValueKey(id),
          child: Column(
            children: [
              for (var i = 0; i < 60; i++)
                SizedBox(height: 80, child: Text('$id $i')),
            ],
          ),
        );

    await t.pumpWidget(_host(page('a')));
    final scrollable = find.byType(Scrollable).first;
    await t.drag(scrollable, const Offset(0, -1500));
    await t.pumpAndSettle();
    expect(
      t.state<ScrollableState>(scrollable).position.pixels,
      greaterThan(0),
    );

    expect(ModulePage.scrollToTop(), isTrue);
    await t.pumpAndSettle();
    expect(t.state<ScrollableState>(scrollable).position.pixels, 0);

    await t.drag(scrollable, const Offset(0, -1500));
    await t.pumpAndSettle();

    // Swap to another page: it must not inherit the previous offset.
    await t.pumpWidget(_host(page('b')));
    await t.pumpAndSettle();
    expect(
      t.state<ScrollableState>(find.byType(Scrollable).first).position.pixels,
      0,
    );
  });

  testWidgets('non-scrollable page lets its body fill the height', (t) async {
    await _setViewport(t, const Size(1200, 800));
    await t.pumpWidget(
      _host(
        const ModulePage(
          scrollable: false,
          child: Column(
            children: [
              Text('head'),
              Expanded(child: SizedBox.expand(key: Key('fill'))),
            ],
          ),
        ),
      ),
    );
    expect(t.getSize(find.byKey(const Key('fill'))).height, greaterThan(500));
  });

  for (final width in [375.0, 768.0, 1920.0]) {
    testWidgets(
        'lazy rows keep the module gutters and one scroll owner at $width',
        (t) async {
      await _setViewport(t, Size(width, 800));
      const head = SizedBox(height: 80, key: Key('header'));
      const first = Key('row-0');
      await t.pumpWidget(_host(const ModulePage(maxWidth: 820, child: head)));
      final expected = t.getRect(find.byKey(head.key!));
      var builds = 0;
      await t.pumpWidget(
        _host(
          ModulePage(
            maxWidth: 820,
            showScrollbar: width == 768,
            slivers: [
              SliverList.builder(
                itemCount: 10000,
                itemBuilder: (_, index) {
                  builds++;
                  return SizedBox(key: Key('row-$index'), height: 50);
                },
              ),
            ],
            child: head,
          ),
        ),
      );
      await t.pumpAndSettle();
      expect(t.getRect(find.byKey(head.key!)), expected);
      final row = t.getRect(find.byKey(first));
      expect(row.topLeft, expected.bottomLeft);
      expect(row.width, expected.width);
      expect(builds, lessThan(100));
      expect(find.byType(Scrollable), findsOneWidget);
      await t.drag(find.byType(Scrollable), const Offset(0, -1600));
      await t.pumpAndSettle();
      expect(find.byKey(first), findsNothing);
      expect(ModulePage.scrollToTop(), isTrue);
      await t.pumpAndSettle();
      expect(t.getRect(find.byKey(first)), row);
      expect(t.takeException(), isNull);
    });
  }
}
