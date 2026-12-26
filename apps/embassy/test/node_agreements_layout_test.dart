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
}) async {
  t.view.physicalSize = size;
  t.view.devicePixelRatio = 1;
  addTearDown(t.view.reset);
  final api = NodeApi(
    baseUrl: 'https://node.test',
    client: MockClient((req) async {
      final status = req.url.queryParameters['status'] ?? '';
      final body = req.url.path == '/api/v1/agreements'
          ? {
              'agreements': [
                for (final a in _all)
                  if (status.isEmpty || a['status'] == status) a,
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
        child: const NodeAgreementsScreen(),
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
}
