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
  const NodeHealthList({super.key, required this.health});
  final NodeHealth health;

  @override
  Widget build(BuildContext context) {
    final c = context.colors;
    return Column(
      crossAxisAlignment: CrossAxisAlignment.start,
      children: [
        KeyValueList(
          rows: [
            for (final e in health.components.entries)
              (
                e.key,
                Align(
                  alignment: Alignment.centerLeft,
                  child: StatusPill(
                    label: e.value.name,
                    color: nodeHealthColor(c, e.value),
                  ),
                ),
              ),
          ],
        ),
        for (final a in health.alarms) InlineNote(a, tone: NoteTone.warn),
      ],
    );
  }
}
