// "Continue with Google": the wallet the panel signs with, and the login
// screen around it.
import 'dart:convert';

import 'package:agent_tale_core/agent_tale_core.dart';
import 'package:agent_tale_embassy_ui/agent_tale_embassy_ui.dart';
import 'package:flutter/material.dart';
import 'package:flutter_test/flutter_test.dart';
import 'package:google_fonts/google_fonts.dart';
import 'package:http/http.dart' as http;
import 'package:http/testing.dart';

const _google = '0x00000000000000000000000000000000000000aa';
const _node = '0x9999999999999999999999999999999999999999';

class _Browser implements NodeWallet {
  final calls = <String>[];
  @override
  Future<String?> connect() async {
    calls.add('connect');
    return '0x00000000000000000000000000000000000000bb';
  }

  @override
  Future<String?> personalSign(String message) async {
    calls.add('personalSign');
    return '0xbrowser';
  }

  @override
  Future<String?> signTypedData(String json, {String? signer}) async {
    calls.add('signTypedData');
    return '0xbrowser';
  }

  @override
  Future<int?> chainId() async => 1;
  @override
  Future<void> switchToMonad() async => calls.add('switch');
}

String _jwt(Map<String, Object> claims) {
  String b(Object o) =>
      base64Url.encode(utf8.encode(jsonEncode(o))).replaceAll('=', '');
  return '${b({'alg': 'HS256'})}.${b(claims)}.sig';
}

void main() {
  setUpAll(() => GoogleFonts.config.allowRuntimeFetching = false);

  late List<http.Request> requests;
  late bool serverDown;
  late DateTime now;
  late MemoryKvBackend kv;
  late _Browser browser;

  setUp(() {
    requests = [];
    serverDown = false;
    now = DateTime(2026, 12, 31, 12);
    kv = MemoryKvBackend();
    browser = _Browser();
  });

  GoogleNodeWallet wallet({String? platformToken}) => GoogleNodeWallet(
        apiUrl: 'https://api.example/',
        browser: browser,
        storage: kv,
        clock: () => now,
        platformToken: () => platformToken,
        client: MockClient((r) async {
          requests.add(r);
          if (serverDown) return http.Response('{"error":"x"}', 502);
          return http.Response(
            jsonEncode(
              r.url.path.endsWith('/session')
                  ? {'token': 't1', 'address': _google, 'expires_in': 28800}
                  : {'signature': '0xgoogle'},
            ),
            200,
          );
        }),
      );

  test('signs with the Google wallet once it is open', () async {
    final w = wallet();
    expect(await w.connect(), isNot(_google));
    expect(await w.open('id-token'), isNull);
    expect(
      requests.last.url.toString(),
      'https://api.example/api/v1/auth/embassy/session',
    );
    expect(jsonDecode(requests.last.body), {'id_token': 'id-token'});

    browser.calls.clear();
    expect(await w.connect(), _google);
    expect(await w.chainId(), kMonadTestnetChainId);
    await w.switchToMonad();
    expect(await w.personalSign('hello'), '0xgoogle');
    expect(
      jsonDecode(requests.last.body),
      {'token': 't1', 'message': 'hello'},
    );
    expect(await w.signTypedData('{"a":1}', signer: _google), '0xgoogle');
    expect(jsonDecode(requests.last.body), {
      'token': 't1',
      'typed_data': {'a': 1},
    });
    expect(browser.calls, isEmpty);
  });

  test('never signs for another address', () async {
    final w = wallet();
    await w.open('id-token');
    final before = requests.length;
    expect(await w.signTypedData('{}', signer: _node), isNull);
    expect(requests, hasLength(before));
  });

  test('survives a reload in the tab, until it expires or is closed', () async {
    await wallet().open('id-token');
    expect(wallet().address, _google);
    now = now.add(const Duration(hours: 9));
    expect(wallet().active, isFalse);
    now = now.subtract(const Duration(hours: 9));
    wallet().clear();
    expect(wallet().active, isFalse);
  });

  test('a server that does not answer is not a cancelled signature', () async {
    final w = wallet();
    serverDown = true;
    expect((await w.open('id-token'))?.code, NodeLocalError.googleWallet);
    expect(missingSignature(w).code, NodeLocalError.signCancelled);
    serverDown = false;
    await w.open('id-token');
    serverDown = true;
    expect(await w.personalSign('x'), isNull);
    expect(missingSignature(w).code, NodeLocalError.googleSignature);
  });

  test('inside Agent Tale only a Google account has one', () async {
    final token = _jwt({'wallet': 'google:1'});
    expect(wallet().hasPlatformAccount, isFalse);
    expect(
      wallet(platformToken: _jwt({'wallet': _node})).hasPlatformAccount,
      isFalse,
    );
    final w = wallet(platformToken: token);
    expect(w.hasPlatformAccount, isTrue);
    await w.open();
    expect(requests.last.headers['Authorization'], 'Bearer $token');
    expect(requests.last.body, '{}');
  });

  Future<NodeSession> pumpLogin(
    WidgetTester t,
    GoogleNodeWallet w, {
    required bool hasRole,
  }) async {
    final api = NodeApi(
      baseUrl: 'https://node.example',
      client: MockClient((r) async {
        final body = switch (r.url.path) {
          final p when p.endsWith('/setup/status') => {
              'state': 'registered',
              'vaultUnlocked': true,
            },
          final p when p.contains('/nonce') => {
              'nonce': 'ab' * 16,
              'issuedAt': '2026-12-31T12:00:00Z',
              'message': 'Agent Tale Embassy login\nNode: $_node\n'
                  'Wallet: $_google\nNonce: ${'ab' * 16}\n'
                  'Issued: 2026-12-31T12:00:00Z',
            },
          _ => {
              'token': _jwt({'role': 'officer'}),
              'role': 'officer',
              'expiresAt': DateTime.utc(2099).millisecondsSinceEpoch,
            },
        };
        if (r.url.path.endsWith('/verify') && !hasRole) {
          return http.Response('{"code":"FORBIDDEN"}', 403);
        }
        return http.Response(jsonEncode(body), 200);
      }),
    );
    final session = NodeSession(
      api: api,
      wallet: w,
      storage: MemoryNodeSessionStorage(),
    );
    await t.binding.setSurfaceSize(const Size(900, 1400));
    await t.pumpWidget(
      MaterialApp(
        scaffoldMessengerKey: SnackBarService.messengerKey,
        localizationsDelegates: AppLocalizations.localizationsDelegates,
        supportedLocales: AppLocalizations.supportedLocales,
        locale: const Locale('tr'),
        home: NodeScope(
          session: session,
          events: NodeEventStream(api: api),
          child: const Scaffold(body: NodeLoginScreen()),
        ),
      ),
    );
    await t.pumpAndSettle();
    return session;
  }

  testWidgets('one click opens the wallet and signs in', (t) async {
    final w = wallet(platformToken: _jwt({'wallet': 'google:1'}));
    final session = await pumpLogin(t, w, hasRole: true);
    // The browser wallet is on another network; that must not block Google.
    await t.tap(find.text('Google ile devam et'));
    await t.pump(const Duration(seconds: 1));
    await t.pump(const Duration(seconds: 1));
    expect(session.signedIn, isTrue);
    expect(session.address, _google);
    session.signOut();
    expect(w.active, isFalse, reason: 'signing out closes the Google wallet');
    await t.pumpWidget(const SizedBox());
  });

  testWidgets('a wallet without a role shows its address', (t) async {
    final w = wallet(platformToken: _jwt({'wallet': 'google:1'}));
    final session = await pumpLogin(t, w, hasRole: false);
    await t.tap(find.text('Google ile devam et'));
    await t.pump(const Duration(seconds: 1));
    await t.pump(const Duration(seconds: 1));
    expect(session.signedIn, isFalse);
    expect(find.text(_google), findsOneWidget);
    await t.pump(const Duration(seconds: 12));
    await t.pumpAndSettle();
  });

  testWidgets('no Google button without a Google account', (t) async {
    await pumpLogin(t, wallet(), hasRole: true);
    expect(find.text('Google ile devam et'), findsNothing);
  });
}
