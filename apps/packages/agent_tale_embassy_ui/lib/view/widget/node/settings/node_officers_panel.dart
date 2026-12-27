// Owner & Officer section of Settings (F-UI-20, ADR-K01, ADR-K02), top to bottom:
// - Notes, only when something needs attention (frozen, unregistered, freeze pending)
// - Owner wallet, plus the Monad Testnet switch while the Owner's wallet is on another network
// - One Officer list: pending changes first (Admin proposes -> awaiting_owner_sig -> Owner EIP-712 SetOfficer -> pending_chain -> OfficerSet active), then finalized Officers; adding opens a dialog
// - Emergency Freeze Node (Owner-only double confirmation + FreezeNode EIP-712 signature)
// - Live SSE refresh via NodeLiveRefresher on node.governance / health.alert
import 'package:agent_tale_core/agent_tale_core.dart';
import 'package:flutter/material.dart';

import '../../../../model/node/node_models.dart';
import '../../../../model/node/node_officers_models.dart';
import '../../../../model/node/node_settings_models.dart';
import '../../../../service/node/node_api.dart';
import '../../../../service/node/node_api_officers.dart';
import '../../../../service/node/node_api_settings.dart';
import '../../../../service/node/node_event_stream.dart';
import '../../../../service/node/node_wallet.dart';
import '../common/embassy_error_note.dart';
import '../common/node_feedback.dart';
import '../common/sign_summary_sheet.dart';
import '../shell/node_scope.dart';
import 'node_officers_widgets.dart';
import 'node_settings_rows.dart';

class NodeOfficersPanel extends StatefulWidget {
  const NodeOfficersPanel({super.key});

  @override
  State<NodeOfficersPanel> createState() => _NodeOfficersPanelState();
}

class _NodeOfficersPanelState extends State<NodeOfficersPanel> {
  NodeResult<NodeIdentitySummary>? _identity;
  NodeResult<NodeOfficersSnapshot>? _officers;
  int? _chainId;
  bool _loaded = false;
  bool _busy = false;
  bool _switchingNetwork = false;

  /// Address kept for another try after the node refused the change.
  String _retryWallet = '';
  String _freezeTxHash = '';
  NodeLiveRefresher? _live;

  @override
  void didChangeDependencies() {
    super.didChangeDependencies();
    if (_loaded) return;
    _loaded = true;
    _loadAll();
    _checkChain();
    final scope = NodeScope.of(context);
    _live = NodeLiveRefresher(
      stream: scope.events,
      matches: (e) => e.type == 'node.governance' || e.type == 'health.alert',
      onRefresh: _loadAll,
    );
  }

  @override
  void dispose() {
    _live?.cancel();
    super.dispose();
  }

  Set<NodeRole> get _roles => NodeScope.of(context).session.roles;
  bool get _isOwner => _roles.contains(NodeRole.owner);
  bool get _isOperator => _roles.contains(NodeRole.operator);
  bool get _canManageOfficers => _isOwner || _isOperator;

  NodeIdentitySummary? get _id => _identity?.data;
  List<NodeOfficerEntry> get _finalized =>
      _officers?.data?.officers ?? const [];
  List<NodeOfficerProposal> get _pending =>
      _officers?.data?.pending ?? const [];
  bool get _frozen => _id?.frozen == true;

  Future<void> _loadAll() async {
    final api = NodeScope.of(context).session.api;
    final results = await Future.wait([
      api.nodeIdentity(),
      api.officersSnapshot(),
    ]);
    if (!mounted) return;
    setState(() {
      _identity = results[0] as NodeResult<NodeIdentitySummary>;
      _officers = results[1] as NodeResult<NodeOfficersSnapshot>;
      if (_identity?.data?.frozen == true) {
        _freezeTxHash = '';
      }
    });
  }

  Future<void> _checkChain() async {
    final id = await NodeScope.of(context).session.wallet.chainId();
    if (!mounted) return;
    setState(() => _chainId = id);
  }

  Future<void> _addMonadNetwork() async {
    setState(() => _switchingNetwork = true);
    try {
      await switchWalletToMonad(
        context,
        NodeScope.of(context).session.wallet,
      );
      if (!mounted) return;
      await _checkChain();
    } finally {
      if (mounted) setState(() => _switchingNetwork = false);
    }
  }

  Future<void> _addOfficer() async {
    if (_busy || _frozen || !_canManageOfficers) return;
    final wallet = await NodeAddOfficerDialog.show(
      context,
      isOwner: _isOwner,
      initial: _retryWallet,
      validate: (raw) => validateOfficerCandidate(
        raw,
        operatorAddr: _id?.operatorAddr ?? '',
        existingOfficers: _finalized,
        pendingProposals: _pending,
      ),
    );
    if (wallet == null || !mounted || _busy || _frozen) return;
    _retryWallet = '';
    await _runOfficerChange(officer: wallet, active: true);
  }

  Future<bool> _runOfficerChange({
    required String officer,
    required bool active,
  }) async {
    final scope = NodeScope.of(context);
    final api = scope.session.api;
    final l = context.l10n;
    setState(() => _busy = true);

    final challenge = await api.proposeOfficerChange(
      officer: officer,
      active: active,
    );
    if (!mounted) return false;
    if (!challenge.ok) {
      setState(() => _busy = false);
      if (active) _retryWallet = officer;
      showEmbassyError(context, challenge.error!);
      return false;
    }

    final data = challenge.data!;
    if (!_isOwner || !data.needsSignature || data.typedData == null) {
      await _loadAll();
      if (!mounted) return false;
      setState(() => _busy = false);
      AppSnackBar.success(context, l.embassyOfficersProposedSnack);
      return true;
    }

    final signer = data.owner.isNotEmpty
        ? data.owner
        : (scope.session.address ?? _id?.ownerAddr ?? '');
    final actionSummary = active
        ? l.embassySignActionAddOfficer(officer)
        : l.embassySignActionRemoveOfficer(officer);
    final sig = await signNodeTypedData(
      context,
      data: data.typedData!,
      wallet: scope.session.wallet,
      signer: signer.isEmpty ? null : signer,
      who: signer,
      what: actionSummary,
      node: formatNodeSummaryLabel(_id),
    );
    if (!mounted) return false;
    if (sig == null) {
      // Owner cancelled — keep the proposal visible as awaiting_owner_sig.
      await _loadAll();
      if (mounted) setState(() => _busy = false);
      return false;
    }

    final deadline = '${data.typedData!.message['deadline'] ?? ''}';
    final submitted = await api.submitOfficerChange(
      officer: officer,
      active: active,
      deadline: deadline,
      ownerSig: sig,
    );
    if (!mounted) return false;
    if (!submitted.ok) {
      setState(() => _busy = false);
      if (active) _retryWallet = officer;
      showEmbassyError(context, submitted.error!);
      return false;
    }
    await _loadAll();
    if (!mounted) return false;
    setState(() => _busy = false);
    AppSnackBar.success(context, l.embassyOfficersSubmittedSnack);
    return true;
  }

  Future<void> _cancelProposal(NodeOfficerProposal proposal) async {
    if (_busy) return;
    final api = NodeScope.of(context).session.api;
    final l = context.l10n;
    setState(() => _busy = true);
    final res = await api.cancelOfficerProposal(
      officer: proposal.officer,
      active: proposal.active,
    );
    if (!mounted) return;
    if (!res.ok) {
      setState(() => _busy = false);
      showEmbassyError(context, res.error!);
      return;
    }
    await _loadAll();
    if (!mounted) return;
    setState(() => _busy = false);
    AppSnackBar.success(context, l.embassyOfficersCancelledSnack);
  }

  Future<void> _freezeNode() async {
    if (_busy || _frozen || !_isOwner) return;
    final confirmed = await showEmergencyFreezeConfirmDialog(context);
    if (!mounted || !confirmed) return;

    final scope = NodeScope.of(context);
    final api = scope.session.api;
    final l = context.l10n;
    setState(() => _busy = true);

    final challenge = await api.requestFreezeChallenge();
    if (!mounted) return;
    if (!challenge.ok || challenge.data?.typedData == null) {
      setState(() => _busy = false);
      showEmbassyError(
        context,
        challenge.error ??
            const NodeError(status: 0, code: NodeApi.badResponse),
      );
      return;
    }

    final data = challenge.data!;
    final signer = data.owner.isNotEmpty
        ? data.owner
        : (scope.session.address ?? _id?.ownerAddr ?? '');
    final sig = await signNodeTypedData(
      context,
      data: data.typedData!,
      wallet: scope.session.wallet,
      signer: signer.isEmpty ? null : signer,
      who: signer,
      what: l.embassySignActionFreezeNode,
      node: formatNodeSummaryLabel(_id),
    );
    if (!mounted) return;
    if (sig == null) {
      setState(() => _busy = false);
      return;
    }

    final deadline = '${data.typedData!.message['deadline'] ?? ''}';
    final submitted = await api.submitFreezeNode(
      deadline: deadline,
      ownerSig: sig,
    );
    if (!mounted) return;
    if (!submitted.ok) {
      setState(() => _busy = false);
      showEmbassyError(context, submitted.error!);
      return;
    }

    setState(() {
      _freezeTxHash = submitted.data?.txHash ?? '';
      _busy = false;
    });
    AppSnackBar.success(context, l.embassyOfficersFreezeSubmittedSnack);
    await _loadAll();
  }

  @override
  Widget build(BuildContext context) {
    final l = context.l10n;
    final idRes = _identity;
    if (idRes == null && _officers == null) {
      return const ModuleStateView(
        kind: ModuleStateKind.loading,
        eyebrow: '',
        skeletonRows: 4,
      );
    }
    if (idRes != null && !idRes.ok) {
      return ModuleStateView(
        kind: ModuleStateKind.error,
        eyebrow: '',
        message: idRes.error != null
            ? embassyErrorCopy(context, idRes.error!).$1
            : l.embassySettingsLoadError,
        actionLabel: l.embassySettingsRetry,
        onAction: _loadAll,
      );
    }
    return _body(context);
  }

  Widget _body(BuildContext context) {
    final l = context.l10n;
    final id = _id;
    final notes = <Widget>[
      if (_frozen)
        InlineNote(l.embassyOfficersFreezeActiveBanner, tone: NoteTone.error)
      else ...[
        if (id != null && !id.registered)
          InlineNote(l.embassyOfficersStatusUnregistered, tone: NoteTone.warn),
        if (_freezeTxHash.isNotEmpty)
          InlineNote(
            l.embassyOfficersFreezePendingNote(_freezeTxHash),
            tone: NoteTone.warn,
          ),
      ],
    ];
    final wrongNetwork = !kEmbassyLocalChain &&
        _isOwner &&
        _chainId != null &&
        _chainId != kMonadTestnetChainId;
    return Column(
      crossAxisAlignment: CrossAxisAlignment.stretch,
      children: [
        for (final note in notes) ...[note, const Gap(AppSpacing.x16)],
        NodeSettingGroup(
          children: [
            if (id != null && id.ownerAddr.isNotEmpty)
              NodeSettingRow(
                label: l.embassySetupOwner,
                description: l.embassyOfficersOwnerBackupNote,
                control: SelectableText(
                  id.ownerAddr,
                  style: context.type.monoSmall.copyWith(
                    color: context.colors.textH,
                  ),
                ),
              ),
            if (wrongNetwork)
              NodeSettingRow(
                label: l.embassyNetworkMonadTitle,
                description: l.embassyNetworkMonadSwitchHint,
                inline: true,
                stackBelow: AppBreakpoints.mobile,
                control: SecondaryButton(
                  label: l.embassySignAddMonadCta,
                  size: AppButtonSize.compact,
                  isLoading: _switchingNetwork,
                  onPressed: _switchingNetwork ? null : _addMonadNetwork,
                ),
              ),
          ],
        ),
        const Gap(AppSpacing.x36),
        _officersHeader(context),
        const Gap(AppSpacing.x12),
        _officersList(context),
        if (!_frozen) ...[
          const Gap(AppSpacing.x36),
          NodeSettingGroup(
            children: [
              NodeSettingRow(
                label: l.embassyOfficersFreezeSection,
                description: _isOwner
                    ? l.embassyOfficersFreezeDesc
                    : l.embassyOfficersFreezeOperatorNote,
                inline: true,
                stackBelow: AppBreakpoints.mobile,
                control: _isOwner
                    ? SecondaryButton(
                        label: l.embassyOfficersFreezeCta,
                        icon: LineIconGlyph.shieldAlert,
                        color: context.colors.error,
                        onPressed: _busy ? null : _freezeNode,
                      )
                    : const SizedBox.shrink(),
              ),
            ],
          ),
        ],
      ],
    );
  }

  Widget _officersHeader(BuildContext context) {
    final l = context.l10n;
    return Column(
      crossAxisAlignment: CrossAxisAlignment.stretch,
      children: [
        // Wraps, so large text on a phone moves the button to its own line.
        Wrap(
          alignment: WrapAlignment.spaceBetween,
          crossAxisAlignment: WrapCrossAlignment.center,
          spacing: AppSpacing.x16,
          runSpacing: AppSpacing.x8,
          children: [
            Semantics(
              header: true,
              child: Text(
                context.l10n.embassyOfficersPanelOfficers,
                style: context.type.body.copyWith(
                  color: context.colors.textH,
                  fontWeight: FontWeight.w700,
                ),
              ),
            ),
            if (_canManageOfficers && !_frozen)
              SecondaryButton(
                label: _isOwner
                    ? l.embassyOfficersActionGrant
                    : l.embassyOfficersProposeAddCta,
                icon: LineIconGlyph.plus,
                size: AppButtonSize.compact,
                isLoading: _busy,
                onPressed: _busy ? null : _addOfficer,
              ),
          ],
        ),
        const Gap(AppSpacing.x4),
        Text(l.embassySettingsOfficersDesc, style: context.type.small),
      ],
    );
  }

  Widget _officersList(BuildContext context) {
    final l = context.l10n;
    final res = _officers;
    if (res == null) {
      return const ModuleStateView(
        kind: ModuleStateKind.loading,
        eyebrow: '',
        skeletonRows: 2,
      );
    }
    if (!res.ok) {
      if (res.statusCode == 503 || res.error?.code == 'SERVICE_UNAVAILABLE') {
        return Column(
          crossAxisAlignment: CrossAxisAlignment.start,
          children: [
            InlineNote(
              l.embassySettingsOfficersUnavailable,
              tone: NoteTone.info,
            ),
            TextLinkButton(
              label: l.embassySettingsRetry,
              onPressed: _loadAll,
            ),
          ],
        );
      }
      return EmbassyErrorNote(res.error!, onRetry: _loadAll);
    }
    return NodeSettingGroup(
      children: [
        for (final p in _pending)
          NodeOfficerPendingRow(
            proposal: p,
            isOwner: _isOwner,
            ownerAddr: _id?.ownerAddr ?? '',
            busy: _busy,
            frozen: _frozen,
            onOwnerSign: () => _runOfficerChange(
              officer: p.officer,
              active: p.active,
            ),
            onCancel: () => _cancelProposal(p),
          ),
        for (final entry in _finalized)
          NodeOfficerFinalizedRow(
            officer: entry,
            isOwner: _isOwner,
            canAct: _canManageOfficers && !_frozen,
            busy: _busy,
            onRemove: () =>
                _runOfficerChange(officer: entry.wallet, active: false),
          ),
        if (_finalized.isEmpty)
          Padding(
            padding: const EdgeInsets.symmetric(vertical: AppSpacing.x16),
            child: Text(
              l.embassySettingsOfficersEmpty,
              style: context.type.body.copyWith(color: context.colors.textM),
            ),
          ),
      ],
    );
  }
}
