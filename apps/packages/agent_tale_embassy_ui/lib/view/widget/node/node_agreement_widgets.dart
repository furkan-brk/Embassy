// Agreement pieces of the node app (F-UI-09..11): status, lifecycle bar,
// Fig 20 table & inspector card, conditions editor, propose review checks,
// and the signed Officer decision (the node returns typed data, the wallet
// signs it here).
import 'dart:math' as math;

import 'package:agent_tale_core/agent_tale_core.dart';
import 'package:flutter/material.dart';
import 'package:flutter/services.dart';
import 'package:url_launcher/url_launcher.dart';

import '../../../model/node/node_delivery_models.dart';
import '../../../model/node/node_fed_models.dart';
import '../../../model/node/node_models.dart';
import '../../../model/node/node_typed_data.dart';
import '../../../service/node/node_api.dart';
import '../../../service/node/node_api_fed.dart';
import '../../../service/node/node_session.dart';
import 'embassy_error_note.dart';
import 'node_design.dart';
import 'node_names.dart';
import 'node_role_labels.dart';
import 'node_scope.dart';
import 'sign_summary_sheet.dart';

String nodeAgreementStatusLabel(BuildContext context, String status) {
  final l = context.l10n;
  return switch (status) {
    'proposed' => l.embassyAgrStatusProposed,
    'active' => l.embassyAgrStatusActive,
    'fulfilled' => l.embassyAgrStatusFulfilled,
    'rejected' => l.embassyAgrStatusRejected,
    'cancelled' => l.embassyAgrStatusCancelled,
    'expired' => l.embassyAgrStatusExpired,
    _ => status,
  };
}

Color nodeAgreementStatusColor(AppColors c, String status) => switch (status) {
      'active' => c.success,
      'proposed' => c.warning,
      'fulfilled' => c.textM,
      'rejected' || 'cancelled' => c.error,
      _ => c.textM,
    };

String nodeDate(BuildContext context, DateTime? d) => d == null
    ? '—'
    : MaterialLocalizations.of(context).formatMediumDate(d.toLocal());

/// Short readable identifier for agreement IDs (`ag-0007` stays verbatim;
/// 32-byte hex IDs are shortened to `0x1234…abcd`).
String nodeAgreementShortId(String id) =>
    id.startsWith('0x') && id.length > 14 ? shortAddress(id) : id;

String nodeAgreementFormatLabel(BuildContext context, String format) {
  final l = context.l10n;
  return switch (format.trim().toLowerCase()) {
    'json' || 'json_schema' || 'json schema' => l.embassyAgrFormatJsonSchema,
    'csv' => l.embassyAgrFormatCsv,
    '' => '—',
    final other => other.toUpperCase(),
  };
}

String nodeAgreementConditionsSummary(
  BuildContext context,
  NodeAgreement agreement,
) {
  final l = context.l10n;
  if (agreement.isFulfilled) return l.embassyAgrFulfilledOnSchedule;
  final c = agreement.conditions;
  final parts = <String>[
    if (c.localLlmOnly)
      l.embassyAgrCondLocalShort
    else if (c.cloudLlm)
      l.embassyAgrCondCloudShort,
    if (c.humanApproval) l.embassyAgrCondApprovalShort,
    if (c.noPii) l.embassyAgrCondNoPiiShort,
  ];
  return parts.isEmpty ? '—' : parts.join(' · ');
}

String nodeConditionsPolicySummary(BuildContext context, NodeConditions c) {
  final parts = nodeConditionsPolicyParts(context, c);
  return parts.isEmpty ? '—' : parts.join(' · ');
}

/// The egress rules in force, one short phrase each.
List<String> nodeConditionsPolicyParts(BuildContext context, NodeConditions c) {
  final l = context.l10n;
  return [
    if (c.localLlmOnly)
      l.embassyAgrCondLocalShort
    else if (c.cloudLlm)
      l.embassyAgrCondCloudShort,
    if (c.humanApproval) l.embassyAgrCondApprovalShort,
    if (c.noPii) l.embassyAgrCondNoPiiShort,
  ];
}

String nodeResolvePeerLabel(
  String wallet, {
  String fallbackName = '',
  Map<String, NodePeer> peers = const {},
  Map<String, NodeDirectoryEntry> directory = const {},
}) {
  if (fallbackName.trim().isNotEmpty) return fallbackName.trim();
  final key = wallet.trim().toLowerCase();
  final peer = peers[key];
  if (peer != null && peer.displayName.isNotEmpty) return peer.displayName;
  final entry = directory[key];
  if (entry != null && entry.displayName.isNotEmpty) return entry.displayName;
  return wallet.isEmpty ? '—' : shortAddress(wallet);
}

NodeTemplate? nodeResolveTemplate(
  NodeAgreement agreement,
  Map<String, NodeTemplate> templatesByHash,
) {
  final raw = agreement.templateHash.trim().toLowerCase();
  if (raw.isEmpty) return null;
  final withPrefix = raw.startsWith('0x') ? raw : '0x$raw';
  return templatesByHash[withPrefix] ??
      templatesByHash[withPrefix.substring(2)];
}

String nodeAgreementTemplateTitle(
  NodeAgreement agreement,
  NodeTemplate? template,
) {
  if (template != null && template.name.isNotEmpty) {
    return template.version > 0
        ? '${template.name} v${template.version}'
        : template.name;
  }
  if (agreement.templateName.isNotEmpty) {
    return agreement.templateVersion > 0
        ? '${agreement.templateName} v${agreement.templateVersion}'
        : agreement.templateName;
  }
  return agreement.templateHash.isEmpty
      ? '—'
      : shortAddress(agreement.templateHash);
}

class NodeAgreementStatusPill extends StatelessWidget {
  const NodeAgreementStatusPill(this.agreement, {super.key});
  final NodeAgreement agreement;

  @override
  Widget build(BuildContext context) {
    final status = agreement.effectiveStatus;
    final icon = agreement.suspended
        ? LineIconGlyph.alertCircle
        : switch (status) {
            'active' => LineIconGlyph.checkCircle,
            'proposed' => LineIconGlyph.clock,
            'rejected' || 'cancelled' => LineIconGlyph.xCircle,
            _ => null,
          };
    return NodeStatusLabel(
      label: agreement.suspended
          ? context.l10n.embassyAgrSuspended
          : nodeAgreementStatusLabel(context, status),
      color: agreement.suspended
          ? context.colors.error
          : nodeAgreementStatusColor(context.colors, status),
      icon: icon,
    );
  }
}

/// Bordered Fig 20 lifecycle strip showing the progression of an agreement.
class NodeAgreementLifecycleBar extends StatelessWidget {
  const NodeAgreementLifecycleBar({super.key});

  @override
  Widget build(BuildContext context) {
    final c = context.colors;
    final l = context.l10n;
    const arrow = '→';
    return NodePanel(
      padding: AppSpacing.x14,
      child: Wrap(
        spacing: AppSpacing.x10,
        runSpacing: AppSpacing.x8,
        crossAxisAlignment: WrapCrossAlignment.center,
        children: [
          Text(l.embassyAgrLifecycleLabel, style: context.type.monoCaps),
          NodeStatusLabel(label: l.embassyAgrStatusProposed, color: c.warning),
          Text(arrow, style: context.type.small),
          NodeStatusLabel(label: l.embassyAgrStatusActive, color: c.success),
          Text(arrow, style: context.type.small),
          Text(l.embassyAgrLifecycleRunLimit, style: context.type.small),
          Text(arrow, style: context.type.small),
          NodeStatusLabel(label: l.embassyAgrStatusFulfilled, color: c.textM),
          Text(l.embassyAgrLifecycleAlso, style: context.type.small),
        ],
      ),
    );
  }
}

/// A transaction hash that opens in Monad Explorer. On a chain the explorer does
/// not know (local Hardhat) it stays plain text.
class NodeAgreementTxLink extends StatelessWidget {
  const NodeAgreementTxLink({super.key, required this.txHash, this.iconSlot});
  final String txHash;

  /// Width reserved for the icon at the end of the row, so hashes stacked in a
  /// column end on one line. Null keeps the small icon right after the text.
  final double? iconSlot;

  Future<void> _open(BuildContext context) async {
    final url = monadExplorerTxUrl(txHash);
    if (url.isEmpty) return;
    final uri = Uri.tryParse(url);
    if (uri == null) return;
    await launchUrl(uri, mode: LaunchMode.externalApplication);
  }

  @override
  Widget build(BuildContext context) {
    final c = context.colors;
    final l = context.l10n;
    final label = shortAddress(txHash);
    final slot = iconSlot;
    if (!NodeNames.of(context).hasExplorer) {
      final plain = SelectableText(
        txHash,
        textAlign: slot == null ? null : TextAlign.end,
        style: context.type.monoSmall,
      );
      if (slot == null) return plain;
      return Padding(
        padding: EdgeInsets.only(right: slot + _selectableGap),
        child: plain,
      );
    }
    return Tooltip(
      message: l.embassyAgrOpenExplorerTooltip,
      child: AppFocusRing(
        radius: AppRadius.xs,
        onTap: () => _open(context),
        child: Row(
          mainAxisSize: MainAxisSize.min,
          children: [
            Flexible(
              child: Text(
                label,
                maxLines: 1,
                overflow: TextOverflow.ellipsis,
                style: context.type.monoSmall.copyWith(
                  color: c.textH,
                  decoration: TextDecoration.underline,
                  decorationColor: c.borderStrong,
                ),
              ),
            ),
            const Gap(AppSpacing.x4),
            if (slot == null)
              LineIcon(LineIconGlyph.externalLink, size: 12, color: c.textM)
            else
              SizedBox.square(
                dimension: slot,
                child: Center(
                  child: LineIcon(
                    LineIconGlyph.externalLink,
                    size: AppIconButtonSize.sm.icon,
                    color: c.textM,
                  ),
                ),
              ),
          ],
        ),
      ),
    );
  }
}

/// [SelectableText] keeps 3px after its text for the caret; with this gap it
/// ends where a plain text followed by [AppSpacing.x4] does.
const _selectableGap = AppSpacing.x1;

/// Displays a short hash alongside a copy-to-clipboard button.
class NodeHashCopyRow extends StatelessWidget {
  const NodeHashCopyRow({
    super.key,
    required this.label,
    required this.hash,
  });
  final String label;
  final String hash;

  Future<void> _copy(BuildContext context) async {
    if (hash.isEmpty) return;
    await Clipboard.setData(ClipboardData(text: hash));
    if (!context.mounted) return;
    ScaffoldMessenger.of(context).showSnackBar(
      SnackBar(content: Text(context.l10n.embassyAgrCopied)),
    );
  }

  @override
  Widget build(BuildContext context) {
    final c = context.colors;
    final l = context.l10n;
    final display = hash.isEmpty ? '—' : shortAddress(hash);
    return _InspectorRow(
      label: label,
      child: Row(
        mainAxisSize: MainAxisSize.min,
        children: [
          Flexible(
            child: SelectableText(
              display,
              maxLines: 1,
              style: context.type.monoSmall.copyWith(color: c.textH),
            ),
          ),
          const Gap(_selectableGap),
          if (hash.isEmpty)
            Gap(AppIconButtonSize.sm.box)
          else
            AppIconButton(
              icon: LineIconGlyph.copy,
              size: AppIconButtonSize.sm,
              tooltip: l.embassyAgrCopyHashTooltip,
              onPressed: () => _copy(context),
            ),
        ],
      ),
    );
  }
}

/// One label/value line of the inspector card: the label on the left edge, the
/// value on the right one, every line at least as tall as its icon button.
class _InspectorRow extends StatelessWidget {
  const _InspectorRow({required this.label, required this.child});
  final String label;
  final Widget child;

  @override
  Widget build(BuildContext context) => ConstrainedBox(
        constraints: BoxConstraints(minHeight: AppIconButtonSize.sm.box),
        child: Row(
          children: [
            Text(label, style: context.type.small),
            const Gap(AppSpacing.x12),
            Expanded(
              child: Align(
                alignment: Alignment.centerRight,
                heightFactor: 1,
                child: child,
              ),
            ),
          ],
        ),
      );
}

/// Height of one line of [style] at the current text scale.
double _lineHeight(BuildContext context, TextStyle style) =>
    MediaQuery.textScalerOf(context).scale(style.fontSize!) *
    (style.height ?? 1);

/// Fig 20 Agreements table card (header with count + compact status dropdown,
/// 6-column table on desktop/tablet, responsive stacked cards on mobile).
class NodeAgreementTable extends StatelessWidget {
  const NodeAgreementTable({
    super.key,
    required this.agreements,
    required this.selectedId,
    required this.statusFilter,
    required this.onStatusChanged,
    required this.onSelect,
    this.peersByWallet = const {},
    this.directoryByWallet = const {},
    this.templatesByHash = const {},
    this.error,
    this.onRetry,
  });

  final List<NodeAgreement>? agreements;
  final String? selectedId;
  final String statusFilter;
  final ValueChanged<String> onStatusChanged;
  final ValueChanged<NodeAgreement> onSelect;
  final Map<String, NodePeer> peersByWallet;
  final Map<String, NodeDirectoryEntry> directoryByWallet;
  final Map<String, NodeTemplate> templatesByHash;
  final NodeError? error;
  final VoidCallback? onRetry;

  String _runsSubtitle(BuildContext context, NodeAgreement a) {
    final l = context.l10n;
    if (a.chainProposed) return l.embassyAgrAwaitingAcceptance;
    if (a.isFulfilled || a.effectiveStatus == 'expired') {
      return l.embassyAgrEndedDate(
        formatNodeIsoDate(nodeValidUntilDay(a.validUntil)),
      );
    }
    if (a.schedule.isNotEmpty) return a.schedule;
    return l.embassyAgrUntil(
      formatNodeIsoDate(nodeValidUntilDay(a.validUntil)),
    );
  }

  Widget _headerBar(BuildContext context) {
    final l = context.l10n;
    final c = context.colors;
    final count = agreements?.length ?? 0;
    return Padding(
      padding: const EdgeInsets.symmetric(
        horizontal: AppSpacing.x16,
        vertical: AppSpacing.x12,
      ),
      child: LayoutBuilder(
        builder: (context, box) {
          final dropdown = ConstrainedBox(
            constraints: const BoxConstraints(maxWidth: 240),
            child: AppDropdown<String>(
              label: l.embassyAgrFilterStatus,
              value: statusFilter,
              items: [
                AppDropdownItem('', l.embassyAgrFilterAll),
                for (final s in kAgreementStatuses)
                  AppDropdownItem(s, nodeAgreementStatusLabel(context, s)),
              ],
              onChanged: (v) => onStatusChanged(v ?? ''),
            ),
          );
          final title = Text(
            l.embassyAgrCount(count),
            style: context.text.titleSmall!.copyWith(
              color: c.textH,
              fontWeight: FontWeight.w700,
            ),
          );
          if (AppBreakpoints.isMobile(box.maxWidth)) {
            return Column(
              crossAxisAlignment: CrossAxisAlignment.start,
              children: [
                title,
                const Gap(AppSpacing.x10),
                Align(
                  alignment: AlignmentDirectional.centerStart,
                  child: dropdown,
                ),
              ],
            );
          }
          return Row(
            children: [
              Expanded(child: title),
              const Gap(AppSpacing.x12),
              dropdown,
            ],
          );
        },
      ),
    );
  }

  Widget _desktopRow(BuildContext context, NodeAgreement a, bool selected) {
    final c = context.colors;
    final peerName = nodeResolvePeerLabel(
      a.counterparty,
      fallbackName: a.counterpartyName,
      peers: peersByWallet,
      directory: directoryByWallet,
    );
    final tpl = nodeResolveTemplate(a, templatesByHash);
    final tplTitle = nodeAgreementTemplateTitle(a, tpl);
    final tplFormat = nodeAgreementFormatLabel(
      context,
      tpl?.format.isNotEmpty == true ? tpl!.format : a.templateFormat,
    );
    final txShort = a.latestTx.isNotEmpty
        ? '${context.l10n.embassyAgrTx} ${shortAddress(a.latestTx)}'
        : '';
    final runsLabel = '${a.runsConfirmed} / ${a.maxRuns}';

    return Material(
      color: selected ? c.card2 : c.card,
      child: InkWell(
        onTap: () => onSelect(a),
        hoverColor: c.card2.withValues(alpha: 0.55),
        focusColor: c.card2.withValues(alpha: 0.65),
        highlightColor: c.card2.withValues(alpha: 0.75),
        splashColor: c.primary.withValues(alpha: 0.06),
        child: Container(
          padding: const EdgeInsets.symmetric(
            horizontal: AppSpacing.x16,
            vertical: AppSpacing.x14,
          ),
          decoration: BoxDecoration(
            border: Border(top: BorderSide(color: c.hairline)),
          ),
          child: Row(
            crossAxisAlignment: CrossAxisAlignment.start,
            children: [
              Expanded(
                flex: 15,
                child: Padding(
                  padding: const EdgeInsets.only(right: AppSpacing.x10),
                  child: Column(
                    crossAxisAlignment: CrossAxisAlignment.start,
                    children: [
                      Text(
                        nodeAgreementShortId(a.id),
                        style: context.text.bodyMedium!.copyWith(
                          color: c.textH,
                          fontWeight: FontWeight.w700,
                        ),
                      ),
                      if (txShort.isNotEmpty) ...[
                        const Gap(AppSpacing.x2),
                        Text(
                          txShort,
                          maxLines: 2,
                          overflow: TextOverflow.ellipsis,
                          style: context.type.monoSmall,
                        ),
                      ],
                    ],
                  ),
                ),
              ),
              Expanded(
                flex: 17,
                child: Padding(
                  padding: const EdgeInsets.only(right: AppSpacing.x10),
                  child: Column(
                    crossAxisAlignment: CrossAxisAlignment.start,
                    children: [
                      Text(
                        peerName,
                        style: context.text.bodyMedium!.copyWith(
                          color: c.textH,
                          fontWeight: FontWeight.w600,
                        ),
                      ),
                      if (a.counterparty.isNotEmpty) ...[
                        const Gap(AppSpacing.x2),
                        Text(
                          shortAddress(a.counterparty),
                          maxLines: 1,
                          overflow: TextOverflow.ellipsis,
                          style: context.type.monoSmall,
                        ),
                      ],
                    ],
                  ),
                ),
              ),
              Expanded(
                flex: 20,
                child: Padding(
                  padding: const EdgeInsets.only(right: AppSpacing.x10),
                  child: Column(
                    crossAxisAlignment: CrossAxisAlignment.start,
                    children: [
                      Text(
                        tplTitle,
                        style: context.text.bodyMedium!.copyWith(
                          color: c.textH,
                          fontWeight: FontWeight.w600,
                        ),
                      ),
                      const Gap(AppSpacing.x2),
                      Text(
                        tplFormat,
                        maxLines: 1,
                        overflow: TextOverflow.ellipsis,
                        style: context.type.small,
                      ),
                    ],
                  ),
                ),
              ),
              Expanded(
                flex: 14,
                child: Padding(
                  padding: const EdgeInsets.only(right: AppSpacing.x10),
                  child: Column(
                    crossAxisAlignment: CrossAxisAlignment.start,
                    children: [
                      Text(
                        runsLabel,
                        style: context.text.bodyMedium!.copyWith(
                          color: c.textH,
                          fontWeight: FontWeight.w700,
                        ),
                      ),
                      const Gap(AppSpacing.x2),
                      Text(
                        _runsSubtitle(context, a),
                        maxLines: 2,
                        overflow: TextOverflow.ellipsis,
                        style: context.type.small,
                      ),
                    ],
                  ),
                ),
              ),
              Expanded(
                flex: 21,
                child: Padding(
                  padding: const EdgeInsets.only(right: AppSpacing.x10),
                  child: Text(
                    nodeAgreementConditionsSummary(context, a),
                    maxLines: 3,
                    overflow: TextOverflow.ellipsis,
                    style: context.type.small.copyWith(color: c.textB),
                  ),
                ),
              ),
              Expanded(
                flex: 13,
                child: Align(
                  alignment: AlignmentDirectional.centerEnd,
                  child: NodeAgreementStatusPill(a),
                ),
              ),
            ],
          ),
        ),
      ),
    );
  }

  Widget _mobileRow(BuildContext context, NodeAgreement a, bool selected) {
    final c = context.colors;
    final peerName = nodeResolvePeerLabel(
      a.counterparty,
      fallbackName: a.counterpartyName,
      peers: peersByWallet,
      directory: directoryByWallet,
    );
    final tpl = nodeResolveTemplate(a, templatesByHash);
    final tplTitle = nodeAgreementTemplateTitle(a, tpl);
    final runsLabel = '${a.runsConfirmed} / ${a.maxRuns}';
    final mobileHeading = '${nodeAgreementShortId(a.id)} · $peerName';
    final mobileRunsLine = '$runsLabel · ${_runsSubtitle(context, a)}';
    return Material(
      color: selected ? c.card2 : c.card,
      child: InkWell(
        onTap: () => onSelect(a),
        hoverColor: c.card2.withValues(alpha: 0.55),
        focusColor: c.card2.withValues(alpha: 0.65),
        highlightColor: c.card2.withValues(alpha: 0.75),
        splashColor: c.primary.withValues(alpha: 0.06),
        child: Container(
          padding: const EdgeInsets.all(AppSpacing.x14),
          decoration: BoxDecoration(
            border: Border(top: BorderSide(color: c.hairline)),
          ),
          child: Column(
            crossAxisAlignment: CrossAxisAlignment.start,
            children: [
              Row(
                children: [
                  Expanded(
                    child: Text(
                      mobileHeading,
                      style: context.text.bodyMedium!.copyWith(
                        color: c.textH,
                        fontWeight: FontWeight.w700,
                      ),
                    ),
                  ),
                  const Gap(AppSpacing.x8),
                  NodeAgreementStatusPill(a),
                ],
              ),
              const Gap(AppSpacing.x6),
              Text(
                tplTitle,
                style: context.text.bodyMedium!.copyWith(color: c.textH),
              ),
              const Gap(AppSpacing.x4),
              Text(
                mobileRunsLine,
                style: context.type.small,
              ),
              const Gap(AppSpacing.x4),
              Text(
                nodeAgreementConditionsSummary(context, a),
                style: context.type.small.copyWith(color: c.textB),
              ),
            ],
          ),
        ),
      ),
    );
  }

  @override
  Widget build(BuildContext context) {
    final c = context.colors;
    final l = context.l10n;
    final list = agreements;
    return Container(
      decoration: BoxDecoration(
        color: c.card,
        borderRadius: BorderRadius.circular(AppRadius.lg),
        border: Border.all(color: c.hairline),
      ),
      clipBehavior: Clip.antiAlias,
      child: Column(
        crossAxisAlignment: CrossAxisAlignment.stretch,
        children: [
          _headerBar(context),
          if (list == null && error == null)
            const Padding(
              padding: EdgeInsets.all(AppSpacing.x24),
              child:
                  ModuleStateView(kind: ModuleStateKind.loading, eyebrow: ''),
            )
          else if (error != null)
            Padding(
              padding: const EdgeInsets.all(AppSpacing.x16),
              child: EmbassyErrorNote(error!, onRetry: onRetry),
            )
          else if (list!.isEmpty)
            Padding(
              padding: const EdgeInsets.all(AppSpacing.x20),
              child: ModuleStateView(
                kind: ModuleStateKind.empty,
                eyebrow: l.embassyAgrTabAgreements,
                message: statusFilter.isEmpty
                    ? l.embassyAgrEmpty
                    : l.embassyNodeFilteredEmpty,
                showMark: false,
              ),
            )
          else
            LayoutBuilder(
              builder: (context, box) {
                final narrow = AppBreakpoints.isNarrow(box.maxWidth);
                if (narrow) {
                  return Column(
                    crossAxisAlignment: CrossAxisAlignment.stretch,
                    children: [
                      for (final a in list)
                        _mobileRow(context, a, a.id == selectedId),
                    ],
                  );
                }
                final headerStyle = context.type.small.copyWith(
                  fontWeight: FontWeight.w600,
                  color: c.textM,
                );
                return Column(
                  crossAxisAlignment: CrossAxisAlignment.stretch,
                  children: [
                    Container(
                      padding: const EdgeInsets.symmetric(
                        horizontal: AppSpacing.x16,
                        vertical: AppSpacing.x10,
                      ),
                      decoration: BoxDecoration(
                        border: Border(top: BorderSide(color: c.hairline)),
                      ),
                      child: Row(
                        children: [
                          Expanded(
                            flex: 15,
                            child: Text(
                              l.embassyAgrColAgreement,
                              style: headerStyle,
                            ),
                          ),
                          Expanded(
                            flex: 17,
                            child: Text(
                              l.embassyAgrColCounterparty,
                              style: headerStyle,
                            ),
                          ),
                          Expanded(
                            flex: 20,
                            child: Text(
                              l.embassyAgrColTemplate,
                              style: headerStyle,
                            ),
                          ),
                          Expanded(
                            flex: 14,
                            child: Text(
                              l.embassyAgrColRuns,
                              style: headerStyle,
                            ),
                          ),
                          Expanded(
                            flex: 21,
                            child: Text(
                              l.embassyAgrColConditions,
                              style: headerStyle,
                            ),
                          ),
                          Expanded(
                            flex: 13,
                            child: Align(
                              alignment: AlignmentDirectional.centerEnd,
                              child: Text(
                                l.embassyAgrColState,
                                style: headerStyle,
                              ),
                            ),
                          ),
                        ],
                      ),
                    ),
                    for (final a in list)
                      _desktopRow(context, a, a.id == selectedId),
                  ],
                );
              },
            ),
        ],
      ),
    );
  }
}

/// Fig 20 right detail inspector card for the currently selected agreement.
class NodeAgreementInspectorCard extends StatelessWidget {
  const NodeAgreementInspectorCard({
    super.key,
    required this.agreement,
    this.peersByWallet = const {},
    this.directoryByWallet = const {},
    this.templatesByHash = const {},
    this.reports = const [],
    this.localNodeLabel = '',
    this.isOfficer = false,
    this.busyAction = '',
    this.onReviewIncoming,
    this.onCancelMutual,
    this.onWithdraw,
    this.onOpenFullDetail,
  });

  final NodeAgreement agreement;
  final Map<String, NodePeer> peersByWallet;
  final Map<String, NodeDirectoryEntry> directoryByWallet;
  final Map<String, NodeTemplate> templatesByHash;
  final List<NodeInboundReport> reports;
  final String localNodeLabel;
  final bool isOfficer;
  final String busyAction;
  final VoidCallback? onReviewIncoming;
  final VoidCallback? onCancelMutual;
  final VoidCallback? onWithdraw;
  final VoidCallback? onOpenFullDetail;

  Widget _metaRow(BuildContext context, String label, String value) =>
      _InspectorRow(
        label: label,
        child: Padding(
          padding: const EdgeInsets.symmetric(vertical: AppSpacing.x2),
          child: Text(
            value,
            textAlign: TextAlign.end,
            maxLines: 2,
            overflow: TextOverflow.ellipsis,
            style: context.text.bodyMedium!.copyWith(
              color: context.colors.textH,
              fontWeight: FontWeight.w600,
            ),
          ),
        ),
      );

  Widget _txRow(String label, String txHash) => _InspectorRow(
        label: label,
        child: NodeAgreementTxLink(
          txHash: txHash,
          iconSlot: AppIconButtonSize.sm.box,
        ),
      );

  List<_TimelineItem> _timelineItems(BuildContext context) {
    final l = context.l10n;
    final matching = [
      for (final r in reports)
        if (r.agreementId.isNotEmpty &&
            (r.agreementId == agreement.id ||
                sameHex(r.agreementId, agreement.id)))
          r,
    ]..sort((a, b) {
        final at = a.receivedAt?.millisecondsSinceEpoch ?? 0;
        final bt = b.receivedAt?.millisecondsSinceEpoch ?? 0;
        return bt.compareTo(at);
      });

    if (matching.isNotEmpty) {
      return [
        for (final r in matching.take(6))
          _TimelineItem(
            title: r.isDisputed
                ? l.embassyAgrReportDisputed(nodeAgreementShortId(r.reportId))
                : r.isVerifiedWithViolations
                    ? l.embassyAgrReportViolations(
                        nodeAgreementShortId(r.reportId),
                      )
                    : l.embassyAgrReportVerified(
                        nodeAgreementShortId(r.reportId),
                      ),
            subtitle: r.summary.isNotEmpty
                ? r.summary
                : (r.hashesMatch == false
                    ? l.embassyAgrHashMismatchReceipt
                    : nodeAgreementFormatLabel(context, r.format)),
            dateLabel: formatNodeShortMonthDay(r.receivedAt),
            tone: r.isDisputed
                ? _TimelineTone.error
                : r.isVerifiedWithViolations
                    ? _TimelineTone.warn
                    : _TimelineTone.ok,
          ),
      ];
    }

    final events = <_TimelineItem>[
      if (agreement.cancelTx.isNotEmpty)
        _TimelineItem(
          title: l.embassyAgrTimelineCancelled,
          subtitle: shortAddress(agreement.cancelTx),
          dateLabel: formatNodeShortMonthDay(agreement.cancelWindowEndsAt),
          tone: _TimelineTone.error,
        ),
      if (agreement.decisionTx.isNotEmpty)
        _TimelineItem(
          title: l.embassyAgrTimelineAccepted,
          subtitle: shortAddress(agreement.decisionTx),
          dateLabel: formatNodeShortMonthDay(agreement.validFrom),
          tone: _TimelineTone.ok,
        ),
      if (agreement.proposeTx.isNotEmpty)
        _TimelineItem(
          title: l.embassyAgrTimelineProposed,
          subtitle: shortAddress(agreement.proposeTx),
          dateLabel: formatNodeShortMonthDay(
            agreement.proposedAt ?? agreement.validFrom,
          ),
          tone: _TimelineTone.ok,
        ),
    ];
    return events;
  }

  @override
  Widget build(BuildContext context) {
    final c = context.colors;
    final l = context.l10n;
    final a = agreement;
    final tpl = nodeResolveTemplate(a, templatesByHash);
    final tplName = tpl != null && tpl.name.isNotEmpty
        ? tpl.name
        : (a.templateName.isNotEmpty
            ? a.templateName
            : shortAddress(a.templateHash));
    final selfBase = localNodeLabel.isNotEmpty
        ? localNodeLabel
        : shortAddress(a.isRequester ? a.requester : a.provider);
    final requesterBase = a.isRequester
        ? l.embassyAgrYouSuffix(selfBase)
        : nodeResolvePeerLabel(
            a.requester.isNotEmpty ? a.requester : a.counterparty,
            fallbackName: a.requesterName.isNotEmpty
                ? a.requesterName
                : a.counterpartyName,
            peers: peersByWallet,
            directory: directoryByWallet,
          );
    final providerBase = a.isProvider
        ? l.embassyAgrYouSuffix(selfBase)
        : nodeResolvePeerLabel(
            a.provider.isNotEmpty ? a.provider : a.counterparty,
            fallbackName:
                a.providerName.isNotEmpty ? a.providerName : a.counterpartyName,
            peers: peersByWallet,
            directory: directoryByWallet,
          );
    final timeline = _timelineItems(context);

    final actions = <Widget>[
      if (isOfficer &&
          a.isProvider &&
          a.chainProposed &&
          !a.suspended &&
          onReviewIncoming != null)
        PrimaryButton(
          label: l.embassyAgrReviewDecide,
          size: AppButtonSize.compact,
          onPressed: onReviewIncoming,
        ),
      if (isOfficer && a.canRequestCancel && onCancelMutual != null)
        SecondaryButton(
          label: l.embassyAgrCancelMutual,
          color: c.error,
          size: AppButtonSize.compact,
          isLoading: busyAction == 'request_cancellation',
          onPressed: busyAction.isEmpty ? onCancelMutual : null,
        ),
      if (isOfficer && a.canWithdraw && onWithdraw != null)
        SecondaryButton(
          label: l.embassyAgrWithdraw,
          size: AppButtonSize.compact,
          isLoading: busyAction == 'withdraw',
          onPressed: busyAction.isEmpty ? onWithdraw : null,
        ),
    ];

    final headingTitle = '${nodeAgreementShortId(a.id)} · $tplName';
    final headingStyle = context.text.titleMedium!.copyWith(
      color: c.textH,
      fontWeight: FontWeight.w700,
    );
    // Centres the title's first line on the button beside it.
    final headingInset = math.max(
      0.0,
      (AppIconButtonSize.sm.box - _lineHeight(context, headingStyle)) / 2,
    );

    return NodePanel(
      child: Column(
        crossAxisAlignment: CrossAxisAlignment.stretch,
        children: [
          Row(
            crossAxisAlignment: CrossAxisAlignment.start,
            children: [
              Expanded(
                child: Padding(
                  padding: EdgeInsets.only(top: headingInset),
                  child: Text(headingTitle, style: headingStyle),
                ),
              ),
              if (onOpenFullDetail != null) ...[
                const Gap(AppSpacing.x8),
                AppIconButton(
                  icon: LineIconGlyph.externalLink,
                  size: AppIconButtonSize.sm,
                  tooltip: l.embassyAgrOpenFullDetail,
                  onPressed: onOpenFullDetail,
                ),
              ],
            ],
          ),
          const Gap(AppSpacing.x12),
          _metaRow(context, l.embassyAgrProposer, requesterBase),
          _metaRow(context, l.embassyAgrProviderLabel, providerBase),
          _metaRow(
            context,
            l.embassyAgrValidity,
            l.embassyAgrUntil(
              formatNodeIsoDate(nodeValidUntilDay(a.validUntil)),
            ),
          ),
          _metaRow(
            context,
            l.embassyAgrSignMaxRuns,
            l.embassyAgrMaxRunsUsed(a.maxRuns, a.runsConfirmed),
          ),
          const Gap(AppSpacing.x12),
          Divider(height: 1, color: c.hairline),
          const Gap(AppSpacing.x16),
          Text(l.embassyAgrOnMonad, style: context.type.monoCaps),
          const Gap(AppSpacing.x8),
          if (a.proposeTx.isNotEmpty)
            _txRow(l.embassyAgrTxProposed, a.proposeTx),
          if (a.decisionTx.isNotEmpty)
            _txRow(
              a.effectiveStatus == 'rejected'
                  ? l.embassyAgrTxDecision
                  : l.embassyAgrTxAccepted,
              a.decisionTx,
            ),
          if (a.cancelTx.isNotEmpty)
            _txRow(l.embassyAgrTxCancelled, a.cancelTx),
          NodeHashCopyRow(
            label: l.embassyAgrTemplateHash,
            hash: a.templateHash,
          ),
          NodeHashCopyRow(
            label: l.embassyAgrTermsHashCode,
            hash: a.termsHash,
          ),
          if (a.hasTermsMismatch) ...[
            const Gap(AppSpacing.x12),
            InlineNote(
              a.termsMismatch.isNotEmpty
                  ? l.embassyAgrMismatch(a.termsMismatch)
                  : l.embassyAgrTermsNotVerified,
              tone: NoteTone.error,
            ),
          ],
          if (a.cancelRequestedBy.isNotEmpty) ...[
            const Gap(AppSpacing.x12),
            InlineNote(
              l.embassyAgrCancelPending(
                a.cancelRequestedBy.map(shortAddress).join(', '),
                nodeDate(context, a.cancelWindowEndsAt),
              ),
              tone: NoteTone.warn,
            ),
          ],
          const Gap(AppSpacing.x12),
          Divider(height: 1, color: c.hairline),
          const Gap(AppSpacing.x16),
          if (timeline.isEmpty)
            Text(l.embassyAgrTimelineEmpty, style: context.type.small)
          else
            Column(
              crossAxisAlignment: CrossAxisAlignment.stretch,
              children: [
                for (var i = 0; i < timeline.length; i++)
                  _TimelineRow(
                    item: timeline[i],
                    hasNext: i < timeline.length - 1,
                  ),
              ],
            ),
          if (actions.isNotEmpty) ...[
            const Gap(AppSpacing.x16),
            Wrap(
              spacing: AppSpacing.x10,
              runSpacing: AppSpacing.x8,
              children: actions,
            ),
          ],
          if (onOpenFullDetail != null)
            Align(
              alignment: Alignment.centerLeft,
              child: TextLinkButton(
                label: l.embassyAgrOpenFullDetail,
                flush: true,
                onPressed: onOpenFullDetail,
              ),
            ),
        ],
      ),
    );
  }
}

enum _TimelineTone { ok, warn, error }

class _TimelineItem {
  const _TimelineItem({
    required this.title,
    required this.subtitle,
    required this.dateLabel,
    required this.tone,
  });

  final String title;
  final String subtitle;
  final String dateLabel;
  final _TimelineTone tone;
}

class _TimelineRow extends StatelessWidget {
  const _TimelineRow({required this.item, required this.hasNext});
  final _TimelineItem item;
  final bool hasNext;

  @override
  Widget build(BuildContext context) {
    final c = context.colors;
    final (glyph, color) = switch (item.tone) {
      _TimelineTone.ok => (LineIconGlyph.checkCircle, c.success),
      _TimelineTone.warn => (LineIconGlyph.alertCircle, c.warning),
      _TimelineTone.error => (LineIconGlyph.alert, c.error),
    };
    final titleStyle = context.text.bodyMedium!.copyWith(
      color: c.textH,
      fontWeight: FontWeight.w600,
    );
    // The icon and the date centre on the title's first line.
    final line = _lineHeight(context, titleStyle);
    return IntrinsicHeight(
      child: Row(
        crossAxisAlignment: CrossAxisAlignment.stretch,
        children: [
          Column(
            children: [
              SizedBox(
                height: line,
                child: Center(child: LineIcon(glyph, size: 17, color: color)),
              ),
              if (hasNext)
                Expanded(
                  child: Container(
                    width: AppSpacing.x1,
                    margin: const EdgeInsets.symmetric(vertical: AppSpacing.x4),
                    color: c.hairline,
                  ),
                ),
            ],
          ),
          const Gap(AppSpacing.x12),
          Expanded(
            child: Padding(
              padding: EdgeInsets.only(bottom: hasNext ? AppSpacing.x14 : 0),
              child: Row(
                crossAxisAlignment: CrossAxisAlignment.start,
                children: [
                  Expanded(
                    child: Column(
                      crossAxisAlignment: CrossAxisAlignment.start,
                      children: [
                        Text(
                          item.title,
                          style: titleStyle,
                        ),
                        if (item.subtitle.isNotEmpty) ...[
                          const Gap(AppSpacing.x2),
                          Text(
                            item.subtitle,
                            style: context.type.small,
                          ),
                        ],
                      ],
                    ),
                  ),
                  const Gap(AppSpacing.x8),
                  SizedBox(
                    height: line,
                    child: Center(
                      child:
                          Text(item.dateLabel, style: context.type.monoSmall),
                    ),
                  ),
                ],
              ),
            ),
          ),
        ],
      ),
    );
  }
}

class NodeAgreementRow extends StatelessWidget {
  const NodeAgreementRow({super.key, required this.agreement, this.onTap});
  final NodeAgreement agreement;
  final VoidCallback? onTap;

  @override
  Widget build(BuildContext context) {
    final l = context.l10n;
    final a = agreement;
    final side =
        a.isProvider ? l.embassyAgrRoleProvider : l.embassyAgrRoleRequester;
    return ListRow(
      adaptiveTrailing: true,
      title: shortAddress(a.counterparty),
      subtitle: [
        side,
        l.embassyAgrRuns(a.runsConfirmed, a.maxRuns),
        l.embassyAgrUntil(nodeDate(context, nodeValidUntilDay(a.validUntil))),
      ].join(' · '),
      trailing: NodeAgreementStatusPill(a),
      onTap: onTap,
    );
  }
}

List<String> _csv(String v) => [
      for (final p in v.split(','))
        if (p.trim().isNotEmpty) p.trim(),
    ];

/// Edits [NodeConditions]; every change is reported whole.
class NodeConditionsEditor extends StatefulWidget {
  const NodeConditionsEditor({
    super.key,
    required this.value,
    required this.onChanged,
  });
  final NodeConditions value;
  final ValueChanged<NodeConditions> onChanged;

  @override
  State<NodeConditionsEditor> createState() => _NodeConditionsEditorState();
}

class _NodeConditionsEditorState extends State<NodeConditionsEditor> {
  late final _maxBytes =
      TextEditingController(text: '${widget.value.maxBytes}');
  late final _forbidden =
      TextEditingController(text: widget.value.forbiddenFields.join(', '));
  late final _minGroup = TextEditingController(
    text: widget.value.minGroupSize > 0 ? '${widget.value.minGroupSize}' : '',
  );
  late final _tools =
      TextEditingController(text: widget.value.requiredTools.join(', '));

  @override
  void dispose() {
    _maxBytes.dispose();
    _forbidden.dispose();
    _minGroup.dispose();
    _tools.dispose();
    super.dispose();
  }

  void _texts() => widget.onChanged(
        widget.value.copyWith(
          maxBytes: int.tryParse(_maxBytes.text.trim()) ?? 0,
          forbiddenFields: _csv(_forbidden.text),
          minGroupSize: int.tryParse(_minGroup.text.trim()) ?? 0,
          requiredTools: _csv(_tools.text),
        ),
      );

  Widget _toggle(String label, bool v, NodeConditions Function(bool) set) =>
      Padding(
        padding: const EdgeInsets.only(bottom: AppSpacing.x8),
        child: Row(
          children: [
            Expanded(child: Text(label)),
            ToggleSwitch(
              value: v,
              semanticLabel: label,
              onChanged: (b) => widget.onChanged(set(b)),
            ),
          ],
        ),
      );

  @override
  Widget build(BuildContext context) {
    final l = context.l10n;
    final c = widget.value;
    return Column(
      crossAxisAlignment: CrossAxisAlignment.stretch,
      children: [
        _toggle(l.embassyCondNoPii, c.noPii, (b) => c.copyWith(noPii: b)),
        _toggle(
          l.embassyCondLocalLlm,
          c.localLlmOnly,
          (b) => c.copyWith(localLlmOnly: b, cloudLlm: b ? false : null),
        ),
        _toggle(
          l.embassyCondCloud,
          c.cloudLlm,
          (b) => c.copyWith(cloudLlm: b, localLlmOnly: b ? false : null),
        ),
        _toggle(
          l.embassyCondHuman,
          c.humanApproval,
          (b) => c.copyWith(humanApproval: b),
        ),
        AppTextField(
          controller: _maxBytes,
          label: l.embassyCondMaxBytes,
          keyboardType: TextInputType.number,
          onChanged: (_) => _texts(),
        ),
        const Gap(AppSpacing.x12),
        AppTextField(
          controller: _forbidden,
          label: l.embassyCondForbidden,
          onChanged: (_) => _texts(),
        ),
        const Gap(AppSpacing.x12),
        AppTextField(
          controller: _minGroup,
          label: l.embassyCondMinGroup,
          keyboardType: TextInputType.number,
          onChanged: (_) => _texts(),
        ),
        const Gap(AppSpacing.x12),
        AppTextField(
          controller: _tools,
          label: l.embassyCondTools,
          onChanged: (_) => _texts(),
        ),
      ],
    );
  }
}

String nodeDraftCheckLabel(BuildContext context, String key) {
  final l = context.l10n;
  return switch (key) {
    'terms_hash' => l.embassyCheckTermsHash,
    'signed_terms' => l.embassyCheckSignedTerms,
    'template' => l.embassyCheckTemplate,
    'provider' => l.embassyCheckProvider,
    'max_runs' => l.embassyCheckMaxRuns,
    'valid_until' => l.embassyCheckValidUntil,
    'digest' => l.embassyCheckDigest,
    _ => key,
  };
}

class NodeDraftChecks extends StatelessWidget {
  const NodeDraftChecks({super.key, required this.checks});
  final List<DraftCheck> checks;

  @override
  Widget build(BuildContext context) {
    final c = context.colors;
    return Column(
      crossAxisAlignment: CrossAxisAlignment.stretch,
      children: [
        for (final k in checks)
          ListRow(
            adaptiveTrailing: true,
            leading: LineIcon(
              k.ok ? LineIconGlyph.check : LineIconGlyph.close,
              color: k.ok ? c.success : c.error,
              size: 16,
            ),
            title: nodeDraftCheckLabel(context, k.key),
          ),
      ],
    );
  }
}

/// The conditions as read-only rows.
List<(String, Widget)> nodeConditionRows(
  BuildContext context,
  NodeConditions c,
) {
  final l = context.l10n;
  String yes(bool b) => b ? l.embassyYes : l.embassyNo;
  return [
    (l.embassyCondNoPii, Text(yes(c.noPii))),
    (l.embassyCondLocalLlm, Text(yes(c.localLlmOnly))),
    (l.embassyCondCloud, Text(yes(c.cloudLlm))),
    (l.embassyCondHuman, Text(yes(c.humanApproval))),
    (l.embassyCondMaxBytes, Text(c.maxBytes.toString())),
    if (c.forbiddenFields.isNotEmpty)
      (l.embassyCondForbidden, Text(c.forbiddenFields.join(', '))),
    if (c.minGroupSize > 0)
      (l.embassyCondMinGroup, Text(c.minGroupSize.toString())),
    if (c.requiredTools.isNotEmpty)
      (l.embassyCondTools, Text(c.requiredTools.join(', '))),
  ];
}

String nodeDecisionLabel(BuildContext context, String decision) {
  final l = context.l10n;
  return switch (decision) {
    'accept' => l.embassyAgrAccept,
    'reject' => l.embassyAgrReject,
    'change_request' => l.embassyAgrChange,
    'withdraw' => l.embassyAgrWithdraw,
    'request_cancellation' => l.embassyAgrRequestCancel,
    _ => decision,
  };
}

/// The two-step Officer decision: ask the node for the AgreementDecision,
/// check it names this agreement and these terms, let the wallet sign it
/// in the review sheet, send the signature. Returns the updated agreement,
/// or null (cancelled, or [onError] was called).
///
/// The review opens as a dialog; a caller that is a dialog itself passes
/// [sign] to show it as its own step instead (null when cancelled).
Future<NodeAgreement?> runNodeDecision(
  BuildContext context, {
  required NodeAgreement agreement,
  required String decision,
  String reason = '',
  Map<String, dynamic>? change,
  required ValueChanged<NodeError> onError,
  Future<String?> Function(NodeTypedData data)? sign,
}) async {
  final scope = NodeScope.of(context);
  final api = scope.session.api;
  final generation = scope.session.chatGeneration;
  final step = await api.decideAgreement(
    agreement.id,
    decision,
    reason: reason,
    change: change,
  );
  if (!step.ok) {
    onError(step.error!);
    return null;
  }
  if (step.data!.agreement != null) return step.data!.agreement;
  final ch = step.data!.challenge!;
  final td = ch.typedData;
  if (td == null) {
    onError(const NodeError(status: 200, code: NodeApi.badResponse));
    return null;
  }
  // The message must name exactly this agreement and these terms, and the
  // node's two digests must be the same one.
  if ((ch.digest.isNotEmpty && !sameHex(ch.digest, td.serverDigest)) ||
      !sameHex('${td.message['agreementId'] ?? ''}', agreement.id) ||
      !sameHex('${td.message['termsHash'] ?? ''}', agreement.termsHash)) {
    onError(const NodeError(status: 0, code: NodeLocalError.digestMismatch));
    return null;
  }
  if (!context.mounted || generation != scope.session.chatGeneration) {
    return null;
  }
  final l = context.l10n;
  final names = NodeNames.of(context);
  final template = names.template(
    templateHash: agreement.templateHash,
    agreementId: agreement.id,
  );
  final sig = await (sign != null
      ? sign(td)
      : signNodeTypedData(
          context,
          data: td,
          wallet: scope.session.wallet,
          signer: scope.session.address,
          what: nodeDecisionLabel(context, decision),
          summary: [
            (
              l.embassyAgrCounterparty,
              names.peer(
                agreement.counterparty,
                fallbackName: agreement.counterpartyName,
              ),
            ),
            if (template.isNotEmpty) (l.embassyAgrTemplate, template),
          ],
        ));
  if (sig == null ||
      !context.mounted ||
      generation != scope.session.chatGeneration) {
    return null;
  }
  final done = await api.decideAgreement(
    agreement.id,
    decision,
    officerSig: sig,
    deadline: ch.deadline,
    reason: reason,
    change: change,
  );
  if (!done.ok) {
    onError(done.error!);
    return null;
  }
  return done.data!.agreement ?? agreement;
}
