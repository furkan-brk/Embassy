import 'dart:async';
import 'dart:convert';

import 'package:agent_tale_core/agent_tale_core.dart';
import 'package:agent_tale_embassy_ui/agent_tale_embassy_ui.dart';
import 'package:flutter/material.dart';
import 'package:flutter/services.dart';
import 'package:flutter_test/flutter_test.dart';
import 'package:http/http.dart' as http;
import 'package:http/testing.dart';

/// Measured with the bundled fonts: the square glyphs of the test font are
/// about twice as wide and would wrap lines that fit on a real phone.
Future<void> loadBundledFonts() async {
  final manifest = jsonDecode(await rootBundle.loadString('FontManifest.json'));
  for (final family in manifest as List) {
    final loader = FontLoader(family['family'] as String);
    for (final font in family['fonts'] as List) {
      loader.addFont(rootBundle.load(font['asset'] as String));
    }
    await loader.load();
  }
}

const _nova = '0x1111111111111111111111111111111111111111';
const _self = '0x2222222222222222222222222222222222222222';

Map<String, Object?> _agreement(
  int n,
  String name, {
  String status = 'proposed',
  bool suspended = false,
}) =>
    {
      'agreement_id': '0x${'$n' * 60}15c1',
      'local_role': 'provider',
      'counterparty_wallet': _nova,
      'counterparty_name': 'NovaRetail panel',
      'requester_wallet': _nova,
      'provider_wallet': _self,
      'template_name': name,
      'template_hash': '0x${'a' * 60}a378',
      'terms_hash': '0x${'b' * 60}5f00',
      'valid_until':
          DateTime.utc(2027, 1, 24, 23, 59, 59).millisecondsSinceEpoch,
      'max_runs': 8,
      'runs_confirmed': status == 'active' ? 1 : 0,
      'status': status,
      'chain_status': status,
      'suspended': suspended,
      'propose_tx': '0x${'c' * 60}d4b3',
      if (status == 'active') 'decision_tx': '0x${'d' * 60}2492',
      'conditions': {
        'localLlmOnly': true,
        'humanApproval': true,
        'noPii': true,
      },
    };

final _all = [
  _agreement(1, 'Haftalık stok yenileme raporu', status: 'active'),
  _agreement(2, 'Mağaza stok özeti'),
  _agreement(3, 'Sevkiyat durum raporu', suspended: true),
];

Future<void> pumpAgreements(
  WidgetTester t, {
  required Size size,
  AppColors palette = AppColors.light,
  double textScale = 1,
  List<Map<String, Object?>>? agreements,
  Future<void> Function(String status)? gate,
  String partner = '',
}) async {
  t.view.physicalSize = size;
  t.view.devicePixelRatio = 1;
  addTearDown(t.view.reset);
  final api = NodeApi(
    baseUrl: 'https://node.test',
    client: MockClient((req) async {
      final status = req.url.queryParameters['status'] ?? '';
      final wallet = req.url.queryParameters['counterparty'] ?? '';
      if (req.url.path == '/api/v1/agreements') await gate?.call(status);
      final body = req.url.path == '/api/v1/agreements'
          ? {
              'agreements': [
                for (final a in agreements ?? _all)
                  if ((status.isEmpty || a['status'] == status) &&
                      (wallet.isEmpty || a['counterparty_wallet'] == wallet))
                    a,
              ],
            }
          : <String, Object?>{};
      return http.Response.bytes(
        utf8.encode(jsonEncode(body)),
        200,
        headers: {'content-type': 'application/json; charset=utf-8'},
      );
    }),
  )..token = 'tok';
  final session = NodeSession(api: api)
    ..roles = {NodeRole.officer}
    ..address = '0x9999999999999999999999999999999999999999'
    ..nodeAddress = _self;
  final events = NodeEventStream(
    api: api,
    opener: (_, __) => const Stream.empty(),
  );
  addTearDown(events.dispose);
  addTearDown(session.dispose);
  await t.pumpWidget(
    MaterialApp(
      debugShowCheckedModeBanner: false,
      locale: const Locale('tr'),
      theme: NodeDesign.themeFor(palette),
      localizationsDelegates: AppLocalizations.localizationsDelegates,
      supportedLocales: AppLocalizations.supportedLocales,
      builder: (context, child) => MediaQuery(
        data: MediaQuery.of(context)
            .copyWith(textScaler: TextScaler.linear(textScale)),
        child: NodeDesign(child: child!),
      ),
      home: NodeScope(
        session: session,
        events: events,
        child: NodeAgreementsScreen(initialPartner: partner),
      ),
    ),
  );
  await t.pumpAndSettle();
}

void main() {
  setUpAll(loadBundledFonts);

  testWidgets('a phone keeps the status filter on the count line', (t) async {
    await pumpAgreements(t, size: const Size(375, 1500));
    expect(
      t.getCenter(find.text('Durum').first).dy,
      closeTo(t.getCenter(find.text('3 anlaşma')).dy, 2),
    );
    expect(t.takeException(), isNull);
  });

  testWidgets('large text drops the filter below without overflow', (t) async {
    await pumpAgreements(t, size: const Size(375, 2400), textScale: 1.6);
    expect(
      t.getTopLeft(find.byType(AppDropdown<String>)).dy,
      greaterThan(t.getBottomLeft(find.text('3 anlaşma')).dy),
    );
    expect(t.takeException(), isNull);
  });

  group('on a desktop the columns stay put', () {
    const desktop = Size(1440, 900);
    final table = find.byType(NodeAgreementTable);
    final filter = find.byType(AppDropdown<String>);
    final placeholder = find.byType(NodeAgreementInspectorPlaceholder);

    Future<void> choose(WidgetTester t, String label) async {
      await t.tap(filter);
      await t.pumpAndSettle();
      await t.tap(find.text(label).last);
    }

    void expectColumnHeader() {
      for (final label in ['Rapor', 'Kullanım', 'Bitiş']) {
        expect(
          find.descendant(of: table, matching: find.text(label)),
          findsOneWidget,
        );
      }
    }

    testWidgets('while a filter loads and when it matches nothing', (t) async {
      final answer = Completer<void>();
      await pumpAgreements(
        t,
        size: desktop,
        gate: (status) => status == 'rejected' ? answer.future : Future.value(),
      );
      final width = t.getSize(table).width;
      final filterAt = t.getRect(filter);
      final detail = t.getRect(find.byType(NodeAgreementInspectorCard));
      expect(detail.width, kNodeAgreementCardWidth);
      expect(placeholder, findsNothing);

      void expectSameColumns() {
        expect(t.getSize(table).width, width);
        expect(t.getRect(filter), filterAt);
        expect(t.getTopLeft(placeholder), detail.topLeft);
        expect(t.getSize(placeholder).width, detail.width);
        expectColumnHeader();
      }

      await choose(t, 'Reddedildi');
      await t.pump();
      await t.pump(const Duration(milliseconds: 400));
      expectSameColumns();
      expect(find.text('Seçili anlaşma yok'), findsNothing);

      answer.complete();
      await t.pumpAndSettle();
      expect(find.text('Bu durumda anlaşma yok'), findsOneWidget);
      expect(find.text('Seçili anlaşma yok'), findsOneWidget);
      expectSameColumns();

      await t.tap(find.text('Tümünü göster'));
      await t.pumpAndSettle();
      expect(t.getSize(table).width, width);
      expect(placeholder, findsNothing);
      expect(t.takeException(), isNull);
    });

    testWidgets('when the partner filter matches nothing', (t) async {
      await pumpAgreements(t, size: desktop, partner: _self);
      expect(placeholder, findsOneWidget);
      expectColumnHeader();
      expect(t.takeException(), isNull);
    });

    testWidgets('but a node without agreements uses the whole width',
        (t) async {
      await pumpAgreements(t, size: desktop, agreements: const []);
      expect(placeholder, findsNothing);
      expect(find.text('Henüz anlaşma yok.'), findsOneWidget);
    });
  });

  for (final (scale, height) in [(1.0, 1500.0), (1.6, 2400.0)]) {
    testWidgets('a phone shows no empty detail card at x$scale', (t) async {
      await pumpAgreements(
        t,
        size: Size(375, height),
        textScale: scale,
        agreements: [_agreement(1, 'Mağaza stok özeti')],
      );
      await t.tap(find.byType(AppDropdown<String>));
      await t.pumpAndSettle();
      await t.tap(find.text('Reddedildi').last);
      await t.pumpAndSettle();
      expect(find.text('Bu durumda anlaşma yok'), findsOneWidget);
      expect(find.byType(NodeAgreementInspectorPlaceholder), findsNothing);
      expect(t.takeException(), isNull);
    });
  }
}
