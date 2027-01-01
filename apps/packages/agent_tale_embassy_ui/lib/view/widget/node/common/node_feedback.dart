// What a node screen or dialog says about an action goes through the shared
// snackbar, which SnackBarHost keeps above open dialogs. EmbassyErrorNote
// stays for what must not vanish: content that did not load, security warnings
// and the result of a test the user ran.
import 'package:agent_tale_core/agent_tale_core.dart';
import 'package:flutter/material.dart';
import 'package:flutter/services.dart';

import '../../../../model/node/node_models.dart';
import '../../../../service/node/node_wallet.dart';
import 'embassy_error_note.dart';

/// Shows why an action failed and what to do next. An error the node answered
/// with also offers its code, request id and technical detail to copy.
void showEmbassyError(BuildContext context, NodeError error) {
  final (message, next) = embassyErrorCopy(context, error);
  final details = [
    embassyErrorMeta(error),
    if (error.detail.isNotEmpty) embassyErrorDetail(context.l10n, error),
  ].join('\n');
  final copied = context.l10n.embassyCopied;
  final copyFailed = context.l10n.embassyCopyError;
  AppSnackBar.error(
    context,
    next.isEmpty ? message : '$message\n$next',
    action: error.status == 0 && error.requestId.isEmpty
        ? null
        : SnackBarAction(
            label: context.l10n.embassyFeedbackCopyDetails,
            onPressed: () async {
              // The page may be gone by the time this is tapped.
              try {
                await Clipboard.setData(ClipboardData(text: details));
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
      context.l10n.embassyFeedbackYourWalletIsOnMonadTestnet,
    );
  } else {
    AppSnackBar.error(
      context,
      context.l10n.embassyFeedbackSwitchNetworkFailed,
    );
  }
}
