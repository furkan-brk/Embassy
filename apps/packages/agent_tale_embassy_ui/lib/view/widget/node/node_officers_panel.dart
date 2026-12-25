// Owner & Officer section of Settings (F-UI-20, ADR-K01, ADR-K02):
// - Node status, Owner wallet, Monad Testnet one-click switch, Owner key backup note
// - Pending Officer changes (Admin proposes -> awaiting_owner_sig -> Owner EIP-712 SetOfficer -> pending_chain -> OfficerSet active)
// - Add / Remove Officer flows with Who / What / Which node pre-signature summary
// - Emergency Freeze Node (Owner-only double confirmation + FreezeNode EIP-712 signature)
// - Live SSE refresh via NodeLiveRefresher on node.governance / health.alert
import 'package:agent_tale_core/agent_tale_core.dart';
import 'package:flutter/material.dart';

import '../../../model/node/node_models.dart';
import '../../../model/node/node_officers_models.dart';
import '../../../model/node/node_settings_models.dart';
import '../../../service/node/node_api.dart';
import '../../../service/node/node_api_officers.dart';
import '../../../service/node/node_api_settings.dart';
import '../../../service/node/node_event_stream.dart';
import 'embassy_error_note.dart';
import 'node_design.dart';
import 'node_link_terms.dart';
import 'node_officers_widgets.dart';
import 'node_scope.dart';
import 'sign_summary_sheet.dart';

class NodeOfficersPanel extends StatefulWidget {
  const NodeOfficersPanel({super.key});

  @override
  State<NodeOfficersPanel> createState() => _NodeOfficersPanelState();
}

class _NodeOfficersPanelState extends State<NodeOfficersPanel> {
  final _walletInput = TextEditingController();

  NodeResult<NodeIdentitySummary>? _identity;
  NodeResult<NodeOfficersSnapshot>? _officers;
  int? _chainId;
  bool _loaded = false;
  bool _busy = false;
  bool _switchingNetwork = false;
  String? _inputError;
  NodeError? _actionError;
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
    _walletInput.dispose();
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
      await NodeScope.of(context).session.wallet.switchToMonad();
      await _checkChain();
    } finally {
      if (mounted) setState(() => _switchingNetwork = false);
    }
  }

  Future<void> _submitAddOfficer() async {
    if (_busy || _frozen || !_canManageOfficers) return;
    final raw = _walletInput.text.trim();
    final issue = validateOfficerCandidate(
      raw,
      operatorAddr: _id?.operatorAddr ?? '',
      existingOfficers: _finalized,
      pendingProposals: _pending,
    );
    if (issue != null) {
      setState(() => _inputError = officerValidationMessage(context, issue));
      return;
    }
    setState(() => _inputError = null);
    final ok = await _runOfficerChange(officer: raw, active: true);
    if (ok && mounted) {
      _walletInput.clear();
    }
  }

  Future<bool> _runOfficerChange({
    required String officer,
    required bool active,
  }) async {
    final scope = NodeScope.of(context);
    final api = scope.session.api;
    final l = context.l10n;
    setState(() {
      _busy = true;
      _actionError = null;
    });

    final challenge = await api.proposeOfficerChange(
      officer: officer,
      active: active,
    );
    if (!mounted) return false;
    if (!challenge.ok) {
      setState(() {
        _busy = false;
        _actionError = challenge.error;
      });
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
      setState(() {
        _busy = false;
        _actionError = submitted.error;
      });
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
    setState(() {
      _busy = true;
      _actionError = null;
    });
    final res = await api.cancelOfficerProposal(
      officer: proposal.officer,
      active: proposal.active,
    );
    if (!mounted) return;
    if (!res.ok) {
      setState(() {
        _busy = false;
        _actionError = res.error;
      });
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
    setState(() {
      _busy = true;
      _actionError = null;
    });

    final challenge = await api.requestFreezeChallenge();
    if (!mounted) return;
    if (!challenge.ok || challenge.data?.typedData == null) {
      setState(() {
        _busy = false;
        _actionError = challenge.error ??
            const NodeError(status: 0, code: NodeApi.badResponse);
      });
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
      setState(() {
        _busy = false;
        _actionError = submitted.error;
      });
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
        message: idRes.error?.message.isNotEmpty == true
            ? idRes.error!.message
            : l.embassySettingsLoadError,
        actionLabel: l.embassySettingsRetry,
        onAction: _loadAll,
      );
    }
    return _body(context);
  }

  Widget _body(BuildContext context) => LayoutBuilder(
        builder: (context, constraints) {
          final l = context.l10n;
          final c = context.colors;
          final isNarrow = AppBreakpoints.isNarrow(constraints.maxWidth);
          final id = _id;
          final statusLabel = _frozen
              ? l.embassyOfficersStatusFrozen
              : (id?.registered == true
                  ? l.embassyOfficersStatusActive
                  : l.embassyOfficersStatusUnregistered);
          final statusColor = _frozen
              ? c.error
              : (id?.registered == true ? c.success : c.warning);

          return Column(
            crossAxisAlignment: CrossAxisAlignment.stretch,
            children: [
              if (_frozen)
                InlineNote(
                  l.embassyOfficersFreezeActiveBanner,
                  tone: NoteTone.error,
                ),
              if (_freezeTxHash.isNotEmpty && !_frozen)
                InlineNote(
                  l.embassyOfficersFreezePendingNote(_freezeTxHash),
                  tone: NoteTone.warn,
                ),
              if (_actionError != null) EmbassyErrorNote(_actionError!),
              FormSection(
                label: embassyText(context, 'Sahip', 'Owner'),
                child: Column(
                  crossAxisAlignment: CrossAxisAlignment.stretch,
                  children: [
                    Wrap(
                      spacing: AppSpacing.x8,
                      runSpacing: AppSpacing.x6,
                      crossAxisAlignment: WrapCrossAlignment.center,
                      children: [
                        if (id != null && id.displayName.isNotEmpty)
                          Text(id.displayName, style: context.type.h3),
                        NodeStatusLabel(
                          label: statusLabel,
                          color: statusColor,
                          icon: _frozen
                              ? LineIconGlyph.alertCircle
                              : LineIconGlyph.checkCircle,
                        ),
                      ],
                    ),
                    const Gap(AppSpacing.x12),
                    KeyValueList(
                      adaptive: true,
                      keyWidth: isNarrow ? 110 : 160,
                      rows: [
                        if (id != null && id.ownerAddr.isNotEmpty)
                          (
                            l.embassySetupOwner,
                            SelectableText(
                              id.ownerAddr,
                              style: context.type.monoSmall,
                            ),
                          ),
                      ],
                    ),
                    const Gap(AppSpacing.x12),
                    NodeMonadNetworkRow(
                      chainId: _chainId,
                      busy: _switchingNetwork,
                      onAddMonad: _addMonadNetwork,
                      isNarrow: isNarrow,
                    ),
                    const Gap(AppSpacing.x8),
                    InlineNote(
                      l.embassyOfficersOwnerBackupNote,
                      tone: NoteTone.info,
                    ),
                  ],
                ),
              ),
              FormSection(
                label: embassyText(context, 'Yetkililer', 'Officers'),
                description: l.embassySettingsOfficersDesc,
                child: _finalizedOfficersBody(context),
              ),
              FormSection(
                label: l.embassyOfficersPendingSection,
                description: l.embassyOfficersPendingDesc,
                child: _pending.isEmpty
                    ? ModuleStateView(
                        kind: ModuleStateKind.empty,
                        eyebrow: l.embassyOfficersPendingSection,
                        message: l.embassyOfficersPendingEmpty,
                        showMark: false,
                      )
                    : Column(
                        crossAxisAlignment: CrossAxisAlignment.stretch,
                        children: [
                          for (final p in _pending)
                            NodeOfficerPendingRow(
                              proposal: p,
                              isOwner: _isOwner,
                              ownerAddr: id?.ownerAddr ?? '',
                              busy: _busy,
                              frozen: _frozen,
                              onOwnerSign: () => _runOfficerChange(
                                officer: p.officer,
                                active: p.active,
                              ),
                              onCancel: () => _cancelProposal(p),
                            ),
                        ],
                      ),
              ),
              if (_canManageOfficers)
                FormSection(
                  label: l.embassyOfficersAddSection,
                  description: _isOwner
                      ? l.embassyOfficersAddDescOwner
                      : l.embassyOfficersAddDescOperator,
                  child: Column(
                    crossAxisAlignment: CrossAxisAlignment.start,
                    children: [
                      AppTextField(
                        controller: _walletInput,
                        label: l.embassyOfficersWalletLabel,
                        hint: l.embassyOfficersWalletHint,
                        errorText: _inputError,
                        enabled: !_busy && !_frozen,
                        autocorrect: false,
                        enableSuggestions: false,
                        style: context.type.monoSmall,
                        onChanged: (_) => setState(() => _inputError = null),
                      ),
                      const Gap(AppSpacing.x12),
                      PrimaryButton(
                        label: _isOwner
                            ? l.embassyOfficersGrantAddCta
                            : l.embassyOfficersProposeAddCta,
                        icon: _isOwner ? LineIconGlyph.key : LineIconGlyph.plus,
                        isLoading: _busy,
                        onPressed: _busy || _frozen ? null : _submitAddOfficer,
                      ),
                    ],
                  ),
                ),
              FormSection(
                label: l.embassyOfficersFreezeSection,
                description: l.embassyOfficersFreezeDesc,
                child: Column(
                  crossAxisAlignment: CrossAxisAlignment.start,
                  children: [
                    if (!_isOwner)
                      InlineNote(
                        l.embassyOfficersFreezeOperatorNote,
                        tone: NoteTone.info,
                      )
                    else
                      DestructiveButton(
                        label: l.embassyOfficersFreezeCta,
                        icon: LineIconGlyph.shieldAlert,
                        isLoading: _busy,
                        onPressed: _busy || _frozen ? null : _freezeNode,
                      ),
                  ],
                ),
              ),
            ],
          );
        },
      );

  Widget _finalizedOfficersBody(BuildContext context) {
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
    if (_finalized.isEmpty) {
      return ModuleStateView(
        kind: ModuleStateKind.empty,
        eyebrow: l.embassySettingsSectionOfficers,
        message: l.embassySettingsOfficersEmpty,
        showMark: false,
      );
    }
    return Column(
      crossAxisAlignment: CrossAxisAlignment.stretch,
      children: [
        for (final entry in _finalized)
          NodeOfficerFinalizedRow(
            officer: entry,
            isOwner: _isOwner,
            canAct: _canManageOfficers && !_frozen,
            busy: _busy,
            onRemove: () =>
                _runOfficerChange(officer: entry.wallet, active: false),
          ),
      ],
    );
  }
}
