// "What went wrong + what to do" for every node error (F-UI-01): the node's
// own localized message/next_step, the shared catalogue when the body is
// empty, client-side copy for failures that never reached the node, and the
// request id to quote when asking for help.
import 'package:agent_tale_core/agent_tale_core.dart';
import 'package:agent_tale_core/embassy/embassy_error_catalogue.dart';
import 'package:flutter/material.dart';

import '../../../../model/node/node_models.dart';
import '../../../../service/node/node_api.dart';
import '../../../../service/node/node_session.dart';

/// Message and next step for [e] in the current locale.
(String, String) embassyErrorCopy(BuildContext context, NodeError e) {
  final l = context.l10n;
  switch (e.code) {
    case NodeLocalError.walletUnavailable:
      return (
        l.embassyNodeErrWalletUnavailable,
        l.embassyNodeErrWalletUnavailableNext,
      );
    case NodeLocalError.signCancelled:
      return (l.embassyNodeErrSignCancelled, l.embassyNodeErrSignCancelledNext);
    case NodeLocalError.googleWallet:
      return (l.embassyNodeErrGoogleWallet, l.embassyNodeErrGoogleWalletNext);
    case NodeLocalError.googleSignature:
      return (
        l.embassyNodeErrGoogleSignature,
        l.embassyNodeErrGoogleSignatureNext,
      );
    case NodeLocalError.localNetworkRequired:
      return (l.embassyLocalNetworkRequired, l.embassyLocalNetworkNext);
    case NodeLocalError.networkSwitchFailed:
      return (l.embassyFeedbackSwitchNetworkFailed, '');
    case NodeLocalError.messageMismatch:
      return (
        l.embassyNodeErrMessageMismatch,
        l.embassyNodeErrMessageMismatchNext,
      );
    case NodeLocalError.digestMismatch:
      return (
        l.embassyNodeErrDigestMismatch,
        l.embassyNodeErrDigestMismatchNext,
      );
  }
  if (e.code == NodeApi.badResponse) {
    return (l.embassyNodeErrBadResponse, l.embassyNodeErrBadResponseNext);
  }
  if (e.isTransport) {
    return (l.embassyNodeErrUnreachable, l.embassyNodeErrUnreachableNext);
  }
  // Keep more specific server guidance while its language matches the UI.
  if (e.message.isNotEmpty &&
      (e.language.isEmpty || e.language == l.localeName)) {
    return (e.message, e.nextStep);
  }
  final entry = EmbassyErrorCatalogue.entries[e.code.toUpperCase()];
  if (entry != null) {
    final locale = Localizations.localeOf(context).languageCode;
    return (entry.message(locale: locale), entry.nextStep(locale: locale));
  }
  if (e.code == NodeLocalError.roleMissing) {
    return (l.embassyNodeErrNoRole, l.embassyNodeErrNoRoleNext);
  }
  return (l.embassyNodeErrUnknown, '');
}

String embassyErrorDetail(AppLocalizations l, NodeError error) =>
    switch (error.detailCode) {
      'endpoint_format' => l.embassyDetailEndpointFormat,
      'settings' => l.embassyDetailSettings,
      'provider_locked' => l.embassyDetailProviderLocked,
      'provider_unknown' => l.embassyDetailProviderUnknown,
      'cloud_disabled' => l.embassyDetailCloudDisabled,
      'model_id' => l.embassyDetailModelId,
      'data_class' => l.embassyDetailDataClass,
      'cidr' => l.embassyDetailCidr,
      'model_test' => l.embassyDetailModelTest,
      'model_endpoint' => l.embassyDetailModelEndpoint,
      'identity' => l.embassyDetailIdentity,
      'dispute' => l.embassyDetailDispute,
      'file_type' => l.embassyDetailFileType,
      'file_old_excel' => l.embassyDetailFileOldExcel,
      'file_macros' => l.embassyDetailFileMacros,
      'file_encrypted' => l.embassyDetailFileEncrypted,
      'file_unreadable' => l.embassyDetailFileUnreadable,
      'file_empty' => l.embassyDetailFileEmpty,
      'file_too_large' => l.embassyDetailFileTooLarge,
      'file_sheet' => l.embassyDetailFileSheet,
      'file_header_row' => l.embassyDetailFileHeaderRow,
      _ => error.detail,
    };

/// Code, status and request id: what to quote when asking for help.
String embassyErrorMeta(NodeError e, {String Function(String id)? requestId}) =>
    [
      if (e.code.isNotEmpty) e.code,
      if (e.status > 0) '${e.status}',
      if (e.requestId.isNotEmpty) requestId?.call(e.requestId) ?? e.requestId,
    ].join(' · ');

class EmbassyErrorNote extends StatelessWidget {
  const EmbassyErrorNote(this.error, {super.key, this.onRetry});
  final NodeError error;
  final VoidCallback? onRetry;

  @override
  Widget build(BuildContext context) {
    final (message, next) = embassyErrorCopy(context, error);
    final meta = embassyErrorMeta(
      error,
      requestId: context.l10n.embassyNodeRequestId,
    );
    return Semantics(
      liveRegion: true,
      container: true,
      child: Column(
        crossAxisAlignment: CrossAxisAlignment.start,
        mainAxisSize: MainAxisSize.min,
        children: [
          InlineNote(message, tone: NoteTone.error),
          if (next.isNotEmpty)
            Padding(
              padding: const EdgeInsets.only(left: InlineNote.textIndent),
              child: Text(next, style: context.type.small),
            ),
          if (error.detail.isNotEmpty)
            Padding(
              padding: const EdgeInsets.only(
                left: AppSpacing.x14,
                top: AppSpacing.x4,
              ),
              child: SelectableText(
                embassyErrorDetail(context.l10n, error),
                style: context.type.monoSmall,
              ),
            ),
          if (meta.isNotEmpty)
            Padding(
              padding: const EdgeInsets.only(
                left: InlineNote.textIndent,
                top: AppSpacing.x4,
              ),
              child: SelectableText(meta, style: context.type.monoMicro),
            ),
          if (onRetry != null) ...[
            const Gap(AppSpacing.x8),
            TextLinkButton(
              label: context.l10n.embassySettingsRetry,
              onPressed: onRetry,
            ),
          ],
        ],
      ),
    );
  }
}
