// Embassy node SSE live progress & reconnect tests (F-UI-18, FR-W4):
// - Disconnect -> Reconnecting state -> Last-Event-ID replay -> recovery
// - Generation guard prevents duplicate SSE connections on reconnectNow()
// - Single SSE stream serving 5 filtered screen subscribers (Risk #6)
// - NodeLiveStatus & NodeReconnectBanner (EN & 360px TR zero overflow)
// - Live Run progress timeline (run.started -> run.turn -> report.validated ->
//   run.finished -> post-run report.anchored)
// - Partner (peer.status), Delivery zero-drop coalescing (outbox + inbound),
//   and Agreement runsUsed live updates.
import 'dart:async';
import 'dart:convert';
import 'dart:io';

import 'package:agent_tale_core/agent_tale_core.dart';
import 'package:agent_tale_embassy_ui/agent_tale_embassy_ui.dart';
import 'package:flutter/material.dart';
import 'package:flutter_test/flutter_test.dart';
import 'package:http/http.dart' as http;
import 'package:http/testing.dart';

class _NoopWallet implements NodeWallet {
  @override
  Future<String?> connect() async => null;

  @override
  Future<String?> personalSign(String message) async => null;

  @override
  Future<String?> signTypedData(String json, {String? signer}) async => null;

  @override
  Future<int?> chainId() async => kMonadTestnetChainId;

  @override
  Future<void> switchToMonad() async {}
}

String _sseFrame({
  required String id,
  required String event,
  Map<String, String> refs = const {},
}) =>
    'id: $id\nevent: $event\ndata: ${jsonEncode({
          'idx': int.tryParse(id) ?? 0,
          'type': event,
          'refs': refs,
        })}\n\n';

Future<void> _pumpScoped(
  WidgetTester t, {
  required NodeSession session,
  required NodeEventStream events,
  required Widget child,
  Locale locale = const Locale('en'),
  Size size = const Size(1200, 900),
}) async {
  t.view.physicalSize = size;
  t.view.devicePixelRatio = 1;
  addTearDown(t.view.reset);
  await t.pumpWidget(
    MaterialApp(
      locale: locale,
      localizationsDelegates: AppLocalizations.localizationsDelegates,
      supportedLocales: AppLocalizations.supportedLocales,
      home: NodeScope(
        session: session,
        events: events,
        child: Scaffold(body: child),
      ),
    ),
  );
  await t.pump();
  await t.pump(const Duration(milliseconds: 50));
}

void main() {
  test('Officer receives the gateway runner stream across split frames',
      () async {
    final bytes = await File(
      '../../services/mcpbase-service/cmd/mcpbase/testdata/runner.sse',
    ).readAsBytes();
    final source = StreamController<List<int>>();
    final stream = NodeEventStream(
      api: NodeApi(baseUrl: 'https://node.test')..token = 'tok',
      opener: (_, __) => source.stream,
    );
    addTearDown(source.close);
    addTearDown(stream.dispose);
    final received = <NodeEvent>[];
    final sub = stream.events.listen(received.add);
    addTearDown(sub.cancel);
    stream.start();
    source.add(bytes.sublist(0, 13));
    source.add(bytes.sublist(13));
    source.add(utf8.encode('\n\n'));
    await pumpEventQueue();
    expect(received.map((e) => e.type), [
      'run.started',
      'run.turn',
      'run.turn',
      'report.validated',
      'run.finished',
      'report.pending',
    ]);
    expect(received.every((e) => e.refs['report_uid'] == 'run-77'), isTrue);
    expect(received[2].refs['turn'], '2');
    expect(stream.lastEventId, '6');
  });

  group('NodeEventStream disconnect & Last-Event-ID recovery (F-UI-18)', () {
    test(
      'transitions open -> retrying -> open with Last-Event-ID, reconnectNow prevents duplicate sockets',
      () async {
        final api = NodeApi(baseUrl: 'https://node.test')..token = 'tok';
        final controllers = <StreamController<List<int>>>[];
        final seenHeaders = <Map<String, String>>[];
        final delayCompleters = <Completer<void>>[];

        final stream = NodeEventStream(
          api: api,
          opener: (_, headers) {
            seenHeaders.add(Map<String, String>.from(headers));
            final c = StreamController<List<int>>();
            controllers.add(c);
            return c.stream;
          },
          delay: (_) {
            final c = Completer<void>();
            delayCompleters.add(c);
            return c.future;
          },
        );
        addTearDown(stream.dispose);

        final received = <NodeEvent>[];
        var reconnectedSignals = 0;
        final sub = stream.events.listen(received.add);
        final rSub = stream.reconnected.listen((_) => reconnectedSignals++);
        addTearDown(sub.cancel);
        addTearDown(rSub.cancel);

        stream.start();
        expect(stream.state.value, NodeStreamState.connecting);
        expect(controllers, hasLength(1));

        // Immediate ": connected" comment flips state to open.
        controllers[0].add(utf8.encode(': connected\n\n'));
        await pumpEventQueue();
        expect(stream.state.value, NodeStreamState.open);
        expect(reconnectedSignals, 0);

        // First live event establishes cursor #10.
        controllers[0].add(
          utf8.encode(
            _sseFrame(
              id: '10',
              event: 'run.started',
              refs: {'run_id': 'run-1'},
            ),
          ),
        );
        await pumpEventQueue();
        expect(stream.lastEventId, '10');
        expect(received.map((e) => e.type), ['run.started']);

        // Simulate abrupt disconnect -> retrying state, backoff pending.
        controllers[0].addError(Exception('connection reset'));
        await pumpEventQueue();
        expect(stream.state.value, NodeStreamState.retrying);
        expect(stream.retryAttempt, 1);
        expect(delayCompleters, hasLength(1));

        // User triggers reconnectNow(): opens socket #2 immediately with
        // Last-Event-ID: 10 and stays in retrying until bytes arrive.
        stream.reconnectNow();
        expect(controllers, hasLength(2));
        expect(seenHeaders[1]['Last-Event-ID'], '10');
        expect(stream.state.value, NodeStreamState.retrying);

        // Old backoff timer resolving late MUST NOT spawn a 3rd connection.
        delayCompleters[0].complete();
        await pumpEventQueue();
        expect(controllers, hasLength(2));

        // Reconnected stream flushes ": connected" + missed event #11.
        controllers[1].add(utf8.encode(': connected\n\n'));
        controllers[1].add(
          utf8.encode(
            _sseFrame(
              id: '11',
              event: 'run.turn',
              refs: {'run_id': 'run-1', 'turn': '1'},
            ),
          ),
        );
        await pumpEventQueue();
        expect(stream.state.value, NodeStreamState.open);
        expect(stream.reconnectCount, 1);
        expect(reconnectedSignals, 1);
        expect(stream.lastEventId, '11');
        expect(received.map((e) => e.type), ['run.started', 'run.turn']);

        // Sign-out clears cursor so next role starts fresh.
        stream.stop(clearCursor: true);
        expect(stream.lastEventId, isNull);
        expect(stream.state.value, NodeStreamState.stopped);
      },
    );

    test(
      'single SSE connection fans out to 5 screen-filtered NodeLiveRefreshers',
      () async {
        final api = NodeApi(baseUrl: 'https://node.test')..token = 'tok';
        final c = StreamController<List<int>>();
        var opens = 0;
        final stream = NodeEventStream(
          api: api,
          opener: (_, __) {
            opens++;
            return c.stream;
          },
          delay: (_) async {},
        );
        addTearDown(() async {
          stream.dispose();
          await c.close();
        });

        var runs = 0;
        var approvals = 0;
        var delivery = 0;
        var agreements = 0;
        var jobs = 0;

        final r1 = NodeLiveRefresher(
          stream: stream,
          matches: isRunEvent,
          debounce: Duration.zero,
          onRefresh: () => runs++,
        );
        final r2 = NodeLiveRefresher(
          stream: stream,
          matches: isApprovalEvent,
          debounce: Duration.zero,
          onRefresh: () => approvals++,
        );
        final r3 = NodeLiveRefresher(
          stream: stream,
          matches: (e) => isOutboxEvent(e) || isInboundEvent(e),
          debounce: Duration.zero,
          onRefresh: () => delivery++,
        );
        final r4 = NodeLiveRefresher(
          stream: stream,
          matches: (e) => e.type.startsWith('agreement'),
          debounce: Duration.zero,
          onRefresh: () => agreements++,
        );
        final r5 = NodeLiveRefresher(
          stream: stream,
          matches: (e) => isLinkEvent(e) || isJobEvent(e),
          debounce: Duration.zero,
          onRefresh: () => jobs++,
        );
        addTearDown(() {
          for (final r in [r1, r2, r3, r4, r5]) {
            r.cancel();
          }
        });

        stream.start();
        c.add(utf8.encode(': connected\n\n'));
        c.add(utf8.encode(_sseFrame(id: '1', event: 'run.turn')));
        c.add(utf8.encode(_sseFrame(id: '2', event: 'report.pending')));
        c.add(utf8.encode(_sseFrame(id: '3', event: 'delivery.acked')));
        c.add(utf8.encode(_sseFrame(id: '4', event: 'agreement.status')));
        c.add(utf8.encode(_sseFrame(id: '5', event: 'job.status')));
        await pumpEventQueue();

        expect(opens, 1);
        expect(runs, 3); // run.turn + report.pending + delivery.acked
        expect(approvals, 1); // report.pending
        expect(delivery, 1); // delivery.acked
        expect(agreements, 1); // agreement.status
        expect(jobs, 1); // job.status
      },
    );
  });

  testWidgets(
    'NodeLiveStatus & NodeReconnectBanner show Reconnecting with cursor and recover (EN & 360px TR)',
    (t) async {
      final api = NodeApi(baseUrl: 'https://node.test')..token = 'tok';
      final controllers = <StreamController<List<int>>>[];
      final backoff = <Completer<void>>[];
      final events = NodeEventStream(
        api: api,
        opener: (_, __) {
          final c = StreamController<List<int>>();
          controllers.add(c);
          return c.stream;
        },
        delay: (_) {
          final c = Completer<void>();
          backoff.add(c);
          return c.future;
        },
      );
      final session = NodeSession(api: api, wallet: _NoopWallet())
        ..roles = {NodeRole.operator};
      addTearDown(() {
        events.dispose();
        session.dispose();
      });

      events.start();
      await _pumpScoped(
        t,
        session: session,
        events: events,
        size: const Size(360, 640),
        locale: const Locale('tr'),
        child: Column(
          crossAxisAlignment: CrossAxisAlignment.start,
          children: [
            NodeLiveStatus(stream: events),
            NodeLiveStatus(stream: events, hideWhenLive: true),
            NodeReconnectBanner(stream: events),
          ],
        ),
      );

      expect(find.text('Bağlanıyor…'), findsNWidgets(2));

      controllers[0].add(utf8.encode(': connected\n\n'));
      controllers[0].add(utf8.encode(_sseFrame(id: '42', event: 'run.turn')));
      await t.pumpAndSettle();
      expect(find.text('Canlı'), findsOneWidget);
      expect(find.text('Şimdi bağlan'), findsNothing);

      // A drop that recovers within the grace period shows no banner.
      controllers[0].addError(Exception('proxy limit'));
      await t.pumpAndSettle();
      expect(find.text('Yeniden bağlanıyor…'), findsOneWidget);
      expect(find.text('Şimdi bağlan'), findsNothing);
      backoff[0].complete();
      await t.pumpAndSettle();
      controllers[1].add(utf8.encode(': connected\n\n'));
      await t.pumpAndSettle();
      await t.pump(kNodeStreamGrace);
      expect(find.text('Canlı'), findsOneWidget);
      expect(find.text('Şimdi bağlan'), findsNothing);

      // A longer one -> Turkish Reconnecting status + banner with cursor #42.
      controllers[1].addError(Exception('drop'));
      await t.pumpAndSettle();
      await t.pump(kNodeStreamGrace);
      expect(find.text('Yeniden bağlanıyor…'), findsNWidgets(2));
      expect(
        find.text('Canlı akış koptu — #42 olayından yeniden bağlanıyor…'),
        findsOneWidget,
      );
      expect(t.takeException(), isNull);

      // Tap manual reconnect -> socket #3 opens and recovers to Canlı.
      await t.tap(find.text('Şimdi bağlan'));
      await t.pumpAndSettle();
      expect(controllers, hasLength(3));
      controllers[2].add(utf8.encode(': connected\n\n'));
      await t.pumpAndSettle();
      expect(find.text('Canlı'), findsOneWidget);
      expect(find.text('Şimdi bağlan'), findsNothing);
    },
  );

  testWidgets(
    'Adım 1: NodeRunDetailScreen streams live run turns and post-run transitions',
    (t) async {
      var runState = 'running';
      var toolCalls = <Map<String, dynamic>>[];
      final api = NodeApi(
        baseUrl: 'https://node.test',
        client: MockClient((req) async {
          if (req.url.path == '/api/v1/runs/run-77') {
            return http.Response(
              jsonEncode({
                'reportId': 'run-77',
                'assignmentId': 3,
                'agreementId': '0xaa',
                'state': runState,
                'provider': 'ollama',
                'model': 'phi-3.5-mini',
                'toolCallLog': toolCalls,
              }),
              200,
            );
          }
          return http.Response('', 404);
        }),
      )..token = 'tok';

      final sse = StreamController<List<int>>();
      final events = NodeEventStream(
        api: api,
        opener: (_, __) => sse.stream,
        delay: (_) async {},
      );
      final session = NodeSession(api: api, wallet: _NoopWallet())
        ..roles = {NodeRole.operator};
      addTearDown(() async {
        events.dispose();
        session.dispose();
        await sse.close();
      });

      events.start();
      sse.add(utf8.encode(': connected\n\n'));

      await _pumpScoped(
        t,
        session: session,
        events: events,
        child: const NodeRunDetailScreen(id: 'run-77'),
      );

      expect(find.text('Running'), findsOneWidget);
      expect(find.text('Streaming live'), findsOneWidget);

      // Turn 1 arrives over SSE.
      toolCalls = [
        {
          'seq': 1,
          'name': 'wms_inventory',
          'args_bytes': 40,
          'result_bytes': 120,
          'ms': 15,
        },
      ];
      sse.add(
        utf8.encode(
          _sseFrame(
            id: '101',
            event: 'run.turn',
            refs: {'run_id': 'run-77', 'turn': '1', 'tool': 'wms_inventory'},
          ),
        ),
      );
      await t.pump();
      await t.pump(const Duration(milliseconds: 50));

      expect(find.text('Agent turn'), findsOneWidget);
      // On the report's path and in the event list.
      expect(find.textContaining('Turn 1'), findsNWidgets(2));
      expect(find.text('wms_inventory'), findsNothing);
      final technical = find.byTooltip('Expand · Technical details');
      await t.ensureVisible(technical);
      await t.tap(technical);
      await t.pump();
      expect(find.text('wms_inventory'), findsOneWidget);

      // Run completes -> state flips to Pending approval live.
      runState = 'pending_approval';
      sse.add(
        utf8.encode(
          _sseFrame(
            id: '102',
            event: 'run.finished',
            refs: {'run_id': 'run-77', 'status': 'pending_approval'},
          ),
        ),
      );
      await t.pump();
      await t.pump(const Duration(milliseconds: 50));
      expect(find.text('Run finished'), findsOneWidget);
      // The run's own state and the finished event's status.
      expect(find.text('Waiting for approval'), findsNWidgets(2));

      // Post-run delivery anchor transition STILL updates live.
      runState = 'delivered';
      sse.add(
        utf8.encode(
          _sseFrame(
            id: '103',
            event: 'report.anchored',
            refs: {'report_uid': 'run-77', 'status': 'delivered'},
          ),
        ),
      );
      await t.pump();
      await t.pump(const Duration(milliseconds: 50));
      expect(find.text('Written to chain'), findsOneWidget);
      expect(find.text('Delivered'), findsNWidgets(2));
    },
  );

  testWidgets(
    'NodePartnersPanel updates live on peer.status SSE event',
    (t) async {
      var trust = 'pending';
      final api = NodeApi(
        baseUrl: 'https://node.test',
        client: MockClient((req) async {
          if (req.url.path == '/api/v1/peers') {
            return http.Response(
              jsonEncode({
                'peers': [
                  {
                    'wallet': '0xaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaa',
                    'display_name': 'NovaRetail',
                    'endpoint': 'https://nova.example:9443',
                    'trust_state': trust,
                  },
                ],
              }),
              200,
            );
          }
          if (req.url.path == '/api/v1/directory') {
            return http.Response(
              jsonEncode({'nodes': [], 'stale': false}),
              200,
            );
          }
          return http.Response('', 404);
        }),
      )..token = 'tok';

      final sse = StreamController<List<int>>();
      final events = NodeEventStream(
        api: api,
        opener: (_, __) => sse.stream,
        delay: (_) async {},
      );
      final session = NodeSession(api: api, wallet: _NoopWallet())
        ..roles = {NodeRole.operator};
      addTearDown(() async {
        events.dispose();
        session.dispose();
        await sse.close();
      });

      events.start();
      sse.add(utf8.encode(': connected\n\n'));

      await _pumpScoped(
        t,
        session: session,
        events: events,
        child: const SingleChildScrollView(
          child: NodePartnersPanel(canManage: true),
        ),
      );

      expect(find.text('Pending'), findsOneWidget);

      trust = 'trusted';
      sse.add(utf8.encode(_sseFrame(id: '50', event: 'peer.status')));
      await t.pump(const Duration(seconds: 2));
      await t.pump(const Duration(milliseconds: 50));

      expect(find.text('Pending'), findsNothing);
      expect(find.text('Revoke'), findsOneWidget);
    },
  );

  testWidgets(
    'NodeDeliveryScreen coalesces simultaneous outbox and inbound SSE events without dropping either reload',
    (t) async {
      var outboxLoads = 0;
      var inboundLoads = 0;
      final api = NodeApi(
        baseUrl: 'https://node.test',
        client: MockClient((req) async {
          if (req.url.path == '/api/v1/outbox') {
            outboxLoads++;
            return http.Response(jsonEncode({'envelopes': []}), 200);
          }
          if (req.url.path == '/api/v1/inbound') {
            inboundLoads++;
            return http.Response(jsonEncode({'reports': []}), 200);
          }
          return http.Response('', 404);
        }),
      )..token = 'tok';

      final sse = StreamController<List<int>>();
      final events = NodeEventStream(
        api: api,
        opener: (_, __) => sse.stream,
        delay: (_) async {},
      );
      final session = NodeSession(api: api, wallet: _NoopWallet())
        ..roles = {NodeRole.operator, NodeRole.officer};
      addTearDown(() async {
        events.dispose();
        session.dispose();
        await sse.close();
      });

      events.start();
      sse.add(utf8.encode(': connected\n\n'));

      await _pumpScoped(
        t,
        session: session,
        events: events,
        child: const NodeDeliveryScreen(),
      );
      expect(outboxLoads, 1);
      expect(inboundLoads, 1);

      // Emit delivery.acked immediately followed by inbound.verified inside the
      // 1-second debounce window -> BOTH must reload once the timer fires.
      sse.add(utf8.encode(_sseFrame(id: '60', event: 'delivery.acked')));
      sse.add(utf8.encode(_sseFrame(id: '61', event: 'inbound.verified')));
      await t.pump(const Duration(seconds: 2));
      await t.pump(const Duration(milliseconds: 50));

      expect(outboxLoads, 2);
      expect(inboundLoads, 2);
    },
  );

  tearDownAll(() => Timer.run(() {}));
}
