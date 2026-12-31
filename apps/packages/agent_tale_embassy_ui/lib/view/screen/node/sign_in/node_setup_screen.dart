// Node setup wizard (F-UI-04): vault passphrase → node keys → owner wallet
// signs RegisterNode (reviewed in the sign sheet) → registration on the
// Registry. Also unlocks the vault after a restart. Public routes: nobody
// has a role on the node before it is registered.
import 'dart:async';

import 'package:agent_tale_core/agent_tale_core.dart';
import 'package:flutter/material.dart';

import '../../../../model/node/node_models.dart';
import '../../../../service/node/node_api_ops.dart';
import '../../../widget/node/common/embassy_error_note.dart';
import '../../../widget/node/common/node_feedback.dart';
import '../../../widget/node/common/sign_summary_sheet.dart';
import '../../../widget/node/settings/node_health_list.dart';
import '../../../widget/node/shell/node_language_menu.dart';
import '../../../widget/node/shell/node_scope.dart';

/// Gateway minimum (setup.go MinVaultPassphraseLen).
const kNodeMinPassphrase = 12;

/// Wizard step for a setup status: 0 passphrase, 1 keys, 2 owner signature,
/// 3 registration, 4 done. A locked vault (restart) is step 0 with unlock.
int nodeSetupStep(SetupStatus s) => switch (s.state) {
      SetupState.uninitialized => 0,
      SetupState.locked => s.vaultUnlocked ? 1 : 0,
      SetupState.keysReady => s.vaultUnlocked ? 2 : 0,
      SetupState.registering => 3,
      SetupState.registered => 4,
    };

/// Network name, chain id, symbol and RPC to type into the wallet.
const _kLocalNetwork = 'Hardhat · 31337 · ETH · http://127.0.0.1:18545';

/// True when the vault exists but must be unlocked with its passphrase.
bool nodeSetupNeedsUnlock(SetupStatus s) =>
    s.state != SetupState.uninitialized &&
    s.state != SetupState.registered &&
    s.state != SetupState.registering &&
    !s.vaultUnlocked;

class NodeSetupScreen extends StatefulWidget {
  const NodeSetupScreen({super.key});

  @override
  State<NodeSetupScreen> createState() => _NodeSetupScreenState();
}

class _NodeSetupScreenState extends State<NodeSetupScreen> {
  static const _localChain = bool.fromEnvironment('EMBASSY_LOCAL_CHAIN');
  final _pass = TextEditingController();
  final _pass2 = TextEditingController();
  final _name = TextEditingController();
  final _blob = TextEditingController(
    text: _localChain ? 'https://node-b:8098' : '',
  );
  SetupStatus? _status;
  NodeError? _error;
  String? _passError;
  String? _owner;
  bool _busy = false;
  Timer? _poll;
  NodeResult<NodeHealth>? _health;
  bool _checking = false;

  Future<void> _checkHealth() async {
    setState(() => _checking = true);
    final health = await NodeScope.of(context).session.api.health();
    if (!mounted) return;
    setState(() {
      _checking = false;
      if (health.ok) _health = health;
    });
    if (!health.ok) showEmbassyError(context, health.error!);
  }

  @override
  void didChangeDependencies() {
    super.didChangeDependencies();
    if (_status == null && _error == null) _load();
  }

  @override
  void dispose() {
    _poll?.cancel();
    for (final c in [_pass, _pass2, _name, _blob]) {
      c.dispose();
    }
    super.dispose();
  }

  Future<void> _load() async {
    final res = await NodeScope.of(context).session.api.setupStatus();
    if (!mounted) return;
    _apply(res, polled: true);
  }

  /// [polled]: a background read, whose repeated error is announced once.
  void _apply(NodeResult<SetupStatus> res, {bool polled = false}) {
    final before = _status;
    final previous = _error;
    setState(() {
      _busy = false;
      _error = res.error;
      if (res.ok) _status = res.data;
    });
    final status = _status;
    _poll?.cancel();
    if (status == null) return;
    showEmbassyRefreshError(
      context,
      res.error,
      previous: polled ? previous : null,
    );
    if (!_localChain &&
        nodeSetupStep(status) == 2 &&
        (before == null || nodeSetupStep(before) != 2)) {
      AppSnackBar.show(
        context,
        message: context.l10n.embassyNetworkMonadSwitchHint,
        duration: AppAnimations.snackBarLong,
      );
    }
    // One failed read must not leave the page waiting forever.
    if (status.state == SetupState.registering) {
      _poll = Timer(const Duration(seconds: 3), _load);
    }
  }

  Future<void> _run(Future<NodeResult<SetupStatus>> Function() call) async {
    setState(() {
      _busy = true;
      _error = null;
    });
    final res = await call();
    if (mounted) _apply(res);
  }

  void _submitPassphrase({required bool unlock}) {
    final l = context.l10n;
    final p = _pass.text;
    String? err;
    if (p.length < kNodeMinPassphrase) {
      err = l.embassySetupPassTooShort(kNodeMinPassphrase);
    } else if (!unlock && p != _pass2.text) {
      err = l.embassySetupPassMismatch;
    }
    setState(() => _passError = err);
    if (err != null) return;
    final api = NodeScope.of(context).session.api;
    _run(() => unlock ? api.setupUnlock(p) : api.setupInit(p)).then((_) {
      if (!mounted) return;
      _pass.clear();
      _pass2.clear();
    });
  }

  Future<void> _connectOwner() async {
    final w = await NodeScope.of(context).session.wallet.connect();
    if (!mounted) return;
    setState(() => _owner = w?.toLowerCase());
  }

  Future<void> _addMonadNetwork() async {
    await switchWalletToMonad(context, NodeScope.of(context).session.wallet);
  }

  Future<void> _register() async {
    final scope = NodeScope.of(context);
    final api = scope.session.api;
    final owner = _owner;
    if (owner == null) return;
    setState(() => _busy = true);
    final td = await api.setupOwnerTypedData(owner);
    if (!mounted) return;
    if (!td.ok) {
      setState(() => _busy = false);
      showEmbassyError(context, td.error!);
      return;
    }
    final l = context.l10n;
    final nodeOp = _status?.operatorAddr ?? '';
    final nodeLabel = _name.text.trim().isNotEmpty && nodeOp.isNotEmpty
        ? '${_name.text.trim()} · $nodeOp'
        : (nodeOp.isNotEmpty ? nodeOp : _name.text.trim());
    final sig = await signNodeTypedData(
      context,
      data: td.data!,
      wallet: scope.session.wallet,
      signer: owner,
      who: owner,
      what: l.embassySignActionRegisterNode,
      node: nodeLabel,
      summary: [
        (l.embassySetupDisplayName, _name.text.trim()),
        (l.embassySetupBlobEndpoint, _blob.text.trim()),
      ],
    );
    if (!mounted) return;
    if (sig == null) {
      setState(() => _busy = false);
      return;
    }
    final deadline = int.tryParse('${td.data!.message['deadline']}') ?? 0;
    await _run(
      () => api.setupRegister(
        owner: owner,
        displayName: _name.text.trim(),
        blobEndpoint: _blob.text.trim(),
        deadline: deadline,
        ownerSig: sig,
      ),
    );
  }

  @override
  Widget build(BuildContext context) {
    final l = context.l10n;
    final s = _status;
    return ModulePage(
      maxWidth: AppSizing.ledeMax + 160,
      child: Column(
        crossAxisAlignment: CrossAxisAlignment.start,
        children: [
          ModulePageHeader(
            eyebrow: '',
            title: l.embassySetupTitle,
            actions: const [NodeLanguageMenu()],
            subtitle: l.embassySetupLede,
          ),
          if (s != null) ...[
            const Gap(AppSpacing.x16),
            StepIndicator(
              labels: [
                l.embassySetupStepVault,
                l.embassySetupStepKeys,
                l.embassySetupStepOwner,
                l.embassySetupStepRegister,
              ],
              currentIndex: nodeSetupStep(s).clamp(0, 3),
              completedIndices: {
                for (var i = 0; i < nodeSetupStep(s); i++) i,
              },
            ),
          ],
          if (s == null && _error != null)
            EmbassyErrorNote(_error!, onRetry: _load),
          if (s == null && _error == null)
            const ModuleStateView(
              kind: ModuleStateKind.loading,
              eyebrow: '',
              skeletonRows: 3,
            )
          else if (s != null)
            _step(context, s),
          if (s != null && nodeSetupStep(s) < 3) ...[
            const Gap(AppSpacing.x20),
            SecondaryButton(
              label: l.embassyNodeHealth,
              isLoading: _checking,
              onPressed: _checking ? null : _checkHealth,
            ),
            if (_health?.data case final health?) ...[
              const Gap(AppSpacing.x12),
              NodeHealthList(health: health),
            ],
          ],
        ],
      ),
    );
  }

  Widget _step(BuildContext context, SetupStatus s) {
    final l = context.l10n;
    if (nodeSetupNeedsUnlock(s)) {
      return FormSection(
        label: l.embassySetupUnlockTitle,
        description: l.embassySetupUnlockLede,
        child: _passFields(context, unlock: true),
      );
    }
    switch (nodeSetupStep(s)) {
      case 0:
        return FormSection(
          label: l.embassySetupStepVault,
          description: l.embassySetupVaultLede(kNodeMinPassphrase),
          child: _passFields(context, unlock: false),
        );
      case 1:
        return FormSection(
          label: l.embassySetupStepKeys,
          description: l.embassySetupKeysLede,
          child: Align(
            alignment: Alignment.centerLeft,
            child: PrimaryButton(
              label: l.embassySetupKeysCta,
              isLoading: _busy,
              onPressed: _busy
                  ? null
                  : () => _run(NodeScope.of(context).session.api.setupKeys),
            ),
          ),
        );
      case 2:
        final ready = _owner != null &&
            _name.text.trim().isNotEmpty &&
            _blob.text.trim().startsWith('http');
        return FormSection(
          label: l.embassySetupStepOwner,
          description: l.embassySetupOwnerLede,
          child: Column(
            crossAxisAlignment: CrossAxisAlignment.start,
            children: [
              KeyValueList(
                adaptive: true,
                rows: [
                  (
                    l.embassySetupOperator,
                    SelectableText(
                      s.operatorAddr,
                      style: context.type.monoSmall,
                    ),
                  ),
                  (
                    l.embassySetupOwner,
                    _owner == null
                        ? Align(
                            alignment: Alignment.centerLeft,
                            child: SecondaryButton(
                              label: l.embassySetupOwnerConnect,
                              onPressed: _connectOwner,
                            ),
                          )
                        : SelectableText(
                            _owner!,
                            style: context.type.monoSmall,
                          ),
                  ),
                ],
              ),
              if (_owner != null && _owner == s.operatorAddr.toLowerCase())
                InlineNote(l.embassySetupOwnerIsOperator, tone: NoteTone.warn),
              const Gap(AppSpacing.x12),
              if (_localChain)
                const SelectableText(_kLocalNetwork)
              else
                Align(
                  alignment: Alignment.centerLeft,
                  child: SecondaryButton(
                    label: l.embassySignAddMonadCta,
                    icon: LineIconGlyph.network,
                    size: AppButtonSize.compact,
                    onPressed: _busy ? null : _addMonadNetwork,
                  ),
                ),
              const Gap(AppSpacing.x12),
              AppTextField(
                controller: _name,
                label: l.embassySetupDisplayName,
                onChanged: (_) => setState(() {}),
              ),
              const Gap(AppSpacing.x12),
              AppTextField(
                controller: _blob,
                label: l.embassySetupBlobEndpoint,
                hint: context.l10n.embassyUiNodeUrl,
                helper: l.embassySetupBlobHelper,
                keyboardType: TextInputType.url,
                onChanged: (_) => setState(() {}),
              ),
              const Gap(AppSpacing.x16),
              PrimaryButton(
                label: l.embassySetupRegisterCta,
                isLoading: _busy,
                onPressed: ready && !_busy ? _register : null,
              ),
            ],
          ),
        );
      case 3:
        return FormSection(
          label: l.embassySetupStepRegister,
          description: l.embassySetupRegisteringLede,
          child: _summary(context, s),
        );
      default:
        return FormSection(
          label: l.embassySetupDoneTitle,
          description: l.embassySetupDoneLede,
          child: Column(
            crossAxisAlignment: CrossAxisAlignment.start,
            children: [
              _summary(context, s),
              const Gap(AppSpacing.x16),
              PrimaryButton(
                label: l.embassySetupGoSignIn,
                onPressed: () => context.goNode('/login'),
              ),
            ],
          ),
        );
    }
  }

  Widget _summary(BuildContext context, SetupStatus s) {
    final l = context.l10n;
    return KeyValueList(
      adaptive: true,
      rows: [
        if (s.displayName.isNotEmpty)
          (l.embassySetupDisplayName, Text(s.displayName)),
        (
          l.embassySetupOperator,
          SelectableText(s.operatorAddr, style: context.type.monoSmall),
        ),
        if (s.ownerAddr.isNotEmpty)
          (
            l.embassySetupOwner,
            SelectableText(s.ownerAddr, style: context.type.monoSmall),
          ),
        if (s.keyVersion > 0)
          (l.embassySetupKeyVersion, Text(s.keyVersion.toString())),
        if (s.txHash.isNotEmpty)
          (
            l.embassySetupTx,
            SelectableText(s.txHash, style: context.type.monoSmall),
          ),
      ],
    );
  }

  Widget _passFields(BuildContext context, {required bool unlock}) {
    final l = context.l10n;
    return Column(
      crossAxisAlignment: CrossAxisAlignment.start,
      children: [
        AppTextField(
          controller: _pass,
          label: l.embassySetupPassphrase,
          obscureText: true,
          autocorrect: false,
          enableSuggestions: false,
          errorText: unlock ? _passError : null,
          onSubmitted: unlock ? (_) => _submitPassphrase(unlock: true) : null,
        ),
        if (!unlock) ...[
          const Gap(AppSpacing.x12),
          AppTextField(
            controller: _pass2,
            label: l.embassySetupPassphraseAgain,
            obscureText: true,
            autocorrect: false,
            enableSuggestions: false,
            errorText: _passError,
          ),
        ],
        const Gap(AppSpacing.x16),
        PrimaryButton(
          label: unlock ? l.embassySetupUnlockCta : l.embassySetupVaultCta,
          isLoading: _busy,
          onPressed: _busy ? null : () => _submitPassphrase(unlock: unlock),
        ),
      ],
    );
  }
}
