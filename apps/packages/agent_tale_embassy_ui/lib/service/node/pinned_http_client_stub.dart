import 'package:http/http.dart' as http;

import 'node_event_stream.dart';
import 'sse_transport.dart' as transport;

/// Browsers manage TLS verification natively; certificate SHA-256 pinning runs
/// on native Android/IO builds (`pinned_http_client_io.dart`).
bool get supportsTlsPinning => false;

bool verifyPinnedCertificateDer(
  List<int> derBytes, {
  required String expectedSha256,
}) =>
    false;

http.Client createPinnedHttpClient({
  required String host,
  required String certSha256,
  Duration connectionTimeout = const Duration(seconds: 15),
}) =>
    http.Client();

SseOpener createPinnedSseOpener({
  required String host,
  required String certSha256,
  Duration connectionTimeout = const Duration(seconds: 15),
}) =>
    transport.openSseStream;
