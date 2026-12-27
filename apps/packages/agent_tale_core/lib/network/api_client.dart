// Interface for sending HTTP requests.
import 'dart:async';

/// Base contract for HTTP transport dispatching across Agent Tale.
/// Provides generic typed endpoints used by feature domain API extensions.
abstract class ApiClient {
  Future<T> getJson<T>(
    String endpoint, {
    Map<String, String>? headers,
    bool cached = false,
    Duration ttl = const Duration(seconds: 60),
  });

  Future<T> postJson<T>(
    String endpoint, {
    Object? body,
    Map<String, String>? headers,
  });

  Future<T> putJson<T>(
    String endpoint, {
    Object? body,
    Map<String, String>? headers,
  });

  Future<T> deleteJson<T>(
    String endpoint, {
    Object? body,
    Map<String, String>? headers,
  });
}
