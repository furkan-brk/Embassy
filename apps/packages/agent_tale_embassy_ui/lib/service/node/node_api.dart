// The Embassy node dashboard API (gateway :8443, F-UI-01) has
// its own wallet login, JWT, roles and `{code, message, next_step,
// request_id}` error body. Screens read [NodeError.message] and
// [NodeError.nextStep] through EmbassyErrorNote.
import 'dart:async';
import 'dart:convert';

import 'package:http/http.dart' as http;

import '../../model/node/node_models.dart';
import 'sse_parser.dart';

/// The platform sends wallet challenges and the node's own bearer token to
/// this origin. Never infer it from the host page, a query or a deep link.
String? nodeOrigin(String value) {
  final raw = value.trim();
  if (RegExp(r'[\s\\@%]').hasMatch(raw)) return null;
  final uri = Uri.tryParse(raw);
  if (uri == null ||
      uri.scheme != 'https' ||
      uri.host.isEmpty ||
      uri.userInfo.isNotEmpty ||
      uri.port < 1 ||
      uri.port > 65535 ||
      uri.hasQuery ||
      uri.hasFragment ||
      (uri.path.isNotEmpty && uri.path != '/')) {
    return null;
  }
  return uri.origin;
}

/// The node's base URL: `--dart-define=EMBASSY_NODE_URL=https://node:8443`,
/// else the page's own origin (the dashboard served by the node itself).
String defaultNodeBaseUrl() {
  const defined = String.fromEnvironment('EMBASSY_NODE_URL');
  if (defined.isNotEmpty) return defined.replaceAll(RegExp(r'/+$'), '');
  final base = Uri.base;
  if (base.scheme == 'http' || base.scheme == 'https') return base.origin;
  return 'https://localhost:8443';
}

class NodeApi {
  NodeApi({
    required this.baseUrl,
    http.Client? client,
    this.language = 'en',
    this.timeout = const Duration(seconds: 20),
  }) : _http = client ?? http.Client();

  final String baseUrl;
  final http.Client _http;
  final Duration timeout;

  /// `Accept-Language` — `tr` gets the Turkish catalogue copy.
  String language;

  /// Bearer token of the signed-in wallet; null before login.
  String? token;

  /// Called once per 401 on an authenticated call (session expired).
  void Function()? onUnauthorized;

  /// Error code for a 2xx answer this client cannot read (version skew).
  static const badResponse = 'BAD_RESPONSE';

  /// Chain writes wait for a receipt server-side.
  static const chainTimeout = Duration(seconds: 90);

  Uri uri(String path, [Map<String, String>? query]) {
    final u = Uri.parse('$baseUrl$path');
    return (query == null || query.isEmpty)
        ? u
        : u.replace(queryParameters: query);
  }

  Map<String, String> headers({bool json = true}) => {
        if (json) 'Content-Type': 'application/json',
        'Accept': 'application/json',
        'Accept-Language': language,
        if (token != null && token!.isNotEmpty)
          'Authorization': 'Bearer $token',
      };

  /// One request; never throws. [parse] maps the 2xx JSON body; completing
  /// [abort] drops the connection, which also ends the work on the node.
  /// With [onEvent] the node may report its work while it runs; the answer is
  /// the same either way.
  Future<NodeResult<T>> send<T>(
    String method,
    String path, {
    Object? body,
    Map<String, String>? query,
    T Function(Object? json)? parse,
    Duration? timeout,
    Future<void>? abort,
    void Function(Map<String, dynamic> event)? onEvent,
  }) async {
    final req = http.AbortableRequest(
      method,
      uri(path, query),
      abortTrigger: abort,
    )..headers.addAll(headers(json: body != null));
    if (body != null) req.body = jsonEncode(body);
    if (onEvent != null) req.headers['Accept'] = 'text/event-stream';
    try {
      final streamed = await _http.send(req).timeout(timeout ?? this.timeout);
      final live = onEvent != null &&
          (streamed.headers['content-type'] ?? '')
              .startsWith('text/event-stream');
      final res = live
          ? await _readEvents(streamed, onEvent)
          : await http.Response.fromStream(streamed);
      Object? json;
      if (res.body.isNotEmpty) {
        try {
          json = jsonDecode(res.body);
        } on FormatException {
          json = null;
        }
      }
      if (res.statusCode >= 200 && res.statusCode < 300) {
        try {
          return NodeResult<T>.ok(
            parse == null ? null : parse(json),
            status: res.statusCode,
          );
        } catch (_) {
          // The node answered, but not with what this client expects.
          return NodeResult<T>.fail(
            NodeError(
              status: res.statusCode,
              code: badResponse,
              requestId: res.headers['x-request-id'] ?? '',
            ),
          );
        }
      }
      final err = NodeError.fromJson(
        res.statusCode,
        json,
        language: req.headers['Accept-Language'] ?? '',
        requestId: res.headers['x-request-id'] ?? '',
      );
      if (res.statusCode == 401 &&
          token != null &&
          req.headers['Authorization'] == 'Bearer $token') {
        onUnauthorized?.call();
      }
      return NodeResult<T>.fail(err);
    } on TimeoutException {
      return const NodeResult.fail(
        NodeError(status: 0, code: 'UPSTREAM_TIMEOUT'),
      );
    } catch (_) {
      return const NodeResult.fail(NodeError(status: 0));
    }
  }

  /// The node writes at least a comment every 15 s while it works.
  static const _silence = Duration(seconds: 45);

  /// Hands each `activity` event to [onEvent] and returns the last event,
  /// `result`, as the plain response it stands for.
  static Future<http.Response> _readEvents(
    http.StreamedResponse res,
    void Function(Map<String, dynamic>) onEvent,
  ) async {
    final parser = SseParser();
    await for (final text
        in res.stream.timeout(_silence).transform(utf8.decoder)) {
      for (final frame in parser.add(text)) {
        final data = map(jsonDecode(frame.data));
        if (frame.event == 'activity') onEvent(data);
        if (frame.event == 'result') {
          return http.Response.bytes(
            utf8.encode(jsonEncode(data['body'])),
            (data['status'] as num).toInt(),
            headers: {
              ...res.headers,
              'content-type': 'application/json; charset=utf-8',
            },
          );
        }
      }
    }
    throw const FormatException('stream ended early');
  }

  static Map<String, dynamic> map(Object? j) =>
      j is Map<String, dynamic> ? j : const <String, dynamic>{};

  static List<Map<String, dynamic>> list(Object? j, String key) => [
        for (final e in (map(j)[key] as List?) ?? const [])
          if (e is Map<String, dynamic>) e,
      ];

  // ── Auth (gateway auth.go) ──────────────────────────────────────────────

  Future<NodeResult<NodeNonce>> nonce(String wallet) => send(
        'POST',
        '/api/v1/auth/nonce',
        body: {'walletAddress': wallet},
        parse: (j) => NodeNonce.fromJson(map(j)),
      );

  Future<NodeResult<NodeToken>> verify({
    required String wallet,
    required NodeNonce nonce,
    required String signature,
  }) =>
      send(
        'POST',
        '/api/v1/auth/verify',
        body: {
          'wallet': wallet,
          'nonce': nonce.nonce,
          'signature': signature,
          'issuedAt': nonce.issuedAt,
        },
        parse: (j) => NodeToken.fromJson(map(j)),
      );

  Future<NodeResult<NodeToken>> refresh() => send(
        'POST',
        '/api/v1/auth/refresh',
        parse: (j) => NodeToken.fromJson(map(j)),
      );

  // ── Health / setup (public) ─────────────────────────────────────────────

  Future<NodeResult<NodeHealth>> health() => send(
        'GET',
        '/api/v1/health',
        parse: (j) => NodeHealth.fromJson(map(j)),
      );

  Future<NodeResult<SetupStatus>> setupStatus() => send(
        'GET',
        '/api/v1/setup/status',
        parse: (j) {
          // A web server's HTML fallback can also be a 200. It must never
          // be treated as an uninitialized node requesting a passphrase.
          final data = map(j);
          if (!const {
            'uninitialized',
            'locked',
            'keys_ready',
            'registering',
            'registered',
          }.contains(data['state'])) {
            throw const FormatException();
          }
          return SetupStatus.fromJson(data);
        },
      );

  void close() => _http.close();
}
