import 'dart:convert';

import 'package:agent_tale_core/embassy/embassy_eip712.dart';
import 'package:agent_tale_core/embassy/embassy_keccak.dart';
import 'package:flutter_test/flutter_test.dart';

import 'fixtures/embassy_eip712_vectors.dart';

// F-DLV-02 / ADR-K02 §2.5: Dart hashes every Embassy EIP-712 message exactly
// as ethers (contracts/test/vectors/eip712.json) and Go do. The vectors are
// embedded (no dart:io) so this also runs with `--platform chrome`, where
// the Keccak 32-bit lane code actually matters.
void main() {
  final file = jsonDecode(kEmbassyEip712VectorsJson) as Map<String, dynamic>;

  test('keccak256 known answers', () {
    expect(
      embassyHex(embassyKeccak256(const [])),
      '0xc5d2460186f7233c927e7db2dcc703c0e500b653ca82273b7bfad8045d85a470',
    );
    expect(
      embassyHex(embassyKeccak256Utf8('abc')),
      '0x4e03657aea45a94fc7d47ba826c8d667c0d1e6e33a64a036ec44f58fa12d6c45',
    );
    // Longer than one 136-byte block, and exactly one block (values from
    // go-ethereum crypto.Keccak256).
    expect(
      embassyHex(embassyKeccak256Utf8('a' * 200)),
      '0x96ea54061def936c4be90b518992fdc6f12f535068a256229aca54267b4d084d',
    );
    expect(
      embassyHex(embassyKeccak256Utf8('b' * 136)),
      '0x121b76d0b19f3c2c7632310b92c54cddd59d16a6b5aafe84696426f10e5733bf',
    );
  });

  for (final raw in file['vectors'] as List<dynamic>) {
    final v = raw as Map<String, dynamic>;
    test(v['name'] as String, () {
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
      final msg =
          (v['message'] as Map<String, dynamic>).cast<String, Object?>();
      expect(embassyEncodeType(primary, fields), v['encodeType']);
      expect(embassyHex(embassyTypeHash(primary, fields)), v['typeHash']);
      expect(embassyHex(embassyDomainSeparator(domain)), v['domainSeparator']);
      expect(
        embassyHex(embassyHashStruct(primary, fields, msg)),
        v['structHash'],
      );
      expect(
        embassyHex(embassyEip712Digest(domain, primary, fields, msg)),
        v['digest'],
      );
    });
  }

  test('all 10 app field lists, constants, and embassyTypedData match vectors',
      () {
    expect(kEmbassyRegistryDomainName, 'EmbassyRegistry');
    expect(kEmbassyRegistryDomainVersion, '2');
    expect(kEmbassyAgreementsDomainName, 'EmbassyAgreements');
    expect(kEmbassyAgreementsDomainVersion, '1');
    expect(kEmbassyBlobDomainName, 'AgentTaleEmbassy');
    expect(kEmbassyBlobDomainVersion, '1');
    expect(kAgreementDecisionAccept, 1);
    expect(kAgreementDecisionReject, 2);
    expect(kAgreementDecisionCancel, 3);
    expect(kAgreementDecisionRequestCancellation, 4);
    expect(kReportDecisionReject, 2);
    expect(kReportDecisionRejectRerun, 3);

    final byName = <String, Map<String, dynamic>>{
      for (final v in file['vectors'] as List<dynamic>)
        (v as Map<String, dynamic>)['name'] as String: v,
    };

    final cases = <String, (String, List<EmbassyTypedField>)>{
      'register_node': ('RegisterNode', embassyRegisterNodeFields),
      'set_officer_add': ('SetOfficer', embassySetOfficerFields),
      'set_officer_remove': ('SetOfficer', embassySetOfficerFields),
      'freeze_node': ('FreezeNode', embassyFreezeNodeFields),
      'propose_agreement': ('ProposeAgreement', embassyProposeAgreementFields),
      'agreement_decision_accept': (
        'AgreementDecision',
        embassyAgreementDecisionFields
      ),
      'agreement_decision_reject': (
        'AgreementDecision',
        embassyAgreementDecisionFields
      ),
      'agreement_decision_cancel': (
        'AgreementDecision',
        embassyAgreementDecisionFields
      ),
      'agreement_decision_request_cancellation': (
        'AgreementDecision',
        embassyAgreementDecisionFields
      ),
      'report_approval': ('ReportApproval', embassyReportApprovalFields),
      'report_decision_reject': ('ReportDecision', embassyReportDecisionFields),
      'report_decision_reject_rerun': (
        'ReportDecision',
        embassyReportDecisionFields
      ),
      'blob_fetch': ('BlobFetch', embassyBlobFetchFields),
      'manual_dispute': ('ManualDispute', embassyManualDisputeFields),
      'job_decision_approve': ('JobDecision', embassyJobDecisionFields),
      'job_decision_reject': ('JobDecision', embassyJobDecisionFields),
    };

    for (final entry in cases.entries) {
      final v = byName[entry.key]!;
      final (primary, fields) = entry.value;
      final d = v['domain'] as Map<String, dynamic>;
      final domain = EmbassyEip712Domain(
        name: d['name'] as String,
        version: d['version'] as String,
        chainId: d['chainId'] as int,
        verifyingContract: d['verifyingContract'] as String,
      );
      final msg =
          (v['message'] as Map<String, dynamic>).cast<String, Object?>();

      expect(
        embassyEncodeType(primary, fields),
        v['encodeType'],
        reason: entry.key,
      );
      expect(
        embassyHex(embassyTypeHash(primary, fields)),
        v['typeHash'],
        reason: entry.key,
      );
      expect(
        embassyHex(embassyDomainSeparator(domain)),
        v['domainSeparator'],
        reason: entry.key,
      );
      expect(
        embassyHex(embassyHashStruct(primary, fields, msg)),
        v['structHash'],
        reason: entry.key,
      );
      expect(
        embassyHex(embassyEip712Digest(domain, primary, fields, msg)),
        v['digest'],
        reason: entry.key,
      );

      final typed = embassyTypedData(domain, primary, fields, msg);
      expect(typed['primaryType'], primary);
      expect(typed['domain'], domain.toJson());
      final typesMap = typed['types'] as Map<String, dynamic>;
      expect(typesMap.containsKey('EIP712Domain'), isTrue);
      expect(typesMap[primary], [
        for (final f in fields) {'name': f.name, 'type': f.type},
      ]);
      expect(typed['message'], msg);
    }

    // Negative integers are rejected explicitly.
    expect(
      () => embassyHashStruct('FreezeNode', embassyFreezeNodeFields, {
        'node': '0x3762ec0Df9eD163E5Ffb7a7b2C60c0b14bf6be57',
        'nonce': -1,
        'deadline': '1798761600',
      }),
      throwsArgumentError,
    );
  });
}
