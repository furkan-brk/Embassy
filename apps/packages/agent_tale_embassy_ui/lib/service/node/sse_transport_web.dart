// Live event stream in the browser, with the session header.
import 'dart:async';
import 'dart:js_interop';

import 'package:web/web.dart' as web;

import 'sse_http_error.dart';

/// Opens the event stream with fetch() so the Bearer header can be sent; the
/// request is aborted when the subscription is cancelled.
Stream<List<int>> openSseStream(Uri uri, Map<String, String> headers) {
  final abort = web.AbortController();
  late final StreamController<List<int>> out;
  var cancelled = false;

  Future<void> pump() async {
    try {
      final h = web.Headers();
      headers.forEach((k, v) => h.append(k, v));
      final res = await web.window
          .fetch(
            uri.toString().toJS,
            web.RequestInit(
              method: 'GET',
              headers: h,
              signal: abort.signal,
              cache: 'no-store',
            ),
          )
          .toDart;
      if (!res.ok) {
        throw SseHttpError(
          res.status,
          retryAfter: int.tryParse(res.headers.get('retry-after') ?? ''),
        );
      }
      final body = res.body;
      if (body == null) return;
      final reader = body.getReader() as web.ReadableStreamDefaultReader;
      while (!cancelled) {
        final chunk = await reader.read().toDart;
        if (chunk.done) break;
        final value = chunk.value;
        if (value != null) out.add((value as JSUint8Array).toDart);
      }
    } catch (e, st) {
      if (!cancelled) out.addError(e, st);
    } finally {
      if (!cancelled) await out.close();
    }
  }

  out = StreamController<List<int>>(
    onListen: pump,
    onCancel: () {
      cancelled = true;
      abort.abort();
    },
  );
  return out.stream;
}
