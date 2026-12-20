// Outbox & Inbound UI widgets and the Officer ManualDispute EIP-712 signing
// flow (F-UI-14, F-DLV-06..09, F-EXE-10, UC-15, UC-25).
import 'package:agent_tale_core/agent_tale_core.dart';
import 'package:flutter/material.dart';

import '../../../model/node/node_approval_models.dart';
import '../../../model/node/node_delivery_models.dart';
import '../../../model/node/node_models.dart';
import '../../../service/node/node_api.dart';
import '../../../service/node/node_api_delivery.dart';
import '../../../service/node/node_session.dart';
import 'node_agreement_widgets.dart';
import 'node_link_terms.dart';
import 'node_role_labels.dart';
import 'node_scope.dart';
import 'sign_summary_sheet.dart';

String nodeOutboxStatusLabel(BuildContext context, String status) {
  final l = context.l10n;
  return switch (normalizeOutboxStatus(status)) {
    'pending' => l.embassyOutboxStatePending,
    'delivering' => l.embassyOutboxStateDelivering,
    'delivered' => l.embassyOutboxStateDelivered,
    'dead' => l.embassyOutboxStateDead,
    final other => other,
  };
}

Color nodeOutboxStatusColor(AppColors c, String status) =>
    switch (normalizeOutboxStatus(status)) {
      'delivered' => c.success,
      'pending' || 'delivering' => c.warning,
      'dead' => c.error,
      _ => c.textM,
    };

String nodeInboundStatusLabel(BuildContext context, String status) {
  final l = context.l10n;
  return switch (normalizeInboundStatus(status)) {
    'verified' => l.embassyInbStateVerified,
    'verified_with_violations' => l.embassyInbStateViolations,
    'disputed' => l.embassyInbStateDisputed,
    final other => other,
  };
}

Color nodeInboundStatusColor(AppColors c, String status) =>
    switch (normalizeInboundStatus(status)) {
      'verified' => c.success,
      'verified_with_violations' => c.warning,
      'disputed' => c.error,
      _ => c.textM,
    };

class NodeOutboxStatePill extends StatelessWidget {
  const NodeOutboxStatePill(this.envelope, {super.key});
  final NodeOutboxEnvelope envelope;

  @override
  Widget build(BuildContext context) => StatusPill(
        label: nodeOutboxStatusLabel(context, envelope.status),
        color: nodeOutboxStatusColor(context.colors, envelope.status),
        pulse: envelope.isDelivering,
      );
}

class NodeInboundStatePill extends StatelessWidget {
  const NodeInboundStatePill(this.report, {super.key});
  final NodeInboundReport report;

  @override
  Widget build(BuildContext context) => StatusPill(
        label: nodeInboundStatusLabel(context, report.status),
        color: nodeInboundStatusColor(context.colors, report.status),
      );
}

/// Both delivery directions share selection, ordering and row layout.
class DeliveryItem {
  DeliveryItem.received(NodeInboundReport report)
      : inbound = report,
        outbound = null,
        id = report.reportId,
        date = report.receivedAt;

  DeliveryItem.sent(NodeOutboxEnvelope envelope)
      : outbound = envelope,
        inbound = null,
        id = envelope.envelopeId,
        date = envelope.finishedAt ?? envelope.startedAt;

  final NodeInboundReport? inbound;
  final NodeOutboxEnvelope? outbound;
  final String id;
  final DateTime? date;

  String get status => inbound?.status ?? outbound!.status;
  String get address => inbound?.sender ?? outbound!.peerWallet;
  String get agreement => inbound?.agreementId ?? outbound!.agreementId;

  String title(BuildContext context) {
    if (outbound != null && address.isNotEmpty) {
      final number = id.split(':').last;
      return embassyText(
        context,
        'Eş iletisi #$number',
        'Peer message #$number',
      );
    }
    final summary = inbound?.summary.trim() ?? '';
    if (summary.isNotEmpty) return summary;
    final short = shortAddress(id);
    return embassyText(context, 'Rapor $short', 'Report $short');
  }

  bool matches(BuildContext context, String query) =>
      query.isEmpty ||
      [
        id,
        agreement,
        address,
        shortAddress(address),
        shortAddress(agreement),
        outbound?.reportId ?? '',
        title(context),
        inbound?.format ?? '',
      ].any((field) => field.toLowerCase().contains(query));

  static int newestFirst(DeliveryItem a, DeliveryItem b) {
    final order = (b.date?.millisecondsSinceEpoch ?? 0)
        .compareTo(a.date?.millisecondsSinceEpoch ?? 0);
    return order == 0 ? b.id.compareTo(a.id) : order;
  }
}

String deliveryTime(BuildContext context, DateTime? time, {bool full = false}) {
  if (time == null) return '—';
  final local = time.toLocal();
  final clock = TimeOfDay.fromDateTime(local).format(context);
  if (full) return '${nodeDate(context, local)} · $clock';
  return DateUtils.isSameDay(local, DateTime.now())
      ? clock
      : nodeDate(context, local);
}

class NodeDeliveryRow extends StatelessWidget {
  const NodeDeliveryRow({
    super.key,
    required this.item,
    required this.selected,
    required this.onTap,
  });
  final DeliveryItem item;
  final bool selected;
  final VoidCallback onTap;

  @override
  Widget build(BuildContext context) {
    final r = item.inbound;
    final e = item.outbound;
    final l = context.l10n;
    final peer = item.address.isNotEmpty
        ? shortAddress(item.address)
        : item.agreement.isNotEmpty
            ? shortAddress(item.agreement)
            : shortAddress(item.id);
    return ListRow(
      selected: selected,
      onTap: onTap,
      style: ListRowStyle.plain,
      padding: const EdgeInsets.all(AppSpacing.x12),
      child: Column(
        crossAxisAlignment: CrossAxisAlignment.start,
        children: [
          Row(
            children: [
              Expanded(
                child: Text(
                  peer,
                  maxLines: 1,
                  overflow: TextOverflow.ellipsis,
                  style:
                      context.type.body.copyWith(fontWeight: FontWeight.w600),
                ),
              ),
              const Gap(AppSpacing.x8),
              Text(deliveryTime(context, item.date), style: context.type.small),
            ],
          ),
          const Gap(AppSpacing.x4),
          Text(
            item.title(context),
            maxLines: 1,
            overflow: TextOverflow.ellipsis,
            style: context.type.body,
          ),
          const Gap(AppSpacing.x8),
          Wrap(
            spacing: AppSpacing.x8,
            runSpacing: AppSpacing.x4,
            crossAxisAlignment: WrapCrossAlignment.center,
            children: [
              if (r != null) ...[
                NodeInboundStatePill(r),
                Text(r.format.toUpperCase(), style: context.type.small),
                if (r.inLore)
                  Text(l.embassyInbBadgeInLore, style: context.type.small),
              ] else if (e != null) ...[
                NodeOutboxStatePill(e),
                Text(
                  l.embassyOutboxAttempts(e.attempts, e.maxAttempts),
                  style: context.type.small,
                ),
              ],
            ],
          ),
        ],
      ),
    );
  }
}

class DeliveryTechnicalDetails extends StatefulWidget {
  const DeliveryTechnicalDetails({super.key, required this.children});
  final List<Widget> children;

  @override
  State<DeliveryTechnicalDetails> createState() =>
      _DeliveryTechnicalDetailsState();
}

class _DeliveryTechnicalDetailsState extends State<DeliveryTechnicalDetails> {
  bool _expanded = false;

  @override
  Widget build(BuildContext context) => ExpansionTile(
        tilePadding: EdgeInsets.zero,
        title: Text(
          embassyText(context, 'Teknik ayrıntılar', 'Technical details'),
          style: context.type.h3,
        ),
        trailing: LineIcon(
          _expanded ? LineIconGlyph.chevronDown : LineIconGlyph.chevronRight,
        ),
        onExpansionChanged: (value) => setState(() => _expanded = value),
        children: widget.children,
      );
}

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
    Widget value(String v) => SelectableText(v, style: context.type.monoSmall);
    return Column(
      crossAxisAlignment: CrossAxisAlignment.stretch,
      children: [
        ModulePageHeader(
          eyebrow: '',
          title: item.title(context),
          subtitle: deliveryTime(context, item.date, full: true),
          actions: [NodeOutboxStatePill(e)],
        ),
        KeyValueList(
          adaptive: true,
          rows: [
            if (e.peerWallet.isNotEmpty)
              (tr('Alıcı', 'Recipient'), value(e.peerWallet)),
            if (e.agreementId.isNotEmpty)
              (l.embassyAgrSignAgreement, value(e.agreementId)),
            (tr('Deneme', 'Attempts'), value('${e.attempts}/${e.maxAttempts}')),
            if (e.nextAttemptAt != null || e.isPending)
              (
                tr('Sonraki deneme', 'Next attempt'),
                Text(
                  e.nextAttemptAt == null
                      ? l.embassyOutboxDueNow
                      : deliveryTime(context, e.nextAttemptAt, full: true),
                )
              ),
          ],
        ),
        if (e.lastError.isNotEmpty)
          InlineNote(e.lastError, tone: NoteTone.error),
        if (e.isDead) ...[
          const Gap(AppSpacing.x12),
          if (canRetry)
            Align(
              alignment: Alignment.centerLeft,
              child: SecondaryButton(
                label: l.embassyOutboxRetryCta,
                icon: LineIconGlyph.refresh,
                isLoading: retrying,
                onPressed: retrying ? null : onRetry,
              ),
            )
          else
            Text(l.embassyOutboxOperatorOnlyRetry, style: context.type.small),
        ],
        const Gap(AppSpacing.x16),
        DeliveryTechnicalDetails(
          children: [
            KeyValueList(
              adaptive: true,
              rows: [
                (tr('İleti kimliği', 'Envelope ID'), value(e.envelopeId)),
                if (e.reportId.isNotEmpty)
                  (l.embassyAppSignReport, value(e.reportId)),
                if (e.contentHash.isNotEmpty)
                  (tr('İçerik özeti', 'Content hash'), value(e.contentHash)),
                if (e.anchorTx.isNotEmpty)
                  (
                    tr('Zincir işlemi', 'Anchor transaction'),
                    value(e.anchorTx)
                  ),
              ],
            ),
          ],
        ),
      ],
    );
  }
}

/// Verification, chain-settlement and local Lore badges on an inbound report.
class NodeInboundVerificationBadges extends StatelessWidget {
  const NodeInboundVerificationBadges({super.key, required this.report});
  final NodeInboundReport report;

  @override
  Widget build(BuildContext context) {
    final l = context.l10n;
    final c = context.colors;
    final r = report;
    final hashOk = r.hashesMatch;
    final hashLabel = switch (hashOk) {
      true => l.embassyInbBadgeHashOk,
      false => l.embassyInbBadgeHashMismatch,
      null => l.embassyInbBadgeHashPending,
    };
    final hashColor = switch (hashOk) {
      true => c.success,
      false => c.error,
      null => c.textM,
    };

    final chainLabel = r.hasManualDispute
        ? l.embassyInbBadgeManualDispute
        : (r.isDisputed || r.disputeTx.isNotEmpty)
            ? l.embassyInbBadgeDisputed
            : r.receiptTx.isNotEmpty
                ? l.embassyInbBadgeReceiptOk
                : l.embassyInbBadgeChainPending;
    final chainColor =
        (r.hasManualDispute || r.isDisputed || r.disputeTx.isNotEmpty)
            ? c.error
            : r.receiptTx.isNotEmpty
                ? c.success
                : c.warning;

    return Wrap(
      spacing: AppSpacing.x8,
      runSpacing: AppSpacing.x8,
      children: [
        StatusPill(label: hashLabel, color: hashColor),
        if (r.schemaOk != null)
          StatusPill(
            label: r.schemaOk! ? l.embassyAppSchemaOk : l.embassyAppSchemaFail,
            color: r.schemaOk! ? c.success : c.error,
          ),
        StatusPill(label: chainLabel, color: chainColor),
        StatusPill(
          label:
              r.inLore ? l.embassyInbBadgeInLore : l.embassyInbBadgeNotInLore,
          color: r.inLore ? c.primary : c.textM,
        ),
      ],
    );
  }
}

/// Local Lore toggle panel (`F-UI-14`, Risk #6): always explains that report
/// data stays strictly on this node and never leaves to the cloud or peers.
class NodeInboundLorePanel extends StatelessWidget {
  const NodeInboundLorePanel({
    super.key,
    required this.report,
    required this.busy,
    required this.onToggle,
    this.agreementLoreEnabled,
    this.enablingAgreementLore = false,
    this.onEnableAgreementLore,
  });

  final NodeInboundReport report;
  final bool busy;
  final ValueChanged<bool> onToggle;

  /// `false` when the parent agreement has Lore disabled; `null` when unknown.
  final bool? agreementLoreEnabled;
  final bool enablingAgreementLore;
  final VoidCallback? onEnableAgreementLore;

  @override
  Widget build(BuildContext context) {
    final l = context.l10n;
    final agreementBlocked = agreementLoreEnabled == false && !report.inLore;
    final canSwitch = report.canToggleLore && !busy && !agreementBlocked;

    return Column(
      crossAxisAlignment: CrossAxisAlignment.stretch,
      children: [
        InlineNote(l.embassyInbLoreDataStaysNote, tone: NoteTone.info),
        if (!report.canToggleLore) ...[
          const Gap(AppSpacing.x8),
          InlineNote(l.embassyInbLoreVerifiedOnly, tone: NoteTone.warn),
        ],
        if (report.canToggleLore && agreementBlocked) ...[
          const Gap(AppSpacing.x8),
          InlineNote(l.embassyInbLoreAgreementDisabled, tone: NoteTone.warn),
          if (onEnableAgreementLore != null) ...[
            const Gap(AppSpacing.x8),
            Align(
              alignment: Alignment.centerLeft,
              child: SecondaryButton(
                label: l.embassyInbLoreEnableAgreementCta,
                isLoading: enablingAgreementLore,
                onPressed: enablingAgreementLore ? null : onEnableAgreementLore,
              ),
            ),
          ],
        ],
        const Gap(AppSpacing.x12),
        Row(
          children: [
            Expanded(
              child: Column(
                crossAxisAlignment: CrossAxisAlignment.start,
                children: [
                  Text(
                    l.embassyInbLoreToggleLabel,
                    style:
                        context.type.body.copyWith(fontWeight: FontWeight.w600),
                  ),
                  const Gap(AppSpacing.x2),
                  Text(
                    report.inLore
                        ? l.embassyInbBadgeInLore
                        : l.embassyInbBadgeNotInLore,
                    style: context.type.small,
                  ),
                ],
              ),
            ),
            const Gap(AppSpacing.x12),
            if (busy)
              const AppSpinner()
            else
              ToggleSwitch(
                value: report.inLore,
                semanticLabel: l.embassyInbLoreToggleLabel,
                onChanged: canSwitch ? onToggle : null,
              ),
          ],
        ),
      ],
    );
  }
}

/// Two-step Officer manual dispute (`F-UI-14`, `F-DLV-09`, `manual_dispute.go`):
/// 1. Request `ManualDispute` EIP-712 challenge from the node.
/// 2. Verify every field & digest locally against [report] and [reason].
/// 3. Show `SignSummarySheet`, sign with `eth_signTypedData_v4`, and submit.
Future<NodeDisputeStep?> runNodeManualDispute(
  BuildContext context, {
  required NodeInboundReport report,
  required String reason,
  required ValueChanged<NodeError> onError,
}) async {
  final scope = NodeScope.of(context);
  final api = scope.session.api;
  final generation = scope.session.chatGeneration;
  final cleanReason = normalizeApprovalReason(reason);

  final step = await api.disputeInbound(report.reportId, reason: cleanReason);
  if (!step.ok) {
    onError(step.error!);
    return null;
  }
  final data = step.data!;
  if (!data.needsSignature) return data;

  final ch = data.challenge!;
  final td = ch.typedData;
  if (td == null) {
    onError(const NodeError(status: 200, code: NodeApi.badResponse));
    return null;
  }
  if (!verifyManualDisputeChallenge(
    report: report,
    challenge: ch,
    reason: cleanReason,
  )) {
    onError(const NodeError(status: 0, code: NodeLocalError.digestMismatch));
    return null;
  }
  if (!context.mounted || generation != scope.session.chatGeneration) {
    return null;
  }
  final l = context.l10n;
  final sig = await signNodeTypedData(
    context,
    data: td,
    wallet: scope.session.wallet,
    signer: scope.session.address,
    summary: [
      (l.embassyAgrSignDecision, l.embassyInbDisputeSignAction),
      (l.embassyAppSignReport, shortAddress(report.reportId)),
      if (report.agreementId.isNotEmpty)
        (l.embassyAgrSignAgreement, shortAddress(report.agreementId)),
      (l.embassyAppSignReason, cleanReason),
    ],
  );
  if (sig == null ||
      !context.mounted ||
      generation != scope.session.chatGeneration) {
    return null;
  }

  final done = await api.disputeInbound(
    report.reportId,
    reason: cleanReason,
    signature: sig,
    deadline: ch.deadline,
  );
  if (!done.ok) {
    onError(done.error!);
    return null;
  }
  return done.data;
}
