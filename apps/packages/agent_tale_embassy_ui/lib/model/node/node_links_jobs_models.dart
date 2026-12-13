// Node Links & Jobs signing challenge models, local JobDecision EIP-712
// verifier (K-14, F-FED-15, F-UI-16), and SSE event matchers.
// Reuses EmbassyLink, EmbassyLinks, EmbassyJob and EmbassyLinkOpResult from
// embassy_models.dart directly so node & platform share one wire contract.
import '../embassy_logic.dart';
import '../embassy_models.dart';
import 'node_approval_models.dart';
import 'node_fed_models.dart';
import 'node_models.dart';
import 'node_typed_data.dart';

String _s(Map j, String k) => j[k] is String ? j[k] as String : '';
int _i(Map j, String k) => (j[k] as num?)?.toInt() ?? 0;

/// EIP-712 `JobDecision` challenge returned by `POST /api/v1/jobs/{id}/decision`
/// when called without a signature (`officer_decision.go`, K-14).
class NodeJobDecisionChallenge {
  const NodeJobDecisionChallenge({
    required this.digest,
    required this.deadline,
    this.typedData,
  });

  final String digest;
  final int deadline;
  final NodeTypedData? typedData;

  static NodeJobDecisionChallenge? fromJson(Map<String, dynamic> j) {
    final rawTd = j['typed_data'] ?? j['typedData'];
    if (rawTd is! Map) return null;
    final digest = _s(j, 'digest');
    final deadline = _i(j, 'deadline');
    final td = NodeTypedData.fromJson(rawTd, digest: digest);
    return NodeJobDecisionChallenge(
      digest: digest,
      deadline: deadline,
      typedData: td,
    );
  }
}

/// Response of one `POST /api/v1/jobs/{id}/decision` call.
class NodeJobDecisionStep {
  const NodeJobDecisionStep({
    this.needsSignature = false,
    this.challenge,
    this.jobId = '',
    this.status = '',
  });

  final bool needsSignature;
  final NodeJobDecisionChallenge? challenge;
  final String jobId;
  final String status;

  factory NodeJobDecisionStep.fromJson(Map<String, dynamic> j) {
    final ch = NodeJobDecisionChallenge.fromJson(j);
    if (ch != null) {
      return NodeJobDecisionStep(needsSignature: true, challenge: ch);
    }
    return NodeJobDecisionStep(
      jobId: _s(j, 'jobId').isNotEmpty ? _s(j, 'jobId') : '${j['jobId'] ?? ''}',
      status: _s(j, 'status'),
    );
  }
}

/// Local 7-point verification of a `JobDecision` EIP-712 challenge before
/// asking the Officer's wallet to sign (`K-14`, `F-UI-03`, `officer_decision.go`).
///
/// Mirrors `embassyjobs.OfficerDecisions.Verify`:
/// - `primaryType == 'JobDecision'`
/// - `digestMatches` and matches `challenge.digest`
/// - `jobId` equals the job's on-chain `job.jobId` (when known)
/// - `approve` boolean matches the Officer's intended decision
/// - `reasonCode` equals `0` on approve, or `reasonCode > 0 ? reasonCode : 5` on reject
/// - `reasonHash == keccak256(trim(note))`
/// - `deadline == challenge.deadline && deadline > 0`
bool verifyJobDecisionChallenge({
  required EmbassyJob job,
  required NodeJobDecisionChallenge challenge,
  required bool approve,
  int reasonCode = 0,
  String note = '',
  String expectedRecipient = '',
}) {
  final td = challenge.typedData;
  if (td == null) return false;
  if (td.primaryType != 'JobDecision') return false;
  if (!td.digestMatches) return false;
  final local = td.localDigest();
  if (local == null) return false;
  if (challenge.digest.isNotEmpty && !sameHex(local, challenge.digest)) {
    return false;
  }

  final msg = td.message;
  if (expectedRecipient.isNotEmpty &&
      !sameHex('${msg['recipient'] ?? ''}', expectedRecipient)) {
    return false;
  }
  if (job.jobId.isNotEmpty && '${msg['jobId'] ?? ''}' != job.jobId) {
    return false;
  }
  if (msg['approve'] != approve) return false;

  final expectedReason =
      approve ? 0 : (reasonCode > 0 ? reasonCode : defaultRejectReason);
  final msgReason = msg['reasonCode'] is num
      ? (msg['reasonCode'] as num).toInt()
      : int.tryParse('${msg['reasonCode'] ?? ''}');
  if (msgReason != expectedReason) return false;

  final expectedHash = embassyReasonHash(normalizeApprovalReason(note));
  if (!sameHex('${msg['reasonHash'] ?? ''}', expectedHash)) return false;

  final msgDeadline = msg['deadline'] is num
      ? (msg['deadline'] as num).toInt()
      : int.tryParse('${msg['deadline'] ?? ''}');
  if (msgDeadline == null ||
      msgDeadline <= 0 ||
      msgDeadline != challenge.deadline) {
    return false;
  }
  return true;
}

/// Whether [e] should refresh the Links list (`Plan §6.2`).
bool isLinkEvent(NodeEvent e) => e.type == 'link.status';

/// Whether [e] should refresh the Jobs & Inbox lists (`Plan §6.2`).
bool isJobEvent(NodeEvent e) => e.type == 'job.status';
