// Browser push bridge: the web implementation talks to window.agentTalePush
// (web/push_bridge.js); the stub keeps VM tests free of dart:js_interop.
export 'browser_push_stub.dart'
    if (dart.library.ui_web) 'browser_push_web.dart';
