// Node sign-in (F-UI-02): wallet → nonce → personal_sign of the node's exact
// login text (checked before signing) → verify → role-based home. A wallet on
// another network is offered the Monad testnet switch, since every later
// signature on this node is typed data for that chain.
import 'package:agent_tale_core/agent_tale_core.dart';
import 'package:flutter/material.dart';
import 'package:go_router/go_router.dart';

import '../../../model/node/node_models.dart';
import '../../../service/node/node_wallet.dart';
import '../../widget/node/embassy_error_note.dart';
import '../../widget/node/node_scope.dart';

class NodeLoginScreen extends StatefulWidget {
  const NodeLoginScreen({super.key});

  @override
  State<NodeLoginScreen> createState() => _NodeLoginScreenState();
}

class _NodeLoginScreenState extends State<NodeLoginScreen> {
  NodeError? _error;
  int? _chainId;
  bool _wrongChain = false;
  SetupStatus? _setup;

  @override
  void didChangeDependencies() {
    super.didChangeDependencies();
    _checkChain();
    _loadSetup();
  }

  Future<void> _loadSetup() async {
    final r = await NodeScope.of(context).session.api.setupStatus();
    if (mounted && r.ok) setState(() => _setup = r.data);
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
    await _checkChain();
  }

  Future<void> _signIn() async {
    setState(() => _error = null);
    final err = await NodeScope.of(context).session.signIn();
    if (!mounted) return;
    setState(() => _error = err);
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
          Text(l.embassyNodeLoginEyebrow, style: context.type.eyebrow),
          const Gap(AppSpacing.x8),
          Text(l.embassyNodeLoginTitle, style: context.type.h2),
          const Gap(AppSpacing.x12),
          Text(l.embassyNodeLoginLede, style: context.type.lede),
          const Gap(AppSpacing.x20),
          KeyValueList(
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
              onPressed: () => context.go('/setup'),
            ),
            const Gap(AppSpacing.x8),
          ],
          if (_error != null) EmbassyErrorNote(_error!),
          const Gap(AppSpacing.x16),
          PrimaryButton(
            label: l.embassyNodeLoginCta,
            icon: LineIconGlyph.wallet,
            expand: true,
            isLoading: session.busy,
            onPressed: session.busy ? null : _signIn,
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
