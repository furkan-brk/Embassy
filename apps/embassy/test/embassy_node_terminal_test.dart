// Multi-node Embassy topology map & operations tests:
// - Pure-Dart topology graph builder, session/peer deduplication, layout,
//   viewport fit, and minimap coordinate geometry
// - Desktop 3-pane map workspace (roster, interactive dot-grid canvas, zoom
//   bar, collapsible minimap, node & edge inspectors)
// - Peer selection, edge inspection, live search, add-node HTTPS validation,
//   audit verification logging, panel collapse, drag + auto-layout, and mobile
//   tabbed navigation.
import 'dart:convert';

import 'package:agent_tale_core/agent_tale_core.dart';
import 'package:agent_tale_embassy_ui/agent_tale_embassy_ui.dart';
import 'package:flutter/material.dart';
import 'package:flutter_test/flutter_test.dart';
import 'package:http/http.dart' as http;
import 'package:http/testing.dart';

const _nodeA = '0xa1f3000000000000000000000000000000009c2e';
const _nodeB = '0xd4e70000000000000000000000000000000041b0';
const _nodeC = '0x7a3f00000000000000000000000000000000a3c2';
const _nodeD = '0x9b1000000000000000000000000000000000d004';
const _wallet = '0xda5b00000000000000000000000000000000a023';

http.Response _json(Object body, [int status = 200]) => http.Response.bytes(
      utf8.encode(jsonEncode(body)),
      status,
      headers: const {'content-type': 'application/json; charset=utf-8'},
    );

Future<void> _pumpFrames(WidgetTester t, [int count = 8]) async {
  for (var i = 0; i < count; i++) {
    await t.pump(const Duration(milliseconds: 50));
  }
}

Map<String, dynamic> _mockApiPayload(String path) => switch (path) {
      '/api/v1/health' => {
          'status': 'ok',
          'db': 'ok',
          'rpc': 'ok',
          'llm': 'ok',
          'peers': 'ok',
          'chain_worker': 'ok',
          'listener_lag': 'ok',
        },
      '/api/v1/node' => {
          'displayName': 'NovaRetail Inc.',
          'operatorAddr': _nodeA,
          'ownerAddr': _wallet,
          'registered': true,
          'frozen': false,
          'keyVersion': 1,
        },
      '/api/v1/peers' => {
          'peers': [
            {
              'wallet': _nodeB,
              'display_name': 'Kuzey Logistics',
              'endpoint': 'https://node-b.kuzey.example:8443',
              'trust_state': 'trusted',
              'pair_direction': 'outbound',
              'key_version': 2,
            },
            {
              'wallet': _nodeC,
              'display_name': 'Delta Finance',
              'endpoint': 'https://node-c.delta.example:8443',
              'trust_state': 'pending',
              'pair_direction': 'inbound',
              'key_version': 1,
            },
          ],
        },
      '/api/v1/directory' => {
          'nodes': [
            {
              'node': {'node': _nodeA, 'display_name': 'NovaRetail Inc.'},
              'self': true,
            },
            {
              'node': {'node': _nodeB, 'display_name': 'Kuzey Logistics'},
              'paired': true,
              'trust_state': 'trusted',
            },
            {
              'node': {'node': _nodeC, 'display_name': 'Delta Finance'},
              'paired': true,
              'trust_state': 'pending',
            },
            {
              'node': {
                'node': _nodeD,
                'display_name': 'Marmara Depot',
                'blob_endpoint': 'https://node-d.marmara.example',
              },
              'paired': false,
            },
          ],
          'stale': false,
        },
      '/api/v1/agreements' => {
          'agreements': [
            {
              'agreement_id': '0xa700000000000000000000000000000000000007',
              'local_role': 'requester',
              'counterparty_wallet': _nodeB,
              'counterparty_name': 'Kuzey Logistics',
              'template_name': 'Weekly Stock Availability',
              'status': 'active',
              'chain_status': 'active',
              'max_runs': 8,
              'runs_confirmed': 3,
              'schedule': 'Mondays 06:00 UTC',
            },
            {
              'agreement_id': '0xa900000000000000000000000000000000000009',
              'local_role': 'provider',
              'counterparty_wallet': _nodeC,
              'counterparty_name': 'Delta Finance',
              'template_name': 'Quarterly Audit Digest',
              'status': 'proposed',
              'chain_status': 'proposed',
              'max_runs': 4,
              'runs_confirmed': 0,
            },
          ],
        },
      '/api/v1/links' => {
          'self': _nodeA,
          'links': [
            {
              'peer': _nodeB,
              'peer_name': 'Kuzey Logistics',
              'direction': 'out',
              'state': 'active',
              'effective_tools': ['wms/stock_read'],
            },
          ],
        },
      '/api/v1/audit/verify' => {'valid': true, 'checkedCount': 5},
      _ => <String, dynamic>{},
    };

Future<({NodeSession session, NodeEventStream stream, List<http.Request> reqs})>
    _pumpTerminal(
  WidgetTester t, {
  Size size = const Size(1440, 900),
  Locale locale = const Locale('tr'),
  ThemeData? theme,
  Set<NodeRole> roles = const {
    NodeRole.owner,
    NodeRole.operator,
    NodeRole.officer,
  },
}) async {
  t.view.physicalSize = size;
  t.view.devicePixelRatio = 1;
  addTearDown(t.view.reset);

  final reqs = <http.Request>[];
  final api = NodeApi(
    baseUrl: 'https://node-a.nova.example',
    client: MockClient((r) async {
      reqs.add(r);
      return _json(_mockApiPayload(r.url.path));
    }),
  )..token = 'tok';
  final session = NodeSession(api: api)
    ..roles = roles
    ..address = _wallet;
  final stream = NodeEventStream(
    api: api,
    opener: (_, __) => const Stream.empty(),
  );
  addTearDown(() {
    stream.dispose();
    session.dispose();
    api.close();
  });

  await t.pumpWidget(
    MaterialApp(
      locale: locale,
      theme: theme ?? NodeDesign.themeFor(AppColors.light),
      localizationsDelegates: AppLocalizations.localizationsDelegates,
      supportedLocales: AppLocalizations.supportedLocales,
      home: NodeDesign(
        child: NodeScope(
          session: session,
          events: stream,
          child: const NodeTerminalScreen(),
        ),
      ),
    ),
  );
  await _pumpFrames(t, 12);
  return (session: session, stream: stream, reqs: reqs);
}

double _mapScale(WidgetTester t) =>
    t.widget<NodeTopologyZoomBar>(find.byType(NodeTopologyZoomBar)).scale;

/// Lets a panel slide or window resize finish and the map refit after it.
Future<void> _settleMap(WidgetTester t) async {
  for (var i = 0; i < 20; i++) {
    await t.pump(const Duration(milliseconds: 50));
  }
}

void main() {
  group('Pure-Dart topology model, layout & minimap geometry', () {
    test('builds edges from peers/agreements/links and deduplicates managed',
        () {
      final agr = NodeAgreement.fromJson({
        'agreement_id': '0x01',
        'local_role': 'requester',
        'counterparty_wallet': _nodeB,
        'status': 'active',
        'chain_status': 'active',
      });
      final link = EmbassyLink.fromJson({
        'peer': _nodeB,
        'direction': 'out',
        'state': 'active',
        'effective_tools': ['wms/stock_read'],
      });
      final graph = buildTopologyGraph(
        sessions: [
          ManagedNodeSnapshot(
            origin: 'https://node-a.example',
            isPrimary: true,
            signedIn: true,
            displayName: 'NovaRetail',
            wallet: _nodeA,
            peers: const [
              NodePeer(
                wallet: _nodeB,
                displayName: 'Kuzey',
                endpoint: 'https://node-b.example',
                trust: PeerTrust.trusted,
              ),
              NodePeer(
                wallet: _nodeC,
                displayName: 'Delta',
                trust: PeerTrust.revoked,
              ),
            ],
            directory: const NodeDirectory(
              nodes: [
                NodeDirectoryEntry(node: _nodeD, displayName: 'Marmara'),
              ],
            ),
            agreements: [agr],
            links: [link],
          ),
          const ManagedNodeSnapshot(
            origin: 'https://node-b.example',
            isPrimary: false,
            signedIn: true,
            displayName: 'Kuzey',
            wallet: _nodeB,
          ),
        ],
      );

      // Node B was deduplicated into its managed session rather than creating
      // a duplicate peer card.
      expect(graph.nodes.map((n) => n.id), [
        'session:https://node-a.example',
        'session:https://node-b.example',
        'peer:$_nodeC',
        'peer:$_nodeD',
      ]);
      expect(graph.edges, hasLength(2));
      final ab = graph.edgeById(
        'session:https://node-a.example->session:https://node-b.example',
      )!;
      expect(ab.state, TopologyEdgeState.active);
      expect(ab.animated, isTrue);
      expect(ab.activeAgreementCount, 1);
      expect(ab.activeLinkCount, 1);

      final ac = graph.edgeById(
        'session:https://node-a.example->peer:$_nodeC',
      )!;
      expect(ac.state, TopologyEdgeState.problem);
      expect(ac.animated, isFalse);

      // Directory-only node D has no fake connection edge.
      expect(graph.edgesForNode('peer:$_nodeD'), isEmpty);
    });

    test('preserves custom positions and maps minimap coordinates cleanly', () {
      final graph = buildTopologyGraph(
        sessions: const [
          ManagedNodeSnapshot(
            origin: 'https://node-a.example',
            isPrimary: true,
            signedIn: true,
            displayName: 'A',
            wallet: _nodeA,
            peers: [
              NodePeer(
                wallet: _nodeB,
                displayName: 'B',
                trust: PeerTrust.trusted,
              ),
            ],
          ),
        ],
        customPositions: const {'peer:$_nodeB': Offset(640, 420)},
      );
      expect(graph.nodeById('peer:$_nodeB')!.position, const Offset(640, 420));

      final bounds = topologyBounds(graph.nodes);
      final geo = TopologyMiniMapGeometry(bounds: bounds);
      final mapped = geo.pointToMap(bounds.center);
      final roundTrip = geo.toWorld(mapped);
      expect(roundTrip.dx, closeTo(bounds.center.dx, 0.5));
      expect(roundTrip.dy, closeTo(bounds.center.dy, 0.5));

      final fit = fitTopologyTransform(
        bounds: bounds,
        viewport: const Size(800, 600),
      );
      final scale = fit.getMaxScaleOnAxis();
      expect(scale, inInclusiveRange(kTopologyMinScale, kTopologyMaxFitScale));
    });

    test('fitting enlarges a small graph on a wide canvas up to 150%', () {
      double fit(Size viewport) => fitTopologyTransform(
            bounds: const Rect.fromLTWH(0, 0, 592, 266),
            viewport: viewport,
          ).storage[0];

      expect(fit(const Size(1640, 1000)), kTopologyMaxFitScale);
      expect(kTopologyMaxFitScale, 1.5);
      expect(fit(const Size(697, 1000)), closeTo((697 - 96) / 592, 0.001));
    });
  });

  group('NodeTerminalScreen multi-node topology workspace', () {
    testWidgets(
      'renders 3-pane map, selects peers & edges, searches, adds node, and verifies audit',
      (t) async {
        final ctx = await _pumpTerminal(t);

        // 3 panes + minimap + zoom bar present on desktop; sidebar header
        // omits the redundant node count beside the collapse toggle.
        expect(find.byType(NodeTopologySidebar), findsOneWidget);
        expect(
          find.descendant(
            of: find.byType(NodeTopologySidebar),
            matching: find.text('4'),
          ),
          findsNothing,
        );
        expect(find.byType(NodeTopologyCanvas), findsOneWidget);
        expect(find.byType(NodeTopologyInspector), findsOneWidget);
        expect(find.byKey(const ValueKey('topology-minimap')), findsOneWidget);
        expect(find.byType(NodeTopologyZoomBar), findsOneWidget);

        // All 4 nodes (1 managed + 2 peers + 1 directory) appear on the canvas.
        expect(find.byType(NodeTopologyCard), findsNWidgets(4));
        expect(find.text('NovaRetail Inc.'), findsWidgets);
        expect(find.text('Kuzey Logistics'), findsWidgets);
        expect(find.text('Delta Finance'), findsWidgets);
        expect(find.text('Marmara Depot'), findsWidgets);

        // Managed node inspector actions match standard button format and verify
        // audit logs directly into the live events stream.
        await t.tap(find.widgetWithText(SecondaryButton, 'Denetimi doğrula'));
        await _pumpFrames(t, 4);
        await t.tap(find.text('Denetim zincirini doğrula').last);
        await _pumpFrames(t, 6);
        expect(
          ctx.reqs.any((r) => r.url.path == '/api/v1/audit/verify'),
          isTrue,
        );
        expect(find.textContaining('5'), findsWidgets);

        // Selecting a peer card switches the inspector to peer details.
        await t.tap(find.byKey(const ValueKey('topology-node-peer:$_nodeB')));
        await _pumpFrames(t, 4);
        expect(find.text('Weekly Stock Availability'), findsOneWidget);
        expect(find.text('wms/stock_read'), findsOneWidget);
        expect(find.text('Yönetilen oturum ekle'), findsOneWidget);

        // Clicking an animated connection edge opens the connection inspector.
        await t.tap(
          find.byKey(
            const ValueKey(
              'topology-edge-session:https://node-a.nova.example->peer:$_nodeB',
            ),
          ),
        );
        await _pumpFrames(t, 4);
        expect(find.text('BAĞLANTI DENETÇİSİ'), findsOneWidget);
        expect(
          find.descendant(
            of: find.byType(NodeTopologyInspector),
            matching: find.text('NovaRetail Inc.'),
          ),
          findsOneWidget,
        );
        expect(
          find.descendant(
            of: find.byType(NodeTopologyInspector),
            matching: find.text('Kuzey Logistics'),
          ),
          findsOneWidget,
        );

        // Search in the left roster filters nodes live.
        await t.enterText(
          find.byKey(const ValueKey('topology-search-field')),
          'Marmara',
        );
        await _pumpFrames(t, 3);
        expect(
          find.descendant(
            of: find.byType(NodeTopologySidebar),
            matching: find.byType(TopologyRosterRow),
          ),
          findsOneWidget,
        );

        // Add node dialog validates HTTPS origin and attaches new node.
        await t.tap(find.widgetWithText(PrimaryButton, 'Düğüm ekle'));
        await _pumpFrames(t, 4);
        expect(find.byType(NodeModalDialog), findsOneWidget);
        await t.enterText(
          find.descendant(
            of: find.byType(NodeModalDialog),
            matching: find.byType(TextField),
          ),
          'http://insecure.example',
        );
        await t.tap(find.widgetWithText(PrimaryButton, 'Haritaya ekle'));
        await _pumpFrames(t, 3);
        expect(find.textContaining('HTTPS'), findsWidgets);

        await t.enterText(
          find.descendant(
            of: find.byType(NodeModalDialog),
            matching: find.byType(TextField),
          ),
          'https://node-e.example:8443',
        );
        await t.tap(find.widgetWithText(PrimaryButton, 'Haritaya ekle'));
        await _pumpFrames(t, 10);
        expect(find.byType(NodeModalDialog), findsNothing);
        expect(find.byType(NodeTopologyCard), findsNWidgets(5));

        // Sliding-door collapse and restore via in-place opposing edge toggles
        // (no temporary top-bar 'Düğümler'/'Denetçi' buttons).
        final fullLeftW =
            t.getSize(find.byKey(const ValueKey('topology-left-panel'))).width;
        await t.tap(find.byTooltip('Listeyi gizle'));
        await t.tap(find.byTooltip('Denetçiyi gizle'));
        await t.pump();
        await t.pump(const Duration(milliseconds: 120));
        final midLeftW =
            t.getSize(find.byKey(const ValueKey('topology-left-panel'))).width;
        expect(midLeftW, greaterThan(0));
        expect(midLeftW, lessThan(fullLeftW));

        await _pumpFrames(t);
        expect(find.byType(NodeTopologySidebar), findsNothing);
        expect(find.byType(NodeTopologyInspector), findsNothing);
        expect(find.widgetWithText(SecondaryButton, 'Düğümler'), findsNothing);
        expect(find.widgetWithText(SecondaryButton, 'Denetçi'), findsNothing);
        expect(find.byTooltip('Listeyi göster'), findsOneWidget);
        expect(find.byTooltip('Denetçiyi göster'), findsOneWidget);

        await t.tap(find.byTooltip('Listeyi göster'));
        await t.tap(find.byTooltip('Denetçiyi göster'));
        await _pumpFrames(t);
        expect(find.byType(NodeTopologySidebar), findsOneWidget);
        expect(find.byType(NodeTopologyInspector), findsOneWidget);
        expect(find.byTooltip('Listeyi göster'), findsNothing);
        expect(find.byTooltip('Denetçiyi göster'), findsNothing);

        // No layout exceptions.
        expect(t.takeException(), isNull);
      },
    );

    test('node color follows the kind, status color follows the state', () {
      TopologyNode node(
        TopologyNodeKind kind, {
        NodeHealthState? health,
        PeerTrust? trust,
        bool signedIn = true,
        bool frozen = false,
      }) =>
          TopologyNode(
            id: 'n',
            kind: kind,
            title: 'n',
            subtitle: '',
            position: Offset.zero,
            health: health,
            trust: trust,
            signedIn: signedIn,
            frozen: frozen,
          );

      for (final c in [AppColors.midnight, AppColors.light, AppColors.dark]) {
        void check(TopologyNode n, Color accent, Color status) {
          expect(topologyNodeAccent(c, n), accent);
          expect(topologyNodeStatusColor(c, n), status);
        }

        const primary = TopologyNodeKind.primary;
        const managed = TopologyNodeKind.managed;
        const peer = TopologyNodeKind.peer;
        check(node(primary, health: NodeHealthState.ok), c.info, c.success);
        check(node(primary, health: NodeHealthState.down), c.info, c.error);
        check(
          node(managed, health: NodeHealthState.degraded),
          c.info,
          c.warning,
        );
        check(node(managed, signedIn: false), c.info, c.textM);
        check(node(managed, frozen: true), c.info, c.error);
        check(node(peer, trust: PeerTrust.trusted), c.peerNode, c.success);
        check(node(peer, trust: PeerTrust.pending), c.peerNode, c.warning);
        check(node(peer, trust: PeerTrust.revoked), c.peerNode, c.error);
        check(node(TopologyNodeKind.directory), c.textM, c.textM);
        expect(c.info, isNot(c.peerNode));

        Color line(TopologyEdgeState s) => topologyEdgeLineColor(
              c,
              TopologyEdge(
                id: 'e',
                fromId: 'a',
                toId: 'b',
                state: s,
                animated: true,
              ),
            );
        expect(line(TopologyEdgeState.active), c.textM);
        expect(line(TopologyEdgeState.trusted), c.textM);
        expect(line(TopologyEdgeState.pending), c.warning);
        expect(line(TopologyEdgeState.problem), c.error);
      }
    });

    testWidgets('cards and roster keep kind and status colors apart',
        (t) async {
      await _pumpTerminal(t);
      final card = find.byKey(const ValueKey('topology-node-peer:$_nodeC'));
      final c = t.element(card).colors;
      final icons = t
          .widgetList<LineIcon>(
            find.descendant(of: card, matching: find.byType(LineIcon)),
          )
          .map((i) => i.color)
          .toList();
      expect(icons, [c.peerNode, c.warning]);

      Color? rosterStatus(String name) {
        final row = find.ancestor(
          of: find.text(name),
          matching: find.byType(TopologyRosterRow),
        );
        return t
            .widgetList<Text>(
              find.descendant(of: row, matching: find.byType(Text)),
            )
            .last
            .style
            ?.color;
      }

      expect(rosterStatus('Delta Finance'), c.warning);
      expect(rosterStatus('Kuzey Logistics'), c.textM);
    });

    testWidgets('map uses the full page width on a wide window', (t) async {
      await _pumpTerminal(t, size: const Size(2296, 1200));
      // Page gutters and both side panels are all that is left out.
      expect(
        t.getSize(find.byType(NodeTopologyCanvas)).width,
        greaterThan(1600),
      );
      expect(t.takeException(), isNull);
    });

    testWidgets('map refits after a panel closes', (t) async {
      await _pumpTerminal(t);
      final before = _mapScale(t);
      await t.tap(find.byTooltip('Denetçiyi gizle'));
      await _settleMap(t);
      expect(_mapScale(t), greaterThan(before));
    });

    testWidgets('map refits after the window grows', (t) async {
      await _pumpTerminal(t);
      final before = _mapScale(t);
      t.view.physicalSize = const Size(2296, 1200);
      await _settleMap(t);
      expect(_mapScale(t), greaterThan(before));
    });

    testWidgets('manual zoom is kept until the map is fitted again', (t) async {
      await _pumpTerminal(t);
      t
          .widget<NodeTopologyZoomBar>(find.byType(NodeTopologyZoomBar))
          .onZoomOut();
      await _settleMap(t);
      final zoomed = _mapScale(t);

      await t.tap(find.byTooltip('Denetçiyi gizle'));
      await _settleMap(t);
      expect(_mapScale(t), zoomed);

      t.widget<NodeTopologyZoomBar>(find.byType(NodeTopologyZoomBar)).onFit();
      await _settleMap(t);
      final fitted = _mapScale(t);
      expect(fitted, greaterThan(zoomed));

      await t.tap(find.byTooltip('Listeyi gizle'));
      await _settleMap(t);
      expect(_mapScale(t), greaterThan(fitted));
    });

    testWidgets('panning keeps the view, a plain click does not', (t) async {
      await _pumpTerminal(t);
      final canvas = find.byType(NodeTopologyCanvas);
      final empty = t.getBottomLeft(canvas) + const Offset(30, -30);

      final before = _mapScale(t);
      await t.tapAt(empty);
      await t.tap(find.byTooltip('Denetçiyi gizle'));
      await _settleMap(t);
      final refitted = _mapScale(t);
      expect(refitted, greaterThan(before));

      await t.dragFrom(empty, const Offset(60, -40));
      await t.tap(find.byTooltip('Listeyi gizle'));
      await _settleMap(t);
      expect(_mapScale(t), refitted);
    });

    testWidgets('narrow mobile viewport switches cleanly across 3 tabs',
        (t) async {
      await _pumpTerminal(t, size: const Size(375, 812));

      expect(find.byType(AppTabs), findsOneWidget);
      expect(find.byType(NodeTopologyCanvas), findsOneWidget);

      await t.tap(find.text('Düğümler'));
      await _pumpFrames(t, 4);
      expect(find.byType(NodeTopologySidebar), findsOneWidget);

      await t.tap(find.text('Denetçi'));
      await _pumpFrames(t, 4);
      expect(find.byType(NodeTopologyInspector), findsOneWidget);
      expect(t.takeException(), isNull);
    });
  });
}
