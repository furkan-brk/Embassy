// The Excel form of a report: open it read-only in a tab of its own, or save
// it. The workbook is made by the node on request; the signed report stays the
// original.
import 'package:agent_tale_core/agent_tale_core.dart';
import 'package:flutter/material.dart';
import 'package:url_launcher/url_launcher.dart';

import '../../../../model/node/node_delivery_models.dart';
import '../../../../service/node/node_api_delivery.dart';
import '../agreements/node_agreement_report.dart' show NodeSaveBytes;
import '../common/node_feedback.dart';
import '../shell/node_scope.dart';

class NodeReportExcel extends StatefulWidget {
  const NodeReportExcel({
    super.key,
    required this.reportId,
    required this.viewer,
    this.inbound = false,
    this.onSaveFile,
    this.onOpen,
  });
  final String reportId;

  /// Whether this node has an Excel viewer; without one only the file is
  /// offered.
  final bool viewer;

  /// A received report, rather than one this node prepared.
  final bool inbound;

  /// Replace the browser download and the new tab (tests).
  final NodeSaveBytes? onSaveFile;
  final Future<bool> Function(Uri url)? onOpen;

  /// A plain text report has no rows to put in a sheet.
  static bool supports(String format) => format == 'json' || format == 'csv';

  @override
  State<NodeReportExcel> createState() => _NodeReportExcelState();
}

class _NodeReportExcelState extends State<NodeReportExcel> {
  bool _opening = false;
  bool _saving = false;

  Future<void> _open() async {
    setState(() => _opening = true);
    final api = NodeScope.of(context).session.api;
    final res = await api.openReportExcel(
      widget.reportId,
      inbound: widget.inbound,
    );
    if (!mounted) return;
    setState(() => _opening = false);
    if (!res.ok) return showEmbassyError(context, res.error!);
    final url = Uri.base.resolve('${api.baseUrl}${res.data}');
    final opened = await (widget.onOpen ?? launchUrl)(url);
    if (!opened && mounted) {
      AppSnackBar.error(context, context.l10n.embassyExcelOpenFailed);
    }
  }

  Future<void> _save() async {
    setState(() => _saving = true);
    final res = await NodeScope.of(context).session.api.reportExcel(
          widget.reportId,
          inbound: widget.inbound,
        );
    if (!mounted) return;
    setState(() => _saving = false);
    if (!res.ok) return showEmbassyError(context, res.error!);
    final file = res.data!;
    (widget.onSaveFile ?? downloadBinaryFile)(
      file.filename,
      file.bytes,
      NodeExcelFile.mimeType,
    );
    AppSnackBar.success(
      context,
      context.l10n.embassyDeliveryDownloaded(file.filename),
    );
  }

  @override
  Widget build(BuildContext context) {
    final l = context.l10n;
    return Wrap(
      spacing: AppSpacing.x8,
      runSpacing: AppSpacing.x8,
      children: [
        if (widget.viewer)
          SecondaryButton(
            label: l.embassyExcelOpen,
            size: AppButtonSize.compact,
            icon: LineIconGlyph.externalLink,
            isLoading: _opening,
            onPressed: _opening ? null : _open,
          ),
        SecondaryButton(
          label: l.embassyExcelDownload,
          size: AppButtonSize.compact,
          icon: LineIconGlyph.download,
          isLoading: _saving,
          onPressed: _saving ? null : _save,
        ),
      ],
    );
  }
}
