// Review-before-signing sheet (F-UI-03): every field the wallet will sign,
// the contract and chain, and the digest recomputed on this device. When the
// node's digest differs from the local one the sign button stays disabled.
import 'package:agent_tale_core/agent_tale_core.dart';
import 'package:flutter/material.dart';

import '../../../../model/node/node_models.dart';
import '../../../../model/node/node_typed_data.dart';
import '../../../../service/node/google_node_wallet.dart';
import '../../../../service/node/node_session.dart';
import '../../../../service/node/node_wallet.dart';
import '../shell/node_role_labels.dart';
import 'embassy_error_note.dart';
import 'node_design.dart';
import 'node_expandable_section.dart';

/// Shows the review-before-signing dialog; returns the wallet signature, or
/// null when the user cancelled / the wallet refused / the digest did not match.
Future<String?> signNodeTypedData(
  BuildContext context, {
  required NodeTypedData data,
  required NodeWallet wallet,
  String? signer,
  String? who,
  String? what,
  String? node,
  List<(String, String)> summary = const [],
}) =>
    showNodeModalDialog<String>(
      context,
      maxWidth: 580,
      scrollable: false,
      showClose: false,
      contentPadding: EdgeInsets.zero,
      builder: (_) => SignSummarySheet(
        data: data,
        wallet: wallet,
        signer: signer,
        who: who,
        what: what,
        node: node,
        summary: summary,
      ),
    );

class SignSummarySheet extends StatefulWidget {
  const SignSummarySheet({
    super.key,
    required this.data,
    required this.wallet,
    this.signer,
    this.who,
    this.what,
    this.node,
    this.summary = const [],
  })  : onSigned = null,
        onBack = null,
        onClose = null;

  /// The same review as a step of a dialog that is already open: no second
  /// dialog, no padding or scrolling of its own. It stays busy after
  /// [onSigned] until the host replaces it, and the host dialog cannot be
  /// dismissed meanwhile.
  const SignSummarySheet.step({
    super.key,
    required this.data,
    required this.wallet,
    this.signer,
    this.who,
    this.what,
    this.node,
    this.summary = const [],
    required ValueChanged<String> this.onSigned,
    required VoidCallback this.onBack,
    required VoidCallback this.onClose,
  });

  final NodeTypedData data;
  final NodeWallet wallet;
  final String? signer;

  /// Pre-signature plain-language summary (F-UI-20): who signs, what action is
  /// authorized, and which node it affects.
  final String? who;
  final String? what;
  final String? node;

  /// Additional plain-language rows above the raw EIP-712 fields.
  final List<(String, String)> summary;

  /// Set only for [SignSummarySheet.step].
  final ValueChanged<String>? onSigned;
  final VoidCallback? onBack;
  final VoidCallback? onClose;

  @override
  State<SignSummarySheet> createState() => _SignSummarySheetState();
}

class _SignSummarySheetState extends State<SignSummarySheet> {
  late final String? _local = widget.data.localDigest();
  late final bool _matches = widget.data.digestMatches;
  bool _busy = false;
  bool _switchingNetwork = false;
  NodeError? _error;

  Future<void> _addMonadNetwork() async {
    setState(() => _switchingNetwork = true);
    try {
      await widget.wallet.switchToMonad();
    } finally {
      if (mounted) setState(() => _switchingNetwork = false);
    }
  }

  Future<void> _sign() async {
    setState(() {
      _busy = true;
      _error = null;
    });
    final want = widget.data.domain.chainId;
    if (want == kHardhatChainId && await widget.wallet.chainId() != want) {
      if (!mounted) return;
      setState(() {
        _busy = false;
        _error = const NodeError(
          status: 0,
          code: NodeLocalError.localNetworkRequired,
        );
      });
      return;
    }
    if (want == kMonadTestnetChainId && await widget.wallet.chainId() != want) {
      await widget.wallet.switchToMonad();
    }
    final sig = await widget.wallet.signTypedData(
      widget.data.toWalletJson(),
      signer: widget.signer,
    );
    if (!mounted) return;
    if (sig == null || sig.isEmpty) {
      setState(() {
        _busy = false;
        _error = missingSignature(widget.wallet);
      });
      return;
    }
    final onSigned = widget.onSigned;
    if (onSigned != null) {
      onSigned(sig);
    } else {
      Navigator.of(context).pop(sig);
    }
  }

  String _value(Object? v) {
    final s = '$v';
    return RegExp(r'^0x[0-9a-fA-F]{40}$').hasMatch(s) ? s.toLowerCase() : s;
  }

  @override
  Widget build(BuildContext context) {
    final l = context.l10n;
    final d = widget.data;
    final contract = '${d.domain.name} v${d.domain.version} · '
        '${shortAddress(d.domain.verifyingContract)}';
    final chain = '${d.domain.chainId}';
    final what = widget.what?.trim() ?? '';
    final step = widget.onSigned != null;
    final monad = d.domain.chainId == kMonadTestnetChainId
        ? TextLinkButton(
            label: l.embassySignAddMonadCta,
            icon: LineIconGlyph.network,
            onPressed: _busy || _switchingNetwork ? null : _addMonadNetwork,
          )
        : null;
    final content = Column(
      crossAxisAlignment:
          step ? CrossAxisAlignment.stretch : CrossAxisAlignment.start,
      mainAxisSize: MainAxisSize.min,
      children: [
        Row(
          crossAxisAlignment: CrossAxisAlignment.start,
          children: [
            Expanded(
              child: Semantics(
                header: true,
                child: Text(l.embassySignTitle, style: context.type.h3),
              ),
            ),
            const Gap(AppSpacing.x8),
            AppIconButton(
              icon: LineIconGlyph.close,
              tooltip: MaterialLocalizations.of(context).closeButtonTooltip,
              onPressed: _busy
                  ? null
                  : widget.onClose ?? () => Navigator.of(context).maybePop(),
            ),
          ],
        ),
        const Gap(AppSpacing.x8),
        Text(
          what.isEmpty ? l.embassySignLede : l.embassySignStatement(what),
          style: what.isEmpty ? context.type.small : context.type.body,
        ),
        const Gap(AppSpacing.x16),
        KeyValueList(
          adaptive: true,
          keyWidth: 150,
          rows: [
            if (widget.who != null && widget.who!.trim().isNotEmpty)
              (
                l.embassySignSummaryWho,
                SelectableText(
                  _value(widget.who),
                  style: context.type.monoSmall,
                ),
              ),
            if (widget.node != null && widget.node!.trim().isNotEmpty)
              (
                l.embassySignSummaryNode,
                SelectableText(
                  widget.node!,
                  style: context.type.monoSmall,
                ),
              ),
            for (final (k, v) in widget.summary) (k, Text(v)),
          ],
        ),
        NodeExpandableSection(
          label: l.embassyTechnicalDetails,
          // A mismatch is explained by the fields, so show them.
          initiallyOpen: !_matches,
          child: KeyValueList(
            adaptive: true,
            keyWidth: 150,
            rows: [
              (l.embassySignType, SelectableText(d.primaryType)),
              for (final f in d.fields)
                (
                  f.name,
                  SelectableText(
                    _value(d.message[f.name]),
                    style: context.type.monoSmall,
                  ),
                ),
              (
                l.embassySignContract,
                SelectableText(contract),
              ),
              (l.embassySignChain, Text(chain)),
              (
                l.embassySignDigest,
                SelectableText(
                  _local ?? d.serverDigest,
                  style: context.type.monoSmall,
                ),
              ),
            ],
          ),
        ),
        if (d.domain.name == kEmbassyRegistryDomainName)
          InlineNote(l.embassySignNoGasNote, tone: NoteTone.info),
        if (_matches)
          InlineNote(l.embassySignDigestOk, tone: NoteTone.ok)
        else
          const EmbassyErrorNote(
            NodeError(status: 0, code: NodeLocalError.digestMismatch),
          ),
        if (_error != null) EmbassyErrorNote(_error!),
        const Gap(AppSpacing.x16),
        if (step)
          LayoutBuilder(
            builder: (context, box) {
              // Same rule as the host dialog's own buttons.
              final stacked =
                  box.maxWidth / MediaQuery.textScalerOf(context).scale(1) <
                      AppSpacing.x120 * 4;
              final back = SecondaryButton(
                label: l.embassyProposeBack,
                size: AppButtonSize.compact,
                expand: stacked,
                onPressed: _busy ? null : widget.onBack,
              );
              final sign = PrimaryButton(
                label: l.embassySignCta,
                size: AppButtonSize.compact,
                expand: stacked,
                isLoading: _busy,
                onPressed: _matches && !_busy ? _sign : null,
              );
              if (stacked) {
                return Column(
                  crossAxisAlignment: CrossAxisAlignment.stretch,
                  children: [
                    sign,
                    const Gap(AppSpacing.x8),
                    back,
                    if (monad != null) ...[
                      const Gap(AppSpacing.x8),
                      Center(child: monad),
                    ],
                  ],
                );
              }
              return Row(
                children: [
                  back,
                  const Gap(AppSpacing.x8),
                  const Spacer(),
                  if (monad != null) ...[monad, const Gap(AppSpacing.x12)],
                  sign,
                ],
              );
            },
          )
        else
          Wrap(
            spacing: AppSpacing.x12,
            runSpacing: AppSpacing.x8,
            alignment: WrapAlignment.end,
            crossAxisAlignment: WrapCrossAlignment.center,
            children: [
              if (monad != null) monad,
              SecondaryButton(
                label: l.embassySignCancel,
                onPressed: _busy ? null : () => Navigator.of(context).pop(),
              ),
              PrimaryButton(
                label: l.embassySignCta,
                isLoading: _busy,
                onPressed: _matches && !_busy ? _sign : null,
              ),
            ],
          ),
      ],
    );
    if (step) return PopScope(canPop: !_busy, child: content);
    return Padding(
      padding: const EdgeInsets.all(AppSpacing.x24),
      child: SingleChildScrollView(child: content),
    );
  }
}
