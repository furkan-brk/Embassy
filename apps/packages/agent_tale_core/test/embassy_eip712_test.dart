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

  group('F-UI-20 high-level typed-data builders match eip712.json vectors', () {
    final byName = <String, Map<String, dynamic>>{
      for (final v in file['vectors'] as List<dynamic>)
        (v as Map<String, dynamic>)['name'] as String: v,
    };

    void expectMatchesVector(EmbassyEip712Payload got, String vectorName) {
      final v = byName[vectorName]!;
      expect(got.primaryType, v['primaryType'], reason: vectorName);
      expect(got.domainSeparatorHex, v['domainSeparator'], reason: vectorName);
      expect(got.structHashHex, v['structHash'], reason: vectorName);
      expect(got.digestHex, v['digest'], reason: vectorName);
      final decoded = jsonDecode(got.toJsonString()) as Map<String, dynamic>;
      expect(decoded['primaryType'], v['primaryType'], reason: vectorName);
      expect(decoded['domain'], v['domain'], reason: vectorName);
      expect(decoded['message'], v['message'], reason: vectorName);
    }

    test('Owner builders: RegisterNode, SetOfficer (add/remove), FreezeNode',
        () {
      final reg = byName['register_node']!;
      final regMsg = reg['message'] as Map<String, dynamic>;
      final regDom = reg['domain'] as Map<String, dynamic>;
      expectMatchesVector(
        buildRegisterNodeTypedData(
          chainId: regDom['chainId'] as int,
          verifyingContract: regDom['verifyingContract'] as String,
          node: regMsg['node'] as String,
          owner: regMsg['owner'] as String,
          encPubKey: regMsg['encPubKey'] as String,
          nonce: BigInt.zero,
          deadline: BigInt.parse(regMsg['deadline'] as String),
        ),
        'register_node',
      );

      for (final name in ['set_officer_add', 'set_officer_remove']) {
        final v = byName[name]!;
        final m = v['message'] as Map<String, dynamic>;
        final d = v['domain'] as Map<String, dynamic>;
        expectMatchesVector(
          buildSetOfficerTypedData(
            chainId: d['chainId'] as int,
            verifyingContract: d['verifyingContract'] as String,
            node: m['node'] as String,
            officer: m['officer'] as String,
            active: m['active'] as bool,
            nonce: int.parse(m['nonce'] as String),
            deadline: m['deadline'] as String,
          ),
          name,
        );
      }

      final frz = byName['freeze_node']!;
      final frzMsg = frz['message'] as Map<String, dynamic>;
      final frzDom = frz['domain'] as Map<String, dynamic>;
      expectMatchesVector(
        buildFreezeNodeTypedData(
          chainId: frzDom['chainId'] as int,
          verifyingContract: frzDom['verifyingContract'] as String,
          node: frzMsg['node'] as String,
          nonce: int.parse(frzMsg['nonce'] as String),
          deadline: int.parse(frzMsg['deadline'] as String),
        ),
        'freeze_node',
      );
    });

    test('Officer builders: Agreement, Report, Dispute, and Job decisions', () {
      final prop = byName['propose_agreement']!;
      final pm = prop['message'] as Map<String, dynamic>;
      final pd = prop['domain'] as Map<String, dynamic>;
      expectMatchesVector(
        buildProposeAgreementTypedData(
          chainId: pd['chainId'] as int,
          verifyingContract: pd['verifyingContract'] as String,
          agreementId: pm['agreementId'] as String,
          requester: pm['requester'] as String,
          provider: pm['provider'] as String,
          templateHash: pm['templateHash'] as String,
          termsHash: pm['termsHash'] as String,
          validUntil: pm['validUntil'] as String,
          maxRuns: pm['maxRuns'] as int,
          deadline: pm['deadline'] as String,
        ),
        'propose_agreement',
      );

      for (final name in [
        'agreement_decision_accept',
        'agreement_decision_reject',
        'agreement_decision_cancel',
        'agreement_decision_request_cancellation',
      ]) {
        final v = byName[name]!;
        final m = v['message'] as Map<String, dynamic>;
        final d = v['domain'] as Map<String, dynamic>;
        expectMatchesVector(
          buildAgreementDecisionTypedData(
            chainId: d['chainId'] as int,
            verifyingContract: d['verifyingContract'] as String,
            agreementId: m['agreementId'] as String,
            termsHash: m['termsHash'] as String,
            decision: m['decision'] as int,
            deadline: m['deadline'] as String,
          ),
          name,
        );
      }

      final app = byName['report_approval']!;
      final am = app['message'] as Map<String, dynamic>;
      final ad = app['domain'] as Map<String, dynamic>;
      expectMatchesVector(
        buildReportApprovalTypedData(
          chainId: ad['chainId'] as int,
          verifyingContract: ad['verifyingContract'] as String,
          agreementId: am['agreementId'] as String,
          reportId: am['reportId'] as String,
          contentHash: am['contentHash'] as String,
          deadline: am['deadline'] as String,
        ),
        'report_approval',
      );

      for (final name in [
        'report_decision_reject',
        'report_decision_reject_rerun',
      ]) {
        final v = byName[name]!;
        final m = v['message'] as Map<String, dynamic>;
        final d = v['domain'] as Map<String, dynamic>;
        expectMatchesVector(
          buildReportDecisionTypedData(
            chainId: d['chainId'] as int,
            verifyingContract: d['verifyingContract'] as String,
            agreementId: m['agreementId'] as String,
            reportId: m['reportId'] as String,
            contentHash: m['contentHash'] as String,
            decision: m['decision'] as int,
            reasonHash: m['reasonHash'] as String,
            deadline: m['deadline'] as String,
          ),
          name,
        );
      }

      final disp = byName['manual_dispute']!;
      final dm = disp['message'] as Map<String, dynamic>;
      final dd = disp['domain'] as Map<String, dynamic>;
      expectMatchesVector(
        buildManualDisputeTypedData(
          chainId: dd['chainId'] as int,
          verifyingContract: dd['verifyingContract'] as String,
          agreementId: dm['agreementId'] as String,
          reportId: dm['reportId'] as String,
          reasonHash: dm['reasonHash'] as String,
          deadline: dm['deadline'] as String,
        ),
        'manual_dispute',
      );

      for (final name in ['job_decision_approve', 'job_decision_reject']) {
        final v = byName[name]!;
        final m = v['message'] as Map<String, dynamic>;
        final d = v['domain'] as Map<String, dynamic>;
        expectMatchesVector(
          buildJobDecisionTypedData(
            chainId: d['chainId'] as int,
            verifyingContract: d['verifyingContract'] as String,
            recipient: m['recipient'] as String,
            jobId: m['jobId'] as String,
            approve: m['approve'] as bool,
            reasonCode: m['reasonCode'] as int,
            reasonHash: m['reasonHash'] as String,
            deadline: m['deadline'] as String,
          ),
          name,
        );
      }
    });

    test('wallet address validator rejects malformed and zero addresses', () {
      expect(
        isValidEmbassyWalletAddress(
          '0x3762ec0Df9eD163E5Ffb7a7b2C60c0b14bf6be57',
        ),
        isTrue,
      );
      expect(
        isValidEmbassyWalletAddress(
          '0x0000000000000000000000000000000000000000',
        ),
        isFalse,
      );
      expect(
        isValidEmbassyWalletAddress(
          '0x0000000000000000000000000000000000000000',
          allowZero: true,
        ),
        isTrue,
      );
      expect(isValidEmbassyWalletAddress('0x1234'), isFalse);
      expect(isValidEmbassyWalletAddress('not-an-address'), isFalse);
    });
  });
}
