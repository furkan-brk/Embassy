// Node sign-in (F-UI-02): wallet → nonce → personal_sign of the node's exact
// login text (checked before signing) → verify → role-based home. A wallet on
// another network is offered the Monad testnet switch, since every later
// signature on this node is typed data for that chain.
import 'dart:async';

import 'package:agent_tale_core/agent_tale_core.dart';
import 'package:flutter/material.dart';
import 'package:google_sign_in/google_sign_in.dart';

import '../../../../model/node/node_models.dart';
import '../../../../service/node/google_node_wallet.dart';
import '../../../../service/node/node_api_ops.dart';
import '../../../../service/node/node_wallet.dart';
import '../../../widget/node/common/embassy_error_note.dart';
import '../../../widget/node/common/node_feedback.dart';
import '../../../widget/node/shell/node_language_menu.dart';
import '../../../widget/node/shell/node_scope.dart';

class NodeLoginScreen extends StatefulWidget {
  const NodeLoginScreen({super.key});

  @override
  State<NodeLoginScreen> createState() => _NodeLoginScreenState();
}

class _NodeLoginScreenState extends State<NodeLoginScreen> {
  String? _message;
  int? _chainId;
  bool _wrongChain = false;
  SetupStatus? _setup;
  NodeError? _connectionError;
  bool _started = false;
  final _pass = TextEditingController();
  bool _unlocking = false;
  bool _openingGoogle = false;
  StreamSubscription<GoogleSignInAuthenticationEvent>? _googleEvents;

  @override
  void dispose() {
    _googleEvents?.cancel();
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
    setState(() => _unlocking = true);
    final r = await NodeScope.of(context).session.api.setupUnlock(pass);
    if (!mounted) return;
    setState(() {
      _unlocking = false;
      if (r.data != null) {
        _setup = r.data;
        _pass.clear();
      }
    });
    if (!r.ok) showEmbassyError(context, r.error!);
  }

  @override
  void didChangeDependencies() {
    super.didChangeDependencies();
    if (_started) return;
    _started = true;
    _checkChain();
    _loadSetup();
    _listenToGoogle();
  }

  GoogleNodeWallet? get _google {
    final wallet = NodeScope.of(context).session.wallet;
    return wallet is GoogleNodeWallet ? wallet : null;
  }

  void _listenToGoogle() {
    final clientId = _google?.googleClientId ?? '';
    if (clientId.isEmpty) return;
    final google = GoogleAuthService.instance;
    _googleEvents = google.authenticationEvents.listen(
      (event) {
        if (event is! GoogleSignInAuthenticationEventSignIn) return;
        final idToken = google.idTokenFor(event.user);
        if (idToken != null) _signInWithGoogle(idToken);
      },
      onError: (Object e) => SnackBarService.log('GoogleAuth: $e'),
    );
    unawaited(google.initialize(clientId));
  }

  Future<void> _signInWithGoogle([String? idToken]) async {
    final google = _google;
    if (google == null ||
        _openingGoogle ||
        NodeScope.of(context).session.busy) {
      return;
    }
    setState(() => _openingGoogle = true);
    final err = await google.open(idToken);
    if (!mounted) return;
    setState(() => _openingGoogle = false);
    if (err != null) {
      showEmbassyError(context, err);
      return;
    }
    await _signIn();
  }

  Future<void> _signInWithBrowserWallet() {
    _google?.clear();
    return _signIn();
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
    if (kEmbassyLocalChain) return;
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
    await switchWalletToMonad(context, NodeScope.of(context).session.wallet);
    if (mounted) await _checkChain();
  }

  Future<void> _signIn() async {
    final err = await NodeScope.of(context).session.signIn(
      onMessage: (message) {
        if (mounted) setState(() => _message = message);
      },
    );
    if (!mounted) return;
    setState(() => _message = null);
    if (err != null) showEmbassyError(context, err);
  }

  @override
  Widget build(BuildContext context) {
    final l = context.l10n;
    final scope = NodeScope.of(context);
    final session = scope.session;
    final google = _google;
    final busy = session.busy || _openingGoogle;
    return AuthPageFrame(
      maxWidth: 480,
      child: AuthCardFrame(
        contentAlignment: CrossAxisAlignment.start,
        children: [
          const Align(
            alignment: Alignment.centerRight,
            child: NodeLanguageMenu(),
          ),
          const BrandWordmark(
            product: BrandProduct.embassy,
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
            const Gap(AppSpacing.x12),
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
              context.l10n.embassyLoginVaultLocked,
              tone: NoteTone.warn,
            ),
            const Gap(AppSpacing.x8),
            AppTextField(
              controller: _pass,
              label: context.l10n.embassyLoginVaultPassphrase,
              obscureText: true,
              dense: true,
              onSubmitted: (_) => _unlock(),
            ),
            const Gap(AppSpacing.x8),
            SecondaryButton(
              label: context.l10n.embassyLoginUnlockVault,
              isLoading: _unlocking,
              onPressed: _unlocking ? null : _unlock,
            ),
            const Gap(AppSpacing.x12),
          ],
          if (_message != null) ...[
            SelectableText(_message!, style: context.type.monoSmall),
            const Gap(AppSpacing.x12),
          ],
          const Gap(AppSpacing.x16),
          PrimaryButton(
            label: l.embassyNodeLoginCta,
            icon: LineIconGlyph.wallet,
            expand: true,
            isLoading: session.busy && !(google?.active ?? false),
            onPressed: busy || _wrongChain || _setup == null
                ? null
                : _signInWithBrowserWallet,
          ),
          if (google != null && _setup != null) ...[
            if (google.googleClientId.isNotEmpty) ...[
              const Gap(AppSpacing.x12),
              IgnorePointer(ignoring: busy, child: const GoogleSignInButton()),
            ] else if (google.hasPlatformAccount) ...[
              const Gap(AppSpacing.x12),
              SecondaryButton(
                label: l.authGoogle,
                icon: LineIconGlyph.google,
                expand: true,
                onPressed: busy ? null : _signInWithGoogle,
              ),
            ],
            if (busy && (_openingGoogle || google.active)) ...[
              const Gap(AppSpacing.x12),
              const Center(child: AppSpinner(size: AppSpinnerSize.sm)),
            ] else if (google.address case final address?) ...[
              const Gap(AppSpacing.x12),
              InlineNote(l.embassyGoogleWalletNoRole, tone: NoteTone.info),
              SelectableText(address, style: context.type.monoSmall),
            ],
          ],
          if (!kEmbassyLocalChain &&
              !_wrongChain &&
              _chainId != kMonadTestnetChainId) ...[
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
