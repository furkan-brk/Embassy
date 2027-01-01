import 'dart:convert';

import 'package:agent_tale_core/agent_tale_core.dart';
import 'package:agent_tale_embassy_ui/agent_tale_embassy_ui.dart';
import 'package:agent_tale_embassy_ui/view/screen/node/settings/node_external_screen.dart';
import 'package:flutter/material.dart';
import 'package:flutter_test/flutter_test.dart';
import 'package:google_fonts/google_fonts.dart';
import 'package:http/http.dart' as http;
import 'package:http/testing.dart';

void main() {
  testWidgets('A pairing link survives login and a review requires a tap',
      (t) async {
    GoogleFonts.config.allowRuntimeFetching = false;
    await t.binding.setSurfaceSize(const Size(390, 850));
    addTearDown(() => t.binding.setSurfaceSize(null));
    final requests = <String>[];
    final api = NodeApi(
      baseUrl: 'https://node.test',
      client: MockClient((req) async {
        if (req.url.path != '/api/v1/external-mcp') {
          return http.Response('{}', 503);
        }
        final b = jsonDecode(req.body) as Map<String, dynamic>;
        final op = b['op'] as String;
        requests.add(op);
        return http.Response(
          jsonEncode(
            op == 'view'
                ? {
                    'device': {
                      'Client': 'codex',
                      'Grants': '[]',
                      'ChallengeUntil': 1540,
                    },
                    'choices': {
                      'read': 'Read',
                      'write': 'Write',
                      'tool:wms:get_stock:h:internal': 'wms / get_stock',
                    },
                    'tools': {
                      'tool:wms:get_stock:h:internal': {'name': 'get_stock'},
                    },
                    'code': 'abcdef12',
                    'now': 1000,
                  }
                : {
                    'state': op == 'reject' ? 'rejected' : 'pending',
                    'client': 'codex',
                    'action': {
                      'name': 'decideReport',
                      'args': {'id': 'r1', 'decision': 'approve'},
                    },
                  },
          ),
          200,
        );
      }),
    );
    final session = NodeSession(api: api);
    final stream = NodeEventStream(api: api);
    final router = buildNodeRouter(session);
    addTearDown(() {
      router.dispose();
      stream.dispose();
      session.dispose();
      api.close();
    });
    const id = '11111111111111111111111111111111';
    const link = '/external/pair/$id?code=abcdef12';
    router.go(link);
    await t.pumpWidget(
      MaterialApp.router(
        theme: NodeDesign.themeFor(AppColors.dark),
        locale: const Locale('en'),
        localizationsDelegates: AppLocalizations.localizationsDelegates,
        supportedLocales: AppLocalizations.supportedLocales,
        routerConfig: router,
        builder: (_, child) => NodeScope(
          session: session,
          events: stream,
          child: NodeDesign(child: Scaffold(body: child)),
        ),
      ),
    );
    await t.pumpAndSettle();
    expect(router.state.uri.queryParameters['review'], link);
    api.token = 'test';
    session
      ..address = '0xaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaa'
      ..roles = {NodeRole.officer};
    router.refresh();
    await t.pumpAndSettle();
    expect(requests, ['view']);
    expect(find.text('Codex wants to connect'), findsOneWidget);
    expect(find.text('abcdef12'), findsOneWidget);
    expect(find.textContaining('another 9 minutes'), findsOneWidget);
    // A new connection asks for reading only.
    expect(
      t.widgetList<Checkbox>(find.byType(Checkbox)).map((c) => c.value),
      [true, false, false],
    );
    expect(find.textContaining('Stock query'), findsOneWidget);
    expect(find.text('Sign with wallet and connect'), findsOneWidget);
    router.go('/external/review/$id');
    await t.pumpAndSettle();
    expect(requests, ['view', 'review']);
    await t.ensureVisible(find.text('Reject'));
    await t.tap(find.text('Reject'));
    await t.pumpAndSettle();
    expect(requests.last, 'reject');
    router.go('/external/revoke/$id');
    await t.pumpAndSettle();
    expect(requests, ['view', 'review', 'reject']);
    expect(t.takeException(), isNull);
    await t.pumpWidget(const SizedBox.shrink());
  });

  Future<void> openList(
    WidgetTester t,
    Map<String, dynamic> Function(String op) answer,
  ) async {
    GoogleFonts.config.allowRuntimeFetching = false;
    await t.binding.setSurfaceSize(const Size(1400, 1200));
    addTearDown(() => t.binding.setSurfaceSize(null));
    final api = NodeApi(
      baseUrl: 'https://node.test',
      client: MockClient((req) async {
        final op = (jsonDecode(req.body) as Map<String, dynamic>)['op'];
        return http.Response(jsonEncode(answer(op as String)), 200);
      }),
    )..token = 'test';
    final session = NodeSession(api: api)
      ..address = '0xaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaa'
      ..roles = {NodeRole.operator};
    final stream = NodeEventStream(api: api);
    addTearDown(() {
      stream.dispose();
      session.dispose();
      api.close();
    });
    await t.pumpWidget(
      MaterialApp(
        theme: NodeDesign.themeFor(AppColors.midnight),
        locale: const Locale('en'),
        localizationsDelegates: AppLocalizations.localizationsDelegates,
        supportedLocales: AppLocalizations.supportedLocales,
        builder: (_, child) => NodeScope(
          session: session,
          events: stream,
          child: NodeDesign(child: child!),
        ),
        home: const NodeExternalScreen(id: '', mode: 'list', code: ''),
      ),
    );
    await t.pumpAndSettle();
  }

  testWidgets('The page lists connections and the command for each app',
      (t) async {
    var devices = <Object>[
      {
        'ID': 'd1',
        'Client': 'claude-code',
        'Grants': '["read","tool:wms:a:h:internal","tool:wms:b:h:internal"]',
        'LastUsed': 100000 - 180,
        'AccessUntil': 100000 + 6 * 3600 + 12 * 60,
      },
      {
        'ID': 'd2',
        'Client': 'codex',
        'Grants': '["read"]',
        'LastUsed': 1,
        'AccessUntil': 99999,
      },
    ];
    final ops = <String>[];
    await openList(t, (op) {
      ops.add(op);
      if (op == 'revoke') devices = [devices.last];
      return {
        'enabled': true,
        'devices': devices,
        'node': 'https://localhost:8090',
        'download': true,
        'now': 100000,
      };
    });
    expect(find.text('Reading and 2 organization tools'), findsOneWidget);
    expect(
      find.text(
        'Used 3 minutes ago. Access stays open for another 6 hours 12 minutes.',
      ),
      findsOneWidget,
    );
    expect(find.textContaining('Access has expired'), findsOneWidget);
    expect(find.text('Download for Windows'), findsOneWidget);
    expect(
      find.textContaining(
        '--client claude-code --node https://localhost:8090 `\n'
        '  --panel https://node.test',
      ),
      findsOneWidget,
    );
    await t.tap(find.text('Claude Desktop'));
    await t.pumpAndSettle();
    final config = t
        .widgetList<SelectableText>(find.byType(SelectableText))
        .map((w) => w.data)
        .firstWhere((text) => text!.startsWith('{'));
    final server =
        ((jsonDecode(config!) as Map)['mcpServers'] as Map)['embassy'];
    expect((server as Map)['args'], contains('claude-desktop'));

    await t.tap(find.byTooltip('Claude Code options'));
    await t.pumpAndSettle();
    await t.tap(find.text('Revoke access'));
    await t.pumpAndSettle();
    expect(ops, ['list']);
    await t.tap(find.text('Revoke access').last);
    await t.pumpAndSettle();
    expect(ops, ['list', 'revoke', 'list']);
    expect(find.text('Reading and 2 organization tools'), findsNothing);
    expect(t.takeException(), isNull);
  });

  testWidgets('A node with the feature off says so', (t) async {
    await openList(t, (_) => {'enabled': false, 'node': ''});
    expect(find.text('External MCP is off on this node'), findsOneWidget);
    expect(find.textContaining('remote server'), findsOneWidget);
    expect(find.text('EMBASSY_B_EXTERNAL_MCP=true'), findsNothing);
  });
}
