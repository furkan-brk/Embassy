// Node Lore pieces: a matching chunk row and the selected report pane
// (verification badges, key facts, Lore switch with the agreement gate).
import 'package:agent_tale_core/agent_tale_core.dart';
import 'package:flutter/material.dart';

import '../../../../model/node/node_delivery_models.dart';
import '../../../../service/node/node_api_delivery.dart';
import '../../../../service/node/node_api_fed.dart';
import '../agreements/node_agreement_widgets.dart';
import '../common/node_feedback.dart';
import '../delivery/node_delivery_widgets.dart';
import '../shell/node_role_labels.dart';
import '../shell/node_scope.dart';

/// List and detail title: the summary's first line, else the short report id.
String nodeLoreReportTitle(NodeInboundReport r) {
  final s = r.summary.trim();
  if (s.isEmpty) return shortAddress(r.reportId);
  final line = s.split('\n').first;
  return line.length > 80 ? '${line.substring(0, 80)}…' : line;
}

/// One matching chunk, in the shape of Agent Tale's unified search row.
class NodeLoreHitRow extends StatelessWidget {
  const NodeLoreHitRow({
    super.key,
    required this.hit,
    required this.title,
    required this.onOpen,
  });
  final NodeLoreChunk hit;
  final String title;
  final VoidCallback onOpen;

  @override
  Widget build(BuildContext context) {
    final c = context.colors;
    final chunk = context.l10n.embassyLoreChunkChunkNo(hit.chunkNo);
    final meta = [
      shortAddress(hit.reportId),
      if (hit.agreementId.isNotEmpty) shortAddress(hit.agreementId),
      if (hit.receivedAt != null) nodeDate(context, hit.receivedAt),
    ].join(' · ');
    final open = context.l10n.embassyLoreShowReport;
    return ListRow(
      crossAxisAlignment: CrossAxisAlignment.start,
      semanticLabel: '$chunk: $title',
      leading:
          LineIcon(LineIconGlyph.book, size: AppSpacing.lg, color: c.textM),
      onTap: onOpen,
      trailing: AppBadge(label: chunk, mono: true),
      hoverTrailing: TextLinkButton(label: open, onPressed: onOpen),
      child: Column(
        crossAxisAlignment: CrossAxisAlignment.start,
        children: [
          Text(title, style: context.type.label),
          const Gap(AppSpacing.xs),
          Text(meta, style: context.type.monoSmall.copyWith(color: c.textM)),
          const Gap(AppSpacing.xs),
          Text(
            hit.content,
            maxLines: 3,
            overflow: TextOverflow.ellipsis,
            style: context.type.small.copyWith(color: c.textB),
          ),
        ],
      ),
    );
  }
}

/// The selected report: verification badges, key facts, and the Lore switch
/// with its agreement-level gate (the same panel as the inbound detail page).
class NodeLoreReportDetail extends StatefulWidget {
  const NodeLoreReportDetail({
    super.key,
    required this.report,
    required this.onChanged,
  });
  final NodeInboundReport report;
  final ValueChanged<NodeInboundReport> onChanged;

  @override
  State<NodeLoreReportDetail> createState() => _NodeLoreReportDetailState();
}

class _NodeLoreReportDetailState extends State<NodeLoreReportDetail> {
  bool? _agreementLore;
  bool _asked = false;
  bool _busy = false;
  bool _enabling = false;

  @override
  void didChangeDependencies() {
    super.didChangeDependencies();
    if (!_asked) {
      _asked = true;
      _loadAgreement();
    }
  }

  Future<void> _loadAgreement() async {
    final id = widget.report.agreementId;
    if (id.isEmpty) return;
    final res = await NodeScope.of(context).session.api.agreement(id);
    if (!mounted || !res.ok || res.data == null) return;
    setState(() => _agreementLore = res.data!.loreEnabled);
  }

  Future<void> _enableAgreement() async {
    setState(() => _enabling = true);
    final res = await NodeScope.of(context)
        .session
        .api
        .setAgreementLore(widget.report.agreementId, enabled: true);
    if (!mounted) return;
    setState(() {
      _enabling = false;
      if (res.ok) _agreementLore = res.data ?? true;
    });
    if (!res.ok) return showEmbassyError(context, res.error!);
    AppSnackBar.success(
      context,
      context.l10n.embassyInbLoreAgreementEnabledNotice,
    );
  }

  Future<void> _toggle(bool enable) async {
    final r = widget.report;
    if (!r.canToggleLore) return;
    setState(() => _busy = true);
    final api = NodeScope.of(context).session.api;
    final res = enable
        ? await api.addInboundLore(r.reportId)
        : await api.removeInboundLore(r.reportId);
    if (!mounted) return;
    if (!res.ok) {
      setState(() => _busy = false);
      showEmbassyError(context, res.error!);
      return;
    }
    final lore = res.data!;
    final l = context.l10n;
    setState(() => _busy = false);
    AppSnackBar.success(
      context,
      enable
          ? l.embassyInbLoreAddedNotice(lore.chunks)
          : l.embassyInbLoreRemovedNotice,
    );
    widget.onChanged(r.copyWith(loreStatus: lore.loreStatus));
  }

  @override
  Widget build(BuildContext context) {
    final r = widget.report;

    final mono = context.type.monoSmall;
    return Column(
      crossAxisAlignment: CrossAxisAlignment.stretch,
      children: [
        Text(nodeLoreReportTitle(r), style: context.type.h3),
        const Gap(AppSpacing.x12),
        NodeInboundVerificationBadges(report: r),
        const Gap(AppSpacing.x16),
        KeyValueList(
          adaptive: true,
          keyWidth: 140,
          rows: [
            (
              context.l10n.embassyAppSignReport,
              SelectableText(r.reportId, style: mono)
            ),
            (
              context.l10n.embassyAgrDetailTitle,
              SelectableText(r.agreementId, style: mono),
            ),
            if (r.sender.isNotEmpty)
              (
                context.l10n.embassyLoreSender,
                SelectableText(r.sender, style: mono)
              ),
            (
              context.l10n.embassyJobStateReceived,
              Text(nodeDate(context, r.receivedAt))
            ),
            if (r.format.isNotEmpty)
              (context.l10n.embassyTplFormat, Text(r.format)),
          ],
        ),
        // The title is the summary's first line; show the rest only.
        if (r.summary.trim().isNotEmpty &&
            r.summary.trim() != nodeLoreReportTitle(r)) ...[
          const Gap(AppSpacing.x16),
          Text(r.summary.trim(), style: context.type.body),
        ],
        const Gap(AppSpacing.x20),
        NodeInboundLorePanel(
          report: r,
          busy: _busy,
          onToggle: _toggle,
          agreementLoreEnabled: _agreementLore,
          enablingAgreementLore: _enabling,
          onEnableAgreementLore: _enableAgreement,
        ),
        const Gap(AppSpacing.x12),
        Align(
          alignment: Alignment.centerLeft,
          child: TextLinkButton(
            label: context.l10n.embassyLoreOpenInDelivery,
            onPressed: () => context.pushNode(
              '/delivery/inbound/${Uri.encodeComponent(r.reportId)}',
            ),
          ),
        ),
      ],
    );
  }
}
