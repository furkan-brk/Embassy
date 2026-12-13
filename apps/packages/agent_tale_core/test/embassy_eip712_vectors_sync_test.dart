@TestOn('vm')
library;

import 'dart:convert';
import 'dart:io';

import 'package:flutter_test/flutter_test.dart';

import 'fixtures/embassy_eip712_vectors.dart';

// The embedded vectors must stay identical to the shared vector file that Go
// and the contracts read. Regenerate with:
//   dart run tool/sync_eip712_vectors.dart
void main() {
  test('embedded EIP-712 vectors match contracts/test/vectors/eip712.json', () {
    final shared = jsonDecode(
      File('../../../contracts/test/vectors/eip712.json').readAsStringSync(),
    );
    expect(
      jsonDecode(kEmbassyEip712VectorsJson),
      shared,
      reason: 'run dart run tool/sync_eip712_vectors.dart',
    );
  });
}
