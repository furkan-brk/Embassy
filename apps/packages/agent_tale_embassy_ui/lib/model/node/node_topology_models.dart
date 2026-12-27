// Pure-Dart topology graph model, layout engine, and minimap geometry for the
// multi-node Embassy map workspace. All nodes and edges come from live node
// sessions, peers, directory entries, agreements, and tool links.
import 'dart:math' as math;
import 'dart:ui';

import 'package:flutter/foundation.dart';
import 'package:flutter/rendering.dart' show Matrix4;

import '../embassy_models.dart';
import 'node_fed_models.dart';
import 'node_models.dart';
import 'node_settings_models.dart';

/// Standard node card size on the topology canvas (world coordinates).
const double kTopologyCardWidth = 236.0;
const double kTopologyCardHeight = 114.0;

/// Virtual canvas plate extent and world-origin shift so negative coordinates
/// remain visible when nodes are dragged left/up.
const double kTopologyCanvasSize = 3200.0;
const double kTopologyCanvasOffset = 1200.0;

/// Floating minimap viewport dimensions.
const Size kTopologyMiniMapSize = Size(168, 108);

/// Allowed canvas zoom bounds.
const double kTopologyMinScale = 0.45;
const double kTopologyMaxScale = 1.75;

/// Largest zoom that fitting may pick, so a few nodes fill a wide canvas
/// without their cards becoming oversized.
const double kTopologyMaxFitScale = 1.5;

enum TopologyNodeKind { primary, managed, peer, directory }

enum TopologyEdgeState { active, trusted, pending, problem }

/// Read-only snapshot of one managed Embassy node session and its fetched
/// federation metadata.
class ManagedNodeSnapshot {
  const ManagedNodeSnapshot({
    required this.origin,
    required this.isPrimary,
    required this.signedIn,
    this.busy = false,
    this.displayName = '',
    this.wallet = '',
    this.roles = const {},
    this.health,
    this.identity,
    this.peers = const [],
    this.directory,
    this.agreements = const [],
    this.links = const [],
    this.logLines = const [],
  });

  final String origin;
  final bool isPrimary;
  final bool signedIn;
  final bool busy;
  final String displayName;
  final String wallet;
  final Set<NodeRole> roles;
  final NodeHealth? health;
  final NodeIdentitySummary? identity;
  final List<NodePeer> peers;
  final NodeDirectory? directory;
  final List<NodeAgreement> agreements;
  final List<EmbassyLink> links;
  final List<String> logLines;

  String get id => 'session:$origin';

  String get resolvedName {
    if (displayName.trim().isNotEmpty) return displayName.trim();
    final idName = identity?.displayName.trim() ?? '';
    if (idName.isNotEmpty) return idName;
    final uri = Uri.tryParse(origin);
    if (uri != null && uri.host.isNotEmpty) {
      return uri.hasPort ? '${uri.host}:${uri.port}' : uri.host;
    }
    return origin;
  }

  String get resolvedWallet {
    final op = identity?.operatorAddr.trim() ?? '';
    if (op.isNotEmpty) return op.toLowerCase();
    return wallet.trim().toLowerCase();
  }
}

/// One node rendered on the interactive topology canvas.
class TopologyNode {
  const TopologyNode({
    required this.id,
    required this.kind,
    required this.title,
    required this.subtitle,
    required this.position,
    this.wallet = '',
    this.endpoint = '',
    this.health,
    this.healthDetail,
    this.identity,
    this.trust,
    this.signedIn = false,
    this.busy = false,
    this.frozen = false,
    this.compromised = false,
    this.keyVersion = 0,
    this.roles = const {},
    this.agreementCount = 0,
    this.activeAgreementCount = 0,
    this.linkCount = 0,
    this.eventCount = 0,
    this.sessionOrigin,
    this.peer,
    this.directoryEntry,
  });

  final String id;
  final TopologyNodeKind kind;
  final String title;
  final String subtitle;
  final Offset position;
  final String wallet;
  final String endpoint;
  final NodeHealthState? health;
  final NodeHealth? healthDetail;
  final NodeIdentitySummary? identity;
  final PeerTrust? trust;
  final bool signedIn;
  final bool busy;
  final bool frozen;
  final bool compromised;
  final int keyVersion;
  final Set<NodeRole> roles;
  final int agreementCount;
  final int activeAgreementCount;
  final int linkCount;
  final int eventCount;
  final String? sessionOrigin;
  final NodePeer? peer;
  final NodeDirectoryEntry? directoryEntry;

  bool get isManaged =>
      kind == TopologyNodeKind.primary || kind == TopologyNodeKind.managed;

  Rect get rect => Rect.fromLTWH(
        position.dx,
        position.dy,
        kTopologyCardWidth,
        kTopologyCardHeight,
      );

  bool matchesQuery(String query) {
    final q = query.trim().toLowerCase();
    if (q.isEmpty) return true;
    return title.toLowerCase().contains(q) ||
        subtitle.toLowerCase().contains(q) ||
        wallet.toLowerCase().contains(q) ||
        endpoint.toLowerCase().contains(q);
  }

  TopologyNode copyWith({
    Offset? position,
    int? agreementCount,
    int? activeAgreementCount,
    int? linkCount,
  }) =>
      TopologyNode(
        id: id,
        kind: kind,
        title: title,
        subtitle: subtitle,
        position: position ?? this.position,
        wallet: wallet,
        endpoint: endpoint,
        health: health,
        healthDetail: healthDetail,
        identity: identity,
        trust: trust,
        signedIn: signedIn,
        busy: busy,
        frozen: frozen,
        compromised: compromised,
        keyVersion: keyVersion,
        roles: roles,
        agreementCount: agreementCount ?? this.agreementCount,
        activeAgreementCount: activeAgreementCount ?? this.activeAgreementCount,
        linkCount: linkCount ?? this.linkCount,
        eventCount: eventCount,
        sessionOrigin: sessionOrigin,
        peer: peer,
        directoryEntry: directoryEntry,
      );
}

/// One directed federation connection between two nodes on the topology map.
class TopologyEdge {
  const TopologyEdge({
    required this.id,
    required this.fromId,
    required this.toId,
    required this.state,
    required this.animated,
    this.trust,
    this.agreements = const [],
    this.links = const [],
  });

  final String id;
  final String fromId;
  final String toId;
  final TopologyEdgeState state;
  final bool animated;
  final PeerTrust? trust;
  final List<NodeAgreement> agreements;
  final List<EmbassyLink> links;

  int get activeAgreementCount =>
      agreements.where((a) => a.status == 'active').length;

  int get proposedAgreementCount =>
      agreements.where((a) => a.status == 'proposed').length;

  int get activeLinkCount => links.where((l) => l.state == 'active').length;

  @override
  bool operator ==(Object other) =>
      other is TopologyEdge &&
      other.id == id &&
      other.fromId == fromId &&
      other.toId == toId &&
      other.state == state &&
      other.animated == animated &&
      other.trust == trust &&
      listEquals(other.agreements, agreements) &&
      listEquals(other.links, links);

  @override
  int get hashCode => Object.hash(id, fromId, toId, state, animated, trust);
}

/// Complete live topology snapshot rendered by the canvas and panels.
class TopologyGraph {
  const TopologyGraph({
    required this.nodes,
    required this.edges,
  });

  final List<TopologyNode> nodes;
  final List<TopologyEdge> edges;

  bool get hasAnimatedEdges => edges.any((e) => e.animated);

  TopologyNode? nodeById(String? id) {
    if (id == null) return null;
    for (final n in nodes) {
      if (n.id == id) return n;
    }
    return null;
  }

  TopologyEdge? edgeById(String? id) {
    if (id == null) return null;
    for (final e in edges) {
      if (e.id == id) return e;
    }
    return null;
  }

  List<TopologyEdge> edgesForNode(String id) => [
        for (final e in edges)
          if (e.fromId == id || e.toId == id) e,
      ];
}

String _normOrigin(String raw) {
  final uri = Uri.tryParse(raw.trim());
  if (uri == null || uri.host.isEmpty) return raw.trim().toLowerCase();
  return uri.origin.toLowerCase();
}

String _shortId(String value) {
  final v = value.trim();
  if (v.length <= 14) return v;
  return '${v.substring(0, 6)}…${v.substring(v.length - 4)}';
}

/// Builds the live multi-node topology graph from managed sessions and their
/// discovered peers, directory entries, agreements, and tool links.
TopologyGraph buildTopologyGraph({
  required List<ManagedNodeSnapshot> sessions,
  Map<String, Offset> customPositions = const {},
}) {
  final nodesById = <String, TopologyNode>{};
  final walletToNodeId = <String, String>{};
  final originToNodeId = <String, String>{};

  // 1. Managed sessions (current node + any extra configured/added nodes).
  for (final s in sessions) {
    final wallet = s.resolvedWallet;
    final activeAgrs = s.agreements.where((a) => a.status == 'active').length;
    final activeLinks = s.links.where((l) => l.state == 'active').length;
    final node = TopologyNode(
      id: s.id,
      kind: s.isPrimary ? TopologyNodeKind.primary : TopologyNodeKind.managed,
      title: s.resolvedName,
      subtitle: wallet.isNotEmpty ? _shortId(wallet) : s.origin,
      position: Offset.zero,
      wallet: wallet,
      endpoint: s.origin,
      health: s.health?.status,
      healthDetail: s.health,
      identity: s.identity,
      signedIn: s.signedIn,
      busy: s.busy,
      frozen: s.identity?.frozen ?? false,
      keyVersion: s.identity?.keyVersion ?? 0,
      roles: s.roles,
      agreementCount: s.agreements.length,
      activeAgreementCount: activeAgrs,
      linkCount: activeLinks,
      eventCount: s.logLines.length,
      sessionOrigin: s.origin,
    );
    nodesById[node.id] = node;
    if (wallet.isNotEmpty) walletToNodeId[wallet] = node.id;
    originToNodeId[_normOrigin(s.origin)] = node.id;
  }

  // Index directory entries by lowercase wallet for richer peer metadata.
  final dirByWallet = <String, NodeDirectoryEntry>{};
  for (final s in sessions) {
    for (final entry in s.directory?.nodes ?? const <NodeDirectoryEntry>[]) {
      final w = entry.node.trim().toLowerCase();
      if (w.isNotEmpty) dirByWallet.putIfAbsent(w, () => entry);
    }
  }

  // 2. Paired peers and live federation edges.
  final edgesByKey = <String, TopologyEdge>{};
  final peerAgrCounts = <String, (int total, int active)>{};
  final peerLinkCounts = <String, int>{};

  String resolveTargetForWallet(
    String wallet, {
    String displayName = '',
    String endpoint = '',
    NodePeer? peer,
    NodeDirectoryEntry? dir,
  }) {
    final w = wallet.trim().toLowerCase();
    final existingByWallet = w.isEmpty ? null : walletToNodeId[w];
    if (existingByWallet != null) return existingByWallet;
    final normEp = endpoint.trim().isEmpty ? '' : _normOrigin(endpoint);
    final existingByOrigin = normEp.isEmpty ? null : originToNodeId[normEp];
    if (existingByOrigin != null) {
      if (w.isNotEmpty) walletToNodeId[w] = existingByOrigin;
      return existingByOrigin;
    }

    final id = 'peer:$w';
    if (!nodesById.containsKey(id)) {
      final entry = dir ?? dirByWallet[w];
      final title = displayName.trim().isNotEmpty
          ? displayName.trim()
          : (entry?.displayName.trim().isNotEmpty == true
              ? entry!.displayName.trim()
              : _shortId(w));
      final ep = endpoint.trim().isNotEmpty
          ? endpoint.trim()
          : (entry?.blobEndpoint.trim() ?? '');
      nodesById[id] = TopologyNode(
        id: id,
        kind: peer != null ? TopologyNodeKind.peer : TopologyNodeKind.directory,
        title: title,
        subtitle: _shortId(w),
        position: Offset.zero,
        wallet: w,
        endpoint: ep,
        trust: peer?.trust ?? entry?.trust,
        frozen: entry?.frozen ?? false,
        compromised: entry?.compromised ?? false,
        keyVersion: peer?.keyVersion ?? entry?.keyVersion ?? 0,
        peer: peer,
        directoryEntry: entry,
      );
      if (w.isNotEmpty) walletToNodeId[w] = id;
    }
    return id;
  }

  for (final s in sessions) {
    if (!s.signedIn) continue;
    final fromId = s.id;
    final peerMap = <String, NodePeer>{
      for (final p in s.peers)
        if (p.wallet.trim().isNotEmpty) p.wallet.trim().toLowerCase(): p,
    };

    // Include counterparties that appear in agreements or tool links even if
    // the peers list was omitted or empty.
    final connectedWallets = <String>{...peerMap.keys};
    for (final a in s.agreements) {
      final w = a.counterparty.trim().toLowerCase();
      if (w.isNotEmpty && !sameHex(w, s.resolvedWallet)) {
        connectedWallets.add(w);
      }
    }
    for (final l in s.links) {
      final w = l.peer.trim().toLowerCase();
      if (w.isNotEmpty && !sameHex(w, s.resolvedWallet)) {
        connectedWallets.add(w);
      }
    }

    for (final w in connectedWallets) {
      if (sameHex(w, s.resolvedWallet)) continue;
      final peer = peerMap[w];
      final entry = dirByWallet[w];
      final matchingAgrs = [
        for (final a in s.agreements)
          if (sameHex(a.counterparty, w)) a,
      ];
      final matchingLinks = [
        for (final l in s.links)
          if (sameHex(l.peer, w)) l,
      ];
      final agrPeerName = matchingAgrs
          .map((a) => a.counterpartyName)
          .firstWhere((n) => n.isNotEmpty, orElse: () => '');
      final linkPeerName = matchingLinks
          .map((l) => l.peerName)
          .firstWhere((n) => n.isNotEmpty, orElse: () => '');
      final fallbackName = (peer?.displayName.isNotEmpty == true)
          ? peer!.displayName
          : (agrPeerName.isNotEmpty ? agrPeerName : linkPeerName);

      final toId = resolveTargetForWallet(
        w,
        displayName: fallbackName,
        endpoint: peer?.endpoint ?? '',
        peer: peer,
        dir: entry,
      );
      if (toId == fromId) continue;

      final edgeId = '$fromId->$toId';
      final reverseId = '$toId->$fromId';
      if (edgesByKey.containsKey(edgeId) || edgesByKey.containsKey(reverseId)) {
        continue;
      }

      final trust = peer?.trust ?? entry?.trust;
      final isProblem = trust == PeerTrust.revoked ||
          trust == PeerTrust.rejected ||
          (entry?.frozen ?? false) ||
          (entry?.compromised ?? false);
      final hasActiveAgr = matchingAgrs.any((a) => a.status == 'active');
      final hasActiveLink = matchingLinks.any((l) => l.state == 'active');
      final isPending = trust == PeerTrust.pending ||
          (!hasActiveAgr &&
              !hasActiveLink &&
              (matchingAgrs.any((a) => a.status == 'proposed') ||
                  matchingLinks.any((l) => l.hasPending)));

      final state = isProblem
          ? TopologyEdgeState.problem
          : isPending
              ? TopologyEdgeState.pending
              : (hasActiveAgr || hasActiveLink)
                  ? TopologyEdgeState.active
                  : TopologyEdgeState.trusted;

      edgesByKey[edgeId] = TopologyEdge(
        id: edgeId,
        fromId: fromId,
        toId: toId,
        state: state,
        animated: state != TopologyEdgeState.problem,
        trust: trust,
        agreements: matchingAgrs,
        links: matchingLinks,
      );

      final prevAgr = peerAgrCounts[toId] ?? (0, 0);
      peerAgrCounts[toId] = (
        prevAgr.$1 + matchingAgrs.length,
        prevAgr.$2 + matchingAgrs.where((a) => a.status == 'active').length,
      );
      peerLinkCounts[toId] = (peerLinkCounts[toId] ?? 0) +
          matchingLinks.where((l) => l.state == 'active').length;
    }

    // 3. Unpaired directory nodes (shown in directory tier, no fake edges).
    for (final entry in s.directory?.nodes ?? const <NodeDirectoryEntry>[]) {
      final w = entry.node.trim().toLowerCase();
      if (w.isEmpty || entry.self || sameHex(w, s.resolvedWallet)) continue;
      if (walletToNodeId.containsKey(w)) continue;
      resolveTargetForWallet(
        w,
        displayName: entry.displayName,
        endpoint: entry.blobEndpoint,
        dir: entry,
      );
    }
  }

  // Enrich peer nodes with aggregated agreement/link counts.
  final rawNodes = [
    for (final n in nodesById.values)
      if (!n.isManaged)
        n.copyWith(
          agreementCount: peerAgrCounts[n.id]?.$1 ?? 0,
          activeAgreementCount: peerAgrCounts[n.id]?.$2 ?? 0,
          linkCount: peerLinkCounts[n.id] ?? 0,
        )
      else
        n,
  ];

  final laidOut = layoutTopologyNodes(
    rawNodes,
    customPositions: customPositions,
  );
  return TopologyGraph(nodes: laidOut, edges: edgesByKey.values.toList());
}

/// Computes a balanced, hub-and-spoke horizontal layout for [nodes] while
/// respecting any user-dragged coordinates in [customPositions].
List<TopologyNode> layoutTopologyNodes(
  List<TopologyNode> nodes, {
  Map<String, Offset> customPositions = const {},
}) {
  final managed = [
    for (final n in nodes)
      if (n.isManaged) n,
  ];
  final peers = [
    for (final n in nodes)
      if (n.kind == TopologyNodeKind.peer) n,
  ];
  final directory = [
    for (final n in nodes)
      if (n.kind == TopologyNodeKind.directory) n,
  ];

  const colGap = 356.0;
  const rowGap = 152.0;
  const originX = 120.0;
  const centerY = 260.0;

  final auto = <String, Offset>{};

  void placeColumn(List<TopologyNode> items, double x) {
    if (items.isEmpty) return;
    final totalH = (items.length - 1) * rowGap + kTopologyCardHeight;
    final startY = centerY - totalH / 2;
    for (var i = 0; i < items.length; i++) {
      auto[items[i].id] = Offset(x, startY + i * rowGap);
    }
  }

  placeColumn(managed, originX);

  if (peers.length <= 4) {
    placeColumn(peers, originX + colGap);
  } else {
    final half = (peers.length / 2).ceil();
    placeColumn(peers.sublist(0, half), originX + colGap);
    placeColumn(peers.sublist(half), originX + colGap * 2);
  }

  final dirCol = peers.isEmpty
      ? originX + colGap
      : (peers.length <= 4 ? originX + colGap * 2 : originX + colGap * 3);
  placeColumn(directory, dirCol);

  return [
    for (final n in nodes)
      n.copyWith(position: customPositions[n.id] ?? auto[n.id] ?? Offset.zero),
  ];
}

/// Union bounding box of all topology nodes in world coordinates.
Rect topologyBounds(List<TopologyNode> nodes) {
  if (nodes.isEmpty) {
    return const Rect.fromLTWH(0, 0, kTopologyCardWidth, kTopologyCardHeight);
  }
  var bounds = nodes.first.rect;
  for (final n in nodes.skip(1)) {
    bounds = bounds.expandToInclude(n.rect);
  }
  return bounds;
}

/// Builds a uniform 2D scale + translation [Matrix4] whose Z-axis matches
/// [scale] so `getMaxScaleOnAxis()` stays accurate below 100% zoom.
Matrix4 topologyTransformMatrix(double scale, double tx, double ty) =>
    Matrix4.identity()
      ..setEntry(0, 0, scale)
      ..setEntry(1, 1, scale)
      ..setEntry(2, 2, scale)
      ..setEntry(0, 3, tx)
      ..setEntry(1, 3, ty);

/// Computes an [InteractiveViewer] matrix that centers and fits [bounds]
/// inside [viewport] with generous breathing room.
Matrix4 fitTopologyTransform({
  required Rect bounds,
  required Size viewport,
  double padding = 48.0,
}) {
  if (viewport.width <= 0 || viewport.height <= 0) return Matrix4.identity();
  final availW = math.max(1.0, viewport.width - padding * 2);
  final availH = math.max(1.0, viewport.height - padding * 2);
  final fitX = availW / math.max(1.0, bounds.width);
  final fitY = availH / math.max(1.0, bounds.height);
  final scale =
      math.min(fitX, fitY).clamp(kTopologyMinScale, kTopologyMaxFitScale);
  final center = bounds.center;
  final tx = viewport.width / 2 - (center.dx + kTopologyCanvasOffset) * scale;
  final ty = viewport.height / 2 - (center.dy + kTopologyCanvasOffset) * scale;
  return topologyTransformMatrix(scale, tx, ty);
}

/// Returns the translation that centers [world] inside [viewport] at [scale].
Offset topologyTranslationCentering({
  required Offset world,
  required Size viewport,
  required double scale,
}) =>
    Offset(
      viewport.width / 2 - (world.dx + kTopologyCanvasOffset) * scale,
      viewport.height / 2 - (world.dy + kTopologyCanvasOffset) * scale,
    );

/// Computes the currently visible world rectangle from an InteractiveViewer
/// matrix.
Rect topologyVisibleWorldRect({
  required Size viewport,
  required Matrix4 matrix,
}) {
  final scale = matrix.storage[0];
  if (scale <= 0) return Rect.zero;
  final tx = matrix.storage[12];
  final ty = matrix.storage[13];
  final left = (-tx / scale) - kTopologyCanvasOffset;
  final top = (-ty / scale) - kTopologyCanvasOffset;
  return Rect.fromLTWH(
    left,
    top,
    viewport.width / scale,
    viewport.height / scale,
  );
}

/// Coordinate mapper between world coordinates and the bottom-right minimap.
class TopologyMiniMapGeometry {
  TopologyMiniMapGeometry({
    required Rect bounds,
    this.mapSize = kTopologyMiniMapSize,
    this.worldPadding = 120.0,
  }) : _world = bounds.inflate(worldPadding) {
    final sx = mapSize.width / math.max(1.0, _world.width);
    final sy = mapSize.height / math.max(1.0, _world.height);
    _scale = math.min(sx, sy);
    final drawnW = _world.width * _scale;
    final drawnH = _world.height * _scale;
    _origin = Offset(
      (mapSize.width - drawnW) / 2,
      (mapSize.height - drawnH) / 2,
    );
  }

  final Size mapSize;
  final double worldPadding;
  final Rect _world;
  late final double _scale;
  late final Offset _origin;

  Offset pointToMap(Offset world) => Offset(
        _origin.dx + (world.dx - _world.left) * _scale,
        _origin.dy + (world.dy - _world.top) * _scale,
      );

  Rect rectToMap(Rect world) {
    final tl = pointToMap(world.topLeft);
    return Rect.fromLTWH(
      tl.dx,
      tl.dy,
      world.width * _scale,
      world.height * _scale,
    );
  }

  Offset toWorld(Offset local) => Offset(
        _world.left + (local.dx - _origin.dx) / _scale,
        _world.top + (local.dy - _origin.dy) / _scale,
      );
}
