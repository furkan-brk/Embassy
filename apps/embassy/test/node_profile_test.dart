// The profile page: every role reads its own wallet, rights and session here.
import 'package:agent_tale_core/agent_tale_core.dart';
import 'package:agent_tale_embassy_ui/agent_tale_embassy_ui.dart';
import 'package:flutter/material.dart';
import 'package:flutter_test/flutter_test.dart';
import 'package:go_router/go_router.dart';
import 'package:google_fonts/google_fonts.dart';
import 'package:http/http.dart' as http;
import 'package:http/testing.dart';

const _address = '0x49ba00000000000000000000000000000000f11d';

final _paths = <String>[];

/// Answers beyond the default 404, by path.
var _answers = <String, String>{};

Future<(NodeSession, GoRouter)> _pump(
  WidgetTester t, {
  required Set<NodeRole> roles,
  required String location,
  double width = 1440,
}) async {
  _paths.clear();
  t.view.physicalSize = Size(width, 900);
  t.view.devicePixelRatio = 1;
  addTearDown(t.view.reset);
  final api = NodeApi(
    baseUrl: 'https://node.test',
    client: MockClient((r) async {
      _paths.add(r.url.path);
      final body = _answers[r.url.path];
      return http.Response(body ?? '{}', body == null ? 404 : 200);
    }),
  )..token = 'tok';
  final session = NodeSession(api: api)
    ..address = _address
    ..roles = roles;
  final events = NodeEventStream(
    api: api,
    opener: (_, __) => const Stream.empty(),
    delay: (_) async {},
  );
  final router = buildNodeRouter(session);
  addTearDown(() {
    router.dispose();
    events.dispose();
    session.dispose();
  });
  await t.pumpWidget(
    NodeScope(
      session: session,
      events: events,
      child: MaterialApp.router(
        routerConfig: router,
        theme: AppTheme.midnightTheme,
        locale: const Locale('tr'),
        localizationsDelegates: AppLocalizations.localizationsDelegates,
        supportedLocales: AppLocalizations.supportedLocales,
        builder: (_, child) => Material(child: child),
      ),
    ),
  );
  router.go(location);
  await t.pumpAndSettle();
  return (session, router);
}

void main() {
  setUpAll(() => GoogleFonts.config.allowRuntimeFetching = false);

  for (final role in NodeRole.values) {
    testWidgets('$role reads its own rights and signs out', (t) async {
      final (session, _) = await _pump(t, roles: {role}, location: '/profile');
      expect(find.byType(NodeProfileScreen), findsOneWidget);
      expect(find.text(_address), findsOneWidget);
      expect(find.byType(ListRow), findsOneWidget);
      await t.tap(find.text('Düğümden çık'));
      await t.pumpAndSettle();
      expect(session.signedIn, isFalse);
    });
  }

  testWidgets('fits a phone with every role', (t) async {
    await _pump(
      t,
      roles: NodeRole.values.toSet(),
      location: '/profile',
      width: 360,
    );
    expect(find.byType(ListRow), findsNWidgets(NodeRole.values.length));
    expect(t.takeException(), isNull);
  });

  testWidgets('the old Officers address opens the Settings section', (t) async {
    final (_, router) =
        await _pump(t, roles: {NodeRole.owner}, location: '/officers');
    expect(router.state.uri.toString(), '/settings?tab=roles');
    expect(find.byType(NodeOfficersPanel), findsOneWidget);
  });

  testWidgets('clearing the assignment filter loads the remote jobs',
      (t) async {
    final (_, router) = await _pump(
      t,
      roles: {NodeRole.operator},
      location: '/jobs?assignment=3',
    );
    expect(_paths, isNot(contains('/api/v1/jobs')));
    await t.tap(find.text('Tüm geçmişi göster'));
    await t.pumpAndSettle();
    expect(router.state.uri.toString(), '/jobs?tab=history');
    expect(_paths, contains('/api/v1/jobs'));
    await t.tap(find.text('Görevler'));
    await t.pumpAndSettle();
    expect(router.state.uri.toString(), '/jobs');
  });

  testWidgets('the send address opens the dialog on an open page', (t) async {
    final (_, router) =
        await _pump(t, roles: {NodeRole.operator}, location: '/jobs');
    for (var i = 0; i < 2; i++) {
      router.go('/jobs?tab=send');
      await t.pumpAndSettle();
      expect(find.byType(NodeSendJobDialog), findsOneWidget);
      await t.tap(find.text('İptal'));
      await t.pumpAndSettle();
      expect(find.byType(NodeSendJobDialog), findsNothing);
      expect(router.state.uri.toString(), '/jobs');
    }
  });

  testWidgets('local runs show when the remote jobs cannot be read', (t) async {
    _answers = {
      '/api/v1/runs': '{"executionEnabled":true,"runs":[{"reportId":"0x1111",'
          '"state":"failed","assignmentId":3}]}',
    };
    addTearDown(() => _answers = {});
    // An Officer cannot read assignments, so the page claims nothing on them.
    await _pump(t, roles: {NodeRole.officer}, location: '/jobs');
    expect(find.byType(EmbassyErrorNote), findsOneWidget);
    expect(find.text('Rapor'), findsOneWidget);
    expect(find.text('Henüz görev yok'), findsNothing);
  });

  testWidgets('a remote job has its own address', (t) async {
    await _pump(
      t,
      roles: {NodeRole.operator},
      location: '/jobs/remote/12',
    );
    expect(
      t.widget<NodeRemoteJobScreen>(find.byType(NodeRemoteJobScreen)).id,
      12,
    );
  });
}
