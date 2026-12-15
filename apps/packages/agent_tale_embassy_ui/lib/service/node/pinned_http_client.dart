// Certificate-pinned HTTP & SSE client factory for the Embassy Mobile Approver
// (EPIC 9, F-MOB-01). Uses dart:io SecurityContext(withTrustedRoots: false) +
// leaf X.509 DER SHA-256 verification on Android/IO, and falls back to the
// browser HTTP stack on Web builds.
export 'pinned_http_client_stub.dart'
    if (dart.library.io) 'pinned_http_client_io.dart';
