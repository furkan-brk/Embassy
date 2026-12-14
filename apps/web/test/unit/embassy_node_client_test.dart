// Embassy node dashboard client (F-UI-01..03): SSE framing and reconnect,
// login message check, wallet sign-in, local EIP-712 digest check, routing.
import 'dart:async';
import 'dart:convert';
import 'dart:io';

import 'package:agent_tale_embassy_ui/agent_tale_embassy_ui.dart';
import 'package:flutter_test/flutter_test.dart';
import 'package:http/http.dart' as http;
import 'package:http/testing.dart';

class FakeWallet implements NodeWallet {
  FakeWallet({this.address = '0xAbC0000000000000000000000000000000000001'});
  final String? address;
  String? signedMessage;
  int? chain = kMonadTestnetChainId;
  bool switched = false;

  @override
  Future<String?> connect() async => address;
  @override
  Future<String?> personalSign(String message) async {
    signedMessage = message;
    return '0xsig';
  }

  @override
  Future<String?> signTypedData(String json, {String? signer}) async => '0xtd';
  @override
  Future<int?> chainId() async => chain;
  @override
  Future<void> switchToMonad() async {
    switched = true;
    chain = kMonadTestnetChainId;
  }
}

String jwtWithRole(String role) {
  String b(Object o) =>
      base64Url.encode(utf8.encode(jsonEncode(o))).replaceAll('=', '');
  return '${b({'alg': 'HS256'})}.${b({'role': role})}.sig';
}

const node = '0x9999999999999999999999999999999999999999';

String loginMessage(String wallet, String nonce, String issued) =>
    'Agent Tale Embassy login\nNode: $node\nWallet: ${wallet.toLowerCase()}'
    '\nNonce: $nonce\nIssued: $issued';

void main() {
  group('embedded node origin', () {
    test('accepts only a complete HTTPS origin', () {
      expect(
        nodeOrigin(' https://NODE.example:8443/ '),
        'https://node.example:8443',
      );
      expect(nodeOrigin('https://localhost:8444'), 'https://localhost:8444');
      expect(nodeOrigin('https://[::1]:8443'), 'https://[::1]:8443');
      for (final invalid in [
        '',
        '/embassy',
        '//localhost:8443',
        'http://localhost:8443',
        'https://',
        'https://node:0',
        'https://node:99999',
        'https://user:pass@node',
        'https://node/api/v1',
        'https://node?auth=something',
        'https://node/#token',
        'https://bad host',
        r'https://node\evil',
      ]) {
        expect(nodeOrigin(invalid), isNull, reason: invalid);
      }
    });

    test('HTML and unrelated JSON never start the setup wizard', () async {
      for (final body in [
        '<html>Agent Tale</html>',
        '{}',
        '{"state":"other"}',
      ]) {
        final api = NodeApi(
          baseUrl: 'https://node.test',
          client: MockClient((_) async => http.Response(body, 200)),
        );
        expect((await api.setupStatus()).error?.code, NodeApi.badResponse);
        api.close();
      }
    });
  });

  group('SseParser', () {
    test('frames across arbitrary chunk splits and line endings', () {
      final p = SseParser();
      final frames = [
        ...p.add(': heartbeat\n\nid: 7\nevent: run.fin'),
        ...p.add('ished\r\ndata: {"a":1}\r\n\r'),
        ...p.add('\ndata: x\ndata: y\n\nretry: 1500\n'),
      ];
      expect(frames, hasLength(2));
      expect(frames[0].id, '7');
      expect(frames[0].event, 'run.finished');
      expect(frames[0].data, '{"a":1}');
      expect(frames[1].event, 'message');
      expect(frames[1].data, 'x\ny');
      expect(frames[1].id, isNull);
      expect(p.retryMs, 1500);
      expect(p.retry, const Duration(seconds: 2));
    });
  });

  group('NodeEventStream', () {
    test('filters by type and resumes with Last-Event-ID', () async {
      final api = NodeApi(baseUrl: 'https://node.test')..token = 'tok';
      final seen = <Map<String, String>>[];
      var call = 0;
      Stream<List<int>> opener(Uri uri, Map<String, String> headers) {
        seen.add(headers);
        call++;
        if (call == 1) {
          return Stream.fromIterable([
            utf8.encode(
              'id: 4\nevent: run.turn\ndata: {"idx":4,"type":"run.turn"}\n\n',
            ),
            utf8.encode(
              'id: 5\nevent: agreement.status\ndata: {"idx":5,"type":"agreement.status","refs":{"agreement":"0xab"}}\n\n',
            ),
          ]);
        }
        // Second connection stays open (no busy reconnect loop).
        return StreamController<List<int>>().stream;
      }

      final s = NodeEventStream(
        api: api,
        types: {'agreement.status'},
        opener: opener,
        delay: (_) async {},
      );
      final got = <NodeEvent>[];
      final sub = s.events.listen(got.add);
      s.start();
      await pumpEventQueue();
      s.stop();
      await sub.cancel();

      expect(got.map((e) => e.type), ['agreement.status']);
      expect(got.single.refs['agreement'], '0xab');
      expect(seen.first['Authorization'], 'Bearer tok');
      expect(seen.first.containsKey('Last-Event-ID'), isFalse);
      expect(seen[1]['Last-Event-ID'], '5');
    });

    test('401 signs out instead of retrying', () async {
      final api = NodeApi(baseUrl: 'https://node.test')..token = 'tok';
      var unauthorized = 0;
      api.onUnauthorized = () => unauthorized++;
      var calls = 0;
      final s = NodeEventStream(
        api: api,
        opener: (_, __) {
          calls++;
          return Stream.error(const SseHttpError(401));
        },
        delay: (_) async {},
      );
      s.start();
      await pumpEventQueue();
      expect(calls, 1);
      expect(unauthorized, 1);
      expect(s.state.value, NodeStreamState.stopped);
    });
  });

  group('login message', () {
    const nonce = NodeNonce(
      nonce: 'n1',
      message: '',
      issuedAt: '2026-12-07T10:00:00Z',
    );
    const wallet = '0xAbC0000000000000000000000000000000000001';
    test('accepts the exact node text and returns the node address', () {
      expect(
        checkNodeLoginMessage(
          loginMessage(wallet, 'n1', nonce.issuedAt),
          wallet: wallet,
          nonce: nonce,
        ),
        node,
      );
    });
    test('rejects anything else', () {
      for (final m in [
        loginMessage(wallet, 'other', nonce.issuedAt),
        '${loginMessage(wallet, 'n1', nonce.issuedAt)}\nTransfer: all',
        loginMessage(
          '0x0000000000000000000000000000000000000002',
          'n1',
          nonce.issuedAt,
        ),
        'Please sign 0xdeadbeef',
      ]) {
        expect(
          checkNodeLoginMessage(m, wallet: wallet, nonce: nonce),
          isNull,
          reason: m,
        );
      }
    });
  });

  group('NodeSession', () {
    test('closing the panel cancels a pending signature challenge', () async {
      final waiting = Completer<http.Response>();
      final sent = Completer<void>();
      final w = FakeWallet();
      final api = NodeApi(
        baseUrl: 'https://node.test',
        client: MockClient((_) {
          sent.complete();
          return waiting.future;
        }),
      );
      final session = NodeSession(api: api, wallet: w);
      final pending = session.signIn();
      await sent.future;
      session.dispose();
      waiting.complete(http.Response('{}', 200));
      expect(await pending, isNull);
      expect(w.signedMessage, isNull);
      expect(api.onUnauthorized, isNull);
      expect(api.token, isNull);
      api.close();
    });

    test('a late refresh cannot reopen a signed-out session', () async {
      final waiting = Completer<http.Response>();
      final api = NodeApi(
        baseUrl: 'https://node.test',
        client: MockClient((_) => waiting.future),
      )..token = 'old';
      final session = NodeSession(api: api)..roles = {NodeRole.owner};
      final pending = session.refresh();
      session.signOut();
      waiting.complete(
        http.Response(
          jsonEncode({
            'token': jwtWithRole('owner'),
            'expiresAt': 1999000000000,
          }),
          200,
        ),
      );
      expect(await pending, isFalse);
      expect(session.signedIn, isFalse);
      expect(api.token, isNull);
      session.dispose();
      api.close();
    });

    test('a late 401 for a previous token leaves the new login intact',
        () async {
      final waiting = Completer<http.Response>();
      final api = NodeApi(
        baseUrl: 'https://node.test',
        client: MockClient((_) => waiting.future),
      )..token = 'old';
      final session = NodeSession(api: api)..roles = {NodeRole.officer};
      final pending = api.health();
      api.token = 'new';
      waiting.complete(http.Response('{}', 401));
      expect((await pending).statusCode, 401);
      expect(api.token, 'new');
      expect(session.signedIn, isTrue);
      session.dispose();
      api.close();
    });

    http.Client nodeServer({
      String? message,
      String role = 'owner,operator',
      int verifyStatus = 200,
    }) =>
        MockClient((req) async {
          final body = req.body.isEmpty ? {} : jsonDecode(req.body) as Map;
          switch (req.url.path) {
            case '/api/v1/auth/nonce':
              final w = body['walletAddress'] as String;
              return http.Response(
                jsonEncode({
                  'nonce': 'n1',
                  'message':
                      message ?? loginMessage(w, 'n1', '2026-12-07T10:00:00Z'),
                  'issuedAt': '2026-12-07T10:00:00Z',
                  'expiresAt': 0,
                }),
                200,
              );
            case '/api/v1/auth/verify':
              if (verifyStatus != 200) {
                return http.Response(
                  jsonEncode({
                    'code': 'AUTH_FAILED',
                    'message': 'no',
                    'next_step': 'retry',
                    'request_id': 'r1',
                  }),
                  verifyStatus,
                );
              }
              expect(body['signature'], '0xsig');
              return http.Response(
                jsonEncode({
                  'token': jwtWithRole(role),
                  'role': role,
                  'expiresAt': DateTime.now()
                      .add(const Duration(minutes: 30))
                      .millisecondsSinceEpoch,
                }),
                200,
              );
          }
          return http.Response('', 404);
        });

    test('signs the node text and lands on the role home', () async {
      final w = FakeWallet();
      final s = NodeSession(
        api: NodeApi(baseUrl: 'https://node.test', client: nodeServer()),
        wallet: w,
      );
      expect(await s.signIn(), isNull);
      expect(s.signedIn, isTrue);
      expect(s.roles, {NodeRole.owner, NodeRole.operator});
      expect(s.nodeAddress, node);
      expect(w.signedMessage, startsWith('Agent Tale Embassy login\n'));
      expect(nodeRedirect(s, '/login'), '/dashboard');
      s.signOut();
      expect(nodeRedirect(s, '/dashboard'), '/login');
      s.dispose();
    });

    test('refuses to sign an unexpected message', () async {
      final w = FakeWallet();
      final s = NodeSession(
        api: NodeApi(
          baseUrl: 'https://node.test',
          client: nodeServer(message: 'Send all funds'),
        ),
        wallet: w,
      );
      final err = await s.signIn();
      expect(err?.code, NodeLocalError.messageMismatch);
      expect(w.signedMessage, isNull);
      expect(s.signedIn, isFalse);
    });

    test('surfaces the node error body', () async {
      final s = NodeSession(
        api: NodeApi(
          baseUrl: 'https://node.test',
          client: nodeServer(verifyStatus: 401),
        ),
        wallet: FakeWallet(),
      );
      final err = await s.signIn();
      expect(err?.status, 401);
      expect(err?.code, 'AUTH_FAILED');
      expect(err?.nextStep, 'retry');
      expect(err?.requestId, 'r1');
    });

    test('no wallet → local error, no request', () async {
      final s = NodeSession(
        api: NodeApi(
          baseUrl: 'https://node.test',
          client: MockClient((_) async => fail('no call')),
        ),
        wallet: FakeWallet(address: null),
      );
      expect((await s.signIn())?.code, NodeLocalError.walletUnavailable);
    });
  });

  group('routing', () {
    NodeSession withRoles(Set<NodeRole> r) => NodeSession(
          api: NodeApi(
            baseUrl: 'x',
            client: MockClient((_) async => http.Response('', 500)),
          )..token = 't',
          wallet: FakeWallet(),
        )..roles = r;
    test('officer → agreements, auditor → audit, guarded routes bounce', () {
      final officer = withRoles({NodeRole.officer});
      final auditor = withRoles({NodeRole.auditor});
      expect(nodeRedirect(officer, '/login'), '/agreements');
      expect(nodeRedirect(officer, '/dashboard'), '/agreements');
      expect(nodeRedirect(officer, '/setup'), '/agreements');
      expect(nodeRedirect(auditor, '/login'), '/audit');
      expect(nodeRedirect(auditor, '/audit'), isNull);
      expect(parseNodeRoles('admin, Officer'), {
        NodeRole.operator,
        NodeRole.officer,
      });
      expect(nodeTokenRole(jwtWithRole('auditor')), 'auditor');
    });
  });

  group('NodeTypedData', () {
    final vectors = (jsonDecode(
      File(
        '../../contracts/test/vectors/eip712.json',
      ).readAsStringSync(),
    ) as Map)['vectors'] as List;
    final register = vectors.cast<Map>().firstWhere(
          (v) => v['name'] == 'register_node',
        );

    test('local digest equals the contract vector', () {
      final td = NodeTypedData.fromJson(register)!;
      expect(td.localDigest(), register['digest']);
      expect(td.digestMatches, isTrue);
      expect(jsonDecode(td.toWalletJson())['primaryType'], 'RegisterNode');
    });

    test('a node that changes a field cannot pass the check', () {
      final tampered = jsonDecode(jsonEncode(register)) as Map;
      (tampered['message'] as Map)['owner'] =
          '0x0000000000000000000000000000000000000bad';
      final td = NodeTypedData.fromJson(tampered)!;
      expect(td.digestMatches, isFalse);
    });

    test('malformed input', () {
      expect(NodeTypedData.fromJson({'domain': 1}), isNull);
    });
  });

  test('NodeError parses the gateway body', () {
    final e = NodeError.fromJson(
      403,
      {
        'code': 'ADMIN_CANNOT_APPROVE',
        'error': 'only officers',
        'next_step': 'ask an officer',
      },
      requestId: 'hdr',
    );
    expect(e.message, 'only officers');
    expect(e.requestId, 'hdr');
    expect(e.isTransport, isFalse);
  });

  test('NodeApi never throws on transport failure', () async {
    final api = NodeApi(
      baseUrl: 'https://node.test',
      client: MockClient((_) async => throw const SocketException('down')),
    );
    final r = await api.health();
    expect(r.ok, isFalse);
    expect(r.error!.isTransport, isTrue);
  });

  // Keep timers from leaking between tests.
  tearDownAll(() => Timer.run(() {}));
}
