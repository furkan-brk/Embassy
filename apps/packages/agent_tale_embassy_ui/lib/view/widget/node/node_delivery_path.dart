// The Delivery reader: one skeleton for received and sent items. The report
// comes first, then the checks a message passed; a check that needs someone
// moves above the report with its explanation and action. Facts and raw ids
// follow, all on the label – value grid of node_detail_row.dart.
import 'package:agent_tale_core/agent_tale_core.dart';
import 'package:flutter/material.dart';
import 'package:flutter/services.dart';

import '../../../model/node/node_delivery_models.dart';
import 'node_agreement_widgets.dart';
import 'node_approval_widgets.dart';
import 'node_delivery_widgets.dart';
import 'node_design.dart';
import 'node_detail_row.dart';
import 'node_names.dart';
import 'node_role_labels.dart';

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

/// The same steps as rows of the reader's grid.
class DeliveryChecks extends StatelessWidget {
  const DeliveryChecks({super.key, required this.steps});
  final List<DeliveryStep> steps;

  @override
  Widget build(BuildContext context) {
    final l = context.l10n;
    final c = context.colors;
    return NodeDetailRows([
      for (final (i, step) in steps.indexed)
        NodeDetailRow(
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
          valueColor: step.state == DeliveryStepState.problem ? c.error : null,
          trailing: step.tx.isEmpty || !NodeNames.of(context).hasExplorer
              ? null
              : NodeAgreementTxLink(txHash: step.tx),
          // Without an explorer the whole hash is shown, on its own line.
          below: step.tx.isNotEmpty && !NodeNames.of(context).hasExplorer
              ? Column(
                  crossAxisAlignment: CrossAxisAlignment.stretch,
                  children: [
                    NodeAgreementTxLink(txHash: step.tx),
                    if (step.child != null) step.child!,
                  ],
                )
              : step.child,
        ),
    ]);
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
    final checks = ModuleSection(
      label: checksLabel ?? context.l10n.embassyReaderVerification,
      topGap: _sectionGap,
      contentGap: 0,
      child: DeliveryChecks(steps: steps),
    );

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
        if (attention) checks,
        if (report != null) report!,
        if (!attention) checks,
        if (facts.isNotEmpty)
          ModuleSection(
            label: context.l10n.embassyReaderFacts,
            topGap: _sectionGap,
            contentGap: 0,
            child: NodeDetailRows(facts),
          ),
        const Gap(AppSpacing.x8),
        DeliveryTechnicalDetails(technical),
      ],
    );
  }
}

const _sectionGap = AppSpacing.x24;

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

/// Ids, hashes and transactions behind one link; short, copyable.
class DeliveryTechnicalDetails extends StatefulWidget {
  const DeliveryTechnicalDetails(this.data, {super.key});
  final DeliveryTechnical data;

  @override
  State<DeliveryTechnicalDetails> createState() =>
      _DeliveryTechnicalDetailsState();
}

class _DeliveryTechnicalDetailsState extends State<DeliveryTechnicalDetails> {
  bool _open = false;

  @override
  Widget build(BuildContext context) => Column(
        crossAxisAlignment: CrossAxisAlignment.stretch,
        children: [
          Align(
            alignment: Alignment.centerLeft,
            child: Semantics(
              expanded: _open,
              child: TextLinkButton(
                flush: true,
                label: _open
                    ? context.l10n.embassyDeliveryPathHideTechnicalDetails
                    : context.l10n.embassyDeliveryPathShowTechnicalDetails,
                onPressed: () => setState(() => _open = !_open),
              ),
            ),
          ),
          if (_open) ...[
            _group(context, context.l10n.embassyTechIds, widget.data.ids),
            _group(
              context,
              context.l10n.embassyTechHashes,
              widget.data.hashes,
              note: widget.data.hashNote,
            ),
            _group(
              context,
              context.l10n.embassyTechTransactions,
              widget.data.transactions,
              transactions: true,
            ),
          ],
        ],
      );

  Widget _group(
    BuildContext context,
    String label,
    List<(String, String)> all, {
    Widget? note,
    bool transactions = false,
  }) {
    final rows = all.where((r) => r.$2.isNotEmpty).toList();
    if (rows.isEmpty) return const SizedBox.shrink();
    return Padding(
      padding: const EdgeInsets.only(top: AppSpacing.x16),
      child: Column(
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
      ),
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
                    child: Text(shortAddress(value),
                        style: context.type.monoSmall),
                  ),
          ),
          const Gap(AppSpacing.x4),
          AppIconButton(
            icon: LineIconGlyph.copy,
            tooltip: context.l10n.embassyCopyValue(label),
            size: AppIconButtonSize.sm,
            onPressed: () => _copy(value),
          ),
        ],
      );

  Future<void> _copy(String value) async {
    try {
      await Clipboard.setData(ClipboardData(text: value));
      if (mounted) AppSnackBar.success(context, context.l10n.embassyCopied);
    } on Exception {
      if (mounted) AppSnackBar.error(context, context.l10n.embassyCopyError);
    }
  }
}

/// The report itself, on the page's own edges.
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
    return ModuleSection(
      label: context.l10n.embassyAppSignReport,
      topGap: _sectionGap,
      contentGap: 0,
      trailing: actions.isEmpty
          ? null
          : Wrap(spacing: AppSpacing.x8, children: actions),
      child: Column(
        crossAxisAlignment: CrossAxisAlignment.stretch,
        children: [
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
  }
}

/// A sent report or peer message.
class NodeOutboxDetail extends StatelessWidget {
  const NodeOutboxDetail({
    super.key,
    required this.item,
    required this.canRetry,
    required this.retrying,
    required this.onRetry,
    this.compact = false,
  });
  final DeliveryItem item;
  final bool canRetry;
  final bool retrying;
  final VoidCallback onRetry;
  final bool compact;

  @override
  Widget build(BuildContext context) {
    final e = item.outbound!;
    final l = context.l10n;

    final message = e.peerWallet.isNotEmpty;
    // A report's finishedAt is the end of its run, not of its delivery.
    final first = message ? e.startedAt : e.finishedAt ?? e.startedAt;
    final attempts = '${e.attempts}/${e.maxAttempts}';
    final next = e.nextAttemptAt == null
        ? l.embassyOutboxDueNow
        : l.embassyOutboxNextAttempt(
            deliveryTime(context, e.nextAttemptAt, full: true),
          );
    return DeliveryReader(
      item: item,
      compact: compact,
      steps: [
        DeliveryStep(
          message
              ? context.l10n.embassyDeliveryPathMessageQueued
              : context.l10n.embassyDeliveryPathReportPrepared,
          first == null ? '' : deliveryTime(context, first, full: true),
          DeliveryStepState.done,
        ),
        if (e.anchorTx.isNotEmpty)
          DeliveryStep(
            context.l10n.embassyDeliveryPathHashWrittenOnChain,
            '',
            DeliveryStepState.done,
            tx: e.anchorTx,
          ),
        if (e.isDelivered)
          DeliveryStep(
            context.l10n.embassyDeliveryPathReceivedByThePeerNode,
            message && e.finishedAt != null
                ? deliveryTime(context, e.finishedAt, full: true)
                : '',
            DeliveryStepState.done,
          )
        else if (e.isDead)
          DeliveryStep(
            context.l10n.embassyNotificationsNotDelivered,
            context.l10n.embassyDeliveryNoRetry(attempts),
            DeliveryStepState.problem,
            child: _retry(context, e),
          )
        else if (e.isPending || e.isDelivering)
          DeliveryStep(
            context.l10n.embassyNodeNavDelivery,
            [
              context.l10n.embassyDeliveryAttemptCount(attempts),
              if (e.isPending) next,
            ].join(' · '),
            DeliveryStepState.waiting,
            child: e.lastError.isEmpty ? null : _error(context, e),
          )
        else
          DeliveryStep(
            context.l10n.embassyNodeNavDelivery,
            nodeOutboxStatusLabel(context, e.status),
            e.status == 'tampered'
                ? DeliveryStepState.problem
                : DeliveryStepState.waiting,
            child: e.lastError.isEmpty ? null : _error(context, e),
          ),
      ],
      checksLabel: l.embassyNodeNavDelivery,
      facts: [
        // The recipient and the last activity are already under the title.
        if (e.agreementId.isNotEmpty)
          NodeDetailRow(
            label: l.embassyAgrSignAgreement,
            value: shortAddress(e.agreementId),
          ),
        NodeDetailRow(label: l.embassyDeliveryPathAttempts, value: attempts),
      ],
      technical: DeliveryTechnical(
        ids: [
          (context.l10n.embassyDeliveryPathEnvelopeID, e.envelopeId),
          (l.embassyAppSignReport, e.reportId),
          (l.embassyAgrSignAgreement, e.agreementId),
          (context.l10n.embassyAppRecipient, item.address),
        ],
        hashes: [(context.l10n.embassyRunContentHash, e.contentHash)],
        transactions: [
          (context.l10n.embassyDeliveryPathHashRecord, e.anchorTx),
        ],
      ),
    );
  }

  Widget _error(BuildContext context, NodeOutboxEnvelope e) =>
      SelectableText(e.lastError, style: context.type.body);

  Widget _retry(BuildContext context, NodeOutboxEnvelope e) {
    final l = context.l10n;
    return Column(
      crossAxisAlignment: CrossAxisAlignment.start,
      children: [
        if (e.lastError.isNotEmpty) ...[
          _error(context, e),
          const Gap(AppSpacing.x12),
        ],
        if (canRetry)
          PrimaryButton(
            label: l.embassyOutboxRetryCta,
            icon: LineIconGlyph.refresh,
            isLoading: retrying,
            onPressed: retrying ? null : onRetry,
          )
        else
          Text(l.embassyOutboxOperatorOnlyRetry, style: context.type.small),
      ],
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
