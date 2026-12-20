// Live node events (`GET /api/v1/events`, gateway sse.go, F-UI-01): one
// authenticated stream, filtered to the event names a screen asks for, that
// reconnects with `Last-Event-ID` so the node replays what was missed.
import 'dart:async';
import 'dart:convert';

import 'package:flutter/foundation.dart';

import '../../model/node/node_models.dart';
import 'node_api.dart';
import 'sse_http_error.dart';
import 'sse_parser.dart';
import 'sse_transport.dart' as transport;

export 'sse_http_error.dart';

typedef SseOpener = Stream<List<int>> Function(
  Uri uri,
  Map<String, String> headers,
);

enum NodeStreamState { idle, connecting, open, retrying, stopped }

class NodeEventStream {
  NodeEventStream({
    required this.api,
    this.types = const {},
    SseOpener? opener,
    Future<void> Function(Duration)? delay,
    this.backoff = const [
      Duration(seconds: 1),
      Duration(seconds: 2),
      Duration(seconds: 5),
      Duration(seconds: 10),
      Duration(seconds: 30),
    ],
  })  : _open = opener ?? transport.openSseStream,
        _delay = delay ?? Future<void>.delayed;

  final NodeApi api;

  /// Event names to deliver (`run.finished`, `agreement.status`…); empty
  /// delivers every event.
  final Set<String> types;
  final List<Duration> backoff;
  final SseOpener _open;
  final Future<void> Function(Duration) _delay;

  final _events = StreamController<NodeEvent>.broadcast();
  final _reconnected = StreamController<void>.broadcast();
  final state = ValueNotifier<NodeStreamState>(NodeStreamState.idle);

  /// Last event id seen; sent back on reconnect.
  String? lastEventId;

  /// Last connection failure (HTTP status), for a quiet "live updates paused".
  int? lastErrorStatus;

  StreamSubscription<List<int>>? _sub;
  bool _running = false;
  bool _everOpen = false;
  bool _pendingReconnect = false;
  int _attempt = 0;
  int _reconnectCount = 0;
  int _gen = 0;

  Stream<NodeEvent> get events => _events.stream;

  /// Emits once whenever the stream recovers from a drop (`retrying -> open`)
  /// so mounted screens can resync if any events aged out of server replay.
  Stream<void> get reconnected => _reconnected.stream;

  /// Refresh the same active views after a local change without reconnecting.
  void refreshViews() {
    if (!_reconnected.isClosed) _reconnected.add(null);
  }

  int get retryAttempt => _attempt;
  int get reconnectCount => _reconnectCount;

  void start() {
    if (_running) return;
    _running = true;
    _connect();
  }

  /// Cancels any active backoff wait and opens a fresh connection immediately,
  /// preserving [lastEventId] so the node replays missed events.
  void reconnectNow() {
    if (!_running) {
      start();
      return;
    }
    _gen++;
    _sub?.cancel();
    _sub = null;
    _connect();
  }

  void stop({bool clearCursor = false}) {
    _running = false;
    _gen++;
    _sub?.cancel();
    _sub = null;
    _attempt = 0;
    _everOpen = false;
    _pendingReconnect = false;
    if (clearCursor) {
      lastEventId = null;
      lastErrorStatus = null;
    }
    state.value = NodeStreamState.stopped;
  }

  void dispose() {
    stop();
    _events.close();
    _reconnected.close();
    state.dispose();
  }

  Map<String, String> _headers() => {
        ...api.headers(json: false),
        'Accept': 'text/event-stream',
        if (lastEventId != null) 'Last-Event-ID': lastEventId!,
      };

  void _connect() {
    if (!_running) return;
    final gen = ++_gen;
    state.value = _attempt > 0 || _pendingReconnect
        ? NodeStreamState.retrying
        : NodeStreamState.connecting;
    final parser = SseParser();
    // Chunked UTF-8 decoding keeps a multi-byte character split across two
    // network chunks intact.
    final bytesIn =
        const Utf8Decoder(allowMalformed: true).startChunkedConversion(
      _TextSink((text) {
        for (final frame in parser.add(text)) {
          _dispatch(frame);
        }
      }),
    );
    _sub = _open(api.uri('/api/v1/events'), _headers()).listen(
      (bytes) {
        if (!_running || gen != _gen) return;
        if (state.value != NodeStreamState.open) {
          final recovered = _everOpen && (_attempt > 0 || _pendingReconnect);
          state.value = NodeStreamState.open;
          _everOpen = true;
          _pendingReconnect = false;
          _attempt = 0;
          lastErrorStatus = null;
          if (recovered) {
            _reconnectCount++;
            if (!_reconnected.isClosed) _reconnected.add(null);
          }
        }
        bytesIn.add(bytes);
      },
      onError: (Object e) => _retry(gen, e, parser.retry),
      onDone: () => _retry(gen, null, parser.retry),
      cancelOnError: true,
    );
  }

  void _dispatch(SseFrame frame) {
    if (frame.id != null && frame.id!.isNotEmpty) lastEventId = frame.id;
    if (types.isNotEmpty && !types.contains(frame.event)) return;
    Object? json;
    try {
      json = jsonDecode(frame.data);
    } on FormatException {
      return;
    }
    if (json is! Map<String, dynamic>) return;
    _events.add(NodeEvent.fromJson(frame.id ?? '', frame.event, json));
  }

  Future<void> _retry(int gen, Object? error, Duration? hint) async {
    if (gen != _gen) return;
    _sub = null;
    if (!_running) return;
    if (error is SseHttpError) {
      lastErrorStatus = error.status;
      if (error.status == 401 || error.status == 403) {
        // Session gone or role lost: the router takes over, no retry loop.
        if (error.status == 401) api.onUnauthorized?.call();
        stop();
        return;
      }
    }
    _pendingReconnect = true;
    state.value = NodeStreamState.retrying;
    var wait = hint ?? backoff[_attempt.clamp(0, backoff.length - 1)];
    if (error is SseHttpError && error.retryAfter != null) {
      wait = Duration(seconds: error.retryAfter!);
    }
    _attempt++;
    final retryGen = _gen;
    await _delay(wait);
    if (_running && _gen == retryGen && _sub == null) _connect();
  }
}

/// Shared screen-side subscriber for the single [NodeEventStream] connection
/// (F-UI-18, Risk #6: one connection, local per-screen filtering). Coalesces
/// rapid event bursts with a single timer and triggers a resync on reconnect.
class NodeLiveRefresher {
  NodeLiveRefresher({
    required NodeEventStream stream,
    required bool Function(NodeEvent) matches,
    required VoidCallback onRefresh,
    void Function(NodeEvent)? onEvent,
    this.debounce = const Duration(seconds: 1),
    this.refreshOnReconnect = true,
  }) : _onRefresh = onRefresh {
    _eventSub = stream.events.listen((e) {
      if (!matches(e)) return;
      onEvent?.call(e);
      _schedule();
    });
    if (refreshOnReconnect) {
      _reconnectSub = stream.reconnected.listen((_) => _schedule());
    }
  }

  final VoidCallback _onRefresh;
  final Duration debounce;
  final bool refreshOnReconnect;

  StreamSubscription<NodeEvent>? _eventSub;
  StreamSubscription<void>? _reconnectSub;
  Timer? _timer;

  void _schedule() {
    if (debounce <= Duration.zero) {
      _onRefresh();
      return;
    }
    _timer?.cancel();
    _timer = Timer(debounce, _onRefresh);
  }

  void cancel() {
    _eventSub?.cancel();
    _eventSub = null;
    _reconnectSub?.cancel();
    _reconnectSub = null;
    _timer?.cancel();
    _timer = null;
  }
}

class _TextSink implements Sink<String> {
  _TextSink(this.onText);
  final void Function(String) onText;

  @override
  void add(String data) => onText(data);

  @override
  void close() {}
}
