import 'package:agent_tale_core/agent_tale_core.dart';
import 'package:flutter/material.dart';

import '../../../service/node/node_event_stream.dart';

/// "Live" / "Live updates paused" next to a page title.
class NodeLiveStatus extends StatelessWidget {
  const NodeLiveStatus({super.key, required this.stream});
  final NodeEventStream stream;

  @override
  Widget build(BuildContext context) {
    final c = context.colors;
    return ValueListenableBuilder<NodeStreamState>(
      valueListenable: stream.state,
      builder: (context, s, _) {
        final live = s == NodeStreamState.open;
        return StatusPill(
          label: live
              ? context.l10n.embassyNodeLive
              : context.l10n.embassyNodeLivePaused,
          color: live ? c.success : c.textM,
          pulse: live,
        );
      },
    );
  }
}
