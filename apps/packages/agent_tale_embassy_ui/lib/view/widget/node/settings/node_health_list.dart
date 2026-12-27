// Health of the node's components.
import 'package:agent_tale_core/agent_tale_core.dart';
import 'package:flutter/material.dart';

import '../../../../model/node/node_models.dart';
import '../common/node_design.dart';

Color nodeHealthColor(AppColors c, NodeHealthState s) => switch (s) {
      NodeHealthState.ok => c.success,
      NodeHealthState.degraded => c.warning,
      NodeHealthState.down => c.error,
      NodeHealthState.disabled || NodeHealthState.unknown => c.textM,
    };

LineIconGlyph? nodeHealthIcon(NodeHealthState s) => switch (s) {
      NodeHealthState.ok => LineIconGlyph.checkCircle,
      NodeHealthState.degraded => LineIconGlyph.alertCircle,
      NodeHealthState.down => LineIconGlyph.xCircle,
      NodeHealthState.disabled || NodeHealthState.unknown => null,
    };

String nodeHealthLabel(AppLocalizations l, NodeHealthState? state) =>
    switch (state) {
      NodeHealthState.ok => l.embassyHealthOk,
      NodeHealthState.degraded => l.embassyHealthDegraded,
      NodeHealthState.down => l.embassyHealthDown,
      NodeHealthState.disabled => l.embassyHealthDisabled,
      null => "…",
      NodeHealthState.unknown => l.embassyHealthUnknown,
    };

/// Compact grid of `/health` components with their status and optional latency.
class NodeHealthList extends StatelessWidget {
  const NodeHealthList({
    super.key,
    required this.health,
    this.latency = const {},
    this.columns = 2,
  });
  final Map<String, dynamic> latency;
  final NodeHealth health;
  final int columns;

  String _componentLabel(AppLocalizations l, String key) => switch (key) {
        'db' => l.embassyHealthDb,
        'rpc' => l.embassyHealthRpc,
        'llm' => l.embassyHealthLlm,
        'peers' => l.embassyHealthPeers,
        'chain_worker' => l.embassyHealthWorker,
        'listener_lag' => l.embassyHealthLag,
        _ => key,
      };

  @override
  Widget build(BuildContext context) {
    final c = context.colors;
    final l = context.l10n;
    final entries = health.components.entries.toList(growable: false);
    final cols = columns < 1 ? 1 : columns;
    return Column(
      crossAxisAlignment: CrossAxisAlignment.stretch,
      children: [
        LayoutBuilder(
          builder: (context, box) {
            const gap = AppSpacing.x10;
            final itemWidth = cols == 1
                ? box.maxWidth
                : (box.maxWidth - gap * (cols - 1)) / cols;
            return Wrap(
              spacing: gap,
              runSpacing: gap,
              children: [
                for (final e in entries)
                  SizedBox(
                    width: itemWidth,
                    child: Container(
                      padding: const EdgeInsets.symmetric(
                        horizontal: AppSpacing.x12,
                        vertical: AppSpacing.x10,
                      ),
                      decoration: BoxDecoration(
                        color: c.bg,
                        borderRadius: BorderRadius.circular(AppRadius.md),
                        border: Border.all(color: c.hairline),
                      ),
                      child: Row(
                        children: [
                          Expanded(
                            child: Column(
                              crossAxisAlignment: CrossAxisAlignment.start,
                              mainAxisSize: MainAxisSize.min,
                              children: [
                                Text(
                                  _componentLabel(l, e.key),
                                  maxLines: 1,
                                  overflow: TextOverflow.ellipsis,
                                  style: context.text.bodySmall!.copyWith(
                                    color: c.textH,
                                    fontWeight: FontWeight.w600,
                                  ),
                                ),
                                if (latency[e.key] != null) ...[
                                  const Gap(AppSpacing.x2),
                                  Text(
                                    l.embassyUiLatency(
                                      latency[e.key].toString(),
                                    ),
                                    style: context.type.monoMicro,
                                  ),
                                ],
                              ],
                            ),
                          ),
                          const Gap(AppSpacing.x8),
                          NodeStatusLabel(
                            label: nodeHealthLabel(l, e.value),
                            color: nodeHealthColor(c, e.value),
                            icon: nodeHealthIcon(e.value),
                          ),
                        ],
                      ),
                    ),
                  ),
              ],
            );
          },
        ),
        // An alarm that names a component is already shown by its card above.
        for (final a in health.alarms)
          if (!health.components.containsKey(a))
            InlineNote(a, tone: NoteTone.warn),
      ],
    );
  }
}
