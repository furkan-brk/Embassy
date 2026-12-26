import 'package:flutter/widgets.dart';

import '../l10n/gen/app_localizations.dart';

/// Canonical error catalogue for the Agent Tale Embassy Node (Plan §16.1,
/// §8 F-GW-07, F-UI-01).
///
/// Mirrors `services/mcpbase-service/gateway/errcatalog.go` and is verified
/// against `services/mcpbase-service/gateway/testdata/error_catalogue.json`
/// in `test/embassy_error_catalogue_test.dart`.
class EmbassyErrorEntry {
  final String code;
  final int httpStatus;
  final String Function(AppLocalizations) _message;
  final String Function(AppLocalizations) _next;
  const EmbassyErrorEntry(
    this.code,
    this.httpStatus,
    this._message,
    this._next,
  );

  AppLocalizations _language(String locale) => lookupAppLocalizations(
        Locale(locale.toLowerCase().startsWith('tr') ? 'tr' : 'en'),
      );
  String message({String locale = 'en'}) => _message(_language(locale));
  String nextStep({String locale = 'en'}) => _next(_language(locale));
  String get messageEn => message();
  String get nextStepEn => nextStep();
  String get messageTr => message(locale: 'tr');
  String get nextStepTr => nextStep(locale: 'tr');
}

class EmbassyResolvedError {
  final String code;
  final int httpStatus;
  final String message;
  final String nextStep;
  final String requestId;

  const EmbassyResolvedError({
    required this.code,
    required this.httpStatus,
    required this.message,
    required this.nextStep,
    required this.requestId,
  });
}

class EmbassyErrorCatalogue {
  EmbassyErrorCatalogue._();

  static const String codeAuthFailed = 'AUTH_FAILED';
  static const String codeWalletBlocked = 'WALLET_BLOCKED';
  static const String codeRoleMissing = 'ROLE_MISSING';
  static const String codeRpcUnreachable = 'RPC_UNREACHABLE';
  static const String codeLlmUnreachable = 'LLM_UNREACHABLE';
  static const String codeLlmBadAnswer = 'LLM_BAD_ANSWER';
  static const String codeSsrfBlocked = 'SSRF_BLOCKED';
  static const String codeSpecParse = 'SPEC_PARSE';
  static const String codePeerUntrusted = 'PEER_UNTRUSTED';
  static const String codeTermsMismatch = 'TERMS_MISMATCH';
  static const String codeAgreementNotActive = 'AGREEMENT_NOT_ACTIVE';
  static const String codeQuotaExhausted = 'QUOTA_EXHAUSTED';
  static const String codeToolDenied = 'TOOL_DENIED';
  static const String codeSignatureInvalid = 'SIGNATURE_INVALID';
  static const String codeReportVoid = 'REPORT_VOID';
  static const String codeHashMismatch = 'HASH_MISMATCH';
  static const String codeStorageFull = 'STORAGE_FULL';
  static const String codeUnsupportedVersion = 'UNSUPPORTED_VERSION';
  static const String codePayloadTooLarge = 'PAYLOAD_TOO_LARGE';
  static const String codeRateLimited = 'RATE_LIMITED';
  static const String codeForbiddenRoute = 'FORBIDDEN_ROUTE';
  static const String codeAdminCannotApprove = 'ADMIN_CANNOT_APPROVE';
  static const String codeOfficerPendingChain = 'OFFICER_PENDING_ONCHAIN';
  static const String codeSetupInvalidState = 'SETUP_INVALID_STATE';
  static const String codePassphraseTooShort = 'PASSPHRASE_TOO_SHORT';
  static const String codePassphraseIncorrect = 'PASSPHRASE_INCORRECT';
  static const String codeVaultLocked = 'VAULT_LOCKED';
  static const String codeTemplateInvalid = 'TEMPLATE_INVALID';
  static const String codeRunLimitReached = 'RUN_LIMIT_REACHED';
  static const String codePeerReplay = 'PEER_REPLAY';
  static const String codePeerClockSkew = 'PEER_CLOCK_SKEW';
  static const String codeNotOfficer = 'NOT_OFFICER';
  static const String codeTamperDetected = 'TAMPER_DETECTED';
  static const String codeToolConfidential = 'TOOL_CONFIDENTIAL';
  static const String codeRerunLimitReached = 'RERUN_LIMIT_REACHED';
  static const String codeDryRunRequired = 'DRY_RUN_REQUIRED';
  static const String codeForbidden = 'FORBIDDEN';
  static const String codeConflict = 'CONFLICT';
  static const String codeUpstreamFailed = 'UPSTREAM_FAILED';
  static const String codeServiceUnavailable = 'SERVICE_UNAVAILABLE';
  static const String codeUpstreamTimeout = 'UPSTREAM_TIMEOUT';
  static const String codeNotFound = 'NOT_FOUND';
  static const String codeBadRequest = 'BAD_REQUEST';
  static const String codeMethodNotAllowed = 'METHOD_NOT_ALLOWED';
  static const String codeConfigInvalid = 'CONFIG_INVALID';
  static const String codeInternal = 'INTERNAL';
  static const String codeNodeFrozen = 'NODE_FROZEN';
  static const String codeNodeInactive = 'NODE_INACTIVE';
  static const String codeOwnerMismatch = 'OWNER_MISMATCH';
  static const String codeInsufficientGas = 'INSUFFICIENT_GAS';
  static const String codeTxAmbiguous = 'TX_AMBIGUOUS';
  static const String codeContractRevert = 'CONTRACT_REVERT';
  static const String codeLinkNotActive = 'LINK_NOT_ACTIVE';
  static const String codeLinkState = 'LINK_STATE';
  static const String codeScopeMismatch = 'SCOPE_MISMATCH';
  static const String codeJobState = 'JOB_STATE';
  static const String codeKeyStale = 'KEY_STALE';
  static const String codeChainWritesDisabled = 'CHAIN_WRITES_DISABLED';
  static const String codeNoToolCall = 'NO_TOOL_CALL';
  static const String codeJobRejected = 'JOB_REJECTED';
  static const String codeJobRejectedPolicyScope = 'JOB_REJECTED_POLICY_SCOPE';
  static const String codeJobRejectedQuota = 'JOB_REJECTED_QUOTA';
  static const String codeJobRejectedSize = 'JOB_REJECTED_SIZE';
  static const String codeJobRejectedLink = 'JOB_REJECTED_LINK';
  static const String codeJobRejectedOfficer = 'JOB_REJECTED_OFFICER';
  static const String codeJobRejectedKeyRevoked = 'JOB_REJECTED_KEY_REVOKED';
  static const String codeJobRejectedBlobFetch = 'JOB_REJECTED_BLOB_FETCH';
  static const String codeJobRejectedDuplicateBlob =
      'JOB_REJECTED_DUPLICATE_BLOB';
  static const String codePairCodeInvalid = 'PAIR_CODE_INVALID';
  static const String codeDeviceRevoked = 'DEVICE_REVOKED';
  static const String codePushNotConfigured = 'PUSH_NOT_CONFIGURED';
  static const String codeDeviceMismatch = 'DEVICE_MISMATCH';

  static final entries = Map<String, EmbassyErrorEntry>.unmodifiable({
    codeAdminCannotApprove: EmbassyErrorEntry(
      codeAdminCannotApprove,
      403,
      (l) => l.embassyErrorAdminCannotApprove,
      (l) => l.embassyErrorAdminCannotApproveNext,
    ),
    codeAgreementNotActive: EmbassyErrorEntry(
      codeAgreementNotActive,
      409,
      (l) => l.embassyErrorAgreementNotActive,
      (l) => l.embassyErrorAgreementNotActiveNext,
    ),
    codeAuthFailed: EmbassyErrorEntry(
      codeAuthFailed,
      401,
      (l) => l.embassyErrorAuthFailed,
      (l) => l.embassyErrorAuthFailedNext,
    ),
    codeBadRequest: EmbassyErrorEntry(
      codeBadRequest,
      400,
      (l) => l.embassyErrorBadRequest,
      (l) => l.embassyErrorBadRequestNext,
    ),
    codeChainWritesDisabled: EmbassyErrorEntry(
      codeChainWritesDisabled,
      503,
      (l) => l.embassyErrorChainWritesDisabled,
      (l) => l.embassyErrorChainWritesDisabledNext,
    ),
    codeConfigInvalid: EmbassyErrorEntry(
      codeConfigInvalid,
      500,
      (l) => l.embassyErrorConfigInvalid,
      (l) => l.embassyErrorConfigInvalidNext,
    ),
    codeConflict: EmbassyErrorEntry(
      codeConflict,
      409,
      (l) => l.embassyErrorConflict,
      (l) => l.embassyErrorConflictNext,
    ),
    codeContractRevert: EmbassyErrorEntry(
      codeContractRevert,
      409,
      (l) => l.embassyErrorContractRevert,
      (l) => l.embassyErrorContractRevertNext,
    ),
    codeDeviceMismatch: EmbassyErrorEntry(
      codeDeviceMismatch,
      403,
      (l) => l.embassyErrorDeviceMismatch,
      (l) => l.embassyErrorDeviceMismatchNext,
    ),
    codeDeviceRevoked: EmbassyErrorEntry(
      codeDeviceRevoked,
      401,
      (l) => l.embassyErrorDeviceRevoked,
      (l) => l.embassyErrorDeviceRevokedNext,
    ),
    codeDryRunRequired: EmbassyErrorEntry(
      codeDryRunRequired,
      409,
      (l) => l.embassyErrorDryRunRequired,
      (l) => l.embassyErrorDryRunRequiredNext,
    ),
    codeForbidden: EmbassyErrorEntry(
      codeForbidden,
      403,
      (l) => l.embassyErrorForbidden,
      (l) => l.embassyErrorForbiddenNext,
    ),
    codeForbiddenRoute: EmbassyErrorEntry(
      codeForbiddenRoute,
      403,
      (l) => l.embassyErrorForbiddenRoute,
      (l) => l.embassyErrorForbiddenRouteNext,
    ),
    codeHashMismatch: EmbassyErrorEntry(
      codeHashMismatch,
      422,
      (l) => l.embassyErrorHashMismatch,
      (l) => l.embassyErrorHashMismatchNext,
    ),
    codeInsufficientGas: EmbassyErrorEntry(
      codeInsufficientGas,
      409,
      (l) => l.embassyErrorInsufficientGas,
      (l) => l.embassyErrorInsufficientGasNext,
    ),
    codeInternal: EmbassyErrorEntry(
      codeInternal,
      500,
      (l) => l.embassyErrorInternal,
      (l) => l.embassyErrorInternalNext,
    ),
    codeJobRejected: EmbassyErrorEntry(
      codeJobRejected,
      409,
      (l) => l.embassyErrorJobRejected,
      (l) => l.embassyErrorJobRejectedNext,
    ),
    codeJobRejectedBlobFetch: EmbassyErrorEntry(
      codeJobRejectedBlobFetch,
      409,
      (l) => l.embassyErrorJobRejectedBlobFetch,
      (l) => l.embassyErrorJobRejectedBlobFetchNext,
    ),
    codeJobRejectedDuplicateBlob: EmbassyErrorEntry(
      codeJobRejectedDuplicateBlob,
      409,
      (l) => l.embassyErrorJobRejectedDuplicateBlob,
      (l) => l.embassyErrorJobRejectedDuplicateBlobNext,
    ),
    codeJobRejectedKeyRevoked: EmbassyErrorEntry(
      codeJobRejectedKeyRevoked,
      409,
      (l) => l.embassyErrorJobRejectedKeyRevoked,
      (l) => l.embassyErrorJobRejectedKeyRevokedNext,
    ),
    codeJobRejectedLink: EmbassyErrorEntry(
      codeJobRejectedLink,
      409,
      (l) => l.embassyErrorJobRejectedLink,
      (l) => l.embassyErrorJobRejectedLinkNext,
    ),
    codeJobRejectedOfficer: EmbassyErrorEntry(
      codeJobRejectedOfficer,
      409,
      (l) => l.embassyErrorJobRejectedOfficer,
      (l) => l.embassyErrorJobRejectedOfficerNext,
    ),
    codeJobRejectedPolicyScope: EmbassyErrorEntry(
      codeJobRejectedPolicyScope,
      409,
      (l) => l.embassyErrorJobRejectedPolicyScope,
      (l) => l.embassyErrorJobRejectedPolicyScopeNext,
    ),
    codeJobRejectedQuota: EmbassyErrorEntry(
      codeJobRejectedQuota,
      409,
      (l) => l.embassyErrorJobRejectedQuota,
      (l) => l.embassyErrorJobRejectedQuotaNext,
    ),
    codeJobRejectedSize: EmbassyErrorEntry(
      codeJobRejectedSize,
      409,
      (l) => l.embassyErrorJobRejectedSize,
      (l) => l.embassyErrorJobRejectedSizeNext,
    ),
    codeJobState: EmbassyErrorEntry(
      codeJobState,
      409,
      (l) => l.embassyErrorJobState,
      (l) => l.embassyErrorJobStateNext,
    ),
    codeKeyStale: EmbassyErrorEntry(
      codeKeyStale,
      409,
      (l) => l.embassyErrorKeyStale,
      (l) => l.embassyErrorKeyStaleNext,
    ),
    codeLinkNotActive: EmbassyErrorEntry(
      codeLinkNotActive,
      409,
      (l) => l.embassyErrorLinkNotActive,
      (l) => l.embassyErrorLinkNotActiveNext,
    ),
    codeLinkState: EmbassyErrorEntry(
      codeLinkState,
      409,
      (l) => l.embassyErrorLinkState,
      (l) => l.embassyErrorLinkStateNext,
    ),
    codeLlmBadAnswer: EmbassyErrorEntry(
      codeLlmBadAnswer,
      503,
      (l) => l.embassyErrorLlmBadAnswer,
      (l) => l.embassyErrorLlmBadAnswerNext,
    ),
    codeLlmUnreachable: EmbassyErrorEntry(
      codeLlmUnreachable,
      503,
      (l) => l.embassyErrorLlmUnreachable,
      (l) => l.embassyErrorLlmUnreachableNext,
    ),
    codeMethodNotAllowed: EmbassyErrorEntry(
      codeMethodNotAllowed,
      405,
      (l) => l.embassyErrorMethodNotAllowed,
      (l) => l.embassyErrorMethodNotAllowedNext,
    ),
    codeNodeFrozen: EmbassyErrorEntry(
      codeNodeFrozen,
      403,
      (l) => l.embassyErrorNodeFrozen,
      (l) => l.embassyErrorNodeFrozenNext,
    ),
    codeNodeInactive: EmbassyErrorEntry(
      codeNodeInactive,
      409,
      (l) => l.embassyErrorNodeInactive,
      (l) => l.embassyErrorNodeInactiveNext,
    ),
    codeNotFound: EmbassyErrorEntry(
      codeNotFound,
      404,
      (l) => l.embassyErrorNotFound,
      (l) => l.embassyErrorNotFoundNext,
    ),
    codeNotOfficer: EmbassyErrorEntry(
      codeNotOfficer,
      403,
      (l) => l.embassyErrorNotOfficer,
      (l) => l.embassyErrorNotOfficerNext,
    ),
    codeNoToolCall: EmbassyErrorEntry(
      codeNoToolCall,
      422,
      (l) => l.embassyErrorNoToolCall,
      (l) => l.embassyErrorNoToolCallNext,
    ),
    codeOfficerPendingChain: EmbassyErrorEntry(
      codeOfficerPendingChain,
      403,
      (l) => l.embassyErrorOfficerPendingChain,
      (l) => l.embassyErrorOfficerPendingChainNext,
    ),
    codeOwnerMismatch: EmbassyErrorEntry(
      codeOwnerMismatch,
      403,
      (l) => l.embassyErrorOwnerMismatch,
      (l) => l.embassyErrorOwnerMismatchNext,
    ),
    codePairCodeInvalid: EmbassyErrorEntry(
      codePairCodeInvalid,
      401,
      (l) => l.embassyErrorPairCodeInvalid,
      (l) => l.embassyErrorPairCodeInvalidNext,
    ),
    codePassphraseIncorrect: EmbassyErrorEntry(
      codePassphraseIncorrect,
      401,
      (l) => l.embassyErrorPassphraseIncorrect,
      (l) => l.embassyErrorPassphraseIncorrectNext,
    ),
    codePassphraseTooShort: EmbassyErrorEntry(
      codePassphraseTooShort,
      400,
      (l) => l.embassyErrorPassphraseTooShort,
      (l) => l.embassyErrorPassphraseTooShortNext,
    ),
    codePayloadTooLarge: EmbassyErrorEntry(
      codePayloadTooLarge,
      413,
      (l) => l.embassyErrorPayloadTooLarge,
      (l) => l.embassyErrorPayloadTooLargeNext,
    ),
    codePeerClockSkew: EmbassyErrorEntry(
      codePeerClockSkew,
      401,
      (l) => l.embassyErrorPeerClockSkew,
      (l) => l.embassyErrorPeerClockSkewNext,
    ),
    codePeerReplay: EmbassyErrorEntry(
      codePeerReplay,
      409,
      (l) => l.embassyErrorPeerReplay,
      (l) => l.embassyErrorPeerReplayNext,
    ),
    codePeerUntrusted: EmbassyErrorEntry(
      codePeerUntrusted,
      409,
      (l) => l.embassyErrorPeerUntrusted,
      (l) => l.embassyErrorPeerUntrustedNext,
    ),
    codePushNotConfigured: EmbassyErrorEntry(
      codePushNotConfigured,
      503,
      (l) => l.embassyErrorPushNotConfigured,
      (l) => l.embassyErrorPushNotConfiguredNext,
    ),
    codeQuotaExhausted: EmbassyErrorEntry(
      codeQuotaExhausted,
      409,
      (l) => l.embassyErrorQuotaExhausted,
      (l) => l.embassyErrorQuotaExhaustedNext,
    ),
    codeRateLimited: EmbassyErrorEntry(
      codeRateLimited,
      429,
      (l) => l.embassyErrorRateLimited,
      (l) => l.embassyErrorRateLimitedNext,
    ),
    codeReportVoid: EmbassyErrorEntry(
      codeReportVoid,
      409,
      (l) => l.embassyErrorReportVoid,
      (l) => l.embassyErrorReportVoidNext,
    ),
    codeRerunLimitReached: EmbassyErrorEntry(
      codeRerunLimitReached,
      409,
      (l) => l.embassyErrorRerunLimitReached,
      (l) => l.embassyErrorRerunLimitReachedNext,
    ),
    codeRoleMissing: EmbassyErrorEntry(
      codeRoleMissing,
      403,
      (l) => l.embassyErrorRoleMissing,
      (l) => l.embassyErrorRoleMissingNext,
    ),
    codeRpcUnreachable: EmbassyErrorEntry(
      codeRpcUnreachable,
      503,
      (l) => l.embassyErrorRpcUnreachable,
      (l) => l.embassyErrorRpcUnreachableNext,
    ),
    codeRunLimitReached: EmbassyErrorEntry(
      codeRunLimitReached,
      409,
      (l) => l.embassyErrorRunLimitReached,
      (l) => l.embassyErrorRunLimitReachedNext,
    ),
    codeScopeMismatch: EmbassyErrorEntry(
      codeScopeMismatch,
      409,
      (l) => l.embassyErrorScopeMismatch,
      (l) => l.embassyErrorScopeMismatchNext,
    ),
    codeServiceUnavailable: EmbassyErrorEntry(
      codeServiceUnavailable,
      503,
      (l) => l.embassyErrorServiceUnavailable,
      (l) => l.embassyErrorServiceUnavailableNext,
    ),
    codeSetupInvalidState: EmbassyErrorEntry(
      codeSetupInvalidState,
      409,
      (l) => l.embassyErrorSetupInvalidState,
      (l) => l.embassyErrorSetupInvalidStateNext,
    ),
    codeSignatureInvalid: EmbassyErrorEntry(
      codeSignatureInvalid,
      400,
      (l) => l.embassyErrorSignatureInvalid,
      (l) => l.embassyErrorSignatureInvalidNext,
    ),
    codeSpecParse: EmbassyErrorEntry(
      codeSpecParse,
      422,
      (l) => l.embassyErrorSpecParse,
      (l) => l.embassyErrorSpecParseNext,
    ),
    codeSsrfBlocked: EmbassyErrorEntry(
      codeSsrfBlocked,
      400,
      (l) => l.embassyErrorSsrfBlocked,
      (l) => l.embassyErrorSsrfBlockedNext,
    ),
    codeStorageFull: EmbassyErrorEntry(
      codeStorageFull,
      507,
      (l) => l.embassyErrorStorageFull,
      (l) => l.embassyErrorStorageFullNext,
    ),
    codeTamperDetected: EmbassyErrorEntry(
      codeTamperDetected,
      409,
      (l) => l.embassyErrorTamperDetected,
      (l) => l.embassyErrorTamperDetectedNext,
    ),
    codeTemplateInvalid: EmbassyErrorEntry(
      codeTemplateInvalid,
      422,
      (l) => l.embassyErrorTemplateInvalid,
      (l) => l.embassyErrorTemplateInvalidNext,
    ),
    codeTermsMismatch: EmbassyErrorEntry(
      codeTermsMismatch,
      409,
      (l) => l.embassyErrorTermsMismatch,
      (l) => l.embassyErrorTermsMismatchNext,
    ),
    codeToolConfidential: EmbassyErrorEntry(
      codeToolConfidential,
      422,
      (l) => l.embassyErrorToolConfidential,
      (l) => l.embassyErrorToolConfidentialNext,
    ),
    codeToolDenied: EmbassyErrorEntry(
      codeToolDenied,
      403,
      (l) => l.embassyErrorToolDenied,
      (l) => l.embassyErrorToolDeniedNext,
    ),
    codeTxAmbiguous: EmbassyErrorEntry(
      codeTxAmbiguous,
      504,
      (l) => l.embassyErrorTxAmbiguous,
      (l) => l.embassyErrorTxAmbiguousNext,
    ),
    codeUnsupportedVersion: EmbassyErrorEntry(
      codeUnsupportedVersion,
      400,
      (l) => l.embassyErrorUnsupportedVersion,
      (l) => l.embassyErrorUnsupportedVersionNext,
    ),
    codeUpstreamFailed: EmbassyErrorEntry(
      codeUpstreamFailed,
      502,
      (l) => l.embassyErrorUpstreamFailed,
      (l) => l.embassyErrorUpstreamFailedNext,
    ),
    codeUpstreamTimeout: EmbassyErrorEntry(
      codeUpstreamTimeout,
      504,
      (l) => l.embassyErrorUpstreamTimeout,
      (l) => l.embassyErrorUpstreamTimeoutNext,
    ),
    codeVaultLocked: EmbassyErrorEntry(
      codeVaultLocked,
      423,
      (l) => l.embassyErrorVaultLocked,
      (l) => l.embassyErrorVaultLockedNext,
    ),
    codeWalletBlocked: EmbassyErrorEntry(
      codeWalletBlocked,
      429,
      (l) => l.embassyErrorWalletBlocked,
      (l) => l.embassyErrorWalletBlockedNext,
    ),
  });

  /// Looks up [code] in the catalogue, falling back to `INTERNAL` (500) for
  /// unknown codes or legacy `INTERNAL_ERROR`.
  static EmbassyErrorEntry lookupEntry(String? code) {
    final normalized = (code ?? '').trim().toUpperCase();
    if (normalized == 'INTERNAL_ERROR') {
      return entries[codeInternal]!;
    }
    return entries[normalized] ?? entries[codeInternal]!;
  }

  /// Resolves an API error response payload (`{code, message, next_step, request_id}`)
  /// into a localized [EmbassyResolvedError] using the client catalogue.
  static EmbassyResolvedError resolve(
    Map<String, dynamic> body, {
    String locale = 'en',
  }) {
    final rawCode = body['code'] as String?;
    final entry = lookupEntry(rawCode);
    final reqId = (body['request_id'] as String?) ?? '';
    return EmbassyResolvedError(
      code: entry.code,
      httpStatus: entry.httpStatus,
      message: entry.message(locale: locale),
      nextStep: entry.nextStep(locale: locale),
      requestId: reqId,
    );
  }
}
