// Saves a report as a PDF and says how it went.
import 'dart:async';
import 'dart:typed_data';

import 'package:agent_tale_core/agent_tale_core.dart';
import 'package:agent_tale_core/utils/page_reload.dart';
import 'package:flutter/material.dart';

import '../../../../model/node/node_report_sheet.dart';
// Brings the PDF writer, which most visits do not need.
import '../../../../service/node/node_report_pdf.dart' deferred as report_pdf;

typedef NodeSaveBytes = void Function(
  String filename,
  Uint8List bytes,
  String mimeType,
);

Future<void> _loadWriter() => report_pdf.loadLibrary();

/// [loadWriter] is replaced in tests.
Future<void> saveNodePdf(
  BuildContext context,
  NodePdfSheet sheet, {
  NodeSaveBytes? onSaveFile,
  Future<void> Function() loadWriter = _loadWriter,
}) async {
  try {
    await loadWriter();
    await report_pdf.loadLibrary();
    final bytes = await report_pdf.buildReportPdf(sheet);
    if (!context.mounted) return;
    (onSaveFile ?? downloadBinaryFile)(
      sheet.fileName,
      bytes,
      'application/pdf',
    );
    AppSnackBar.success(
      context,
      context.l10n.embassyAgrPdfReady(sheet.fileName),
    );
  } on DeferredLoadException catch (e) {
    // A page opened before an update asks for a file the node no longer has.
    SnackBarService.log('report pdf: $e');
    if (!context.mounted) return;
    AppSnackBar.warning(
      context,
      context.l10n.embassyPdfPageOutdated,
      action: SnackBarAction(
        label: context.l10n.embassyAppRefresh,
        onPressed: reloadPage,
      ),
    );
  } catch (e) {
    SnackBarService.log('report pdf: $e');
    if (context.mounted) {
      AppSnackBar.error(context, context.l10n.embassyAgrPdfFailed);
    }
  }
}
