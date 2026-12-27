// Interactive multi-node topology map canvas: infinite dot-grid background,
// draggable node cards with connection ports, animated flowing bezier links,
// floating zoom controls, and collapsible minimap — styled in Embassy's
// warm editorial palette with standard shared controls.
import 'dart:async';
import 'dart:math' as math;

import 'package:agent_tale_core/agent_tale_core.dart';
import 'package:flutter/foundation.dart';
import 'package:flutter/material.dart';

import '../../../../model/node/node_fed_models.dart';
import '../../../../model/node/node_models.dart';
import '../../../../model/node/node_topology_models.dart';
import '../partners/node_partner_widgets.dart';
import '../settings/node_health_list.dart';

/// Identity color of a node card, its ports, roster icon and minimap block:
/// it says whose node it is and never changes with health or trust. State has
/// its own color, see [topologyNodeStatusColor].
Color topologyNodeAccent(AppColors c, TopologyNode node) => switch (node.kind) {
      TopologyNodeKind.primary || TopologyNodeKind.managed => c.info,
      TopologyNodeKind.peer => c.peerNode,
      TopologyNodeKind.directory => c.textM,
    };

/// State color of a node: health for managed nodes, trust for partners.
Color topologyNodeStatusColor(AppColors c, TopologyNode node) {
  if (node.frozen || node.compromised) return c.error;
  if (node.isManaged) {
    if (!node.signedIn) return c.textM;
    return nodeHealthColor(c, node.health ?? NodeHealthState.unknown);
  }
  return nodeTrustColor(c, node.trust ?? PeerTrust.unknown);
}

/// State color of a connection, for its status label in the inspector.
Color topologyEdgeColor(AppColors c, TopologyEdge edge) => switch (edge.state) {
      TopologyEdgeState.active => c.success,
      TopologyEdgeState.trusted => c.primary,
      TopologyEdgeState.pending => c.warning,
      TopologyEdgeState.problem => c.error,
    };

/// Line color of a connection on the map. A working connection stays neutral;
/// only a pending or broken one is colored.
Color topologyEdgeLineColor(AppColors c, TopologyEdge edge) =>
    switch (edge.state) {
      TopologyEdgeState.active || TopologyEdgeState.trusted => c.textM,
      TopologyEdgeState.pending ||
      TopologyEdgeState.problem =>
        topologyEdgeColor(c, edge),
    };

/// Concise human-readable badge text placed at an edge midpoint.
String topologyEdgeBadgeLabel(BuildContext context, TopologyEdge edge) {
  final parts = <String>[];
  if (edge.activeAgreementCount > 0) {
    parts.add(
      context.l10n.embassyTopologyCanvasActiveAgreementCountAgreements(
        edge.activeAgreementCount,
      ),
    );
  } else if (edge.proposedAgreementCount > 0) {
    parts.add(context.l10n.embassyTopologyCanvasProposalPending);
  }
  if (edge.activeLinkCount > 0) {
    parts.add(
      context.l10n
          .embassyTopologyCanvasActiveLinkCountLinks(edge.activeLinkCount),
    );
  }
  if (parts.isNotEmpty) return parts.join(' · ');
  return switch (edge.state) {
    TopologyEdgeState.active ||
    TopologyEdgeState.trusted =>
      context.l10n.embassyPeerTrustTrusted,
    TopologyEdgeState.pending => context.l10n.embassyTopologyCanvasPending,
    TopologyEdgeState.problem => edge.trust != null
        ? nodeTrustLabel(context, edge.trust!)
        : context.l10n.embassyTopologyCanvasIssue,
  };
}

/// Computes the two attachment points between [from] and [to] in world space,
/// flipping left/right ports smoothly if a node is dragged across its neighbor.
({Offset start, Offset end, bool reverse}) topologyEdgeEndpoints(
  TopologyNode from,
  TopologyNode to,
) {
  final fr = from.rect;
  final tr = to.rect;
  if (tr.center.dx >= fr.center.dx) {
    return (start: fr.centerRight, end: tr.centerLeft, reverse: false);
  }
  return (start: fr.centerLeft, end: tr.centerRight, reverse: true);
}

/// Interactive pan/zoom topology canvas with animated links, draggable node
/// cards, zoom pill, and collapsible minimap.
class NodeTopologyCanvas extends StatefulWidget {
  const NodeTopologyCanvas({
    super.key,
    required this.graph,
    required this.viewCtrl,
    required this.onSelectNode,
    required this.onSelectEdge,
    required this.onClearSelection,
    required this.onNodeMoved,
    required this.onZoomIn,
    required this.onZoomOut,
    required this.onFitToCanvas,
    required this.autoFit,
    required this.onViewMoved,
    this.selectedNodeId,
    this.selectedEdgeId,
    this.showMiniMap = true,
    this.extraTopRightInset = 0,
    this.extraBottomRightInset = 0,
  });

  final TopologyGraph graph;
  final TransformationController viewCtrl;
  final String? selectedNodeId;
  final String? selectedEdgeId;
  final ValueChanged<String> onSelectNode;
  final ValueChanged<String> onSelectEdge;
  final VoidCallback onClearSelection;
  final void Function(String id, Offset position) onNodeMoved;
  final VoidCallback onZoomIn;
  final VoidCallback onZoomOut;
  final VoidCallback onFitToCanvas;

  /// Whether the map keeps refitting itself as nodes or the canvas size change.
  final bool autoFit;

  /// The user panned or zoomed the map directly.
  final VoidCallback onViewMoved;
  final bool showMiniMap;

  /// Extra end inset for the top-right zoom bar when the right inspector is
  /// closed and its edge re-open toggle sits at the top-right corner.
  final double extraTopRightInset;

  /// Extra end inset for the bottom-right minimap when the right inspector is
  /// closed, so the shell's floating Dungeon Master button never overlaps it.
  final double extraBottomRightInset;

  @override
  State<NodeTopologyCanvas> createState() => _NodeTopologyCanvasState();
}

class _NodeTopologyCanvasState extends State<NodeTopologyCanvas>
    with SingleTickerProviderStateMixin {
  final GlobalKey _contentKey = GlobalKey();
  late final AnimationController _dashCtrl = AnimationController(
    vsync: this,
    duration: AppAnimations.dashLoop,
  );

  String? _draggingNodeId;
  int _lastAutoFitNodeCount = 0;
  Size _lastFitViewport = Size.zero;
  Size _lastViewport = Size.zero;
  Timer? _refitTimer;
  Offset? _bgDownPos;

  void _syncAnimation() {
    final animate = widget.graph.hasAnimatedEdges &&
        !MediaQuery.disableAnimationsOf(context);
    if (animate && !_dashCtrl.isAnimating) {
      _dashCtrl.repeat();
    } else if (!animate && _dashCtrl.isAnimating) {
      _dashCtrl.stop();
    }
  }

  @override
  void didChangeDependencies() {
    super.didChangeDependencies();
    _syncAnimation();
  }

  @override
  void didUpdateWidget(covariant NodeTopologyCanvas oldWidget) {
    super.didUpdateWidget(oldWidget);
    _syncAnimation();
  }

  @override
  void dispose() {
    _refitTimer?.cancel();
    _dashCtrl.dispose();
    super.dispose();
  }

  Offset? _toContentSpace(Offset global) {
    final box = _contentKey.currentContext?.findRenderObject() as RenderBox?;
    if (box == null || !box.hasSize) return null;
    final local = box.globalToLocal(global);
    return Offset(
      local.dx - kTopologyCanvasOffset,
      local.dy - kTopologyCanvasOffset,
    );
  }

  void _scheduleAutoFit(Size viewport) {
    final count = widget.graph.nodes.length;
    if (!widget.autoFit ||
        viewport.width <= 0 ||
        viewport.height <= 0 ||
        count == 0) {
      return;
    }
    final nodesChanged = count != _lastAutoFitNodeCount;
    if (!nodesChanged && viewport == _lastFitViewport) return;
    _lastAutoFitNodeCount = count;
    _lastFitViewport = viewport;
    _refitTimer?.cancel();
    if (nodesChanged) {
      WidgetsBinding.instance.addPostFrameCallback((_) => _autoFitNow());
    } else {
      // Every frame of a window resize or panel slide restarts the wait, so the
      // map refits once, when the canvas size has settled.
      _refitTimer = Timer(AppAnimations.hoverDuration, _autoFitNow);
    }
  }

  void _autoFitNow() {
    if (!mounted || !widget.autoFit) return;
    widget.viewCtrl.value = fitTopologyTransform(
      bounds: topologyBounds(widget.graph.nodes),
      viewport: _lastViewport,
    );
  }

  @override
  Widget build(BuildContext context) {
    final c = context.colors;
    final graph = widget.graph;
    final nodesById = {for (final n in graph.nodes) n.id: n};

    final drawnEdges = <_DrawnTopologyEdge>[];
    final edgeMidpoints = <({TopologyEdge edge, Offset center, Color color})>[];
    for (final e in graph.edges) {
      final from = nodesById[e.fromId];
      final to = nodesById[e.toId];
      if (from == null || to == null) continue;
      final pts = topologyEdgeEndpoints(from, to);
      final color = topologyEdgeLineColor(c, e);
      final selected = e.id == widget.selectedEdgeId;
      drawnEdges.add(
        (
          id: e.id,
          from: pts.start,
          to: pts.end,
          color: color,
          animated: e.animated,
          selected: selected,
        ),
      );
      edgeMidpoints.add(
        (
          edge: e,
          center: Offset(
            (pts.start.dx + pts.end.dx) / 2,
            (pts.start.dy + pts.end.dy) / 2,
          ),
          color: color,
        ),
      );
    }

    return ColoredBox(
      color: c.bg,
      child: LayoutBuilder(
        builder: (context, constraints) {
          final viewport = Size(constraints.maxWidth, constraints.maxHeight);
          _lastViewport = viewport;
          _scheduleAutoFit(viewport);
          final compactMap = AppBreakpoints.isMobile(viewport.width);
          final overlayDur = MediaQuery.disableAnimationsOf(context)
              ? Duration.zero
              : AppAnimations.transitionDuration;

          return Stack(
            children: [
              // 1. Infinite dot-grid paper backdrop.
              Positioned.fill(
                child: RepaintBoundary(
                  child: AnimatedBuilder(
                    animation: widget.viewCtrl,
                    builder: (_, __) => CustomPaint(
                      painter: _TopologyDotGridPainter(
                        transform: widget.viewCtrl.value,
                        color: c.border.withValues(alpha: 0.72),
                      ),
                    ),
                  ),
                ),
              ),

              // 2. Interactive pan/zoom graph surface.
              Positioned.fill(
                child: InteractiveViewer(
                  key: const ValueKey('topology-interactive-viewer'),
                  transformationController: widget.viewCtrl,
                  constrained: false,
                  minScale: kTopologyMinScale,
                  maxScale: kTopologyMaxScale,
                  boundaryMargin: const EdgeInsets.all(kTopologyCanvasOffset),
                  panEnabled: _draggingNodeId == null,
                  // A plain click also starts an interaction; only real movement
                  // counts as the user taking over the view.
                  onInteractionUpdate: (d) {
                    if (d.scale != 1 || d.focalPointDelta != Offset.zero) {
                      widget.onViewMoved();
                    }
                  },
                  child: SizedBox(
                    key: _contentKey,
                    width: kTopologyCanvasSize,
                    height: kTopologyCanvasSize,
                    child: Stack(
                      clipBehavior: Clip.none,
                      children: [
                        // Empty-space click clears edge selection.
                        Positioned.fill(
                          child: Listener(
                            behavior: HitTestBehavior.translucent,
                            onPointerDown: (e) => _bgDownPos = e.position,
                            onPointerUp: (e) {
                              final start = _bgDownPos;
                              _bgDownPos = null;
                              if (start != null &&
                                  (e.position - start).distance < 6) {
                                widget.onClearSelection();
                              }
                            },
                          ),
                        ),

                        // Animated bezier connections.
                        Positioned.fill(
                          child: IgnorePointer(
                            child: CustomPaint(
                              painter: _TopologyEdgesPainter(
                                edges: drawnEdges,
                                selectedColor: c.primary,
                                portFill: c.elevated,
                                dashAnimation: _dashCtrl,
                              ),
                            ),
                          ),
                        ),

                        // Clickable midpoint badges on each edge.
                        for (final item in edgeMidpoints)
                          Positioned(
                            left: item.center.dx +
                                kTopologyCanvasOffset -
                                _kEdgeBadgeHalfW,
                            top: item.center.dy +
                                kTopologyCanvasOffset -
                                _kEdgeBadgeHalfH,
                            width: _kEdgeBadgeHalfW * 2,
                            height: _kEdgeBadgeHalfH * 2,
                            child: Center(
                              child: NodeTopologyEdgeBadge(
                                key: ValueKey('topology-edge-${item.edge.id}'),
                                label: topologyEdgeBadgeLabel(
                                  context,
                                  item.edge,
                                ),
                                color: item.edge.id == widget.selectedEdgeId
                                    ? c.primary
                                    : item.color,
                                selected: item.edge.id == widget.selectedEdgeId,
                                onTap: () => widget.onSelectEdge(item.edge.id),
                              ),
                            ),
                          ),

                        // Draggable node cards.
                        for (final node in graph.nodes)
                          Positioned(
                            left: node.position.dx + kTopologyCanvasOffset,
                            top: node.position.dy + kTopologyCanvasOffset,
                            width: kTopologyCardWidth,
                            child: NodeTopologyCard(
                              key: ValueKey('topology-node-${node.id}'),
                              node: node,
                              selected: node.id == widget.selectedNodeId,
                              hasIncomingPort:
                                  graph.edges.any((e) => e.toId == node.id),
                              hasOutgoingPort:
                                  graph.edges.any((e) => e.fromId == node.id),
                              toContentSpace: _toContentSpace,
                              onDragChanged: (dragging) {
                                setState(() {
                                  _draggingNodeId = dragging ? node.id : null;
                                });
                              },
                              onTap: () => widget.onSelectNode(node.id),
                              onMoved: (pos) =>
                                  widget.onNodeMoved(node.id, pos),
                            ),
                          ),
                      ],
                    ),
                  ),
                ),
              ),

              // 3. Floating top-right Zoom & Fit control pill.
              AnimatedPositionedDirectional(
                duration: overlayDur,
                curve: Curves.easeInOutCubic,
                top: AppSpacing.x12,
                end: AppSpacing.x12 + widget.extraTopRightInset,
                child: AnimatedBuilder(
                  animation: widget.viewCtrl,
                  builder: (_, __) => NodeTopologyZoomBar(
                    scale: widget.viewCtrl.value.storage[0],
                    onZoomIn: widget.onZoomIn,
                    onZoomOut: widget.onZoomOut,
                    onFit: widget.onFitToCanvas,
                  ),
                ),
              ),

              // 4. Floating bottom-right collapsible MiniMap.
              if (widget.showMiniMap && !compactMap && graph.nodes.isNotEmpty)
                AnimatedPositionedDirectional(
                  duration: overlayDur,
                  curve: Curves.easeInOutCubic,
                  bottom: AppSpacing.x12,
                  end: AppSpacing.x12 + widget.extraBottomRightInset,
                  child: NodeTopologyMiniMap(
                    graph: graph,
                    viewCtrl: widget.viewCtrl,
                    viewport: _lastViewport,
                    onViewMoved: widget.onViewMoved,
                    selectedNodeId: widget.selectedNodeId,
                  ),
                ),
            ],
          );
        },
      ),
    );
  }

  static const double _kEdgeBadgeHalfW = 76.0;
  static const double _kEdgeBadgeHalfH = 15.0;
}

/// Crisp clickable pill rendered at the midpoint of an edge.
class NodeTopologyEdgeBadge extends StatelessWidget {
  const NodeTopologyEdgeBadge({
    super.key,
    required this.label,
    required this.color,
    required this.selected,
    required this.onTap,
  });

  final String label;
  final Color color;
  final bool selected;
  final VoidCallback onTap;

  @override
  Widget build(BuildContext context) {
    final c = context.colors;
    return Semantics(
      button: true,
      selected: selected,
      label: label,
      child: AppFocusRing(
        radius: AppRadius.pill,
        onTap: onTap,
        child: Container(
          padding: const EdgeInsets.symmetric(
            horizontal: AppSpacing.x8,
            vertical: AppSpacing.x3,
          ),
          decoration: BoxDecoration(
            color: selected
                ? Color.alphaBlend(
                    c.primary.withValues(alpha: 0.12),
                    c.elevated,
                  )
                : c.elevated,
            borderRadius: BorderRadius.circular(AppRadius.pill),
            border: Border.all(
              color: selected ? c.primary : color.withValues(alpha: 0.45),
              width: selected ? 1.5 : 1,
            ),
            boxShadow: AppShadows.sm(context),
          ),
          child: Text(
            label,
            maxLines: 1,
            overflow: TextOverflow.ellipsis,
            style: context.type.micro.copyWith(
              color: selected ? c.primaryText : c.textB,
              fontWeight: FontWeight.w600,
            ),
          ),
        ),
      ),
    );
  }
}

/// Draggable, selectable node card rendered on the topology canvas.
class NodeTopologyCard extends StatefulWidget {
  const NodeTopologyCard({
    super.key,
    required this.node,
    required this.selected,
    required this.hasIncomingPort,
    required this.hasOutgoingPort,
    required this.toContentSpace,
    required this.onDragChanged,
    required this.onTap,
    required this.onMoved,
  });

  final TopologyNode node;
  final bool selected;
  final bool hasIncomingPort;
  final bool hasOutgoingPort;
  final Offset? Function(Offset global) toContentSpace;
  final ValueChanged<bool> onDragChanged;
  final VoidCallback onTap;
  final ValueChanged<Offset> onMoved;

  @override
  State<NodeTopologyCard> createState() => _NodeTopologyCardState();
}

class _NodeTopologyCardState extends State<NodeTopologyCard> {
  Offset? _downGlobal;
  Offset? _downContent;
  Offset? _originPos;
  bool _moved = false;

  void _endDrag({required bool fireTap}) {
    final shouldTap = fireTap && !_moved && _downGlobal != null;
    _downGlobal = null;
    _downContent = null;
    _originPos = null;
    _moved = false;
    widget.onDragChanged(false);
    if (shouldTap) widget.onTap();
  }

  String _kindBadge(BuildContext context, TopologyNode n) => switch (n.kind) {
        TopologyNodeKind.primary => context.l10n.embassyNodeTitle,
        TopologyNodeKind.managed => context.l10n.embassyTopologyCanvasManaged,
        TopologyNodeKind.peer => context.l10n.embassyTopologyCanvasPeerNode,
        TopologyNodeKind.directory =>
          context.l10n.embassyTopologyCanvasDirectory,
      };

  LineIconGlyph _kindIcon(TopologyNode n) => switch (n.kind) {
        TopologyNodeKind.primary ||
        TopologyNodeKind.managed =>
          LineIconGlyph.db,
        TopologyNodeKind.peer => LineIconGlyph.globe,
        TopologyNodeKind.directory => LineIconGlyph.network,
      };

  LineIconGlyph _statusIcon(TopologyNode n) {
    if (n.frozen || n.compromised) return LineIconGlyph.alertCircle;
    if (n.isManaged) {
      if (!n.signedIn) return LineIconGlyph.lock;
      return switch (n.health) {
        NodeHealthState.ok => LineIconGlyph.checkCircle,
        NodeHealthState.down => LineIconGlyph.alertCircle,
        NodeHealthState.degraded => LineIconGlyph.alert,
        _ => LineIconGlyph.clock,
      };
    }
    return switch (n.trust) {
      PeerTrust.trusted => LineIconGlyph.checkCircle,
      PeerTrust.pending => LineIconGlyph.clock,
      PeerTrust.revoked || PeerTrust.rejected => LineIconGlyph.alertCircle,
      _ => LineIconGlyph.globe,
    };
  }

  String _metaLine(BuildContext context, TopologyNode n) {
    final l = context.l10n;

    if (n.frozen) return context.l10n.embassyTopologyCanvasFrozen;
    if (n.isManaged) {
      if (!n.signedIn) return l.embassyNodeLoginTitle;
      final parts = <String>[
        nodeHealthLabel(l, n.health),
        if (n.roles.isNotEmpty)
          context.l10n.embassyTopologyCanvasCountRoles(n.roles.length),
        if (n.eventCount > 0)
          context.l10n.embassyTopologyCanvasEventCountEvents(n.eventCount),
      ];
      return parts.join(' · ');
    }
    final parts = <String>[
      if (n.trust != null) nodeTrustLabel(context, n.trust!),
      if (n.activeAgreementCount > 0)
        context.l10n.embassyTopologyCanvasActiveAgreementCountAgr(
          n.activeAgreementCount,
        ),
      if (n.linkCount > 0)
        context.l10n.embassyTopologyCanvasLinkCountLinks(n.linkCount),
    ];
    if (parts.isEmpty) return context.l10n.embassyPeerDirectory;
    return parts.join(' · ');
  }

  @override
  Widget build(BuildContext context) {
    final c = context.colors;
    final node = widget.node;
    final accent = topologyNodeAccent(c, node);
    final selected = widget.selected;
    final kindLabel = context.upper(_kindBadge(context, node));
    final meta = _metaLine(context, node);

    return Semantics(
      button: true,
      selected: selected,
      label: '${node.title}, $meta',
      child: Listener(
        onPointerDown: (e) {
          _downGlobal = e.position;
          _downContent = widget.toContentSpace(e.position);
          _originPos = node.position;
          _moved = false;
          widget.onDragChanged(true);
        },
        onPointerMove: (e) {
          final startG = _downGlobal;
          final startC = _downContent;
          final origin = _originPos;
          if (startG == null || startC == null || origin == null) return;
          if (!_moved && (e.position - startG).distance > 4.0) {
            _moved = true;
          }
          if (!_moved) return;
          final nowC = widget.toContentSpace(e.position);
          if (nowC == null) return;
          widget.onMoved(origin + (nowC - startC));
        },
        onPointerUp: (_) => _endDrag(fireTap: true),
        onPointerCancel: (_) => _endDrag(fireTap: false),
        child: MouseRegion(
          cursor: SystemMouseCursors.grab,
          child: AppFocusRing(
            onTap: widget.onTap,
            child: Stack(
              clipBehavior: Clip.none,
              children: [
                Container(
                  constraints: const BoxConstraints(
                    minHeight: kTopologyCardHeight,
                  ),
                  decoration: BoxDecoration(
                    color: c.elevated,
                    borderRadius: BorderRadius.circular(AppRadius.md),
                    border: Border.all(
                      color: selected ? c.primary : c.border,
                      width: selected ? 2 : 1,
                    ),
                    boxShadow: selected
                        ? AppShadows.lg(context)
                        : AppShadows.sm(context),
                  ),
                  clipBehavior: Clip.antiAlias,
                  child: Column(
                    mainAxisSize: MainAxisSize.min,
                    crossAxisAlignment: CrossAxisAlignment.stretch,
                    children: [
                      // Tinted category header band (Legend anatomy in Embassy palette).
                      Container(
                        padding: const EdgeInsets.symmetric(
                          horizontal: AppSpacing.x12,
                          vertical: AppSpacing.x7,
                        ),
                        decoration: BoxDecoration(
                          color: accent.withValues(alpha: 0.12),
                          border: Border(
                            bottom: BorderSide(
                              color: accent.withValues(alpha: 0.22),
                            ),
                          ),
                        ),
                        child: Row(
                          children: [
                            LineIcon(_kindIcon(node), size: 14, color: accent),
                            const Gap(AppSpacing.x6),
                            Expanded(
                              child: Text(
                                kindLabel,
                                maxLines: 1,
                                overflow: TextOverflow.ellipsis,
                                style: context.type.micro.copyWith(
                                  fontWeight: FontWeight.w700,
                                  color: accent,
                                ),
                              ),
                            ),
                            const Gap(AppSpacing.x6),
                            LineIcon(
                              _statusIcon(node),
                              size: 14,
                              color: topologyNodeStatusColor(c, node),
                            ),
                          ],
                        ),
                      ),
                      // Card body: title, address/origin, and live status summary.
                      Padding(
                        padding: const EdgeInsets.symmetric(
                          horizontal: AppSpacing.x12,
                          vertical: AppSpacing.x10,
                        ),
                        child: Column(
                          mainAxisSize: MainAxisSize.min,
                          crossAxisAlignment: CrossAxisAlignment.start,
                          children: [
                            Text(
                              node.title,
                              maxLines: 1,
                              overflow: TextOverflow.ellipsis,
                              style: context.type.body.copyWith(
                                color: c.textH,
                                fontWeight: FontWeight.w700,
                              ),
                            ),
                            const Gap(AppSpacing.x2),
                            Text(
                              node.subtitle,
                              maxLines: 1,
                              overflow: TextOverflow.ellipsis,
                              style: context.type.monoSmall.copyWith(
                                color: c.textM,
                              ),
                            ),
                            const Gap(AppSpacing.x6),
                            Text(
                              meta,
                              maxLines: 1,
                              overflow: TextOverflow.ellipsis,
                              style: context.type.micro.copyWith(
                                color: c.textB,
                                fontWeight: FontWeight.w500,
                              ),
                            ),
                          ],
                        ),
                      ),
                    ],
                  ),
                ),
                // Ringed left/right connection ports.
                if (widget.hasIncomingPort || !node.isManaged)
                  Positioned.fill(
                    child: Align(
                      alignment: Alignment.centerLeft,
                      child: Transform.translate(
                        offset: const Offset(-6, 0),
                        child: TopologyPortRing(
                          color: selected ? c.primary : accent,
                          fill: c.elevated,
                        ),
                      ),
                    ),
                  ),
                if (widget.hasOutgoingPort || node.isManaged)
                  Positioned.fill(
                    child: Align(
                      alignment: Alignment.centerRight,
                      child: Transform.translate(
                        offset: const Offset(6, 0),
                        child: TopologyPortRing(
                          color: selected ? c.primary : accent,
                          fill: c.elevated,
                        ),
                      ),
                    ),
                  ),
              ],
            ),
          ),
        ),
      ),
    );
  }
}

/// Ringed connection port marker anchored on a topology card edge.
class TopologyPortRing extends StatelessWidget {
  const TopologyPortRing({super.key, required this.color, required this.fill});

  final Color color;
  final Color fill;

  @override
  Widget build(BuildContext context) => Container(
        width: 11,
        height: 11,
        decoration: BoxDecoration(
          color: fill,
          shape: BoxShape.circle,
          border: Border.all(color: color, width: 2),
        ),
      );
}

/// Top-right floating zoom & fit-to-canvas toolbar pill.
class NodeTopologyZoomBar extends StatelessWidget {
  const NodeTopologyZoomBar({
    super.key,
    required this.scale,
    required this.onZoomIn,
    required this.onZoomOut,
    required this.onFit,
  });

  final double scale;
  final VoidCallback onZoomIn;
  final VoidCallback onZoomOut;
  final VoidCallback onFit;

  @override
  Widget build(BuildContext context) {
    final c = context.colors;
    final pct = '${(scale * 100).round()}%';
    return Container(
      padding: const EdgeInsets.symmetric(
        horizontal: AppSpacing.x6,
        vertical: AppSpacing.x4,
      ),
      decoration: BoxDecoration(
        color: c.elevated,
        border: Border.all(color: c.border),
        borderRadius: BorderRadius.circular(AppRadius.md),
        boxShadow: AppShadows.md(context),
      ),
      child: Row(
        mainAxisSize: MainAxisSize.min,
        children: [
          Padding(
            padding: const EdgeInsets.symmetric(horizontal: AppSpacing.x6),
            child: Text(
              pct,
              style: context.type.monoSmall.copyWith(color: c.textM),
            ),
          ),
          _zoomDivider(c),
          AppIconButton(
            icon: LineIconGlyph.plus,
            tooltip: context.l10n.embassyTopologyCanvasZoomIn,
            size: AppIconButtonSize.sm,
            onPressed: onZoomIn,
          ),
          _zoomDivider(c),
          AppIconButton(
            icon: LineIconGlyph.minus,
            tooltip: context.l10n.embassyTopologyCanvasZoomOut,
            size: AppIconButtonSize.sm,
            onPressed: onZoomOut,
          ),
          _zoomDivider(c),
          AppIconButton(
            icon: LineIconGlyph.fitScreen,
            tooltip: context.l10n.embassyTopologyCanvasFitToView,
            size: AppIconButtonSize.sm,
            onPressed: onFit,
          ),
        ],
      ),
    );
  }

  Widget _zoomDivider(AppColors c) => Container(
        width: 1,
        height: 18,
        color: c.hairline,
        margin: const EdgeInsets.symmetric(horizontal: AppSpacing.x2),
      );
}

/// Bottom-right collapsible minimap (mirrors Legend's `Map` overview card).
class NodeTopologyMiniMap extends StatefulWidget {
  const NodeTopologyMiniMap({
    super.key,
    required this.graph,
    required this.viewCtrl,
    required this.viewport,
    required this.onViewMoved,
    this.selectedNodeId,
  });

  final TopologyGraph graph;
  final TransformationController viewCtrl;
  final Size viewport;
  final VoidCallback onViewMoved;
  final String? selectedNodeId;

  @override
  State<NodeTopologyMiniMap> createState() => _NodeTopologyMiniMapState();
}

class _NodeTopologyMiniMapState extends State<NodeTopologyMiniMap> {
  bool _collapsed = false;

  void _panTo(Offset local, TopologyMiniMapGeometry geo) {
    final scale = widget.viewCtrl.value.storage[0];
    final t = topologyTranslationCentering(
      world: geo.toWorld(local),
      viewport: widget.viewport,
      scale: scale,
    );
    widget.viewCtrl.value = topologyTransformMatrix(scale, t.dx, t.dy);
    widget.onViewMoved();
  }

  @override
  Widget build(BuildContext context) {
    final c = context.colors;
    final geo = TopologyMiniMapGeometry(
      bounds: topologyBounds(widget.graph.nodes),
    );
    final label = context.l10n.embassyTerminalMap;
    final nodesById = {for (final n in widget.graph.nodes) n.id: n};

    return Container(
      key: const ValueKey('topology-minimap'),
      width: kTopologyMiniMapSize.width,
      decoration: BoxDecoration(
        color: c.elevated,
        border: Border.all(color: c.border),
        borderRadius: BorderRadius.circular(AppRadius.md),
        boxShadow: AppShadows.md(context),
      ),
      clipBehavior: Clip.antiAlias,
      child: Column(
        mainAxisSize: MainAxisSize.min,
        crossAxisAlignment: CrossAxisAlignment.stretch,
        children: [
          InkWell(
            onTap: () => setState(() => _collapsed = !_collapsed),
            child: Semantics(
              button: true,
              label: label,
              child: Padding(
                padding: const EdgeInsets.symmetric(
                  horizontal: AppSpacing.x10,
                  vertical: AppSpacing.x5,
                ),
                child: Row(
                  children: [
                    Expanded(
                      child: Text(
                        label,
                        style: context.type.micro.copyWith(
                          color: c.textM,
                          fontWeight: FontWeight.w600,
                        ),
                      ),
                    ),
                    AnimatedRotation(
                      turns: _collapsed ? 0.5 : 0,
                      duration: AppAnimations.hoverDuration,
                      child: LineIcon(
                        LineIconGlyph.caret,
                        size: 12,
                        color: c.textM,
                      ),
                    ),
                  ],
                ),
              ),
            ),
          ),
          if (!_collapsed) ...[
            Divider(height: 1, color: c.hairline),
            Listener(
              onPointerDown: (e) => _panTo(e.localPosition, geo),
              onPointerMove: (e) => _panTo(e.localPosition, geo),
              child: SizedBox.fromSize(
                size: kTopologyMiniMapSize,
                child: AnimatedBuilder(
                  animation: widget.viewCtrl,
                  builder: (_, __) {
                    final visible = topologyVisibleWorldRect(
                      viewport: widget.viewport,
                      matrix: widget.viewCtrl.value,
                    );
                    return CustomPaint(
                      painter: _TopologyMiniMapPainter(
                        geometry: geo,
                        nodes: [
                          for (final n in widget.graph.nodes)
                            (
                              rect: n.rect,
                              color: topologyNodeAccent(c, n),
                              selected: n.id == widget.selectedNodeId,
                            ),
                        ],
                        edges: [
                          for (final e in widget.graph.edges)
                            if (nodesById[e.fromId] != null &&
                                nodesById[e.toId] != null)
                              (
                                from: nodesById[e.fromId]!.rect.center,
                                to: nodesById[e.toId]!.rect.center,
                                color: topologyEdgeLineColor(c, e),
                              ),
                        ],
                        visible: visible,
                        frameColor: c.primary,
                      ),
                    );
                  },
                ),
              ),
            ),
          ],
        ],
      ),
    );
  }
}

typedef _DrawnTopologyEdge = ({
  String id,
  Offset from,
  Offset to,
  Color color,
  bool animated,
  bool selected,
});

class _TopologyDotGridPainter extends CustomPainter {
  _TopologyDotGridPainter({required this.transform, required this.color});

  final Matrix4 transform;
  final Color color;

  static const double _spacing = 24.0;
  static const double _dotRadius = 1.05;

  @override
  void paint(Canvas canvas, Size size) {
    final scale = transform.storage[0];
    if (scale <= 0) return;
    final inverse = Matrix4.inverted(transform);
    final tl = MatrixUtils.transformPoint(inverse, Offset.zero);
    final br =
        MatrixUtils.transformPoint(inverse, Offset(size.width, size.height));
    final visible = Rect.fromPoints(tl, br);
    final startX = (visible.left / _spacing).floor() * _spacing;
    final startY = (visible.top / _spacing).floor() * _spacing;
    final paint = Paint()
      ..color = color
      ..style = PaintingStyle.fill;

    canvas.save();
    canvas.transform(transform.storage);
    for (var x = startX; x <= visible.right; x += _spacing) {
      for (var y = startY; y <= visible.bottom; y += _spacing) {
        canvas.drawCircle(Offset(x, y), _dotRadius / scale, paint);
      }
    }
    canvas.restore();
  }

  @override
  bool shouldRepaint(covariant _TopologyDotGridPainter old) =>
      old.transform != transform || old.color != color;
}

class _TopologyEdgesPainter extends CustomPainter {
  _TopologyEdgesPainter({
    required this.edges,
    required this.selectedColor,
    required this.portFill,
    required this.dashAnimation,
  }) : super(repaint: dashAnimation);

  final List<_DrawnTopologyEdge> edges;
  final Color selectedColor;
  final Color portFill;
  final Animation<double> dashAnimation;

  static const double _dashLen = 6.0;
  static const double _gapLen = 6.0;
  static const double _cycle = _dashLen + _gapLen;

  static Path _dashedPath(Path source, double phase) {
    final out = Path();
    final normPhase = phase % _cycle;
    for (final metric in source.computeMetrics()) {
      var dist = -normPhase;
      var draw = true;
      while (dist < metric.length) {
        final step = draw ? _dashLen : _gapLen;
        if (draw) {
          final s = dist.clamp(0.0, metric.length);
          final e = (dist + step).clamp(0.0, metric.length);
          if (e > s) out.addPath(metric.extractPath(s, e), Offset.zero);
        }
        dist += step;
        draw = !draw;
      }
    }
    return out;
  }

  @override
  void paint(Canvas canvas, Size size) {
    canvas.save();
    canvas.translate(kTopologyCanvasOffset, kTopologyCanvasOffset);
    final phase = -dashAnimation.value * _cycle;
    final tPulse = dashAnimation.value;

    for (final e in edges) {
      final dx = (e.to.dx - e.from.dx).abs();
      final ctrlDx = math.max(56.0, dx * 0.45);
      final dir = e.to.dx >= e.from.dx ? 1.0 : -1.0;
      final path = Path()
        ..moveTo(e.from.dx, e.from.dy)
        ..cubicTo(
          e.from.dx + dir * ctrlDx,
          e.from.dy,
          e.to.dx - dir * ctrlDx,
          e.to.dy,
          e.to.dx,
          e.to.dy,
        );

      final color = e.selected ? selectedColor : e.color;
      final width = e.selected ? 2.6 : 1.9;

      // Soft piped halo beneath the dashed flow.
      canvas.drawPath(
        path,
        Paint()
          ..color = color.withValues(alpha: e.selected ? 0.22 : 0.14)
          ..style = PaintingStyle.stroke
          ..strokeWidth = width + 4.0
          ..strokeCap = StrokeCap.round,
      );

      // Animated (or static for problem edges) dashed curve.
      canvas.drawPath(
        _dashedPath(path, e.animated ? phase : 0),
        Paint()
          ..color = color.withValues(alpha: 0.92)
          ..style = PaintingStyle.stroke
          ..strokeWidth = width
          ..strokeCap = StrokeCap.round,
      );

      // Flowing signal pulse bead on animated edges.
      if (e.animated) {
        for (final metric in path.computeMetrics()) {
          final tangent = metric.getTangentForOffset(metric.length * tPulse);
          if (tangent != null) {
            canvas.drawCircle(
              tangent.position,
              4.2,
              Paint()..color = color.withValues(alpha: 0.28),
            );
            canvas.drawCircle(
              tangent.position,
              2.4,
              Paint()..color = color,
            );
          }
        }
      }

      // Clean target anchor ring.
      canvas.drawCircle(e.to, 4.5, Paint()..color = portFill);
      canvas.drawCircle(
        e.to,
        4.5,
        Paint()
          ..color = color
          ..style = PaintingStyle.stroke
          ..strokeWidth = 1.8,
      );
    }
    canvas.restore();
  }

  @override
  bool shouldRepaint(covariant _TopologyEdgesPainter old) =>
      !listEquals(old.edges, edges) ||
      old.selectedColor != selectedColor ||
      old.portFill != portFill;
}

class _TopologyMiniMapPainter extends CustomPainter {
  _TopologyMiniMapPainter({
    required this.geometry,
    required this.nodes,
    required this.edges,
    required this.visible,
    required this.frameColor,
  });

  final TopologyMiniMapGeometry geometry;
  final List<({Rect rect, Color color, bool selected})> nodes;
  final List<({Offset from, Offset to, Color color})> edges;
  final Rect visible;
  final Color frameColor;

  @override
  void paint(Canvas canvas, Size size) {
    canvas.clipRect(Offset.zero & size);
    for (final e in edges) {
      canvas.drawLine(
        geometry.pointToMap(e.from),
        geometry.pointToMap(e.to),
        Paint()
          ..color = e.color.withValues(alpha: 0.5)
          ..strokeWidth = 1.1,
      );
    }
    for (final n in nodes) {
      var r = geometry.rectToMap(n.rect);
      if (r.width < 5 || r.height < 3) {
        r = Rect.fromCenter(
          center: r.center,
          width: math.max(5, r.width),
          height: math.max(3, r.height),
        );
      }
      canvas.drawRRect(
        RRect.fromRectAndRadius(r, const Radius.circular(AppRadius.hair)),
        Paint()..color = n.color.withValues(alpha: n.selected ? 1.0 : 0.72),
      );
    }
    final frame = geometry.rectToMap(visible).deflate(0.75);
    canvas.drawRect(frame, Paint()..color = frameColor.withValues(alpha: 0.10));
    canvas.drawRect(
      frame,
      Paint()
        ..color = frameColor
        ..style = PaintingStyle.stroke
        ..strokeWidth = 1.4,
    );
  }

  @override
  bool shouldRepaint(covariant _TopologyMiniMapPainter old) =>
      old.visible != visible ||
      old.frameColor != frameColor ||
      !listEquals(old.nodes, nodes) ||
      !listEquals(old.edges, edges);
}
