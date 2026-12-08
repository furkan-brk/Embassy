/// Non-2xx answer to the event stream request.
class SseHttpError implements Exception {
  const SseHttpError(this.status, {this.retryAfter});
  final int status;

  /// `Retry-After` seconds of a 429, when sent.
  final int? retryAfter;

  @override
  String toString() => 'SseHttpError($status)';
}
