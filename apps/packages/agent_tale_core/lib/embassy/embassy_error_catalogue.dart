/// Canonical error catalogue for the Agent Tale Embassy Node (Plan §16.1,
/// §8 F-GW-07, F-UI-01).
///
/// Mirrors `services/mcpbase-service/gateway/errcatalog.go` and is verified
/// against `services/mcpbase-service/gateway/testdata/error_catalogue.json`
/// in `test/embassy_error_catalogue_test.dart`.
class EmbassyErrorEntry {
  final String code;
  final int httpStatus;
  final String messageEn;
  final String nextStepEn;
  final String messageTr;
  final String nextStepTr;

  const EmbassyErrorEntry({
    required this.code,
    required this.httpStatus,
    required this.messageEn,
    required this.nextStepEn,
    required this.messageTr,
    required this.nextStepTr,
  });

  String message({String locale = 'en'}) =>
      locale.toLowerCase().startsWith('tr') ? messageTr : messageEn;

  String nextStep({String locale = 'en'}) =>
      locale.toLowerCase().startsWith('tr') ? nextStepTr : nextStepEn;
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

  static const Map<String, EmbassyErrorEntry> entries = {
    codeAdminCannotApprove: EmbassyErrorEntry(
      code: codeAdminCannotApprove,
      httpStatus: 403,
      messageEn:
          'Administrators and Operators are not permitted to approve reports.',
      nextStepEn: 'Sign in with an on-chain registered Officer wallet.',
      messageTr: 'Düğüm yöneticileri (Admin/Operator) rapor onaylayamaz.',
      nextStepTr:
          'Zincirde kayıtlı bir Yetkili (Officer) cüzdanıyla giriş yapın.',
    ),
    codeAgreementNotActive: EmbassyErrorEntry(
      code: codeAgreementNotActive,
      httpStatus: 409,
      messageEn: 'Agreement is not active.',
      nextStepEn: 'Check status/validity.',
      messageTr: 'Anlaşma aktif durumda değil.',
      nextStepTr: 'Anlaşma durumunu ve geçerlilik süresini kontrol edin.',
    ),
    codeAuthFailed: EmbassyErrorEntry(
      code: codeAuthFailed,
      httpStatus: 401,
      messageEn: 'Authentication failed.',
      nextStepEn: 'Reconnect wallet and retry.',
      messageTr: 'Kimlik doğrulama başarısız oldu.',
      nextStepTr: 'Cüzdanınızı yeniden bağlayıp tekrar deneyin.',
    ),
    codeBadRequest: EmbassyErrorEntry(
      code: codeBadRequest,
      httpStatus: 400,
      messageEn: 'Invalid request payload or parameters.',
      nextStepEn: 'Verify request fields and retry.',
      messageTr: 'Geçersiz istek gövdesi veya parametreler.',
      nextStepTr: 'İstek alanlarını kontrol edip tekrar deneyin.',
    ),
    codePassphraseIncorrect: EmbassyErrorEntry(
      code: codePassphraseIncorrect,
      httpStatus: 401,
      messageEn: 'The vault passphrase is incorrect.',
      nextStepEn: 'Enter the passphrase chosen during node setup.',
      messageTr: 'Kasa parolası yanlış.',
      nextStepTr: 'Düğüm kurulumunda belirlediğiniz parolayı girin.',
    ),
    codeVaultLocked: EmbassyErrorEntry(
      code: codeVaultLocked,
      httpStatus: 423,
      messageEn: 'The node vault is locked.',
      nextStepEn:
          'Unlock the vault with the node passphrase (POST /setup/unlock).',
      messageTr: 'Düğüm kasası kilitli.',
      nextStepTr: 'Kasayı düğüm parolasıyla açın (POST /setup/unlock).',
    ),
    codeForbidden: EmbassyErrorEntry(
      code: codeForbidden,
      httpStatus: 403,
      messageEn: 'You are not allowed to do this.',
      nextStepEn: 'Sign in with an account that has the required permission.',
      messageTr: 'Bu işlem için yetkiniz yok.',
      nextStepTr: 'Gerekli yetkiye sahip bir hesapla giriş yapın.',
    ),
    codeConflict: EmbassyErrorEntry(
      code: codeConflict,
      httpStatus: 409,
      messageEn: 'The request conflicts with the current state.',
      nextStepEn: 'Reload the item and try again.',
      messageTr: 'İstek mevcut durumla çakışıyor.',
      nextStepTr: 'Kaydı yenileyip tekrar deneyin.',
    ),
    codeUpstreamFailed: EmbassyErrorEntry(
      code: codeUpstreamFailed,
      httpStatus: 502,
      messageEn: 'An upstream service returned an error.',
      nextStepEn:
          'Try again later; if it persists, check the upstream service.',
      messageTr: 'Bağlı bir servis hata döndürdü.',
      nextStepTr:
          'Daha sonra tekrar deneyin; sürerse bağlı servisi kontrol edin.',
    ),
    codeServiceUnavailable: EmbassyErrorEntry(
      code: codeServiceUnavailable,
      httpStatus: 503,
      messageEn: 'This feature is not available right now.',
      nextStepEn: 'Check the service configuration or try again later.',
      messageTr: 'Bu özellik şu an kullanılamıyor.',
      nextStepTr:
          'Servis yapılandırmasını kontrol edin ya da daha sonra tekrar deneyin.',
    ),
    codeUpstreamTimeout: EmbassyErrorEntry(
      code: codeUpstreamTimeout,
      httpStatus: 504,
      messageEn: 'An upstream service did not answer in time.',
      nextStepEn: 'Try again later.',
      messageTr: 'Bağlı bir servis zamanında yanıt vermedi.',
      nextStepTr: 'Daha sonra tekrar deneyin.',
    ),
    codeTemplateInvalid: EmbassyErrorEntry(
      code: codeTemplateInvalid,
      httpStatus: 422,
      messageEn:
          'The report template is invalid or its example does not match it.',
      nextStepEn:
          'Fix the schema or column list and the example record, then save again.',
      messageTr: 'Rapor şablonu geçersiz ya da örnek kayıt şablona uymuyor.',
      nextStepTr:
          'Şemayı veya kolon listesini ve örnek kaydı düzeltip yeniden kaydedin.',
    ),
    codeRunLimitReached: EmbassyErrorEntry(
      code: codeRunLimitReached,
      httpStatus: 409,
      messageEn: 'The agreement has used all of its runs.',
      nextStepEn: 'Propose a new agreement to continue.',
      messageTr: 'Anlaşmanın çalıştırma hakkı doldu.',
      nextStepTr: 'Devam etmek için yeni bir anlaşma önerin.',
    ),
    codePeerReplay: EmbassyErrorEntry(
      code: codePeerReplay,
      httpStatus: 409,
      messageEn: 'This peer request was already received (replayed nonce).',
      nextStepEn: 'Send the request again with a fresh nonce.',
      messageTr: 'Bu düğüm isteği daha önce alındı (tekrarlanan nonce).',
      nextStepTr: 'İsteği yeni bir nonce ile tekrar gönderin.',
    ),
    codeToolConfidential: EmbassyErrorEntry(
      code: codeToolConfidential,
      httpStatus: 422,
      messageEn: "A confidential tool cannot be in an agent's allow-list.",
      nextStepEn:
          'Remove the tool from the allow-list or reclassify it in the tool catalogue.',
      messageTr: 'Gizli sınıftaki bir araç ajanın izin listesine eklenemez.',
      nextStepTr:
          'Aracı izin listesinden çıkarın ya da araç kataloğunda sınıfını değiştirin.',
    ),
    codeRerunLimitReached: EmbassyErrorEntry(
      code: codeRerunLimitReached,
      httpStatus: 409,
      messageEn: "This report was already rerun 3 times.",
      nextStepEn:
          'Reject it without a rerun, or adjust the binding and run again.',
      messageTr: 'Bu rapor zaten 3 kez yeniden çalıştırıldı.',
      nextStepTr:
          'Yeniden çalıştırmadan reddedin ya da bağlamayı düzeltip yeniden çalıştırın.',
    ),
    codeDryRunRequired: EmbassyErrorEntry(
      code: codeDryRunRequired,
      httpStatus: 409,
      messageEn: "The bound agent has not passed its dry run yet.",
      nextStepEn: 'Run the dry run and fix what it reports before scheduling.',
      messageTr: 'Bağlanan ajan deneme çalıştırmasını henüz geçmedi.',
      nextStepTr:
          'Deneme çalıştırmasını başlatın, bildirdiklerini düzeltip sonra zamanlayın.',
    ),
    codeNotOfficer: EmbassyErrorEntry(
      code: codeNotOfficer,
      httpStatus: 403,
      messageEn:
          "The signature does not come from an active Officer of this node.",
      nextStepEn:
          'Sign with an Officer wallet that is set on chain for this node.',
      messageTr: "İmza bu düğümün etkin bir Officer'ından gelmiyor.",
      nextStepTr:
          'Bu düğüm için zincirde tanımlı bir Officer cüzdanıyla imzalayın.',
    ),
    codeTamperDetected: EmbassyErrorEntry(
      code: codeTamperDetected,
      httpStatus: 409,
      messageEn:
          "The stored report no longer matches its approved and anchored hash; delivery stopped.",
      nextStepEn:
          'Check the node storage and the audit log; the report must be produced again.',
      messageTr:
          "Saklanan rapor onaylanan ve zincire yazılan hash ile artık eşleşmiyor; teslim durduruldu.",
      nextStepTr:
          'Düğüm depolamasını ve audit kaydını inceleyin; raporun yeniden üretilmesi gerekir.',
    ),
    codePeerClockSkew: EmbassyErrorEntry(
      code: codePeerClockSkew,
      httpStatus: 401,
      messageEn: 'The peer request time is more than 2 minutes off.',
      nextStepEn: 'Synchronise the node clock (NTP) and retry.',
      messageTr: 'Düğüm isteğinin zamanı 2 dakikadan fazla sapmış.',
      nextStepTr: 'Düğüm saatini (NTP) eşitleyip tekrar deneyin.',
    ),
    codeConfigInvalid: EmbassyErrorEntry(
      code: codeConfigInvalid,
      httpStatus: 500,
      messageEn: 'Node configuration is invalid.',
      nextStepEn: 'Fix the setting named in the node log and restart the node.',
      messageTr: 'Düğüm yapılandırması geçersiz.',
      nextStepTr:
          'Düğüm kaydında adı geçen ayarı düzeltip düğümü yeniden başlatın.',
    ),
    codeMethodNotAllowed: EmbassyErrorEntry(
      code: codeMethodNotAllowed,
      httpStatus: 405,
      messageEn: 'This endpoint does not accept that HTTP method.',
      nextStepEn: 'Use POST for JSON-RPC endpoints.',
      messageTr: 'Bu uç nokta bu HTTP yöntemini kabul etmiyor.',
      nextStepTr: 'JSON-RPC uçları için POST kullanın.',
    ),
    codeForbiddenRoute: EmbassyErrorEntry(
      code: codeForbiddenRoute,
      httpStatus: 403,
      messageEn: 'Route is not accessible on this port.',
      nextStepEn: 'Use the designated port for this endpoint.',
      messageTr: 'Bu rotaya bu port üzerinden erişilemez.',
      nextStepTr: 'İlgili servis için ayrılmış portu kullanın.',
    ),
    codeHashMismatch: EmbassyErrorEntry(
      code: codeHashMismatch,
      httpStatus: 422,
      messageEn: 'Report does not match the anchored hash.',
      nextStepEn: 'Dispute raised automatically.',
      messageTr: 'Rapor özeti zincirdeki mühürlü özetle eşleşmiyor.',
      nextStepTr: 'Otomatik itiraz (dispute) kaydı oluşturuldu.',
    ),
    codeInternal: EmbassyErrorEntry(
      code: codeInternal,
      httpStatus: 500,
      messageEn: 'An internal node error occurred.',
      nextStepEn: 'Check node logs with the request ID.',
      messageTr: 'Düğüm içinde beklenmeyen bir hata oluştu.',
      nextStepTr:
          'İstek kimliği (request_id) ile düğüm kayıtlarını kontrol edin.',
    ),
    codeLlmUnreachable: EmbassyErrorEntry(
      code: codeLlmUnreachable,
      httpStatus: 503,
      messageEn: 'LLM runtime is unreachable.',
      nextStepEn: 'Check Ollama at Settings > LLM.',
      messageTr: 'Yerel LLM çalışma zamanına ulaşılamıyor.',
      nextStepTr: 'Ayarlar > LLM bölümünden Ollama durumunu kontrol edin.',
    ),
    codeNotFound: EmbassyErrorEntry(
      code: codeNotFound,
      httpStatus: 404,
      messageEn: 'Requested resource was not found.',
      nextStepEn: 'Check the endpoint path and identifier.',
      messageTr: 'İstenen kaynak bulunamadı.',
      nextStepTr: 'Adresi ve kaynak kimliğini kontrol edin.',
    ),
    codeOfficerPendingChain: EmbassyErrorEntry(
      code: codeOfficerPendingChain,
      httpStatus: 403,
      messageEn:
          'Officer registration is awaiting finalized on-chain confirmation.',
      nextStepEn: 'Wait for the OfficerSet transaction to finalize on Monad.',
      messageTr:
          'Yetkili (Officer) kaydı zincirde kesinleşme (finalized) bekliyor.',
      nextStepTr: 'OfficerSet işleminin zincirde kesinleşmesini bekleyin.',
    ),
    codePassphraseTooShort: EmbassyErrorEntry(
      code: codePassphraseTooShort,
      httpStatus: 400,
      messageEn: 'Vault passphrase must be at least 12 characters.',
      nextStepEn: 'Choose a strong passphrase with 12 or more characters.',
      messageTr: 'Kasa parolası en az 12 karakter olmalıdır.',
      nextStepTr:
          '12 veya daha fazla karakterden oluşan güçlü bir parola girin.',
    ),
    codePayloadTooLarge: EmbassyErrorEntry(
      code: codePayloadTooLarge,
      httpStatus: 413,
      messageEn: 'Request body exceeds the 2 MB limit.',
      nextStepEn: 'Reduce the payload size below 2 MB and retry.',
      messageTr: 'İstek gövdesi 2 MB sınırını aşıyor.',
      nextStepTr: 'İstek boyutunu 2 MB altına düşürüp tekrar deneyin.',
    ),
    codePeerUntrusted: EmbassyErrorEntry(
      code: codePeerUntrusted,
      httpStatus: 409,
      messageEn: 'Peer is not trusted.',
      nextStepEn: 'Pair the peer first.',
      messageTr: 'Karşı düğüm güvenilir olarak eşleştirilmemiş.',
      nextStepTr: 'Önce karşı düğümle eşleşme (pairing) yapın.',
    ),
    codeQuotaExhausted: EmbassyErrorEntry(
      code: codeQuotaExhausted,
      httpStatus: 409,
      messageEn: 'Maximum number of runs reached.',
      nextStepEn: 'Propose a new agreement.',
      messageTr: 'Maksimum çalıştırma sayısına ulaşıldı.',
      nextStepTr: 'Yeni bir anlaşma önerin.',
    ),
    codeRateLimited: EmbassyErrorEntry(
      code: codeRateLimited,
      httpStatus: 429,
      messageEn: 'Rate limit exceeded for this IP address.',
      nextStepEn: 'Wait briefly before sending more requests.',
      messageTr: 'Bu IP adresi için istek hız sınırı aşıldı.',
      nextStepTr: 'Yeni istek göndermeden önce kısa bir süre bekleyin.',
    ),
    codeReportVoid: EmbassyErrorEntry(
      code: codeReportVoid,
      httpStatus: 409,
      messageEn: 'Agreement expired before decision.',
      nextStepEn: '—',
      messageTr: 'Karar verilmeden önce anlaşma süresi doldu.',
      nextStepTr: '—',
    ),
    codeRoleMissing: EmbassyErrorEntry(
      code: codeRoleMissing,
      httpStatus: 403,
      messageEn: 'This wallet has no role on this node.',
      nextStepEn: 'Ask the Administrator.',
      messageTr: 'Bu cüzdanın bu düğümde tanımlı bir rolü yok.',
      nextStepTr: 'Düğüm yöneticisiyle iletişime geçin.',
    ),
    codeSetupInvalidState: EmbassyErrorEntry(
      code: codeSetupInvalidState,
      httpStatus: 409,
      messageEn: 'Setup operation is not permitted in the current node state.',
      nextStepEn: 'Check /setup/status and proceed from the active setup step.',
      messageTr: 'Bu kurulum adımı düğümün mevcut durumunda çalıştırılamaz.',
      nextStepTr: '/setup/status üzerinden aktif kurulum adımını kontrol edin.',
    ),
    codeRpcUnreachable: EmbassyErrorEntry(
      code: codeRpcUnreachable,
      httpStatus: 503,
      messageEn: 'Blockchain RPC is unreachable.',
      nextStepEn: 'Check RPC URL in Settings.',
      messageTr: 'Blokzincir RPC noktasına ulaşılamıyor.',
      nextStepTr: 'Ayarlar > RPC adresini kontrol edin.',
    ),
    codeSignatureInvalid: EmbassyErrorEntry(
      code: codeSignatureInvalid,
      httpStatus: 400,
      messageEn: 'Signature could not be verified.',
      nextStepEn: 'Sign again with the officer wallet.',
      messageTr: 'Kriptografik imza doğrulanamadı.',
      nextStepTr: 'Yetkili (Officer) cüzdanıyla yeniden imzalayın.',
    ),
    codeSpecParse: EmbassyErrorEntry(
      code: codeSpecParse,
      httpStatus: 422,
      messageEn: 'Specification could not be parsed.',
      nextStepEn: 'Fix the spec and re-import.',
      messageTr: 'API spesifikasyonu ayrıştırılamadı.',
      nextStepTr: 'Spesifikasyon dosyasını düzeltip yeniden içe aktarın.',
    ),
    codeSsrfBlocked: EmbassyErrorEntry(
      code: codeSsrfBlocked,
      httpStatus: 400,
      messageEn: 'Target address is not allow-listed.',
      nextStepEn: 'Add the range in Settings.',
      messageTr: 'Hedef adres izin verilen ağ aralığında değil.',
      nextStepTr: 'Ayarlar bölümünden CIDR aralığını ekleyin.',
    ),
    codeStorageFull: EmbassyErrorEntry(
      code: codeStorageFull,
      httpStatus: 507,
      messageEn: 'Storage is full; operation refused.',
      nextStepEn: 'Free disk space.',
      messageTr: 'Depolama alanı dolu; işlem reddedildi.',
      nextStepTr: 'Disk alanı açın.',
    ),
    codeTermsMismatch: EmbassyErrorEntry(
      code: codeTermsMismatch,
      httpStatus: 409,
      messageEn: 'Terms do not match the on-chain record.',
      nextStepEn: 'Reject the proposal.',
      messageTr: 'Anlaşma şartları zincirdeki kayıtla eşleşmiyor.',
      nextStepTr: 'Anlaşma önerisini reddedin.',
    ),
    codeToolDenied: EmbassyErrorEntry(
      code: codeToolDenied,
      httpStatus: 403,
      messageEn: 'Tool is not allowed for agents.',
      nextStepEn: 'Reclassify or choose another tool.',
      messageTr: 'Bu aracın ajanlar tarafından çağrılmasına izin verilmiyor.',
      nextStepTr: 'Veri sınıfını güncelleyin veya başka bir araç seçin.',
    ),
    codeUnsupportedVersion: EmbassyErrorEntry(
      code: codeUnsupportedVersion,
      httpStatus: 400,
      messageEn: 'Peer API version not supported.',
      nextStepEn: 'Upgrade the node.',
      messageTr: 'Peer API sürümü desteklenmiyor.',
      nextStepTr: 'Düğüm yazılımını güncelleyin.',
    ),
    codeWalletBlocked: EmbassyErrorEntry(
      code: codeWalletBlocked,
      httpStatus: 429,
      messageEn: 'Too many attempts.',
      nextStepEn: 'Try again in 15 minutes.',
      messageTr: 'Çok fazla hatalı giriş denemesi.',
      nextStepTr: '15 dakika sonra tekrar deneyin.',
    ),
    codeNodeFrozen: EmbassyErrorEntry(
      code: codeNodeFrozen,
      httpStatus: 403,
      messageEn: 'This node has been permanently frozen on-chain.',
      nextStepEn:
          'Deploy and register a new node wallet; frozen nodes cannot transact.',
      messageTr: 'Bu düğüm zincir üzerinde kalıcı olarak dondurulmuş.',
      nextStepTr:
          'Yeni bir düğüm cüzdanı kurup kaydedin; dondurulan düğümler işlem yapamaz.',
    ),
    codeNodeInactive: EmbassyErrorEntry(
      code: codeNodeInactive,
      httpStatus: 409,
      messageEn: 'This node is not active in the on-chain registry.',
      nextStepEn:
          'Complete node registration or re-register the node before transacting.',
      messageTr: 'Bu düğüm zincir kaydında aktif değil.',
      nextStepTr:
          'İşlem yapmadan önce düğüm kaydını tamamlayın veya yeniden kaydedin.',
    ),
    codeOwnerMismatch: EmbassyErrorEntry(
      code: codeOwnerMismatch,
      httpStatus: 403,
      messageEn: "The owner signature does not match the node's bound owner.",
      nextStepEn:
          'Sign with the wallet address bound as the owner of this node.',
      messageTr: 'Sahip imzası bu düğüme bağlı sahip adresiyle eşleşmiyor.',
      nextStepTr:
          'Bu düğümün sahibi olarak tanımlı cüzdan adresiyle imzalayın.',
    ),
    codeInsufficientGas: EmbassyErrorEntry(
      code: codeInsufficientGas,
      httpStatus: 409,
      messageEn:
          'The node wallet does not have enough native gas to pay for this transaction.',
      nextStepEn: 'Fund the node operator wallet with MON and retry.',
      messageTr: 'Düğüm cüzdanında bu işlem için yeterli gas bakiyesi yok.',
      nextStepTr: 'Düğüm operatör cüzdanına MON yatırıp tekrar deneyin.',
    ),
    codeTxAmbiguous: EmbassyErrorEntry(
      code: codeTxAmbiguous,
      httpStatus: 504,
      messageEn:
          'Transaction submission timed out or returned an ambiguous outcome.',
      nextStepEn:
          'Wait for confirmation and re-read chain state before retrying.',
      messageTr:
          'İşlem gönderimi zaman aşımına uğradı veya belirsiz bir sonuç döndü.',
      nextStepTr:
          'Yeniden denemeden önce onaylanmasını bekleyip zincir durumunu kontrol edin.',
    ),
    codeContractRevert: EmbassyErrorEntry(
      code: codeContractRevert,
      httpStatus: 409,
      messageEn: 'The smart contract rejected this transaction.',
      nextStepEn: 'Check node, agreement, and signature state, then retry.',
      messageTr: 'Akıllı kontrat bu işlemi reddetti.',
      nextStepTr:
          'Düğüm, anlaşma ve imza durumunu kontrol edip tekrar deneyin.',
    ),
  };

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
