import 'package:agent_tale_core/agent_tale_core.dart';
import 'package:flutter/material.dart';

import '../../../model/node/node_ops_models.dart';
import 'node_role_labels.dart';

String _time(DateTime? t) {
  if (t == null) return '';
  final l = t.toLocal();
  String two(int n) => n.toString().padLeft(2, '0');
  return '${l.year}-${two(l.month)}-${two(l.day)} '
      '${two(l.hour)}:${two(l.minute)}:${two(l.second)}';
}

/// Audit entries as hairline rows: event, actor, time, payload refs.
class NodeAuditList extends StatelessWidget {
  const NodeAuditList({super.key, required this.entries});
  final List<NodeAuditEntry> entries;

  @override
  Widget build(BuildContext context) {
    return Column(
      children: [
        for (final e in entries)
          ListRow(
            dense: true,
            title: e.eventType,
            subtitle: [
              _time(e.ts),
              if (e.actor.isNotEmpty) shortAddress(e.actor),
              for (final r in e.refs.entries) '${r.key}=${r.value}',
            ].join(' · '),
            trailing: Text(e.idx.toString(), style: context.type.monoMicro),
          ),
      ],
    );
  }
}
