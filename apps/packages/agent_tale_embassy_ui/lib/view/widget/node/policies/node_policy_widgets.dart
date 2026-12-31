// Rule table of the Policies page: the same card as the Agreements table, with
// a count, an action filter, columns on wide screens and stacked rows on
// narrow ones.
import 'package:agent_tale_core/agent_tale_core.dart';
import 'package:flutter/material.dart';

import '../../../../model/embassy_logic.dart';
import '../../../../model/embassy_models.dart';
import '../../../../model/node/node_fed_models.dart';
import '../../../../model/node/node_models.dart';
import '../agreements/node_agreement_widgets.dart';
import '../common/embassy_error_note.dart';
import '../common/node_design.dart';

String nodePolicyModeLabel(BuildContext context, String mode) => mode == 'deny'
    ? context.l10n.embassyPolicyModeDeny
    : context.l10n.embassyPolicyModeApprove;

String nodePolicyToolLabel(BuildContext context, String tool) =>
    tool == '*' ? context.l10n.embassyPolicyAnyTool : tool;

String nodePolicyPeerLabel(
  BuildContext context,
  String peer, {
  Map<String, NodePeer> peers = const {},
  Map<String, NodeDirectoryEntry> directory = const {},
}) =>
    peer == '*'
        ? context.l10n.embassyPolicyAnyNode
        : nodeResolvePeerLabel(peer, peers: peers, directory: directory);

class NodePolicyTable extends StatelessWidget {
  const NodePolicyTable({
    super.key,
    required this.policies,
    required this.modeFilter,
    required this.onModeChanged,
    required this.onEdit,
    required this.onDelete,
    this.peersByWallet = const {},
    this.directoryByWallet = const {},
    this.enabled = true,
    this.error,
    this.onRetry,
  });

  /// Every rule of the node; null while loading. The filter applies here.
  final List<EmbassyPolicy>? policies;

  /// `approve`, `deny` or empty for all.
  final String modeFilter;
  final ValueChanged<String> onModeChanged;
  final ValueChanged<EmbassyPolicy> onEdit;
  final ValueChanged<EmbassyPolicy> onDelete;
  final Map<String, NodePeer> peersByWallet;
  final Map<String, NodeDirectoryEntry> directoryByWallet;

  /// False while a rule is being written.
  final bool enabled;
  final NodeError? error;
  final VoidCallback? onRetry;

  Widget _headerBar(BuildContext context, {String? emptyMessage}) {
    final l = context.l10n;
    return Padding(
      padding: const EdgeInsets.all(AppSpacing.x16),
      child: LayoutBuilder(
        builder: (context, box) {
          final filter = ConstrainedBox(
            constraints: const BoxConstraints(maxWidth: 240),
            child: AppDropdown<String>(
              label: l.embassyPolicyModeLabel,
              value: modeFilter,
              items: [
                AppDropdownItem('', l.embassyAgrFilterAll),
                for (final mode in const ['deny', 'approve'])
                  AppDropdownItem(mode, nodePolicyModeLabel(context, mode)),
              ],
              onChanged: (v) => onModeChanged(v ?? ''),
            ),
          );
          final leading = Column(
            crossAxisAlignment: CrossAxisAlignment.start,
            mainAxisSize: MainAxisSize.min,
            children: [
              Text(
                context.upper(l.embassyTabPolicies),
                style: context.type.eyebrow,
              ),
              if (emptyMessage != null) ...[
                const Gap(AppSpacing.x8),
                Text(
                  emptyMessage,
                  style: context.text.titleLarge!.copyWith(
                    height: 1.45,
                    color: context.colors.textH,
                  ),
                ),
              ],
            ],
          );
          if (AppBreakpoints.isMobile(box.maxWidth)) {
            return Column(
              crossAxisAlignment: CrossAxisAlignment.start,
              children: [leading, const Gap(AppSpacing.x12), filter],
            );
          }
          return Row(
            children: [
              Expanded(child: leading),
              const Gap(AppSpacing.x16),
              filter,
            ],
          );
        },
      ),
    );
  }

  Widget _peer(BuildContext context, EmbassyPolicy rule) {
    final name = nodePolicyPeerLabel(
      context,
      rule.peer,
      peers: peersByWallet,
      directory: directoryByWallet,
    );
    final short = rule.peer == '*' ? '' : shortAddress(rule.peer);
    return Column(
      crossAxisAlignment: CrossAxisAlignment.start,
      children: [
        Text(name, style: _strong(context)),
        if (short.isNotEmpty && short != name) ...[
          const Gap(AppSpacing.x2),
          Text(short, style: context.type.monoSmall),
        ],
      ],
    );
  }

  TextStyle _strong(BuildContext context) => context.text.bodyMedium!.copyWith(
        color: context.colors.textH,
        fontWeight: FontWeight.w600,
      );

  Widget _mode(BuildContext context, EmbassyPolicy rule) {
    final deny = rule.mode == 'deny';
    return NodeStatusLabel(
      label: nodePolicyModeLabel(context, rule.mode),
      color: deny ? context.colors.error : context.colors.textM,
      icon: deny ? LineIconGlyph.xCircle : LineIconGlyph.clock,
    );
  }

  Widget _actions(BuildContext context, EmbassyPolicy rule) => Wrap(
        spacing: AppSpacing.x12,
        runSpacing: AppSpacing.x8,
        children: [
          TextLinkButton(
            label: context.l10n.embassyPolicyEdit,
            onPressed: enabled ? () => onEdit(rule) : null,
          ),
          TextLinkButton(
            label: context.l10n.commonDelete,
            destructive: true,
            onPressed: enabled ? () => onDelete(rule) : null,
          ),
        ],
      );

  Widget _ruled(BuildContext context, Widget child, {Key? key}) => Container(
        key: key,
        padding: const EdgeInsets.symmetric(
          horizontal: AppSpacing.x16,
          vertical: AppSpacing.x14,
        ),
        decoration: BoxDecoration(
          border: Border(top: BorderSide(color: context.colors.hairline)),
        ),
        child: child,
      );

  Widget _columns(List<Widget> cells) => Row(
        children: [
          for (final (i, cell) in cells.indexed)
            Expanded(
              flex: const [24, 25, 21, 13, 17][i],
              child: i == cells.length - 1
                  ? Align(
                      alignment: AlignmentDirectional.centerEnd,
                      child: cell,
                    )
                  : Padding(
                      padding: const EdgeInsetsDirectional.only(
                        end: AppSpacing.x10,
                      ),
                      child: cell,
                    ),
            ),
        ],
      );

  Widget _wideRow(BuildContext context, EmbassyPolicy rule) => _ruled(
        context,
        key: ValueKey(rule.id),
        _columns([
          _peer(context, rule),
          Text(
            nodePolicyToolLabel(context, rule.tool),
            style: _strong(context),
          ),
          _mode(context, rule),
          Text(
            formatNodeIsoDate(rule.updatedAt),
            style: context.type.small,
          ),
          _actions(context, rule),
        ]),
      );

  Widget _narrowRow(BuildContext context, EmbassyPolicy rule) => _ruled(
        context,
        key: ValueKey(rule.id),
        Column(
          crossAxisAlignment: CrossAxisAlignment.start,
          children: [
            _peer(context, rule),
            const Gap(AppSpacing.x6),
            Text(
              nodePolicyToolLabel(context, rule.tool),
              style: context.type.body,
            ),
            const Gap(AppSpacing.x6),
            _mode(context, rule),
            if (rule.updatedAt != null) ...[
              const Gap(AppSpacing.x4),
              Text(
                [
                  context.l10n.embassyPolicyColUpdated,
                  formatNodeIsoDate(rule.updatedAt),
                ].join(': '),
                style: context.type.small,
              ),
            ],
            const Gap(AppSpacing.x8),
            _actions(context, rule),
          ],
        ),
      );

  Widget _rows(BuildContext context, List<EmbassyPolicy> rules) =>
      LayoutBuilder(
        builder: (context, box) {
          final room = box.maxWidth / MediaQuery.textScalerOf(context).scale(1);
          if (AppBreakpoints.isNarrow(room)) {
            return Column(
              crossAxisAlignment: CrossAxisAlignment.stretch,
              children: [for (final r in rules) _narrowRow(context, r)],
            );
          }
          final l = context.l10n;
          final style = context.type.small.copyWith(
            fontWeight: FontWeight.w600,
            color: context.colors.textM,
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
                  border:
                      Border(top: BorderSide(color: context.colors.hairline)),
                ),
                child: _columns([
                  Text(l.embassyPolicyPeerLabel, style: style),
                  Text(l.embassyPolicyToolLabel, style: style),
                  Text(l.embassyPolicyModeLabel, style: style),
                  Text(l.embassyPolicyColUpdated, style: style),
                  const SizedBox.shrink(),
                ]),
              ),
              for (final r in rules) _wideRow(context, r),
            ],
          );
        },
      );

  @override
  Widget build(BuildContext context) {
    final c = context.colors;
    final l = context.l10n;
    final all = policies;
    final rules = all
        ?.where((r) => modeFilter.isEmpty || r.mode == modeFilter)
        .toList(growable: false);
    final emptyMessage = rules != null && rules.isEmpty && error == null
        ? (all!.isEmpty ? l.embassyPoliciesEmpty : l.embassyNodeFilteredEmpty)
        : null;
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
          _headerBar(context, emptyMessage: emptyMessage),
          if (error != null)
            Padding(
              padding: const EdgeInsets.all(AppSpacing.x16),
              child: EmbassyErrorNote(error!, onRetry: onRetry),
            ),
          if (rules == null && error == null)
            const Padding(
              padding: EdgeInsets.all(AppSpacing.x24),
              child:
                  ModuleStateView(kind: ModuleStateKind.loading, eyebrow: ''),
            )
          else if (rules != null && rules.isNotEmpty)
            _rows(context, rules),
        ],
      ),
    );
  }
}
