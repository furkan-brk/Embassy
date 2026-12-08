// Streaming GET for the node's `/api/v1/events`. A browser EventSource cannot
// send the `Authorization: Bearer` header the node requires, so the web build
// reads the response body through fetch(); other platforms stream with
// package:http.
export 'sse_transport_io.dart'
    if (dart.library.js_interop) 'sse_transport_web.dart';
