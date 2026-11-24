import 'dart:convert';
import 'dart:io';

import 'package:agent_tale_core/auth/embassy_login_message.dart';
import 'package:flutter_test/flutter_test.dart';

void main() {
  test(
      'formatEmbassyLoginMessage matches shared Go test vectors (Plan §7 F-GW-02)',
      () {
    final file = File(
      '../../../services/shared/pkg/walletauth/testdata/embassy_login_vectors.json',
    );
    expect(file.existsSync(), isTrue, reason: 'Shared vector JSON must exist');

    final vectors = jsonDecode(file.readAsStringSync()) as List<dynamic>;
    expect(vectors, isNotEmpty);

    for (final raw in vectors) {
      final v = raw as Map<String, dynamic>;
      final got = formatEmbassyLoginMessage(
        nodeAddr: v['nodeAddr'] as String,
        walletAddr: v['walletAddr'] as String,
        nonce: v['nonce'] as String,
        issuedIso8601: v['issued'] as String,
      );
      expect(
        got,
        equals(v['expectedMessage'] as String),
        reason: 'Vector ${v["name"]} must match Go output byte-for-byte',
      );
    }
  });
}
