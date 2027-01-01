// A delivered report as a paper: who sent it, its values, and what ties it to
// the signed file.
import 'package:agent_tale_core/agent_tale_core.dart';
import 'package:flutter/material.dart';

import '../../../../model/node/node_delivery_models.dart';
import '../../../../model/node/node_report_sheet.dart';
import '../agreements/node_agreement_report.dart';
import '../common/node_names.dart';
import 'node_delivery_widgets.dart';
import 'node_report_table.dart';

NodeReportContentSheet nodeReportContentSheet(
  BuildContext context, {
  required DeliveryItem item,
  required NodeInboundDownload file,
  String contentHash = '',
}) {
  final l = context.l10n;
  final names = NodeNames.of(context);
  final inbound = item.inbound;
  final self = names.selfName.isEmpty ? '—' : names.selfName;
  final peer = item.peer(context);
  final title = item.title(context);
  final version = names.agreement(item.agreement)?.templateVersion ?? 0;
  final text = file.formattedText;
  final report = ReportDocument.parse(text, file.normalizedFormat);
  String value(String v) => v.isEmpty ? '—' : v;
  return NodeReportContentSheet(
    title: title,
    kicker: context.upper(l.embassyAgrReportKicker),
    version: [
      if (version > 0) l.embassyTplVersion(version),
      file.normalizedFormat.toUpperCase(),
    ].join(' · '),
    facts: [
      (l.embassyLoreSender, inbound == null ? self : peer),
      (l.embassyAppRecipient, inbound == null ? peer : self),
      (l.embassyPdfDate, deliveryTime(context, item.date, full: true)),
      (
        l.embassyAgrColState,
        inbound == null
            ? nodeOutboxStatusLabel(context, item.status)
            : [
                l.embassyInbStateVerified,
                if (inbound.hashesMatch == true) l.embassyInbBadgeHashOk,
              ].join(' · '),
      ),
    ],
    values: [
      for (final (name, v) in report?.facts ?? const <(String, String)>[])
        (reportFieldLabel(context, name), value(v)),
    ],
    columns: [
      for (final name in report?.table?.columns ?? const <String>[])
        reportFieldLabel(context, name),
    ],
    rows: report?.table?.rows ?? const [],
    text: report == null ? text : '',
    note: l.embassyPdfReadingCopy,
    ids: [
      (l.embassyAppSignReport, file.reportId),
      if (contentHash.isNotEmpty) (l.embassyRunContentHash, contentHash),
    ],
    fileName: nodePdfFileName(
      title,
      item.date?.toLocal().toIso8601String().substring(0, 10) ??
          file.normalizedFormat,
    ),
  );
}
