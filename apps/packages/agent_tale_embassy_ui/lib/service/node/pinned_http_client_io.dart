import 'dart:io';

import 'package:crypto/crypto.dart';
import 'package:http/http.dart' as http;
import 'package:http/io_client.dart';

import '../../model/node/node_mobile_models.dart';
import 'node_event_stream.dart';

/// True on native IO platforms (Android/iOS/desktop/VM) where TLS certificate
/// SHA-256 pinning is enforced directly on every socket handshake.
bool get supportsTlsPinning => true;

/// Verifies that [derBytes] (a leaf X.509 certificate's DER encoding) matches
/// [expectedSha256] (lowercase 64-char hex).
bool verifyPinnedCertificateDer(
  List<int> derBytes, {
  required String expectedSha256,
}) {
  final expected = normalizeCertSha256(expectedSha256);
  if (expected.isEmpty || derBytes.isEmpty) return false;
  final actual = sha256.convert(derBytes).toString().toLowerCase();
  return actual == expected;
}

HttpClient _buildPinnedNativeClient({
  required String host,
  required String certSha256,
  required Duration connectionTimeout,
}) {
  final expectedPin = normalizeCertSha256(certSha256);
  final expectedHost = host.trim().toLowerCase();
  if (expectedPin.isEmpty) {
    return HttpClient()..connectionTimeout = connectionTimeout;
  }
  // Default SecurityContext has no trusted root CAs, ensuring EVERY TLS
  // certificate (self-signed or public-CA-signed) passes through our explicit
  // SHA-256 pin check instead of trusting ambient system CAs.
  final context = SecurityContext();
  final client = HttpClient(context: context)
    ..connectionTimeout = connectionTimeout
    ..badCertificateCallback = (X509Certificate cert, String peerHost, int _) {
      if (expectedHost.isNotEmpty &&
          peerHost.trim().toLowerCase() != expectedHost) {
        return false;
      }
      return verifyPinnedCertificateDer(
        cert.der,
        expectedSha256: expectedPin,
      );
    };
  return client;
}

/// Creates a `package:http` [http.Client] pinned to the Embassy node's leaf
/// TLS certificate SHA-256 fingerprint (F-MOB-01).
http.Client createPinnedHttpClient({
  required String host,
  required String certSha256,
  Duration connectionTimeout = const Duration(seconds: 15),
}) =>
    IOClient(
      _buildPinnedNativeClient(
        host: host,
        certSha256: certSha256,
        connectionTimeout: connectionTimeout,
      ),
    );

/// Creates an [SseOpener] that streams `/api/v1/events` over the same
/// TLS-pinned `HttpClient` used for REST calls on mobile.
SseOpener createPinnedSseOpener({
  required String host,
  required String certSha256,
  Duration connectionTimeout = const Duration(seconds: 15),
}) =>
    (Uri uri, Map<String, String> headers) async* {
      final client = createPinnedHttpClient(
        host: host,
        certSha256: certSha256,
        connectionTimeout: connectionTimeout,
      );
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
    };
