// Live SSE connection indicator & reconnect banner (F-UI-18, FR-W4):
// distinguishes Live, Connecting, Reconnecting (with Last-Event-ID cursor +
// manual Reconnect action), and Paused.
import 'package:agent_tale_core/agent_tale_core.dart';
import 'package:flutter/material.dart';

import '../../../service/node/node_event_stream.dart';

/// "Live" / "Connecting…" / "Reconnecting…" / "Live updates paused" pill.
class NodeLiveStatus extends StatelessWidget {
  const NodeLiveStatus({super.key, required this.stream});
  final NodeEventStream stream;

  @override
  Widget build(BuildContext context) {
    final c = context.colors;
    final l = context.l10n;
    return ValueListenableBuilder<NodeStreamState>(
      valueListenable: stream.state,
      builder: (context, s, _) {
        final (label, color, pulse) = switch (s) {
          NodeStreamState.open => (l.embassyNodeLive, c.success, true),
          NodeStreamState.retrying => (
              l.embassyNodeLiveReconnecting,
              c.warning,
              true,
            ),
          NodeStreamState.connecting => (
              l.embassyNodeLiveConnecting,
              c.info,
              true,
            ),
          NodeStreamState.idle || NodeStreamState.stopped => (
              l.embassyNodeLivePaused,
              c.textM,
              false,
            ),
        };
        return Semantics(
          liveRegion: true,
          child: StatusPill(
            label: label,
            color: color,
            pulse: pulse,
          ),
        );
      },
    );
  }
}

/// Non-blocking banner shown inside [NodeShell] whenever the shared SSE stream
/// drops and is reconnecting with `Last-Event-ID`.
class NodeReconnectBanner extends StatelessWidget {
  const NodeReconnectBanner({super.key, required this.stream});
  final NodeEventStream stream;

  @override
  Widget build(BuildContext context) {
    final c = context.colors;
    final l = context.l10n;
    return ValueListenableBuilder<NodeStreamState>(
      valueListenable: stream.state,
      builder: (context, s, _) {
        if (s != NodeStreamState.retrying) return const SizedBox.shrink();
        final cursor = stream.lastEventId;
        final msg = (cursor != null && cursor.isNotEmpty)
            ? l.embassyNodeReconnectBannerWithCursor(cursor)
            : l.embassyNodeReconnectBanner;
        return Semantics(
          liveRegion: true,
          child: Container(
            width: double.infinity,
            decoration: BoxDecoration(
              color: c.warning.withValues(alpha: 0.10),
              border: Border(bottom: BorderSide(color: c.hairline)),
            ),
            padding: const EdgeInsets.symmetric(
              horizontal: AppSpacing.x16,
              vertical: AppSpacing.x6,
            ),
            child: Wrap(
              crossAxisAlignment: WrapCrossAlignment.center,
              spacing: AppSpacing.x12,
              runSpacing: AppSpacing.x4,
              children: [
                LineIcon(LineIconGlyph.wifiOff, size: 16, color: c.warning),
                Text(
                  msg,
                  style: context.type.small.copyWith(color: c.textH),
                ),
                TextLinkButton(
                  label: l.embassyNodeReconnectNow,
                  icon: LineIconGlyph.refresh,
                  onPressed: stream.reconnectNow,
                ),
              ],
            ),
          ),
        );
      },
    );
  }
}
