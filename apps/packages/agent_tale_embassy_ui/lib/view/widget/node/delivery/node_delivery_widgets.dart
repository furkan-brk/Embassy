// Outbox & Inbound UI widgets and the Officer ManualDispute EIP-712 signing
// flow (F-UI-14, F-DLV-06..09, F-EXE-10, UC-15, UC-25).
import 'package:agent_tale_core/agent_tale_core.dart';
import 'package:flutter/material.dart';

import '../../../../model/node/node_approval_models.dart';
import '../../../../model/node/node_delivery_models.dart';
import '../../../../model/node/node_models.dart';
import '../../../../service/node/node_api.dart';
import '../../../../service/node/node_api_delivery.dart';
import '../../../../service/node/node_session.dart';
import '../agreements/node_agreement_widgets.dart';
import '../common/node_design.dart';
import '../common/node_names.dart';
import '../common/sign_summary_sheet.dart';
import '../shell/node_role_labels.dart';
import '../shell/node_scope.dart';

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

/// What a sent peer message is; null for a kind this panel does not know.
String? nodePeerMessageLabel(BuildContext context, String kind) {
  final l = context.l10n;
  return switch (kind) {
    'agreement.terms' => l.embassyDeliveryMessageAgreementTerms,
    'agreement.change_request' => l.embassyDeliveryMessageChangeRequest,
    'agreement.terms_mismatch' => l.embassyDeliveryMessageTermsMismatch,
    'pair.request' => l.embassyDeliveryMessagePairRequest,
    'pair.accept' => l.embassyDeliveryMessagePairAccept,
    'pair.reject' => l.embassyDeliveryMessagePairReject,
    'pair.revoke' => l.embassyDeliveryMessagePairRevoke,
    _ => null,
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
  Widget build(BuildContext context) {
    final norm = normalizeOutboxStatus(envelope.status);
    final icon = switch (norm) {
      'delivered' => LineIconGlyph.checkCircle,
      'dead' => LineIconGlyph.alertCircle,
      'delivering' => LineIconGlyph.refresh,
      'pending' => LineIconGlyph.clock,
      _ => null,
    };
    return NodeStatusLabel(
      label: nodeOutboxStatusLabel(context, envelope.status),
      color: nodeOutboxStatusColor(context.colors, envelope.status),
      icon: icon,
    );
  }
}

class NodeInboundStatePill extends StatelessWidget {
  const NodeInboundStatePill(this.report, {super.key});
  final NodeInboundReport report;

  @override
  Widget build(BuildContext context) {
    final norm = normalizeInboundStatus(report.status);
    final icon = switch (norm) {
      'verified' => LineIconGlyph.checkCircle,
      'verified_with_violations' || 'disputed' => LineIconGlyph.alertCircle,
      _ => null,
    };
    return NodeStatusLabel(
      label: nodeInboundStatusLabel(context, report.status),
      color: nodeInboundStatusColor(context.colors, report.status),
      icon: icon,
    );
  }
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

  /// The organisation on the other side, or a short id.
  String peer(BuildContext context) {
    final names = NodeNames.of(context);
    if (address.isNotEmpty) return names.peer(address);
    final org = names.organisation(agreement);
    return org.isNotEmpty
        ? org
        : shortAddress(agreement.isNotEmpty ? agreement : id);
  }

  String title(BuildContext context) {
    if (outbound case final e? when e.isMessage) {
      final label = nodePeerMessageLabel(context, e.kind);
      if (label != null) return label;
      final number = id.split(':').last;
      return context.l10n.embassyDeliveryPeerMessageNumber(number);
    }
    final name = NodeNames.of(context).template(agreementId: agreement);
    if (name.isNotEmpty) return name;
    final summary = inbound?.summary.trim() ?? '';
    if (summary.isNotEmpty) return summary;
    final short = shortAddress(id);
    return context.l10n.embassyDeliveryReportShort(short);
  }

  bool matches(BuildContext context, String query) =>
      query.isEmpty ||
      [
        id,
        agreement,
        address,
        shortAddress(address),
        shortAddress(agreement),
        peer(context),
        outbound?.reportId ?? '',
        title(context),
        inbound?.format ?? outbound!.format,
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
                  item.peer(context),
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
                if (e.format.isNotEmpty)
                  Text(e.format.toUpperCase(), style: context.type.small),
                // A first try that arrived has nothing to add.
                if (!e.isDelivered || e.attempts > 1)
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

    final hashIcon = switch (hashOk) {
      true => LineIconGlyph.checkCircle,
      false => LineIconGlyph.alertCircle,
      null => LineIconGlyph.clock,
    };
    final chainIcon =
        (r.hasManualDispute || r.isDisputed || r.disputeTx.isNotEmpty)
            ? LineIconGlyph.alertCircle
            : r.receiptTx.isNotEmpty
                ? LineIconGlyph.checkCircle
                : LineIconGlyph.clock;

    return Wrap(
      spacing: AppSpacing.x16,
      runSpacing: AppSpacing.x8,
      crossAxisAlignment: WrapCrossAlignment.center,
      children: [
        NodeStatusLabel(label: hashLabel, color: hashColor, icon: hashIcon),
        if (r.schemaOk != null)
          NodeStatusLabel(
            label: r.schemaOk! ? l.embassyAppSchemaOk : l.embassyAppSchemaFail,
            color: r.schemaOk! ? c.success : c.error,
            icon: r.schemaOk!
                ? LineIconGlyph.checkCircle
                : LineIconGlyph.alertCircle,
          ),
        NodeStatusLabel(
          label: chainLabel,
          color: chainColor,
          icon: chainIcon,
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
    what: l.embassyInbDisputeSignAction,
    summary: [
      (
        l.embassyAppSignReport,
        NodeNames.of(context).report(
              context,
              agreementId: report.agreementId,
              at: report.receivedAt,
            ) ??
            shortAddress(report.reportId),
      ),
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
