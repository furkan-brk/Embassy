// Picks the web or the empty wallet service for the platform.
export 'wallet_service_stub.dart'
    if (dart.library.ui_web) 'wallet_service_web.dart';
