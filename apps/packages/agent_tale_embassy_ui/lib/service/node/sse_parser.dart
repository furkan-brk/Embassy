// Server-sent events framing (WHATWG "event stream interpretation"), kept
// free of IO so the node event stream can be tested on the VM.

/// One dispatched SSE event.
class SseFrame {
  const SseFrame({required this.event, required this.data, this.id});

  /// `event:` field, `message` when absent.
  final String event;
  final String data;

  /// `id:` of this frame, null when the frame carried none.
  final String? id;
}

/// Incremental parser: [add] text chunks as they arrive (any split, `\n`,
/// `\r\n` or `\r` line ends), get back the frames each chunk completed.
class SseParser {
  final _line = StringBuffer();
  final _data = StringBuffer();
  var _hasData = false;
  String _event = '';
  String? _id;
  bool _pendingCr = false;

  /// Server's `retry:` hint in milliseconds, if any.
  int? retryMs;

  /// [retryMs] rounded up to whole seconds (reconnect granularity).
  Duration? get retry =>
      retryMs == null ? null : Duration(seconds: (retryMs! / 1000).ceil());

  List<SseFrame> add(String chunk) {
    final out = <SseFrame>[];
    for (var i = 0; i < chunk.length; i++) {
      final ch = chunk[i];
      if (_pendingCr) {
        _pendingCr = false;
        if (ch == '\n') continue;
      }
      if (ch == '\r' || ch == '\n') {
        _pendingCr = ch == '\r';
        _endLine(out);
      } else {
        _line.write(ch);
      }
    }
    return out;
  }

  void _endLine(List<SseFrame> out) {
    final line = _line.toString();
    _line.clear();
    if (line.isEmpty) {
      if (_hasData) {
        out.add(
          SseFrame(
            event: _event.isEmpty ? 'message' : _event,
            data: _data.toString(),
            id: _id,
          ),
        );
      }
      _data.clear();
      _hasData = false;
      _event = '';
      _id = null;
      return;
    }
    if (line.startsWith(':')) return; // comment / heartbeat
    final colon = line.indexOf(':');
    final field = colon < 0 ? line : line.substring(0, colon);
    var value = colon < 0 ? '' : line.substring(colon + 1);
    if (value.startsWith(' ')) value = value.substring(1);
    switch (field) {
      case 'data':
        if (_hasData) _data.write('\n');
        _data.write(value);
        _hasData = true;
      case 'event':
        _event = value;
      case 'id':
        if (!value.contains('\u0000')) _id = value;
      case 'retry':
        final ms = int.tryParse(value);
        if (ms != null && ms >= 0) retryMs = ms;
    }
  }
}
