// Review-before-signing sheet (F-UI-03): every field the wallet will sign,
// the contract and chain, and the digest recomputed on this device. When the
// node's digest differs from the local one the sign button stays disabled.
import 'package:agent_tale_core/agent_tale_core.dart';
import 'package:flutter/material.dart';

import '../../../model/node/node_models.dart';
import '../../../model/node/node_typed_data.dart';
import '../../../service/node/node_session.dart';
import '../../../service/node/node_wallet.dart';
import 'embassy_error_note.dart';
import 'node_role_labels.dart';

/// Shows the sheet; returns the wallet signature, or null when the user
/// cancelled / the wallet refused / the digest did not match.
Future<String?> signNodeTypedData(
  BuildContext context, {
  required NodeTypedData data,
  required NodeWallet wallet,
  String? signer,
  List<(String, String)> summary = const [],
}) =>
    AppSheet.show<String>(
      context,
      builder: (_) => SignSummarySheet(
        data: data,
        wallet: wallet,
        signer: signer,
        summary: summary,
      ),
    );

class SignSummarySheet extends StatefulWidget {
  const SignSummarySheet({
    super.key,
    required this.data,
    required this.wallet,
    this.signer,
    this.summary = const [],
  });

  final NodeTypedData data;
  final NodeWallet wallet;
  final String? signer;

  /// Plain-language rows above the raw fields ("Counterparty", "Runs"…).
  final List<(String, String)> summary;

  @override
  State<SignSummarySheet> createState() => _SignSummarySheetState();
}

class _SignSummarySheetState extends State<SignSummarySheet> {
  late final String? _local = widget.data.localDigest();
  late final bool _matches = widget.data.digestMatches;
  bool _busy = false;
  NodeError? _error;

  Future<void> _sign() async {
    setState(() {
      _busy = true;
      _error = null;
    });
    final want = widget.data.domain.chainId;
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
        _error = const NodeError(
          status: 0,
          code: NodeLocalError.signCancelled,
        );
      });
      return;
    }
    Navigator.of(context).pop(sig);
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
    return Padding(
      padding: const EdgeInsets.all(AppSpacing.x24),
      child: SingleChildScrollView(
        child: Column(
          crossAxisAlignment: CrossAxisAlignment.start,
          mainAxisSize: MainAxisSize.min,
          children: [
            Text(l.embassySignTitle, style: context.type.h3),
            const Gap(AppSpacing.x8),
            Text(l.embassySignLede, style: context.type.small),
            const Gap(AppSpacing.x16),
            KeyValueList(
              keyWidth: 150,
              rows: [
                for (final (k, v) in widget.summary) (k, Text(v)),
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
            if (_matches)
              InlineNote(l.embassySignDigestOk, tone: NoteTone.ok)
            else
              const EmbassyErrorNote(
                NodeError(status: 0, code: NodeLocalError.digestMismatch),
              ),
            if (_error != null) EmbassyErrorNote(_error!),
            const Gap(AppSpacing.x16),
            Wrap(
              spacing: AppSpacing.x12,
              runSpacing: AppSpacing.x8,
              alignment: WrapAlignment.end,
              children: [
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
        ),
      ),
    );
  }
}
