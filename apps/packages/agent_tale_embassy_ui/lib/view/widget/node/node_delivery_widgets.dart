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
import 'node_design.dart';
import 'node_link_terms.dart';
import 'node_role_labels.dart';
import 'node_scope.dart';
import 'node_table.dart';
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

String _shortHash(String h) =>
    h.length > 14 ? '${h.substring(0, 6)}…${h.substring(h.length - 4)}' : h;

/// Human duration for delivery timings ("1,8 sn", "3 dk", "2 sa").
String nodeShortDuration(BuildContext context, Duration d) {
  final tr = Localizations.localeOf(context).languageCode == 'tr';
  if (d.inMilliseconds < 60000) {
    final s = (d.inMilliseconds / 1000).toStringAsFixed(1);
    return tr ? '${s.replaceAll('.', ',')} sn' : '$s s';
  }
  if (d.inMinutes < 60) return tr ? '${d.inMinutes} dk' : '${d.inMinutes} min';
  return tr ? '${d.inHours} sa' : '${d.inHours} h';
}

/// Median queue-to-delivery time of delivered envelopes, or null.
Duration? nodeMedianDelivery(Iterable<NodeOutboxEnvelope> items) {
  final ds = [
    for (final e in items)
      if (e.isDelivered && e.startedAt != null && e.finishedAt != null)
        e.finishedAt!.difference(e.startedAt!),
  ]..sort();
  if (ds.isEmpty) return null;
  return ds[ds.length ~/ 2];
}

/// Outbox queue as the design's table: report, agreement, Monad anchor,
/// recipient, delivery state and receipt time; dead rows carry Retry.
/// Trailing slot both queue tables reserve (the outbound Retry button).
const double kNodeDeliveryTrailing = 150;

/// Column frame shared by the outbound and inbound queue tables, so the
/// columns stay put when the tab changes.
List<NodeColumn> nodeDeliveryColumns(
  BuildContext context, {
  required bool inbound,
}) {
  String t(String tr, String en) => embassyText(context, tr, en);
  return [
    NodeColumn(t('Rapor', 'Report'), flex: 3),
    NodeColumn(t('Anlaşma', 'Agreement')),
    NodeColumn(t('Monad anchor', 'Anchor on Monad')),
    NodeColumn(inbound ? t('Gönderen', 'Sender') : t('Alıcı', 'Recipient')),
    NodeColumn(
      inbound ? t('Doğrulama', 'Verification') : t('Teslimat', 'Delivery'),
      flex: 3,
    ),
    NodeColumn(inbound ? t('Alındı', 'Received') : t('Makbuz', 'Receipt')),
  ];
}

class NodeOutboxTable extends StatelessWidget {
  const NodeOutboxTable({
    super.key,
    required this.items,
    required this.canRetry,
    this.retryingId = '',
    required this.onRetry,
  });

  final List<NodeOutboxEnvelope> items;
  final bool canRetry;
  final String retryingId;
  final void Function(NodeOutboxEnvelope) onRetry;

  @override
  Widget build(BuildContext context) {
    final l = context.l10n;
    final c = context.colors;
    String t(String tr, String en) => embassyText(context, tr, en);
    return NodeTable(
      trailingWidth: kNodeDeliveryTrailing,
      columns: nodeDeliveryColumns(context, inbound: false),
      rows: [
        for (final e in items)
          NodeTableRow(
            key: ValueKey(e.envelopeId),
            cells: [
              e.peerWallet.isEmpty
                  ? NodeCellText(
                      shortAddress(
                        e.reportId.isEmpty ? e.envelopeId : e.reportId,
                      ),
                      sub: e.contentHash.isEmpty
                          ? null
                          : 'hash ${_shortHash(e.contentHash)}',
                    )
                  : NodeCellText(
                      t(
                        'Eşe ileti #${e.envelopeId.split(':').last}',
                        'Peer message #${e.envelopeId.split(':').last}',
                      ),
                      sub: e.startedAt == null
                          ? t('Federasyon iletisi', 'Federation message')
                          : '${t('Kuyruğa girdi', 'Queued')} ${nodeDate(context, e.startedAt)}',
                    ),
              Text(
                e.agreementId.isEmpty ? '—' : shortAddress(e.agreementId),
                style: context.type.monoSmall,
              ),
              Text(
                e.anchorTx.isEmpty ? '—' : _shortHash(e.anchorTx),
                style: context.type.monoSmall,
              ),
              Text(
                e.peerWallet.isEmpty ? '—' : shortAddress(e.peerWallet),
                style: context.type.monoSmall,
              ),
              Column(
                crossAxisAlignment: CrossAxisAlignment.start,
                mainAxisSize: MainAxisSize.min,
                children: [
                  NodeOutboxStatePill(e),
                  const Gap(AppSpacing.x4),
                  Text(
                    [
                      l.embassyOutboxAttempts(e.attempts, e.maxAttempts),
                      if (e.nextAttemptAt != null)
                        l.embassyOutboxNextAttempt(
                          nodeDate(context, e.nextAttemptAt),
                        )
                      else if (e.isPending)
                        l.embassyOutboxDueNow,
                    ].join(' · '),
                    style: context.type.small,
                  ),
                  if (e.lastError.isNotEmpty) ...[
                    const Gap(AppSpacing.x4),
                    Text(
                      e.lastError,
                      style: context.type.small.copyWith(color: c.error),
                    ),
                  ],
                  if (e.isDead && !canRetry) ...[
                    const Gap(AppSpacing.x4),
                    Text(
                      l.embassyOutboxOperatorOnlyRetry,
                      style: context.type.small,
                    ),
                  ],
                ],
              ),
              Text(
                e.isDelivered && e.finishedAt != null
                    ? [
                        nodeDate(context, e.finishedAt),
                        if (e.startedAt != null)
                          nodeShortDuration(
                            context,
                            e.finishedAt!.difference(e.startedAt!),
                          ),
                      ].join(' · ')
                    : '—',
              ),
            ],
            trailing: e.isDead && canRetry
                ? SecondaryButton(
                    label: l.embassyOutboxRetryCta,
                    icon: LineIconGlyph.refresh,
                    isLoading: retryingId == e.envelopeId,
                    onPressed:
                        retryingId == e.envelopeId ? null : () => onRetry(e),
                  )
                : null,
          ),
      ],
    );
  }
}

/// Received reports as a table; a row opens the report detail.
class NodeInboundTable extends StatelessWidget {
  const NodeInboundTable({
    super.key,
    required this.items,
    required this.onOpen,
  });

  final List<NodeInboundReport> items;
  final void Function(NodeInboundReport) onOpen;

  @override
  Widget build(BuildContext context) {
    final l = context.l10n;
    String t(String tr, String en) => embassyText(context, tr, en);
    return NodeTable(
      trailingWidth: kNodeDeliveryTrailing,
      columns: nodeDeliveryColumns(context, inbound: true),
      rows: [
        for (final r in items)
          NodeTableRow(
            key: ValueKey(r.reportId),
            onTap: () => onOpen(r),
            cells: [
              NodeCellText(
                shortAddress(r.reportId),
                sub: [
                  if (r.format.isNotEmpty) r.format.toUpperCase(),
                  if (r.receivedHash.isNotEmpty)
                    'hash ${_shortHash(r.receivedHash)}',
                ].join(' · '),
              ),
              Text(
                r.agreementId.isEmpty ? '—' : shortAddress(r.agreementId),
                style: context.type.monoSmall,
              ),
              NodeCellText(
                r.anchoredHash.isEmpty ? '—' : _shortHash(r.anchoredHash),
                sub: r.receiptTx.isEmpty
                    ? null
                    : '${t('Makbuz', 'Receipt')} ${_shortHash(r.receiptTx)}',
                mono: true,
              ),
              Text(
                r.sender.isEmpty ? '—' : shortAddress(r.sender),
                style: context.type.monoSmall,
              ),
              Column(
                crossAxisAlignment: CrossAxisAlignment.start,
                mainAxisSize: MainAxisSize.min,
                children: [
                  NodeInboundStatePill(r),
                  const Gap(AppSpacing.x4),
                  Text(
                    [
                      if (r.violations.isNotEmpty)
                        t(
                          '${r.violations.length} ihlal',
                          '${r.violations.length} violations',
                        )
                      else if (r.schemaOk == true)
                        t('Şema tuttu', 'Schema OK'),
                      if (r.inLore) l.embassyInbBadgeInLore,
                    ].join(' · '),
                    style: context.type.small,
                  ),
                ],
              ),
              Text(
                r.receivedAt == null ? '—' : nodeDate(context, r.receivedAt),
              ),
            ],
          ),
      ],
    );
  }
}

/// The design's dispute callout: names the report and both hashes.
String? nodeInboundDisputeNote(
  BuildContext context,
  List<NodeInboundReport> items,
) {
  final d = items.where((r) => r.isDisputed || r.hasManualDispute).toList();
  if (d.isEmpty) return null;
  final r = d.first;
  final id = shortAddress(r.reportId);
  final mine = r.recomputedHash.isEmpty ? '—' : _shortHash(r.recomputedHash);
  final anchor = r.anchoredHash.isEmpty ? '—' : _shortHash(r.anchoredHash);
  final more = d.length > 1 ? ' (+${d.length - 1})' : '';
  return embassyText(
    context,
    '$id itiraz edildi$more. Bu düğüm $mine hesapladı, anchor $anchor diyor. Zarf reddedildi; iki hash de denetim izinde (REPORT_DISPUTED).',
    '$id was disputed$more. This node computed $mine, the anchor says $anchor. The envelope was rejected and both hashes are in the audit trail (REPORT_DISPUTED).',
  );
}
