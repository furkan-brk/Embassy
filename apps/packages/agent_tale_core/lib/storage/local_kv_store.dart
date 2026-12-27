// Picks the local store for the platform.
export 'local_kv_store_stub.dart'
    if (dart.library.ui_web) 'local_kv_store_web.dart';
