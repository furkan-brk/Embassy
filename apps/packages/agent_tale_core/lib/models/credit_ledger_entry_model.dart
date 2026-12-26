// Pure-Dart parser for GET /user/credits/history's `entries` array
// (backend: shared/pkg/models/credit_ledger.go CreditLedgerEntry). Kept
// separate from the raw Map<String,dynamic> that ApiService.getCreditHistory()
// currently returns so the Credit History screen has a typed, unit-testable
// row model instead of reaching into a mock list.

class CreditLedgerEntryModel {
  final int id;
  final int delta;
  final int balanceAfter;
  final String actionType;
  final String? nodeRef;
  final DateTime? createdAt;

  const CreditLedgerEntryModel({
    required this.id,
    required this.delta,
    required this.balanceAfter,
    required this.actionType,
    this.nodeRef,
    this.createdAt,
  });

  factory CreditLedgerEntryModel.fromJson(Map<String, dynamic> j) {
    return CreditLedgerEntryModel(
      id: (j['id'] as num?)?.toInt() ?? 0,
      delta: (j['delta'] as num?)?.toInt() ?? 0,
      balanceAfter: (j['balance_after'] as num?)?.toInt() ?? 0,
      actionType: (j['action_type'] as String?) ?? '',
      nodeRef: j['node_ref'] as String?,
      createdAt: DateTime.tryParse((j['created_at'] as String?) ?? ''),
    );
  }

  static List<CreditLedgerEntryModel> listFromJson(Map<String, dynamic> j) =>
      ((j['entries'] as List<dynamic>?) ?? const [])
          .whereType<Map<String, dynamic>>()
          .map(CreditLedgerEntryModel.fromJson)
          .toList();

  bool get isCredit => delta > 0;
}

/// Humanizes an `action_type` the UI has no specific copy/icon for yet
/// ("legend_run_node" → "Legend run node") — a graceful fallback rather than
/// silently mislabeling unknown backend action types.
String humanizeActionType(String actionType) {
  if (actionType.isEmpty) return 'Credit activity';
  final words = actionType.split('_');
  return words
      .map((w) => w.isEmpty ? w : '${w[0].toUpperCase()}${w.substring(1)}')
      .join(' ');
}
