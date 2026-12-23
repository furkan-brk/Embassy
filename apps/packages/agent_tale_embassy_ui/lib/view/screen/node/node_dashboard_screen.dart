// Node dashboard (F-UI-05): health of every component, the node's identity
// and registration, and the latest audit entries — refreshed by the live
// `health.alert` / `audit.integrity` events and any new activity.
import 'dart:async';

import 'package:agent_tale_core/agent_tale_core.dart';
import 'package:flutter/material.dart';

import '../../../model/node/node_models.dart';
import '../../../model/node/node_ops_models.dart';
import '../../../service/node/node_api.dart';
import '../../../service/node/node_api_ops.dart';
import '../../widget/node/embassy_error_note.dart';
import '../../widget/node/node_audit_list.dart';
import '../../widget/node/node_dashboard_work.dart';
import '../../widget/node/node_design.dart';
import '../../widget/node/node_expandable_section.dart';
import '../../widget/node/node_health_list.dart';
import '../../widget/node/node_identity_list.dart';
import '../../widget/node/node_link_terms.dart';
import '../../widget/node/node_scope.dart';

class NodeDashboardScreen extends StatefulWidget {
  const NodeDashboardScreen({super.key});

  @override
  State<NodeDashboardScreen> createState() => _NodeDashboardScreenState();
}

class _NodeDashboardScreenState extends State<NodeDashboardScreen> {
  NodeResult<NodeHealth>? _health;
  NodeResult<SetupStatus>? _setup;
  NodeResult<NodeAuditPage>? _audit;
  StreamSubscription<NodeEvent>? _sub;
  StreamSubscription<void>? _reconnectSub;
  Map<String, dynamic> _stats = {};
  Timer? _debounce;
  Timer? _poll;
  bool _refreshing = false;
  bool _showHealth = false;

  Future<void> _refresh() async {
    if (_refreshing) return;
    setState(() => _refreshing = true);
    try {
      await Future.wait([_loadHealth(), _loadAudit(), _loadSetup()]);
    } finally {
      if (mounted) setState(() => _refreshing = false);
    }
  }

  @override
  void didChangeDependencies() {
    super.didChangeDependencies();
    if (_sub != null) return;
    final stream = NodeScope.of(context).events;
    _sub = stream.events.listen((e) {
      if (e.type == 'health.alert') _loadHealth();
      // Any activity lands in the audit log; coalesce bursts.
      _debounce?.cancel();
      _debounce = Timer(const Duration(seconds: 1), _loadAudit);
    });
    _reconnectSub = stream.reconnected.listen((_) {
      _loadHealth();
      _loadAudit();
    });
    _refresh();
    _poll = Timer.periodic(const Duration(seconds: 30), (_) => _loadHealth());
  }

  @override
  void dispose() {
    _poll?.cancel();
    _sub?.cancel();
    _reconnectSub?.cancel();
    _debounce?.cancel();
    super.dispose();
  }

  Future<void> _loadHealth() async {
    final r = await NodeScope.of(context).session.api.health();
    if (mounted) setState(() => _health = r);
  }

  Future<void> _loadSetup() async {
    final r = await NodeScope.of(context).session.api.setupStatus();
    if (mounted) setState(() => _setup = r);
  }

  Future<void> _loadAudit() async {
    final api = NodeScope.of(context).session.api;
    unawaited(
      api
          .send<Map<String, dynamic>>(
        'GET',
        '/api/v1/node/overview',
        parse: NodeApi.map,
      )
          .then((result) {
        if (mounted) setState(() => _stats = result.data ?? {});
      }),
    );
    final r = await api.audit(limit: 10, descending: true);
    if (mounted) setState(() => _audit = r);
  }

  Widget _state<T>(
    NodeResult<T>? r,
    VoidCallback retry,
    Widget Function(T) ok,
  ) {
    if (r == null) {
      return const ModuleStateView(
        kind: ModuleStateKind.loading,
        eyebrow: '',
        skeletonRows: 3,
      );
    }
    return r.ok ? ok(r.data as T) : EmbassyErrorNote(r.error!, onRetry: retry);
  }

  /// One line while nothing is wrong; the component list otherwise.
  Widget _healthView(NodeHealth h) {
    final l = context.l10n;
    final fine = h.alarms.isEmpty &&
        h.components.values.every(
          (s) => s == NodeHealthState.ok || s == NodeHealthState.disabled,
        );
    if (fine && !_showHealth) {
      return Wrap(
        spacing: AppSpacing.x16,
        runSpacing: AppSpacing.x4,
        crossAxisAlignment: WrapCrossAlignment.center,
        children: [
          NodeStatusLabel(
            label: l.embassyHealthAllOk,
            color: context.colors.success,
            icon: LineIconGlyph.checkCircle,
          ),
          TextLinkButton(
            label: l.embassyHealthShow,
            onPressed: () => setState(() => _showHealth = true),
          ),
        ],
      );
    }
    return NodeHealthList(
      health: h,
      latency: NodeApi.map(_stats['latency_ms']),
    );
  }

  @override
  Widget build(BuildContext context) {
    final l = context.l10n;
    final setup = _setup?.data;
    return ModulePage(
      maxWidth: AppSizing.pageMaxWide,
      child: Column(
        crossAxisAlignment: CrossAxisAlignment.stretch,
        children: [
          ModulePageHeader(
            eyebrow: l.embassyNodeAppTitle,
            title: (setup?.displayName.isNotEmpty ?? false)
                ? setup!.displayName
                : l.embassyNodeNavDashboard,
            subtitle: l.embassyDashLede,
          ),
          Wrap(
            spacing: AppSpacing.x8,
            runSpacing: AppSpacing.x8,
            children: [
              if (NodeScope.of(context)
                  .session
                  .roles
                  .contains(NodeRole.operator))
                TextLinkButton(
                  label: l.embassyPeerPair,
                  onPressed: () =>
                      context.selectNodeTab('/agreements', 'partners'),
                ),
              SecondaryButton(
                label: l.embassyAppRefresh,
                isLoading: _refreshing,
                onPressed: _refreshing ? null : _refresh,
              ),
            ],
          ),
          const Gap(AppSpacing.x16),
          if (setup != null && setup.state != SetupState.registered)
            InlineNote(l.embassyDashNotRegistered, tone: NoteTone.warn),
          const NodeDashboardWork(),
          const Gap(AppSpacing.x28),
          if (_stats.isNotEmpty)
            NodeMetrics({
              embassyText(context, 'Aktif anlaşmalar', 'Active agreements'):
                  _stats['agreements'],
              l.embassyNodeNavTools: _stats['tools'],
              embassyText(context, 'Teslim edilen', 'Delivered'):
                  _stats['delivered'],
              embassyText(context, 'Alınan', 'Received'): _stats['received'],
            }),
          ModuleSection(
            label: l.embassyNodeHealth,
            child: _state<NodeHealth>(_health, _loadHealth, _healthView),
          ),
          ModuleSection(
            label: l.embassyDashActivity,
            trailing: TextLinkButton(
              label: l.embassyDashAllActivity,
              onPressed: () => context.goNode('/audit'),
            ),
            child: _state<NodeAuditPage>(
              _audit,
              _loadAudit,
              (p) => p.entries.isEmpty
                  ? ModuleStateView(
                      kind: ModuleStateKind.empty,
                      eyebrow: l.embassyDashActivity,
                      message: l.embassyDashNoActivity,
                      showMark: false,
                    )
                  : NodeAuditList(
                      entries: (p.entries.toList()
                            ..sort((a, b) => b.idx.compareTo(a.idx)))
                          .take(10)
                          .toList(),
                      onSelect: (entry) =>
                          showNodeAuditEntrySheet(context, entry),
                    ),
            ),
          ),
          LayoutBuilder(
            builder: (context, constraints) => NodeExpandableSection(
              label: l.embassyDashNodeIdentity,
              initiallyOpen: false,
              child: _state<SetupStatus>(
                _setup,
                _loadSetup,
                (s) => NodeIdentityList(
                  setup: s,
                  stack: AppBreakpoints.isMobile(constraints.maxWidth),
                ),
              ),
            ),
          ),
        ],
      ),
    );
  }
}
