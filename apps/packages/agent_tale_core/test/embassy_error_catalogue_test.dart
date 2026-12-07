import 'dart:convert';
import 'dart:io';

import 'package:agent_tale_core/embassy/embassy_error_catalogue.dart';
import 'package:flutter_test/flutter_test.dart';

void main() {
  test(
      'EmbassyErrorCatalogue matches Go exported error_catalogue.json (Plan §16.1 F-GW-07)',
      () {
    final file = File(
      '../../../services/mcpbase-service/gateway/testdata/error_catalogue.json',
    );
    expect(
      file.existsSync(),
      isTrue,
      reason: 'Go exported error_catalogue.json must exist',
    );

    final rawList = jsonDecode(file.readAsStringSync()) as List<dynamic>;
    expect(rawList.length, equals(EmbassyErrorCatalogue.entries.length));

    for (final item in rawList) {
      final m = item as Map<String, dynamic>;
      final code = m['code'] as String;
      final dartEntry = EmbassyErrorCatalogue.entries[code];
      expect(
        dartEntry,
        isNotNull,
        reason: 'Missing code $code in Dart EmbassyErrorCatalogue',
      );
      expect(
        dartEntry!.httpStatus,
        equals(m['http_status'] as int),
        reason: 'HTTP status mismatch for $code',
      );
      expect(
        dartEntry.messageEn,
        equals(m['message_en'] as String),
        reason: 'EN message mismatch for $code',
      );
      expect(
        dartEntry.nextStepEn,
        equals(m['next_step_en'] as String),
        reason: 'EN next_step mismatch for $code',
      );
      expect(
        dartEntry.messageTr,
        equals(m['message_tr'] as String),
        reason: 'TR message mismatch for $code',
      );
      expect(
        dartEntry.nextStepTr,
        equals(m['next_step_tr'] as String),
        reason: 'TR next_step mismatch for $code',
      );
    }

    // Unknown error code must fall back to INTERNAL + request_id.
    final resolvedUnknown = EmbassyErrorCatalogue.resolve(
      {'code': 'SOME_UNKNOWN_ERR', 'request_id': 'req-999'},
      locale: 'tr',
    );
    expect(resolvedUnknown.code, equals(EmbassyErrorCatalogue.codeInternal));
    expect(resolvedUnknown.httpStatus, equals(500));
    expect(resolvedUnknown.requestId, equals('req-999'));
    expect(resolvedUnknown.message, contains('beklenmeyen bir hata'));
  });
}
