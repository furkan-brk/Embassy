// What an agreement is about, in words: the agreed report as one paper that
// can be downloaded, and the hashes and transactions behind it.
import 'dart:typed_data';

import 'package:agent_tale_core/agent_tale_core.dart';
import 'package:flutter/material.dart';

import '../../../../model/node/node_fed_models.dart';
import '../../../../model/node/node_report_sheet.dart';
// Brings the PDF writer, which most visits do not need.
import '../../../../service/node/node_report_pdf.dart' deferred as report_pdf;
import '../common/node_design.dart';
import '../common/node_expandable_section.dart';
import '../common/node_list_card.dart';
import '../common/node_table.dart';
import '../delivery/node_report_table.dart';
import '../partners/node_partner_widgets.dart';
import 'node_agreement_widgets.dart';

String nodeTemplateFieldTypeLabel(BuildContext context, String type) {
  final l = context.l10n;
  return switch (type) {
    'string' => l.embassyFieldTypeText,
    'date' => l.embassyFieldTypeDate,
    'integer' => l.embassyFieldTypeInteger,
    'number' => l.embassyFieldTypeNumber,
    'boolean' => l.embassyFieldTypeBoolean,
    'array' => l.embassyFieldTypeList,
    'object' => l.embassyFieldTypeGroup,
    '' => '—',
    _ => type,
  };
}

/// True when this node checked [template] and it is the agreed one.
bool nodeAgreedTemplate(NodeAgreement agreement, NodeTemplate? template) =>
    template != null &&
    template.hashVerified &&
    sameHex(template.templateHash, agreement.templateHash);

/// Single values first, then the lists and groups with what is in them; each
/// part keeps the template's order.
List<NodeTemplateField> _valuesFirst(List<NodeTemplateField> fields) {
  final values = <NodeTemplateField>[];
  final groups = <NodeTemplateField>[];
  var into = values;
  for (final f in fields) {
    if (f.depth == 0) {
      into = f.type == 'array' || f.type == 'object' ? groups : values;
    }
    into.add(f);
  }
  return [...values, ...groups];
}

/// `Haftalık stok raporu`, 2 as `haftalik-stok-raporu-v2.pdf`.
String nodeReportFileName(String title, int version) {
  const ascii = {
    'ı': 'i',
    'i̇': 'i',
    'ğ': 'g',
    'ş': 's',
    'ç': 'c',
    'ö': 'o',
    'ü': 'u',
  };
  var name = title.toLowerCase();
  ascii.forEach((from, to) => name = name.replaceAll(from, to));
  name = name
      .replaceAll(RegExp('[^a-z0-9]+'), '-')
      .replaceAll(RegExp(r'^-+|-+$'), '');
  return '${name.isEmpty ? 'report' : name}-v$version.pdf';
}

/// The terms as short sentences.
List<NodeReportSheetCondition> _conditions(
  BuildContext context,
  NodeConditions c,
) {
  final l = context.l10n;
  NodeReportSheetCondition rule(bool protects, String yes, String no) =>
      NodeReportSheetCondition(protects ? yes : no, protects: protects);
  return [
    rule(c.noPii, l.embassyAgrRuleNoPii, l.embassyAgrRulePii),
    rule(
      c.localLlmOnly,
      l.embassyAgrRuleLocalOnly,
      l.embassyAgrRuleLocalNotRequired,
    ),
    rule(!c.cloudLlm, l.embassyAgrRuleNoCloud, l.embassyAgrRuleCloud),
    rule(
      c.humanApproval,
      l.embassyAgrRuleApproval,
      l.embassyAgrRuleNoApproval,
    ),
    if (c.maxBytes > 0)
      NodeReportSheetCondition(
        l.embassyAgrRuleMaxBytes(
          MaterialLocalizations.of(context).formatDecimal(c.maxBytes),
        ),
      ),
    if (c.forbiddenFields.isNotEmpty)
      NodeReportSheetCondition(
        l.embassyAgrRuleForbidden(c.forbiddenFields.join(', ')),
      ),
    if (c.minGroupSize > 0)
      NodeReportSheetCondition(l.embassyAgrRuleMinGroup('${c.minGroupSize}')),
    if (c.requiredTools.isNotEmpty)
      NodeReportSheetCondition(
        l.embassyAgrRuleTools(c.requiredTools.join(', ')),
      ),
  ];
}

/// The agreed report in the panel's language. [template] is null when this
/// node does not hold it.
NodeReportSheet nodeReportSheet(
  BuildContext context, {
  required NodeAgreement agreement,
  required NodeTemplate? template,
  required String preparedBy,
  required String requestedBy,
}) {
  final l = context.l10n;
  final a = agreement;
  final t = template;
  final title = nodeAgreementReportName(a, t);
  final version = t?.version ?? a.templateVersion;
  final format = t?.format ?? a.templateFormat;
  final fields = _valuesFirst(t == null ? const [] : nodeTemplateFields(t));
  final from = a.validFrom;
  return NodeReportSheet(
    title: title,
    purpose: t?.purpose ?? '',
    kicker: context.upper(l.embassyAgrReportKicker),
    version: [
      l.embassyTplVersion(version),
      if (format.isNotEmpty) nodeAgreementFormatLabel(context, format),
    ].join(' · '),
    facts: [
      (l.embassyAgrColPreparedBy, preparedBy),
      (l.embassyAgrColRequestedBy, requestedBy),
      (
        l.embassyAgrColValidity,
        [
          from == null
              ? '—'
              : MaterialLocalizations.of(context)
                  .formatShortDate(from.toLocal()),
          nodeAgreementEndDate(context, a),
        ].join(' – '),
      ),
      (l.embassyAgrColUsage, l.embassyAgrRuns(a.runsConfirmed, a.maxRuns)),
      if (a.schedule.isNotEmpty) (l.embassyAgrSchedule, a.schedule),
    ],
    columns: (
      l.embassyAgrColField,
      l.embassyAgrColType,
      l.embassyAgrFieldRequired,
    ),
    fields: [
      for (final (i, f) in fields.indexed)
        NodeReportSheetField(
          label: reportFieldLabel(context, f.name),
          name: f.name,
          description: f.description,
          type: f.itemType.isEmpty
              ? nodeTemplateFieldTypeLabel(context, f.type)
              : l.embassyFieldTypeListOf(
                  nodeTemplateFieldTypeLabel(context, f.itemType),
                ),
          required: f.required,
          requirement: f.required
              ? l.embassyAgrFieldRequired
              : l.embassyAgrFieldOptional,
          depth: f.depth,
          isGroup: i + 1 < fields.length && fields[i + 1].depth > f.depth,
        ),
    ],
    fieldsNote: t == null
        ? l.embassyAgrReportMissing
        : fields.isEmpty
            ? l.embassyAgrFieldsUnknown
            : '',
    conditionsLabel: l.embassyAgrConditions,
    conditions: _conditions(context, a.conditions),
    fileName: nodeReportFileName(title, version),
  );
}

typedef NodeSaveBytes = void Function(
  String filename,
  Uint8List bytes,
  String mimeType,
);

/// The agreed report as one paper: what it is, who it is between, its fields
/// and its conditions. The PDF of it can be downloaded once this node has
/// checked the template.
class NodeAgreementReportCard extends StatefulWidget {
  const NodeAgreementReportCard({
    super.key,
    required this.agreement,
    required this.template,
    required this.preparedBy,
    required this.requestedBy,
    this.onSaveFile,
  });
  final NodeAgreement agreement;
  final NodeTemplate? template;
  final String preparedBy;
  final String requestedBy;

  /// Replaces the browser download (tests).
  final NodeSaveBytes? onSaveFile;

  @override
  State<NodeAgreementReportCard> createState() =>
      _NodeAgreementReportCardState();
}

class _NodeAgreementReportCardState extends State<NodeAgreementReportCard> {
  bool _preparing = false;

  Future<void> _download(NodeReportSheet sheet) async {
    if (_preparing) return;
    setState(() => _preparing = true);
    try {
      await report_pdf.loadLibrary();
      final bytes = await report_pdf.buildReportPdf(sheet);
      if (!mounted) return;
      (widget.onSaveFile ?? downloadBinaryFile)(
        sheet.fileName,
        bytes,
        'application/pdf',
      );
      AppSnackBar.success(
        context,
        context.l10n.embassyAgrPdfReady(sheet.fileName),
      );
    } catch (e) {
      SnackBarService.log('report pdf: $e');
      if (mounted) {
        AppSnackBar.error(context, context.l10n.embassyAgrPdfFailed);
      }
    } finally {
      if (mounted) setState(() => _preparing = false);
    }
  }

  Widget _header(BuildContext context, NodeReportSheet sheet, bool narrow) {
    final c = context.colors;
    final l = context.l10n;
    final canDownload = nodeAgreedTemplate(widget.agreement, widget.template);
    return NodeCardBand(
      vertical: AppSpacing.x20,
      ruled: false,
      child: Row(
        crossAxisAlignment: CrossAxisAlignment.start,
        children: [
          Expanded(
            child: Column(
              crossAxisAlignment: CrossAxisAlignment.start,
              children: [
                Semantics(
                  header: true,
                  child: Text(sheet.title, style: context.type.h1),
                ),
                if (sheet.purpose.isNotEmpty) ...[
                  const Gap(AppSpacing.x4),
                  Text(
                    sheet.purpose,
                    style: context.type.body.copyWith(color: c.textB),
                  ),
                ],
              ],
            ),
          ),
          const Gap(AppSpacing.x16),
          Column(
            crossAxisAlignment: CrossAxisAlignment.end,
            children: [
              Text(
                sheet.kicker,
                style: context.type.label.copyWith(
                  color: c.textH,
                  fontWeight: FontWeight.w700,
                  letterSpacing: AppSpacing.x2,
                ),
              ),
              const Gap(AppSpacing.x4),
              Text(sheet.version, style: context.type.small),
              if (canDownload) ...[
                const Gap(AppSpacing.x10),
                if (!narrow)
                  SecondaryButton(
                    label: l.embassyAgrDownloadPdf,
                    icon: LineIconGlyph.download,
                    size: AppButtonSize.compact,
                    isLoading: _preparing,
                    onPressed: () => _download(sheet),
                  )
                else if (_preparing)
                  const AppSpinner()
                else
                  AppIconButton(
                    icon: LineIconGlyph.download,
                    tooltip: l.embassyAgrDownloadPdf,
                    size: AppIconButtonSize.lg,
                    framed: true,
                    onPressed: () => _download(sheet),
                  ),
              ],
            ],
          ),
        ],
      ),
    );
  }

  /// [cells] in rows of [perRow] equal columns.
  Widget _grid(List<Widget> cells, int perRow, double rowGap) => Column(
        crossAxisAlignment: CrossAxisAlignment.stretch,
        children: [
          for (var i = 0; i < cells.length; i += perRow) ...[
            if (i > 0) Gap(rowGap),
            Row(
              crossAxisAlignment: CrossAxisAlignment.start,
              children: [
                for (var j = i; j < i + perRow; j++) ...[
                  if (j > i) const Gap(AppSpacing.x16),
                  Expanded(
                    child:
                        j < cells.length ? cells[j] : const SizedBox.shrink(),
                  ),
                ],
              ],
            ),
          ],
        ],
      );

  Widget _facts(BuildContext context, NodeReportSheet sheet, bool narrow) =>
      NodeCardBand(
        vertical: AppSpacing.x16,
        child: _grid(
          [
            for (final (label, value) in sheet.facts)
              Column(
                crossAxisAlignment: CrossAxisAlignment.start,
                children: [
                  Text(
                    label,
                    style: context.type.small.copyWith(
                      fontWeight: FontWeight.w600,
                    ),
                  ),
                  const Gap(AppSpacing.x4),
                  Text(
                    value,
                    style: context.type.body.copyWith(
                      color: context.colors.textB,
                    ),
                  ),
                ],
              ),
          ],
          narrow ? 2 : 4,
          AppSpacing.x16,
        ),
      );

  Widget _field(
    BuildContext context,
    List<NodeColumn> columns,
    NodeReportSheetField f,
    bool narrow,
  ) {
    final c = context.colors;
    final quiet = context.type.small;
    final name = Column(
      crossAxisAlignment: CrossAxisAlignment.start,
      children: [
        Text(
          f.label,
          style: context.type.body.copyWith(
            color: c.textH,
            fontWeight: FontWeight.w600,
          ),
        ),
        if (f.description.isNotEmpty) ...[
          const Gap(AppSpacing.x2),
          Text(f.description, style: quiet),
        ],
        if (narrow) Text([f.type, f.name].join(' · '), style: quiet),
      ],
    );
    final requirement = NodeStatusLabel(
      label: f.requirement,
      color: f.required ? c.success : c.textM,
      icon: f.required ? LineIconGlyph.checkCircle : null,
    );
    final indent = EdgeInsetsDirectional.only(
      start: (narrow ? AppSpacing.x20 : AppSpacing.x24) * f.depth,
    );
    return NodeCardBand(
      color: f.isGroup ? c.card2 : null,
      child: narrow
          ? Padding(
              padding: indent,
              child: Column(
                crossAxisAlignment: CrossAxisAlignment.start,
                children: [name, const Gap(AppSpacing.x6), requirement],
              ),
            )
          : NodeCardColumns(
              columns: columns,
              cells: [
                Padding(padding: indent, child: name),
                Column(
                  crossAxisAlignment: CrossAxisAlignment.start,
                  children: [
                    Text(
                      f.type,
                      style: context.type.body.copyWith(color: c.textB),
                    ),
                    const Gap(AppSpacing.x2),
                    Text(f.name, style: quiet),
                  ],
                ),
                requirement,
              ],
            ),
    );
  }

  Widget _conditionsBand(
    BuildContext context,
    NodeReportSheet sheet,
    bool narrow,
  ) {
    final c = context.colors;
    return NodeCardBand(
      vertical: AppSpacing.x16,
      child: Column(
        crossAxisAlignment: CrossAxisAlignment.stretch,
        children: [
          Text(
            sheet.conditionsLabel,
            style: context.type.body.copyWith(
              color: c.textH,
              fontWeight: FontWeight.w600,
            ),
          ),
          const Gap(AppSpacing.x10),
          _grid(
            [
              for (final rule in sheet.conditions)
                Row(
                  crossAxisAlignment: CrossAxisAlignment.start,
                  children: [
                    Padding(
                      padding: const EdgeInsets.only(top: AppSpacing.x2),
                      child: LineIcon(
                        rule.protects
                            ? LineIconGlyph.checkCircle
                            : LineIconGlyph.minus,
                        size: 16,
                        color: rule.protects ? c.success : c.textM,
                      ),
                    ),
                    const Gap(AppSpacing.x8),
                    Expanded(
                      child: Text(
                        rule.text,
                        style: context.type.body.copyWith(color: c.textB),
                      ),
                    ),
                  ],
                ),
            ],
            narrow ? 1 : 2,
            AppSpacing.x8,
          ),
        ],
      ),
    );
  }

  @override
  Widget build(BuildContext context) {
    final l = context.l10n;
    final t = widget.template;
    final sheet = nodeReportSheet(
      context,
      agreement: widget.agreement,
      template: t,
      preparedBy: widget.preparedBy,
      requestedBy: widget.requestedBy,
    );
    final columns = [
      NodeColumn(sheet.columns.$1, flex: 52),
      NodeColumn(sheet.columns.$2, flex: 28),
      NodeColumn(sheet.columns.$3, flex: 20),
    ];
    return NodeCardFrame(
      builder: (context, narrow) => [
        _header(context, sheet, narrow),
        _facts(context, sheet, narrow),
        if (t != null && !nodeAgreedTemplate(widget.agreement, t))
          NodeCardBand(
            vertical: 0,
            child: InlineNote(
              l.embassyAgrTemplateNotVerified,
              tone: NoteTone.error,
            ),
          ),
        if (sheet.fields.isEmpty)
          NodeCardBand(vertical: 0, child: InlineNote(sheet.fieldsNote))
        else ...[
          if (!narrow) NodeCardColumns.names(context, columns),
          for (final f in sheet.fields) _field(context, columns, f, narrow),
        ],
        _conditionsBand(context, sheet, narrow),
      ],
    );
  }
}

/// Addresses, hashes, transactions and the raw schema, closed by default.
class NodeAgreementTechnicalSection extends StatelessWidget {
  const NodeAgreementTechnicalSection({
    super.key,
    required this.agreement,
    required this.template,
  });
  final NodeAgreement agreement;
  final NodeTemplate? template;

  @override
  Widget build(BuildContext context) {
    final c = context.colors;
    final l = context.l10n;
    final a = agreement;
    final t = template;
    return NodeExpandableSection(
      label: l.embassyTechnicalDetails,
      initiallyOpen: false,
      child: Column(
        crossAxisAlignment: CrossAxisAlignment.stretch,
        children: [
          KeyValueList(
            adaptive: true,
            rows: [
              (l.embassyAgrIdLabel, SelectableText(a.id)),
              (l.embassyAgrPartyRequester, SelectableText(a.requester)),
              (l.embassyAgrPartyProvider, SelectableText(a.provider)),
              (l.embassyAgrTemplateHashLabel, SelectableText(a.templateHash)),
              (l.embassyAgrTermsHashLabel, SelectableText(a.termsHash)),
              (
                l.embassyAgrChain,
                Text(
                  a.chainStatus.isEmpty
                      ? '—'
                      : nodeAgreementStatusLabel(context, a.chainStatus),
                ),
              ),
              if (a.proposeTx.isNotEmpty)
                (
                  l.embassyAgrTxProposed,
                  NodeAgreementTxLink(txHash: a.proposeTx),
                ),
              if (a.decisionTx.isNotEmpty)
                (
                  a.effectiveStatus == 'rejected'
                      ? l.embassyAgrTxDecision
                      : l.embassyAgrTxAccepted,
                  NodeAgreementTxLink(txHash: a.decisionTx),
                ),
              if (a.cancelTx.isNotEmpty)
                (
                  l.embassyAgrTxCancelled,
                  NodeAgreementTxLink(txHash: a.cancelTx),
                ),
            ],
          ),
          if (t != null) ...[
            const Gap(AppSpacing.x20),
            Text(l.embassyAgrTemplateDefinition, style: context.type.small),
            const Gap(AppSpacing.x8),
            SelectableText(
              formatTemplateDefinitionText(t),
              style: context.type.monoMicro.copyWith(color: c.textH),
            ),
          ],
        ],
      ),
    );
  }
}
