import 'dart:convert';
import 'dart:io';

import 'package:agent_tale_core/embassy/embassy_eip712.dart';
import 'package:agent_tale_core/embassy/embassy_keccak.dart';
import 'package:flutter_test/flutter_test.dart';

// F-DLV-02 / ADR-K02 §2.5: Dart hashes every Embassy EIP-712 message exactly
// as ethers (contracts/test/vectors/eip712.json) and Go do.
void main() {
  final file = jsonDecode(File(
    '../../../contracts/test/vectors/eip712.json',
  ).readAsStringSync()) as Map<String, dynamic>;

  test('keccak256 known answers', () {
    expect(embassyHex(embassyKeccak256(const [])),
        '0xc5d2460186f7233c927e7db2dcc703c0e500b653ca82273b7bfad8045d85a470');
    expect(embassyHex(embassyKeccak256Utf8('abc')),
        '0x4e03657aea45a94fc7d47ba826c8d667c0d1e6e33a64a036ec44f58fa12d6c45');
    // Longer than one 136-byte block, and exactly one block (values from
    // go-ethereum crypto.Keccak256).
    expect(embassyHex(embassyKeccak256Utf8('a' * 200)),
        '0x96ea54061def936c4be90b518992fdc6f12f535068a256229aca54267b4d084d');
    expect(embassyHex(embassyKeccak256Utf8('b' * 136)),
        '0x121b76d0b19f3c2c7632310b92c54cddd59d16a6b5aafe84696426f10e5733bf');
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
      expect(embassyHex(embassyDomainSeparator(domain)), v['domainSeparator']);
      expect(
          embassyHex(embassyHashStruct(primary, fields, msg)), v['structHash']);
      expect(embassyHex(embassyEip712Digest(domain, primary, fields, msg)),
          v['digest']);
    });
  }

  test('the app field lists match the vectors', () {
    final byName = <String, Map<String, dynamic>>{
      for (final v in file['vectors'] as List<dynamic>)
        (v as Map<String, dynamic>)['name'] as String: v,
    };
    String enc(String name) => byName[name]!['encodeType'] as String;
    expect(embassyEncodeType('ReportApproval', embassyReportApprovalFields),
        enc('report_approval'));
    expect(embassyEncodeType('ReportDecision', embassyReportDecisionFields),
        enc('report_decision_reject'));
  });
}
