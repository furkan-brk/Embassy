// Partners tab: adding a partner from the page header, agreements per partner,
// proposing to one partner and the warning before a partner is revoked.
import 'dart:convert';

import 'package:agent_tale_core/agent_tale_core.dart';
import 'package:agent_tale_embassy_ui/agent_tale_embassy_ui.dart';
import 'package:flutter/material.dart';
import 'package:flutter_test/flutter_test.dart';
import 'package:http/http.dart' as http;
import 'package:http/testing.dart';

final _acme = '0x${'aa' * 20}';
final _birlik = '0x${'bb' * 20}';
final _fresh = '0x${'cc' * 20}';

Map<String, Object?> _agreement(
  int id,
  String peer,
  String status, {
  bool suspended = false,
}) =>
    {
      'agreement_id': '0x${'$id'.padLeft(64, '0')}',
      'local_role': 'requester',
      'status': status,
      'counterparty_wallet': peer,
      'suspended': suspended,
    };

final _agreements = [
  _agreement(1, _birlik, 'active'),
  _agreement(2, _birlik, 'proposed'),
  _agreement(3, _birlik, 'fulfilled'),
  _agreement(4, _birlik, 'active', suspended: true),
];

Future<List<http.Request>> _pump(
  WidgetTester t, {
  Set<NodeRole> roles = const {NodeRole.operator, NodeRole.officer},
  Size size = const Size(1440, 1200),
  bool Function(http.Request)? fails,
}) async {
  t.view.physicalSize = size;
  t.view.devicePixelRatio = 1;
  addTearDown(t.view.reset);
  final requests = <http.Request>[];
  final api = NodeApi(
    baseUrl: 'https://node.test',
    client: MockClient((r) async {
      requests.add(r);
      if (fails?.call(r) ?? false) {
        return http.Response('{"code":"PEER_UNREACHABLE"}', 502);
      }
      final partner = r.url.queryParameters['counterparty'];
      final body = switch (r.url.path) {
        '/api/v1/peers' => {
            'peers': [
              {
                'wallet': _acme,
                'display_name': 'Acme',
                'trust_state': 'trusted',
              },
              {
                'wallet': _birlik,
                'display_name': 'Birlik',
                'trust_state': 'trusted',
              },
            ],
          },
        '/api/v1/directory' => {
            'nodes': [
              {
                'node': {
                  'node': _fresh,
                  'display_name': 'Fresh',
                  'enc_pub_key': 'ab' * 32,
                },
              },
            ],
          },
        '/api/v1/agreements' => {
            'agreements': [
              for (final a in _agreements)
                if (partner == null || a['counterparty_wallet'] == partner) a,
            ],
          },
        _ => <String, Object?>{},
      };
      return http.Response(jsonEncode(body), 200);
    }),
  )..token = 'tok';
  final session = NodeSession(api: api)
    ..roles = roles
    ..address = '0x${'11' * 20}';
  final events =
      NodeEventStream(api: api, opener: (_, __) => const Stream.empty());
  addTearDown(() {
    events.dispose();
    session.dispose();
    api.close();
  });
  await t.pumpWidget(
    MaterialApp(
      locale: const Locale('en'),
      theme: AppTheme.midnightTheme,
      localizationsDelegates: AppLocalizations.localizationsDelegates,
      supportedLocales: AppLocalizations.supportedLocales,
      home: Scaffold(
        body: NodeScope(
          session: session,
          events: events,
          child: const NodeAgreementsScreen(initialTab: 1),
        ),
      ),
    ),
  );
  await t.pumpAndSettle();
  return requests;
}

Finder _inRow(String wallet, String text) => find.descendant(
      of: find.byKey(ValueKey('peer-$wallet')),
      matching: find.text(text),
    );

DialogAction _primary(WidgetTester t) =>
    t.widget<AppDialog>(find.byType(AppDialog)).actions.last;

Future<void> _tap(WidgetTester t, Finder f) async {
  await t.ensureVisible(f);
  await t.pumpAndSettle();
  await t.tap(f);
  await t.pumpAndSettle();
}

void main() {
  for (final width in [375.0, 768.0, 1440.0]) {
    testWidgets('Add partner checks address, key and endpoint at $width',
        (t) async {
      final requests = await _pump(t, size: Size(width, 1200));
      // Nothing to fill in on the page itself.
      expect(find.byType(TextField), findsNothing);
      await _tap(t, find.text('Add partner'));
      final fields = find.descendant(
        of: find.byType(AppDialog),
        matching: find.byType(TextField),
      );
      await t.enterText(fields.last, 'https://peer.example:9443');
      await t.enterText(fields.first, '0x12');
      await t.pumpAndSettle();
      expect(
        find.text('Enter a node address: 0x and 40 characters.'),
        findsOneWidget,
      );
      expect(_primary(t).onPressed, isNull);

      await t.enterText(fields.first, _fresh);
      await t.pumpAndSettle();
      expect(find.text('Fresh'), findsWidgets);
      expect(_primary(t).onPressed, isNull);
      await _tap(t, find.byType(CheckboxListTile));
      expect(_primary(t).onPressed, isNotNull);

      // The fingerprint was compared for one address only.
      await t.enterText(fields.first, '0x12');
      await t.pumpAndSettle();
      await t.enterText(fields.first, _fresh);
      await t.pumpAndSettle();
      expect(_primary(t).onPressed, isNull);
      await _tap(t, find.byType(CheckboxListTile));
      _primary(t).onPressed!();
      await t.pumpAndSettle();
      final pair = requests.singleWhere((r) => r.method == 'POST');
      expect(pair.url.path, '/api/v1/peers/pair');
      expect(jsonDecode(pair.body), {
        'wallet': _fresh,
        'endpoint': 'https://peer.example:9443',
      });
      expect(t.takeException(), isNull);
    });
  }

  testWidgets('a failed pairing keeps what was typed', (t) async {
    await _pump(t, fails: (r) => r.method == 'POST');
    await _tap(t, find.text('Add partner'));
    final fields = find.descendant(
      of: find.byType(AppDialog),
      matching: find.byType(TextField),
    );
    await t.enterText(fields.first, '0x${'dd' * 20}');
    await t.enterText(fields.last, 'https://peer.example');
    await t.pumpAndSettle();
    _primary(t).onPressed!();
    await t.pumpAndSettle();
    await _tap(t, find.text('Add partner'));
    expect(
      t.widget<TextField>(fields.first).controller!.text,
      '0x${'dd' * 20}',
    );
    expect(
      t.widget<TextField>(fields.last).controller!.text,
      'https://peer.example',
    );
  });

  testWidgets('each role sees only its own partner actions', (t) async {
    await _pump(t, roles: const {NodeRole.officer});
    expect(find.text('Add partner'), findsNothing);
    expect(find.text('Revoke'), findsNothing);
    expect(find.text('Propose agreement'), findsNWidgets(2));

    await t.pumpWidget(const SizedBox());
    await _pump(t, roles: const {NodeRole.operator});
    expect(find.text('Add partner'), findsOneWidget);
    expect(find.text('Revoke'), findsNWidgets(2));
    expect(find.text('Propose agreement'), findsNothing);
  });

  testWidgets('a partner row lists its agreements and can clear the filter',
      (t) async {
    final requests = await _pump(t);
    expect(_inRow(_acme, 'No agreements'), findsOneWidget);
    await _tap(t, _inRow(_birlik, '4 agreements'));
    expect(requests.last.url.queryParameters, {'counterparty': _birlik});
    expect(find.text('Agreements with Birlik'), findsOneWidget);

    await _tap(t, find.text('Show all agreements'));
    expect(requests.last.url.path, '/api/v1/agreements');
    expect(requests.last.url.queryParameters, isEmpty);
    expect(find.text('Agreements with Birlik'), findsNothing);
  });

  testWidgets('a proposal starts with the partner of the row', (t) async {
    await _pump(t);
    await _tap(t, _inRow(_birlik, 'Propose agreement'));
    expect(
      t
          .widget<NodeProposeWizardContent>(
            find.byType(NodeProposeWizardContent),
          )
          .initialProvider,
      _birlik,
    );
    expect(
      t
          .widgetList<AppDropdown<String>>(find.byType(AppDropdown<String>))
          .map((d) => d.value),
      contains(_birlik),
    );
  });

  testWidgets('revoking asks first and counts the open agreements', (t) async {
    final requests = await _pump(t);
    await _tap(t, _inRow(_birlik, 'Revoke'));
    // Active and proposed; not the fulfilled or already suspended ones.
    expect(
      find.textContaining('2 open agreements will be suspended.'),
      findsOneWidget,
    );
    expect(find.textContaining('does not reopen it'), findsOneWidget);
    await _tap(t, find.text('Cancel'));
    expect(requests.where((r) => r.method == 'POST'), isEmpty);

    await _tap(t, _inRow(_birlik, 'Revoke'));
    _primary(t).onPressed!();
    await t.pumpAndSettle();
    expect(
      requests.singleWhere((r) => r.method == 'POST').url.path,
      '/api/v1/peers/$_birlik/revoke',
    );
  });

  testWidgets('an unreadable count still warns before revoking', (t) async {
    await _pump(
      t,
      fails: (r) => r.url.queryParameters.containsKey('counterparty'),
    );
    await _tap(t, _inRow(_birlik, 'Revoke'));
    expect(
      find.textContaining('Every open agreement with this partner'),
      findsOneWidget,
    );
  });
}
