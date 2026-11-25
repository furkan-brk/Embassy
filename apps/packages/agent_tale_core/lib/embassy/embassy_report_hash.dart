/// Report content hash (F-EXE-08), byte-identical with Go
/// `canon.ReportContentHash` through the `report_content` vectors in
/// `services/shared/pkg/canon/testdata/vectors.json`.
///
/// - `json`: SHA-256 over the JCS form of the body;
/// - `csv` / `text`: SHA-256 over the normalised text (leading BOM dropped,
///   CRLF and CR turned into LF, trailing newlines removed).
///
/// Returns `0x` + 64 lowercase hex digits.
library;

import 'dart:convert';

import 'package:crypto/crypto.dart';

import 'embassy_canon.dart';

String embassyReportContentHash(String format, String body) {
  final List<int> bytes;
  switch (format) {
    case 'json':
      bytes = utf8.encode(embassyCanonicalize(jsonDecode(body)));
    case 'csv':
    case 'text':
      bytes = utf8.encode(embassyNormalizeReportText(body));
    default:
      throw EmbassyCanonException('unknown report format "$format"');
  }
  return '0x${sha256.convert(bytes)}';
}

/// The CSV/text normal form of [embassyReportContentHash].
String embassyNormalizeReportText(String body) {
  var s = body.startsWith('﻿') ? body.substring(1) : body;
  s = s.replaceAll('\r\n', '\n').replaceAll('\r', '\n');
  var end = s.length;
  while (end > 0 && s.codeUnitAt(end - 1) == 0x0A) {
    end--;
  }
  return s.substring(0, end);
}
