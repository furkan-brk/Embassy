// The Dungeon Master bubble, the top bar's right-hand icons, and the room a
// page leaves for the bubble.
import 'package:agent_tale_core/agent_tale_core.dart';
import 'package:agent_tale_embassy_ui/agent_tale_embassy_ui.dart';
import 'package:agent_tale_embassy_ui/view/widget/node/dungeon_master/node_chat.dart';
import 'package:agent_tale_embassy_ui/view/widget/node/dungeon_master/node_chat_bubble.dart';
import 'package:agent_tale_embassy_ui/view/widget/node/shell/node_notification_bell.dart';
import 'package:flutter/material.dart';
import 'package:flutter/services.dart';
import 'package:flutter_test/flutter_test.dart';
import 'package:http/http.dart' as http;
import 'package:http/testing.dart';

final _bubble = find.byType(NodeChatBubble);

Future<void> _pump(
  WidgetTester t,
  double width, {
  Widget? footer,
  double textScale = 1,
}) async {
  t.view.physicalSize = Size(width, 800);
  t.view.devicePixelRatio = 1;
  addTearDown(t.view.reset);
  final api = NodeApi(
    baseUrl: 'https://node.test',
    client: MockClient((_) async => http.Response('{}', 404)),
  )..token = 'tok';
  final session = NodeSession(api: api)
    ..roles = {NodeRole.operator, NodeRole.officer}
    ..address = '0x${'11' * 20}';
  final events = NodeEventStream(
    api: api,
    opener: (_, __) => const Stream.empty(),
    delay: (_) async {},
  );
  addTearDown(() {
    events.dispose();
    session.dispose();
  });
  await t.pumpWidget(
    MaterialApp(
      locale: const Locale('en'),
      theme: AppTheme.midnightTheme,
      localizationsDelegates: AppLocalizations.localizationsDelegates,
      supportedLocales: AppLocalizations.supportedLocales,
      builder: (context, child) => MediaQuery(
        data: MediaQuery.of(context)
            .copyWith(textScaler: TextScaler.linear(textScale)),
        child: child!,
      ),
      home: Scaffold(
        body: NodeScope(
          session: session,
          events: events,
          child: NodeShell(
            location: '/approvals/r1',
            child: ModulePage(
              footer: footer,
              child: const Column(
                children: [SizedBox(height: 1500), Text('last line')],
              ),
            ),
          ),
        ),
      ),
    ),
  );
  await t.pumpAndSettle();
}

void main() {
  for (final width in [375.0, 768.0, 1440.0]) {
    testWidgets('bubble opens the panel and comes back at $width', (t) async {
      await _pump(t, width);
      final spot = t.getRect(_bubble);
      expect(spot.right, closeTo(width, 40));
      expect(spot.bottom, closeTo(800, 40));
      expect(
        find.descendant(of: _bubble, matching: find.byType(DungeonMasterMark)),
        findsOneWidget,
      );

      await t.tap(_bubble);
      await t.pumpAndSettle();
      expect(_bubble, findsNothing);
      final panel = t.getRect(find.byType(NodeChat));
      expect(panel.right, width);

      await t.tap(find.byTooltip('Close Dungeon Master'));
      await t.pumpAndSettle();
      expect(_bubble, findsOneWidget);
      // The focus is back on the bubble: Enter opens the panel again.
      await t.sendKeyEvent(LogicalKeyboardKey.enter);
      await t.pumpAndSettle();
      expect(_bubble, findsNothing);
    });

    testWidgets('bubble never covers the page end or its footer at $width',
        (t) async {
      await _pump(t, width);
      await t.drag(find.byType(ModulePage), const Offset(0, -4000));
      await t.pumpAndSettle();
      expect(
        t.getRect(find.text('last line')).bottom,
        lessThanOrEqualTo(t.getRect(_bubble).top),
      );

      await _pump(
        t,
        width,
        footer: const SizedBox(height: 120, child: Text('Approve')),
      );
      final footer = t.getRect(find.byType(PageFloatFooter));
      expect(footer.height, 120);
      expect(t.getRect(_bubble).bottom, lessThan(footer.top));

      // Leaving the page with the footer brings the bubble back down.
      await _pump(t, width);
      expect(t.getRect(_bubble).bottom, closeTo(800, 40));
    });
  }

  testWidgets('chat and bell sit at the right end of the top bar', (t) async {
    await _pump(t, 1440);
    final chat = t.getCenter(find.byTooltip('Dungeon Master'));
    final bell = t.getCenter(find.byType(NodeNotificationBell));
    expect(chat.dx, greaterThan(1200));
    expect(bell.dx, greaterThan(chat.dx));
    // Signing out moved to the profile at the foot of the menu.
    expect(find.text('Sign out'), findsNothing);
  });

  testWidgets('closing the shell on a page with a footer is clean', (t) async {
    await _pump(t, 375, footer: const SizedBox(height: 80));
    await t.pumpWidget(const SizedBox.shrink());
    await t.pump();
    expect(t.takeException(), isNull);
  });

  testWidgets('top bar holds with large text', (t) async {
    for (final width in [375.0, 768.0, 1100.0, 1440.0]) {
      await _pump(t, width, textScale: 2);
      expect(t.takeException(), isNull, reason: '$width');
    }
  });
}
