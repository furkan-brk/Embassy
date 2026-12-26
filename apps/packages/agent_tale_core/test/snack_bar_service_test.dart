import 'dart:math' as math;
import 'dart:ui' show PlatformDispatcher;

import 'package:agent_tale_core/agent_tale_core.dart';
import 'package:flutter/material.dart';
import 'package:flutter_test/flutter_test.dart';

void main() {
  setUp(AppErrorLog.clear);

  Future<BuildContext> pumpApp(WidgetTester tester, {ThemeData? theme}) async {
    late BuildContext context;
    await tester.pumpWidget(
      MaterialApp(
        scaffoldMessengerKey: SnackBarService.messengerKey,
        theme: theme ?? AppTheme.midnightTheme,
        localizationsDelegates: AppLocalizations.localizationsDelegates,
        supportedLocales: AppLocalizations.supportedLocales,
        // Like the Embassy apps: the Scaffold sits above the navigator, so
        // the snackbar has no Overlay ancestor.
        builder: (_, child) => Scaffold(body: child),
        home: Builder(
          builder: (c) {
            context = c;
            return const SizedBox.expand();
          },
        ),
      ),
    );
    return context;
  }

  SnackBar bar(WidgetTester tester) =>
      tester.widget<SnackBar>(find.byType(SnackBar));

  final close = find.byWidgetPredicate(
    (w) => w is Semantics && w.properties.label == 'Close',
  );

  testWidgets('each kind has its own fill, without a context', (tester) async {
    await pumpApp(tester);
    const c = AppColors.midnight;
    final cases = {
      SnackBarService.success: c.success,
      SnackBarService.error: c.error,
      SnackBarService.warning: c.warning,
      SnackBarService.info: c.info,
    };
    for (final MapEntry(key: show, value: fill) in cases.entries) {
      show('Message $fill');
      await tester.pumpAndSettle();
      expect(find.byType(SnackBar), findsOneWidget);
      expect(bar(tester).backgroundColor, fill);
    }
  });

  testWidgets('X closes it', (tester) async {
    await pumpApp(tester);
    SnackBarService.success('Login successful!');
    await tester.pumpAndSettle();
    await tester.tap(close);
    await tester.pumpAndSettle();
    expect(find.byType(SnackBar), findsNothing);
  });

  testWidgets('success leaves after 3 s, an error stays for 6', (tester) async {
    await pumpApp(tester);
    SnackBarService.success('Saved');
    await tester.pumpAndSettle();
    await tester.pump(const Duration(seconds: 4));
    await tester.pumpAndSettle();
    expect(find.text('Saved'), findsNothing);

    SnackBarService.error('Failed');
    await tester.pumpAndSettle();
    await tester.pump(const Duration(seconds: 4));
    await tester.pumpAndSettle();
    expect(find.text('Failed'), findsOneWidget);
    await tester.pump(const Duration(seconds: 3));
    await tester.pumpAndSettle();
    expect(find.text('Failed'), findsNothing);
  });

  testWidgets('a new message replaces, a repeated one is shown once',
      (tester) async {
    final context = await pumpApp(tester);
    SnackBarService.error('One');
    await tester.pumpAndSettle();
    SnackBarService.error('One');
    AppSnackBar.error(context, 'One');
    await tester.pumpAndSettle();
    expect(find.text('One'), findsOneWidget);

    SnackBarService.error('Two');
    await tester.pumpAndSettle();
    expect(find.text('One'), findsNothing);
    expect(find.text('Two'), findsOneWidget);

    // No copies of "One" were queued behind it, and it can be shown again.
    await tester.tap(close);
    await tester.pumpAndSettle();
    expect(find.byType(SnackBar), findsNothing);
    SnackBarService.error('One');
    await tester.pumpAndSettle();
    expect(find.text('One'), findsOneWidget);
  });

  testWidgets('on a phone a long message keeps its width, action below',
      (tester) async {
    tester.view.physicalSize = const Size(320, 700);
    tester.view.devicePixelRatio = 1;
    addTearDown(tester.view.reset);
    await pumpApp(tester);
    const message = 'The node cannot reach the blockchain. Check the address.';
    SnackBarService.error(
      message,
      action: SnackBarAction(label: 'Copy error details', onPressed: () {}),
    );
    await tester.pumpAndSettle();
    expect(tester.takeException(), isNull);
    expect(
      tester.getTopLeft(find.text('Copy error details')).dy,
      greaterThanOrEqualTo(tester.getBottomLeft(find.text(message)).dy),
    );
  });

  testWidgets('the action runs and closes the message', (tester) async {
    await pumpApp(tester);
    var ran = 0;
    SnackBarService.info(
      'Moved',
      action: SnackBarAction(label: 'Undo', onPressed: () => ran++),
    );
    await tester.pumpAndSettle();
    await tester.tap(find.text('Undo'));
    await tester.pumpAndSettle();
    expect(ran, 1);
    expect(find.byType(SnackBar), findsNothing);
  });

  testWidgets('fits its text, and wraps on a phone', (tester) async {
    await pumpApp(tester);
    SnackBarService.success('Saved');
    await tester.pumpAndSettle();
    expect(bar(tester).width, lessThan(200));
    expect(tester.takeException(), isNull);

    tester.view.devicePixelRatio = 1;
    tester.view.physicalSize = const Size(375, 812);
    addTearDown(tester.view.reset);
    await tester.pumpAndSettle();
    SnackBarService.error('A long message about what went wrong. ' * 3);
    await tester.pumpAndSettle();
    expect(bar(tester).width, 375 - 32);
    expect(tester.takeException(), isNull);
    expect(tester.getRect(close).right, lessThanOrEqualTo(375 - 16));
  });

  testWidgets('log shows the line but never the detail', (tester) async {
    await pumpApp(tester);
    SnackBarService.log('getX: HTTP 500', detail: 'secret body');
    await tester.pumpAndSettle();
    expect(find.text('getX: HTTP 500'), findsOneWidget);
    expect(find.textContaining('secret body'), findsNothing);
    expect('${AppErrorLog.entries.single.exception}', contains('secret body'));
  });

  testWidgets('a log line does not push out a real message', (tester) async {
    await pumpApp(tester);
    SnackBarService.error('Could not save');
    await tester.pumpAndSettle();
    SnackBarService.log('save: HTTP 500');
    await tester.pumpAndSettle();
    expect(find.text('Could not save'), findsOneWidget);
    expect(find.text('save: HTTP 500'), findsNothing);
  });

  testWidgets('an uncaught async error is shown', (tester) async {
    await pumpApp(tester);
    final flutterError = FlutterError.onError;
    final errorWidget = ErrorWidget.builder;
    final platformError = PlatformDispatcher.instance.onError;
    installErrorHandlers();
    final handled = PlatformDispatcher.instance.onError!(
      StateError('boom'),
      StackTrace.empty,
    );
    await tester.pumpAndSettle();
    expect(find.textContaining('boom'), findsOneWidget);
    SnackBarService.messengerKey.currentState!.removeCurrentSnackBar();
    await tester.pumpAndSettle();
    // A font that could not be downloaded is recorded, not announced.
    PlatformDispatcher.instance.onError!(
      Exception('Failed to load font with url https://fonts.gstatic.com/x'),
      StackTrace.empty,
    );
    await tester.pumpAndSettle();
    expect(find.byType(SnackBar), findsNothing);
    expect(AppErrorLog.entries, hasLength(2));
    PlatformDispatcher.instance.onError!(
      StateError('again'),
      StackTrace.empty,
    );
    FlutterError.onError = flutterError;
    ErrorWidget.builder = errorWidget;
    PlatformDispatcher.instance.onError = platformError;

    await tester.pumpAndSettle();
    expect(handled, isTrue);
    expect(find.textContaining('Something went wrong'), findsOneWidget);
  });

  testWidgets('is harmless before the app or a Scaffold exists',
      (tester) async {
    SnackBarService.error('Nobody sees this');
    SnackBarService.log('early');
    await tester.pumpWidget(
      MaterialApp(
        scaffoldMessengerKey: SnackBarService.messengerKey,
        theme: AppTheme.midnightTheme,
        localizationsDelegates: AppLocalizations.localizationsDelegates,
        home: const SizedBox.expand(),
      ),
    );
    SnackBarService.log('no scaffold');
    SnackBarService.uncaught(StateError('no scaffold'));
    await tester.pumpAndSettle();
    expect(tester.takeException(), isNull);
  });

  test('text is readable on every fill (WCAG AA)', () {
    double contrast(Color a, Color b) {
      final la = a.computeLuminance();
      final lb = b.computeLuminance();
      return (math.max(la, lb) + 0.05) / (math.min(la, lb) + 0.05);
    }

    for (final c in [AppColors.midnight, AppColors.light, AppColors.dark]) {
      for (final kind in SnackBarKind.values) {
        expect(
          contrast(kind.ink(c), kind.fill(c)),
          greaterThanOrEqualTo(4.5),
          reason: '$kind ${c.brightness}',
        );
      }
    }
  });
}
