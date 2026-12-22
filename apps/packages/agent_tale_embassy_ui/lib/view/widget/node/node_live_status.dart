// Live SSE connection indicator & reconnect banner (F-UI-18, FR-W4):
// distinguishes Live, Connecting, Reconnecting (with Last-Event-ID cursor +
// manual Reconnect action), and Paused.
import 'package:agent_tale_core/agent_tale_core.dart';
import 'package:flutter/material.dart';

import '../../../service/node/node_event_stream.dart';
import 'node_design.dart';

/// Quiet live-stream connection indicator. When [hideWhenLive] is true (used
/// in page headers and steady-state rows), stays invisible while the SSE stream
/// is healthy and surfaces only when connecting, reconnecting, or paused.
class NodeLiveStatus extends StatelessWidget {
  const NodeLiveStatus({
    super.key,
    required this.stream,
    this.hideWhenLive = false,
  });

  final NodeEventStream stream;
  final bool hideWhenLive;

  @override
  Widget build(BuildContext context) {
    final c = context.colors;
    final l = context.l10n;
    return ValueListenableBuilder<NodeStreamState>(
      valueListenable: stream.state,
      builder: (context, s, _) {
        if (hideWhenLive && s == NodeStreamState.open) {
          return const SizedBox.shrink();
        }
        final (label, color, icon) = switch (s) {
          NodeStreamState.open => (
              l.embassyNodeLive,
              c.success,
              LineIconGlyph.checkCircle,
            ),
          NodeStreamState.retrying => (
              l.embassyNodeLiveReconnecting,
              c.warning,
              LineIconGlyph.wifiOff,
            ),
          NodeStreamState.connecting => (
              l.embassyNodeLiveConnecting,
              c.info,
              LineIconGlyph.refresh,
            ),
          NodeStreamState.idle || NodeStreamState.stopped => (
              l.embassyNodeLivePaused,
              c.textM,
              LineIconGlyph.wifiOff,
            ),
        };
        return Semantics(
          liveRegion: true,
          child: NodeStatusLabel(
            label: label,
            color: color,
            icon: icon,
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
