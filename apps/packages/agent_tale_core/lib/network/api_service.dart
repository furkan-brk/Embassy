// The platform API client: session, cache and error handling.
import 'dart:async';
import 'dart:convert';

import 'package:agent_tale_core/models/agent_chat_models.dart';
import 'package:agent_tale_core/models/agent_model.dart';
import 'package:agent_tale_core/models/search_status.dart';
import 'package:agent_tale_core/models/similar_results.dart';
import 'package:agent_tale_core/models/user_ai_provider_model.dart';
import 'package:agent_tale_core/network/api_client.dart';
import 'package:agent_tale_core/network/api_constants.dart';
import 'package:agent_tale_core/network/notification_live.dart';
import 'package:agent_tale_core/network/sse_cache_mapping.dart';
import 'package:agent_tale_core/network/sse_invalidation.dart';
import 'package:agent_tale_core/utils/snack_bar_service.dart';
import 'package:flutter/foundation.dart';
import 'package:flutter_secure_storage/flutter_secure_storage.dart';
import 'package:http/http.dart' as http;

part 'api/agent_api.dart';
part 'api/ai_config_api.dart';
part 'api/roles_api.dart';
part 'api/auth_api.dart';
part 'api/user_ai_provider_api.dart';
part 'api/user_api.dart';

const _kTokenKey = 'jwt_token';

/// Shared plumbing for every API domain mixin: in-memory TTL cache,
/// exponential-backoff retry and JWT token lifecycle.
abstract class _ApiBase implements ApiClient {
  // ── In-memory TTL cache ──────────────────────────────────────────────────
  final Map<String, ({dynamic data, DateTime expiry})> _cache = {};
  String? _workspaceId;
  int _requestScope = 0;

  void setWorkspace(String? id) {
    if (_workspaceId == id) return;
    _workspaceId = id;
    _requestScope++;
    invalidateCache();
  }

  void _requireCurrentScope(int scope) {
    if (scope != _requestScope) {
      throw StateError(
        'The request belongs to a previous workspace or session.',
      );
    }
  }

  SseInvalidationConnection? _sseConnection;
  Timer? _sseRetryTimer;
  final List<SigilStatusCallback> _sigilStatusListeners = [];

  void addSigilStatusListener(SigilStatusCallback listener) {
    _sigilStatusListeners.add(listener);
  }

  void removeSigilStatusListener(SigilStatusCallback listener) {
    _sigilStatusListeners.remove(listener);
  }

  final List<NotificationLiveCallback> _notificationListeners = [];

  /// Live notification events from the private SSE stream: a new inbox row,
  /// a read-state change (any tab or device), or a stream (re)connect after
  /// which listeners should refetch. See `notification_live.dart`.
  void addNotificationListener(NotificationLiveCallback listener) {
    _notificationListeners.add(listener);
  }

  void removeNotificationListener(NotificationLiveCallback listener) {
    _notificationListeners.remove(listener);
  }

  void _notifyNotificationListeners(NotificationLiveEvent event) {
    for (final listener in List<NotificationLiveCallback>.from(
      _notificationListeners,
    )) {
      listener(event);
    }
  }

  void _onPrivateEvent(String event, Map<String, dynamic> data) {
    final parsed = parseNotificationLiveEvent(event, data);
    if (parsed != null) _notifyNotificationListeners(parsed);
  }

  T? _getCache<T>(String key) {
    final entry = _cache[key];
    if (entry == null || DateTime.now().isAfter(entry.expiry)) return null;
    return entry.data as T;
  }

  void _setCache(
    String key,
    dynamic data, {
    Duration ttl = const Duration(seconds: 60),
  }) {
    _cache[key] = (data: data, expiry: DateTime.now().add(ttl));
  }

  void invalidateCache([String? prefix]) {
    if (prefix == null) {
      _cache.clear();
    } else {
      _cache.removeWhere((k, _) => k.startsWith(prefix));
    }
  }

  T? getCache<T>(String key) => _getCache<T>(key);

  void setCache(
    String key,
    dynamic data, {
    Duration ttl = const Duration(seconds: 60),
  }) =>
      _setCache(key, data, ttl: ttl);
  // ────────────────────────────────────────────────────────────────────────

  // ── Shared HTTP client + central 401 handling ─────────────────────────────
  final http.Client _http = _AuthHttpClient();

  http.Client get httpClient => _http;

  bool get isMock => false;

  /// Wired by main.dart after the router exists. Invoked once when an
  /// authenticated request returns 401 (real session expiry) so the app can
  /// clear state and route to the login screen.
  static void Function()? onSessionExpired;

  /// Wired by main.dart. Invoked when a signed-out visitor triggers an action
  /// (any non-GET request) that the backend rejects with 401, so the app can
  /// send them to the login screen instead of surfacing a raw error. Signed-out
  /// GETs are left alone: public pages may probe optional endpoints in the
  /// background, and auth-only pages are already gated by the router.
  static void Function()? onAuthRequired;

  /// Debounce: a burst of concurrent 401s must only trigger the expiry flow
  /// once. Re-armed when a fresh token is stored.
  static bool _sessionExpiryHandled = false;

  /// Debounce for [onAuthRequired]: one redirect per burst of rejected calls.
  static DateTime? _lastAuthRequired;

  void _onUnauthorizedResponse(http.BaseRequest request) {
    if (request.headers['Authorization'] != _headers['Authorization']) return;
    if (request.headers['X-Workspace-Id'] != _workspaceId) return;
    if (_token == null) {
      if (request.method == 'GET') return;
      final now = DateTime.now();
      final last = _lastAuthRequired;
      if (last != null && now.difference(last) < const Duration(seconds: 2)) {
        return;
      }
      _lastAuthRequired = now;
      onAuthRequired?.call();
      return;
    }
    if (_sessionExpiryHandled) return;
    _sessionExpiryHandled = true;
    clearToken();
    onSessionExpired?.call();
  }

  // JWT lives in flutter_secure_storage, never in the general-purpose
  // LocalKvStore used elsewhere in the app for non-sensitive keys.
  static const _secureStorage = FlutterSecureStorage();

  String? _token;
  void setToken(String t) {
    if (_token != t) {
      setWorkspace(null);
      _requestScope++;
      invalidateCache();
    }
    _token = t;
    _sessionExpiryHandled = false;
    _secureStorage.write(key: _kTokenKey, value: t);
    unawaited(_connectInvalidationEvents());
  }

  void clearToken() {
    setWorkspace(null);
    _requestScope++;
    _token = null;
    _sseRetryTimer?.cancel();
    _sseRetryTimer = null;
    _sseConnection?.close();
    _sseConnection = null;
    _secureStorage.delete(key: _kTokenKey);
    invalidateCache();
    // Signed out: whatever a listener shows (e.g. the bell's count) is stale.
    _notifyNotificationListeners(const NotificationStreamReconnected());
  }

  bool get isAuthenticated => _token != null;

  /// The active session JWT, if any. Exposed (read-only) so the `/authorize`
  /// consent gate (AuthorizeScreen) can hand this same token to a terminal
  /// caller when the browser already has a live session, instead of forcing
  /// a redundant wallet reconnect/re-sign.
  String? get currentToken => _token;

  /// Call once at app startup to restore a previously saved JWT.
  Future<void> init() async {
    _token = await _secureStorage.read(key: _kTokenKey);
    if (_token != null) unawaited(_connectInvalidationEvents());
  }

  Future<void> _connectInvalidationEvents() async {
    final token = _token;
    if (token == null) return;
    try {
      final response = await _http
          .post(Uri.parse(ApiConstants.eventsTicket), headers: _headers)
          .timeout(const Duration(seconds: 8));
      if (response.statusCode != 200 || _token != token) return;
      final body = jsonDecode(response.body) as Map<String, dynamic>;
      final ticket = body['ticket'];
      if (ticket is! String || ticket.isEmpty) return;
      final uri = Uri.parse(ApiConstants.events)
          .replace(queryParameters: {'ticket': ticket});
      _sseConnection?.close();
      _sseConnection = connectSse(
        uri.toString(),
        _invalidateCacheNamespace,
        _invalidateSnapshot,
        _notifySigilStatus,
        _onPrivateEvent,
        _scheduleSseReconnect,
      );
    } catch (_) {
      _scheduleSseReconnect();
    }
  }

  void _notifySigilStatus(int agentId, String status) {
    for (final listener in List<SigilStatusCallback>.from(
      _sigilStatusListeners,
    )) {
      listener(agentId, status);
    }
  }

  void _scheduleSseReconnect() {
    if (_token == null || _sseRetryTimer != null) return;
    _sseRetryTimer = Timer(const Duration(seconds: 2), () {
      _sseRetryTimer = null;
      unawaited(_connectInvalidationEvents());
    });
  }

  void _invalidateSnapshot(Map<String, dynamic> snapshot) {
    // A snapshot is a resync hint; clearing public families is safe and does
    // not make the SSE stream authoritative for application correctness.
    for (final namespace in snapshot.keys) {
      _invalidateCacheNamespace(namespace, 0);
    }
    // Every new connection starts with a snapshot; private events sent while
    // the stream was down are gone, so notification listeners resync.
    _notifyNotificationListeners(const NotificationStreamReconnected());
  }

  void _invalidateCacheNamespace(String namespace, int generation) {
    final prefix = cachePrefixForInvalidation(namespace);
    if (prefix != null) invalidateCache(prefix);
  }

  Map<String, String> get _headers => {
        'Content-Type': 'application/json',
        if (_token != null) 'Authorization': 'Bearer $_token',
        if (_workspaceId != null) 'X-Workspace-Id': _workspaceId!,
      };

  Map<String, String> get authHeaders => _headers;

  // ── ApiClient implementation ───────────────────────────────────────────────

  @override
  Future<T> getJson<T>(
    String endpoint, {
    Map<String, String>? headers,
    bool cached = false,
    Duration ttl = const Duration(seconds: 60),
  }) async {
    final cacheKey = endpoint;
    if (cached) {
      final hit = _getCache<T>(cacheKey);
      if (hit != null) return hit;
    }
    final requestScope = _requestScope;
    final mergedHeaders = {..._headers, if (headers != null) ...headers};
    final res = await _http.get(Uri.parse(endpoint), headers: mergedHeaders);
    _requireCurrentScope(requestScope);
    if (res.statusCode >= 200 && res.statusCode < 300) {
      final decoded = jsonDecode(res.body) as T;
      if (cached) _setCache(cacheKey, decoded, ttl: ttl);
      return decoded;
    }
    throw http.ClientException(
      'HTTP ${res.statusCode}: ${res.body}',
      Uri.parse(endpoint),
    );
  }

  @override
  Future<T> postJson<T>(
    String endpoint, {
    Object? body,
    Map<String, String>? headers,
  }) async {
    final requestScope = _requestScope;
    final mergedHeaders = {..._headers, if (headers != null) ...headers};
    final res = await _http.post(
      Uri.parse(endpoint),
      headers: mergedHeaders,
      body: body is String ? body : (body != null ? jsonEncode(body) : null),
    );
    _requireCurrentScope(requestScope);
    if (res.statusCode >= 200 && res.statusCode < 300) {
      return jsonDecode(res.body) as T;
    }
    throw http.ClientException(
      'HTTP ${res.statusCode}: ${res.body}',
      Uri.parse(endpoint),
    );
  }

  @override
  Future<T> putJson<T>(
    String endpoint, {
    Object? body,
    Map<String, String>? headers,
  }) async {
    final requestScope = _requestScope;
    final mergedHeaders = {..._headers, if (headers != null) ...headers};
    final res = await _http.put(
      Uri.parse(endpoint),
      headers: mergedHeaders,
      body: body is String ? body : (body != null ? jsonEncode(body) : null),
    );
    _requireCurrentScope(requestScope);
    if (res.statusCode >= 200 && res.statusCode < 300) {
      return jsonDecode(res.body) as T;
    }
    throw http.ClientException(
      'HTTP ${res.statusCode}: ${res.body}',
      Uri.parse(endpoint),
    );
  }

  @override
  Future<T> deleteJson<T>(
    String endpoint, {
    Object? body,
    Map<String, String>? headers,
  }) async {
    final requestScope = _requestScope;
    final mergedHeaders = {..._headers, if (headers != null) ...headers};
    final res = await _http.delete(
      Uri.parse(endpoint),
      headers: mergedHeaders,
      body: body is String ? body : (body != null ? jsonEncode(body) : null),
    );
    _requireCurrentScope(requestScope);
    if (res.statusCode >= 200 && res.statusCode < 300) {
      if (res.body.isEmpty) return null as T;
      return jsonDecode(res.body) as T;
    }
    throw http.ClientException(
      'HTTP ${res.statusCode}: ${res.body}',
      Uri.parse(endpoint),
    );
  }
}

class ApiService extends _ApiBase
    with
        _AgentApi,
        _AuthApi,
        _UserApi,
        _AiConfigApi,
        _RolesApi,
        _UserAiProviderApi {
  static ApiService? _instance;
  static ApiService get instance => _instance ??= ApiService._();
  ApiService._();

  /// Test-only seam: lets widget/unit tests swap in a mock (e.g. a
  /// `mocktail` fake extending [ApiService]) instead of the real HTTP-backed
  /// singleton. Never call from production code.
  @visibleForTesting
  static set instance(ApiService value) => _instance = value;

  static set onSessionExpired(void Function()? cb) =>
      _ApiBase.onSessionExpired = cb;

  static set onAuthRequired(void Function()? cb) =>
      _ApiBase.onAuthRequired = cb;
}

/// HTTP client that funnels every response through one place so an expired
/// session (401) is handled centrally instead of crashing individual call
/// sites. Delegates the actual transport to a real [http.Client].
class _AuthHttpClient extends http.BaseClient {
  final http.Client _inner = http.Client();

  @override
  Future<http.StreamedResponse> send(http.BaseRequest request) async {
    final res = await _inner.send(request);
    if (res.statusCode == 401) {
      ApiService.instance._onUnauthorizedResponse(request);
    }
    return res;
  }
}
