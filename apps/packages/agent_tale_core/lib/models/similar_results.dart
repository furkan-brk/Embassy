// Parses the `similar` / `similar_reason` pair that every searchable listing
// endpoint attaches (v3.45). Pure Dart — no package:web, so it is unit-testable
// on the VM (mention_filter.dart / canvas_geometry.dart pattern).
//
// The backend answers "did this query really match anything?" with a strict,
// non-fuzzy lexical probe rather than a score threshold, and everything that
// isn't a strict match (fuzzy near-misses, vector neighbours) arrives here
// instead of in the results array. Both fields are omitted entirely when there
// is nothing to attach, so absence is the normal case, not an error.
//
// Four endpoints read the same shape (agents, guilds, public workflows, public
// missions); the composition lives in one place for the same reason
// `search.EmbedText` does on the backend — four hand-kept copies drift.

/// Reason strings as sent by the backend (`search.SimilarReason`).
class SimilarReason {
  SimilarReason._();

  /// The strict lexical probe found nothing at all.
  static const noExactMatch = 'no_exact_match';

  /// There were genuine matches, just not a full page of them.
  static const partialPage = 'partial_page';
}

/// Reads `similar` + `similar_reason` out of a listing response.
///
/// Returns an empty list and an empty reason when the fields are absent — the
/// caller renders nothing extra. Entries that aren't JSON objects are dropped
/// instead of throwing: a bad row in the *fallback* set must never break the
/// real results parsed alongside it.
({List<T> similar, String similarReason}) parseSimilar<T>(
  Map<String, dynamic> data,
  T Function(Map<String, dynamic>) fromJson,
) {
  final raw = data['similar'];
  if (raw is! List || raw.isEmpty) {
    return (similar: const [], similarReason: '');
  }
  final list = raw.whereType<Map<String, dynamic>>().map(fromJson).toList();
  if (list.isEmpty) return (similar: const [], similarReason: '');
  return (
    similar: list,
    similarReason: (data['similar_reason'] as String?) ?? '',
  );
}
