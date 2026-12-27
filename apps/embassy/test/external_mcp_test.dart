import 'dart:convert';

import 'package:agent_tale_core/agent_tale_core.dart';
import 'package:agent_tale_embassy_ui/agent_tale_embassy_ui.dart';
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
                    'device': {'Client': 'codex', 'Grants': '["read"]'},
                    'choices': {'read': 'Read', 'write': 'Write'},
                    'code': 'abcdef12',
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
    expect(find.text('Authorize with wallet'), findsOneWidget);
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
}
