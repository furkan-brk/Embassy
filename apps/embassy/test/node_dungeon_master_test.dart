// Dungeon Master on the node: opening it from the menu, a full conversation,
// failure, the no-model state and the narrow layout.
import 'dart:async';
import 'dart:convert';

import 'package:agent_tale_core/agent_tale_core.dart';
import 'package:agent_tale_core/dungeon_master/dungeon_master_parts.dart';
import 'package:agent_tale_embassy_ui/agent_tale_embassy_ui.dart';
import 'package:agent_tale_embassy_ui/view/widget/node/dungeon_master/node_chat_bubble.dart';
import 'package:flutter/material.dart';
import 'package:flutter_test/flutter_test.dart';
import 'package:google_fonts/google_fonts.dart';
import 'package:http/http.dart' as http;
import 'package:http/testing.dart';

const _question = 'Hangi mağaza?';
const _advice = 'Pazartesi stoklarına bak.';

/// A node with one stored conversation at most, answering in a fixed order.
class _Node {
  _Node({this.model = true, this.sides = const []});
  final bool model;

  /// This node's side in each of its agreements.
  final List<String> sides;
  final requests = <(String, Map<String, dynamic>)>[];
  final messages = <Map<String, dynamic>>[];
  bool team = false;
  bool pinned = false;
  bool fail = false;
  Completer<void>? hold;

  Map<String, dynamic> get _row => {
        'id': 7,
        'title': 'Stok raporu',
        'problem': 'Stok raporu istiyorum',
        'pinned': pinned,
        'message_count': messages.length,
        'updated_at': '2026-12-23T10:00:00Z',
      };

  Map<String, dynamic> get _detail => {
        ..._row,
        'messages': messages,
        if (team)
          'suggestion': {
            'source': 'ai',
            'suggested_name': 'Stok ekibi',
            'goal': 'Haftalık rapor',
            'reasoning': 'İki rol yeter.',
            'matching_agents': [
              for (final (id, t, r) in [
                (3, 'Oracle', 'Stok analisti'),
                (4, 'Guardian', 'Denetçi'),
              ])
                {
                  'id': id,
                  'title': t,
                  'character_type': t.toLowerCase(),
                  'role': r,
                  'reason': 'Gerekli.',
                },
            ],
            'plan': [
              {'step': 1, 'title': 'Veriyi topla', 'description': ''},
            ],
          },
      };

  void _say(String role, String text, [String agent = '']) => messages.add({
        'role': role,
        'content': text,
        'agent_title': agent,
        'sent_at': '2026-12-23T10:00:00Z',
      });

  Future<http.Response> call(http.Request r) async {
    final path = r.url.path.replaceFirst('/api/v1/dungeon-master/', '');
    final body = r.body.isEmpty
        ? <String, dynamic>{}
        : jsonDecode(r.body) as Map<String, dynamic>;
    http.Response json(Object? j, [int status = 200]) => http.Response.bytes(
          utf8.encode(jsonEncode(j)),
          status,
          headers: {'content-type': 'application/json; charset=utf-8'},
        );
    if (r.url.path == '/api/v1/agreements') {
      return json({
        'agreements': [
          for (final (i, side) in sides.indexed)
            {'agreement_id': '0x0$i', 'local_role': side, 'status': 'active'},
        ],
      });
    }
    if (!r.url.path.startsWith('/api/v1/dungeon-master/')) return json({}, 404);
    requests.add(('${r.method} $path', body));
    switch ('${r.method} $path') {
      case 'GET sessions':
        return json({
          'model': model,
          'sessions': [if (messages.isNotEmpty) _row],
        });
      case 'GET projects':
        return json({'projects': <Object>[]});
      case 'GET sessions/7':
        return json(_detail);
      case 'PATCH sessions/7':
        pinned = body['pinned'] == true;
        return json({'status': 'ok'});
      case 'POST turns':
        await hold?.future;
        if (fail) {
          return json(
            {
              'code': 'LLM_BAD_ANSWER',
              'message': 'Model yanıtsız.',
            },
            503,
          );
        }
        _say('user', body['message'] as String);
        if (body['target'] == 'team') {
          _say('agent', _advice, 'Oracle');
        } else if (messages.length == 1) {
          _say('agent', _question);
          return json({
            ..._detail,
            'clarify': {
              'question': _question,
              'options': ['Hepsi', 'Biri'],
            },
          });
        } else {
          team = true;
          _say('agent', 'İki rol yeter.');
        }
        return json(_detail);
    }
    return json({}, 404);
  }
}

Future<void> _pump(
  WidgetTester t,
  _Node node, {
  double width = 1440,
  String location = '/dungeon-master',
  double textScale = 1,
}) async {
  t.view.physicalSize = Size(width, 900);
  t.view.devicePixelRatio = 1;
  addTearDown(t.view.reset);
  final api = NodeApi(
    baseUrl: 'https://node.test',
    language: 'tr',
    client: MockClient(node.call),
  )..token = 'tok';
  final session = NodeSession(api: api)
    ..address = '0x${'11' * 20}'
    ..roles = {NodeRole.auditor};
  final events = NodeEventStream(
    api: api,
    opener: (_, __) => const Stream.empty(),
    delay: (_) async {},
  );
  final router = buildNodeRouter(session);
  addTearDown(() {
    router.dispose();
    events.dispose();
    session.dispose();
  });
  await t.pumpWidget(
    NodeScope(
      session: session,
      events: events,
      child: MaterialApp.router(
        routerConfig: router,
        theme: AppTheme.midnightTheme,
        locale: const Locale('tr'),
        localizationsDelegates: AppLocalizations.localizationsDelegates,
        supportedLocales: AppLocalizations.supportedLocales,
        builder: (context, child) => MediaQuery(
          data: MediaQuery.of(context)
              .copyWith(textScaler: TextScaler.linear(textScale)),
          child: Scaffold(body: child),
        ),
      ),
    ),
  );
  router.go(location);
  await t.pumpAndSettle();
}

Finder get _field => find.descendant(
      of: find.byType(GmChatComposer),
      matching: find.byType(EditableText),
    );

Future<void> _say(WidgetTester t, String text) async {
  final field = _field.evaluate().isNotEmpty
      ? _field
      : find.descendant(
          of: find.byType(GmEmptyChatPrompt),
          matching: find.byType(EditableText),
        );
  // An error note holds a selectable (EditableText) request id above it.
  await t.enterText(field.last, text);
  await t.testTextInput.receiveAction(TextInputAction.done);
  await t.pumpAndSettle();
}

void main() {
  setUpAll(() => GoogleFonts.config.allowRuntimeFetching = false);

  test('every role opens the page', () {
    for (final role in [
      NodeRole.owner,
      NodeRole.operator,
      NodeRole.officer,
      NodeRole.auditor,
    ]) {
      expect(nodeRouteAllowed('/dungeon-master', {role}), isTrue);
    }
  });

  testWidgets('the old address opens the page', (t) async {
    await _pump(t, _Node(), location: '/guild-master');
    expect(find.byType(NodeDungeonMasterScreen), findsOneWidget);
  });

  const asks = 'Ortağımızdan haftalık stok raporu almayı planla';
  const late = 'Geciken teslimatlar için bir takip planı hazırla';
  const gives = 'Ortağımıza haftalık stok raporu sunmayı planla';
  const shares = 'Hangi verilerin paylaşılacağını belirleyecek ekip kur';
  const first = 'İlk ortağımızı seçmek için bir plan hazırla';
  for (final (sides, shown) in [
    (['requester'], {asks, late}),
    (['provider'], {gives, shares}),
    (['requester', 'provider'], {asks, gives}),
    (<String>[], {first}),
  ]) {
    testWidgets('starters for the sides $sides', (t) async {
      final node = _Node(sides: sides);
      await _pump(t, node);
      for (final text in [asks, late, gives, shares, first]) {
        expect(
          find.text(text),
          shown.contains(text) ? findsOneWidget : findsNothing,
          reason: text,
        );
      }
      expect(find.textContaining('Rakip analizi'), findsNothing);
      expect(find.textContaining('Takım dizilimlerini'), findsNothing);
      expect(
        find.textContaining('Ortaklarınızla yürüttüğünüz'),
        findsOneWidget,
      );

      // A starter only fills the box.
      await t.tap(find.text(shown.first));
      await t.pumpAndSettle();
      final box = t.widget<EditableText>(find.byType(EditableText).last);
      expect(box.controller.text, shown.first);
      expect(node.requests.where((r) => r.$1 == 'POST turns'), isEmpty);
    });
  }

  for (final (width, scale) in [(320.0, 1.0), (375.0, 1.3)]) {
    testWidgets('starters fit $width px at text scale $scale', (t) async {
      await _pump(
        t,
        _Node(sides: ['provider']),
        width: width,
        textScale: scale,
      );
      expect(find.text(shares), findsOneWidget);
      expect(t.takeException(), isNull);
    });
  }

  testWidgets('question, team, team reply and pin', (t) async {
    final node = _Node();
    await _pump(t, node);
    // The sidebar entry; the page's own composer replaces the bubble.
    expect(find.widgetWithText(ShellControl, 'Dungeon Master'), findsOneWidget);
    expect(find.byType(NodeChatBubble), findsNothing);
    expect(find.byTooltip('Dungeon Master'), findsOneWidget);

    await _say(t, 'Stok raporu istiyorum');
    expect(find.text(_question), findsOneWidget);
    await t.tap(find.text('Hepsi'));
    await t.pumpAndSettle();
    expect(node.requests.where((r) => r.$1 == 'POST turns').last.$2, {
      'message': 'Hepsi',
      'session_id': 7,
    });
    expect(find.text('Stok analisti'), findsOneWidget);
    expect(find.text('Stok ekibi'), findsWidgets);
    // Roles, not store agents.
    expect(find.text('Değiştir'), findsNothing);
    expect(find.text('Party olarak kaydet'), findsNothing);
    expect(find.text('2 rol'), findsOneWidget);

    await t.ensureVisible(find.text('Ekiple konuş'));
    await t.tap(find.text('Ekiple konuş'));
    await t.pumpAndSettle();
    await _say(t, 'Ne önerirsiniz?');
    expect(
      node.requests.where((r) => r.$1 == 'POST turns').last.$2['target'],
      'team',
    );
    expect(find.text(_advice), findsOneWidget);

    await t.tap(find.text('Çalışma').last);
    await t.pumpAndSettle();
    expect(find.text('Veriyi topla'), findsOneWidget);
    expect(t.takeException(), isNull);
  });

  testWidgets('a failed turn hands the text back', (t) async {
    final node = _Node()..fail = true;
    await _pump(t, node);
    await _say(t, 'Stok raporu istiyorum');
    expect(
      find.descendant(
        of: find.byType(SnackBar),
        matching: find.textContaining('Model yanıtsız.'),
      ),
      findsOneWidget,
    );
    expect(find.text('Stok raporu istiyorum'), findsOneWidget);
    node.fail = false;
    await _say(t, 'Stok raporu istiyorum');
    expect(find.text(_question), findsOneWidget);
    await t.pump(const Duration(seconds: 10));
    await t.pumpAndSettle();
    expect(find.textContaining('Model yanıtsız.'), findsNothing);
  });

  testWidgets('a late answer does not replace a new chat', (t) async {
    final node = _Node()..hold = Completer<void>();
    await _pump(t, node);
    await t.enterText(find.byType(EditableText).last, 'Stok raporu istiyorum');
    await t.testTextInput.receiveAction(TextInputAction.done);
    await t.pump(const Duration(seconds: 1));
    expect(find.byType(TypingDots), findsOneWidget);
    await t.tap(find.text('Yeni sohbet'));
    await t.pump(const Duration(seconds: 1));
    node.hold!.complete();
    await t.pumpAndSettle();
    expect(find.byType(GmEmptyChatPrompt), findsOneWidget);
    expect(find.text('Stok raporu'), findsOneWidget); // in the list
    await t.tap(find.text('Stok raporu'));
    await t.pumpAndSettle();
    expect(find.text(_question), findsOneWidget);
  });

  testWidgets('without a model history opens and sending is off', (t) async {
    final node = _Node(model: false)
      ..messages.add({
        'role': 'user',
        'content': 'Eski soru',
        'agent_title': '',
        'sent_at': '2026-12-23T10:00:00Z',
      });
    await _pump(t, node);
    expect(find.textContaining('yapay zekâ modeli yok'), findsOneWidget);
    await _say(t, 'Merhaba');
    expect(node.requests.where((r) => r.$1 == 'POST turns'), isEmpty);
    await t.tap(find.text('Stok raporu'));
    await t.pumpAndSettle();
    expect(find.text('Eski soru'), findsOneWidget);
    // The warning leaves; the message field keeps the reason.
    await t.pump(const Duration(seconds: 10));
    await t.pumpAndSettle();
    expect(find.textContaining('yapay zekâ modeli yok'), findsNothing);
    expect(find.text('Bu düğümde model yok'), findsOneWidget);
  });

  for (final (width, scale) in [
    (320.0, 1.0),
    (375.0, 1.0),
    (375.0, 1.3),
    (768.0, 1.0),
  ]) {
    testWidgets('fits $width px at text scale $scale', (t) async {
      final node = _Node();
      await _pump(t, node, width: width, textScale: scale);
      await _say(t, 'Stok raporu istiyorum');
      await t.tap(find.text('Hepsi'));
      await t.pumpAndSettle();
      expect(find.text('Stok analisti'), findsOneWidget);
      if (width < 600) {
        expect(find.byType(GmSessionRail), findsNothing);
        await t.tap(find.byTooltip('Sohbet geçmişi'));
        await t.pumpAndSettle();
        expect(find.byType(GmSessionRail), findsOneWidget);
        await t.tap(find.text('Yeni sohbet'));
        await t.pumpAndSettle();
        expect(find.byType(GmSessionRail), findsNothing);
        expect(find.byType(GmEmptyChatPrompt), findsOneWidget);
      }
      expect(t.takeException(), isNull);
    });
  }
}
