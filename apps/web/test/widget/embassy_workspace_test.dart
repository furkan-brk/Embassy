import 'dart:convert';

import 'package:agent_tale_core/agent_tale_core.dart';
import 'package:agent_tale_embassy_ui/agent_tale_embassy_ui.dart';
import 'package:agent_tale_embassy_ui/view/widget/node/node_link_terms.dart';
import 'package:flutter/material.dart';
import 'package:flutter_test/flutter_test.dart';
import 'package:http/http.dart' as http;
import 'package:http/testing.dart';

void main() {
  test('Directory fingerprints hash bytes, not the hexadecimal string', () {
    final entry = NodeDirectoryEntry.fromJson({
      'node': {'enc_pub_key': '0x${'ab' * 32}'},
    });
    expect(
      entry.fingerprint,
      '9a2db2e23f1504cd056606553ac049c5e718e8f9ce9233876df1a7a1821af885',
    );
    expect(const NodeDirectoryEntry(node: '').fingerprint, isNull);
  });
  testWidgets(
      'Counter proposal validates quota and UTC expiry on a narrow screen',
      (t) async {
    t.view.physicalSize = const Size(375, 840);
    t.view.devicePixelRatio = 1;
    addTearDown(t.view.reset);
    final state = GlobalKey<LinkTermsEditorState>();
    final expiry = DateTime.now().toUtc().add(const Duration(days: 1));
    await t.pumpWidget(
      MaterialApp(
        theme: AppTheme.lightTheme,
        locale: const Locale('tr'),
        supportedLocales: AppLocalizations.supportedLocales,
        localizationsDelegates: AppLocalizations.localizationsDelegates,
        home: Scaffold(
          body: SingleChildScrollView(
            child: LinkTermsEditor(
              key: state,
              initial: LinkTerms(7, expiry),
              required: true,
            ),
          ),
        ),
      ),
    );
    await t.pumpAndSettle();
    expect(state.currentState!.terms!.validUntil, expiry);
    await t.enterText(find.byType(EditableText), '0');
    expect(state.currentState!.validate(), isFalse);
    await t.pump();
    await t.enterText(find.byType(EditableText), '8');
    expect(state.currentState!.validate(), isTrue);
    expect(state.currentState!.terms!.callsPerHour, 8);
    await t.pumpAndSettle();
  });
  test('Terminal accepts only exact HTTPS origins', () {
    expect(
      terminalOrigins(
        'https://a.test/,https://a.test,https://b.test:8443,http://c.test,https://user:pw@a.test,https://a.test/path,https://b.test?token=x',
      ),
      {'https://a.test', 'https://b.test:8443'},
    );
  });
  test('A conditional offer never falls back to the legacy route', () async {
    final sent = <http.Request>[];
    final api = NodeApi(
      baseUrl: 'https://a.test',
      client: MockClient((r) async {
        sent.add(r);
        return http.Response('{}', 404);
      }),
    );
    addTearDown(api.close);
    final terms = LinkTerms(60, DateTime.utc(2030));
    final response =
        await api.createLink(peer: 'B', tools: ['crm/find'], terms: terms);
    expect(response.ok, isFalse);
    expect(sent.single.url.path, '/api/v1/links-v2');
    expect(jsonDecode(sent.single.body)['terms'], terms.toJson());
    await api.decideLink(
      peer: 'B',
      decision: 'counter',
      terms: terms,
      tools: ['crm/find'],
    );
    expect(sent.last.url.path, '/api/v1/links-v2/B/decision');
    await api.createLink(peer: 'B', tools: ['crm/find']);
    expect(sent.last.url.path, '/api/v1/links');
    expect(jsonDecode(sent.last.body), isNot(contains('terms')));
  });
  for (final width in [375, 390, 768, 1024, 1440, 1920]) {
    testWidgets('Node shell, dashboard, Lore and terminal at $width',
        (t) async {
      t.view.physicalSize = Size(width.toDouble(), 900);
      t.view.devicePixelRatio = 1;
      addTearDown(t.view.reset);
      final api = NodeApi(
        baseUrl: 'https://test.example',
        client: MockClient(
          (r) async => http.Response(
            jsonEncode(
              switch (r.url.path) {
                '/api/v1/directory' => {
                    'nodes': [
                      {
                        'node': {
                          'node': '0x${"aa" * 20}',
                          'display_name': 'Firma',
                          'enc_pub_key': 'ab' * 32,
                        },
                      },
                    ],
                  },
                '/api/v1/node/overview' => {
                    'tools': 5,
                    'agreements': 7,
                    'delivered': 11,
                    'received': 12,
                    'latency_ms': {'db': 21},
                  },
                '/api/v1/health' => {
                    'status': 'ok',
                    'db': 'ok',
                    'llm': 'disabled',
                    'rpc': 'ok',
                    'peers': 'ok',
                    'chain_worker': 'ok',
                    'listener_lag': 'ok',
                  },
                '/api/v1/setup/status' => {
                    'state': 'registered',
                    'displayName': 'Merkez',
                  },
                '/api/v1/jobs/approvals/pending' => {'pending_count': 3},
                _ => <String, dynamic>{},
              },
            ),
            200,
          ),
        ),
      );
      final session = NodeSession(api: api)
        ..roles = NodeRole.values.toSet()
        ..address = '0x1234567890abcdef';
      final stream =
          NodeEventStream(api: api, opener: (_, __) => const Stream.empty());
      addTearDown(() {
        stream.dispose();
        session.dispose();
        api.close();
      });
      for (final (scale, theme, locale) in [
        (1.0, AppTheme.lightTheme, 'tr'),
        (1.3, AppTheme.midnightTheme, 'en'),
        (2.0, AppTheme.darkTheme, 'tr'),
      ]) {
        for (final (route, screen) in <(String, Widget)>[
          ('/dashboard', const NodeDashboardScreen()),
          ('/lore', const NodeLoreScreen()),
          ('/terminal', const NodeTerminalScreen()),
          ('/agreements', const NodeAgreementsScreen(initialTab: 2)),
          ('/agreements', const NodeAgreementsScreen(initialTab: 1)),
        ]) {
          await t.pumpWidget(
            MaterialApp(
              theme: theme,
              locale: Locale(locale),
              supportedLocales: AppLocalizations.supportedLocales,
              localizationsDelegates: AppLocalizations.localizationsDelegates,
              home: Scaffold(
                body: MediaQuery(
                  data: MediaQueryData(
                    size: Size(width.toDouble(), 900),
                    textScaler: TextScaler.linear(scale),
                  ),
                  child: NodeScope(
                    session: session,
                    events: stream,
                    child: NodeShell(location: route, child: screen),
                  ),
                ),
              ),
            ),
          );
          await t.pumpAndSettle();

          if (route == '/dashboard') {
            // Healthy components stay on one line until asked for.
            expect(find.text('21 ms'), findsNothing);
            final show = find.text(
              t
                  .element(find.byType(NodeDashboardScreen))
                  .l10n
                  .embassyHealthShow,
            );
            await t.ensureVisible(show);
            await t.pumpAndSettle();
            await t.tap(show);
            await t.pumpAndSettle();
            expect(find.text('21 ms'), findsOneWidget);
          }
          if (screen is NodeAgreementsScreen &&
              screen.initialTab == 1 &&
              scale == 1) {
            final label = t
                .element(find.byType(NodePartnersPanel))
                .l10n
                .embassyPeerPairThis;
            final pair = find.text(label).last;
            await t.ensureVisible(pair);
            await t.pumpAndSettle();
            await t.tap(pair);
            await t.pumpAndSettle();
            expect(find.byType(CheckboxListTile), findsOneWidget);
            expect(
              t
                  .widget<AppDialog>(find.byType(AppDialog))
                  .actions
                  .last
                  .onPressed,
              isNull,
            );
            await t.tap(find.byType(CheckboxListTile));
            await t.pumpAndSettle();
            // Fingerprint checked but no peer endpoint yet: still disabled.
            expect(
              t
                  .widget<AppDialog>(find.byType(AppDialog))
                  .actions
                  .last
                  .onPressed,
              isNull,
            );
            await t.enterText(
              find.descendant(
                of: find.byType(AppDialog),
                matching: find.byType(TextField),
              ),
              'https://peer.example:9443',
            );
            await t.pumpAndSettle();
            expect(
              t
                  .widget<AppDialog>(find.byType(AppDialog))
                  .actions
                  .last
                  .onPressed,
              isNotNull,
            );
            Navigator.of(t.element(find.byType(AppDialog))).pop();
            await t.pumpAndSettle();
          }
          if (width / scale >= AppBreakpoints.tablet) {
            expect(
              find.byWidgetPredicate(
                (w) => w is BrandMark && w.product == BrandProduct.embassyTail,
              ),
              findsOneWidget,
            );
          }
        }
      }
      await t.pumpWidget(const SizedBox());
    });
  }

  testWidgets('Terminal retry and run actions open centered web modal dialogs',
      (t) async {
    t.view.physicalSize = const Size(1440, 900);
    t.view.devicePixelRatio = 1;
    addTearDown(t.view.reset);

    final api = NodeApi(
      baseUrl: 'https://node.test',
      client: MockClient((r) async {
        return http.Response.bytes(
          utf8.encode(
            jsonEncode(
              switch (r.url.path) {
                '/api/v1/health' => {'status': 'ok'},
                '/api/v1/outbox' => {'items': []},
                '/api/v1/assignments' => {
                    'executionEnabled': true,
                    'assignments': [
                      {'id': 7, 'agent_title': 'Stok Ajanı', 'enabled': true},
                    ],
                  },
                _ => {},
              },
            ),
          ),
          200,
          headers: const {'content-type': 'application/json; charset=utf-8'},
        );
      }),
    )..token = 'tok';
    final session = NodeSession(api: api)
      ..roles = {NodeRole.operator}
      ..address = '0x1234567890abcdef';
    final stream =
        NodeEventStream(api: api, opener: (_, __) => const Stream.empty());
    addTearDown(() {
      stream.dispose();
      session.dispose();
      api.close();
    });

    await t.pumpWidget(
      MaterialApp(
        theme: AppTheme.lightTheme,
        locale: const Locale('tr'),
        supportedLocales: AppLocalizations.supportedLocales,
        localizationsDelegates: AppLocalizations.localizationsDelegates,
        home: NodeScope(
          session: session,
          events: stream,
          child: const NodeTerminalScreen(),
        ),
      ),
    );
    await t.pumpAndSettle();

    // Retry delivery -> centered NodeModalDialog (no mobile AppSheet handle)
    await t.tap(find.text('Teslimatı yeniden dene'));
    await t.pumpAndSettle();
    expect(find.byType(NodeModalDialog), findsOneWidget);
    expect(find.byType(AppSheet), findsNothing);
    expect(find.byType(AppSheetHandle), findsNothing);
    expect(
      find.text('Yeniden denenecek başarısız teslimat yok.'),
      findsOneWidget,
    );
    await t.tap(find.text('Kapat'));
    await t.pumpAndSettle();
    expect(find.byType(NodeModalDialog), findsNothing);

    // Run assignment -> centered NodeModalDialog listing active assignment
    await t.tap(find.text('Atamayı çalıştır'));
    await t.pumpAndSettle();
    expect(find.byType(NodeModalDialog), findsOneWidget);
    expect(find.byType(AppSheetHandle), findsNothing);
    expect(find.text('Stok Ajanı · #7'), findsOneWidget);
    await t.tap(find.text('Kapat'));
    await t.pumpAndSettle();
    expect(find.byType(NodeModalDialog), findsNothing);
  });
}
