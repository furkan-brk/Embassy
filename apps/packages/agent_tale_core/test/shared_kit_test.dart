// Shared kit ported from feature/shared-widgets-sizing onto the current
// widget set: AppSheet (+ handle), AppSortButton and the chat kit
// (ChatBubble / ChatComposer / ChatSendButton / TypingDots).

import 'package:agent_tale_core/tokens/ui.dart';
import 'package:agent_tale_core/widgets/widgets.dart';
import 'package:flutter/material.dart';
import 'package:flutter/services.dart';
import 'package:flutter_test/flutter_test.dart';

const _phone = Size(375, 812);

Widget _host(Widget child) => MaterialApp(
      theme: AppTheme.darkTheme,
      home: Scaffold(body: Center(child: child)),
    );

Future<void> _setPhone(WidgetTester t) async {
  t.view.physicalSize = _phone;
  t.view.devicePixelRatio = 1.0;
  addTearDown(t.view.reset);
}

Widget _opener(Widget Function(BuildContext) open) => Builder(
      builder: (ctx) => TextButton(
        onPressed: () => AppSheet.show<void>(ctx, builder: open),
        child: const Text('open'),
      ),
    );

void main() {
  group('AppSheet', () {
    testWidgets('opens with handle, title, body and actions', (t) async {
      await t.pumpWidget(
        _host(
          _opener(
            (_) => AppSheet(
              title: 'Pick',
              actions: [
                TextButton(onPressed: () {}, child: const Text('Done')),
              ],
              child: const Text('sheet body'),
            ),
          ),
        ),
      );
      await t.tap(find.text('open'));
      await t.pumpAndSettle();
      expect(find.text('Pick'), findsOneWidget);
      expect(find.text('sheet body'), findsOneWidget);
      expect(find.text('Done'), findsOneWidget);
      expect(find.byType(AppSheetHandle), findsOneWidget);
      expect(t.takeException(), isNull);
    });

    testWidgets('caps width at sheetMax and height at the given factor',
        (t) async {
      t.view.physicalSize = const Size(1400, 1000);
      t.view.devicePixelRatio = 1.0;
      addTearDown(t.view.reset);
      await t.pumpWidget(
        _host(
          _opener(
            (_) => const AppSheet(
              scrollable: false,
              child: SizedBox.expand(key: ValueKey('fill')),
            ),
          ),
        ),
      );
      await t.tap(find.text('open'));
      await t.pumpAndSettle();
      // BottomSheet spans the window; the cap applies to its content.
      final sheet = t.getSize(find.byType(AppSheet));
      expect(sheet.width, AppSizing.sheetMax);
      expect(sheet.height, lessThanOrEqualTo(1000 * 0.85));
    });

    testWidgets('a long scrollable body does not overflow at 375x812',
        (t) async {
      await _setPhone(t);
      await t.pumpWidget(
        _host(
          _opener(
            (_) => AppSheet(
              title: 'Long',
              child: Column(
                children: [
                  for (var i = 0; i < 60; i++) Text('row $i'),
                ],
              ),
            ),
          ),
        ),
      );
      await t.tap(find.text('open'));
      await t.pumpAndSettle();
      expect(t.takeException(), isNull);
      expect(find.text('row 0'), findsOneWidget);
    });

    testWidgets('leading and trailing sit in the title row', (t) async {
      await t.pumpWidget(
        _host(
          _opener(
            (_) => const AppSheet(
              title: 'Detail',
              leading: Text('back'),
              trailing: Text('more'),
              child: Text('x'),
            ),
          ),
        ),
      );
      await t.tap(find.text('open'));
      await t.pumpAndSettle();
      final y = t.getCenter(find.text('Detail')).dy;
      expect(t.getCenter(find.text('back')).dy, closeTo(y, 2));
      expect(t.getCenter(find.text('more')).dy, closeTo(y, 2));
    });
  });

  group('AppSortButton', () {
    testWidgets('opens its menu and reports the picked option', (t) async {
      var value = 'a';
      await t.pumpWidget(
        _host(
          StatefulBuilder(
            builder: (_, set) => AppSortButton<String>(
              options: const ['a', 'b'],
              value: value,
              caption: 'Sort',
              labelOf: (_, o) => 'opt-$o',
              onChanged: (v) => set(() => value = v),
            ),
          ),
        ),
      );
      expect(find.text('opt-a'), findsOneWidget);
      await t.tap(find.byType(PopupMenuButton<String>));
      await t.pumpAndSettle();
      await t.tap(find.text('opt-b').last);
      await t.pumpAndSettle();
      expect(value, 'b');
      expect(find.text('opt-b'), findsOneWidget);
    });

    testWidgets('announces caption and current value as one button', (t) async {
      final handle = t.ensureSemantics();
      await t.pumpWidget(
        _host(
          AppSortButton<String>(
            options: const ['a'],
            value: 'a',
            caption: 'Sort',
            labelOf: (_, o) => 'Newest',
            onChanged: (_) {},
          ),
        ),
      );
      expect(
        t.getSemantics(find.byType(AppSortButton<String>)),
        containsSemantics(label: 'Sort: Newest', isButton: true),
      );
      handle.dispose();
    });
  });

  group('ChatSendButton', () {
    testWidgets('taps and keyboard activation fire onTap', (t) async {
      var sends = 0;
      await t.pumpWidget(
        _host(ChatSendButton(onTap: () => sends++, tooltip: 'Send')),
      );
      await t.tap(find.byType(ChatSendButton));
      expect(sends, 1);

      // Focus via Tab, then Enter / Space activate (ActivateIntent).
      await t.sendKeyEvent(LogicalKeyboardKey.tab);
      await t.pump();
      await t.sendKeyEvent(LogicalKeyboardKey.enter);
      await t.sendKeyEvent(LogicalKeyboardKey.space);
      await t.pump();
      expect(sends, 3);
    });

    testWidgets('is a disabled named button without onTap', (t) async {
      final handle = t.ensureSemantics();
      await t.pumpWidget(
        _host(const ChatSendButton(onTap: null, tooltip: 'Send')),
      );
      expect(
        t.getSemantics(find.byType(ChatSendButton)),
        containsSemantics(label: 'Send', isButton: true, isEnabled: false),
      );
      handle.dispose();
    });
  });

  group('ChatComposer', () {
    Widget composer(
      TextEditingController ctl,
      VoidCallback onSend, {
      bool enabled = true,
      bool busy = false,
    }) =>
        SizedBox(
          width: 360,
          child: ChatComposer(
            controller: ctl,
            onSend: onSend,
            enabled: enabled,
            busy: busy,
            hint: 'Say…',
            sendLabel: 'Send',
          ),
        );

    testWidgets('send needs text; the button and Enter both send', (t) async {
      var sends = 0;
      final ctl = TextEditingController();
      addTearDown(ctl.dispose);
      await t.pumpWidget(_host(composer(ctl, () => sends++)));

      // Empty field: the button is inert.
      await t.tap(find.byType(ChatSendButton), warnIfMissed: false);
      expect(sends, 0);

      await t.enterText(find.byType(TextField), 'hello');
      await t.pump();
      await t.tap(find.byType(ChatSendButton));
      expect(sends, 1);

      await t.testTextInput.receiveAction(TextInputAction.done);
      await t.pump();
      expect(sends, 2);
    });

    testWidgets('busy keeps the field editable but blocks send', (t) async {
      var sends = 0;
      final ctl = TextEditingController(text: 'queued');
      addTearDown(ctl.dispose);
      await t.pumpWidget(_host(composer(ctl, () => sends++, busy: true)));
      await t.tap(find.byType(ChatSendButton), warnIfMissed: false);
      expect(sends, 0);
      expect(t.widget<TextField>(find.byType(TextField)).enabled, isTrue);
    });

    testWidgets('disabled locks the field and blocks send', (t) async {
      var sends = 0;
      final ctl = TextEditingController(text: 'hi');
      addTearDown(ctl.dispose);
      await t.pumpWidget(_host(composer(ctl, () => sends++, enabled: false)));
      await t.tap(find.byType(ChatSendButton), warnIfMissed: false);
      expect(sends, 0);
      expect(t.widget<TextField>(find.byType(TextField)).enabled, isFalse);
    });

    testWidgets('header and footer render around the pill', (t) async {
      final ctl = TextEditingController();
      addTearDown(ctl.dispose);
      await t.pumpWidget(
        _host(
          SizedBox(
            width: 360,
            child: ChatComposer(
              controller: ctl,
              onSend: () {},
              hint: 'Say…',
              sendLabel: 'Send',
              header: const Text('mentions'),
              footer: const Text('caption'),
            ),
          ),
        ),
      );
      final field = t.getCenter(find.byType(TextField)).dy;
      expect(t.getCenter(find.text('mentions')).dy, lessThan(field));
      expect(t.getCenter(find.text('caption')).dy, greaterThan(field));
    });
  });

  group('ChatBubble / TypingDots', () {
    testWidgets('mount at 375x812 and align by role', (t) async {
      await _setPhone(t);
      await t.pumpWidget(
        MaterialApp(
          theme: AppTheme.darkTheme,
          home: const Scaffold(
            body: Column(
              children: [
                ChatBubble(role: ChatRole.user, child: Text('mine')),
                ChatBubble(role: ChatRole.agent, child: TypingDots()),
                ChatBubble(role: ChatRole.agent, child: Text('theirs')),
              ],
            ),
          ),
        ),
      );
      await t.pump(const Duration(milliseconds: 300));
      expect(t.takeException(), isNull);
      expect(t.getCenter(find.text('mine')).dx, greaterThan(_phone.width / 2));
      expect(t.getCenter(find.text('theirs')).dx, lessThan(_phone.width / 2));
    });

    testWidgets('a long message wraps within the width cap', (t) async {
      await _setPhone(t);
      await t.pumpWidget(
        _host(
          ChatBubble(
            role: ChatRole.agent,
            maxWidth: 200,
            child: Text('word ' * 80),
          ),
        ),
      );
      expect(t.takeException(), isNull);
      expect(
        t.getSize(find.byType(Container).first).width,
        lessThanOrEqualTo(200),
      );
    });
  });
}
