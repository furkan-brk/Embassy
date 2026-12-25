// Node dashboard (F-UI-05): health of every component, the node's identity
// and registration, and the latest audit entries — refreshed by the live
// `health.alert` / `audit.integrity` events and any new activity.
import 'dart:async';

import 'package:agent_tale_core/agent_tale_core.dart';
import 'package:flutter/material.dart';

import '../../../model/node/node_fed_models.dart';
import '../../../model/node/node_models.dart';
import '../../../model/node/node_ops_models.dart';
import '../../../service/node/node_api.dart';
import '../../../service/node/node_api_ops.dart';
import '../../widget/node/embassy_error_note.dart';
import '../../widget/node/node_audit_list.dart';
import '../../widget/node/node_design.dart';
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
  /// The dashboard shows the latest entries; the rest is on the audit page.
  static const _activityRows = 8;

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
  bool _newestFirst = true;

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
    final r = await api.audit(limit: _activityRows, descending: _newestFirst);
    if (mounted) setState(() => _audit = r);
  }

  Future<void> _toggleSortOrder() async {
    setState(() => _newestFirst = !_newestFirst);
    await _loadAudit();
  }

  List<NodeAuditEntry> _orderedEntries(List<NodeAuditEntry> source) {
    final sorted = source.toList()
      ..sort((a, b) {
        final tsA = a.ts?.millisecondsSinceEpoch;
        final tsB = b.ts?.millisecondsSinceEpoch;
        final cmp = (tsA != null && tsB != null && tsA != tsB)
            ? tsA.compareTo(tsB)
            : a.idx.compareTo(b.idx);
        return _newestFirst ? -cmp : cmp;
      });
    return sorted.take(_activityRows).toList(growable: false);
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
    return LayoutBuilder(
      builder: (context, box) => NodeHealthList(
        health: h,
        latency: NodeApi.map(_stats['latency_ms']),
        columns: AppBreakpoints.isMobile(
          box.maxWidth / MediaQuery.textScalerOf(context).scale(1),
        )
            ? 1
            : 2,
      ),
    );
  }

  Widget _identitySection(AppLocalizations l) => ModuleSection(
        label: l.embassyDashNodeIdentity,
        child: _state<SetupStatus>(
          _setup,
          _loadSetup,
          (s) => LayoutBuilder(
            builder: (context, box) => NodeIdentityList(
              setup: s,
              stack: AppBreakpoints.isMobile(
                box.maxWidth / MediaQuery.textScalerOf(context).scale(1),
              ),
            ),
          ),
        ),
      );

  Widget _healthSection(AppLocalizations l) {
    final checkedAt = _health?.data?.checkedAt;
    return ModuleSection(
      label: l.embassyNodeHealth,
      child: Column(
        crossAxisAlignment: CrossAxisAlignment.stretch,
        children: [
          _state<NodeHealth>(_health, _loadHealth, _healthView),
          if (checkedAt != null) ...[
            const Gap(AppSpacing.x8),
            Text(
              [
                embassyText(context, 'Son kontrol', 'Last check'),
                formatNodeLocalDateTime(checkedAt),
              ].join(': '),
              style: context.type.small,
            ),
          ],
        ],
      ),
    );
  }

  @override
  Widget build(BuildContext context) {
    final l = context.l10n;
    final c = context.colors;
    final roles = NodeScope.of(context).session.roles;
    final isOperator = roles.contains(NodeRole.operator);
    final isOfficer = roles.contains(NodeRole.officer);
    final setup = _setup?.data;
    final disputes = (_stats['disputes'] as num?)?.toInt();

    final metricAgreements =
        embassyText(context, 'Aktif anlaşmalar', 'Active agreements');
    final metricTools = l.embassyNodeNavTools;
    final metricDelivered = embassyText(context, 'Teslim edilen', 'Delivered');
    final metricReceived = embassyText(context, 'Alınan', 'Received');
    final metricDisputes = embassyText(context, 'İtirazlı', 'Disputed');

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
            actions: [
              SecondaryButton(
                label: l.embassyAppRefresh,
                icon: LineIconGlyph.refresh,
                size: AppButtonSize.compact,
                isLoading: _refreshing,
                onPressed: _refreshing ? null : _refresh,
              ),
            ],
          ),
          const Gap(AppSpacing.x20),
          if (setup != null && setup.state != SetupState.registered)
            InlineNote(l.embassyDashNotRegistered, tone: NoteTone.warn),
          if (_stats.isNotEmpty)
            NodeMetrics(
              {
                metricAgreements: _stats['agreements'],
                metricTools: _stats['tools'],
                metricDelivered: _stats['delivered'],
                metricReceived: _stats['received'],
                if (_stats.containsKey('disputes')) metricDisputes: disputes,
              },
              subtitles: {
                metricAgreements: embassyText(
                  context,
                  'Zincir üstü aktif',
                  'Active on chain',
                ),
                metricTools:
                    embassyText(context, 'Katalogda kayıtlı', 'In catalogue'),
                metricDelivered:
                    embassyText(context, 'Eşlere iletilen', 'Sent to peers'),
                metricReceived: embassyText(
                  context,
                  'Doğrulanan rapor',
                  'Verified reports',
                ),
                if (_stats.containsKey('disputes'))
                  metricDisputes: (disputes ?? 0) > 0
                      ? embassyText(
                          context,
                          'İnceleme bekliyor',
                          'Needs review',
                        )
                      : embassyText(context, 'Sorun yok', 'All clear'),
              },
              onTap: {
                if (isOperator || isOfficer)
                  metricAgreements: () => context.goNode('/agreements'),
                if (isOperator || isOfficer)
                  metricTools: () => context.goNode('/tools'),
                if (isOperator || isOfficer)
                  metricDelivered: () =>
                      context.selectNodeTab('/delivery', 'outbox'),
                if (isOperator || isOfficer)
                  metricReceived: () =>
                      context.selectNodeTab('/delivery', 'inbound'),
                if (isOperator || isOfficer)
                  metricDisputes: () =>
                      context.selectNodeTab('/delivery', 'inbound'),
              },
              tones: {
                if (disputes != null && disputes > 0) metricDisputes: c.error,
              },
            ),
          LayoutBuilder(
            builder: (context, box) {
              final room =
                  box.maxWidth / MediaQuery.textScalerOf(context).scale(1);
              if (AppBreakpoints.isMedium(room)) {
                return Column(
                  crossAxisAlignment: CrossAxisAlignment.stretch,
                  children: [_identitySection(l), _healthSection(l)],
                );
              }
              return Row(
                crossAxisAlignment: CrossAxisAlignment.start,
                children: [
                  Expanded(child: _identitySection(l)),
                  const Gap(AppSpacing.x40),
                  Expanded(child: _healthSection(l)),
                ],
              );
            },
          ),
          ModuleSection(
            label: l.embassyDashActivity,
            trailing: NodeSortOrderToggle(
              key: NodeSortOrderToggle.toggleKey,
              newestFirst: _newestFirst,
              onToggle: _toggleSortOrder,
            ),
            child: _state<NodeAuditPage>(
              _audit,
              _loadAudit,
              (p) => p.entries.isEmpty
                  ? ModuleStateView(
                      kind: ModuleStateKind.empty,
                      eyebrow: '',
                      message: l.embassyDashNoActivity,
                      showMark: false,
                    )
                  : NodeAuditList(
                      entries: _orderedEntries(p.entries),
                      onSelect: (entry) =>
                          showNodeAuditEntrySheet(context, entry),
                    ),
            ),
          ),
          Align(
            alignment: AlignmentDirectional.centerStart,
            child: TextLinkButton(
              label: l.embassyDashAllActivity,
              onPressed: () => context.goNode('/audit'),
            ),
          ),
        ],
      ),
    );
  }
}
