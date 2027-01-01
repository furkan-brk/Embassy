// The Delivery reader: one skeleton for received and sent items. The report
// comes first, then the checks a message passed; a check that needs someone
// moves above the report with its explanation and action. Facts and raw ids
// follow, all on the label – value grid of node_detail_row.dart. The parts share
// one card; raw ids open under it.
import 'package:agent_tale_core/agent_tale_core.dart';
import 'package:flutter/material.dart';
import 'package:flutter/services.dart';

import '../../../../model/node/node_delivery_models.dart';
import '../agreements/node_agreement_widgets.dart';
import '../common/node_detail_row.dart';
import '../common/node_expandable_section.dart';
import '../common/node_list_card.dart';
import '../common/node_names.dart';
import '../shell/node_role_labels.dart';
import 'node_approval_widgets.dart';
import 'node_delivery_widgets.dart';

typedef NodeFileSaver = void Function(
  String filename,
  String content,
  String mimeType,
);

enum DeliveryStepState { done, problem, waiting }

class DeliveryStep {
  const DeliveryStep(
    this.title,
    this.detail,
    this.state, {
    this.tx = '',
    this.child,
  });
  final String title;
  final String detail;
  final DeliveryStepState state;

  /// The transaction that proves this step.
  final String tx;

  /// The explanation and action of a step that needs someone.
  final Widget? child;
}

/// Vertical path of steps joined by a hairline.
class DeliveryPath extends StatelessWidget {
  const DeliveryPath({super.key, required this.steps});
  final List<DeliveryStep> steps;

  @override
  Widget build(BuildContext context) {
    final c = context.colors;
    return Column(
      crossAxisAlignment: CrossAxisAlignment.stretch,
      children: [
        for (final (i, step) in steps.indexed)
          Stack(
            children: [
              if (i < steps.length - 1)
                Positioned(
                  left: _icon / 2 - 0.5,
                  top: _icon + AppSpacing.x4,
                  bottom: AppSpacing.x4,
                  child: VerticalDivider(width: 1, color: c.border),
                ),
              Row(
                crossAxisAlignment: CrossAxisAlignment.start,
                children: [
                  _marker(c, step.state),
                  const Gap(AppSpacing.x16),
                  Expanded(
                    child: Padding(
                      padding: EdgeInsets.only(
                        bottom: i < steps.length - 1 ? AppSpacing.x20 : 0,
                      ),
                      child: _body(context, step),
                    ),
                  ),
                ],
              ),
            ],
          ),
      ],
    );
  }

  static const _icon = 22.0;

  Widget _marker(AppColors c, DeliveryStepState state) => ExcludeSemantics(
        child: LineIcon(_glyph(state), size: _icon, color: _color(c, state)),
      );

  Widget _body(BuildContext context, DeliveryStep step) {
    final c = context.colors;
    final titleStyle = context.type.body.copyWith(
      color: c.textH,
      fontWeight: FontWeight.w600,
    );
    final detailStyle = context.type.body.copyWith(
      color: step.state == DeliveryStepState.problem ? c.error : c.textM,
    );
    return Column(
      crossAxisAlignment: CrossAxisAlignment.stretch,
      children: [
        Text(step.title, style: titleStyle),
        if (step.detail.isNotEmpty) Text(step.detail, style: detailStyle),
        if (step.tx.isNotEmpty)
          Align(
            alignment: Alignment.centerLeft,
            child: NodeAgreementTxLink(txHash: step.tx),
          ),
        if (step.child != null) ...[const Gap(AppSpacing.x12), step.child!],
      ],
    );
  }
}

Color _color(AppColors c, DeliveryStepState state) => switch (state) {
      DeliveryStepState.done => c.success,
      DeliveryStepState.problem => c.error,
      DeliveryStepState.waiting => c.textM,
    };

LineIconGlyph _glyph(DeliveryStepState state) => switch (state) {
      DeliveryStepState.done => LineIconGlyph.checkCircle,
      DeliveryStepState.problem => LineIconGlyph.alertCircle,
      DeliveryStepState.waiting => LineIconGlyph.clock,
    };

/// The same steps on the reader's grid, joined by a line instead of ruled apart.
class DeliveryChecks extends StatelessWidget {
  const DeliveryChecks({super.key, required this.steps});
  final List<DeliveryStep> steps;

  @override
  Widget build(BuildContext context) {
    final l = context.l10n;
    final c = context.colors;
    return Column(
      crossAxisAlignment: CrossAxisAlignment.stretch,
      children: [
        for (final (i, step) in steps.indexed)
          _joined(
            context,
            last: i == steps.length - 1,
            row: NodeDetailRow(
              key: ValueKey('delivery-step-$i'),
              icon: _glyph(step.state),
              iconColor: _color(c, step.state),
              label: step.title,
              value: step.detail.isNotEmpty
                  ? step.detail
                  : switch (step.state) {
                      DeliveryStepState.done => l.embassyJobStateCompleted,
                      DeliveryStepState.waiting => l.embassyPeerTrustPending,
                      DeliveryStepState.problem => l.embassyDeliveryPathIssue,
                    },
              valueColor:
                  step.state == DeliveryStepState.problem ? c.error : null,
              trailing: step.tx.isEmpty || !NodeNames.of(context).hasExplorer
                  ? null
                  : NodeAgreementTxLink(txHash: step.tx),
              // Without an explorer the whole hash is shown, on its own line.
              below: step.tx.isNotEmpty && !NodeNames.of(context).hasExplorer
                  ? Column(
                      crossAxisAlignment: CrossAxisAlignment.stretch,
                      children: [
                        NodeAgreementTxLink(txHash: step.tx),
                        if (step.child != null) ...[
                          const Gap(AppSpacing.x8),
                          step.child!,
                        ],
                      ],
                    )
                  : step.child,
            ),
          ),
      ],
    );
  }

  /// The line runs from under this row's icon to just above the next one.
  Widget _joined(
    BuildContext context, {
    required bool last,
    required Widget row,
  }) {
    if (last) return row;
    const iconTop = AppSpacing.x10 + AppSpacing.x2;
    return Stack(
      fit: StackFit.passthrough,
      clipBehavior: Clip.none,
      children: [
        row,
        Positioned(
          left: (NodeDetailRow.iconSize - 1) / 2,
          top: iconTop + NodeDetailRow.iconSize + AppSpacing.x4,
          bottom: AppSpacing.x4 - iconTop,
          child: VerticalDivider(width: 1, color: context.colors.border),
        ),
      ],
    );
  }
}

class DeliveryReader extends StatelessWidget {
  const DeliveryReader({
    super.key,
    required this.item,
    required this.steps,
    required this.facts,
    required this.technical,
    this.checksLabel,
    this.notes = const [],
    this.report,
    this.backLabel,
    this.onBack,
    this.compact = false,
  });

  final DeliveryItem item;
  final List<DeliveryStep> steps;
  final List<NodeDetailRow> facts;
  final DeliveryTechnical technical;

  /// Heading of [steps]; "Verification" when null.
  final String? checksLabel;

  /// Outcome of the last action on this item.
  final List<Widget> notes;
  final Widget? report;
  final String? backLabel;
  final VoidCallback? onBack;
  final bool compact;

  @override
  Widget build(BuildContext context) {
    final inbound = item.inbound;
    final names = NodeNames.of(context);
    final org = names.organisation(item.agreement);
    final peer = item.address.isNotEmpty ? names.peer(item.address) : org;
    final stamp = item.date == null
        ? ''
        : ' · ${deliveryTime(context, item.date, full: true)}';
    final subtitle = peer.isEmpty
        ? null
        : inbound == null
            ? context.l10n.embassyDeliveryPathToPeer(peer) + stamp
            : context.l10n.embassyInbSender(peer) + stamp;
    final pill = inbound == null
        ? NodeOutboxStatePill(item.outbound!)
        : NodeInboundStatePill(inbound);
    // Work to do, or a report nobody may read, puts the checks first; a clean
    // record of checks follows the report.
    final attention = inbound?.canDownload == false ||
        steps.any((s) => s.state != DeliveryStepState.done || s.child != null);
    final checks = NodeCardSection(
      title: checksLabel ?? context.l10n.embassyReaderVerification,
      child: DeliveryChecks(steps: steps),
    );

    final sections = [
      if (attention) checks,
      if (report != null) report!,
      if (!attention) checks,
      if (facts.isNotEmpty)
        NodeCardSection(
          title: context.l10n.embassyReaderFacts,
          child: NodeDetailRows(facts),
        ),
    ];

    return Column(
      crossAxisAlignment: CrossAxisAlignment.stretch,
      children: [
        if (compact && backLabel == null) ...[
          Row(
            children: [
              Expanded(
                child: Text(
                  item.title(context),
                  maxLines: 1,
                  overflow: TextOverflow.ellipsis,
                  style: context.type.h2,
                ),
              ),
              const Gap(AppSpacing.x12),
              pill,
            ],
          ),
          if (subtitle != null) ...[
            const Gap(AppSpacing.x4),
            Text(subtitle, style: context.type.small),
          ],
        ] else ...[
          ModulePageHeader(
            backLabel: backLabel,
            onBack: onBack,
            eyebrow: '',
            title: item.title(context),
            subtitle: subtitle,
            subtitleStyle: context.type.small,
          ),
          const Gap(AppSpacing.x8),
          Align(alignment: Alignment.centerLeft, child: pill),
        ],
        ...notes,
        const Gap(AppSpacing.x16),
        NodeCardFrame(
          builder: (_, __) => [
            for (final (i, section) in sections.indexed) ...[
              if (i > 0) const HairlineRule(),
              section,
            ],
          ],
        ),
        DeliveryTechnicalDetails(technical),
      ],
    );
  }
}

/// The raw values of a delivery, grouped the same way for received and sent
/// items. Rows without a value are left out.
class DeliveryTechnical {
  const DeliveryTechnical({
    this.ids = const [],
    this.hashes = const [],
    this.transactions = const [],
    this.hashNote,
  });
  final List<(String, String)> ids;
  final List<(String, String)> hashes;
  final List<(String, String)> transactions;

  /// Whether the hashes agree; received reports only.
  final Widget? hashNote;
}

/// Ids, hashes and transactions, closed by default; short, copyable.
class DeliveryTechnicalDetails extends StatelessWidget {
  const DeliveryTechnicalDetails(this.data, {super.key});
  final DeliveryTechnical data;

  @override
  Widget build(BuildContext context) {
    final l = context.l10n;
    final groups = [
      _group(context, l.embassyTechIds, data.ids),
      _group(context, l.embassyTechHashes, data.hashes, note: data.hashNote),
      _group(
        context,
        l.embassyTechTransactions,
        data.transactions,
        transactions: true,
      ),
    ].nonNulls.toList();
    if (groups.isEmpty) return const SizedBox.shrink();
    return NodeExpandableSection(
      label: l.embassyTechnicalDetails,
      initiallyOpen: false,
      topGap: AppSpacing.x16,
      child: Column(
        crossAxisAlignment: CrossAxisAlignment.stretch,
        children: [
          for (final (i, group) in groups.indexed) ...[
            if (i > 0) const Gap(AppSpacing.x16),
            group,
          ],
        ],
      ),
    );
  }

  Widget? _group(
    BuildContext context,
    String label,
    List<(String, String)> all, {
    Widget? note,
    bool transactions = false,
  }) {
    final rows = all.where((r) => r.$2.isNotEmpty).toList();
    if (rows.isEmpty) return null;
    return Column(
      crossAxisAlignment: CrossAxisAlignment.stretch,
      children: [
        Text(context.upper(label), style: context.type.label),
        const Gap(AppSpacing.x4),
        KeyValueList(
          adaptive: true,
          centered: true,
          keyWidth: NodeDetailRow.labelWidth,
          rows: [
            for (final (label, value) in rows)
              (label, _value(context, label, value, transactions)),
          ],
        ),
        if (note != null) ...[
          const Gap(AppSpacing.x8),
          Align(alignment: Alignment.centerLeft, child: note),
        ],
      ],
    );
  }

  Widget _value(
    BuildContext context,
    String label,
    String value,
    bool transaction,
  ) =>
      Row(
        children: [
          Flexible(
            child: transaction
                ? NodeAgreementTxLink(txHash: value)
                : Tooltip(
                    message: value,
                    child: Text(
                      shortAddress(value),
                      style: context.type.monoSmall,
                    ),
                  ),
          ),
          const Gap(AppSpacing.x4),
          AppIconButton(
            icon: LineIconGlyph.copy,
            tooltip: context.l10n.embassyCopyValue(label),
            size: AppIconButtonSize.sm,
            onPressed: () => _copy(context, value),
          ),
        ],
      );

  Future<void> _copy(BuildContext context, String value) async {
    try {
      await Clipboard.setData(ClipboardData(text: value));
      if (!context.mounted) return;
      AppSnackBar.success(context, context.l10n.embassyCopied);
    } on Exception {
      if (!context.mounted) return;
      AppSnackBar.error(context, context.l10n.embassyCopyError);
    }
  }
}

/// A report section whose actions sit beside the heading, or under it where
/// there is no room for both.
class NodeReportSection extends StatelessWidget {
  const NodeReportSection({
    super.key,
    required this.label,
    required this.child,
    this.actions = const [],
    this.topGap = AppSpacing.x28,
    this.contentGap = AppSpacing.x16,
  });
  final String label;
  final Widget child;
  final List<Widget> actions;
  final double topGap;
  final double contentGap;

  @override
  Widget build(BuildContext context) => LayoutBuilder(
        builder: (context, box) {
          final buttons = Wrap(
            spacing: AppSpacing.x8,
            runSpacing: AppSpacing.x8,
            children: actions,
          );
          final beside = box.maxWidth >= 200.0 + 180.0 * actions.length;
          return ModuleSection(
            label: label,
            topGap: topGap,
            contentGap: contentGap,
            trailing: actions.isEmpty || !beside ? null : buttons,
            child: actions.isEmpty || beside
                ? child
                : Column(
                    crossAxisAlignment: CrossAxisAlignment.stretch,
                    children: [
                      if (contentGap == 0) const Gap(AppSpacing.x12),
                      buttons,
                      if (contentGap > 0) Gap(contentGap),
                      child,
                    ],
                  ),
          );
        },
      );
}

/// The report itself, as a part of the reader's card.
class DeliveryReport extends StatelessWidget {
  const DeliveryReport({
    super.key,
    this.actions = const [],
    this.children = const [],
    this.content,
    this.pageSize = 40,
  });
  final List<Widget> actions;

  /// Loading, error and access notes above the content.
  final List<Widget> children;

  final NodeInboundDownload? content;
  final int pageSize;

  @override
  Widget build(BuildContext context) {
    final text = content?.formattedText;
    final format = content?.normalizedFormat ?? '';
    return LayoutBuilder(
      builder: (context, box) {
        // Beside the heading, or under it where there is no room for both.
        final beside = box.maxWidth >= 200.0 + 180.0 * actions.length;
        final buttons = Wrap(
          spacing: AppSpacing.x8,
          runSpacing: AppSpacing.x8,
          children: actions,
        );
        return NodeCardSection(
          title: context.l10n.embassyAppSignReport,
          trailing: actions.isEmpty || !beside ? null : buttons,
          child: Column(
            crossAxisAlignment: CrossAxisAlignment.stretch,
            children: [
              if (actions.isNotEmpty && !beside)
                Padding(
                  padding: const EdgeInsets.symmetric(vertical: AppSpacing.x8),
                  child: buttons,
                ),
              ...children,
              if (text != null && text.isNotEmpty)
                NodeReportView(
                  content: text,
                  format: format,
                  pageSize: pageSize,
                  framed: false,
                  readableNames: true,
                  onGrid: true,
                ),
            ],
          ),
        );
      },
    );
  }
}

/// The path of a received report. [decision] (the Officer's dispute form) goes
/// on the step that found a problem, otherwise on the open last step.
List<DeliveryStep> inboundDeliverySteps(
  BuildContext context,
  NodeInboundReport r, {
  Widget? decision,
}) {
  final l = context.l10n;

  final hash = r.hashesMatch;
  final disputed = r.isDisputed || r.hasManualDispute || r.disputeTx.isNotEmpty;
  final disputeTx =
      r.manualDisputeTx.isNotEmpty ? r.manualDisputeTx : r.disputeTx;
  final schemaFailed = r.schemaOk == false || r.violations.isNotEmpty;
  final openDecision = schemaFailed ? null : decision;
  return [
    DeliveryStep(
      context.l10n.embassyEventReportReceived,
      r.receivedAt == null
          ? ''
          : deliveryTime(context, r.receivedAt, full: true),
      DeliveryStepState.done,
    ),
    DeliveryStep(
      context.l10n.embassyDeliveryPathHashComparedWithTheChain,
      switch (hash) {
        true => l.embassyInbBadgeHashOk,
        false => l.embassyInbBadgeHashMismatch,
        null => l.embassyInbBadgeHashPending,
      },
      switch (hash) {
        true => DeliveryStepState.done,
        false => DeliveryStepState.problem,
        null => DeliveryStepState.waiting,
      },
    ),
    // Without a schema result there is nothing to claim about it.
    if (schemaFailed || r.schemaOk == true)
      DeliveryStep(
        context.l10n.embassyDeliveryPathSchemaChecked,
        schemaFailed ? l.embassyAppSchemaFail : l.embassyAppSchemaOk,
        schemaFailed ? DeliveryStepState.problem : DeliveryStepState.done,
        child: !schemaFailed
            ? null
            : Column(
                crossAxisAlignment: CrossAxisAlignment.stretch,
                children: [
                  if (r.violations.isNotEmpty)
                    for (final v in r.violations)
                      Wrap(
                        spacing: AppSpacing.x8,
                        children: [
                          Text(v.path, style: context.type.monoSmall),
                          Text(
                            _violationText(context, v.kind),
                            style: context.type.small,
                          ),
                        ],
                      ),
                  if (decision != null) ...[
                    if (r.violations.isNotEmpty) const Gap(AppSpacing.x16),
                    decision,
                  ],
                ],
              ),
      ),
    if (r.receiptTx.isNotEmpty)
      DeliveryStep(
        context.l10n.embassyDeliveryPathReceiptWrittenOnChain,
        l.embassyInbBadgeReceiptOk,
        DeliveryStepState.done,
        tx: r.receiptTx,
      ),
    if (disputed)
      DeliveryStep(
        context.l10n.embassyInbDisputeSection,
        r.hasManualDispute
            ? l.embassyInbBadgeManualDispute
            : disputeTx.isEmpty
                ? l.embassyInbStateDisputed
                : l.embassyInbBadgeDisputed,
        disputeTx.isEmpty ? DeliveryStepState.waiting : DeliveryStepState.done,
        tx: disputeTx,
      )
    else if (r.receiptTx.isEmpty)
      DeliveryStep(
        context.l10n.embassyPathOnChainNext,
        l.embassyInbBadgeChainPending,
        DeliveryStepState.waiting,
        child: openDecision,
      )
    else if (r.canManualDispute)
      DeliveryStep(
        context.l10n.embassyDeliveryPathAwaitingADecision,
        context.l10n.embassyDeliveryPathAnOfficerCanDisputeIt,
        DeliveryStepState.waiting,
        child: openDecision,
      ),
  ];
}

String _violationText(BuildContext context, String kind) => switch (kind) {
      'type' => context.l10n.embassyDeliveryPathWrongType,
      'required' => context.l10n.embassyDeliveryPathRequiredFieldMissing,
      'enum' => context.l10n.embassyDeliveryPathNotAnAllowedValue,
      _ => kind,
    };
