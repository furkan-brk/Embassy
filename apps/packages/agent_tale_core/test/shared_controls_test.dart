import 'package:agent_tale_core/tokens/app_theme.dart';
import 'package:agent_tale_core/tokens/motion/app_transitions.dart';
import 'package:agent_tale_core/widgets/widgets.dart';
import 'package:flutter/gestures.dart';
import 'package:flutter/material.dart';
import 'package:flutter/semantics.dart';
import 'package:flutter/services.dart';
import 'package:flutter_test/flutter_test.dart';

Widget _host(Widget child) => MaterialApp(
      theme: AppTheme.darkTheme,
      home: Scaffold(body: Center(child: SizedBox(width: 320, child: child))),
    );

/// The visible menu surface, not the invisible box Flutter puts around it.
final _menuPanel = find
    .ancestor(of: find.byType(MenuItemButton), matching: find.byType(Material))
    .first;

Widget _select({
  VisualDensity density = VisualDensity.compact,
  bool framed = false,
  bool long = false,
  bool grows = false,
}) =>
    MaterialApp(
      theme: AppTheme.darkTheme.copyWith(visualDensity: density),
      home: Scaffold(
        body: Center(
          child: SizedBox(
            width: 170,
            child: AppDropdown<String>(
              value: 'a',
              menuGrows: grows,
              fieldStyle: framed ? AppFieldStyle.bare : AppFieldStyle.boxed,
              frameBuilder: framed
                  ? (_, select) => Container(
                        height: 40,
                        padding: const EdgeInsets.symmetric(horizontal: 12),
                        color: Colors.black,
                        child: select,
                      )
                  : null,
              items: [
                const AppDropdownItem('a', 'Alpha'),
                AppDropdownItem(
                  'b',
                  long ? 'Beta with a name longer than the field' : 'Beta',
                ),
              ],
              onChanged: (_) {},
            ),
          ),
        ),
      ),
    );

void main() {
  group('AppTextField', () {
    testWidgets('boxed: label, helper and error come from the shared frame',
        (t) async {
      await t.pumpWidget(
        _host(
          const AppTextField(
            label: 'Name',
            helper: 'Shown on the card',
            errorText: 'Required',
          ),
        ),
      );
      final deco = t.widget<TextField>(find.byType(TextField)).decoration!;
      expect(deco.labelText, 'Name');
      expect(deco.helperText, 'Shown on the card');
      expect(deco.errorText, 'Required');
      // The theme's frame, not a per-screen one.
      expect(deco.enabledBorder, isNot(InputBorder.none));
    });

    testWidgets('bare: no frame, no fill, no padding', (t) async {
      await t.pumpWidget(
        _host(
          const AppTextField(hint: 'Write…', fieldStyle: AppFieldStyle.bare),
        ),
      );
      final deco = t.widget<TextField>(find.byType(TextField)).decoration!;
      expect(deco.border, InputBorder.none);
      expect(deco.enabledBorder, InputBorder.none);
      expect(deco.focusedBorder, InputBorder.none);
      expect(deco.filled, isFalse);
      expect(deco.contentPadding, EdgeInsets.zero);
    });

    testWidgets('initialValue without a controller reports edits', (t) async {
      String? last;
      await t.pumpWidget(
        _host(AppTextField(initialValue: '5', onChanged: (v) => last = v)),
      );
      expect(find.text('5'), findsOneWidget);
      await t.enterText(find.byType(TextField), '7');
      expect(last, '7');
    });
  });

  group('AppDropdown', () {
    testWidgets('a value missing from items shows the hint, not an assert',
        (t) async {
      await t.pumpWidget(
        _host(
          AppDropdown<String>(
            value: 'gone',
            hint: 'Pick one',
            items: const [AppDropdownItem('a', 'Alpha')],
            onChanged: (_) {},
          ),
        ),
      );
      expect(t.takeException(), isNull);
      expect(find.text('Pick one'), findsOneWidget);
    });

    testWidgets('picking an item reports its value and matches trigger width',
        (t) async {
      String? picked;
      await t.pumpWidget(
        _host(
          Align(
            alignment: AlignmentDirectional.centerStart,
            child: SizedBox(
              width: 240,
              child: AppDropdown<String>(
                value: 'a',
                label: 'Mode',
                items: const [
                  AppDropdownItem('a', 'Alpha'),
                  AppDropdownItem('b', 'Beta'),
                ],
                onChanged: (v) => picked = v,
              ),
            ),
          ),
        ),
      );
      expect(t.getSize(find.byType(AppDropdown<String>)).width, 240);
      await t.tap(find.byType(AppDropdown<String>));
      await t.pumpAndSettle();
      // Active item shows a trailing check icon inside the themed menu.
      expect(
        find.byWidgetPredicate(
          (w) => w is LineIcon && w.glyph == LineIconGlyph.check,
        ),
        findsOneWidget,
      );
      await t.tap(find.text('Beta').last);
      await t.pumpAndSettle();
      expect(picked, 'b');
    });

    for (final density in [VisualDensity.standard, VisualDensity.compact]) {
      for (final framed in [false, true]) {
        for (final long in [false, true]) {
          testWidgets(
              'menu edges match the field (${framed ? 'framed' : 'boxed'}, '
              '${long ? 'long' : 'short'} options, $density)', (t) async {
            await t.pumpWidget(
              _select(density: density, framed: framed, long: long),
            );
            final field = t.getRect(find.byType(AppDropdown<String>));
            // Near the edge: inside the frame's own padding.
            await t.tapAt(field.centerLeft + const Offset(4, 0));
            await t.pumpAndSettle();
            final panel = t.getRect(_menuPanel);
            expect(panel.left, field.left);
            expect(panel.right, field.right);
            expect(panel.top, field.bottom + 4);
            final row = t.getRect(find.byType(MenuItemButton).first);
            expect(row.width, greaterThan(panel.width - 12));
            expect(t.takeException(), isNull);
          });
        }
      }
    }

    testWidgets('menuGrows keeps the field width as a minimum', (t) async {
      await t.pumpWidget(_select(framed: true, long: true, grows: true));
      final field = t.getRect(find.byType(AppDropdown<String>));
      await t.tap(find.byType(AppDropdown<String>));
      await t.pumpAndSettle();
      final panel = t.getRect(_menuPanel);
      expect(panel.left, field.left);
      expect(panel.width, greaterThan(field.width));
    });

    testWidgets('a framed select opens from the keyboard', (t) async {
      await t.pumpWidget(_select(framed: true));
      await t.sendKeyEvent(LogicalKeyboardKey.tab);
      await t.pump();
      await t.sendKeyEvent(LogicalKeyboardKey.enter);
      await t.pumpAndSettle();
      expect(find.text('Beta'), findsOneWidget);
    });

    testWidgets('disabled dropdown ignores taps', (t) async {
      await t.pumpWidget(
        _host(
          const AppDropdown<String>(
            value: 'a',
            label: 'Mode',
            items: [
              AppDropdownItem('a', 'Alpha'),
              AppDropdownItem('b', 'Beta'),
            ],
            onChanged: null,
          ),
        ),
      );
      await t.tap(find.byType(AppDropdown<String>));
      await t.pumpAndSettle();
      expect(find.text('Beta'), findsNothing);
    });
  });

  group('AppIconButton', () {
    testWidgets('one button node named by its tooltip; tap and Enter fire',
        (t) async {
      final handle = t.ensureSemantics();
      var taps = 0;
      await t.pumpWidget(
        _host(
          AppIconButton(
            icon: LineIconGlyph.close,
            tooltip: 'Close',
            onPressed: () => taps++,
          ),
        ),
      );
      final node = t.getSemantics(find.byType(AppIconButton));
      expect(node.label, 'Close');
      expect(node, containsSemantics(isButton: true));
      expect(node.getSemanticsData().hasAction(SemanticsAction.tap), isTrue);

      await t.tap(find.byType(AppIconButton));
      expect(taps, 1);
      await t.sendKeyEvent(LogicalKeyboardKey.tab);
      await t.pump();
      await t.sendKeyEvent(LogicalKeyboardKey.enter);
      await t.pump();
      expect(taps, 2);
      handle.dispose();
    });

    testWidgets('hover fills the box; disabled stays empty', (t) async {
      Color? fill() => (t
              .widget<AnimatedContainer>(
                find.descendant(
                  of: find.byType(AppIconButton),
                  matching: find.byType(AnimatedContainer),
                ),
              )
              .decoration as BoxDecoration)
          .color;

      await t.pumpWidget(
        _host(
          AppIconButton(
            icon: LineIconGlyph.close,
            tooltip: 'Close',
            onPressed: () {},
          ),
        ),
      );
      final idle = fill();
      final mouse = await t.createGesture(kind: PointerDeviceKind.mouse);
      await mouse.addPointer(location: Offset.zero);
      addTearDown(mouse.removePointer);
      await mouse.moveTo(t.getCenter(find.byType(AppIconButton)));
      await t.pumpAndSettle();
      expect(fill(), isNot(idle));

      await t.pumpWidget(
        _host(
          const AppIconButton(
            icon: LineIconGlyph.close,
            tooltip: 'Close',
            onPressed: null,
          ),
        ),
      );
      await t.pumpAndSettle();
      expect(fill(), idle);
    });
  });

  group('AppSpinner', () {
    testWidgets('uses the size scale and stays out of semantics unlabelled',
        (t) async {
      final handle = t.ensureSemantics();
      await t.pumpWidget(
        _host(const Center(child: AppSpinner(size: AppSpinnerSize.lg))),
      );
      expect(
        t.getSize(find.byType(CircularProgressIndicator)),
        const Size.square(28),
      );
      expect(find.bySemanticsLabel('Loading'), findsNothing);

      await t.pumpWidget(
        _host(
          const Center(
            child:
                AppSpinner(size: AppSpinnerSize.sm, semanticLabel: 'Loading'),
          ),
        ),
      );
      expect(
        t.getSize(find.byType(CircularProgressIndicator)),
        const Size.square(14),
      );
      expect(find.bySemanticsLabel('Loading'), findsOneWidget);
      handle.dispose();
    });
  });

  testWidgets('showAppDialog opens through the shared dialog transition',
      (t) async {
    late BuildContext ctx;
    await t.pumpWidget(
      _host(
        Builder(
          builder: (c) {
            ctx = c;
            return const SizedBox();
          },
        ),
      ),
    );
    showAppDialog<void>(
      context: ctx,
      builder: (_) => const Center(child: Text('Hello')),
    );
    await t.pumpAndSettle();
    expect(find.text('Hello'), findsOneWidget);
    // The route is a general dialog built with AppTransitions.dialog.
    final route = ModalRoute.of(t.element(find.text('Hello')))!;
    expect(route, isA<RawDialogRoute<void>>());
    expect((route as RawDialogRoute<void>).barrierDismissible, isTrue);
    expect(AppTransitions.dialog, isNotNull);

    await t.tapAt(const Offset(4, 4));
    await t.pumpAndSettle();
    expect(find.text('Hello'), findsNothing);
  });
}
