// The Delivery reader: one skeleton for received and sent items. The path a
// message took comes first; where it broke, the explanation and the action sit
// on that step. The report, the facts and the raw ids follow.
import 'package:agent_tale_core/agent_tale_core.dart';
import 'package:flutter/material.dart';

import '../../../model/node/node_delivery_models.dart';
import 'node_agreement_widgets.dart';
import 'node_approval_widgets.dart';
import 'node_delivery_widgets.dart';
import 'node_design.dart';
import 'node_link_terms.dart';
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

  static Color _color(AppColors c, DeliveryStepState state) => switch (state) {
        DeliveryStepState.done => c.success,
        DeliveryStepState.problem => c.error,
        DeliveryStepState.waiting => c.textM,
      };

  Widget _marker(AppColors c, DeliveryStepState state) => ExcludeSemantics(
        child: LineIcon(
          switch (state) {
            DeliveryStepState.done => LineIconGlyph.checkCircle,
            DeliveryStepState.problem => LineIconGlyph.alertCircle,
            DeliveryStepState.waiting => LineIconGlyph.clock,
          },
          size: _icon,
          color: _color(c, state),
        ),
      );

  Widget _body(BuildContext context, DeliveryStep step) {
    final c = context.colors;
    return Column(
      crossAxisAlignment: CrossAxisAlignment.stretch,
      children: [
        Text(
          step.title,
          style: context.type.body
              .copyWith(color: c.textH, fontWeight: FontWeight.w600),
        ),
        if (step.detail.isNotEmpty)
          Text(
            step.detail,
            style: context.type.body.copyWith(
              color:
                  step.state == DeliveryStepState.problem ? c.error : c.textM,
            ),
          ),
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

class DeliveryReader extends StatelessWidget {
  const DeliveryReader({
    super.key,
    required this.item,
    required this.steps,
    required this.facts,
    required this.technical,
    this.notes = const [],
    this.report,
    this.backLabel,
    this.onBack,
  });

  final DeliveryItem item;
  final List<DeliveryStep> steps;
  final List<(String, String)> facts;
  final List<(String, String)> technical;

  /// Outcome of the last action on this item.
  final List<Widget> notes;
  final Widget? report;
  final String? backLabel;
  final VoidCallback? onBack;

  @override
  Widget build(BuildContext context) {
    final inbound = item.inbound;
    final names = NodeNames.of(context);
    final org = names.organisation(item.agreement);
    final peer = item.address.isNotEmpty ? names.peer(item.address) : org;
    final stamp = item.date == null
        ? ''
        : ' · ${deliveryTime(context, item.date, full: true)}';
    return Column(
      crossAxisAlignment: CrossAxisAlignment.stretch,
      children: [
        ModulePageHeader(
          backLabel: backLabel,
          onBack: onBack,
          eyebrow: '',
          title: item.title(context),
          subtitle: peer.isEmpty
              ? null
              : inbound == null
                  ? embassyText(context, 'Alıcı $peer', 'To $peer') + stamp
                  : context.l10n.embassyInbSender(peer) + stamp,
          subtitleStyle: context.type.small,
        ),
        const Gap(AppSpacing.x8),
        Align(
          alignment: Alignment.centerLeft,
          child: inbound == null
              ? NodeOutboxStatePill(item.outbound!)
              : NodeInboundStatePill(inbound),
        ),
        ...notes,
        const Gap(AppSpacing.x28),
        DeliveryPath(steps: steps),
        if (report != null) ...[const Gap(AppSpacing.x28), report!],
        const Gap(AppSpacing.x28),
        const HairlineRule(),
        const Gap(AppSpacing.x16),
        DeliveryFacts(facts),
        const Gap(AppSpacing.x8),
        DeliveryTechnicalDetails(rows: technical),
      ],
    );
  }
}

/// Short facts side by side; two per row when narrow.
class DeliveryFacts extends StatelessWidget {
  const DeliveryFacts(this.facts, {super.key});
  final List<(String, String)> facts;

  @override
  Widget build(BuildContext context) => LayoutBuilder(
        builder: (context, box) {
          final room = box.maxWidth / MediaQuery.textScalerOf(context).scale(1);
          final columns =
              AppBreakpoints.isMobile(room) ? 2 : (room ~/ 190).clamp(2, 4);
          final width =
              (box.maxWidth - AppSpacing.x20 * (columns - 1)) / columns;
          return Wrap(
            spacing: AppSpacing.x20,
            runSpacing: AppSpacing.x16,
            children: [
              for (final (label, value) in facts)
                SizedBox(
                  width: width.floorToDouble(),
                  child: Column(
                    crossAxisAlignment: CrossAxisAlignment.start,
                    children: [
                      Text(label, style: context.type.small),
                      const Gap(AppSpacing.x2),
                      Text(
                        value,
                        style: context.type.body.copyWith(
                          color: context.colors.textH,
                        ),
                      ),
                    ],
                  ),
                ),
            ],
          );
        },
      );
}

/// Full ids, hashes and transactions behind one link; copyable.
class DeliveryTechnicalDetails extends StatefulWidget {
  const DeliveryTechnicalDetails({super.key, required this.rows});
  final List<(String, String)> rows;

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
                    ? embassyText(
                        context,
                        'Teknik ayrıntıları gizle',
                        'Hide technical details',
                      )
                    : embassyText(
                        context,
                        'Teknik ayrıntıları göster',
                        'Show technical details',
                      ),
                onPressed: () => setState(() => _open = !_open),
              ),
            ),
          ),
          if (_open)
            KeyValueList(
              adaptive: true,
              rows: [
                for (final (label, value) in widget.rows)
                  if (value.isNotEmpty)
                    (
                      label,
                      SelectableText(value, style: context.type.monoSmall)
                    ),
              ],
            ),
        ],
      );
}

/// The report itself: the page's one raised surface.
class DeliveryReport extends StatelessWidget {
  const DeliveryReport({
    super.key,
    this.actions = const [],
    this.children = const [],
    this.content,
    this.pageSize = 40,
  });
  final List<Widget> actions;

  /// Loading, error and Lore notes above the content.
  final List<Widget> children;
  final NodeInboundDownload? content;
  final int pageSize;

  @override
  Widget build(BuildContext context) {
    final text = content?.formattedText;
    final format = content?.normalizedFormat ?? '';
    return NodePanel(
      child: Column(
        crossAxisAlignment: CrossAxisAlignment.stretch,
        children: [
          Wrap(
            alignment: WrapAlignment.spaceBetween,
            crossAxisAlignment: WrapCrossAlignment.center,
            spacing: AppSpacing.x8,
            runSpacing: AppSpacing.x8,
            children: [
              Text(
                embassyText(context, 'Rapor', 'Report'),
                style: context.type.h3,
              ),
              Wrap(
                spacing: AppSpacing.x8,
                runSpacing: AppSpacing.x8,
                crossAxisAlignment: WrapCrossAlignment.center,
                children: actions,
              ),
            ],
          ),
          ...children,
          if (text != null) ...[
            const Gap(AppSpacing.x12),
            NodeReportView(
              content: text,
              format: format,
              pageSize: pageSize,
              framed: false,
            ),
          ],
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
  });
  final DeliveryItem item;
  final bool canRetry;
  final bool retrying;
  final VoidCallback onRetry;

  @override
  Widget build(BuildContext context) {
    final e = item.outbound!;
    final l = context.l10n;
    String tr(String a, String b) => embassyText(context, a, b);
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
      steps: [
        DeliveryStep(
          message
              ? tr('İleti kuyruğa alındı', 'Message queued')
              : tr('Rapor hazırlandı', 'Report prepared'),
          first == null ? '' : deliveryTime(context, first, full: true),
          DeliveryStepState.done,
        ),
        if (e.anchorTx.isNotEmpty)
          DeliveryStep(
            tr('Özet zincire yazıldı', 'Hash written on chain'),
            '',
            DeliveryStepState.done,
            tx: e.anchorTx,
          ),
        if (e.isDelivered)
          DeliveryStep(
            tr('Karşı düğüm aldı', 'Received by the peer node'),
            message && e.finishedAt != null
                ? deliveryTime(context, e.finishedAt, full: true)
                : '',
            DeliveryStepState.done,
          )
        else if (e.isDead)
          DeliveryStep(
            tr('Teslim edilemedi', 'Not delivered'),
            tr(
              '$attempts deneme yapıldı. Kendiliğinden yeniden denenmeyecek.',
              '$attempts attempts made. It will not retry on its own.',
            ),
            DeliveryStepState.problem,
            child: _retry(context, e),
          )
        else if (e.isPending || e.isDelivering)
          DeliveryStep(
            tr('Teslimat', 'Delivery'),
            [
              tr('$attempts deneme', '$attempts attempts'),
              if (e.isPending) next,
            ].join(' · '),
            DeliveryStepState.waiting,
            child: e.lastError.isEmpty ? null : _error(context, e),
          )
        else
          DeliveryStep(
            tr('Teslimat', 'Delivery'),
            nodeOutboxStatusLabel(context, e.status),
            e.status == 'tampered'
                ? DeliveryStepState.problem
                : DeliveryStepState.waiting,
            child: e.lastError.isEmpty ? null : _error(context, e),
          ),
      ],
      facts: [
        if (message) (tr('Alıcı', 'Recipient'), item.peer(context)),
        if (e.agreementId.isNotEmpty)
          (l.embassyAgrSignAgreement, shortAddress(e.agreementId)),
        (tr('Deneme', 'Attempts'), attempts),
        if (item.date != null)
          (
            tr('Son hareket', 'Last activity'),
            deliveryTime(context, item.date, full: true),
          ),
      ],
      technical: [
        (tr('İleti kimliği', 'Envelope ID'), e.envelopeId),
        (l.embassyAppSignReport, e.reportId),
        (l.embassyAgrSignAgreement, e.agreementId),
        (tr('Alıcı', 'Recipient'), e.peerWallet),
        (tr('İçerik özeti', 'Content hash'), e.contentHash),
        (tr('Zincir işlemi', 'On-chain transaction'), e.anchorTx),
      ],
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
  String tr(String a, String b) => embassyText(context, a, b);
  final hash = r.hashesMatch;
  final disputed = r.isDisputed || r.hasManualDispute || r.disputeTx.isNotEmpty;
  final disputeTx =
      r.manualDisputeTx.isNotEmpty ? r.manualDisputeTx : r.disputeTx;
  final schemaFailed = r.schemaOk == false || r.violations.isNotEmpty;
  final openDecision = schemaFailed ? null : decision;
  return [
    DeliveryStep(
      tr('Rapor alındı', 'Report received'),
      r.receivedAt == null
          ? ''
          : deliveryTime(context, r.receivedAt, full: true),
      DeliveryStepState.done,
    ),
    DeliveryStep(
      tr('Özet zincirle karşılaştırıldı', 'Hash compared with the chain'),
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
        tr('Şema denetlendi', 'Schema checked'),
        schemaFailed ? l.embassyAppSchemaFail : l.embassyAppSchemaOk,
        schemaFailed ? DeliveryStepState.problem : DeliveryStepState.done,
        child: !schemaFailed
            ? null
            : Column(
                crossAxisAlignment: CrossAxisAlignment.stretch,
                children: [
                  if (r.violations.isNotEmpty)
                    KeyValueList(
                      adaptive: true,
                      rows: [
                        for (final v in r.violations)
                          (v.path, Text(_violationText(context, v.kind))),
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
        tr('Makbuz zincire yazıldı', 'Receipt written on chain'),
        l.embassyInbBadgeReceiptOk,
        DeliveryStepState.done,
        tx: r.receiptTx,
      ),
    if (disputed)
      DeliveryStep(
        tr('İtiraz', 'Dispute'),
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
        tr('Zincir kaydı', 'Chain record'),
        l.embassyInbBadgeChainPending,
        DeliveryStepState.waiting,
        child: openDecision,
      )
    else if (r.canManualDispute)
      DeliveryStep(
        tr('Karar bekleniyor', 'Awaiting a decision'),
        tr('Yetkili itiraz edebilir', 'An Officer can dispute it'),
        DeliveryStepState.waiting,
        child: openDecision,
      ),
  ];
}

String _violationText(BuildContext context, String kind) => switch (kind) {
      'type' => embassyText(context, 'Türü uymuyor', 'Wrong type'),
      'required' => embassyText(
          context,
          'Zorunlu alan eksik',
          'Required field missing',
        ),
      'enum' => embassyText(
          context,
          'İzin verilen değerlerden değil',
          'Not an allowed value',
        ),
      _ => kind,
    };
