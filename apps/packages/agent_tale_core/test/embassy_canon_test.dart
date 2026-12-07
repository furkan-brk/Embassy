import 'dart:convert';
import 'dart:io';

import 'package:agent_tale_core/embassy/embassy_canon.dart';
import 'package:agent_tale_core/embassy/embassy_report_hash.dart';
import 'package:crypto/crypto.dart';
import 'package:flutter_test/flutter_test.dart';

// F-FND-05: Dart must produce the same JCS bytes and SHA-256 hashes as Go
// (services/shared/pkg/canon) and JS (contracts/test) for the shared vectors.
void main() {
  final vectors = jsonDecode(
    File(
      '../../../contracts/test/vectors/canon.json',
    ).readAsStringSync(),
  ) as Map<String, dynamic>;

  List<int> sha(String s) => sha256.convert(utf8.encode(s)).bytes;
  String hex(List<int> b) =>
      b.map((x) => x.toRadixString(16).padLeft(2, '0')).join();

  group('jcs', () {
    for (final tc in vectors['jcs'] as List<dynamic>) {
      final m = tc as Map<String, dynamic>;
      test(m['name'] as String, () {
        expect(
          embassyCanonicalize(jsonDecode(m['input'] as String)),
          m['canonical'],
        );
      });
    }
  });

  test('numbers use the ECMAScript format', () {
    for (final tc in vectors['numbers'] as List<dynamic>) {
      final m = tc as Map<String, dynamic>;
      expect(
        embassyCanonicalize(jsonDecode(m['input'] as String)),
        m['output'],
        reason: m['input'] as String,
      );
    }
  });

  test('sha256 of canonical values', () {
    for (final tc in vectors['hashes'] as List<dynamic>) {
      final m = tc as Map<String, dynamic>;
      expect(
        hex(sha(embassyCanonicalize(m['value']))),
        m['sha256'],
        reason: m['name'] as String,
      );
    }
  });

  test('audit entry hash chain', () {
    var prev = List<int>.filled(32, 0);
    for (final tc in vectors['audit_chain'] as List<dynamic>) {
      final m = tc as Map<String, dynamic>;
      final h = sha256.convert([
        ...prev,
        ...sha(embassyCanonicalize(m['payload_refs'])),
        ...sha(embassyCanonicalize(m['meta'])),
      ]).bytes;
      expect(hex(h), m['entry_hash']);
      prev = h;
    }
  });

  test('report content hash (F-EXE-08)', () {
    for (final tc in vectors['report_content'] as List<dynamic>) {
      final m = tc as Map<String, dynamic>;
      expect(
        embassyReportContentHash(m['format'] as String, m['body'] as String),
        m['hash'],
        reason: m['name'] as String,
      );
    }
    expect(
      () => embassyReportContentHash('xml', '<a/>'),
      throwsA(isA<EmbassyCanonException>()),
    );
  });

  test('rejects NaN and non-string keys', () {
    expect(
      () => embassyCanonicalize(double.nan),
      throwsA(isA<EmbassyCanonException>()),
    );
    expect(
      () => embassyCanonicalize({1: 'x'}),
      throwsA(isA<EmbassyCanonException>()),
    );
  });
}
