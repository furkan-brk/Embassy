// SnackBarHost: messages stay visible and tappable over an open dialog, and
// the on-screen keyboard moves them without moving the page.
import 'package:agent_tale_core/agent_tale_core.dart';
import 'package:flutter/material.dart';
import 'package:flutter_test/flutter_test.dart';

void main() {
  late BuildContext page;

  Future<void> pumpApp(WidgetTester t, {bool resize = false}) => t.pumpWidget(
        MaterialApp(
          scaffoldMessengerKey: SnackBarService.messengerKey,
          theme: AppTheme.midnightTheme,
          localizationsDelegates: AppLocalizations.localizationsDelegates,
          supportedLocales: AppLocalizations.supportedLocales,
          builder: (_, child) =>
              SnackBarHost(resizeForKeyboard: resize, child: child!),
          home: Scaffold(
            resizeToAvoidBottomInset: false,
            body: Builder(
              builder: (c) {
                page = c;
                return const SizedBox.expand(key: Key('page'));
              },
            ),
          ),
        ),
      );

  for (final (name, open) in <(String, void Function())>[
    (
      'dialog',
      () => showAppDialog<void>(
            context: page,
            builder: (_) => const AppDialog(
              title: 'Open',
              content: SizedBox(height: 80),
            ),
          ),
    ),
    (
      'sheet',
      () => AppSheet.show<void>(
            page,
            builder: (_) => const SizedBox(height: 300, child: Text('Open')),
          ),
    ),
  ]) {
    testWidgets('a message is above an open $name', (t) async {
      await pumpApp(t);
      open();
      await t.pumpAndSettle();
      var tapped = 0;
      SnackBarService.error(
        'Failed',
        action: SnackBarAction(label: 'Copy', onPressed: () => tapped++),
      );
      await t.pumpAndSettle();
      expect(find.text('Failed').hitTestable(), findsOneWidget);
      await t.tap(find.text('Copy').hitTestable());
      await t.pumpAndSettle();
      expect(tapped, 1);
      expect(find.text('Open'), findsOneWidget);
    });
  }

  for (final resize in [false, true]) {
    testWidgets('the keyboard lifts the message (resize: $resize)', (t) async {
      t.view
        ..physicalSize = const Size(390, 844)
        ..devicePixelRatio = 1;
      addTearDown(t.view.reset);
      await pumpApp(t, resize: resize);
      t.view.viewInsets = const FakeViewPadding(bottom: 300);
      SnackBarService.error('Failed');
      await t.pumpAndSettle();
      expect(t.getRect(find.text('Failed')).bottom, lessThan(544));
      expect(
        t.getSize(find.byKey(const Key('page'))).height,
        resize ? 544 : 844,
      );
      expect(MediaQuery.viewInsetsOf(page).bottom, resize ? 0 : 300);
      await t.pump(const Duration(seconds: 10));
      await t.pumpAndSettle();
    });
  }

  testWidgets('clearError lets the same error be announced again', (t) async {
    await pumpApp(t);
    SnackBarService.success('Saved');
    await t.pumpAndSettle();
    SnackBarService.clearError();
    await t.pump();
    expect(find.text('Saved'), findsOneWidget);

    SnackBarService.error('Failed');
    await t.pumpAndSettle();
    SnackBarService.clearError();
    await t.pumpAndSettle();
    expect(find.text('Failed'), findsNothing);
    SnackBarService.error('Failed');
    await t.pumpAndSettle();
    expect(find.text('Failed'), findsOneWidget);
    await t.pump(const Duration(seconds: 10));
    await t.pumpAndSettle();
  });
}
