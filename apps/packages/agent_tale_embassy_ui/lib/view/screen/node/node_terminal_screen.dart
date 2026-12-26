// Multi-node Embassy topology map & operations workspace: interactive
// dot-grid canvas with animated live federation links, draggable node cards,
// zoom/minimap controls, node roster, and node/connection inspector carrying
// all terminal operations (health, delivery retry, assignment run, audit
// verification, and live SSE event logs).
import 'dart:async';

import 'package:agent_tale_core/agent_tale_core.dart';
import 'package:flutter/material.dart';

import '../../../model/embassy_models.dart';
import '../../../model/node/node_fed_models.dart';
import '../../../model/node/node_models.dart';
import '../../../model/node/node_settings_models.dart';
import '../../../model/node/node_topology_models.dart';
import '../../../service/node/node_api.dart';
import '../../../service/node/node_api_delivery.dart';
import '../../../service/node/node_api_fed.dart';
import '../../../service/node/node_api_links_jobs.dart';
import '../../../service/node/node_api_ops.dart';
import '../../../service/node/node_api_runs.dart';
import '../../../service/node/node_api_settings.dart';
import '../../../service/node/node_event_stream.dart';
import '../../../service/node/node_session.dart';
import '../../widget/node/node_audit_list.dart';
import '../../widget/node/node_design.dart';
import '../../widget/node/node_feedback.dart';
import '../../widget/node/node_link_terms.dart';
import '../../widget/node/node_scope.dart';
import '../../widget/node/node_topology_canvas.dart';
import '../../widget/node/node_topology_panels.dart';

// No user-supplied path, credentials or query can enter a node base URL.
Set<String> terminalOrigins(String input) {
  final result = <String>{};
  for (final value in input.split(',')) {
    final uri = Uri.tryParse(value.trim());
    if (uri != null &&
        uri.scheme == 'https' &&
        uri.host.isNotEmpty &&
        uri.userInfo.isEmpty &&
        !uri.hasQuery &&
        !uri.hasFragment &&
        (uri.path.isEmpty || uri.path == '/')) {
      result.add(uri.origin);
    }
  }
  return result;
}

class NodeTerminalScreen extends StatefulWidget {
  const NodeTerminalScreen({super.key});

  @override
  State<NodeTerminalScreen> createState() => _Terminal();
}

class _Terminal extends State<NodeTerminalScreen> {
  final sessions = <NodeSession, NodeEventStream>{};
  final subscriptions = <StreamSubscription<NodeEvent>>[];
  final lines = <NodeSession, List<String>>{};
  final health = <NodeSession, NodeHealthState>{};
  final healthDetails = <NodeSession, NodeHealth>{};
  final identities = <NodeSession, NodeIdentitySummary>{};
  final names = <NodeSession, String>{};
  final peersBySession = <NodeSession, List<NodePeer>>{};
  final dirBySession = <NodeSession, NodeDirectory>{};
  final agreementsBySession = <NodeSession, List<NodeAgreement>>{};
  final linksBySession = <NodeSession, List<EmbassyLink>>{};

  final _viewCtrl = TransformationController();
  final _searchCtrl = TextEditingController();
  final _customPositions = <String, Offset>{};
  final _debounceTimers = <NodeSession, Timer>{};

  late NodeSession active;
  String? _selectedNodeId;
  String? _selectedEdgeId;
  String _searchQuery = '';
  bool _leftOpen = true;
  bool _rightOpen = true;
  int _mobileTab = 0; // 0 = map, 1 = nodes, 2 = inspector
  Size _canvasViewport = Size.zero;

  bool working = false;

  String _cleanOrigin(NodeSession s) =>
      s.api.baseUrl.replaceFirst(RegExp(r'/+$'), '');

  String _sessionNodeId(NodeSession s) => 'session:${_cleanOrigin(s)}';

  NodeSession? _sessionByOrigin(String? origin) {
    if (origin == null) return null;
    for (final s in sessions.keys) {
      if (_cleanOrigin(s) == origin) return s;
    }
    return null;
  }

  @override
  void didChangeDependencies() {
    super.didChangeDependencies();
    final scope = NodeScope.of(context);
    if (sessions.isNotEmpty) return;
    active = scope.session;
    _selectedNodeId = _sessionNodeId(active);
    _attach(active, scope.events);
    const origins = String.fromEnvironment('EMBASSY_NODE_ORIGINS');
    for (final url in terminalOrigins(origins)) {
      _addExtraOrigin(url, scope);
    }
  }

  NodeSession? _addExtraOrigin(String url, NodeScope scope) {
    final normalized = url.replaceFirst(RegExp(r'/+$'), '');
    for (final existing in sessions.keys) {
      if (_cleanOrigin(existing) == normalized) return existing;
    }
    final api =
        NodeApi(baseUrl: normalized, language: scope.session.api.language);
    final session = NodeSession(api: api, wallet: scope.session.wallet);
    final stream = NodeEventStream(api: api);
    session.addListener(() {
      if (!mounted) return;
      if (session.signedIn) {
        stream.start();
      } else {
        stream.stop(clearCursor: true);
        health.remove(session);
        healthDetails.remove(session);
        peersBySession.remove(session);
        dirBySession.remove(session);
        agreementsBySession.remove(session);
        linksBySession.remove(session);
        lines[session]?.clear();
      }
      setState(() {});
    });
    _attach(session, stream);
    return session;
  }

  /// The organisation's name, or the address until the node has told it.
  String _name(NodeSession s) => names[s] ?? s.api.baseUrl;

  void _attach(NodeSession s, NodeEventStream events) {
    sessions[s] = events;
    lines[s] = [];
    if (s.signedIn) _refresh(s);
    subscriptions.add(
      events.events.listen((event) {
        if (!mounted || !s.signedIn) return;
        if (event.type == 'health.alert' ||
            event.type.startsWith('peer') ||
            event.type.startsWith('agreement') ||
            event.type.startsWith('link')) {
          _scheduleRefresh(s);
        }
        if (RegExp(r'^[a-zA-Z0-9._-]{1,64}$').hasMatch(event.type)) {
          _log(s, nodeEventLabel(context, event));
        }
      }),
    );
  }

  void _scheduleRefresh(NodeSession s) {
    _debounceTimers[s]?.cancel();
    _debounceTimers[s] = Timer(const Duration(seconds: 1), () {
      if (mounted && s.signedIn) _refresh(s);
    });
  }

  void _log(NodeSession s, String text) {
    final history = lines[s]!;
    setState(() {
      final now = DateTime.now().toIso8601String().substring(11, 19);
      history.insert(0, '$now  $text');
      if (history.length > 100) history.removeLast();
    });
  }

  Future<void> _refresh(NodeSession s) async {
    final canFed = canReadNodePeers(s.roles);
    final healthFuture = s.api.health();
    final identityFuture = s.api.nodeIdentity();
    final peersFuture = canFed ? s.api.peers() : null;
    final dirFuture = canFed ? s.api.directory() : null;
    final agrsFuture = canFed ? s.api.agreements() : null;
    final linksFuture = canFed ? s.api.links() : null;

    final hRes = await healthFuture;
    final idRes = await identityFuture;
    final pRes = peersFuture == null ? null : await peersFuture;
    final dRes = dirFuture == null ? null : await dirFuture;
    final aRes = agrsFuture == null ? null : await agrsFuture;
    final lRes = linksFuture == null ? null : await linksFuture;

    if (!mounted || !s.signedIn) return;
    setState(() {
      health[s] = hRes.data?.status ?? NodeHealthState.unknown;
      if (hRes.data != null) healthDetails[s] = hRes.data!;
      if (idRes.data != null) {
        identities[s] = idRes.data!;
        final display = idRes.data!.displayName.trim();
        if (display.isNotEmpty) names[s] = display;
      }
      if (pRes != null && pRes.ok) peersBySession[s] = pRes.data ?? const [];
      if (dRes != null && dRes.ok && dRes.data != null) {
        dirBySession[s] = dRes.data!;
      }
      if (aRes != null && aRes.ok) {
        agreementsBySession[s] = aRes.data ?? const [];
      }
      if (lRes != null && lRes.ok) {
        linksBySession[s] = lRes.data?.links ?? const [];
      }
    });
  }

  Future<void> _refreshAll() async {
    for (final s in sessions.keys) {
      if (s.signedIn) await _refresh(s);
    }
  }

  Future<void> _connect(NodeSession s) async {
    NodeScope.of(context).terminalTarget?.value = (s, sessions[s]!);
    setState(() {
      active = s;
      _selectedNodeId = _sessionNodeId(s);
      _selectedEdgeId = null;
    });
    final err = await s.signIn();
    if (!mounted) return;
    if (active == s && err != null) showEmbassyError(context, err);
    if (s.signedIn) _refresh(s);
  }

  Future<void> _promptAddNode() async {
    final scope = NodeScope.of(context);
    final existing = {for (final s in sessions.keys) _cleanOrigin(s)};
    final origin = await showAddTerminalNodeDialog(
      context,
      existingOrigins: existing,
      parseOrigin: terminalOrigins,
    );
    if (!mounted || origin == null) return;
    final added = _addExtraOrigin(origin, scope);
    if (added == null) return;
    setState(() {
      active = added;
      _selectedNodeId = _sessionNodeId(added);
      _selectedEdgeId = null;
      _rightOpen = true;
    });
    NodeScope.of(context).terminalTarget?.value = (added, sessions[added]!);
    _fitSoon();
  }

  Future<void> _attachPeerOrigin(String endpoint) async {
    final parsed = terminalOrigins(endpoint);
    if (parsed.length != 1) return;
    final scope = NodeScope.of(context);
    final added = _addExtraOrigin(parsed.single, scope);
    if (added == null) return;
    await _connect(added);
    if (mounted) _fitSoon();
  }

  bool _canAttachOrigin(String endpoint) {
    final parsed = terminalOrigins(endpoint);
    if (parsed.length != 1) return false;
    final origin = parsed.single;
    return !sessions.keys.any((s) => _cleanOrigin(s) == origin);
  }

  Future<void> _action(bool retry) async {
    final s = active;
    final String label = retry
        ? embassyText(context, 'Teslimatı yeniden dene', 'Retry delivery')
        : embassyText(context, 'Atamayı çalıştır', 'Run assignment');
    setState(() => working = true);
    try {
      final available = <String, String>{};
      var executionEnabled = true;
      if (retry) {
        final r = await s.api.outbox();
        if (!mounted || active != s) return;
        if (!r.ok) {
          return showEmbassyError(context, r.error!);
        }
        for (final entry in r.data!) {
          if (entry.status == 'dead') {
            available[entry.envelopeId] = entry.peerWallet.isEmpty
                ? entry.reportId
                : '${entry.envelopeId} · ${entry.peerWallet}';
          }
        }
      } else {
        final r = await s.api.assignments();
        if (!mounted || active != s) return;
        if (!r.ok) {
          return showEmbassyError(context, r.error!);
        }
        executionEnabled = r.data!.executionEnabled;
        for (final item in r.data!.items) {
          if (item['enabled'] == true) {
            available['${item['id']}'] =
                '${item['agent_title']} · #${item['id']}';
          }
        }
      }
      if (!mounted || !s.signedIn || active != s) return;
      final emptyMessage = retry
          ? embassyText(
              context,
              'Yeniden denenecek başarısız teslimat yok.',
              'No failed deliveries to retry.',
            )
          : embassyText(
              context,
              'Çalıştırılacak etkin atama yok.',
              'No active assignments to run.',
            );
      final id = await showNodeModalDialog<String>(
        context,
        title: label,
        subtitle: _name(s),
        maxWidth: 540,
        actionsBuilder: (ctx) => [
          SecondaryButton(
            label: ctx.l10n.commonClose,
            size: AppButtonSize.compact,
            onPressed: () => Navigator.of(ctx).pop(),
          ),
        ],
        builder: (ctx) => Column(
          mainAxisSize: MainAxisSize.min,
          crossAxisAlignment: CrossAxisAlignment.stretch,
          children: [
            if (!executionEnabled)
              InlineNote(ctx.l10n.embassyRunDisabled)
            else if (available.isEmpty)
              ModuleStateView.inline(
                kind: ModuleStateKind.empty,
                message: emptyMessage,
              )
            else
              for (final item in available.entries)
                ListRow(
                  title: item.value,
                  trailing: const LineIcon(
                    LineIconGlyph.chevronRight,
                    size: 16,
                  ),
                  onTap: () => Navigator.of(ctx).pop(item.key),
                ),
          ],
        ),
      );
      if (!mounted || id == null || active != s || !s.signedIn) return;
      final ok = await ConfirmDialog.show(
        context,
        title: label,
        message: '${_name(s)} · ${available[id]}',
        confirmLabel: label,
      );
      if (!mounted || ok != true || active != s || !s.signedIn) return;
      final err = retry
          ? (await s.api.retryOutbox(id)).error
          : (await s.api.triggerAssignment(int.parse(id))).error;
      if (!mounted || active != s || !s.signedIn) return;
      if (err != null) return showEmbassyError(context, err);
      _log(s, label);
    } finally {
      if (mounted) setState(() => working = false);
    }
  }

  Future<void> _verify() async {
    final s = active;
    final label =
        embassyText(context, 'Denetim zincirini doğrula', 'Verify audit chain');
    final ok = await ConfirmDialog.show(
      context,
      title: label,
      message: _name(s),
      confirmLabel: label,
    );
    if (!mounted || ok != true || active != s || !s.signedIn) return;
    setState(() => working = true);
    final res = await s.api.verifyAudit();
    if (!mounted) return;
    setState(() => working = false);
    if (!res.ok && active == s && s.signedIn) {
      showEmbassyError(context, res.error!);
    }
    if (s.signedIn && res.data != null) {
      final l = context.l10n;
      final r = res.data!;
      _log(
        s,
        r.valid
            ? l.embassyAuditVerifyOk(r.checkedCount)
            : r.firstBrokenIdx == null
                ? l.embassyAuditVerifyFailedGeneric(r.checkedCount)
                : l.embassyAuditVerifyBroken(
                    r.firstBrokenIdx!,
                    r.checkedCount,
                  ),
      );
    }
  }

  TopologyGraph _buildGraph() {
    final primary = sessions.keys.first;
    final snapshots = [
      for (final s in sessions.keys)
        ManagedNodeSnapshot(
          origin: _cleanOrigin(s),
          isPrimary: s == primary,
          signedIn: s.signedIn,
          busy: s.busy,
          displayName: names[s] ?? '',
          wallet: identities[s]?.operatorAddr ?? s.nodeAddress ?? '',
          roles: s.roles,
          health: healthDetails[s] ??
              (health[s] == null
                  ? null
                  : NodeHealth(status: health[s]!, components: const {})),
          identity: identities[s],
          peers: peersBySession[s] ?? const [],
          directory: dirBySession[s],
          agreements: agreementsBySession[s] ?? const [],
          links: linksBySession[s] ?? const [],
          logLines: lines[s] ?? const [],
        ),
    ];
    return buildTopologyGraph(
      sessions: snapshots,
      customPositions: _customPositions,
    );
  }

  void _selectNode(TopologyGraph graph, String id, {bool centerOnMap = false}) {
    final node = graph.nodeById(id);
    if (node == null) return;
    final managed = _sessionByOrigin(node.sessionOrigin);
    if (managed != null) {
      NodeScope.of(context).terminalTarget?.value =
          (managed, sessions[managed]!);
      active = managed;
    }
    setState(() {
      _selectedNodeId = id;
      _selectedEdgeId = null;
    });
    if (centerOnMap && _canvasViewport.width > 0) {
      final scale = _viewCtrl.value.storage[0];
      final t = topologyTranslationCentering(
        world: node.rect.center,
        viewport: _canvasViewport,
        scale: scale,
      );
      _viewCtrl.value = topologyTransformMatrix(scale, t.dx, t.dy);
    }
  }

  void _zoomBy(double factor) {
    final current = _viewCtrl.value;
    final oldScale = current.storage[0];
    final newScale =
        (oldScale * factor).clamp(kTopologyMinScale, kTopologyMaxScale);
    if ((newScale - oldScale).abs() < 0.001) return;
    final focal = _canvasViewport.width > 0
        ? Offset(_canvasViewport.width / 2, _canvasViewport.height / 2)
        : Offset.zero;
    final ratio = newScale / oldScale;
    final oldTx = current.storage[12];
    final oldTy = current.storage[13];
    final newTx = focal.dx - (focal.dx - oldTx) * ratio;
    final newTy = focal.dy - (focal.dy - oldTy) * ratio;
    _viewCtrl.value = topologyTransformMatrix(newScale, newTx, newTy);
  }

  void _fitToCanvas(TopologyGraph graph) {
    if (_canvasViewport.width <= 0 || _canvasViewport.height <= 0) return;
    _viewCtrl.value = fitTopologyTransform(
      bounds: topologyBounds(graph.nodes),
      viewport: _canvasViewport,
    );
  }

  void _fitSoon() {
    WidgetsBinding.instance.addPostFrameCallback((_) {
      if (!mounted) return;
      _fitToCanvas(_buildGraph());
    });
  }

  void _resetLayout() {
    setState(_customPositions.clear);
    _fitSoon();
  }

  @override
  void dispose() {
    for (final timer in _debounceTimers.values) {
      timer.cancel();
    }
    for (final sub in subscriptions) {
      sub.cancel();
    }
    for (final s in sessions.keys.skip(1)) {
      sessions[s]!.dispose();
      s.dispose();
      s.api.close();
    }
    _viewCtrl.dispose();
    _searchCtrl.dispose();
    super.dispose();
  }

  @override
  Widget build(BuildContext context) {
    final c = context.colors;
    final l = context.l10n;
    String t(String tr, String en) => embassyText(context, tr, en);

    final graph = _buildGraph();
    final selectedEdge = graph.edgeById(_selectedEdgeId);
    final selectedNode = selectedEdge == null
        ? (graph.nodeById(_selectedNodeId) ?? graph.nodes.firstOrNull)
        : null;
    final selectedSession = _sessionByOrigin(selectedNode?.sessionOrigin);
    final effectiveManaged = selectedSession ?? active;
    final primarySession = sessions.keys.first;
    final streamsByOrigin = {
      for (final e in sessions.entries) _cleanOrigin(e.key): e.value,
    };
    final allLogs = [
      for (final s in sessions.keys)
        if (s.signedIn) (name: _name(s), lines: lines[s] ?? const <String>[]),
    ];

    final nodeCount = graph.nodes.length;
    final edgeCount = graph.edges.length;
    final summaryText = edgeCount > 0
        ? t(
            '$nodeCount düğüm · $edgeCount bağlantı · İşlemler seçili düğümde çalışır.',
            '$nodeCount nodes · $edgeCount links · Actions apply to the selected node.',
          )
        : t(
            '$nodeCount düğüm · İşlemler yalnız seçilen düğümde çalışır.',
            '$nodeCount nodes · Actions apply to the selected node only.',
          );

    return ModulePage(
      maxWidth: AppSizing.pageMaxWide,
      scrollable: false,
      bottomPadding: AppSpacing.x16,
      child: LayoutBuilder(
        builder: (context, space) {
          final scaledW =
              space.maxWidth / MediaQuery.textScalerOf(context).scale(1);
          final isDesktop = AppBreakpoints.isDesktop(scaledW);
          final isNarrow = AppBreakpoints.isNarrow(scaledW);
          final showRight = !isNarrow && _rightOpen;

          Widget buildCanvas() => LayoutBuilder(
                builder: (_, box) {
                  _canvasViewport = Size(box.maxWidth, box.maxHeight);
                  return NodeTopologyCanvas(
                    graph: graph,
                    viewCtrl: _viewCtrl,
                    selectedNodeId: selectedNode?.id,
                    selectedEdgeId: selectedEdge?.id,
                    showMiniMap: !isNarrow,
                    extraTopRightInset: isNarrow || showRight
                        ? 0
                        : NodeTopologyEdgeToggle.size + AppSpacing.x8,
                    extraBottomRightInset: showRight
                        ? 0
                        : AppSizing.floatingAction + AppSpacing.x12,
                    onSelectNode: (id) => _selectNode(graph, id),
                    onSelectEdge: (id) => setState(() {
                      _selectedEdgeId = id;
                      _rightOpen = true;
                      if (isNarrow) _mobileTab = 2;
                    }),
                    onClearSelection: () {
                      if (_selectedEdgeId != null) {
                        setState(() => _selectedEdgeId = null);
                      }
                    },
                    onNodeMoved: (id, pos) => setState(() {
                      _customPositions[id] = pos;
                    }),
                    onZoomIn: () => _zoomBy(1.2),
                    onZoomOut: () => _zoomBy(1 / 1.2),
                    onFitToCanvas: () => _fitToCanvas(graph),
                  );
                },
              );

          Widget buildSidebar({VoidCallback? onCollapse}) =>
              NodeTopologySidebar(
                graph: graph,
                searchController: _searchCtrl,
                query: _searchQuery,
                onQueryChanged: (v) => setState(() => _searchQuery = v),
                selectedNodeId: selectedNode?.id,
                streamsByOrigin: streamsByOrigin,
                onCollapse: onCollapse,
                onSelectNode: (id) {
                  _selectNode(graph, id, centerOnMap: !isNarrow);
                  if (isNarrow) setState(() => _mobileTab = 2);
                },
              );

          Widget buildInspector({VoidCallback? onCollapse}) =>
              NodeTopologyInspector(
                graph: graph,
                selectedNode: selectedNode,
                selectedEdge: selectedEdge,
                working: working,
                selectedLogLines: lines[effectiveManaged] ?? const [],
                allNodeLogs: allLogs,
                activeStream: sessions[effectiveManaged],
                isPrimaryManaged: effectiveManaged == primarySession,
                canAttachOrigin: _canAttachOrigin,
                onCollapse: onCollapse,
                onRefreshNode: () => _refresh(effectiveManaged),
                onRetryDelivery: () => _action(true),
                onRunAssignment: () => _action(false),
                onVerifyAudit: _verify,
                onConnectManaged: () => _connect(effectiveManaged),
                onSignOutManaged: effectiveManaged.signOut,
                onClearLogs: () =>
                    setState(() => lines[effectiveManaged]?.clear()),
                onAttachPeerAsSession: _attachPeerOrigin,
                onNavigate: (path) => context.goNode(path),
              );

          return Column(
            crossAxisAlignment: CrossAxisAlignment.stretch,
            children: [
              ConstrainedBox(
                constraints: BoxConstraints(maxHeight: space.maxHeight * .45),
                child: SingleChildScrollView(
                  primary: false,
                  child: Column(
                    crossAxisAlignment: CrossAxisAlignment.stretch,
                    mainAxisSize: MainAxisSize.min,
                    children: [
                      Wrap(
                        alignment: WrapAlignment.spaceBetween,
                        crossAxisAlignment: WrapCrossAlignment.end,
                        spacing: AppSpacing.x20,
                        runSpacing: AppSpacing.x12,
                        children: [
                          ConstrainedBox(
                            constraints: const BoxConstraints(
                              maxWidth: AppSizing.ledeMax,
                            ),
                            child: Semantics(
                              header: true,
                              container: true,
                              child: Column(
                                crossAxisAlignment: CrossAxisAlignment.start,
                                mainAxisSize: MainAxisSize.min,
                                children: [
                                  Text(
                                    t('Çoklu düğüm haritası', 'Multi-node map'),
                                    style: context.type.h1,
                                  ),
                                  const Gap(AppSpacing.x8),
                                  Text(
                                    summaryText,
                                    style: context.type.lede
                                        .copyWith(color: c.textB),
                                  ),
                                ],
                              ),
                            ),
                          ),
                          Wrap(
                            spacing: AppSpacing.x8,
                            runSpacing: AppSpacing.x8,
                            crossAxisAlignment: WrapCrossAlignment.center,
                            children: [
                              TextLinkButton(
                                label: l.embassyAppRefresh,
                                icon: LineIconGlyph.refresh,
                                onPressed: _refreshAll,
                              ),
                              SecondaryButton(
                                label: t('Oto yerleşim', 'Auto-layout'),
                                icon: LineIconGlyph.grid,
                                size: AppButtonSize.compact,
                                onPressed: _resetLayout,
                              ),
                              PrimaryButton(
                                label: t('Düğüm ekle', 'Add node'),
                                icon: LineIconGlyph.plus,
                                size: AppButtonSize.compact,
                                onPressed: _promptAddNode,
                              ),
                            ],
                          ),
                        ],
                      ),
                      if (error != null) ...[
                        const Gap(AppSpacing.x8),
                        EmbassyErrorNote(error!),
                      ],
                    ],
                  ),
                ),
              ),
              const Gap(AppSpacing.x20),
              if (isNarrow) ...[
                AppTabs(
                  revealSelected: true,
                  tabs: [
                    AppTab(label: t('Harita', 'Map')),
                    AppTab(label: t('Düğümler', 'Nodes'), count: nodeCount),
                    AppTab(label: t('Denetçi', 'Inspector')),
                  ],
                  selected: _mobileTab,
                  onChanged: (i) => setState(() => _mobileTab = i),
                ),
                const Gap(AppSpacing.x8),
              ],
              // Main framed topology workspace.
              Expanded(
                child: Container(
                  decoration: BoxDecoration(
                    color: c.surface,
                    borderRadius: BorderRadius.circular(AppRadius.lg),
                    border: Border.all(color: c.border),
                  ),
                  clipBehavior: Clip.antiAlias,
                  child: isNarrow
                      ? switch (_mobileTab) {
                          1 => buildSidebar(),
                          2 => buildInspector(),
                          _ => buildCanvas(),
                        }
                      : Row(
                          crossAxisAlignment: CrossAxisAlignment.stretch,
                          children: [
                            if (isDesktop)
                              NodeTopologySlidingPanel(
                                key: const ValueKey('topology-left-panel'),
                                open: _leftOpen,
                                width: _kLeftPanelWidth,
                                side: TopologyPanelSide.left,
                                child: buildSidebar(
                                  onCollapse: () =>
                                      setState(() => _leftOpen = false),
                                ),
                              ),
                            Expanded(
                              child: Stack(
                                children: [
                                  Positioned.fill(child: buildCanvas()),
                                  if (isDesktop)
                                    PositionedDirectional(
                                      top: AppSpacing.x12,
                                      start: AppSpacing.x12,
                                      child: NodeTopologyEdgeToggle(
                                        visible: !_leftOpen,
                                        side: TopologyPanelSide.left,
                                        tooltip: t(
                                          'Listeyi göster',
                                          'Show node list',
                                        ),
                                        onPressed: () =>
                                            setState(() => _leftOpen = true),
                                      ),
                                    ),
                                  PositionedDirectional(
                                    top: AppSpacing.x12,
                                    end: AppSpacing.x12,
                                    child: NodeTopologyEdgeToggle(
                                      visible: !_rightOpen,
                                      side: TopologyPanelSide.right,
                                      tooltip: t(
                                        'Denetçiyi göster',
                                        'Show inspector',
                                      ),
                                      onPressed: () =>
                                          setState(() => _rightOpen = true),
                                    ),
                                  ),
                                ],
                              ),
                            ),
                            NodeTopologySlidingPanel(
                              key: const ValueKey('topology-right-panel'),
                              open: _rightOpen,
                              width: isDesktop
                                  ? _kRightPanelWidth
                                  : _kRightPanelCompactWidth,
                              side: TopologyPanelSide.right,
                              child: buildInspector(
                                onCollapse: () =>
                                    setState(() => _rightOpen = false),
                              ),
                            ),
                          ],
                        ),
                ),
              ),
            ],
          );
        },
      ),
    );
  }

  static const double _kLeftPanelWidth = 256.0;
  static const double _kRightPanelWidth = 336.0;
  static const double _kRightPanelCompactWidth = 292.0;
}
