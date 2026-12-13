// Owner & Officer management models + pure-Dart validation (F-UI-20, ADR-K01/K02).
import 'package:agent_tale_core/agent_tale_core.dart';

import 'node_settings_models.dart';
import 'node_typed_data.dart';

/// Confirmation keyword required in the Emergency Freeze Node danger dialog.
const kNodeFreezeConfirmKeyword = 'FREEZE';

/// Lifecycle status of a pending Officer change before finalized `OfficerSet`.
enum NodeOfficerProposalStatus { awaitingOwnerSig, pendingChain }

/// One pending Officer addition or revocation tracked by the node until
/// finalized `OfficerSet` lands on `EmbassyRegistry v2`.
class NodeOfficerProposal {
  const NodeOfficerProposal({
    required this.officer,
    required this.active,
    required this.status,
    this.proposedBy = '',
    this.proposedAtMs = 0,
    this.txHash = '',
  });

  final String officer;
  final bool active;
  final NodeOfficerProposalStatus status;
  final String proposedBy;
  final int proposedAtMs;
  final String txHash;

  bool get awaitingOwnerSig =>
      status == NodeOfficerProposalStatus.awaitingOwnerSig;
  bool get pendingChain => status == NodeOfficerProposalStatus.pendingChain;

  factory NodeOfficerProposal.fromJson(Map<String, dynamic> j) {
    final rawStatus = '${j['status'] ?? ''}'.trim().toLowerCase();
    final status = rawStatus == 'pending_chain' || rawStatus == 'pending'
        ? NodeOfficerProposalStatus.pendingChain
        : NodeOfficerProposalStatus.awaitingOwnerSig;
    return NodeOfficerProposal(
      officer: '${j['officer'] ?? j['wallet'] ?? ''}'.trim(),
      active: j['active'] != false,
      status: status,
      proposedBy: '${j['proposedBy'] ?? ''}'.trim(),
      proposedAtMs: (j['proposedAt'] as num?)?.toInt() ?? 0,
      txHash: '${j['txHash'] ?? ''}'.trim(),
    );
  }
}

/// Combined `GET /api/v1/officers` snapshot: finalized on-chain officers plus
/// pending proposals awaiting Owner signature or finalized `OfficerSet`.
class NodeOfficersSnapshot {
  const NodeOfficersSnapshot({
    this.officers = const [],
    this.pending = const [],
  });

  final List<NodeOfficerEntry> officers;
  final List<NodeOfficerProposal> pending;

  factory NodeOfficersSnapshot.fromJson(Map<String, dynamic> j) {
    final rawOfficers = j['officers'];
    final rawPending = j['pending'];
    return NodeOfficersSnapshot(
      officers: [
        if (rawOfficers is List)
          for (final row in rawOfficers)
            if (row is Map)
              NodeOfficerEntry.fromJson(row.cast<String, dynamic>()),
      ],
      pending: [
        if (rawPending is List)
          for (final row in rawPending)
            if (row is Map)
              NodeOfficerProposal.fromJson(row.cast<String, dynamic>()),
      ],
    );
  }
}

/// Result of `PUT /api/v1/officers` or `POST /api/v1/node/freeze`:
/// either an EIP-712 challenge (`needsSignature == true`), a submitted on-chain
/// pending tx (`status == "pending"`), or a cancelled proposal.
class NodeOwnerActionResult {
  const NodeOwnerActionResult({
    this.needsSignature = false,
    this.owner = '',
    this.typedData,
    this.status = '',
    this.txHash = '',
  });

  final bool needsSignature;
  final String owner;
  final NodeTypedData? typedData;
  final String status;
  final String txHash;

  bool get isSubmitted => status == 'pending' && txHash.isNotEmpty;
  bool get isCancelled => status == 'cancelled';

  factory NodeOwnerActionResult.fromJson(Map<String, dynamic> j) =>
      NodeOwnerActionResult(
        needsSignature: j['needsSignature'] == true,
        owner: '${j['owner'] ?? ''}'.trim(),
        typedData: NodeTypedData.fromJson(j['typed_data']),
        status: '${j['status'] ?? ''}'.trim().toLowerCase(),
        txHash: '${j['txHash'] ?? ''}'.trim(),
      );
}

/// Client-side validation issue for a candidate Officer wallet address.
enum OfficerValidationIssue {
  empty,
  invalidAddress,
  matchesOperator,
  alreadyActive,
  alreadyPending,
}

/// Validates a wallet address before proposing or signing `SetOfficer`
/// (ADR-K02: officer != 0x0, officer != operator, no duplicate active/pending).
OfficerValidationIssue? validateOfficerCandidate(
  String rawWallet, {
  String operatorAddr = '',
  List<NodeOfficerEntry> existingOfficers = const [],
  List<NodeOfficerProposal> pendingProposals = const [],
  bool targetActive = true,
}) {
  final trimmed = rawWallet.trim();
  if (trimmed.isEmpty) return OfficerValidationIssue.empty;
  if (!isValidEmbassyWalletAddress(trimmed)) {
    return OfficerValidationIssue.invalidAddress;
  }
  final lower = trimmed.toLowerCase();
  if (operatorAddr.trim().isNotEmpty &&
      lower == operatorAddr.trim().toLowerCase()) {
    return OfficerValidationIssue.matchesOperator;
  }
  if (targetActive &&
      existingOfficers.any(
        (o) => o.active && o.wallet.trim().toLowerCase() == lower,
      )) {
    return OfficerValidationIssue.alreadyActive;
  }
  if (pendingProposals.any(
    (p) => p.officer.trim().toLowerCase() == lower && p.active == targetActive,
  )) {
    return OfficerValidationIssue.alreadyPending;
  }
  return null;
}

/// Formats a readable node label (`Display name · 0x1234…abcd`) for the
/// pre-signature "Which node" summary row.
String formatNodeSummaryLabel(NodeIdentitySummary? identity) {
  if (identity == null) return '—';
  final name = identity.displayName.trim();
  final op = identity.operatorAddr.trim();
  if (name.isNotEmpty && op.isNotEmpty) return '$name · $op';
  if (name.isNotEmpty) return name;
  if (op.isNotEmpty) return op;
  return '—';
}
