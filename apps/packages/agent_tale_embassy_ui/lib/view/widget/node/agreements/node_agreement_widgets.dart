// Agreement pieces of the node app (F-UI-09..11): status, lifecycle bar,
// Fig 20 table & inspector card, conditions editor, propose review checks,
// and the signed Officer decision (the node returns typed data, the wallet
// signs it here).
import 'package:agent_tale_core/agent_tale_core.dart';
import 'package:agent_tale_core/widgets/app_pressable.dart';
import 'package:flutter/material.dart';
import 'package:flutter/services.dart';
import 'package:intl/intl.dart';
import 'package:url_launcher/url_launcher.dart';

import '../../../../model/node/node_delivery_models.dart';
import '../../../../model/node/node_fed_models.dart';
import '../../../../model/node/node_models.dart';
import '../../../../model/node/node_typed_data.dart';
import '../../../../service/node/node_api.dart';
import '../../../../service/node/node_api_fed.dart';
import '../../../../service/node/node_session.dart';
import '../common/embassy_error_note.dart';
import '../common/node_design.dart';
import '../common/node_expandable_section.dart';
import '../common/node_names.dart';
import '../common/sign_summary_sheet.dart';
import '../shell/node_role_labels.dart';
import '../shell/node_scope.dart';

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

/// The last valid day with its year, e.g. `Jan 25, 2027`.
String nodeAgreementEndDate(BuildContext context, NodeAgreement a) {
  final day = nodeValidUntilDay(a.validUntil);
  return day == null
      ? '—'
      : MaterialLocalizations.of(context).formatShortDate(day);
}

/// True when this node's officer is the one the agreement waits for.
bool nodeAgreementNeedsDecision(NodeAgreement a, {required bool isOfficer}) =>
    isOfficer && a.isProvider && a.chainProposed && !a.suspended;

/// Agreements waiting for the officer first; the rest keep the node's order.
List<NodeAgreement> nodeAgreementsByUrgency(
  List<NodeAgreement> list, {
  required bool isOfficer,
}) {
  bool waits(NodeAgreement a) =>
      nodeAgreementNeedsDecision(a, isOfficer: isOfficer);
  return [...list.where(waits), ...list.where((a) => !waits(a))];
}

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

/// The same rules as icons for a tight card: each one says what it means on
/// hover, tap or Enter. Where someone is about to sign, use the words instead.
class NodeConditionIcons extends StatelessWidget {
  const NodeConditionIcons(this.conditions, {super.key});
  final NodeConditions conditions;

  @override
  Widget build(BuildContext context) {
    final l = context.l10n;
    final c = conditions;
    return Wrap(
      spacing: AppSpacing.x4,
      children: [
        if (c.localLlmOnly)
          _ConditionIcon(
            LineIconGlyph.cloudOff,
            l.embassyAgrCondLocalShort,
            l.embassyProposeLocalLlmDesc,
          )
        else if (c.cloudLlm)
          _ConditionIcon(LineIconGlyph.cloud, l.embassyAgrCondCloudShort),
        if (c.humanApproval)
          _ConditionIcon(
            LineIconGlyph.userCheck,
            l.embassyAgrCondApprovalShort,
            l.embassyProposeHumanApprovalDesc,
          ),
        if (c.noPii)
          _ConditionIcon(
            LineIconGlyph.eyeOff,
            l.embassyAgrCondNoPiiShort,
            l.embassyProposeFilterPiiDesc,
          ),
      ],
    );
  }
}

class _ConditionIcon extends StatefulWidget {
  const _ConditionIcon(this.glyph, this.title, [this.detail = '']);
  final LineIconGlyph glyph;
  final String title;
  final String detail;

  @override
  State<_ConditionIcon> createState() => _ConditionIconState();
}

class _ConditionIconState extends State<_ConditionIcon> {
  final _tip = GlobalKey<TooltipState>();

  @override
  Widget build(BuildContext context) {
    final message = [
      widget.title,
      if (widget.detail.isNotEmpty) widget.detail,
    ].join('\n');
    return Tooltip(
      key: _tip,
      message: message,
      margin: const EdgeInsets.symmetric(horizontal: AppSpacing.x16),
      // The pressable below opens it, for touch and keyboard alike.
      triggerMode: TooltipTriggerMode.manual,
      showDuration: AppAnimations.snackBarLong,
      excludeFromSemantics: true,
      child: AppPressable(
        onTap: () => _tip.currentState?.ensureTooltipVisible(),
        radius: AppRadius.xs,
        ringGap: 0,
        semanticLabel: message,
        builder: (context, hovered) => SizedBox.square(
          dimension: AppIconButtonSize.sm.box,
          // Flush with the values above, which end on the card's edge.
          child: Align(
            alignment: AlignmentDirectional.centerEnd,
            child:
                LineIcon(widget.glyph, size: 18, color: context.colors.textH),
          ),
        ),
      ),
    );
  }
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

/// The report's name without its version, as lists and headings show it.
String nodeAgreementReportName(
  NodeAgreement agreement,
  NodeTemplate? template,
) {
  if (template != null && template.name.isNotEmpty) return template.name;
  if (agreement.templateName.isNotEmpty) return agreement.templateName;
  return agreement.templateHash.isEmpty
      ? '—'
      : shortAddress(agreement.templateHash);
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
  const NodeAgreementStatusPill(
    this.agreement, {
    super.key,
    this.needsDecision = false,
  });
  final NodeAgreement agreement;

  /// Says that the reader has to decide, in place of the plain state.
  final bool needsDecision;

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
          : needsDecision
              ? context.l10n.embassyAgrNeedsDecision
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
  const NodeHashCopyRow({super.key, required this.label, required this.hash});
  final String label;
  final String hash;

  Future<void> _copy(BuildContext context) async {
    if (hash.isEmpty) return;
    await Clipboard.setData(ClipboardData(text: hash));
    if (!context.mounted) return;
    AppSnackBar.success(context, context.l10n.embassyAgrCopied);
  }

  @override
  Widget build(BuildContext context) {
    final c = context.colors;
    final l = context.l10n;
    final display = hash.isEmpty ? '—' : nodeAgreementShortId(hash);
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
  const _InspectorRow({
    required this.label,
    required this.child,
  });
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

/// Agreements table card: count and status filter, then report, usage, end
/// date and state. Ids, hashes and conditions live in the inspector card.
/// Narrow boxes stack the same facts.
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
    this.isOfficer = false,
    this.filtered = false,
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
  final bool isOfficer;

  /// A filter narrows the list, so an empty one is only an empty selection.
  final bool filtered;
  final NodeError? error;
  final VoidCallback? onRetry;

  Widget _headerBar(BuildContext context) {
    final l = context.l10n;
    final c = context.colors;
    final scale = MediaQuery.textScalerOf(context).scale(1);
    return Padding(
      padding: const EdgeInsets.symmetric(
        horizontal: AppSpacing.x20,
        vertical: AppSpacing.x12,
      ),
      // One line, also on phones; larger text drops the filter below.
      child: Wrap(
        alignment: WrapAlignment.spaceBetween,
        crossAxisAlignment: WrapCrossAlignment.center,
        spacing: AppSpacing.x12,
        runSpacing: AppSpacing.x8,
        children: [
          Text(
            l.embassyAgrCount(agreements?.length ?? 0),
            style: context.text.titleSmall!.copyWith(
              color: c.textH,
              fontWeight: FontWeight.w700,
            ),
          ),
          Row(
            mainAxisSize: MainAxisSize.min,
            children: [
              ExcludeSemantics(
                child: Text(
                  l.embassyAgrFilterStatus,
                  style: context.type.small,
                ),
              ),
              const Gap(AppSpacing.x10),
              Flexible(
                child: ConstrainedBox(
                  constraints: BoxConstraints(
                    maxWidth: AppSizing.rowSelect * scale,
                  ),
                  child: Semantics(
                    label: l.embassyAgrFilterStatus,
                    child: AppDropdown<String>(
                      value: statusFilter,
                      items: [
                        AppDropdownItem('', l.embassyAgrFilterAll),
                        for (final s in kAgreementStatuses)
                          AppDropdownItem(
                            s,
                            nodeAgreementStatusLabel(context, s),
                          ),
                      ],
                      onChanged: (v) => onStatusChanged(v ?? ''),
                    ),
                  ),
                ),
              ),
            ],
          ),
        ],
      ),
    );
  }

  /// Nothing in the chosen state: says so and offers the whole list.
  Widget _filteredEmpty(BuildContext context) {
    final l = context.l10n;
    final c = context.colors;
    return Container(
      padding: const EdgeInsets.symmetric(
        horizontal: AppSpacing.x20,
        vertical: AppSpacing.x48,
      ),
      decoration: BoxDecoration(
        border: Border(top: BorderSide(color: c.hairline)),
      ),
      child: Column(
        children: [
          Text(
            l.embassyAgrFilteredEmpty,
            textAlign: TextAlign.center,
            style: context.text.titleSmall!.copyWith(
              color: c.textH,
              fontWeight: FontWeight.w600,
            ),
          ),
          const Gap(AppSpacing.x12),
          TextLinkButton(
            label: l.embassyAgrShowAll,
            onPressed: () => onStatusChanged(''),
          ),
        ],
      ),
    );
  }

  /// Column widths of the header and the rows.
  static const _flex = (report: 40, usage: 14, ends: 19, state: 27);

  Widget _row(
    BuildContext context,
    NodeAgreement a, {
    required bool selected,
    required bool narrow,
  }) {
    final c = context.colors;
    final partner = nodeResolvePeerLabel(
      a.counterparty,
      fallbackName: a.counterpartyName,
      peers: peersByWallet,
      directory: directoryByWallet,
    );
    final runs = '${a.runsConfirmed} / ${a.maxRuns}';
    final ends = nodeAgreementEndDate(context, a);
    final body = context.text.bodyMedium!.copyWith(color: c.textB);
    final quiet = context.type.small;
    final report = Column(
      crossAxisAlignment: CrossAxisAlignment.start,
      children: [
        Text(
          nodeAgreementReportName(a, nodeResolveTemplate(a, templatesByHash)),
          style: body.copyWith(color: c.textH, fontWeight: FontWeight.w600),
        ),
        const Gap(AppSpacing.x2),
        Text(partner, style: quiet),
        if (narrow) Text([runs, ends].join(' · '), style: quiet),
      ],
    );
    final state = NodeAgreementStatusPill(
      a,
      needsDecision: nodeAgreementNeedsDecision(a, isOfficer: isOfficer),
    );
    final chevron = LineIcon(
      LineIconGlyph.chevronRight,
      size: AppSpacing.x16,
      color: c.textM,
    );

    return Semantics(
      button: true,
      selected: selected,
      child: Material(
        color: selected ? c.card2 : c.card,
        child: InkWell(
          onTap: () => onSelect(a),
          hoverColor: c.card2.withValues(alpha: 0.55),
          focusColor: c.card2.withValues(alpha: 0.65),
          highlightColor: c.card2.withValues(alpha: 0.75),
          splashColor: c.primary.withValues(alpha: 0.06),
          child: Container(
            padding: const EdgeInsets.symmetric(
              horizontal: AppSpacing.x20,
              vertical: AppSpacing.x16,
            ),
            decoration: BoxDecoration(
              border: Border(top: BorderSide(color: c.hairline)),
            ),
            child: narrow
                ? Row(
                    children: [
                      Expanded(
                        child: Column(
                          crossAxisAlignment: CrossAxisAlignment.start,
                          children: [report, const Gap(AppSpacing.x6), state],
                        ),
                      ),
                      const Gap(AppSpacing.x8),
                      chevron,
                    ],
                  )
                : _columns(
                    report: report,
                    usage: Text(runs, style: body),
                    ends: Text(ends, style: body),
                    state: state,
                    end: chevron,
                  ),
          ),
        ),
      ),
    );
  }

  Widget _columns({
    required Widget report,
    required Widget usage,
    required Widget ends,
    required Widget state,
    Widget? end,
  }) {
    Widget cell(int flex, Widget child) => Expanded(
          flex: flex,
          child: Padding(
            padding: const EdgeInsets.only(right: AppSpacing.x10),
            child: Align(
              alignment: AlignmentDirectional.centerStart,
              heightFactor: 1,
              child: child,
            ),
          ),
        );
    return Row(
      children: [
        cell(_flex.report, report),
        cell(_flex.usage, usage),
        cell(_flex.ends, ends),
        cell(_flex.state, state),
        SizedBox(width: AppSpacing.x16, child: end),
      ],
    );
  }

  Widget _columnHeader(BuildContext context) {
    final l = context.l10n;
    final c = context.colors;
    final style = context.type.small.copyWith(
      fontWeight: FontWeight.w600,
      color: c.textM,
    );
    return Container(
      padding: const EdgeInsets.symmetric(
        horizontal: AppSpacing.x20,
        vertical: AppSpacing.x10,
      ),
      decoration: BoxDecoration(
        border: Border(top: BorderSide(color: c.hairline)),
      ),
      child: _columns(
        report: Text(l.embassyAgrColReport, style: style),
        usage: Text(l.embassyAgrColUsage, style: style),
        ends: Text(l.embassyAgrColEnds, style: style),
        state: Text(l.embassyAgrColState, style: style),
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
      ),
      // Over the rows, whose fill would cover it in the rounded corners.
      foregroundDecoration: BoxDecoration(
        borderRadius: BorderRadius.circular(AppRadius.lg),
        border: Border.all(color: c.hairline),
      ),
      clipBehavior: Clip.antiAlias,
      child: Column(
        crossAxisAlignment: CrossAxisAlignment.stretch,
        children: [
          _headerBar(context),
          if (error != null)
            Padding(
              padding: const EdgeInsets.all(AppSpacing.x16),
              child: EmbassyErrorNote(error!, onRetry: onRetry),
            )
          else if (list != null && list.isEmpty && !filtered)
            Padding(
              padding: const EdgeInsets.all(AppSpacing.x20),
              child: ModuleStateView(
                kind: ModuleStateKind.empty,
                eyebrow: l.embassyAgrTabAgreements,
                message: l.embassyAgrEmpty,
                showMark: false,
              ),
            )
          else
            LayoutBuilder(
              builder: (context, box) {
                final narrow = AppBreakpoints.isMobile(
                  box.maxWidth / MediaQuery.textScalerOf(context).scale(1),
                );
                return Column(
                  crossAxisAlignment: CrossAxisAlignment.stretch,
                  children: [
                    if (!narrow) _columnHeader(context),
                    if (list == null)
                      const Padding(
                        padding: EdgeInsets.all(AppSpacing.x24),
                        child: ModuleStateView(
                          kind: ModuleStateKind.loading,
                          eyebrow: '',
                        ),
                      )
                    else if (list.isEmpty)
                      _filteredEmpty(context)
                    else
                      for (final a in list)
                        _row(
                          context,
                          a,
                          selected: a.id == selectedId,
                          narrow: narrow,
                        ),
                  ],
                );
              },
            ),
        ],
      ),
    );
  }
}

/// Width of the detail card beside the list.
const double kNodeAgreementCardWidth = 380;

/// Holds the place of [NodeAgreementInspectorCard] while the filter matches
/// nothing or the list loads, so the list keeps its width.
class NodeAgreementInspectorPlaceholder extends StatelessWidget {
  const NodeAgreementInspectorPlaceholder({super.key, this.loading = false});

  /// Keeps the frame without the text.
  final bool loading;

  static const _minHeight = 200.0;

  @override
  Widget build(BuildContext context) => NodePanel(
        child: ConstrainedBox(
          constraints: const BoxConstraints(minHeight: _minHeight),
          child: Center(
            child: loading
                ? null
                : Text(
                    context.l10n.embassyAgrNoneSelected,
                    textAlign: TextAlign.center,
                    style: context.type.small,
                  ),
          ),
        ),
      );
}

/// Detail card of the selected agreement: what it is, what to do, then the
/// facts and the actions; ids, hashes and transactions stay behind Technical
/// details, the strip at the bottom of the card.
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

  Widget _metaRow(
    BuildContext context,
    String label,
    String value,
  ) =>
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

  /// The latest reports that arrived under this agreement.
  List<_TimelineItem> _reportItems(BuildContext context) {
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
          dateLabel: r.receivedAt == null
              ? '—'
              : DateFormat.Md(
                  context.l10n.localeName,
                ).format(r.receivedAt!.toLocal()),
          tone: r.isDisputed
              ? _TimelineTone.error
              : r.isVerifiedWithViolations
                  ? _TimelineTone.warn
                  : _TimelineTone.ok,
        ),
    ];
  }

  @override
  Widget build(BuildContext context) {
    final c = context.colors;
    final l = context.l10n;
    final a = agreement;
    final tpl = nodeResolveTemplate(a, templatesByHash);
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
    final received = _reportItems(context);
    final needsDecision = nodeAgreementNeedsDecision(a, isOfficer: isOfficer);

    final notes = <Widget>[
      if (a.suspended)
        InlineNote(l.embassyAgrSuspendedNote, tone: NoteTone.error),
      if (a.hasTermsMismatch)
        InlineNote(
          a.termsMismatch.isNotEmpty
              ? l.embassyAgrMismatch(a.termsMismatch)
              : l.embassyAgrTermsNotVerified,
          tone: NoteTone.error,
        ),
      if (a.cancelRequestedBy.isNotEmpty)
        InlineNote(
          l.embassyAgrCancelPending(
            a.cancelRequestedBy.map(shortAddress).join(', '),
            nodeDate(context, a.cancelWindowEndsAt),
          ),
          tone: NoteTone.warn,
        ),
    ];

    final secondary = <Widget>[
      if (isOfficer && a.canRequestCancel && onCancelMutual != null)
        TextLinkButton(
          label: l.embassyAgrCancelMutual,
          destructive: true,
          isLoading: busyAction == 'request_cancellation',
          onPressed: busyAction.isEmpty ? onCancelMutual : null,
        ),
      if (isOfficer && a.canWithdraw && onWithdraw != null)
        DestructiveButton(
          label: l.embassyAgrWithdraw,
          size: AppButtonSize.compact,
          isLoading: busyAction == 'withdraw',
          onPressed: busyAction.isEmpty ? onWithdraw : null,
        ),
    ];

    return NodePanel(
      footer: NodeExpandableSection.footer(
        label: l.embassyTechnicalDetails,
        child: Column(
          crossAxisAlignment: CrossAxisAlignment.stretch,
          children: [
            NodeHashCopyRow(label: l.embassyAgrIdLabel, hash: a.id),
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
              label: l.embassyAgrTemplateHashLabel,
              hash: a.templateHash,
            ),
            NodeHashCopyRow(
              label: l.embassyAgrTermsHashLabel,
              hash: a.termsHash,
            ),
          ],
        ),
      ),
      child: Column(
        crossAxisAlignment: CrossAxisAlignment.stretch,
        children: [
          Align(
            alignment: AlignmentDirectional.centerStart,
            child: NodeAgreementStatusPill(a, needsDecision: needsDecision),
          ),
          const Gap(AppSpacing.x6),
          Text(
            nodeAgreementReportName(a, tpl),
            style: context.text.titleLarge!.copyWith(
              color: c.textH,
              fontWeight: FontWeight.w700,
            ),
          ),
          const Gap(AppSpacing.x2),
          Text(
            nodeResolvePeerLabel(
              a.counterparty.isNotEmpty
                  ? a.counterparty
                  : (a.isRequester ? a.provider : a.requester),
              fallbackName: a.counterpartyName,
              peers: peersByWallet,
              directory: directoryByWallet,
            ),
            style: context.text.bodyMedium!.copyWith(color: c.textB),
          ),
          for (final note in notes) ...[const Gap(AppSpacing.x12), note],
          if (needsDecision && onReviewIncoming != null) ...[
            const Gap(AppSpacing.x16),
            PrimaryButton(
              label: l.embassyAgrReviewDecide,
              expand: true,
              onPressed: onReviewIncoming,
            ),
          ],
          if (onOpenFullDetail != null) ...[
            Gap(
              needsDecision && onReviewIncoming != null
                  ? AppSpacing.x8
                  : AppSpacing.x16,
            ),
            SecondaryButton(
              label: l.embassyAgrView,
              icon: LineIconGlyph.file,
              expand: true,
              onPressed: onOpenFullDetail,
            ),
          ],
          const Gap(AppSpacing.x16),
          Divider(height: 1, color: c.hairline),
          const Gap(AppSpacing.x8),
          _metaRow(context, l.embassyAgrProposer, requesterBase),
          _metaRow(
            context,
            l.embassyAgrColEnds,
            nodeAgreementEndDate(context, a),
          ),
          _metaRow(
            context,
            l.embassyAgrColUsage,
            l.embassyAgrUsageRuns(a.runsConfirmed, a.maxRuns),
          ),
          if (nodeConditionsPolicyParts(context, a.conditions).isEmpty)
            _metaRow(context, l.embassyAgrColConditions, '—')
          else
            _InspectorRow(
              label: l.embassyAgrColConditions,
              child: NodeConditionIcons(a.conditions),
            ),
          if (received.isNotEmpty) ...[
            const Gap(AppSpacing.x12),
            Divider(height: 1, color: c.hairline),
            const Gap(AppSpacing.x16),
            for (var i = 0; i < received.length; i++)
              _TimelineRow(item: received[i], hasNext: i < received.length - 1),
          ],
          if (secondary.isNotEmpty) ...[
            const Gap(AppSpacing.x16),
            Wrap(
              spacing: AppSpacing.x12,
              runSpacing: AppSpacing.x8,
              alignment: WrapAlignment.spaceBetween,
              crossAxisAlignment: WrapCrossAlignment.center,
              children: secondary,
            ),
          ],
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
                        Text(item.title, style: titleStyle),
                        if (item.subtitle.isNotEmpty) ...[
                          const Gap(AppSpacing.x2),
                          Text(item.subtitle, style: context.type.small),
                        ],
                      ],
                    ),
                  ),
                  const Gap(AppSpacing.x8),
                  SizedBox(
                    height: line,
                    child: Center(
                      child: Text(
                        item.dateLabel,
                        style: context.type.monoSmall,
                      ),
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
  late final _maxBytes = TextEditingController(
    text: '${widget.value.maxBytes}',
  );
  late final _forbidden = TextEditingController(
    text: widget.value.forbiddenFields.join(', '),
  );
  late final _minGroup = TextEditingController(
    text: widget.value.minGroupSize > 0 ? '${widget.value.minGroupSize}' : '',
  );
  late final _tools = TextEditingController(
    text: widget.value.requiredTools.join(', '),
  );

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
            const Gap(AppSpacing.x12),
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

/// Asks why [agreement] is withdrawn, before anything is sent. Returns the
/// reason (may be empty), or null when cancelled.
Future<String?> askNodeWithdrawReason(
  BuildContext context,
  NodeAgreement agreement,
) {
  final names = NodeNames.of(context);
  final subject = [
    nodeAgreementReportName(
      agreement,
      agreement.template ?? nodeResolveTemplate(agreement, names.templates),
    ),
    names.peer(
      agreement.counterparty,
      fallbackName: agreement.counterpartyName,
    ),
  ].join(' · ');
  return showAppDialog<String>(
    context: context,
    builder: (_) => _WithdrawReasonDialog(subject: subject),
  );
}

class _WithdrawReasonDialog extends StatefulWidget {
  const _WithdrawReasonDialog({required this.subject});

  /// Report and counterparty.
  final String subject;

  @override
  State<_WithdrawReasonDialog> createState() => _WithdrawReasonDialogState();
}

class _WithdrawReasonDialogState extends State<_WithdrawReasonDialog> {
  final _reason = TextEditingController();

  @override
  void dispose() {
    _reason.dispose();
    super.dispose();
  }

  @override
  Widget build(BuildContext context) {
    final l = context.l10n;
    return AppDialog(
      title: l.embassyAgrWithdraw,
      content: SingleChildScrollView(
        child: Column(
          mainAxisSize: MainAxisSize.min,
          crossAxisAlignment: CrossAxisAlignment.stretch,
          children: [
            Text(widget.subject),
            const Gap(AppSpacing.x16),
            AppTextField(
              controller: _reason,
              label: l.embassyAgrReason,
              autofocus: true,
              maxLines: 3,
              minLines: 3,
            ),
          ],
        ),
      ),
      actions: [
        DialogAction(
          label: l.commonCancel,
          onPressed: () => Navigator.of(context).pop(),
        ),
        DialogAction(
          label: l.embassyAgrWithdraw,
          isPrimary: true,
          isDestructive: true,
          onPressed: () => Navigator.of(context).pop(_reason.text.trim()),
        ),
      ],
    );
  }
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
