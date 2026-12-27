// Checks that Dart computes the same signatures and hashes as Go.
import 'dart:convert';
import 'dart:io';

import 'package:agent_tale_core/embassy/embassy_eip712.dart';
import 'package:agent_tale_core/embassy/embassy_keccak.dart';

void _assert(bool cond, String msg) {
  if (!cond) {
    stderr.writeln('ASSERTION FAILED: $msg');
    exit(1);
  }
}

void main(List<String> args) {
  final repoRoot = Directory.current.path;
  final vectorsPath =
      '$repoRoot${Platform.pathSeparator}contracts${Platform.pathSeparator}test${Platform.pathSeparator}vectors${Platform.pathSeparator}eip712.json';
  final file = jsonDecode(File(vectorsPath).readAsStringSync()) as Map<String, dynamic>;
  final vectors = file['vectors'] as List<dynamic>;

  // All 13 EIP-712 vectors across the Registry, Agreements and blob domains.
  _assert(vectors.length >= 13, 'Expected >= 13 vectors, got ${vectors.length}');
  for (final raw in vectors) {
    final v = raw as Map<String, dynamic>;
    final d = v['domain'] as Map<String, dynamic>;
    final domain = EmbassyEip712Domain(
      name: d['name'] as String,
      version: d['version'] as String,
      chainId: d['chainId'] as int,
      verifyingContract: d['verifyingContract'] as String,
    );
    final primary = v['primaryType'] as String;
    final fields = [
      for (final f in (v['types'] as Map<String, dynamic>)[primary] as List)
        EmbassyTypedField((f as Map)['name'] as String, f['type'] as String),
    ];
    final msg = (v['message'] as Map<String, dynamic>).cast<String, Object?>();
    _assert(embassyEncodeType(primary, fields) == v['encodeType'], 'encodeType mismatch for ${v['name']}');
    _assert(embassyHex(embassyDomainSeparator(domain)) == v['domainSeparator'], 'domainSeparator mismatch for ${v['name']}');
    _assert(embassyHex(embassyHashStruct(primary, fields, msg)) == v['structHash'], 'structHash mismatch for ${v['name']}');
    _assert(embassyHex(embassyEip712Digest(domain, primary, fields, msg)) == v['digest'], 'digest mismatch for ${v['name']}');
  }

  // Tampering with the domain (chainId, verifyingContract) or field (reportId) diverges digest.
  final ra = vectors.firstWhere((e) => (e as Map)['name'] == 'report_approval') as Map<String, dynamic>;
  final raDom = ra['domain'] as Map<String, dynamic>;
  final raMsg = (ra['message'] as Map<String, dynamic>).cast<String, Object?>();
  final baseDom = EmbassyEip712Domain(
    name: raDom['name'] as String,
    version: raDom['version'] as String,
    chainId: raDom['chainId'] as int,
    verifyingContract: raDom['verifyingContract'] as String,
  );
  final badChainDom = EmbassyEip712Domain(
    name: baseDom.name,
    version: baseDom.version,
    chainId: baseDom.chainId + 1,
    verifyingContract: baseDom.verifyingContract,
  );
  final badContractDom = EmbassyEip712Domain(
    name: baseDom.name,
    version: baseDom.version,
    chainId: baseDom.chainId,
    verifyingContract: '0x9999999999999999999999999999999999999999',
  );
  final dBadChain = embassyHex(embassyEip712Digest(badChainDom, 'ReportApproval', embassyReportApprovalFields, raMsg));
  final dBadContract = embassyHex(embassyEip712Digest(badContractDom, 'ReportApproval', embassyReportApprovalFields, raMsg));
  final badMsg = Map<String, Object?>.from(raMsg)
    ..['reportId'] = '0xffffffffffffffffffffffffffffffffffffffffffffffffffffffffffffffff';
  final dBadReport = embassyHex(embassyEip712Digest(baseDom, 'ReportApproval', embassyReportApprovalFields, badMsg));

  _assert(dBadChain != ra['digest'], 'Tampered chainId must diverge digest');
  _assert(dBadContract != ra['digest'], 'Tampered verifyingContract must diverge digest');
  _assert(dBadReport != ra['digest'], 'Tampered reportId must diverge digest');

  // Live local chainId 31337 deterministic cross-language ReportApproval & ReportDecision (reject_rerun=3) digests.
  // If --json is passed (or default fixture), output JSON for Go/Node cross-verification.
  final liveDomain = EmbassyEip712Domain(
    name: 'EmbassyAgreements',
    version: '1',
    chainId: 31337,
    verifyingContract: Platform.environment['EMBASSY_AGREEMENTS_ADDRESS']?.isNotEmpty == true
        ? Platform.environment['EMBASSY_AGREEMENTS_ADDRESS']!
        : '0x2222222222222222222222222222222222222222',
  );
  final fixedAgr = '0xaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaa';
  final fixedRep = '0xbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbb';
  final fixedContent = '0xcccccccccccccccccccccccccccccccccccccccccccccccccccccccccccccccc';
  final fixedReason = '0xdddddddddddddddddddddddddddddddddddddddddddddddddddddddddddddddd';
  final fixedDeadline = '1893456000';

  final approvalDigest = embassyHex(embassyEip712Digest(
    liveDomain,
    'ReportApproval',
    embassyReportApprovalFields,
    {
      'agreementId': fixedAgr,
      'reportId': fixedRep,
      'contentHash': fixedContent,
      'deadline': fixedDeadline,
    },
  ));
  final rejectRerunDigest = embassyHex(embassyEip712Digest(
    liveDomain,
    'ReportDecision',
    embassyReportDecisionFields,
    {
      'agreementId': fixedAgr,
      'reportId': fixedRep,
      'contentHash': fixedContent,
      'decision': 3,
      'reasonHash': fixedReason,
      'deadline': fixedDeadline,
    },
  ));

  if (args.contains('--json')) {
    stdout.writeln(jsonEncode({
      'vectors_verified': vectors.length,
      'live_domain_chain_id': liveDomain.chainId,
      'live_verifying_contract': liveDomain.verifyingContract,
      'report_approval_digest': approvalDigest,
      'report_decision_reject_rerun_digest': rejectRerunDigest,
    }));
  } else {
    stdout.writeln('DART EIP-712 CROSS-CHECK OK: ${vectors.length} vectors verified, tamper checks diverge, live-chain digests computed');
  }
}
