// Parses `GET /agents/search-status` — the public probe the frontend polls
// to show a warning banner when OpenSearch has degraded to the SQL fallback
// path (see docs/vault/20-Kavramlar/Arama.md "Zarif bozulma"). Pure Dart —
// no package:web — same pattern as similar_results.dart.
//
// `configured: false` (OPENSEARCH_URL never set) is normal SQL-only
// operation, not a degradation — [isDegraded] only reports true when
// OpenSearch is wired but its last query/write failed.

class SearchStatus {
  final bool configured;
  final bool healthy;
  final String? lastError;

  const SearchStatus({
    required this.configured,
    required this.healthy,
    this.lastError,
  });

  /// The one condition worth warning a user about — OpenSearch is supposed
  /// to be there and isn't answering, not simply unconfigured.
  bool get isDegraded => configured && !healthy;

  factory SearchStatus.fromJson(Map<String, dynamic> json) {
    return SearchStatus(
      configured: json['configured'] as bool? ?? false,
      healthy: json['healthy'] as bool? ?? true,
      lastError: json['last_error'] as String?,
    );
  }

  /// Fetch failed or hasn't resolved yet — never render a banner off this.
  static const unknown = SearchStatus(configured: false, healthy: true);
}
