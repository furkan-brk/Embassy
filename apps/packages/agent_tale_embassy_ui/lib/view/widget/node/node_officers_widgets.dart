// Shared widgets for F-UI-20 Owner & Officer management:
// - Monad Testnet network status & one-click add/switch row
// - Pending Officer change row (awaiting_owner_sig / pending_chain)
// - Finalized Officer row with remove/propose-removal action
// - Emergency Freeze Node double-confirmation dialog (Step 1 toggle + "FREEZE")
import 'package:agent_tale_core/agent_tale_core.dart';
import 'package:flutter/material.dart';

import '../../../model/node/node_officers_models.dart';
import '../../../model/node/node_settings_models.dart';
import '../../../service/node/node_wallet.dart';
import 'node_design.dart';
import 'node_role_labels.dart';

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

/// Monad Testnet status + one-click "Add Monad Testnet to wallet" control.
class NodeMonadNetworkRow extends StatelessWidget {
  const NodeMonadNetworkRow({
    super.key,
    required this.chainId,
    required this.busy,
    required this.onAddMonad,
    required this.isNarrow,
  });

  final int? chainId;
  final bool busy;
  final VoidCallback onAddMonad;
  final bool isNarrow;

  @override
  Widget build(BuildContext context) {
    final l = context.l10n;
    final c = context.colors;
    final onMonad = chainId == kMonadTestnetChainId;
    return SettingsRow(
      icon: LineIcon(
        LineIconGlyph.network,
        size: 16,
        color: onMonad ? c.success : c.warning,
      ),
      label: l.embassyNetworkMonadTitle,
      description: l.embassyNetworkMonadSwitchHint,
      controlBelow: isNarrow,
      control: Wrap(
        spacing: AppSpacing.x8,
        runSpacing: AppSpacing.x6,
        crossAxisAlignment: WrapCrossAlignment.center,
        children: [
          if (onMonad)
            NodeStatusLabel(
              label: l.embassyNetworkMonadReady,
              color: c.success,
              icon: LineIconGlyph.checkCircle,
            ),
          SecondaryButton(
            label: l.embassySignAddMonadCta,
            icon: LineIconGlyph.network,
            size: AppButtonSize.compact,
            isLoading: busy,
            onPressed: busy ? null : onAddMonad,
          ),
        ],
      ),
    );
  }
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
    final actionText = proposal.active
        ? l.embassyOfficersActionGrant
        : l.embassyOfficersActionRevoke;
    final badgeLabel = proposal.pendingChain
        ? l.embassyOfficersBadgePendingChain
        : l.embassyOfficersBadgeAwaitingOwner;
    final badgeColor = proposal.pendingChain ? c.info : c.warning;

    return Container(
      margin: const EdgeInsets.only(bottom: AppSpacing.x8),
      padding: const EdgeInsets.all(AppSpacing.x12),
      decoration: BoxDecoration(
        border: Border.all(color: c.hairline),
        borderRadius: BorderRadius.circular(AppRadius.sm),
      ),
      child: Column(
        crossAxisAlignment: CrossAxisAlignment.start,
        children: [
          Wrap(
            spacing: AppSpacing.x8,
            runSpacing: AppSpacing.x6,
            crossAxisAlignment: WrapCrossAlignment.center,
            children: [
              LineIcon(
                proposal.active ? LineIconGlyph.plus : LineIconGlyph.minus,
                size: 16,
                color: proposal.active ? c.primaryText : c.warning,
              ),
              Text(
                actionText,
                style: context.type.body.copyWith(
                  color: c.textH,
                  fontWeight: FontWeight.w600,
                ),
              ),
              NodeStatusLabel(
                label: badgeLabel,
                color: badgeColor,
                icon: proposal.pendingChain
                    ? LineIconGlyph.refresh
                    : LineIconGlyph.clock,
              ),
            ],
          ),
          const Gap(AppSpacing.x6),
          SelectableText(
            proposal.officer,
            style: context.type.monoSmall.copyWith(color: c.textH),
          ),
          if (proposal.proposedBy.isNotEmpty) ...[
            const Gap(AppSpacing.x4),
            Text(
              l.embassyOfficersProposedBy(shortAddress(proposal.proposedBy)),
              style: context.type.small,
            ),
          ],
          if (proposal.txHash.isNotEmpty) ...[
            const Gap(AppSpacing.x4),
            SelectableText(
              l.embassyOfficersTxHash(proposal.txHash),
              style: context.type.monoSmall,
            ),
          ],
          if (proposal.awaitingOwnerSig) ...[
            const Gap(AppSpacing.x8),
            if (!isOwner && ownerAddr.isNotEmpty) ...[
              Text(
                l.embassyOfficersWaitingOwnerHint(shortAddress(ownerAddr)),
                style: context.type.small,
              ),
              const Gap(AppSpacing.x6),
            ],
            Wrap(
              spacing: AppSpacing.x8,
              runSpacing: AppSpacing.x6,
              children: [
                if (isOwner)
                  PrimaryButton(
                    label: l.embassyOfficersSignProposalCta,
                    icon: LineIconGlyph.key,
                    size: AppButtonSize.compact,
                    onPressed: busy || frozen ? null : onOwnerSign,
                  ),
                TextLinkButton(
                  label: l.embassyOfficersCancelProposalCta,
                  onPressed: busy ? null : onCancel,
                ),
              ],
            ),
          ],
        ],
      ),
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
    return Container(
      margin: const EdgeInsets.only(bottom: AppSpacing.x8),
      padding: const EdgeInsets.all(AppSpacing.x12),
      decoration: BoxDecoration(
        border: Border.all(color: c.hairline),
        borderRadius: BorderRadius.circular(AppRadius.sm),
      ),
      child: Column(
        crossAxisAlignment: CrossAxisAlignment.start,
        children: [
          Wrap(
            spacing: AppSpacing.x8,
            runSpacing: AppSpacing.x6,
            crossAxisAlignment: WrapCrossAlignment.center,
            children: [
              LineIcon(
                LineIconGlyph.shield,
                size: 16,
                color: officer.active ? c.success : c.textM,
              ),
              NodeStatusLabel(
                label: officer.active
                    ? l.embassySettingsOfficerActive
                    : l.embassySettingsOfficerRevoked,
                color: officer.active ? c.success : c.textM,
              ),
              if (officer.blockNumber > 0)
                Text(
                  l.embassySettingsOfficerBlock(officer.blockNumber),
                  style: context.type.small,
                ),
            ],
          ),
          const Gap(AppSpacing.x6),
          SelectableText(
            officer.wallet,
            style: context.type.monoSmall.copyWith(color: c.textH),
          ),
          if (officer.active && canAct) ...[
            const Gap(AppSpacing.x8),
            SecondaryButton(
              label: isOwner
                  ? l.embassyOfficersRemoveSignCta
                  : l.embassyOfficersRemoveProposeCta,
              size: AppButtonSize.compact,
              onPressed: busy ? null : onRemove,
            ),
          ],
        ],
      ),
    );
  }
}
