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
  final state = ValueNotifier<NodeStreamState>(NodeStreamState.idle);

  /// Last event id seen; sent back on reconnect.
  String? lastEventId;

  /// Last connection failure (HTTP status), for a quiet "live updates paused".
  int? lastErrorStatus;

  StreamSubscription<List<int>>? _sub;
  bool _running = false;
  int _attempt = 0;

  Stream<NodeEvent> get events => _events.stream;

  void start() {
    if (_running) return;
    _running = true;
    _connect();
  }

  void stop() {
    _running = false;
    _sub?.cancel();
    _sub = null;
    state.value = NodeStreamState.stopped;
  }

  void dispose() {
    stop();
    _events.close();
    state.dispose();
  }

  Map<String, String> _headers() => {
        ...api.headers(json: false),
        'Accept': 'text/event-stream',
        if (lastEventId != null) 'Last-Event-ID': lastEventId!,
      };

  void _connect() {
    if (!_running) return;
    state.value = NodeStreamState.connecting;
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
        if (state.value != NodeStreamState.open) {
          state.value = NodeStreamState.open;
          _attempt = 0;
          lastErrorStatus = null;
        }
        bytesIn.add(bytes);
      },
      onError: (Object e) => _retry(e, parser.retry),
      onDone: () => _retry(null, parser.retry),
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

  Future<void> _retry(Object? error, Duration? hint) async {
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
    state.value = NodeStreamState.retrying;
    var wait = hint ?? backoff[_attempt.clamp(0, backoff.length - 1)];
    if (error is SseHttpError && error.retryAfter != null) {
      wait = Duration(seconds: error.retryAfter!);
    }
    _attempt++;
    await _delay(wait);
    if (_running && _sub == null) _connect();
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
