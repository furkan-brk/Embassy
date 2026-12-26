// Node setup wizard, dashboard routing and tool import (F-UI-04..06).
import 'dart:async';
import 'dart:convert';
import 'dart:io';

import 'package:agent_tale_core/agent_tale_core.dart';
import 'package:agent_tale_embassy_ui/agent_tale_embassy_ui.dart';
import 'package:flutter/material.dart';
import 'package:flutter_test/flutter_test.dart';
import 'package:http/http.dart' as http;
import 'package:http/testing.dart';

class _Wallet implements NodeWallet {
  String? typedSigner;
  @override
  Future<String?> connect() async =>
      '0xEa9bE66dd378317ff0b0a322310E54383Ac8B759';
  @override
  Future<String?> personalSign(String m) async => null;
  @override
  Future<String?> signTypedData(String json, {String? signer}) async {
    typedSigner = signer;
    return '0xownersig';
  }

  @override
  Future<int?> chainId() async => kMonadTestnetChainId;
  @override
  Future<void> switchToMonad() async {}
}

Map registerVector() => ((jsonDecode(
      File('../../contracts/test/vectors/eip712.json').readAsStringSync(),
    ) as Map)['vectors'] as List)
        .cast<Map>()
        .firstWhere((v) => v['name'] == 'register_node');

class _Server {
  _Server(this.state);
  String state;
  bool unlocked = true;
  List<Map<String, Object>> tools = [];
  final requests = <http.Request>[];

  /// Answers to tool PATCHes and catalogue GETs, held until completed.
  Future<http.Response> Function(http.Request)? onPatch;
  Future<http.Response> Function()? onTools;

  Map<String, Object?> status() => {
        'state': state,
        'vaultUnlocked': unlocked,
        'registered': state == 'registered',
        'operatorAddr': '0x3762ec0df9ed163e5ffb7a7b2c60c0b14bf6be57',
      };

  http.Client client() => MockClient((req) async {
        requests.add(req);
        final p = req.url.path;
        if (req.method == 'PATCH' && onPatch != null) return onPatch!(req);
        if (p == '/api/v1/mcp/tools' && onTools != null) return onTools!();
        http.Response j(Object o, [int s = 200]) => http.Response(
              jsonEncode(o),
              s,
              headers: const {
                'content-type': 'application/json; charset=utf-8',
              },
            );
        switch (p) {
          case '/api/v1/setup/status':
            return j(status());
          case '/api/v1/setup/init':
            state = 'locked';
            return j(status());
          case '/api/v1/setup/keys':
            state = 'keys_ready';
            return j(status());
          case '/api/v1/setup/owner-typed-data':
            return j(registerVector());
          case '/api/v1/setup/register':
            state = 'registering';
            return j(status());
          case '/api/v1/mcp/tools':
            return j({'tools': tools, 'services': [], 'pending_all': {}});
          case '/api/v1/mcp/services/import':
            return j({
              'mode': 'import',
              'service_id': 'crm',
              'preview_id': 'pv1',
              'base_uri': 'https://crm.local',
              'report': {
                'skipped': [
                  {'where': 'webhooks', 'reason': 'not supported'},
                ],
              },
              'operations': [
                {
                  'name': 'listOrders',
                  'method': 'GET',
                  'path': '/orders',
                  'suggested_class': 'internal',
                },
                {
                  'name': 'getCustomer',
                  'method': 'GET',
                  'path': '/customers/{id}',
                  'suggested_class': 'confidential',
                },
              ],
            });
          case '/api/v1/mcp/services/import/confirm':
            return j({
              'service_id': 'crm',
              'applied': ['listOrders'],
              'tools': 1,
            });
        }
        return j({'code': 'FORBIDDEN_ROUTE'}, 403);
      });
}

Future<(NodeSession, _Wallet)> _pumpScreen(
  WidgetTester t,
  _Server server,
  Widget screen, {
  Set<NodeRole> roles = const {},
}) async {
  t.view.physicalSize = const Size(1400, 3000);
  t.view.devicePixelRatio = 1;
  addTearDown(t.view.reset);
  final w = _Wallet();
  final api = NodeApi(baseUrl: 'https://node.test', client: server.client());
  final session = NodeSession(api: api, wallet: w)..roles = roles;
  final events =
      NodeEventStream(api: api, opener: (_, __) => const Stream.empty());
  await t.pumpWidget(
    MaterialApp(
      localizationsDelegates: AppLocalizations.localizationsDelegates,
      supportedLocales: AppLocalizations.supportedLocales,
      home: Scaffold(
        body: NodeScope(session: session, events: events, child: screen),
      ),
    ),
  );
  await t.pumpAndSettle();
  return (session, w);
}

void main() {
  group('setup state → step', () {
    SetupStatus s(SetupState st, {bool unlocked = true}) =>
        SetupStatus(state: st, vaultUnlocked: unlocked);
    test('maps every state', () {
      expect(nodeSetupStep(s(SetupState.uninitialized)), 0);
      expect(nodeSetupStep(s(SetupState.locked)), 1);
      expect(nodeSetupStep(s(SetupState.keysReady)), 2);
      expect(nodeSetupStep(s(SetupState.registering)), 3);
      expect(nodeSetupStep(s(SetupState.registered)), 4);
      expect(
        nodeSetupNeedsUnlock(s(SetupState.keysReady, unlocked: false)),
        isTrue,
      );
      expect(
        nodeSetupNeedsUnlock(s(SetupState.uninitialized, unlocked: false)),
        isFalse,
      );
      expect(
        nodeSetupNeedsUnlock(s(SetupState.registered, unlocked: false)),
        isFalse,
      );
    });
  });

  group('routing', () {
    NodeSession signed(Set<NodeRole> r) => NodeSession(
          api: NodeApi(
            baseUrl: 'x',
            client: MockClient((_) async => http.Response('', 500)),
          )..token = 't',
          wallet: _Wallet(),
        )..roles = r;
    test('setup is open while signed out; tools only for operators', () {
      final out = NodeSession(
        api: NodeApi(
          baseUrl: 'x',
          client: MockClient((_) async => http.Response('', 500)),
        ),
        wallet: _Wallet(),
      );
      expect(nodeRedirect(out, '/setup'), isNull);
      expect(nodeRedirect(out, '/tools'), '/login');
      expect(nodeRedirect(signed({NodeRole.operator}), '/tools'), isNull);
      expect(nodeRedirect(signed({NodeRole.owner}), '/tools'), '/dashboard');
      expect(nodeRedirect(signed({NodeRole.officer}), '/runs'), isNull);
      expect(nodeRedirect(signed({NodeRole.auditor}), '/dashboard'), '/audit');
    });
  });

  group('models', () {
    test('catalogue with pending diffs and tool entries', () {
      final c = NodeToolCatalog.fromJson({
        'tools': [
          {
            'id': 'a',
            'name': 'a',
            'data_class': 'confidential',
            'agent_enabled': true,
          },
        ],
        'services': [
          {'id': 'crm'},
        ],
        'pending_all': {
          'crm': {
            'id': 'd1',
            'service': 'crm',
            'changes': [
              {'kind': 'added'},
              {'kind': 'added'},
              {'kind': 'removed'},
            ],
          },
        },
      });
      expect(c.tools.single.confidential, isTrue);
      expect(c.services, ['crm']);
      expect((c.pending.single.added, c.pending.single.removed), (2, 1));
    });
    test('tool test and args', () {
      final r = NodeToolTest.fromJson({
        'ok': true,
        'status': 200,
        'masked': ['a', 'b'],
        'preview': '{}',
      });
      expect(r.masked, 2);
      expect(parseToolArgs(''), isEmpty);
      expect(parseToolArgs('{"id": 3}'), {'id': 3});
      expect(parseToolArgs('[1]'), isNull);
      expect(parseToolArgs('{oops'), isNull);
    });
    test('audit page', () {
      final p = NodeAuditPage.fromJson({
        'entries': [
          {
            'idx': 3,
            'ts': 1765100000000,
            'event_type': 'TOOL_TESTED',
            'actor': '0xab',
            'payload_refs': {'tool': 'a'},
          },
        ],
        'total': 1,
        'integrity': 'hash_chained',
        'next_after': 3,
      });
      expect(p.hashChained, isTrue);
      expect(p.entries.single.refs['tool'], 'a');
      expect(p.entries.single.ts!.year, greaterThan(2020));
      expect(p.nextAfter, 3);
    });
  });

  test('tool PATCH uses the gateway snake_case fields', () async {
    late Map body;
    final api = NodeApi(
      baseUrl: 'https://n',
      client: MockClient((req) async {
        body = jsonDecode(req.body) as Map;
        expect(req.method, 'PATCH');
        expect(req.url.path, '/api/v1/mcp/tools/get%20x');
        return http.Response(jsonEncode({'id': 'get x', 'name': 'get x'}), 200);
      }),
    );
    final r =
        await api.updateTool('get x', dataClass: 'public', agentEnabled: true);
    expect(r.ok, isTrue);
    expect(body, {'data_class': 'public', 'agent_enabled': true});
  });

  test('a 2xx the client cannot read is not "unreachable"', () async {
    final api = NodeApi(
      baseUrl: 'https://n',
      client: MockClient((_) async => http.Response('{"tools": 5}', 200)),
    );
    final r = await api.setupOwnerTypedData('0xab');
    expect(r.error!.code, NodeApi.badResponse);
    expect(r.error!.isTransport, isFalse);
  });

  testWidgets('setup: passphrase rules, then vault and keys', (t) async {
    final server = _Server('uninitialized');
    await _pumpScreen(t, server, const NodeSetupScreen());
    final fields = find.byType(TextField);
    await t.enterText(fields.at(0), 'short');
    await t.tap(find.text('Create vault'));
    await t.pumpAndSettle();
    expect(find.text('Use at least 12 characters.'), findsOneWidget);

    await t.enterText(fields.at(0), 'correct horse battery');
    await t.enterText(fields.at(1), 'correct horse batterx');
    await t.tap(find.text('Create vault'));
    await t.pumpAndSettle();
    expect(find.text('The two passphrases differ.'), findsOneWidget);

    await t.enterText(fields.at(1), 'correct horse battery');
    await t.tap(find.text('Create vault'));
    await t.pumpAndSettle();
    final init =
        server.requests.firstWhere((r) => r.url.path.endsWith('/init'));
    expect(jsonDecode(init.body), {'passphrase': 'correct horse battery'});
    expect(find.text('Create keys'), findsOneWidget);

    await t.tap(find.text('Create keys'));
    await t.pumpAndSettle();
    expect(find.text('Connect owner wallet'), findsOneWidget);
  });

  testWidgets('setup: owner signs the reviewed RegisterNode and registers',
      (t) async {
    final server = _Server('keys_ready');
    final (_, wallet) = await _pumpScreen(t, server, const NodeSetupScreen());
    await t.tap(find.text('Connect owner wallet'));
    await t.pumpAndSettle();
    final fields = find.byType(TextField);
    await t.enterText(fields.at(0), 'Acme node');
    await t.enterText(fields.at(1), 'https://acme.example:8098');
    await t.pumpAndSettle();
    await t.tap(find.text('Review and sign registration'));
    // The register button spins behind the sheet; pump frames.
    for (var i = 0; i < 10; i++) {
      await t.pump(const Duration(milliseconds: 100));
    }
    expect(find.text('Digest matches the node'), findsOneWidget);
    await t.tap(find.text('Sign with wallet'));
    // The registering step animates; pump frames instead of settling.
    for (var i = 0; i < 5; i++) {
      await t.pump(const Duration(milliseconds: 100));
    }

    expect(wallet.typedSigner, '0xea9be66dd378317ff0b0a322310e54383ac8b759');
    final reg =
        server.requests.firstWhere((r) => r.url.path.endsWith('/register'));
    expect(jsonDecode(reg.body), {
      'owner': '0xea9be66dd378317ff0b0a322310e54383ac8b759',
      'displayName': 'Acme node',
      'blobEndpoint': 'https://acme.example:8098',
      'deadline': 1798761600,
      'ownerSig': '0xownersig',
    });
    // Registering polls; stop it before the test ends.
    server.state = 'registered';
    await t.pump(const Duration(seconds: 4));
    for (var i = 0; i < 5; i++) {
      await t.pump(const Duration(milliseconds: 100));
    }
    expect(find.text('Go to sign-in'), findsOneWidget);
  });

  testWidgets('catalogue searches locally and mounts only visible matches',
      (t) async {
    final server = _Server('registered')
      ..tools = [
        for (var i = 0; i < 500; i++)
          {
            'id': 'crm/$i',
            'name': 'customer$i',
            'service': 'crm',
            'description': i == 499 ? 'İstanbul' : 'Ankara',
            'method': 'GET',
            'path': '/orders',
          },
      ];
    await _pumpScreen(
      t,
      server,
      const NodeToolsScreen(),
      roles: const {NodeRole.operator},
    );
    // The page opens on the catalogue; the import form waits for its button.
    expect(find.text('Preview import'), findsNothing);
    expect(find.text('Import OpenAPI'), findsNothing);
    expect(find.text('Discover in network'), findsNothing);
    expect(find.text('Close'), findsNothing);

    expect(find.text('customer499'), findsNothing);
    expect(find.textContaining('500 tools'), findsNothing);
    final searchField = find.descendant(
      of: find.byType(NodeSearchField),
      matching: find.byType(TextField),
    );
    await t.enterText(searchField, 'istanbul get /orders');
    await t.pumpAndSettle();
    expect(find.text('customer499'), findsOneWidget);
    expect(find.text('1 / 500 tools'), findsOneWidget);
    await t.enterText(searchField, 'no result');
    await t.pumpAndSettle();
    expect(find.text('0 / 500 tools'), findsOneWidget);
    await t.tap(find.text('Clear'));
    await t.pumpAndSettle();
    expect(find.textContaining('500 tools'), findsNothing);
    expect(server.requests, hasLength(1));
  });

  testWidgets('tools: preview, pick operations and classes, confirm',
      (t) async {
    final server = _Server('registered');
    await _pumpScreen(
      t,
      server,
      const NodeToolsScreen(),
      roles: const {NodeRole.operator},
    );
    await t.tap(find.widgetWithText(PrimaryButton, 'Import a service'));
    await t.pumpAndSettle();
    final specUrlField = find.byType(TextField).at(0);
    final baseUriField = find.byType(TextField).at(1);
    final pasteSpecField = find.byType(TextField).at(2);
    final specUrlRect = t.getRect(specUrlField);
    final baseUriRect = t.getRect(baseUriField);
    final pasteSpecRect = t.getRect(pasteSpecField);
    expect(specUrlRect.width, lessThanOrEqualTo(400));
    expect(baseUriRect.width, lessThanOrEqualTo(400));
    expect(pasteSpecRect.width, lessThanOrEqualTo(720));
    expect(specUrlRect.top, closeTo(baseUriRect.top, 2));
    expect(find.text('Import OpenAPI'), findsNothing);
    expect(find.text('Discover in network'), findsNothing);
    expect(find.text('Close'), findsOneWidget);

    await t.enterText(specUrlField, 'https://crm.local/openapi.json');
    await t.enterText(baseUriField, 'https://crm.local');
    await t.pumpAndSettle();
    await t.tap(find.text('Preview import'));
    await t.pumpAndSettle();
    expect(find.text('listOrders'), findsOneWidget);
    expect(find.textContaining('webhooks — not supported'), findsOneWidget);

    // Drop getCustomer, keep listOrders.
    final toggles = find.descendant(
      of: find.byType(NodeImportPreview),
      matching: find.byType(ToggleSwitch),
    );
    await t.tap(toggles.at(1));
    await t.pumpAndSettle();
    await t.tap(find.text('Import 1 tools'));
    await t.pumpAndSettle();

    final confirm =
        server.requests.firstWhere((r) => r.url.path.endsWith('/confirm'));
    expect(jsonDecode(confirm.body), {
      'preview_id': 'pv1',
      'operations': ['listOrders'],
      'classes': {'listOrders': 'internal'},
    });
    expect(find.text('1 tools imported.'), findsOneWidget);
    expect(find.text('Preview import'), findsNothing);
  });

  group('catalogue edits show before the node answers', () {
    Map<String, Object> tool(
      String id, {
      bool agent = false,
      String cls = 'internal',
    }) =>
        {
          'id': id,
          'name': id,
          'service': 'crm',
          'data_class': cls,
          'agent_enabled': agent,
        };
    http.Response json(Object o, [int s = 200]) => http.Response(
          jsonEncode(o),
          s,
          headers: const {'content-type': 'application/json; charset=utf-8'},
        );

    late _Server server;
    late List<(Map, Completer<http.Response>)> patches;
    Iterable<http.Request> gets() =>
        server.requests.where((r) => r.method == 'GET');
    bool on(WidgetTester t, [int i = 0]) =>
        t.widget<ToggleSwitch>(find.byType(ToggleSwitch).at(i)).value;
    Future<void> tapSwitch(WidgetTester t, [int i = 0]) async {
      await t.tap(find.byType(ToggleSwitch).at(i));
      await t.pump();
    }

    Future<void> answer(WidgetTester t, int i, http.Response r) async {
      patches[i].$2.complete(r);
      await t.pumpAndSettle();
    }

    Future<void> open(WidgetTester t, List<Map<String, Object>> tools) async {
      patches = [];
      server = _Server('registered')
        ..tools = tools
        ..onPatch = (req) {
          final c = Completer<http.Response>();
          patches.add((jsonDecode(req.body) as Map, c));
          return c.future;
        };
      await _pumpScreen(
        t,
        server,
        const NodeToolsScreen(),
        roles: const {NodeRole.operator},
      );
    }

    testWidgets('switch flips at once and saves without a reload', (t) async {
      await open(t, [tool('a')]);
      await tapSwitch(t);
      expect(on(t), isTrue);
      expect(find.text('Allowed'), findsOneWidget);
      expect(patches.single.$1, {'agent_enabled': true});
      await answer(t, 0, json(tool('a', agent: true)));
      expect(on(t), isTrue);
      expect(gets(), hasLength(1));
    });

    testWidgets('Test opens the dialog on a wide screen too', (t) async {
      await open(t, [tool('a')]);
      await t.tap(find.text('Test'));
      await t.pumpAndSettle();
      expect(find.byType(NodeModalDialog), findsOneWidget);
      expect(find.byType(NodeToolTestForm), findsOneWidget);
    });

    testWidgets('a failed save goes back, says so and reloads', (t) async {
      await open(t, [tool('a')]);
      await tapSwitch(t);
      await answer(t, 0, json({'code': 'INTERNAL'}, 500));
      expect(on(t), isFalse);
      expect(find.byType(SnackBar), findsOneWidget);
      expect(gets(), hasLength(2));
      await tapSwitch(t);
      await answer(t, 1, json(tool('a', agent: true)));
      expect(on(t), isTrue);
    });

    testWidgets('a failed reload after a failed save keeps the list',
        (t) async {
      await open(t, [tool('a')]);
      server.onTools = () async => json({'code': 'INTERNAL'}, 500);
      await tapSwitch(t);
      await answer(t, 0, json({'code': 'INTERNAL'}, 500));
      expect(on(t), isFalse);
      expect(find.byType(SnackBar), findsOneWidget);
    });

    testWidgets('quick clicks are sent in order, only the last one waits',
        (t) async {
      await open(t, [tool('a'), tool('b')]);
      await tapSwitch(t);
      await tapSwitch(t);
      expect(on(t), isFalse);
      await tapSwitch(t, 1); // Another tool does not wait.
      expect(patches, hasLength(2));
      await answer(t, 0, json(tool('a', agent: true)));
      expect(on(t), isFalse);
      expect(patches, hasLength(3));
      expect(patches[2].$1, {'agent_enabled': false});
      await tapSwitch(t);
      await tapSwitch(t);
      await answer(t, 2, json(tool('a')));
      expect(on(t), isFalse);
      expect(patches, hasLength(3)); // Back to the saved value: nothing sent.
      await answer(t, 1, json(tool('b', agent: true)));
      expect(on(t, 1), isTrue);
    });

    testWidgets('a refresh that started before the save cannot undo it',
        (t) async {
      await open(t, [tool('a')]);
      final stale = Completer<http.Response>();
      server.onTools = () => stale.future;
      await tapSwitch(t);
      await t.tap(find.text('Refresh'));
      await t.pump();
      await answer(t, 0, json(tool('a', agent: true)));
      server.onTools = () async => json({
            'tools': [tool('a', agent: true)],
          });
      stale.complete(
        json({
          'tools': [tool('a')],
        }),
      );
      await t.pump();
      expect(on(t), isTrue);
      await t.pumpAndSettle();
      expect(on(t), isTrue);
      expect(gets(), hasLength(3));
    });

    testWidgets('a queued choice is still sent after leaving the page',
        (t) async {
      await open(t, [tool('a')]);
      await tapSwitch(t);
      await tapSwitch(t);
      await t.pumpWidget(const SizedBox());
      await answer(t, 0, json(tool('a', agent: true)));
      expect(patches[1].$1, {'agent_enabled': false});
      await answer(t, 1, json(tool('a')));
      expect(t.takeException(), isNull);
    });

    testWidgets('Confidential takes the tool from agents at once', (t) async {
      await open(t, [tool('a', agent: true)]);
      t
          .widget<NodeDataClassDropdown>(find.byType(NodeDataClassDropdown))
          .onChanged!('confidential');
      await t.pump();
      expect(on(t), isFalse);
      expect(
        t.widget<ToggleSwitch>(find.byType(ToggleSwitch)).onChanged,
        isNull,
      );
      expect(find.text('Blocked'), findsOneWidget);
      await answer(t, 0, json(tool('a', cls: 'confidential')));
      expect(on(t), isFalse);
      expect(gets(), hasLength(1));
    });
  });
}
