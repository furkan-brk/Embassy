import 'package:agent_tale_core/agent_tale_core.dart';
import 'package:flutter/material.dart';

import '../../../model/node/node_models.dart';

Color nodeHealthColor(AppColors c, NodeHealthState s) => switch (s) {
      NodeHealthState.ok => c.success,
      NodeHealthState.degraded => c.warning,
      NodeHealthState.down => c.error,
      NodeHealthState.disabled || NodeHealthState.unknown => c.textM,
    };

/// One row per `/health` component with its state.
class NodeHealthList extends StatelessWidget {
  const NodeHealthList(
      {super.key, required this.health, this.latency = const {}});
  final Map<String, dynamic> latency;
  final NodeHealth health;

  @override
  Widget build(BuildContext context) {
    final c = context.colors;
    final l = context.l10n;
    return Column(
      crossAxisAlignment: CrossAxisAlignment.start,
      children: [
        for (final e in health.components.entries)
          ListRow(
            dense: true,
            trailing: Wrap(
                spacing: AppSpacing.x8,
                crossAxisAlignment: WrapCrossAlignment.center,
                children: [
                  if (latency[e.key] != null)
                    Text("${latency[e.key]} ms", style: context.type.monoSmall),
                  StatusPill(
                    label: switch (e.value) {
                      NodeHealthState.ok => l.embassyHealthOk,
                      NodeHealthState.degraded => l.embassyHealthDegraded,
                      NodeHealthState.down => l.embassyHealthDown,
                      NodeHealthState.disabled => l.embassyHealthDisabled,
                      NodeHealthState.unknown => l.embassyHealthUnknown,
                    },
                    color: nodeHealthColor(c, e.value),
                  ),
                ]),
            child: Text(
              switch (e.key) {
                'db' => l.embassyHealthDb,
                'rpc' => l.embassyHealthRpc,
                'llm' => l.embassyHealthLlm,
                'peers' => l.embassyHealthPeers,
                'chain_worker' => l.embassyHealthWorker,
                'listener_lag' => l.embassyHealthLag,
                _ => e.key,
              },
              style: context.type.body,
            ),
          ),
        for (final a in health.alarms) InlineNote(a, tone: NoteTone.warn),
      ],
    );
  }
}
