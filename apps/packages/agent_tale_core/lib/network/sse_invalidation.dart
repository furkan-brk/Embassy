// Picks the live event client for the platform.
export 'sse_invalidation_stub.dart'
    if (dart.library.ui_web) 'sse_invalidation_web.dart';
