// What a node screen says about an action goes through the shared snackbar.
// EmbassyErrorNote stays for what must not vanish: a page that did not load,
// and errors inside a dialog (a snackbar would sit behind its barrier).
import 'package:agent_tale_core/agent_tale_core.dart';
import 'package:flutter/material.dart';
import 'package:flutter/services.dart';

import '../../../model/node/node_models.dart';
import '../../../service/node/node_wallet.dart';
import 'embassy_error_note.dart';
import 'node_link_terms.dart';

/// Shows why an action failed and what to do next. An error the node answered
/// with also offers its code and request id to copy.
void showEmbassyError(BuildContext context, NodeError error) {
  final (message, next) = embassyErrorCopy(context, error);
  final copied = context.l10n.embassyCopied;
  final copyFailed = context.l10n.embassyCopyError;
  AppSnackBar.error(
    context,
    next.isEmpty ? message : '$message\n$next',
    action: error.status == 0 && error.requestId.isEmpty
        ? null
        : SnackBarAction(
            label: embassyText(context, 'Ayrıntıyı kopyala', 'Copy details'),
            onPressed: () async {
              // The page may be gone by the time this is tapped.
              final text = embassyErrorMeta(error);
              try {
                await Clipboard.setData(ClipboardData(text: text));
                SnackBarService.success(copied);
              } catch (_) {
                SnackBarService.error(copyFailed);
              }
            },
          ),
  );
}

/// A refresh behind a page that already has content failed. [previous] is the
/// last refresh's error: the same one is not announced again.
void showEmbassyRefreshError(
  BuildContext context,
  NodeError? error, {
  required NodeError? previous,
}) {
  if (error == null || error.code == previous?.code) return;
  showEmbassyError(context, error);
}

/// Asks the wallet to add and select Monad testnet and says how it went. The
/// wallet call itself does not report a refusal, so the chain is read back.
Future<void> switchWalletToMonad(
  BuildContext context,
  NodeWallet wallet,
) async {
  int? chain;
  try {
    await wallet.switchToMonad();
    chain = await wallet.chainId();
  } catch (e) {
    SnackBarService.log('switchToMonad: $e');
  }
  if (!context.mounted) return;
  if (chain == kMonadTestnetChainId) {
    AppSnackBar.success(
      context,
      embassyText(
        context,
        'Cüzdanınız Monad Testnet ağında.',
        'Your wallet is on Monad Testnet.',
      ),
    );
  } else {
    AppSnackBar.error(
      context,
      embassyText(
        context,
        'Monad Testnet ağına geçilemedi. Cüzdanınızı açıp isteği onaylayın.',
        'Could not switch to Monad Testnet. Open your wallet and approve the '
            'request.',
      ),
    );
  }
}
