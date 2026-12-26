import 'dart:async';

import 'package:agent_tale_core/tokens/app_theme.dart';
import 'package:agent_tale_core/utils/deferred_widget.dart';
import 'package:flutter/material.dart';
import 'package:flutter_test/flutter_test.dart';

void main() {
  group('DeferredWidget', () {
    testWidgets('shows placeholder while loading and builder when completed',
        (tester) async {
      final completer = Completer<void>();

      await tester.pumpWidget(
        MaterialApp(
          theme: AppTheme.darkTheme,
          home: Scaffold(
            body: DeferredWidget(
              loader: () => completer.future,
              placeholder: const Text('Loading module...'),
              builder: () => const Text('Loaded content!'),
            ),
          ),
        ),
      );

      expect(find.text('Loading module...'), findsOneWidget);
      expect(find.text('Loaded content!'), findsNothing);

      completer.complete();
      await tester.pumpAndSettle();

      expect(find.text('Loading module...'), findsNothing);
      expect(find.text('Loaded content!'), findsOneWidget);
    });

    testWidgets('shows error view and retry button on load failure',
        (tester) async {
      var callCount = 0;
      Future<void> failingLoader() async {
        callCount++;
        throw Exception('Network error');
      }

      await tester.pumpWidget(
        MaterialApp(
          theme: AppTheme.darkTheme,
          home: Scaffold(
            body: DeferredWidget(
              loader: failingLoader,
              builder: () => const Text('Loaded content!'),
            ),
          ),
        ),
      );

      await tester.pumpAndSettle();

      expect(
        find.text('Failed to load module. Please check your connection.'),
        findsOneWidget,
      );
      expect(find.text('Retry'), findsOneWidget);
      expect(callCount, 1);
    });

    testWidgets('an already-loaded library builds without a placeholder frame',
        (tester) async {
      Future<void> loader() async {}
      Widget host() => MaterialApp(
            theme: AppTheme.darkTheme,
            home: Scaffold(
              body: DeferredWidget(
                loader: loader,
                placeholder: const Text('Loading module...'),
                builder: () => const Text('Loaded content!'),
              ),
            ),
          );

      await tester.pumpWidget(host());
      await tester.pumpAndSettle();
      expect(find.text('Loaded content!'), findsOneWidget);

      await tester
          .pumpWidget(const MaterialApp(home: Scaffold(body: Text('Away'))));
      // Remount: the very first frame already shows the screen.
      await tester.pumpWidget(host());
      expect(find.text('Loading module...'), findsNothing);
      expect(find.text('Loaded content!'), findsOneWidget);
    });
  });
}
