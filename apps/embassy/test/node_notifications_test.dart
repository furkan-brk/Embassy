// The node bell: count, panel, words, target pages and account changes.
import 'package:agent_tale_core/agent_tale_core.dart';
import 'package:agent_tale_embassy_ui/agent_tale_embassy_ui.dart';
import 'package:agent_tale_embassy_ui/view/widget/node/shell/node_notification_bell.dart';
import 'package:flutter/material.dart';
import 'package:flutter_test/flutter_test.dart';
import 'package:go_router/go_router.dart';
import 'package:google_fonts/google_fonts.dart';

const _peer = '0xbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbb';

class _Api extends NodeApi {
  _Api() : super(baseUrl: 'https://requester.test');
  final calls = <String>[];
  final read = <int>{};
  final cleared = <int>{};
  bool down = false;
  bool refuse = false;

  @override
  Future<NodeResult<T>> send<T>(
    String method,
    String path, {
    Object? body,
    Map<String, String>? query,
    T Function(Object? json)? parse,
    Duration? timeout,
    Future<void>? abort,
    void Function(Map<String, dynamic> event)? onEvent,
  }) async {
    calls.add('$method $path');
    if (down) return const NodeResult.fail(NodeError(status: 503));
    if (path.endsWith('/push')) {
      return NodeResult<T>.ok(parse!({'enabled': false, 'public_key': ''}));
    }
    if (method == 'DELETE') {
      if (refuse) return const NodeResult.fail(NodeError(status: 503));
      final through = int.tryParse(query?['through'] ?? '');
      cleared.addAll(
        through == null
            ? [int.parse(path.split('/').last)]
            : [7, 6].where((id) => id <= through),
      );
      return NodeResult<T>.ok(null);
    }
    if (path.endsWith('/unread-count')) {
      return NodeResult<T>.ok(parse!({'unread': 2 - read.length}));
    }
    if (path.endsWith('/read-all')) {
      read.addAll([7, 6]);
      return NodeResult<T>.ok(null);
    }
    if (path.endsWith('/read')) {
      read.add(int.parse(path.split('/')[4]));
      return NodeResult<T>.ok(null);
    }
    return NodeResult<T>.ok(
      parse!({
        'notifications': [
          if (!cleared.contains(7))
            _row(7, 'report_pending', 'REPORT_PENDING', {'report_uid': 'r/7'}),
          if (!cleared.contains(6))
            _row(6, 'peer', 'PEER_PAIR_REQUESTED', {'peer': _peer}),
        ],
        'next': 0,
        'unread': 2 - read.length,
      }),
    );
  }

  Map<String, dynamic> _row(
    int id,
    String kind,
    String event,
    Map<String, String> refs,
  ) =>
      {
        'id': id,
        'kind': kind,
        'event': event,
        'created_at': DateTime.now()
            .subtract(const Duration(minutes: 5))
            .millisecondsSinceEpoch,
        'refs': refs,
        'read': read.contains(id),
      };
}

NotificationItem _item(
  String kind,
  String event,
  Map<String, String> refs, {
  Set<NodeRole> roles = const {NodeRole.officer},
}) =>
    nodeNotificationItem(
      {'id': 1, 'kind': kind, 'event': event, 'refs': refs, 'created_at': 1},
      l: lookupAppLocalizations(const Locale('en')),
      roles: roles,
      routePrefix: '/embassy',
    );

void main() {
  setUpAll(() => GoogleFonts.config.allowRuntimeFetching = false);

  test('Each kind opens the page that handles it', () {
    expect(
      _item('report_pending', '', {'report_uid': 'a/b'}).link,
      '/embassy/approvals/a%2Fb',
    );
    expect(
      _item('run_failed', '', {'report_uid': 'r1'}).link,
      '/embassy/runs/r1',
    );
    expect(
      _item('delivery_failed', 'DELIVERY_FAILED', {}).link,
      '/embassy/delivery?tab=outbox&status=dead',
    );
    expect(
      _item('inbound_received', '', {'report_id': 'x', 'status': 'verified'})
          .link,
      '/embassy/delivery/inbound/x',
    );
    expect(
      _item('job', '', {'row_id': '3', 'status': 'waiting_approval'}).link,
      '/embassy/approvals?tab=jobs',
    );
    // /jobs/:id is a local run, not a remote job.
    expect(
      _item('job', '', {'row_id': '3', 'status': 'completed'}).link,
      '/embassy/jobs',
    );
    expect(
      _item('health', '', {'component': 'rpc'}, roles: {NodeRole.auditor}).link,
      '/embassy/audit',
    );
  });

  for (final width in [375.0, 1440.0]) {
    testWidgets('Bell, panel and read state at $width', (t) async {
      await t.binding.setSurfaceSize(Size(width, 900));
      addTearDown(() => t.binding.setSurfaceSize(null));
      final api = _Api()..token = 'local-only';
      final session = NodeSession(api: api)
        ..address = '0xaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaa'
        ..roles = {NodeRole.officer};
      final stream = NodeEventStream(api: api);
      addTearDown(() {
        stream.dispose();
        session.dispose();
        api.close();
      });
      final router = GoRouter(
        initialLocation: '/embassy/audit',
        routes: [
          ShellRoute(
            builder: (_, state, child) => Scaffold(
              body: NodeScope(
                session: session,
                events: stream,
                routePrefix: '/embassy',
                child: NodeShell(location: '/audit', child: child),
              ),
            ),
            routes: [
              GoRoute(
                path: '/embassy/audit',
                builder: (_, __) => const SizedBox.shrink(),
              ),
              GoRoute(
                path: '/embassy/approvals/:id',
                builder: (_, s) => Text('approval ${s.pathParameters['id']}'),
              ),
            ],
          ),
        ],
      );
      Future<void> display(String language) async {
        await t.pumpWidget(
          MaterialApp.router(
            theme: AppTheme.darkTheme,
            locale: Locale(language),
            localizationsDelegates: AppLocalizations.localizationsDelegates,
            supportedLocales: AppLocalizations.supportedLocales,
            routerConfig: router,
          ),
        );
        await t.pumpAndSettle();
      }

      await display('tr');
      final bell = find.byType(NodeNotificationBell);
      expect(
        find.descendant(of: bell, matching: find.text('2')),
        findsOneWidget,
      );

      await t.tap(bell);
      await t.pumpAndSettle();
      expect(find.textContaining('Bir rapor onayını bekliyor'), findsOneWidget);
      expect(find.textContaining('Yeni eşleşme isteği'), findsOneWidget);
      expect(find.text('5 dakika önce'), findsNWidgets(2));
      // Signing needs the wallet; nothing is decided in the panel.
      expect(find.text('Onayla'), findsNothing);

      await display('en');
      expect(
        find.textContaining('A report awaits your approval'),
        findsOneWidget,
      );
      expect(find.textContaining('Bir rapor onayını bekliyor'), findsNothing);
      expect(api.read, isEmpty);
      await display('tr');
      expect(
        find.textContaining('A report awaits your approval'),
        findsNothing,
      );

      await t.tap(find.textContaining('Bir rapor onayını bekliyor'));
      await t.pumpAndSettle();
      expect(find.text('approval r/7'), findsOneWidget);
      expect(api.calls, contains('POST /api/v1/notifications/7/read'));

      await t.tap(bell);
      await t.pumpAndSettle();
      await t.tap(find.text('Tümünü okundu say'));
      await t.pumpAndSettle();
      expect(api.calls, contains('POST /api/v1/notifications/read-all'));

      api.refuse = true;
      await t.tap(find.byTooltip('Bildirimi temizle').first);
      await t.pumpAndSettle();
      expect(find.textContaining('Bir rapor onayını bekliyor'), findsOneWidget);
      expect(find.text('Temizlenemedi. Tekrar dene.'), findsOneWidget);
      api.refuse = false;
      await t.tap(find.byTooltip('Bildirimi temizle').first);
      await t.pumpAndSettle();
      expect(api.calls, contains('DELETE /api/v1/notifications/7'));
      expect(find.textContaining('Bir rapor onayını bekliyor'), findsNothing);
      expect(find.textContaining('Yeni eşleşme isteği'), findsOneWidget);
      await t.tap(find.text('Tümünü temizle'));
      await t.pumpAndSettle();
      expect(api.cleared, {6, 7});
      expect(find.text('Hepsini gördün.'), findsOneWidget);
      expect(t.takeException(), isNull);
    });
  }

  testWidgets('A failed load says so instead of an empty inbox', (t) async {
    final api = _Api()
      ..token = 'local-only'
      ..down = true;
    final session = NodeSession(api: api)
      ..address = _peer
      ..roles = {NodeRole.officer};
    final stream = NodeEventStream(api: api);
    addTearDown(() {
      stream.dispose();
      session.dispose();
      api.close();
    });
    await t.pumpWidget(
      MaterialApp(
        theme: AppTheme.darkTheme,
        localizationsDelegates: AppLocalizations.localizationsDelegates,
        supportedLocales: AppLocalizations.supportedLocales,
        home: Scaffold(
          body: NodeScope(
            session: session,
            events: stream,
            child: const NodeNotificationBell(),
          ),
        ),
      ),
    );
    await t.pumpAndSettle();
    await t.tap(find.byType(NodeNotificationBell));
    await t.pumpAndSettle();
    expect(find.text("You're all caught up."), findsNothing);
    api.down = false;
    await t.tap(find.text('Retry'));
    await t.pumpAndSettle();
    expect(find.textContaining('New pairing request'), findsOneWidget);
  });
}
