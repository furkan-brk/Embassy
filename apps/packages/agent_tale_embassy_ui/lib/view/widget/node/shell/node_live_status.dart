// Live SSE connection indicator & reconnect banner (F-UI-18, FR-W4):
// distinguishes Live, Connecting, Reconnecting (with Last-Event-ID cursor +
// manual Reconnect action), and Paused.
import 'dart:async';

import 'package:agent_tale_core/agent_tale_core.dart';
import 'package:flutter/material.dart';

import '../../../../service/node/node_event_stream.dart';
import '../common/node_design.dart';

/// How long a dropped stream may take to come back before the page says so. A
/// proxy that closes long requests ends the stream every few minutes, and it
/// reopens within a second or two without losing an event.
const kNodeStreamGrace = Duration(seconds: 5);

/// Rebuilds with the stream's state and whether it has been reconnecting for
/// longer than [kNodeStreamGrace].
class _StreamOutageBuilder extends StatefulWidget {
  const _StreamOutageBuilder({required this.stream, required this.builder});

  final NodeEventStream stream;
  final Widget Function(BuildContext context, NodeStreamState state, bool long)
      builder;

  @override
  State<_StreamOutageBuilder> createState() => _StreamOutageBuilderState();
}

class _StreamOutageBuilderState extends State<_StreamOutageBuilder> {
  Timer? _grace;
  bool _long = false;

  @override
  void initState() {
    super.initState();
    widget.stream.state.addListener(_changed);
    _track();
  }

  @override
  void didUpdateWidget(_StreamOutageBuilder old) {
    super.didUpdateWidget(old);
    if (old.stream == widget.stream) return;
    old.stream.state.removeListener(_changed);
    widget.stream.state.addListener(_changed);
    _reset();
    _track();
  }

  @override
  void dispose() {
    widget.stream.state.removeListener(_changed);
    _grace?.cancel();
    super.dispose();
  }

  void _reset() {
    _grace?.cancel();
    _grace = null;
    _long = false;
  }

  void _track() {
    if (widget.stream.state.value != NodeStreamState.retrying) {
      _reset();
      return;
    }
    _grace ??= Timer(kNodeStreamGrace, () => setState(() => _long = true));
  }

  void _changed() => setState(_track);

  @override
  Widget build(BuildContext context) =>
      widget.builder(context, widget.stream.state.value, _long);
}

/// Quiet live-stream connection indicator. When [hideWhenLive] is true (used
/// in page headers and steady-state rows), stays invisible while the SSE stream
/// is healthy and surfaces only when connecting, paused, or reconnecting for
/// longer than [kNodeStreamGrace].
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
    return _StreamOutageBuilder(
      stream: stream,
      builder: (context, s, long) {
        final brief = s == NodeStreamState.retrying && !long;
        if (hideWhenLive && (s == NodeStreamState.open || brief)) {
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
/// has been reconnecting (with `Last-Event-ID`) for longer than
/// [kNodeStreamGrace].
class NodeReconnectBanner extends StatelessWidget {
  const NodeReconnectBanner({super.key, required this.stream});
  final NodeEventStream stream;

  @override
  Widget build(BuildContext context) {
    final c = context.colors;
    final l = context.l10n;
    return _StreamOutageBuilder(
      stream: stream,
      builder: (context, s, long) {
        if (!long) return const SizedBox.shrink();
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
              runSpacing: AppSpacing.x8,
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
