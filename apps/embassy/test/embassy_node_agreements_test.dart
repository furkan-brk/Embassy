// Node agreements (F-UI-07..11): hashes checked on this device agree with
// the Go node, the propose review checks, and the signed Officer decision.
import 'dart:async';
import 'dart:convert';

import 'package:agent_tale_core/agent_tale_core.dart';
import 'package:agent_tale_embassy_ui/agent_tale_embassy_ui.dart';
import 'package:flutter/gestures.dart';
import 'package:flutter/material.dart';
import 'package:flutter/services.dart';
import 'package:flutter_test/flutter_test.dart';
import 'package:http/http.dart' as http;
import 'package:http/testing.dart';

// Produced by services/shared (canon.TermsHash, embassyfed.HashTemplate)
// and marshalled exactly as the node sends them.
const _termsJson =
    '{"agreementId":"0xab00000000000000000000000000000000000000000000000000000000000001","requesterNode":"0x1111111111111111111111111111111111111111","providerNode":"0x2222222222222222222222222222222222222222","templateHash":"0x35178276f234c68dd4a045a9595a931562969bc80cad206d3637b421da80ba68","validFrom":1795000000,"validUntil":1797592000,"maxRuns":10,"schedule":"0 6 * * *","conditions":{"cloudLlm":false,"forbiddenFields":["tckn","phone"],"humanApproval":true,"localLlmOnly":true,"maxBytes":4096,"minGroupSize":5,"noPii":true,"requiredTools":["get_stock"]},"version":1}';
const _termsHash =
    '0x1e65c2fc32f9e906ef0ef64fd1280c9ff8ee215f455465b05739f3a681613755';
const _tplJson =
    '{"templateId":"stock","version":2,"name":"Stock","purpose":"Daily stock","format":"json","schema":{"\$schema":"https://json-schema.org/draft/2020-12/schema","type":"object","required":["sku"],"properties":{"sku":{"type":"string"},"qty":{"type":"integer","minimum":0}}},"maxBytes":4096,"templateHash":"4e6c82865307f639fa83d3ca7f353cfb1a05ba4d64a7b2b195fd4cca99d5d502","createdAt":1795000000000}';
const _tplCsvJson =
    '{"templateId":"sales","version":1,"name":"Sales","format":"csv","csv":{"columns":[{"name":"day","type":"date","required":true},{"name":"total","type":"decimal","required":false}],"delimiter":";","max_rows":0},"maxBytes":2048,"templateHash":"55b17ae4c0140f42e60e52361422374c1bef7933f2793cdfab93106f5d313048","createdAt":1795000000000}';

const _domain = {
  'name': 'EmbassyAgreements',
  'version': '1',
  'chainId': 10143,
  'verifyingContract': '0x2222222222222222222222222222222222222222',
};

/// A node-shaped typed_data whose digest is computed the way the node does.
Map<String, dynamic> typedData(
  String primary,
  List<List<String>> fields,
  Map<String, Object> message,
) {
  final raw = <String, dynamic>{
    'primaryType': primary,
    'domain': _domain,
    'types': {
      primary: [
        for (final f in fields) {'name': f[0], 'type': f[1]},
      ],
    },
    'message': message,
  };
  raw['digest'] = NodeTypedData.fromJson(raw)!.localDigest();
  return raw;
}

const _proposeFields = [
  ['agreementId', 'bytes32'],
  ['requester', 'address'],
  ['provider', 'address'],
  ['templateHash', 'bytes32'],
  ['termsHash', 'bytes32'],
  ['validUntil', 'uint64'],
  ['maxRuns', 'uint32'],
  ['deadline', 'uint256'],
];

Map<String, Object> proposeMessage({String maxRuns = '10'}) => {
      'agreementId':
          '0xab00000000000000000000000000000000000000000000000000000000000001',
      'requester': '0x1111111111111111111111111111111111111111',
      'provider': '0x2222222222222222222222222222222222222222',
      'templateHash':
          '0x35178276f234c68dd4a045a9595a931562969bc80cad206d3637b421da80ba68',
      'termsHash': _termsHash,
      'validUntil': '1797592000',
      'maxRuns': maxRuns,
      'deadline': '1798761600',
    };

NodeDraftRequest draftRequest() => const NodeDraftRequest(
      provider: '0x2222222222222222222222222222222222222222',
      templateHash:
          '0x35178276f234c68dd4a045a9595a931562969bc80cad206d3637b421da80ba68',
      validUntil: 1797592000,
      maxRuns: 10,
      schedule: '0 6 * * *',
      conditions: NodeConditions(),
    );

NodeDraft draftFrom(Map<String, dynamic> td) => NodeDraft.fromJson({
      'agreement_id':
          '0xab00000000000000000000000000000000000000000000000000000000000001',
      'terms': jsonDecode(_termsJson),
      'terms_hash': _termsHash,
      'deadline': 1798761600,
      'digest': td['digest'],
      'typed_data': td,
    });

class _Wallet implements NodeWallet {
  _Wallet([this.answer]);

  /// Replaces the immediate signature, e.g. to refuse or to keep waiting.
  final Future<String?> Function()? answer;
  String? signed;
  @override
  Future<String?> connect() async =>
      '0x9999999999999999999999999999999999999999';
  @override
  Future<String?> personalSign(String m) async => null;
  @override
  Future<String?> signTypedData(String json, {String? signer}) async {
    signed = json;
    return answer == null ? '0xofficersig' : answer!();
  }

  @override
  Future<int?> chainId() async => kMonadTestnetChainId;
  @override
  Future<void> switchToMonad() async {}
}

const _agreementId =
    '0xab00000000000000000000000000000000000000000000000000000000000001';

Map<String, Object?> agreementJson({String status = 'proposed'}) => {
      'agreement_id': _agreementId,
      'local_role': 'provider',
      'counterparty_wallet': '0x1111111111111111111111111111111111111111',
      'requester_wallet': '0x1111111111111111111111111111111111111111',
      'provider_wallet': '0x2222222222222222222222222222222222222222',
      'template_hash':
          '0x35178276f234c68dd4a045a9595a931562969bc80cad206d3637b421da80ba68',
      'terms': jsonDecode(_termsJson),
      'terms_hash': _termsHash,
      'valid_from': 1795000000000,
      'valid_until': 1797592000000,
      'max_runs': 10,
      'status': status,
      'chain_status': status,
      'conditions': {'noPii': true, 'maxBytes': 4096},
      'feasibility': ['missing tool get_stock'],
    };

/// The pressed button spins behind the sheet; pump frames, not settle.
Future<void> frames(WidgetTester t) async {
  for (var i = 0; i < 10; i++) {
    await t.pump(const Duration(milliseconds: 100));
  }
}

/// Border and side padding of an open [NodeExpandableSection].

void main() {
  group('hashes match the Go node', () {
    test('terms hash', () {
      expect(embassyCanonHash(jsonDecode(_termsJson)), _termsHash);
      final a = NodeAgreement.fromJson(agreementJson());
      expect(a.termsVerified, isTrue);
      final tampered = Map<String, Object?>.of(agreementJson())
        ..['terms'] = (jsonDecode(_termsJson) as Map)
        ..['terms'];
      (tampered['terms']! as Map)['maxRuns'] = 11;
      expect(NodeAgreement.fromJson(tampered).termsVerified, isFalse);
    });

    test('template hash (json schema and csv)', () {
      for (final raw in [_tplJson, _tplCsvJson]) {
        final t =
            NodeTemplate.fromJson(jsonDecode(raw) as Map<String, dynamic>);
        expect(t.hashVerified, isTrue, reason: t.templateId);
        expect(t.templateHash, startsWith('0x'));
      }
      final bad = jsonDecode(_tplJson) as Map<String, dynamic>;
      bad['maxBytes'] = 1;
      expect(NodeTemplate.fromJson(bad).hashVerified, isFalse);
    });
  });

  group('propose review checks', () {
    test('all pass for a faithful draft', () {
      final d = draftFrom(
        typedData('ProposeAgreement', _proposeFields, proposeMessage()),
      );
      final checks = checkDraft(d, draftRequest());
      expect(checks.where((c) => !c.ok).map((c) => c.key), isEmpty);
      expect(checks, hasLength(7));
    });

    test('a message with another run limit fails max_runs', () {
      final d = draftFrom(
        typedData(
          'ProposeAgreement',
          _proposeFields,
          proposeMessage(maxRuns: '99'),
        ),
      );
      final failed =
          checkDraft(d, draftRequest()).where((c) => !c.ok).map((c) => c.key);
      expect(failed, ['max_runs']);
    });

    test('a node digest that is not the message fails digest', () {
      final td =
          typedData('ProposeAgreement', _proposeFields, proposeMessage());
      td['digest'] = '0x${'00' * 32}';
      final d = draftFrom(td);
      expect(
        checkDraft(d, draftRequest()).where((c) => !c.ok).map((c) => c.key),
        contains('digest'),
      );
    });

    test('draft request body', () {
      final j = draftRequest().toJson();
      expect(j['provider'], '0x2222222222222222222222222222222222222222');
      expect(j['valid_until'], 1797592000);
      expect((j['conditions'] as Map)['noPii'], isTrue);
      expect((j['conditions'] as Map).containsKey('forbiddenFields'), isFalse);
    });

    test('agreement action availability by side and state', () {
      final p = NodeAgreement.fromJson(agreementJson());
      expect([p.canAccept, p.canReject, p.canWithdraw], [true, true, false]);
      final active = NodeAgreement.fromJson(agreementJson(status: 'active'));
      expect([active.canAccept, active.canRequestCancel], [false, true]);
      final held =
          NodeAgreement.fromJson({...agreementJson(), 'suspended': true});
      expect([held.canAccept, held.canReject], [false, true]);
    });

    test('directory entries read the nested node record', () {
      final d = NodeDirectory.fromJson({
        'nodes': [
          {
            'node': {
              'node': '0xAAAA000000000000000000000000000000000000',
              'display_name': 'Acme',
              'frozen': false,
            },
            'paired': true,
            'trust_state': 'trusted',
            'key_version': 2,
          },
        ],
        'stale': true,
        'age_seconds': 90,
      });
      expect(d.nodes.single.label, 'Acme');
      expect(d.nodes.single.node, '0xaaaa000000000000000000000000000000000000');
      expect(d.nodes.single.trust, PeerTrust.trusted);
      expect(d.stale, isTrue);
    });

    test('csv column lines', () {
      expect(parseCsvColumns('day:date*\ntotal: decimal\n\nnote'), [
        {'name': 'day', 'type': 'date', 'required': true},
        {'name': 'total', 'type': 'decimal', 'required': false},
        {'name': 'note', 'type': 'string', 'required': false},
      ]);
      expect(
        formatCsvColumns(jsonDecode(_tplCsvJson)['csv']),
        'day:date*\ntotal:decimal',
      );
    });
  });

  group('officer decision', () {
    testWidgets('accept: challenge → reviewed signature → decided', (t) async {
      t.view.physicalSize = const Size(1400, 3000);
      t.view.devicePixelRatio = 1;
      addTearDown(t.view.reset);
      final requests = <http.Request>[];
      var decided = false;
      final client = MockClient((req) async {
        requests.add(req);
        http.Response j(Object o) => http.Response(jsonEncode(o), 200);
        if (req.method == 'GET') {
          return j(agreementJson(status: decided ? 'active' : 'proposed'));
        }
        final body = jsonDecode(req.body) as Map;
        expect(req.url.path, '/api/v1/agreements/$_agreementId/decision');
        if (body['officer_sig'] == null) {
          final td = typedData(
            'AgreementDecision',
            const [
              ['agreementId', 'bytes32'],
              ['termsHash', 'bytes32'],
              ['decision', 'uint8'],
              ['deadline', 'uint256'],
            ],
            {
              'agreementId': _agreementId,
              'termsHash': _termsHash,
              'decision': '1',
              'deadline': '1798761600',
            },
          );
          return j({
            'status': 'signature_required',
            'deadline': 1798761600,
            'digest': td['digest'],
            'typed_data': td,
          });
        }
        decided = true;
        return j(agreementJson(status: 'active'));
      });
      final api = NodeApi(baseUrl: 'https://node.test', client: client)
        ..token = 'tok';
      final wallet = _Wallet();
      final session = NodeSession(api: api, wallet: wallet)
        ..roles = {NodeRole.officer}
        ..address = '0x9999999999999999999999999999999999999999';
      final events = NodeEventStream(
        api: api,
        opener: (_, __) => const Stream.empty(),
      );
      await t.pumpWidget(
        MaterialApp(
          localizationsDelegates: AppLocalizations.localizationsDelegates,
          supportedLocales: AppLocalizations.supportedLocales,
          home: Scaffold(
            body: NodeScope(
              session: session,
              events: events,
              child: const NodeAgreementDetailScreen(id: _agreementId),
            ),
          ),
        ),
      );
      await t.pumpAndSettle();
      expect(
        find.text('The terms match their hash (checked on this device).'),
        findsOneWidget,
      );
      expect(find.text('missing tool get_stock'), findsOneWidget);

      await t.tap(find.text('Accept'));
      await frames(t);
      expect(find.text('Digest matches the node'), findsOneWidget);
      await t.tap(find.text('Sign with wallet'));
      await frames(t);

      final posts = requests.where((r) => r.method == 'POST').toList();
      expect(posts, hasLength(2));
      final second = jsonDecode(posts[1].body) as Map;
      expect(second['officer_sig'], '0xofficersig');
      expect(second['deadline'], 1798761600);
      expect(second['decision'], 'accept');
      expect(jsonDecode(wallet.signed!)['primaryType'], 'AgreementDecision');
      expect(find.text('Decision recorded.'), findsOneWidget);
    });

    testWidgets('a challenge for other terms is refused before signing',
        (t) async {
      t.view.physicalSize = const Size(1400, 3000);
      t.view.devicePixelRatio = 1;
      addTearDown(t.view.reset);
      final client = MockClient((req) async {
        http.Response j(Object o) => http.Response(jsonEncode(o), 200);
        if (req.method == 'GET') return j(agreementJson());
        return j({
          'status': 'signature_required',
          'deadline': 1798761600,
          'typed_data': typedData(
            'AgreementDecision',
            const [
              ['agreementId', 'bytes32'],
              ['termsHash', 'bytes32'],
              ['decision', 'uint8'],
              ['deadline', 'uint256'],
            ],
            {
              'agreementId': _agreementId,
              'termsHash': '0x${'11' * 32}',
              'decision': '1',
              'deadline': '1798761600',
            },
          ),
        });
      });
      final api = NodeApi(baseUrl: 'https://node.test', client: client)
        ..token = 'tok';
      final wallet = _Wallet();
      final session = NodeSession(api: api, wallet: wallet)
        ..roles = {NodeRole.officer};
      final events = NodeEventStream(
        api: api,
        opener: (_, __) => const Stream.empty(),
      );
      await t.pumpWidget(
        MaterialApp(
          localizationsDelegates: AppLocalizations.localizationsDelegates,
          supportedLocales: AppLocalizations.supportedLocales,
          home: Scaffold(
            body: NodeScope(
              session: session,
              events: events,
              child: const NodeAgreementDetailScreen(id: _agreementId),
            ),
          ),
        ),
      );
      await t.pumpAndSettle();
      await t.tap(find.text('Accept'));
      await frames(t);
      expect(find.text('Sign with wallet'), findsNothing);
      expect(wallet.signed, isNull);
    });
  });

  testWidgets(
      'agreements status dropdown stays compact and themed inside NodeDesign',
      (t) async {
    t.view.physicalSize = const Size(1440, 900);
    t.view.devicePixelRatio = 1;
    addTearDown(t.view.reset);

    final queries = <String>[];
    final client = MockClient((req) async {
      queries.add(req.url.queryParameters['status'] ?? '');
      return http.Response(jsonEncode({'items': []}), 200);
    });
    final api = NodeApi(baseUrl: 'https://node.test', client: client)
      ..token = 'tok';
    final session = NodeSession(api: api, wallet: _Wallet())
      ..roles = {NodeRole.operator};
    final events = NodeEventStream(
      api: api,
      opener: (_, __) => const Stream.empty(),
    );
    addTearDown(events.dispose);
    addTearDown(session.dispose);

    await t.pumpWidget(
      MaterialApp(
        locale: const Locale('tr'),
        theme: AppTheme.lightTheme,
        localizationsDelegates: AppLocalizations.localizationsDelegates,
        supportedLocales: AppLocalizations.supportedLocales,
        home: NodeDesign(
          child: NodeScope(
            session: session,
            events: events,
            child: const NodeAgreementsScreen(),
          ),
        ),
      ),
    );
    await t.pumpAndSettle();

    final dropdownFinder = find.byType(AppDropdown<String>);
    expect(dropdownFinder, findsOneWidget);
    // Empty list under the filter stays quiet without a decorative star mark.
    expect(find.byType(StateMark), findsNothing);
    // Must stay compact (<= 240px) rather than stretching across the 1440px viewport.
    expect(t.getSize(dropdownFinder).width, lessThanOrEqualTo(240));

    await t.tap(dropdownFinder);
    await t.pumpAndSettle();

    // The themed menu panel matches the compact trigger width.
    final optionFinder = find.text('Etkin').last;
    expect(optionFinder, findsOneWidget);
    final menuItemBox = find.ancestor(
      of: optionFinder,
      matching: find.byType(MenuItemButton),
    );
    expect(t.getSize(menuItemBox).width, lessThanOrEqualTo(240));

    await t.tap(optionFinder);
    await t.pumpAndSettle();
    expect(queries.last, 'active');

    // Nothing in the chosen state: the list says so and offers all of them.
    expect(find.text('Bu durumda anlaşma yok'), findsOneWidget);
    await t.tap(find.text('Tümünü göster'));
    await t.pumpAndSettle();
    expect(queries.last, '');
    expect(find.text('Bu durumda anlaşma yok'), findsNothing);
    expect(find.text('Henüz anlaşma yok.'), findsOneWidget);
  });

  test('decision paths', () async {
    final paths = <String>[];
    final api = NodeApi(
      baseUrl: 'https://node.test',
      client: MockClient((req) async {
        paths.add(req.url.path);
        return http.Response(jsonEncode(agreementJson()), 200);
      }),
    );
    for (final d in [
      'accept',
      'withdraw',
      'request_cancellation',
      'change_request',
    ]) {
      await api.decideAgreement('0xab', d, officerSig: '0xs', deadline: 1);
    }
    expect(paths, [
      '/api/v1/agreements/0xab/decision',
      '/api/v1/agreements/0xab/withdraw',
      '/api/v1/agreements/0xab/cancel-request',
      '/api/v1/agreements/0xab/change-request',
    ]);
  });

  group('E07 Fig 20 / Fig 21 / Review incoming helpers', () {
    test('fulfilled effectiveStatus and TERMS_MISMATCH decision lock', () {
      final fulfilled = NodeAgreement.fromJson({
        ...agreementJson(status: 'active'),
        'max_runs': 4,
        'runs_confirmed': 4,
      });
      expect(fulfilled.effectiveStatus, 'fulfilled');
      expect(fulfilled.isFulfilled, isTrue);
      expect(fulfilled.canRequestCancel, isFalse);

      final mismatched = NodeAgreement.fromJson({
        ...agreementJson(),
        'terms_mismatch': 'max_runs differs on chain',
      });
      expect(mismatched.hasTermsMismatch, isTrue);
      expect(
        [
          mismatched.canAccept,
          mismatched.canReject,
          mismatched.canChangeRequest,
        ],
        [false, false, false],
      );

      final tampered = Map<String, Object?>.of(agreementJson())
        ..['terms'] = (jsonDecode(_termsJson) as Map<String, dynamic>)
        ..['terms'];
      (tampered['terms']! as Map)['maxRuns'] = 99;
      final tamperedAgr = NodeAgreement.fromJson(tampered);
      expect(tamperedAgr.hasTermsMismatch, isTrue);
      expect(
        [
          tamperedAgr.canAccept,
          tamperedAgr.canReject,
          tamperedAgr.canChangeRequest,
        ],
        [false, false, false],
      );
    });

    test('explorer URL, and ISO date parser', () {
      expect(
        monadExplorerTxUrl('0x5e3c7c42'),
        '$kMonadExplorerBaseUrl/tx/0x5e3c7c42',
      );
      expect(monadExplorerTxUrl('   '), isEmpty);

      expect(parseNodeIsoDateEndOfDayUtc('2027-01-31'), isNotNull);
      expect(parseNodeIsoDateEndOfDayUtc('2027-02-30'), isNull);
      expect(parseNodeIsoDateEndOfDayUtc('not-a-date'), isNull);

      // The end of the chosen day in UTC reads back as that day, whatever the
      // viewer's timezone.
      final end = DateTime.fromMillisecondsSinceEpoch(
        parseNodeIsoDateEndOfDayUtc('2027-01-24')! * 1000,
      );
      expect(nodeValidUntilDay(end), DateTime(2027, 1, 24));
      expect(formatNodeIsoDate(nodeValidUntilDay(end)), '2027-01-24');
      expect(nodeValidUntilDay(null), isNull);
    });
  });

  group('E07 Fig 20 / Fig 21 / Incoming Review widget flows', () {
    final tplMap = jsonDecode(_tplJson) as Map<String, dynamic>;
    final tplHash = '0x${tplMap['templateHash']}';

    MockClient buildRichClient({
      List<http.Request>? recorded,
      bool mismatchIncoming = false,
      bool refuseSigned = false,
    }) {
      return MockClient((req) async {
        recorded?.add(req);
        http.Response j(Object o) => http.Response(jsonEncode(o), 200);
        if (req.url.path == '/api/v1/agreements' && req.method == 'GET') {
          return j({
            'agreements': [
              {
                'agreement_id': 'ag-0007',
                'local_role': 'requester',
                'status': 'active',
                'chain_status': 'active',
                'counterparty_wallet':
                    '0x2222222222222222222222222222222222222222',
                'requester_wallet':
                    '0x1111111111111111111111111111111111111111',
                'provider_wallet': '0x2222222222222222222222222222222222222222',
                'template_hash': tplHash,
                'terms_hash': _termsHash,
                'valid_from': 1795000000000,
                'valid_until': 1801439999000,
                'max_runs': 8,
                'runs_confirmed': 3,
                'schedule': 'Mondays 06:00 UTC',
                'propose_tx':
                    '0x7c1a000000000000000000000000000000000000000000000000000000000904',
                'decision_tx':
                    '0x5e3c000000000000000000000000000000000000000000000000000000007c42',
                'conditions': {
                  'localLlmOnly': true,
                  'humanApproval': true,
                  'noPii': true,
                  'maxBytes': 4096,
                },
              },
              {
                ...agreementJson(),
                'agreement_id': 'ag-0009',
                'template_hash': tplHash,
                'propose_tx':
                    '0x7c1a000000000000000000000000000000000000000000000000000000000904',
                if (mismatchIncoming)
                  'terms_mismatch': 'TERMS_MISMATCH on chain',
              },
            ],
          });
        }
        if (req.url.path == '/api/v1/peers') {
          return j({
            'peers': [
              {
                'wallet': '0x2222222222222222222222222222222222222222',
                'display_name': 'Kuzey Logistics',
                'endpoint': 'https://node-b.example',
                'trust_state': 'trusted',
              },
              {
                'wallet': '0x1111111111111111111111111111111111111111',
                'display_name': 'NovaRetail Inc.',
                'endpoint': 'https://node-a.example',
                'trust_state': 'trusted',
              },
            ],
          });
        }
        if (req.url.path == '/api/v1/directory') {
          return j({
            'nodes': [
              {
                'node': {
                  'node': '0x1111111111111111111111111111111111111111',
                  'display_name': 'NovaRetail Inc.',
                },
                'self': true,
              },
            ],
          });
        }
        if (req.url.path == '/api/v1/templates') {
          return j({
            'templates': [tplMap],
          });
        }
        if (req.url.path == '/api/v1/inbound') {
          return j({
            'reports': [
              {
                'reportId': 'r-0031',
                'agreementId': 'ag-0007',
                'status': 'verified',
                'format': 'json',
                'summary': 'Week 40 · 48 SKUs',
                'receivedAt': 1791158400000,
              },
              {
                'reportId': 'r-0029',
                'agreementId': 'ag-0007',
                'status': 'disputed',
                'format': 'json',
                'summary': 'Hash mismatch on receipt',
                'receivedAt': 1789948800000,
              },
            ],
          });
        }
        if (req.url.path == '/api/v1/agreements/drafts' &&
            req.method == 'POST') {
          final body = jsonDecode(req.body) as Map<String, dynamic>;
          final draftTerms = <String, dynamic>{
            'agreementId': _agreementId,
            'requesterNode': '0x1111111111111111111111111111111111111111',
            'providerNode': body['provider'],
            'templateHash': body['template_hash'],
            'validFrom': 0,
            'validUntil': body['valid_until'],
            'maxRuns': body['max_runs'],
            'schedule': body['schedule'],
            'conditions': body['conditions'],
            'version': 1,
          };
          final tHash = embassyCanonHash(draftTerms);
          final td = typedData('ProposeAgreement', _proposeFields, {
            'agreementId': _agreementId,
            'requester': '0x1111111111111111111111111111111111111111',
            'provider': '${body['provider']}',
            'templateHash': '${body['template_hash']}',
            'termsHash': tHash,
            'validUntil': '${body['valid_until']}',
            'maxRuns': '${body['max_runs']}',
            'deadline': '1798761600',
          });
          return j({
            'agreement_id': _agreementId,
            'terms': draftTerms,
            'terms_hash': tHash,
            'deadline': 1798761600,
            'digest': td['digest'],
            'typed_data': td,
          });
        }
        if (req.url.path == '/api/v1/agreements' && req.method == 'POST') {
          return j({
            ...agreementJson(),
            'agreement_id': _agreementId,
            'local_role': 'requester',
          });
        }
        if (req.url.path.endsWith('/decision') ||
            req.url.path.endsWith('/change-request')) {
          final body = jsonDecode(req.body) as Map<String, dynamic>;
          if (body['officer_sig'] == null) {
            final td = typedData(
              'AgreementDecision',
              const [
                ['agreementId', 'bytes32'],
                ['termsHash', 'bytes32'],
                ['decision', 'uint8'],
                ['deadline', 'uint256'],
              ],
              {
                'agreementId': _agreementId,
                'termsHash': _termsHash,
                'decision': '1',
                'deadline': '1798761600',
              },
            );
            return j({
              'status': 'signature_required',
              'deadline': 1798761600,
              'digest': td['digest'],
              'typed_data': td,
            });
          }
          if (refuseSigned) {
            return http.Response(
              jsonEncode({
                'error': {'code': 'AGREEMENT_STATE', 'message': 'changed'},
              }),
              409,
            );
          }
          return j({
            ...agreementJson(status: 'active'),
            'agreement_id': _agreementId,
          });
        }
        return j({});
      });
    }

    testWidgets(
      'the list puts open decisions first and keeps ids and hashes closed',
      (t) async {
        for (final size in const [
          Size(1440, 960),
          Size(768, 1024),
          Size(360, 800),
        ]) {
          t.view.physicalSize = size;
          t.view.devicePixelRatio = 1;
          addTearDown(t.view.reset);

          final api = NodeApi(
            baseUrl: 'https://node.test',
            client: buildRichClient(),
          )..token = 'tok';
          final session = NodeSession(api: api, wallet: _Wallet())
            ..roles = {NodeRole.officer}
            ..address = '0x9999999999999999999999999999999999999999'
            ..nodeAddress = '0x1111111111111111111111111111111111111111';
          final events = NodeEventStream(
            api: api,
            opener: (_, __) => const Stream.empty(),
          );
          addTearDown(events.dispose);
          addTearDown(session.dispose);

          await t.pumpWidget(
            MaterialApp(
              key: ValueKey(size),
              theme: AppTheme.lightTheme,
              localizationsDelegates: AppLocalizations.localizationsDelegates,
              supportedLocales: AppLocalizations.supportedLocales,
              home: NodeDesign(
                child: NodeScope(
                  session: session,
                  events: events,
                  child: const NodeAgreementsScreen(),
                ),
              ),
            ),
          );
          await t.pumpAndSettle();

          expect(find.text('Agreements'), findsWidgets);
          expect(find.text('CONTRACTS'), findsNothing);
          expect(find.text('2 agreements'), findsOneWidget);

          final table = t.getRect(find.byType(NodeAgreementTable));
          final card = t.getRect(find.byType(NodeAgreementInspectorCard));
          if (size.width >= 1440) {
            expect(card.width, kNodeAgreementCardWidth);
            expect(card.left - table.right, AppSpacing.x20);
            expect(card.right - table.left, AppSizing.pageMax);
          } else {
            expect(card.width, table.width);
            expect(card.top, greaterThan(table.bottom));
          }
          final propose = t.getRect(
            find.widgetWithText(PrimaryButton, 'Propose agreement'),
          );
          if (size.width < 600) {
            expect(propose.width, table.width);
          } else {
            expect(propose.width, lessThan(table.width / 2));
          }

          // The proposal waiting for this officer is first and selected,
          // although the node listed it second.
          final partnerInRow = find.descendant(
            of: find.byType(NodeAgreementTable),
            matching: find.text('NovaRetail Inc.'),
          );
          final otherInRow = find.descendant(
            of: find.byType(NodeAgreementTable),
            matching: find.text('Kuzey Logistics'),
          );
          expect(
            t.getTopLeft(partnerInRow).dy,
            lessThan(t.getTopLeft(otherInRow).dy),
          );
          expect(find.text('Needs your decision'), findsNWidgets(2));
          expect(find.text('Review & decide'), findsOneWidget);
          expect(find.text('Template hash'), findsNothing);
          expect(find.textContaining('ag-000'), findsNothing);
          expect(find.textContaining('Local LLM only'), findsNothing);
          expect(t.takeException(), isNull);

          await t.ensureVisible(otherInRow);
          await t.tap(otherInRow);
          await t.pumpAndSettle();
          expect(find.text('Review & decide'), findsNothing);
          expect(find.text('3 / 8 runs'), findsOneWidget);
          // An icon; its words wait for the pointer.
          expect(find.textContaining('Local LLM only'), findsNothing);
          expect(
            find.byWidgetPredicate(
              (w) =>
                  w is Tooltip &&
                  (w.message ?? '').startsWith('Local LLM only\n'),
            ),
            findsOneWidget,
          );
          expect(find.text('r-0031 verified'), findsOneWidget);
          expect(find.text('r-0029 disputed'), findsOneWidget);
          expect(
            find.widgetWithText(TextLinkButton, 'Cancel by mutual consent'),
            findsOneWidget,
          );
          expect(t.takeException(), isNull);
        }
      },
    );

    testWidgets(
      'Fig 21 4-step Propose modal keeps one uniform frame, zero desktop scroll, and inline Step 4 signing',
      (t) async {
        t.view.physicalSize = const Size(1440, 900);
        t.view.devicePixelRatio = 1;
        addTearDown(t.view.reset);

        final recorded = <http.Request>[];
        final wallet = _Wallet();
        final api = NodeApi(
          baseUrl: 'https://node.test',
          client: buildRichClient(recorded: recorded),
        )..token = 'tok';
        final session = NodeSession(api: api, wallet: wallet)
          ..roles = {NodeRole.officer}
          ..address = '0x9999999999999999999999999999999999999999'
          ..nodeAddress = '0x1111111111111111111111111111111111111111';
        final events = NodeEventStream(
          api: api,
          opener: (_, __) => const Stream.empty(),
        );
        addTearDown(events.dispose);
        addTearDown(session.dispose);

        await t.pumpWidget(
          MaterialApp(
            theme: AppTheme.lightTheme,
            localizationsDelegates: AppLocalizations.localizationsDelegates,
            supportedLocales: AppLocalizations.supportedLocales,
            home: NodeDesign(
              child: NodeScope(
                session: session,
                events: events,
                child: const NodeAgreementsScreen(),
              ),
            ),
          ),
        );
        await t.pumpAndSettle();

        await t.tap(find.text('Propose agreement'));
        await t.pumpAndSettle();

        double bodyMaxScroll() {
          final bodyView = find.descendant(
            of: find.byType(NodeProposeWizardContent),
            matching: find.byType(SingleChildScrollView),
          );
          expect(bodyView, findsOneWidget);
          final scrollable = find.descendant(
            of: bodyView,
            matching: find.byType(Scrollable),
          );
          return t
              .state<ScrollableState>(scrollable.first)
              .position
              .maxScrollExtent;
        }

        // The step bar alone names the step, and marks it for screen readers.
        void expectStep(String label) {
          expect(find.textContaining('STEP '), findsNothing);
          expect(
            find.ancestor(
              of: find.text(label),
              matching: find.byWidgetPredicate(
                (w) => w is Semantics && w.properties.selected == true,
              ),
            ),
            findsOneWidget,
          );
          // Closing is the header's X; the footer has no second way out.
          expect(find.byTooltip('Close'), findsOneWidget);
          expect(
            find.descendant(
              of: find.byType(NodeProposeWizardContent),
              matching: find.text('Cancel'),
            ),
            findsNothing,
          );
          // Hashes stay behind Technical details.
          expect(
            find.descendant(
              of: find.byType(NodeProposeWizardContent),
              matching: find.textContaining('Hash'),
            ),
            findsNothing,
          );
        }

        // Step buttons say where they lead; they carry no arrow.
        void expectNoIcon(String label) => expect(
              t
                  .widget<PrimaryButton>(
                    find.widgetWithText(PrimaryButton, label),
                  )
                  .icon,
              isNull,
            );

        final initialBarriers = find.byType(ModalBarrier).evaluate().length;
        expect(find.text('Propose a report agreement'), findsOneWidget);
        expectStep('Template');
        final step1Size = t.getSize(find.byType(NodeProposeWizardContent));
        expect(
          bodyMaxScroll(),
          0.0,
          reason: 'Step 1 should fit without scroll',
        );

        expectNoIcon('Continue to terms');
        await t.tap(find.text('Continue to terms'));
        await t.pumpAndSettle();
        expectStep('Terms');
        expect(find.text('EGRESS PROTECTION'), findsOneWidget);
        expect(t.getSize(find.byType(NodeProposeWizardContent)), step1Size);
        expect(
          bodyMaxScroll(),
          0.0,
          reason: 'Step 2 should fit without scroll',
        );

        // All 3 top-row Step 2 inputs share identical width & height.
        final topFields = find.descendant(
          of: find.byType(NodeProposeWizardContent),
          matching: find.byType(AppTextField),
        );
        expect(topFields, findsNWidgets(3));
        final r0 = t.getRect(topFields.at(0));
        final r1 = t.getRect(topFields.at(1));
        final r2 = t.getRect(topFields.at(2));
        expect(r0.width, closeTo(r1.width, 1));
        expect(r1.width, closeTo(r2.width, 1));
        expect(r0.height, closeTo(r1.height, 0.5));
        expect(r1.height, closeTo(r2.height, 0.5));

        // The protections share the fields' left edge, one under the other.
        final boxes = find.byType(Checkbox);
        expect(boxes, findsNWidgets(3));
        for (var i = 0; i < 3; i++) {
          final box = t.getRect(boxes.at(i));
          expect(box.center.dx - Checkbox.width / 2, closeTo(r0.left, 0.5));
        }

        // The limits are a section of their own, closed at first.
        final limits = find.byWidgetPredicate(
          (w) =>
              w is Tooltip &&
              (w.message ?? '').contains('Advanced egress limits'),
        );
        // It runs as wide as the fields, and so does what it holds.
        expect(t.getRect(limits).left, closeTo(r0.left, 0.5));
        expect(t.getRect(limits).right, closeTo(r2.right, 0.5));
        await t.tap(limits);
        await t.pumpAndSettle();
        final allStep2Fields = find.descendant(
          of: find.byType(NodeProposeWizardContent),
          matching: find.byType(AppTextField),
        );
        expect(allStep2Fields, findsNWidgets(7));
        expect(find.byType(Checkbox), findsNWidgets(4));
        final limitFields = [
          for (var i = 3; i < 7; i++) t.getRect(allStep2Fields.at(i)),
        ];
        for (final i in [0, 2]) {
          expect(limitFields[i].left, closeTo(r0.left, 0.5));
          expect(
            limitFields[i + 1].right,
            closeTo(r2.right, 0.5),
          );
          expect(limitFields[i].top, closeTo(limitFields[i + 1].top, 0.5));
          expect(limitFields[i].width, closeTo(limitFields[i + 1].width, 0.5));
        }
        await t.enterText(allStep2Fields.at(4), '7');
        await t.ensureVisible(limits);
        await t.tap(limits);
        await t.pumpAndSettle();

        // Edit Maximum runs and verify value is preserved across Back → Next.
        final runsFields = find.byType(TextFormField);
        await t.enterText(runsFields.at(1), '12');
        await t.enterText(runsFields.at(0), '2030-01-24');
        await t.pump();

        await t.tap(find.text('Back'));
        await t.pumpAndSettle();
        expectStep('Template');

        await t.tap(find.text('Continue to terms'));
        await t.pumpAndSettle();
        expect(find.text('12'), findsOneWidget);

        // Advance to Step 3 (Review).
        expectNoIcon('Continue to review');
        await t.tap(find.text('Continue to review'));
        await t.pumpAndSettle();
        expectStep('Review');
        expect(find.text('2030-01-24'), findsOneWidget);
        expect(
          find.text('The terms hash is the hash of these terms'),
          findsOneWidget,
        );
        expect(t.getSize(find.byType(NodeProposeWizardContent)), step1Size);
        expect(
          bodyMaxScroll(),
          0.0,
          reason: 'Step 3 should fit without scroll',
        );

        // Advance inline to Step 4 (Sign) — NO second popup on top of the modal.
        expectNoIcon('Continue to signing');
        await t.tap(find.text('Continue to signing'));
        await frames(t);
        expect(
          find.byType(ModalBarrier).evaluate().length,
          initialBarriers,
        );
        expect(find.byType(SignSummarySheet), findsNothing);
        expectStep('Sign');
        expect(find.text('Digest matches the node'), findsOneWidget);
        expect(find.text('2030-01-24'), findsOneWidget);
        expect(t.getSize(find.byType(NodeProposeWizardContent)), step1Size);
        expect(
          bodyMaxScroll(),
          0.0,
          reason: 'Step 4 should fit without scroll',
        );
        // Raw EIP-712 fields stay behind the shared section.
        expect(find.text('ProposeAgreement'), findsNothing);
        await t.tap(
          find.descendant(
            of: find.byType(NodeProposeWizardContent),
            matching: find.byWidgetPredicate(
              (w) =>
                  w is Tooltip &&
                  (w.message ?? '').contains('Technical details'),
            ),
          ),
        );
        await t.pumpAndSettle();
        expect(find.text('ProposeAgreement'), findsOneWidget);

        // Back from Step 4 returns cleanly to Step 3 without losing draft.
        await t.tap(find.text('Back'));
        await t.pumpAndSettle();
        expectStep('Review');
        await t.tap(find.text('Continue to signing'));
        await frames(t);
        expectStep('Sign');

        final signWallet = find.text('Sign and propose');
        expect(signWallet, findsOneWidget);
        await t.tap(signWallet);
        await frames(t);

        final proposePost = recorded.where(
          (r) => r.method == 'POST' && r.url.path == '/api/v1/agreements',
        );
        expect(proposePost, hasLength(1));
        final body = jsonDecode(proposePost.single.body) as Map;
        expect(body['max_runs'], 12);
        expect(body['valid_until'], parseNodeIsoDateEndOfDayUtc('2030-01-24'));
        expect(body['officer_sig'], '0xofficersig');
      },
    );

    testWidgets(
      'Image 3 Review incoming modal locks buttons on TERMS_MISMATCH and signs valid proposal',
      (t) async {
        t.view.physicalSize = const Size(1440, 1000);
        t.view.devicePixelRatio = 1;
        addTearDown(t.view.reset);

        // 1) TERMS_MISMATCH disables Accept, Reject, Ask for changes.
        final mismatched = NodeAgreement.fromJson({
          ...agreementJson(),
          'agreement_id': 'ag-0009',
          'template_hash': tplHash,
          'propose_tx':
              '0x7c1a000000000000000000000000000000000000000000000000000000000904',
          'terms_mismatch': 'TERMS_MISMATCH on chain',
        });

        final api1 = NodeApi(
          baseUrl: 'https://node.test',
          client: buildRichClient(mismatchIncoming: true),
        )..token = 'tok';
        final session1 = NodeSession(api: api1, wallet: _Wallet())
          ..roles = {NodeRole.officer};
        final events1 = NodeEventStream(
          api: api1,
          opener: (_, __) => const Stream.empty(),
        );
        addTearDown(events1.dispose);
        addTearDown(session1.dispose);

        await t.pumpWidget(
          MaterialApp(
            theme: AppTheme.lightTheme,
            localizationsDelegates: AppLocalizations.localizationsDelegates,
            supportedLocales: AppLocalizations.supportedLocales,
            home: NodeDesign(
              child: NodeScope(
                session: session1,
                events: events1,
                child: Scaffold(
                  body: SingleChildScrollView(
                    child: NodeReviewIncomingContent(
                      agreement: mismatched,
                      onClose: () {},
                      onDecided: (_) {},
                    ),
                  ),
                ),
              ),
            ),
          ),
        );
        await t.pumpAndSettle();

        expect(find.text('Review incoming agreement'), findsOneWidget);
        expect(
          find.textContaining('TERMS_MISMATCH detected'),
          findsOneWidget,
        );
        final acceptBtn = t.widget<PrimaryButton>(
          find.widgetWithText(PrimaryButton, 'Sign and accept'),
        );
        final rejectBtn = t.widget<SecondaryButton>(
          find.widgetWithText(SecondaryButton, 'Reject'),
        );
        final changeBtn = t.widget<SecondaryButton>(
          find.widgetWithText(SecondaryButton, 'Ask for changes'),
        );
        expect(acceptBtn.onPressed, isNull);
        expect(rejectBtn.onPressed, isNull);
        expect(changeBtn.onPressed, isNull);

        // 2) Valid incoming proposal: feasibility visible, Ask for changes works,
        //    and Sign & accept agreement triggers EIP-712 flow.
        final valid = NodeAgreement.fromJson({
          ...agreementJson(),
          'agreement_id': _agreementId,
          'template_hash': tplHash,
          'propose_tx':
              '0x7c1a000000000000000000000000000000000000000000000000000000000904',
        });
        NodeAgreement? decidedResult;
        final wallet2 = _Wallet();
        final api2 = NodeApi(
          baseUrl: 'https://node.test',
          client: buildRichClient(),
        )..token = 'tok';
        final session2 = NodeSession(api: api2, wallet: wallet2)
          ..roles = {NodeRole.officer}
          ..address = '0x9999999999999999999999999999999999999999';
        final events2 = NodeEventStream(
          api: api2,
          opener: (_, __) => const Stream.empty(),
        );
        addTearDown(events2.dispose);
        addTearDown(session2.dispose);

        await t.pumpWidget(
          MaterialApp(
            theme: AppTheme.lightTheme,
            localizationsDelegates: AppLocalizations.localizationsDelegates,
            supportedLocales: AppLocalizations.supportedLocales,
            home: NodeDesign(
              child: NodeScope(
                session: session2,
                events: events2,
                child: Scaffold(
                  body: SingleChildScrollView(
                    child: NodeReviewIncomingContent(
                      agreement: valid,
                      onClose: () {},
                      onDecided: (u) => decidedResult = u,
                    ),
                  ),
                ),
              ),
            ),
          ),
        );
        await t.pumpAndSettle();

        expect(find.text('missing tool get_stock'), findsOneWidget);
        // Nothing to report: no hash or transaction notes, no dotted lines.
        expect(find.textContaining('hash'), findsNothing);
        expect(find.text('Proposal tx pending'), findsNothing);
        expect(find.textContaining(' · '), findsNothing);
        expect(find.byType(AppTextField), findsNothing);

        // The raw values stay one click away.
        await t.tap(find.text('Technical details'));
        await t.pumpAndSettle();
        expect(find.text('Terms hash'), findsOneWidget);
        await t.tap(find.text('Technical details'));
        await t.pumpAndSettle();

        await t.tap(find.text('Ask for changes'));
        await t.pumpAndSettle();
        expect(find.byType(AppTextField), findsNWidgets(3));
        expect(find.text('Send change request'), findsOneWidget);
        expect(find.text('Sign and accept'), findsNothing);
        await t.tap(find.text('Cancel'));
        await t.pumpAndSettle();

        await t.tap(find.text('Sign and accept'));
        await frames(t);
        final signWallet2 = find.text('Sign with wallet');
        expect(signWallet2, findsOneWidget);
        await t.ensureVisible(signWallet2);
        await t.pump();
        await t.tap(signWallet2);
        await frames(t);

        expect(decidedResult, isNotNull);
        expect(decidedResult!.status, 'active');
        expect(wallet2.signed, isNotNull);
      },
    );

    Future<void> pumpReview(
      WidgetTester t, {
      required double width,
      double textScale = 1,
      Locale locale = const Locale('en'),
      List<http.Request>? recorded,
      NodeWallet? wallet,
      bool refuseSigned = false,
      Map<String, NodePeer> peers = const {},
    }) async {
      // The test font is far wider than the panel's own.
      await (FontLoader('packages/agent_tale_embassy_ui/Hanken')
            ..addFont(
              rootBundle.load(
                'packages/agent_tale_embassy_ui/assets/fonts/Hanken.ttf',
              ),
            ))
          .load();
      t.view.physicalSize = Size(width, 1400);
      t.view.devicePixelRatio = 1;
      addTearDown(t.view.reset);
      final api = NodeApi(
        baseUrl: 'https://node.test',
        client: buildRichClient(
          recorded: recorded,
          refuseSigned: refuseSigned,
        ),
      )..token = 'tok';
      final session = NodeSession(api: api, wallet: wallet ?? _Wallet())
        ..roles = {NodeRole.officer}
        ..address = '0x9999999999999999999999999999999999999999';
      final events = NodeEventStream(
        api: api,
        opener: (_, __) => const Stream.empty(),
      );
      addTearDown(events.dispose);
      addTearDown(session.dispose);
      await t.pumpWidget(
        MaterialApp(
          theme: AppTheme.lightTheme,
          locale: locale,
          localizationsDelegates: AppLocalizations.localizationsDelegates,
          supportedLocales: AppLocalizations.supportedLocales,
          builder: (context, child) => MediaQuery(
            data: MediaQuery.of(context)
                .copyWith(textScaler: TextScaler.linear(textScale)),
            child: child!,
          ),
          home: NodeDesign(
            child: NodeScope(
              session: session,
              events: events,
              child: Scaffold(
                body: Builder(
                  builder: (context) => TextButton(
                    onPressed: () => showNodeReviewIncomingDialog(
                      context,
                      peersByWallet: peers,
                      agreement: NodeAgreement.fromJson({
                        ...agreementJson(),
                        'agreement_id': _agreementId,
                        'template_hash': tplHash,
                        'propose_tx': '0x7c1a${'0' * 60}',
                      }),
                    ),
                    child: const Text('open'),
                  ),
                ),
              ),
            ),
          ),
        ),
      );
      await t.tap(find.text('open'));
      await t.pumpAndSettle();
    }

    for (final (lang, width) in [
      ('en', 1440.0),
      ('tr', 1440.0),
      ('en', 570.0),
      ('tr', 570.0),
    ]) {
      testWidgets(
          'Review dialog keeps its buttons on one line ($lang, $width px)',
          (t) async {
        await pumpReview(t, width: width, locale: Locale(lang));
        final l = lookupAppLocalizations(Locale(lang));
        final reject = t.getRect(
          find.widgetWithText(OutlinedButton, l.embassyAgrReject),
        );
        final change = t.getRect(
          find.widgetWithText(OutlinedButton, l.embassyAgrChange),
        );
        final accept = t.getRect(
          find.widgetWithText(FilledButton, l.embassyReviewSignAccept),
        );
        final rows = t.getRect(find.byType(KeyValueList));
        expect([change.top, accept.top], everyElement(reject.top));
        expect([change.height, accept.height], everyElement(reject.height));
        expect(reject.left, rows.left);
        expect(accept.right, rows.right);
        expect(change.left, greaterThan(reject.right));
      });
    }

    for (final (width, scale) in [(375.0, 1.0), (375.0, 2.0), (1440.0, 2.0)]) {
      testWidgets('Review dialog stacks its buttons at $width px, x$scale text',
          (t) async {
        await pumpReview(
          t,
          width: width,
          textScale: scale,
          locale: const Locale('tr'),
        );
        final l = lookupAppLocalizations(const Locale('tr'));
        final accept = find.widgetWithText(
          FilledButton,
          l.embassyReviewSignAccept,
        );
        final reject = find.widgetWithText(OutlinedButton, l.embassyAgrReject);
        expect(t.getTopLeft(accept).dy, lessThan(t.getTopLeft(reject).dy));
        expect(t.getSize(accept).width, t.getSize(reject).width);
        expect(t.takeException(), isNull);
      });
    }

    testWidgets('Review dialog asks for the reason before it rejects',
        (t) async {
      final sent = <http.Request>[];
      await pumpReview(t, width: 1440, recorded: sent);

      // A reason typed and then cancelled is gone when the step reopens.
      await t.tap(find.text('Reject'));
      await t.pumpAndSettle();
      final field = t.widget<EditableText>(find.byType(EditableText));
      expect(field.focusNode.hasFocus, isTrue);
      await t.enterText(find.byType(EditableText), 'too many runs');
      await t.tap(find.text('Cancel'));
      await t.pumpAndSettle();
      expect(find.byType(EditableText), findsNothing);
      await t.tap(find.text('Reject'));
      await t.pumpAndSettle();
      expect(find.text('too many runs'), findsNothing);
      expect(sent.where((r) => r.method == 'POST'), isEmpty);

      await t.enterText(find.byType(EditableText), 'wrong template');
      await t.tap(find.widgetWithText(DestructiveButton, 'Reject'));
      await frames(t);
      final sign = find.text('Sign with wallet');
      await t.ensureVisible(sign);
      await t.pump();
      await t.tap(sign);
      await frames(t);
      final decision = sent.lastWhere((r) => r.url.path.endsWith('/decision'));
      final body = jsonDecode(decision.body) as Map<String, dynamic>;
      expect(body['decision'], 'reject');
      expect(body['reason'], 'wrong template');
      expect(body['officer_sig'], isNotNull);
    });

    void expectSignStep({required bool open}) {
      // The signature is a step of the review dialog, never a second dialog.
      expect(find.byType(NodeModalDialog), findsNothing);
      expect(find.byType(NodeReviewIncomingContent), findsOneWidget);
      expect(
        find.byType(SignSummarySheet),
        open ? findsOneWidget : findsNothing,
      );
    }

    for (final (lang, width, scale) in [
      ('en', 1440.0, 1.0),
      ('tr', 1440.0, 1.0),
      ('en', 375.0, 1.0),
      ('tr', 375.0, 1.0),
      ('tr', 375.0, 2.0),
    ]) {
      testWidgets(
          'every decision signs in the same dialog ($lang, $width px, x$scale)',
          (t) async {
        final l = lookupAppLocalizations(Locale(lang));
        for (final decision in ['accept', 'reject', 'change_request']) {
          final sent = <http.Request>[];
          await t.pumpWidget(const SizedBox());
          await pumpReview(
            t,
            width: width,
            textScale: scale,
            locale: Locale(lang),
            recorded: sent,
          );
          final frame = t.getRect(find.byType(NodeReviewIncomingContent));
          if (decision == 'accept') {
            await t.tap(find.text(l.embassyReviewSignAccept));
          } else if (decision == 'reject') {
            await t.tap(find.text(l.embassyAgrReject));
            await t.pumpAndSettle();
            await t.tap(
              find.widgetWithText(DestructiveButton, l.embassyAgrReject),
            );
          } else {
            await t.tap(find.text(l.embassyAgrChange));
            await t.pumpAndSettle();
            await t.tap(find.text(l.embassyReviewSendChange));
          }
          await t.pumpAndSettle();

          expectSignStep(open: true);
          expect(find.text(l.embassySignTitle), findsOneWidget);
          expect(find.text(l.embassyReviewTitle), findsNothing);
          final signing = t.getRect(find.byType(NodeReviewIncomingContent));
          expect([signing.left, signing.width], [frame.left, frame.width]);
          final sign = t.getRect(
            find.widgetWithText(FilledButton, l.embassySignCta),
          );
          final back = t.getRect(
            find.widgetWithText(OutlinedButton, l.embassyProposeBack),
          );
          if (width < 480) {
            expect(sign.bottom, lessThan(back.top));
            expect(sign.width, back.width);
          } else {
            expect(sign.top, back.top);
            expect([back.left, sign.right], [signing.left, signing.right]);
          }
          expect(t.takeException(), isNull);

          await t.tap(find.text(l.embassySignCta));
          await t.pumpAndSettle();
          expect(find.byType(NodeReviewIncomingContent), findsNothing);
          final body = jsonDecode(sent.last.body) as Map<String, dynamic>;
          expect(body['officer_sig'], '0xofficersig');
        }
      });
    }

    testWidgets('going back from the signature keeps the typed fields',
        (t) async {
      final sent = <http.Request>[];
      await pumpReview(t, width: 1440, recorded: sent);
      await t.tap(find.text('Reject'));
      await t.pumpAndSettle();
      await t.enterText(find.byType(EditableText), 'wrong template');
      await t.tap(find.widgetWithText(DestructiveButton, 'Reject'));
      await t.pumpAndSettle();
      expectSignStep(open: true);

      await t.tap(find.text('Back'));
      await t.pumpAndSettle();
      expectSignStep(open: false);
      expect(find.text('wrong template'), findsOneWidget);
      // Only the challenge was asked for; the button works again.
      expect(sent.where((r) => r.method == 'POST'), hasLength(1));
      await t.tap(find.widgetWithText(DestructiveButton, 'Reject'));
      await t.pumpAndSettle();
      expectSignStep(open: true);
    });

    testWidgets(
        'a refused wallet stays on the signature, a refused node goes '
        'back to the decision', (t) async {
      final wallet = _Wallet(() async => null);
      final sent = <http.Request>[];
      await pumpReview(t, width: 1440, wallet: wallet, recorded: sent);
      await t.tap(find.text('Sign and accept'));
      await t.pumpAndSettle();
      await t.tap(find.text('Sign with wallet'));
      await t.pumpAndSettle();
      expectSignStep(open: true);
      expect(find.byType(SnackBar), findsOneWidget);
      expect(sent.where((r) => r.method == 'POST'), hasLength(1));

      await t.pumpWidget(const SizedBox());
      await pumpReview(t, width: 1440, refuseSigned: true);
      await t.tap(find.text('Sign and accept'));
      await t.pumpAndSettle();
      await t.tap(find.text('Sign with wallet'));
      await t.pumpAndSettle();
      expectSignStep(open: false);
      expect(find.byType(EmbassyErrorNote), findsNothing);
      expect(find.byType(SnackBar), findsOneWidget);
      expect(find.text('Sign and accept'), findsOneWidget);
    });

    testWidgets('the dialog cannot be dismissed while the wallet is asked',
        (t) async {
      final answer = Completer<String?>();
      final sent = <http.Request>[];
      await pumpReview(
        t,
        width: 1440,
        wallet: _Wallet(() => answer.future),
        recorded: sent,
      );
      await t.tap(find.text('Sign and accept'));
      await t.pumpAndSettle();
      await t.tap(find.text('Sign with wallet'));
      await frames(t);
      await t.tapAt(const Offset(5, 5));
      await t.sendKeyEvent(LogicalKeyboardKey.escape);
      await frames(t);
      expectSignStep(open: true);

      // Once the wallet has refused, a click outside closes it unsent.
      answer.complete(null);
      await t.pumpAndSettle();
      await t.tapAt(const Offset(5, 5));
      await t.pumpAndSettle();
      expect(find.byType(NodeReviewIncomingContent), findsNothing);
      expect(sent.where((r) => r.method == 'POST'), hasLength(1));
      expect(t.takeException(), isNull);
    });

    testWidgets('the signature names the counterparty like the review does',
        (t) async {
      await pumpReview(
        t,
        width: 1440,
        peers: {
          '0x1111111111111111111111111111111111111111': NodePeer.fromJson({
            'wallet': '0x1111111111111111111111111111111111111111',
            'display_name': 'NovaRetail Inc.',
            'trust_state': 'trusted',
          }),
        },
      );
      expect(find.text('NovaRetail Inc.'), findsOneWidget);
      await t.tap(find.text('Sign and accept'));
      await t.pumpAndSettle();
      expect(find.text('NovaRetail Inc.'), findsOneWidget);
    });

    for (final edited in [false, true]) {
      testWidgets(
        'a change request ${edited ? 'sends the edited end date' : 'leaves an untouched end date out'}',
        (t) async {
          t.view.physicalSize = const Size(1440, 1400);
          t.view.devicePixelRatio = 1;
          addTearDown(t.view.reset);

          final recorded = <http.Request>[];
          final api = NodeApi(
            baseUrl: 'https://node.test',
            client: buildRichClient(recorded: recorded),
          )..token = 'tok';
          final session = NodeSession(api: api, wallet: _Wallet())
            ..roles = {NodeRole.officer}
            ..address = '0x9999999999999999999999999999999999999999';
          final events = NodeEventStream(
            api: api,
            opener: (_, __) => const Stream.empty(),
          );
          addTearDown(events.dispose);
          addTearDown(session.dispose);

          await t.pumpWidget(
            MaterialApp(
              theme: AppTheme.lightTheme,
              localizationsDelegates: AppLocalizations.localizationsDelegates,
              supportedLocales: AppLocalizations.supportedLocales,
              home: NodeDesign(
                child: NodeScope(
                  session: session,
                  events: events,
                  child: Scaffold(
                    body: SingleChildScrollView(
                      child: NodeReviewIncomingContent(
                        agreement: NodeAgreement.fromJson({
                          ...agreementJson(),
                          'agreement_id': _agreementId,
                          'template_hash': tplHash,
                          // 2027-01-31 23:59:59 UTC.
                          'valid_until': 1801439999000,
                        }),
                        onClose: () {},
                        onDecided: (_) {},
                      ),
                    ),
                  ),
                ),
              ),
            ),
          );
          await t.pumpAndSettle();
          expect(find.text('2027-01-31'), findsOneWidget);

          await t.tap(find.text('Ask for changes'));
          await t.pumpAndSettle();
          final until = find.widgetWithText(TextFormField, '2027-01-31');
          expect(until, findsOneWidget);
          if (edited) await t.enterText(until, '2027-02-15');
          await t.tap(find.text('Send change request'));
          await frames(t);

          final post = recorded.firstWhere(
            (r) => r.method == 'POST' && r.url.path.contains(_agreementId),
          );
          final change = (jsonDecode(post.body) as Map)['change'] as Map?;
          expect(
            change?['valid_until'],
            edited ? parseNodeIsoDateEndOfDayUtc('2027-02-15') : isNull,
          );
        },
      );
    }

    testWidgets(
      'Templates tab promotes New template to page header CTA without floating duplicate',
      (t) async {
        t.view.physicalSize = const Size(1440, 960);
        t.view.devicePixelRatio = 1;
        addTearDown(t.view.reset);

        final api = NodeApi(
          baseUrl: 'https://node.test',
          client: buildRichClient(),
        )..token = 'tok';
        final session = NodeSession(api: api, wallet: _Wallet())
          ..roles = {NodeRole.officer};
        final events = NodeEventStream(
          api: api,
          opener: (_, __) => const Stream.empty(),
        );
        addTearDown(events.dispose);
        addTearDown(session.dispose);

        await t.pumpWidget(
          MaterialApp(
            theme: AppTheme.lightTheme,
            localizationsDelegates: AppLocalizations.localizationsDelegates,
            supportedLocales: AppLocalizations.supportedLocales,
            home: NodeDesign(
              child: NodeScope(
                session: session,
                events: events,
                child: const NodeAgreementsScreen(initialTab: 2),
              ),
            ),
          ),
        );
        await t.pumpAndSettle();

        expect(
          find.descendant(
            of: find.byType(ModulePageHeader),
            matching: find.text('New template'),
          ),
          findsOneWidget,
        );
        // Exactly one New template button on screen, and no competing header Propose CTA.
        expect(find.text('New template'), findsOneWidget);
        expect(
          find.descendant(
            of: find.byType(ModulePageHeader),
            matching: find.text('Propose agreement'),
          ),
          findsNothing,
        );
      },
    );

    testWidgets(
      'Templates screen hides Published/Drafts/Archive tabs and sidebar hosts Partners',
      (t) async {
        t.view.physicalSize = const Size(1440, 1000);
        t.view.devicePixelRatio = 1;
        addTearDown(t.view.reset);

        final api = NodeApi(
          baseUrl: 'https://node.test',
          client: buildRichClient(),
        )..token = 'tok';
        final session = NodeSession(api: api, wallet: _Wallet())
          ..roles = {NodeRole.operator, NodeRole.officer};
        final events = NodeEventStream(
          api: api,
          opener: (_, __) => const Stream.empty(),
        );
        addTearDown(events.dispose);
        addTearDown(session.dispose);

        await t.pumpWidget(
          MaterialApp(
            theme: AppTheme.lightTheme,
            localizationsDelegates: AppLocalizations.localizationsDelegates,
            supportedLocales: AppLocalizations.supportedLocales,
            home: NodeScope(
              session: session,
              events: events,
              child: const NodeShell(
                location: '/agreements',
                templatesSelected: true,
                child: NodeAgreementsScreen(initialTab: 2),
              ),
            ),
          ),
        );
        await t.pumpAndSettle();

        expect(find.text('Report templates'), findsOneWidget);
        expect(find.text('Published'), findsNothing);
        expect(find.text('Drafts'), findsNothing);
        expect(find.text('Archive'), findsNothing);
        // Desktop sidebar includes Partners and suppresses redundant page tabs.
        expect(find.text('Partners'), findsOneWidget);
        expect(find.byType(AppTabs), findsNothing);
      },
    );

    test('diffTemplateFields detects added, removed, and modified fields', () {
      final v1 = NodeTemplate.fromJson({
        'templateId': 'wms_stock',
        'version': 1,
        'name': 'WMS Stock',
        'format': 'json',
        'maxBytes': 32768,
        'createdAt': 1785542400000,
        'schema': {
          r'$schema': 'https://json-schema.org/draft/2020-12/schema',
          'type': 'object',
          'required': ['sku', 'qty'],
          'properties': {
            'sku': {'type': 'string'},
            'qty': {'type': 'integer'},
            'legacy_note': {'type': 'string'},
          },
        },
        'templateHash': embassyCanonHash({
          'templateId': 'wms_stock',
          'version': 1,
          'name': 'WMS Stock',
          'format': 'json',
          'maxBytes': 32768,
          'schema': {
            r'$schema': 'https://json-schema.org/draft/2020-12/schema',
            'type': 'object',
            'required': ['sku', 'qty'],
            'properties': {
              'sku': {'type': 'string'},
              'qty': {'type': 'integer'},
              'legacy_note': {'type': 'string'},
            },
          },
        }),
      });
      final v2 = NodeTemplate.fromJson({
        'templateId': 'wms_stock',
        'version': 2,
        'name': 'WMS Stock v2',
        'format': 'json',
        'maxBytes': 65536,
        'createdAt': 1788220800000,
        'schema': {
          r'$schema': 'https://json-schema.org/draft/2020-12/schema',
          'type': 'object',
          'required': ['sku', 'warehouse'],
          'properties': {
            'sku': {'type': 'string'},
            'qty': {'type': 'number'},
            'warehouse': {'type': 'string'},
          },
        },
        'templateHash': embassyCanonHash({
          'templateId': 'wms_stock',
          'version': 2,
          'name': 'WMS Stock v2',
          'format': 'json',
          'maxBytes': 65536,
          'schema': {
            r'$schema': 'https://json-schema.org/draft/2020-12/schema',
            'type': 'object',
            'required': ['sku', 'warehouse'],
            'properties': {
              'sku': {'type': 'string'},
              'qty': {'type': 'number'},
              'warehouse': {'type': 'string'},
            },
          },
        }),
      });

      expect(v1.hashVerified, isTrue);
      expect(v1.createdAt, isNotNull);
      expect(v2.hashVerified, isTrue);

      final d = diffTemplateFields(v2, v1);
      expect(d.added, ['warehouse: string*']);
      expect(d.removed, ['legacy_note: string']);
      expect(d.changed, hasLength(1));
      expect(d.changed.single.name, 'qty');
      expect(d.changed.single.baselineSpec, 'integer*');
      expect(d.changed.single.selectedSpec, 'number');

      final lineDiff = diffTemplateDefinitionLines(
        formatTemplateDefinitionText(v2),
        formatTemplateDefinitionText(v1),
      );
      expect(
        lineDiff.any(
          (r) =>
              r.leftKind == TemplateDiffKind.added &&
              (r.leftText?.contains('"warehouse"') ?? false),
        ),
        isTrue,
      );
      expect(
        lineDiff.any(
          (r) =>
              r.rightKind == TemplateDiffKind.removed &&
              (r.rightText?.contains('"legacy_note"') ?? false),
        ),
        isTrue,
      );
      expect(
        lineDiff.any(
          (r) =>
              r.leftKind == TemplateDiffKind.equal &&
              r.rightKind == TemplateDiffKind.equal &&
              (r.leftText?.contains('"sku"') ?? false),
        ),
        isTrue,
      );
    });

    testWidgets(
      'Templates Versions modal preserves older versions and opens comparison detail popup on tap',
      (t) async {
        t.view.physicalSize = const Size(1440, 960);
        t.view.devicePixelRatio = 1;
        addTearDown(t.view.reset);

        Map<String, dynamic> mkTpl(
          int version,
          String name,
          String purpose,
          int maxBytes,
          List<Map<String, Object>> cols,
        ) {
          final def = <String, dynamic>{
            'templateId': 'monthly-delivery',
            'version': version,
            'name': name,
            'purpose': purpose,
            'format': 'csv',
            'csv': {'columns': cols},
            'maxBytes': maxBytes,
          };
          return {
            ...def,
            'templateHash': embassyCanonHash(def),
            'createdAt': 1785542400000 + version * 86400000,
          };
        }

        final v1 = mkTpl(
          1,
          'Monthly Delivery',
          'Initial KPI summary',
          16384,
          [
            {'name': 'month', 'type': 'string', 'required': true},
            {'name': 'on_time_pct', 'type': 'decimal', 'required': true},
          ],
        );
        final v2 = mkTpl(
          2,
          'Monthly Delivery v2',
          'Added late shipment count',
          32768,
          [
            {'name': 'month', 'type': 'string', 'required': true},
            {'name': 'on_time_pct', 'type': 'decimal', 'required': true},
            {'name': 'late_count', 'type': 'integer', 'required': false},
          ],
        );
        final client = MockClient((req) async {
          if (req.url.path == '/api/v1/templates') {
            return http.Response(
              jsonEncode({
                'templates': [v2],
              }),
              200,
            );
          }
          if (req.url.path == '/api/v1/templates/monthly-delivery/versions') {
            // Backend returns oldest-first; UI displays newest-first.
            return http.Response(
              jsonEncode({
                'versions': [v1, v2],
              }),
              200,
            );
          }
          return http.Response(jsonEncode({}), 200);
        });
        final api = NodeApi(baseUrl: 'https://node.test', client: client)
          ..token = 'tok';
        final session = NodeSession(api: api, wallet: _Wallet())
          ..roles = {NodeRole.officer};
        final events = NodeEventStream(
          api: api,
          opener: (_, __) => const Stream.empty(),
        );
        addTearDown(events.dispose);
        addTearDown(session.dispose);

        await t.pumpWidget(
          MaterialApp(
            theme: AppTheme.lightTheme,
            localizationsDelegates: AppLocalizations.localizationsDelegates,
            supportedLocales: AppLocalizations.supportedLocales,
            home: NodeDesign(
              child: NodeScope(
                session: session,
                events: events,
                child: const NodeAgreementsScreen(initialTab: 2),
              ),
            ),
          ),
        );
        await t.pumpAndSettle();

        // Open Versions modal.
        await t.tap(find.text('Versions'));
        await t.pumpAndSettle();

        expect(find.text('v2 · Monthly Delivery v2'), findsOneWidget);
        expect(find.text('v1 · Monthly Delivery'), findsOneWidget);
        expect(find.text('Latest'), findsOneWidget);

        // Tap older v1 row to open the version detail & comparison popup.
        await t.tap(find.text('v1 · Monthly Delivery'));
        await t.pumpAndSettle();

        expect(find.byType(NodeTemplateVersionDetail), findsOneWidget);
        expect(find.text('Older version'), findsOneWidget);
        expect(find.text('Initial KPI summary'), findsOneWidget);
        expect(find.text('Added late shipment count'), findsOneWidget);
        // Field diff highlights `late_count: integer` present in v2 and absent in v1.
        expect(find.textContaining('late_count: integer'), findsWidgets);

        // Closing detail popup returns cleanly to the versions list.
        await t.tap(
          find.descendant(
            of: find.byType(NodeTemplateVersionDetail),
            matching: find.text('Close'),
          ),
        );
        await t.pumpAndSettle();

        expect(find.byType(NodeTemplateVersionDetail), findsNothing);
        expect(find.text('v2 · Monthly Delivery v2'), findsOneWidget);
        expect(find.text('v1 · Monthly Delivery'), findsOneWidget);
      },
    );

    testWidgets(
      'NodeTemplateEditor omits manual example box, uses themed SecondaryButton, and synthesizes example for preview and save',
      (t) async {
        t.view.physicalSize = const Size(1440, 960);
        t.view.devicePixelRatio = 1;
        addTearDown(t.view.reset);

        final bodies = <String, Map<String, dynamic>>{};
        final base = NodeTemplate.fromJson({
          'templateId': 'weekly-stock',
          'version': 1,
          'name': 'Weekly Stock',
          'purpose': 'Stock rollup',
          'format': 'json',
          'maxBytes': 65536,
          'schema': {
            r'$schema': 'https://json-schema.org/draft/2020-12/schema',
            'type': 'object',
            'required': ['week', 'skus'],
            'properties': {
              'week': {'type': 'string'},
              'skus': {'type': 'integer', 'minimum': 1},
            },
          },
          'templateHash': '0x${'ab' * 32}',
        });

        final client = MockClient((req) async {
          if (req.url.path == '/api/v1/templates/workspace') {
            bodies['preview'] = jsonDecode(req.body) as Map<String, dynamic>;
            return http.Response(
              jsonEncode({'version': 2, 'templateHash': '0x${'cd' * 32}'}),
              200,
            );
          }
          if (req.url.path == '/api/v1/templates' && req.method == 'POST') {
            bodies['save'] = jsonDecode(req.body) as Map<String, dynamic>;
            return http.Response(
              jsonEncode({
                ...bodies['save']!,
                'version': 2,
                'templateHash': '0x${'cd' * 32}',
              }),
              200,
            );
          }
          return http.Response(jsonEncode({}), 200);
        });
        final api = NodeApi(baseUrl: 'https://node.test', client: client)
          ..token = 'tok';
        final session = NodeSession(api: api, wallet: _Wallet())
          ..roles = {NodeRole.officer};
        final events = NodeEventStream(
          api: api,
          opener: (_, __) => const Stream.empty(),
        );
        addTearDown(events.dispose);
        addTearDown(session.dispose);

        await t.pumpWidget(
          MaterialApp(
            theme: AppTheme.lightTheme,
            localizationsDelegates: AppLocalizations.localizationsDelegates,
            supportedLocales: AppLocalizations.supportedLocales,
            home: NodeDesign(
              child: NodeScope(
                session: session,
                events: events,
                child: Scaffold(
                  body: Center(
                    child: SizedBox(
                      width: 740,
                      child: NodeTemplateEditor(base: base),
                    ),
                  ),
                ),
              ),
            ),
          ),
        );
        await t.pumpAndSettle();

        // Manual example input box is gone.
        expect(find.textContaining('Example report'), findsNothing);
        // Schema heading stays a static label above the textarea (no floating label inside).
        final schemaField = t.widget<AppTextField>(
          find.byType(AppTextField).last,
        );
        expect(schemaField.label, isNull);
        expect(find.text('JSON Schema (draft 2020-12)'), findsOneWidget);
        // Validate & preview action uses themed SecondaryButton right under schema.
        final previewBtn = find.widgetWithText(
          SecondaryButton,
          'Validate example and preview hash',
        );
        expect(previewBtn, findsOneWidget);
        expect(
          find.widgetWithText(PrimaryButton, 'Save version'),
          findsOneWidget,
        );

        await t.tap(previewBtn);
        await t.pumpAndSettle();

        expect(bodies['preview']?['example'], {'week': 'sample', 'skus': 1});
        expect(find.textContaining('0x${'cd' * 32}'), findsOneWidget);

        await t.tap(find.widgetWithText(PrimaryButton, 'Save version'));
        await t.pumpAndSettle();

        expect(bodies['save']?['example'], {'week': 'sample', 'skus': 1});
        for (final p in [
          r'^[0-9]{4}-[0-9]{2}-[0-9]{2}$',
          r'^SKU-[0-9]+$',
          r'^(TR|EN)\d{3,5}\.?$',
          r'^(?:[a-z]+-)?[A-Z\d]{2}$',
        ]) {
          expect(exampleForPattern(p), matches(RegExp(p)), reason: p);
        }
        expect(exampleForPattern(r'^(?=a)[^x]+$'), isNull);
        expect(
          synthesizeCsvExample(const [
            {'name': 'month', 'type': 'string', 'required': true},
            {'name': 'qty', 'type': 'int', 'required': true},
          ]),
          'month,qty\nsample,1\n',
        );
      },
    );
  });

  group('inspector card layout', () {
    final technical = find.byWidgetPredicate(
      (w) => w is Tooltip && (w.message ?? '').contains('Technical details'),
    );

    Future<void> pumpCard(
      WidgetTester t, {
      required double width,
      double scale = 1,
      String role = 'provider',
      String status = 'proposed',
      bool suspended = false,
      bool officer = true,
      String termsMismatch = '',
      List<String> cancelRequestedBy = const [],
      bool open = true,
    }) async {
      t.view.physicalSize = Size(width, 1600);
      t.view.devicePixelRatio = 1;
      t.platformDispatcher.textScaleFactorTestValue = scale;
      addTearDown(t.view.reset);
      addTearDown(t.platformDispatcher.clearTextScaleFactorTestValue);
      await t.pumpWidget(
        MaterialApp(
          theme: AppTheme.lightTheme,
          localizationsDelegates: AppLocalizations.localizationsDelegates,
          supportedLocales: AppLocalizations.supportedLocales,
          home: NodeDesign(
            child: Scaffold(
              body: SingleChildScrollView(
                child: NodeAgreementInspectorCard(
                  agreement: NodeAgreement(
                    id: _agreementId,
                    localRole: role,
                    status: status,
                    suspended: suspended,
                    termsMismatch: termsMismatch,
                    cancelRequestedBy: cancelRequestedBy,
                    requester: '0x1111111111111111111111111111111111111111',
                    requesterName: 'Kuzey Logistics Warehousing and Transport',
                    provider: '0x2222222222222222222222222222222222222222',
                    providerName: 'NovaRetail Stores and Distribution Inc.',
                    templateName: 'Weekly stock replenishment report',
                    templateHash: '0x3a21${'0' * 56}f020',
                    termsHash: '0xad5b${'0' * 56}1b4e',
                    validUntil: DateTime.utc(2027, 1, 20, 23, 59),
                    proposedAt: DateTime(2026, 12, 20),
                    maxRuns: 8,
                    proposeTx: '0xe4dd${'0' * 56}0a7d',
                    decisionTx:
                        status == 'active' ? '0x5e3c${'0' * 56}7c42' : '',
                  ),
                  localNodeLabel: 'NovaRetail panel',
                  isOfficer: officer,
                  onReviewIncoming: () {},
                  onCancelMutual: () {},
                  onWithdraw: () {},
                  onOpenFullDetail: () {},
                ),
              ),
            ),
          ),
        ),
      );
      await t.pumpAndSettle();
      if (open) {
        await t.tap(technical);
        await t.pumpAndSettle();
      }
      expect(t.takeException(), isNull);
    }

    for (final (width, scale) in [
      (420.0, 1.0),
      (360.0, 1.0),
      (360.0, 1.3),
      (768.0, 1.0),
    ]) {
      testWidgets('one left and one right edge at $width x$scale', (t) async {
        await pumpCard(t, width: width, scale: scale);

        final tx = find.text('0xe4dd…0a7d');
        final hashes = [find.text('0x3a21…f020'), find.text('0xad5b…1b4e')];
        for (final h in hashes) {
          // SelectableText keeps 3px for the caret after its last glyph.
          expect(t.getRect(h).right - 3, closeTo(t.getRect(tx).right, 0.6));
        }

        final icons = [
          for (final e in find
              .byWidgetPredicate(
                (w) =>
                    w is LineIcon &&
                    (w.glyph == LineIconGlyph.externalLink ||
                        w.glyph == LineIconGlyph.copy),
              )
              .evaluate())
            t.getCenter(find.byWidget(e.widget)).dx,
        ];
        expect(icons, hasLength(4));
        for (final x in icons) {
          expect(x, closeTo(icons.first, 0.6));
        }

        final left = t.getRect(find.text('Proposer')).left;
        for (final label in [
          'Weekly stock replenishment report',
          'Agreement ID',
          'Template hash',
          'Terms hash',
        ]) {
          expect(
            t.getRect(find.text(label)).left,
            closeTo(left, 0.6),
            reason: label,
          );
        }
        final right = t.getRect(find.text('0 / 8 runs')).right;
        expect(t.getRect(find.text('Jan 20, 2027')).right, closeTo(right, 0.6));
        final button = t.getRect(find.byType(PrimaryButton));
        expect(button.left, closeTo(left, 0.6));
        expect(button.right, closeTo(right, 0.6));
        final view = t.getRect(
          find.widgetWithText(SecondaryButton, 'View agreement'),
        );
        expect(view.left, closeTo(left, 0.6));
        expect(view.right, closeTo(right, 0.6));
        expect(view.top, greaterThan(button.bottom));
        expect(view.bottom, lessThan(t.getRect(find.text('Proposer')).top));
      });
    }

    testWidgets('conditions are icons that explain themselves', (t) async {
      final semantics = t.ensureSemantics();
      await t.pumpWidget(
        const MaterialApp(
          localizationsDelegates: AppLocalizations.localizationsDelegates,
          supportedLocales: AppLocalizations.supportedLocales,
          home: Scaffold(
            body: Center(
              child: NodeConditionIcons(
                NodeConditions(),
              ),
            ),
          ),
        ),
      );
      Finder icon(LineIconGlyph g) =>
          find.byWidgetPredicate((w) => w is LineIcon && w.glyph == g);
      const local = 'Local LLM only\nNo cloud fallback on the provider node.';
      expect(find.byType(LineIcon), findsNWidgets(3));
      expect(find.bySemanticsLabel(local), findsOneWidget);
      expect(find.text(local), findsNothing);

      // Pointer.
      final mouse = await t.createGesture(kind: PointerDeviceKind.mouse);
      await mouse.addPointer(location: Offset.zero);
      await mouse.moveTo(t.getCenter(icon(LineIconGlyph.cloudOff)));
      await t.pumpAndSettle();
      expect(find.text(local), findsOneWidget);
      await mouse.removePointer();
      await t.pumpAndSettle();
      expect(find.text(local), findsNothing);

      // Touch.
      await t.tap(icon(LineIconGlyph.userCheck));
      await t.pumpAndSettle();
      expect(
        find.textContaining('An officer signs each report'),
        findsOneWidget,
      );
      semantics.dispose();
    });

    testWidgets('an active agreement keeps both transactions', (t) async {
      await pumpCard(t, width: 360, role: 'requester', status: 'active');
      expect(find.byType(NodeAgreementTxLink), findsNWidgets(2));
      expect(find.byType(NodeHashCopyRow), findsNWidgets(3));
      expect(find.text('Cancel by mutual consent'), findsOneWidget);
    });

    testWidgets('a suspended proposal says why and offers no decision',
        (t) async {
      await pumpCard(t, width: 360, suspended: true, open: false);
      expect(find.text('Suspended'), findsOneWidget);
      expect(find.textContaining('pairing with this partner'), findsOneWidget);
      expect(find.text('Needs your decision'), findsNothing);
      expect(find.byType(PrimaryButton), findsNothing);
    });

    testWidgets('warnings stay above the decision', (t) async {
      await pumpCard(
        t,
        width: 420,
        termsMismatch: 'max_runs differs',
        cancelRequestedBy: ['0x1111111111111111111111111111111111111111'],
        open: false,
      );
      final notes = find.byType(InlineNote);
      expect(notes, findsNWidgets(2));
      expect(
        t.getRect(notes.last).bottom,
        lessThan(t.getRect(find.byType(PrimaryButton)).top),
      );
    });

    testWidgets('only an officer is asked to decide', (t) async {
      await pumpCard(t, width: 420, officer: false, open: false);
      expect(find.text('Needs your decision'), findsNothing);
      expect(find.text('Proposed'), findsOneWidget);
      expect(find.byType(PrimaryButton), findsNothing);
    });
  });
}
