// Node agreements (F-UI-07..11): hashes checked on this device agree with
// the Go node, the propose review checks, and the signed Officer decision.
import 'dart:convert';

import 'package:agent_tale_core/agent_tale_core.dart';
import 'package:agent_tale_embassy_ui/agent_tale_embassy_ui.dart';
import 'package:flutter/material.dart';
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
  String? signed;
  @override
  Future<String?> connect() async =>
      '0x9999999999999999999999999999999999999999';
  @override
  Future<String?> personalSign(String m) async => null;
  @override
  Future<String?> signTypedData(String json, {String? signer}) async {
    signed = json;
    return '0xofficersig';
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
}
