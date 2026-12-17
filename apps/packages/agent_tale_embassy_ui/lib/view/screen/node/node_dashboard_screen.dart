// Node dashboard (F-UI-05): health of every component, the node's identity
// and registration, and the latest audit entries — refreshed by the live
// `health.alert` / `audit.integrity` events and any new activity.
import 'dart:async';

import 'package:agent_tale_core/agent_tale_core.dart';
import 'package:flutter/material.dart';

import '../../../model/node/node_models.dart';
import '../../../model/node/node_ops_models.dart';
import '../../../service/node/node_api_ops.dart';
import '../../widget/node/embassy_error_note.dart';
import '../../widget/node/node_audit_list.dart';
import '../../widget/node/node_health_list.dart';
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
  Timer? _debounce;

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
    _loadHealth();
    _loadAudit();
    _loadSetup();
  }

  @override
  void dispose() {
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
    final r = await NodeScope.of(context).session.api.audit(limit: 10);
    if (mounted) setState(() => _audit = r);
  }

  Widget _state<T>(NodeResult<T>? r, Widget Function(T) ok) {
    if (r == null) {
      return const ModuleStateView(
        kind: ModuleStateKind.loading,
        eyebrow: '',
        skeletonRows: 3,
      );
    }
    return r.ok ? ok(r.data as T) : EmbassyErrorNote(r.error!);
  }

  @override
  Widget build(BuildContext context) {
    final l = context.l10n;
    final setup = _setup?.data;
    return ModulePage(
      child: Column(
        crossAxisAlignment: CrossAxisAlignment.start,
        children: [
          ModulePageHeader(
            eyebrow: l.embassyNodeAppTitle,
            title: (setup?.displayName.isNotEmpty ?? false)
                ? setup!.displayName
                : l.embassyNodeNavDashboard,
            subtitle: l.embassyDashLede,
          ),
          if (setup != null && setup.state != SetupState.registered)
            InlineNote(l.embassyDashNotRegistered, tone: NoteTone.warn),
          LayoutBuilder(
            builder: (context, constraints) {
              final health = ModuleSection(
                label: l.embassyNodeHealth,
                child: _state<NodeHealth>(_health, (h) => NodeHealthList(health: h)),
              );
              final identity = ModuleSection(
                label: l.embassyDashNodeIdentity,
                child: _state<SetupStatus>(_setup, (s) => _NodeIdentity(setup: s)),
              );
              if (AppBreakpoints.isMedium(constraints.maxWidth)) {
                return Column(children: [health, identity]);
              }
              return Row(
                crossAxisAlignment: CrossAxisAlignment.start,
                children: [
                  Expanded(flex: 2, child: health),
                  const Gap(AppSpacing.x32),
                  Expanded(flex: 3, child: identity),
                ],
              );
            },
          ),
          ModuleSection(
            label: l.embassyDashActivity,
            trailing: TextLinkButton(
              label: l.embassyDashAllActivity,
              onPressed: () => context.goNode('/audit'),
            ),
            child: _state<NodeAuditPage>(
              _audit,
              (p) => p.entries.isEmpty
                  ? ModuleStateView(
                      kind: ModuleStateKind.empty,
                      eyebrow: l.embassyDashActivity,
                      message: l.embassyDashNoActivity,
                    )
                  : NodeAuditList(
                      entries: p.entries,
                      onSelect: (entry) => showNodeAuditEntrySheet(context, entry),
                    ),
            ),
          ),
        ],
      ),
    );
  }
}

class _NodeIdentity extends StatelessWidget {
  const _NodeIdentity({required this.setup});

  final SetupStatus setup;

  @override
  Widget build(BuildContext context) {
    final l = context.l10n;
    final state = switch (setup.state) {
      SetupState.uninitialized => l.embassyDashUninitialized,
      SetupState.locked => l.embassyDashLocked,
      SetupState.keysReady => l.embassyDashKeysReady,
      SetupState.registering => l.embassyDashRegistering,
      SetupState.registered => l.embassyRegistered,
    };
    final rows = [
      (l.embassyDashState, Text(state, style: context.type.body)),
      (l.embassySetupOperator, SelectableText(setup.operatorAddr, style: context.type.mono)),
      if (setup.ownerAddr.isNotEmpty)
        (l.embassySetupOwner, SelectableText(setup.ownerAddr, style: context.type.mono)),
      if (setup.blobEndpoint.isNotEmpty)
        (l.embassySetupBlobEndpoint, SelectableText(setup.blobEndpoint, style: context.type.body)),
      if (setup.keyVersion > 0)
        (l.embassySetupKeyVersion, Text(setup.keyVersion.toString(), style: context.type.body)),
    ];
    return LayoutBuilder(
      builder: (context, constraints) {
        final stack = AppBreakpoints.isMobile(constraints.maxWidth);
        return Column(
          children: [
            for (final (label, value) in rows)
              ListRow(
                leading: stack ? null : SizedBox(
                  width: constraints.maxWidth * .28,
                  child: Text(label, style: context.type.body),
                ),
                child: stack
                    ? Column(
                        crossAxisAlignment: CrossAxisAlignment.start,
                        children: [
                          Text(label, style: context.type.small),
                          const Gap(AppSpacing.x4),
                          value,
                        ],
                      )
                    : value,
              ),
          ],
        );
      },
    );
  }
}
