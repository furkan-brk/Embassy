// Shared widgets for F-UI-20 Owner & Officer management:
// - Add / propose Officer dialog with address validation
// - Pending Officer change row (awaiting_owner_sig / pending_chain)
// - Finalized Officer row with remove/propose-removal action
// - Emergency Freeze Node double-confirmation dialog (Step 1 toggle + "FREEZE")
import 'package:agent_tale_core/agent_tale_core.dart';
import 'package:flutter/material.dart';

import '../../../../model/node/node_officers_models.dart';
import '../../../../model/node/node_settings_models.dart';
import '../common/node_design.dart';
import '../shell/node_role_labels.dart';
import 'node_settings_rows.dart';

String officerValidationMessage(
  BuildContext context,
  OfficerValidationIssue issue,
) {
  final l = context.l10n;
  return switch (issue) {
    OfficerValidationIssue.empty => l.embassyOfficersErrEmpty,
    OfficerValidationIssue.invalidAddress => l.embassyOfficersErrInvalid,
    OfficerValidationIssue.matchesOperator =>
      l.embassyOfficersErrMatchesOperator,
    OfficerValidationIssue.alreadyActive => l.embassyOfficersErrAlreadyActive,
    OfficerValidationIssue.alreadyPending => l.embassyOfficersErrAlreadyPending,
  };
}

/// Double-confirmation danger dialog before requesting the `FreezeNode`
/// EIP-712 Owner signature (ADR-K01).
Future<bool> showEmergencyFreezeConfirmDialog(BuildContext context) async {
  final ok = await showAppDialog<bool>(
    context: context,
    builder: (_) => const NodeFreezeConfirmDialog(),
  );
  return ok == true;
}

class NodeFreezeConfirmDialog extends StatefulWidget {
  const NodeFreezeConfirmDialog({super.key});

  @override
  State<NodeFreezeConfirmDialog> createState() =>
      _NodeFreezeConfirmDialogState();
}

class _NodeFreezeConfirmDialogState extends State<NodeFreezeConfirmDialog> {
  final _phrase = TextEditingController();
  bool _acknowledged = false;

  bool get _canConfirm =>
      _acknowledged &&
      _phrase.text.trim().toUpperCase() == kNodeFreezeConfirmKeyword;

  @override
  void dispose() {
    _phrase.dispose();
    super.dispose();
  }

  @override
  Widget build(BuildContext context) {
    final l = context.l10n;
    final c = context.colors;
    return AppDialog(
      title: l.embassyOfficersFreezeDialogTitle,
      icon: LineIconGlyph.shieldAlert,
      iconColor: c.error,
      content: Column(
        mainAxisSize: MainAxisSize.min,
        crossAxisAlignment: CrossAxisAlignment.stretch,
        children: [
          InlineNote(l.embassyOfficersFreezeDialogWarn, tone: NoteTone.error),
          const Gap(AppSpacing.x12),
          SettingsRow(
            icon: LineIcon(
              LineIconGlyph.shieldAlert,
              size: 16,
              color: _acknowledged ? c.error : c.textM,
            ),
            label: l.embassyOfficersFreezeStep1Title,
            description: l.embassyOfficersFreezeStep1Desc,
            control: ToggleSwitch(
              value: _acknowledged,
              semanticLabel: l.embassyOfficersFreezeStep1Title,
              onChanged: (v) => setState(() => _acknowledged = v),
            ),
          ),
          const Gap(AppSpacing.x12),
          AppTextField(
            controller: _phrase,
            label: l.embassyOfficersFreezeStep2Label(kNodeFreezeConfirmKeyword),
            hint: kNodeFreezeConfirmKeyword,
            autocorrect: false,
            enableSuggestions: false,
            onChanged: (_) => setState(() {}),
          ),
        ],
      ),
      actions: [
        DialogAction(
          label: l.commonCancel,
          onPressed: () => Navigator.of(context).pop(false),
        ),
        DialogAction(
          label: l.embassyOfficersFreezeConfirmBtn,
          isPrimary: true,
          isDestructive: true,
          onPressed: _canConfirm ? () => Navigator.of(context).pop(true) : null,
        ),
      ],
    );
  }
}

/// Asks for the wallet of a new Officer; returns the checked address.
class NodeAddOfficerDialog extends StatefulWidget {
  const NodeAddOfficerDialog({
    super.key,
    required this.isOwner,
    required this.validate,
    this.initial = '',
  });

  /// The Owner signs right away, an Operator only proposes.
  final bool isOwner;
  final String initial;
  final OfficerValidationIssue? Function(String wallet) validate;

  static Future<String?> show(
    BuildContext context, {
    required bool isOwner,
    required OfficerValidationIssue? Function(String wallet) validate,
    String initial = '',
  }) =>
      showAppDialog<String>(
        context: context,
        builder: (_) => NodeAddOfficerDialog(
          isOwner: isOwner,
          validate: validate,
          initial: initial,
        ),
      );

  @override
  State<NodeAddOfficerDialog> createState() => _NodeAddOfficerDialogState();
}

class _NodeAddOfficerDialogState extends State<NodeAddOfficerDialog> {
  late final _wallet = TextEditingController(text: widget.initial);
  OfficerValidationIssue? _issue;

  @override
  void dispose() {
    _wallet.dispose();
    super.dispose();
  }

  void _submit() {
    final wallet = _wallet.text.trim();
    final issue = widget.validate(wallet);
    if (issue == null) return Navigator.pop(context, wallet);
    setState(() => _issue = issue);
  }

  @override
  Widget build(BuildContext context) {
    final l = context.l10n;
    return AppDialog(
      title: widget.isOwner
          ? l.embassyOfficersActionGrant
          : l.embassyOfficersProposeAddCta,
      maxWidth: 480,
      content: Column(
        mainAxisSize: MainAxisSize.min,
        crossAxisAlignment: CrossAxisAlignment.stretch,
        children: [
          Text(
            widget.isOwner
                ? l.embassyOfficersAddDescOwner
                : l.embassyOfficersAddDescOperator,
          ),
          const Gap(AppSpacing.x16),
          AppTextField(
            controller: _wallet,
            label: l.embassyOfficersWalletLabel,
            hint: l.embassyOfficersWalletHint,
            errorText: switch (_issue) {
              null => null,
              final issue => officerValidationMessage(context, issue),
            },
            autofocus: true,
            autocorrect: false,
            enableSuggestions: false,
            style: context.type.monoSmall,
            onChanged: (_) => setState(() => _issue = null),
            onSubmitted: (_) => _submit(),
          ),
        ],
      ),
      actions: [
        DialogAction(
          label: l.commonCancel,
          onPressed: () => Navigator.pop(context),
        ),
        DialogAction(
          label: widget.isOwner
              ? l.embassyOfficersGrantAddCta
              : l.embassyOfficersSendProposalCta,
          isPrimary: true,
          onPressed: _submit,
        ),
      ],
    );
  }
}

/// List row of one Officer: who on the left, state and actions on the right.
/// The right side moves below when the row is narrow.
class _OfficerRow extends StatelessWidget {
  const _OfficerRow({required this.lines, required this.trailing});
  final List<Widget> lines, trailing;

  @override
  Widget build(BuildContext context) => Container(
        padding: const EdgeInsets.symmetric(vertical: AppSpacing.x12),
        decoration: BoxDecoration(
          border: Border(bottom: BorderSide(color: context.colors.hairline)),
        ),
        child: LayoutBuilder(
          builder: (context, box) {
            final who = Column(
              crossAxisAlignment: CrossAxisAlignment.start,
              mainAxisSize: MainAxisSize.min,
              children: [
                for (final (i, line) in lines.indexed) ...[
                  if (i > 0) const Gap(AppSpacing.x4),
                  line,
                ],
              ],
            );
            final side = Wrap(
              spacing: AppSpacing.x20,
              runSpacing: AppSpacing.x8,
              crossAxisAlignment: WrapCrossAlignment.center,
              children: trailing,
            );
            final width =
                box.maxWidth / MediaQuery.textScalerOf(context).scale(1);
            if (width < AppBreakpoints.mobile) {
              return Column(
                crossAxisAlignment: CrossAxisAlignment.start,
                children: [
                  who,
                  if (trailing.isNotEmpty) ...[const Gap(AppSpacing.x8), side],
                ],
              );
            }
            return Row(
              children: [
                Expanded(child: who),
                const Gap(AppSpacing.x16),
                side,
              ],
            );
          },
        ),
      );
}

/// One pending Officer change (`awaiting_owner_sig` or `pending_chain`).
class NodeOfficerPendingRow extends StatelessWidget {
  const NodeOfficerPendingRow({
    super.key,
    required this.proposal,
    required this.isOwner,
    required this.ownerAddr,
    required this.busy,
    required this.frozen,
    required this.onOwnerSign,
    required this.onCancel,
  });

  final NodeOfficerProposal proposal;
  final bool isOwner;
  final String ownerAddr;
  final bool busy;
  final bool frozen;
  final VoidCallback onOwnerSign;
  final VoidCallback onCancel;

  @override
  Widget build(BuildContext context) {
    final l = context.l10n;
    final c = context.colors;
    return _OfficerRow(
      lines: [
        Wrap(
          spacing: AppSpacing.x12,
          runSpacing: AppSpacing.x4,
          crossAxisAlignment: WrapCrossAlignment.center,
          children: [
            Text(
              proposal.active
                  ? l.embassyOfficersActionGrant
                  : l.embassyOfficersActionRevoke,
              style: context.type.body.copyWith(
                color: c.textH,
                fontWeight: FontWeight.w600,
              ),
            ),
            NodeStatusLabel(
              label: proposal.pendingChain
                  ? l.embassyOfficersBadgePendingChain
                  : l.embassyOfficersBadgeAwaitingOwner,
              color: proposal.pendingChain ? c.info : c.warning,
            ),
          ],
        ),
        SelectableText(
          proposal.officer,
          style: context.type.monoSmall.copyWith(color: c.textH),
        ),
        if (proposal.proposedBy.isNotEmpty)
          Text(
            l.embassyOfficersProposedBy(shortAddress(proposal.proposedBy)),
            style: context.type.small,
          ),
        if (proposal.txHash.isNotEmpty)
          SelectableText(
            l.embassyOfficersTxHash(proposal.txHash),
            style: context.type.monoSmall,
          ),
        if (proposal.awaitingOwnerSig && !isOwner && ownerAddr.isNotEmpty)
          Text(
            l.embassyOfficersWaitingOwnerHint(shortAddress(ownerAddr)),
            style: context.type.small,
          ),
      ],
      trailing: [
        if (proposal.awaitingOwnerSig) ...[
          NodeSettingAction(
            label: l.embassyOfficersCancelProposalCta,
            destructive: true,
            onPressed: busy ? null : onCancel,
          ),
          if (isOwner)
            PrimaryButton(
              label: l.embassyOfficersSignProposalCta,
              size: AppButtonSize.compact,
              onPressed: busy || frozen ? null : onOwnerSign,
            ),
        ],
      ],
    );
  }
}

/// One finalized on-chain Officer row with remove / propose-removal action.
class NodeOfficerFinalizedRow extends StatelessWidget {
  const NodeOfficerFinalizedRow({
    super.key,
    required this.officer,
    required this.isOwner,
    required this.canAct,
    required this.busy,
    required this.onRemove,
  });

  final NodeOfficerEntry officer;
  final bool isOwner;
  final bool canAct;
  final bool busy;
  final VoidCallback onRemove;

  @override
  Widget build(BuildContext context) {
    final l = context.l10n;
    final c = context.colors;
    return _OfficerRow(
      lines: [
        SelectableText(
          officer.wallet,
          style: context.type.monoSmall.copyWith(color: c.textH),
        ),
        if (officer.blockNumber > 0)
          Text(
            l.embassySettingsOfficerBlock(officer.blockNumber),
            style: context.type.small,
          ),
      ],
      trailing: [
        NodeStatusLabel(
          label: officer.active
              ? l.embassySettingsOfficerActive
              : l.embassySettingsOfficerRevoked,
          color: officer.active ? c.success : c.textM,
        ),
        if (officer.active && canAct)
          NodeSettingAction(
            label: isOwner
                ? l.embassyOfficersRemoveSignCta
                : l.embassyOfficersRemoveProposeCta,
            destructive: true,
            onPressed: busy ? null : onRemove,
          ),
      ],
    );
  }
}
