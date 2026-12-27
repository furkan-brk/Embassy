// What an agreement is about, in words: the report's purpose and fields from
// the agreed template version, and the hashes and transactions behind it.
import 'package:agent_tale_core/agent_tale_core.dart';
import 'package:flutter/material.dart';

import '../../../../model/node/node_fed_models.dart';
import '../common/node_expandable_section.dart';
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

/// Purpose, format and fields of the agreed report. [template] is null when
/// this node does not hold it.
class NodeAgreementReportSection extends StatelessWidget {
  const NodeAgreementReportSection({
    super.key,
    required this.agreement,
    required this.template,
  });
  final NodeAgreement agreement;
  final NodeTemplate? template;

  @override
  Widget build(BuildContext context) {
    final l = context.l10n;
    final t = template;
    if (t == null) {
      return ModuleSection(
        label: l.embassyAgrReportContent,
        child: InlineNote(l.embassyAgrReportMissing),
      );
    }
    final trusted =
        t.hashVerified && sameHex(t.templateHash, agreement.templateHash);
    final fields = nodeTemplateFields(t);
    return ModuleSection(
      label: l.embassyAgrReportContent,
      child: Column(
        crossAxisAlignment: CrossAxisAlignment.stretch,
        children: [
          if (!trusted) ...[
            InlineNote(l.embassyAgrTemplateNotVerified, tone: NoteTone.error),
            const Gap(AppSpacing.x12),
          ],
          KeyValueList(
            adaptive: true,
            rows: [
              if (t.purpose.isNotEmpty) (l.embassyAgrPurpose, Text(t.purpose)),
              (
                l.embassyTplFormat,
                Text(
                  [
                    nodeAgreementFormatLabel(context, t.format),
                    l.embassyTplVersion(t.version),
                  ].join(' · '),
                ),
              ),
            ],
          ),
          const Gap(AppSpacing.x20),
          Text(l.embassyAgrFields, style: context.type.h3),
          const Gap(AppSpacing.x8),
          if (fields.isEmpty)
            InlineNote(l.embassyAgrFieldsUnknown)
          else
            for (final f in fields) NodeTemplateFieldRow(field: f),
        ],
      ),
    );
  }
}

/// One field: its name (nested fields indented), type, and whether a report
/// may leave it out.
class NodeTemplateFieldRow extends StatelessWidget {
  const NodeTemplateFieldRow({super.key, required this.field});
  final NodeTemplateField field;

  @override
  Widget build(BuildContext context) {
    final c = context.colors;
    final l = context.l10n;
    final type = nodeTemplateFieldTypeLabel(context, field.type);
    return Container(
      padding: EdgeInsetsDirectional.only(
        start: AppSpacing.x16 * field.depth,
        top: AppSpacing.x8,
        bottom: AppSpacing.x8,
      ),
      decoration: BoxDecoration(
        border: Border(bottom: BorderSide(color: c.hairline)),
      ),
      child: Row(
        crossAxisAlignment: CrossAxisAlignment.start,
        children: [
          Expanded(
            flex: 3,
            child: Column(
              crossAxisAlignment: CrossAxisAlignment.start,
              children: [
                Text(
                  field.name,
                  style: context.text.bodyMedium!.copyWith(
                    color: c.textH,
                    fontWeight: FontWeight.w600,
                  ),
                ),
                if (field.description.isNotEmpty)
                  Text(field.description, style: context.type.small),
              ],
            ),
          ),
          const Gap(AppSpacing.x12),
          Expanded(
            flex: 2,
            child: Text(
              [
                field.itemType.isEmpty
                    ? type
                    : l.embassyFieldTypeListOf(
                        nodeTemplateFieldTypeLabel(context, field.itemType),
                      ),
                field.required
                    ? l.embassyAgrFieldRequired
                    : l.embassyAgrFieldOptional,
              ].join(' · '),
              textAlign: TextAlign.end,
              style: context.text.bodyMedium!.copyWith(color: c.textB),
            ),
          ),
        ],
      ),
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
