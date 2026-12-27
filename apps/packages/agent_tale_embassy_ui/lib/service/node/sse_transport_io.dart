// Live event stream outside the browser.
import 'package:http/http.dart' as http;

import 'sse_http_error.dart';

/// Opens the event stream; the stream errors with [SseHttpError] on non-2xx
/// and closes the connection when the subscription is cancelled.
Stream<List<int>> openSseStream(Uri uri, Map<String, String> headers) async* {
  final client = http.Client();
  try {
    final req = http.Request('GET', uri)..headers.addAll(headers);
    final res = await client.send(req);
    if (res.statusCode < 200 || res.statusCode >= 300) {
      throw SseHttpError(
        res.statusCode,
        retryAfter: int.tryParse(res.headers['retry-after'] ?? ''),
      );
    }
    yield* res.stream;
  } finally {
    client.close();
  }
}
