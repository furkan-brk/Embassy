// Node sign-in (F-UI-02): wallet → nonce → personal_sign of the node's exact
// login text (checked before signing) → verify → role-based home. A wallet on
// another network is offered the Monad testnet switch, since every later
// signature on this node is typed data for that chain.
import 'package:agent_tale_core/agent_tale_core.dart';
import 'package:flutter/material.dart';

import '../../../model/node/node_models.dart';
import '../../../service/node/node_api_ops.dart';
import '../../../service/node/node_wallet.dart';
import '../../widget/node/embassy_error_note.dart';
import '../../widget/node/node_link_terms.dart' show embassyText;
import '../../widget/node/node_scope.dart';

class NodeLoginScreen extends StatefulWidget {
  const NodeLoginScreen({super.key});

  @override
  State<NodeLoginScreen> createState() => _NodeLoginScreenState();
}

class _NodeLoginScreenState extends State<NodeLoginScreen> {
  NodeError? _error;
  String? _message;
  int? _chainId;
  bool _wrongChain = false;
  SetupStatus? _setup;
  NodeError? _connectionError;
  bool _started = false;
  final _pass = TextEditingController();
  bool _unlocking = false;
  NodeError? _unlockError;

  @override
  void dispose() {
    _pass.dispose();
    super.dispose();
  }

  /// A registered node restarts with its vault locked and refuses logins until
  /// it is opened; the setup screen is owner-only, so the unlock lives here.
  bool get _needsUnlock =>
      _setup != null &&
      _setup!.state == SetupState.registered &&
      !_setup!.vaultUnlocked;

  Future<void> _unlock() async {
    final pass = _pass.text;
    if (pass.isEmpty) return;
    setState(() {
      _unlocking = true;
      _unlockError = null;
    });
    final r = await NodeScope.of(context).session.api.setupUnlock(pass);
    if (!mounted) return;
    setState(() {
      _unlocking = false;
      _unlockError = r.error;
      if (r.data != null) {
        _setup = r.data;
        _pass.clear();
      }
    });
  }

  @override
  void didChangeDependencies() {
    super.didChangeDependencies();
    if (_started) return;
    _started = true;
    _checkChain();
    _loadSetup();
  }

  Future<void> _loadSetup() async {
    if (_connectionError != null) setState(() => _connectionError = null);
    final r = await NodeScope.of(context).session.api.setupStatus();
    if (!mounted) return;
    setState(() {
      _setup = r.data;
      _connectionError = r.error;
    });
  }

  Future<void> _checkChain() async {
    final id = await NodeScope.of(context).session.wallet.chainId();
    if (!mounted) return;
    final wrong = id != null && id != kMonadTestnetChainId;
    if (wrong != _wrongChain || id != _chainId) {
      setState(() {
        _chainId = id;
        _wrongChain = wrong;
      });
    }
  }

  Future<void> _switch() async {
    await NodeScope.of(context).session.wallet.switchToMonad();
    if (mounted) await _checkChain();
  }

  Future<void> _signIn() async {
    setState(() => _error = null);
    final err = await NodeScope.of(context).session.signIn(
      onMessage: (message) {
        if (mounted) setState(() => _message = message);
      },
    );
    if (!mounted) return;
    setState(() {
      _message = null;
      _error = err;
    });
  }

  @override
  Widget build(BuildContext context) {
    final l = context.l10n;
    final scope = NodeScope.of(context);
    final session = scope.session;
    return AuthPageFrame(
      maxWidth: 480,
      child: AuthCardFrame(
        contentAlignment: CrossAxisAlignment.start,
        children: [
          const BrandWordmark(
            product: BrandProduct.embassyTail,
            showMark: true,
          ),
          const Gap(AppSpacing.x24),
          Text(l.embassyNodeLoginEyebrow, style: context.type.eyebrow),
          const Gap(AppSpacing.x8),
          Text(l.embassyNodeLoginTitle, style: context.type.h2),
          const Gap(AppSpacing.x12),
          Text(l.embassyNodeLoginLede, style: context.type.lede),
          const Gap(AppSpacing.x20),
          KeyValueList(
            adaptive: true,
            keyWidth: 110,
            rows: [
              (
                l.embassyNodeAddressLabel,
                SelectableText(
                  session.api.baseUrl,
                  style: context.type.monoSmall,
                ),
              ),
            ],
          ),
          if (_connectionError != null) ...[
            EmbassyErrorNote(_connectionError!),
            SecondaryButton(label: l.commonRetry, onPressed: _loadSetup),
          ] else if (_setup == null)
            const AppSpinner(size: AppSpinnerSize.lg),
          if (_wrongChain) ...[
            InlineNote(l.embassyNodeNetworkWrong, tone: NoteTone.warn),
            SecondaryButton(
              label: l.embassyNodeNetworkSwitch,
              onPressed: _switch,
            ),
            const Gap(AppSpacing.x8),
          ],
          if (_setup != null && _setup!.state != SetupState.registered) ...[
            InlineNote(l.embassyNodeNotSetUp, tone: NoteTone.warn),
            SecondaryButton(
              label: l.embassyNodeOpenSetup,
              onPressed: () => context.goNode('/setup'),
            ),
            const Gap(AppSpacing.x8),
          ],
          if (_needsUnlock) ...[
            InlineNote(
              embassyText(
                context,
                'Düğüm yeniden başladı; kasa kilitli. Girişten önce kasa parolasıyla açın.',
                'The node restarted with its vault locked. Open it with the vault passphrase before signing in.',
              ),
              tone: NoteTone.warn,
            ),
            const Gap(AppSpacing.x8),
            AppTextField(
              controller: _pass,
              label: embassyText(context, 'Kasa parolası', 'Vault passphrase'),
              obscureText: true,
              dense: true,
              onSubmitted: (_) => _unlock(),
            ),
            if (_unlockError != null) EmbassyErrorNote(_unlockError!),
            const Gap(AppSpacing.x8),
            SecondaryButton(
              label: embassyText(context, 'Kasayı aç', 'Unlock vault'),
              isLoading: _unlocking,
              onPressed: _unlocking ? null : _unlock,
            ),
            const Gap(AppSpacing.x12),
          ],
          if (_message != null) ...[
            SelectableText(_message!, style: context.type.monoSmall),
            const Gap(AppSpacing.x12),
          ],
          if (_error != null) EmbassyErrorNote(_error!),
          const Gap(AppSpacing.x16),
          PrimaryButton(
            label: l.embassyNodeLoginCta,
            icon: LineIconGlyph.wallet,
            expand: true,
            isLoading: session.busy,
            onPressed:
                session.busy || _wrongChain || _setup == null ? null : _signIn,
          ),
          if (!_wrongChain && _chainId != kMonadTestnetChainId) ...[
            const Gap(AppSpacing.x8),
            TextLinkButton(
              label: l.embassySignAddMonadCta,
              icon: LineIconGlyph.network,
              onPressed: session.busy ? null : _switch,
            ),
          ],
        ],
      ),
    );
  }
}
