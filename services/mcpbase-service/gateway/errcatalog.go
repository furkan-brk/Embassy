// Package gateway implements EPIC 3 (EmbassyAPIGateway) for the on-prem
// Embassy node: the TLS 1.3 edge reverse proxy (F-GW-01), wallet auth guard
// (F-GW-02), RBAC authorizer (F-GW-03), REST/SSE/Health surfaces (F-GW-04..06),
// unified error catalogue (F-GW-07), node init (F-GW-08), and operator tools
// (F-GW-09..10).
package gateway

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"log/slog"
	"net/http"
	"sort"
	"strings"

	"github.com/agenttale/shared/pkg/chain"
	"github.com/agenttale/shared/pkg/chaintq"
	"github.com/agenttale/shared/pkg/elog"
	"github.com/agenttale/shared/pkg/embassyfed"
	"github.com/agenttale/shared/pkg/embassyports"
	"github.com/agenttale/shared/pkg/netguard"
)

// Error codes defined in Plan §16.1 plus EPIC 3 gateway codes (F-GW-01..07).
const (
	ErrCodeAuthFailed         = "AUTH_FAILED"
	ErrCodeWalletBlocked      = "WALLET_BLOCKED"
	ErrCodeRoleMissing        = "ROLE_MISSING"
	ErrCodeRPCUnreachable     = "RPC_UNREACHABLE"
	ErrCodeLLMUnreachable     = "LLM_UNREACHABLE"
	ErrCodeLLMBadAnswer       = "LLM_BAD_ANSWER"
	ErrCodeSSRFBlocked        = "SSRF_BLOCKED"
	ErrCodeSpecParse          = "SPEC_PARSE"
	ErrCodePeerUntrusted      = "PEER_UNTRUSTED"
	ErrCodeTermsMismatch      = "TERMS_MISMATCH"
	ErrCodeAgreementNotActive = "AGREEMENT_NOT_ACTIVE"
	ErrCodeQuotaExhausted     = "QUOTA_EXHAUSTED"
	ErrCodeToolDenied         = "TOOL_DENIED"
	ErrCodeSignatureInvalid   = "SIGNATURE_INVALID"
	ErrCodeReportVoid         = "REPORT_VOID"
	ErrCodeHashMismatch       = "HASH_MISMATCH"
	ErrCodeStorageFull        = "STORAGE_FULL"
	ErrCodeUnsupportedVersion = "UNSUPPORTED_VERSION"

	// Edge & Gateway codes (F-GW-01 / F-GW-03 / F-GW-07 / F-GW-08)
	ErrCodePayloadTooLarge     = "PAYLOAD_TOO_LARGE"
	ErrCodeRateLimited         = "RATE_LIMITED"
	ErrCodeForbiddenRoute      = "FORBIDDEN_ROUTE"
	ErrCodeAdminCannotApprove  = "ADMIN_CANNOT_APPROVE"
	ErrCodeOfficerPendingChain = "OFFICER_PENDING_ONCHAIN"
	ErrCodeSetupInvalidState   = "SETUP_INVALID_STATE"
	ErrCodePassphraseTooShort  = "PASSPHRASE_TOO_SHORT"
	ErrCodePassphraseIncorrect = "PASSPHRASE_INCORRECT"
	ErrCodeVaultLocked         = "VAULT_LOCKED"

	// Generic codes for platform-side (embassy-service) responses that have
	// no domain code: one per HTTP status class (F-GW-07, z8tj1j3ra9).
	ErrCodeTemplateInvalid    = "TEMPLATE_INVALID"
	ErrCodeRunLimitReached    = "RUN_LIMIT_REACHED"
	ErrCodePeerReplay         = "PEER_REPLAY"
	ErrCodePeerClockSkew      = "PEER_CLOCK_SKEW"
	ErrCodeNotOfficer         = "NOT_OFFICER"
	ErrCodeTamperDetected     = "TAMPER_DETECTED"
	ErrCodeToolConfidential   = "TOOL_CONFIDENTIAL"
	ErrCodeRerunLimitReached  = "RERUN_LIMIT_REACHED"
	ErrCodeDryRunRequired     = "DRY_RUN_REQUIRED"
	ErrCodeForbidden          = "FORBIDDEN"
	ErrCodeConflict           = "CONFLICT"
	ErrCodeUpstreamFailed     = "UPSTREAM_FAILED"
	ErrCodeServiceUnavailable = "SERVICE_UNAVAILABLE"
	ErrCodeUpstreamTimeout    = "UPSTREAM_TIMEOUT"
	ErrCodeNotFound           = "NOT_FOUND"
	ErrCodeBadRequest         = "BAD_REQUEST"
	ErrCodeMethodNotAllowed   = "METHOD_NOT_ALLOWED"
	ErrCodeConfigInvalid      = "CONFIG_INVALID"
	ErrCodeInternal           = "INTERNAL"

	// Chain domain codes (F-CHN-09, z8tj1j3ra9).
	ErrCodeNodeFrozen      = "NODE_FROZEN"
	ErrCodeNodeInactive    = "NODE_INACTIVE"
	ErrCodeOwnerMismatch   = "OWNER_MISMATCH"
	ErrCodeInsufficientGas = "INSUFFICIENT_GAS"
	ErrCodeTxAmbiguous     = "TX_AMBIGUOUS"
	ErrCodeContractRevert  = "CONTRACT_REVERT"

	// Link / job state codes from EmbassyJobs (z8tj1j3ra9, F-FED-15).
	ErrCodeLinkNotActive       = "LINK_NOT_ACTIVE"
	ErrCodeLinkState           = "LINK_STATE"
	ErrCodeScopeMismatch       = "SCOPE_MISMATCH"
	ErrCodeJobState            = "JOB_STATE"
	ErrCodeKeyStale            = "KEY_STALE"
	ErrCodeChainWritesDisabled = "CHAIN_WRITES_DISABLED"
	// An agreement run ended without calling any allowed tool (ADR-K15).
	ErrCodeNoToolCall = "NO_TOOL_CALL"

	// Inbound job rejection reasons (rejectJob reason codes, ADR §3.3). The
	// requester sees one of these for a rejected job (F-FED-15).
	ErrCodeJobRejected              = "JOB_REJECTED"
	ErrCodeJobRejectedPolicyScope   = "JOB_REJECTED_POLICY_SCOPE"
	ErrCodeJobRejectedQuota         = "JOB_REJECTED_QUOTA"
	ErrCodeJobRejectedSize          = "JOB_REJECTED_SIZE"
	ErrCodeJobRejectedLink          = "JOB_REJECTED_LINK"
	ErrCodeJobRejectedOfficer       = "JOB_REJECTED_OFFICER"
	ErrCodeJobRejectedKeyRevoked    = "JOB_REJECTED_KEY_REVOKED"
	ErrCodeJobRejectedBlobFetch     = "JOB_REJECTED_BLOB_FETCH"
	ErrCodeJobRejectedDuplicateBlob = "JOB_REJECTED_DUPLICATE_BLOB"

	// Mobile approver pairing, push & device revocation codes (EPIC 9, F-MOB-01..03).
	ErrCodePairCodeInvalid   = "PAIR_CODE_INVALID"
	ErrCodeDeviceRevoked     = "DEVICE_REVOKED"
	ErrCodePushNotConfigured = "PUSH_NOT_CONFIGURED"
	ErrCodeDeviceMismatch    = "DEVICE_MISMATCH"
)

// Typed Err* sentinels corresponding to each catalogue code (Plan §8 F-GW-07).
var (
	ErrAuthFailed          = &CatalogError{Code: ErrCodeAuthFailed}
	ErrWalletBlocked       = &CatalogError{Code: ErrCodeWalletBlocked}
	ErrRoleMissing         = &CatalogError{Code: ErrCodeRoleMissing}
	ErrRPCUnreachable      = &CatalogError{Code: ErrCodeRPCUnreachable}
	ErrLLMUnreachable      = &CatalogError{Code: ErrCodeLLMUnreachable}
	ErrSSRFBlocked         = &CatalogError{Code: ErrCodeSSRFBlocked}
	ErrSpecParse           = &CatalogError{Code: ErrCodeSpecParse}
	ErrPeerUntrusted       = &CatalogError{Code: ErrCodePeerUntrusted}
	ErrTermsMismatch       = &CatalogError{Code: ErrCodeTermsMismatch}
	ErrAgreementNotActive  = &CatalogError{Code: ErrCodeAgreementNotActive}
	ErrQuotaExhausted      = &CatalogError{Code: ErrCodeQuotaExhausted}
	ErrToolDenied          = &CatalogError{Code: ErrCodeToolDenied}
	ErrSignatureInvalid    = &CatalogError{Code: ErrCodeSignatureInvalid}
	ErrReportVoid          = &CatalogError{Code: ErrCodeReportVoid}
	ErrHashMismatch        = &CatalogError{Code: ErrCodeHashMismatch}
	ErrStorageFull         = &CatalogError{Code: ErrCodeStorageFull}
	ErrUnsupportedVersion  = &CatalogError{Code: ErrCodeUnsupportedVersion}
	ErrPayloadTooLarge     = &CatalogError{Code: ErrCodePayloadTooLarge}
	ErrRateLimited         = &CatalogError{Code: ErrCodeRateLimited}
	ErrForbiddenRoute      = &CatalogError{Code: ErrCodeForbiddenRoute}
	ErrAdminCannotApprove  = &CatalogError{Code: ErrCodeAdminCannotApprove}
	ErrOfficerPendingChain = &CatalogError{Code: ErrCodeOfficerPendingChain}
	ErrSetupInvalidState   = &CatalogError{Code: ErrCodeSetupInvalidState}
	ErrPassphraseTooShort  = &CatalogError{Code: ErrCodePassphraseTooShort}
	ErrPassphraseIncorrect = &CatalogError{Code: ErrCodePassphraseIncorrect}
	ErrVaultLocked         = &CatalogError{Code: ErrCodeVaultLocked}
	ErrTemplateInvalid     = &CatalogError{Code: ErrCodeTemplateInvalid}
	ErrRunLimitReached     = &CatalogError{Code: ErrCodeRunLimitReached}
	ErrPeerReplay          = &CatalogError{Code: ErrCodePeerReplay}
	ErrPeerClockSkew       = &CatalogError{Code: ErrCodePeerClockSkew}
	ErrNotOfficer          = &CatalogError{Code: ErrCodeNotOfficer}
	ErrTamperDetected      = &CatalogError{Code: ErrCodeTamperDetected}
	ErrToolConfidential    = &CatalogError{Code: ErrCodeToolConfidential}
	ErrRerunLimitReached   = &CatalogError{Code: ErrCodeRerunLimitReached}
	ErrDryRunRequired      = &CatalogError{Code: ErrCodeDryRunRequired}
	ErrForbidden           = &CatalogError{Code: ErrCodeForbidden}
	ErrConflict            = &CatalogError{Code: ErrCodeConflict}
	ErrUpstreamFailed      = &CatalogError{Code: ErrCodeUpstreamFailed}
	ErrServiceUnavailable  = &CatalogError{Code: ErrCodeServiceUnavailable}
	ErrUpstreamTimeout     = &CatalogError{Code: ErrCodeUpstreamTimeout}
	ErrNotFound            = &CatalogError{Code: ErrCodeNotFound}
	ErrBadRequest          = &CatalogError{Code: ErrCodeBadRequest}
	ErrMethodNotAllowed    = &CatalogError{Code: ErrCodeMethodNotAllowed}
	ErrConfigInvalid       = &CatalogError{Code: ErrCodeConfigInvalid}
	ErrInternal            = &CatalogError{Code: ErrCodeInternal}
	ErrNodeFrozen          = &CatalogError{Code: ErrCodeNodeFrozen}
	ErrNodeInactive        = &CatalogError{Code: ErrCodeNodeInactive}
	ErrOwnerMismatch       = &CatalogError{Code: ErrCodeOwnerMismatch}
	ErrInsufficientGas     = &CatalogError{Code: ErrCodeInsufficientGas}
	ErrTxAmbiguous         = &CatalogError{Code: ErrCodeTxAmbiguous}
	ErrContractRevert      = &CatalogError{Code: ErrCodeContractRevert}
	ErrLinkNotActive       = &CatalogError{Code: ErrCodeLinkNotActive}
	ErrLinkState           = &CatalogError{Code: ErrCodeLinkState}
	ErrScopeMismatch       = &CatalogError{Code: ErrCodeScopeMismatch}
	ErrJobState            = &CatalogError{Code: ErrCodeJobState}
	ErrKeyStale            = &CatalogError{Code: ErrCodeKeyStale}
	ErrChainWritesDisabled = &CatalogError{Code: ErrCodeChainWritesDisabled}
	ErrNoToolCall          = &CatalogError{Code: ErrCodeNoToolCall}
	ErrPairCodeInvalid     = &CatalogError{Code: ErrCodePairCodeInvalid}
	ErrDeviceRevoked       = &CatalogError{Code: ErrCodeDeviceRevoked}
	ErrPushNotConfigured   = &CatalogError{Code: ErrCodePushNotConfigured}
	ErrDeviceMismatch      = &CatalogError{Code: ErrCodeDeviceMismatch}
)

// ErrorBody is the canonical error payload returned by every gateway surface
// (Plan §6.1, §16.1, NFR-U4). Stack traces are never included. The transitional
// Error field mirrors Message for backward compatibility with legacy clients
// (F-GW-04 §4, F-GW-07 §6).
type ErrorBody struct {
	Code      string `json:"code"`
	Message   string `json:"message"`
	NextStep  string `json:"next_step"`
	RequestID string `json:"request_id"`
	Error     string `json:"error,omitempty"`
	// Detail is operator-facing context for a 4xx (e.g. the spec parser's
	// "line 12, column 4", UC-03 3.0.E3). Only errors built with
	// NewPublicCatalogError carry it; never a stack trace or a value.
	Detail string `json:"detail,omitempty"`
}

// CatalogEntry defines the HTTP status and localized user-facing copy for one
// error code. JSON tags match the Dart generator export schema (F-GW-07 §4).
type CatalogEntry struct {
	Code       string `json:"code"`
	HTTPStatus int    `json:"http_status"`
	MessageEN  string `json:"message_en"`
	NextStepEN string `json:"next_step_en"`
	MessageTR  string `json:"message_tr"`
	NextStepTR string `json:"next_step_tr"`
}

var defaultCatalog = map[string]CatalogEntry{
	ErrCodeAuthFailed: {
		Code:       ErrCodeAuthFailed,
		HTTPStatus: http.StatusUnauthorized,
		MessageEN:  "Authentication failed.",
		NextStepEN: "Reconnect wallet and retry.",
		MessageTR:  "Kimlik doğrulama başarısız oldu.",
		NextStepTR: "Cüzdanınızı yeniden bağlayıp tekrar deneyin.",
	},
	ErrCodeWalletBlocked: {
		Code:       ErrCodeWalletBlocked,
		HTTPStatus: http.StatusTooManyRequests,
		MessageEN:  "Too many attempts.",
		NextStepEN: "Try again in 15 minutes.",
		MessageTR:  "Çok fazla hatalı giriş denemesi.",
		NextStepTR: "15 dakika sonra tekrar deneyin.",
	},
	ErrCodeRoleMissing: {
		Code:       ErrCodeRoleMissing,
		HTTPStatus: http.StatusForbidden,
		MessageEN:  "This wallet has no role on this node.",
		NextStepEN: "Ask the Administrator.",
		MessageTR:  "Bu cüzdanın bu düğümde tanımlı bir rolü yok.",
		NextStepTR: "Düğüm yöneticisiyle iletişime geçin.",
	},
	ErrCodeRPCUnreachable: {
		Code:       ErrCodeRPCUnreachable,
		HTTPStatus: http.StatusServiceUnavailable,
		MessageEN:  "Blockchain RPC is unreachable.",
		NextStepEN: "Check RPC URL in Settings.",
		MessageTR:  "Blokzincir RPC noktasına ulaşılamıyor.",
		NextStepTR: "Ayarlar > RPC adresini kontrol edin.",
	},
	ErrCodeLLMUnreachable: {
		Code:       ErrCodeLLMUnreachable,
		HTTPStatus: http.StatusServiceUnavailable,
		MessageEN:  "The local model did not respond.",
		NextStepEN: "It may be stopped or out of memory. Check Settings > LLM.",
		MessageTR:  "Yerel model yanıt vermedi.",
		NextStepTR: "Model kapalı olabilir veya bellek yetmemiş olabilir. Ayarlar > LLM bölümünden durumu kontrol edin.",
	},
	ErrCodeLLMBadAnswer: {
		Code:       ErrCodeLLMBadAnswer,
		HTTPStatus: http.StatusServiceUnavailable,
		MessageEN:  "The local model gave no usable answer.",
		NextStepEN: "Send the message again. If it keeps happening, word it differently.",
		MessageTR:  "Yerel model kullanılabilir bir yanıt vermedi.",
		NextStepTR: "Mesajı yeniden gönderin. Sürerse farklı bir ifadeyle deneyin.",
	},
	ErrCodeSSRFBlocked: {
		Code:       ErrCodeSSRFBlocked,
		HTTPStatus: http.StatusBadRequest,
		MessageEN:  "Target address is not allow-listed.",
		NextStepEN: "Add the range in Settings.",
		MessageTR:  "Hedef adres izin verilen ağ aralığında değil.",
		NextStepTR: "Ayarlar bölümünden CIDR aralığını ekleyin.",
	},
	ErrCodeSpecParse: {
		Code:       ErrCodeSpecParse,
		HTTPStatus: http.StatusUnprocessableEntity,
		MessageEN:  "Specification could not be parsed.",
		NextStepEN: "Fix the spec and re-import.",
		MessageTR:  "API spesifikasyonu ayrıştırılamadı.",
		NextStepTR: "Spesifikasyon dosyasını düzeltip yeniden içe aktarın.",
	},
	ErrCodePeerUntrusted: {
		Code:       ErrCodePeerUntrusted,
		HTTPStatus: http.StatusConflict,
		MessageEN:  "Peer is not trusted.",
		NextStepEN: "Pair the peer first.",
		MessageTR:  "Karşı düğüm güvenilir olarak eşleştirilmemiş.",
		NextStepTR: "Önce karşı düğümle eşleşme (pairing) yapın.",
	},
	ErrCodeTermsMismatch: {
		Code:       ErrCodeTermsMismatch,
		HTTPStatus: http.StatusConflict,
		MessageEN:  "Terms do not match the on-chain record.",
		NextStepEN: "Reject the proposal.",
		MessageTR:  "Anlaşma şartları zincirdeki kayıtla eşleşmiyor.",
		NextStepTR: "Anlaşma önerisini reddedin.",
	},
	ErrCodeAgreementNotActive: {
		Code:       ErrCodeAgreementNotActive,
		HTTPStatus: http.StatusConflict,
		MessageEN:  "Agreement is not active.",
		NextStepEN: "Check status/validity.",
		MessageTR:  "Anlaşma aktif durumda değil.",
		NextStepTR: "Anlaşma durumunu ve geçerlilik süresini kontrol edin.",
	},
	ErrCodeQuotaExhausted: {
		Code:       ErrCodeQuotaExhausted,
		HTTPStatus: http.StatusConflict,
		MessageEN:  "Maximum number of runs reached.",
		NextStepEN: "Propose a new agreement.",
		MessageTR:  "Maksimum çalıştırma sayısına ulaşıldı.",
		NextStepTR: "Yeni bir anlaşma önerin.",
	},
	ErrCodeToolDenied: {
		Code:       ErrCodeToolDenied,
		HTTPStatus: http.StatusForbidden,
		MessageEN:  "Tool is not allowed for agents.",
		NextStepEN: "Reclassify or choose another tool.",
		MessageTR:  "Bu aracın ajanlar tarafından çağrılmasına izin verilmiyor.",
		NextStepTR: "Veri sınıfını güncelleyin veya başka bir araç seçin.",
	},
	ErrCodeSignatureInvalid: {
		Code:       ErrCodeSignatureInvalid,
		HTTPStatus: http.StatusBadRequest,
		MessageEN:  "Signature could not be verified.",
		NextStepEN: "Sign again with the officer wallet.",
		MessageTR:  "Kriptografik imza doğrulanamadı.",
		NextStepTR: "Yetkili (Officer) cüzdanıyla yeniden imzalayın.",
	},
	ErrCodeReportVoid: {
		Code:       ErrCodeReportVoid,
		HTTPStatus: http.StatusConflict,
		MessageEN:  "Agreement expired before decision.",
		NextStepEN: "—",
		MessageTR:  "Karar verilmeden önce anlaşma süresi doldu.",
		NextStepTR: "—",
	},
	ErrCodeHashMismatch: {
		Code:       ErrCodeHashMismatch,
		HTTPStatus: http.StatusUnprocessableEntity,
		MessageEN:  "Report does not match the anchored hash.",
		NextStepEN: "Dispute raised automatically.",
		MessageTR:  "Rapor özeti zincirdeki mühürlü özetle eşleşmiyor.",
		NextStepTR: "Otomatik itiraz (dispute) kaydı oluşturuldu.",
	},
	ErrCodeStorageFull: {
		Code:       ErrCodeStorageFull,
		HTTPStatus: http.StatusInsufficientStorage,
		MessageEN:  "Storage is full; operation refused.",
		NextStepEN: "Free disk space.",
		MessageTR:  "Depolama alanı dolu; işlem reddedildi.",
		NextStepTR: "Disk alanı açın.",
	},
	ErrCodeUnsupportedVersion: {
		Code:       ErrCodeUnsupportedVersion,
		HTTPStatus: http.StatusBadRequest,
		MessageEN:  "Peer API version not supported.",
		NextStepEN: "Upgrade the node.",
		MessageTR:  "Peer API sürümü desteklenmiyor.",
		NextStepTR: "Düğüm yazılımını güncelleyin.",
	},
	ErrCodePayloadTooLarge: {
		Code:       ErrCodePayloadTooLarge,
		HTTPStatus: http.StatusRequestEntityTooLarge,
		MessageEN:  "Request body exceeds the 2 MB limit.",
		NextStepEN: "Reduce the payload size below 2 MB and retry.",
		MessageTR:  "İstek gövdesi 2 MB sınırını aşıyor.",
		NextStepTR: "İstek boyutunu 2 MB altına düşürüp tekrar deneyin.",
	},
	ErrCodeRateLimited: {
		Code:       ErrCodeRateLimited,
		HTTPStatus: http.StatusTooManyRequests,
		MessageEN:  "Rate limit exceeded for this IP address.",
		NextStepEN: "Wait briefly before sending more requests.",
		MessageTR:  "Bu IP adresi için istek hız sınırı aşıldı.",
		NextStepTR: "Yeni istek göndermeden önce kısa bir süre bekleyin.",
	},
	ErrCodeForbiddenRoute: {
		Code:       ErrCodeForbiddenRoute,
		HTTPStatus: http.StatusForbidden,
		MessageEN:  "Route is not accessible on this port.",
		NextStepEN: "Use the designated port for this endpoint.",
		MessageTR:  "Bu rotaya bu port üzerinden erişilemez.",
		NextStepTR: "İlgili servis için ayrılmış portu kullanın.",
	},
	ErrCodeAdminCannotApprove: {
		Code:       ErrCodeAdminCannotApprove,
		HTTPStatus: http.StatusForbidden,
		MessageEN:  "Administrators and Operators are not permitted to approve reports.",
		NextStepEN: "Sign in with an on-chain registered Officer wallet.",
		MessageTR:  "Düğüm yöneticileri (Admin/Operator) rapor onaylayamaz.",
		NextStepTR: "Zincirde kayıtlı bir Yetkili (Officer) cüzdanıyla giriş yapın.",
	},
	ErrCodeOfficerPendingChain: {
		Code:       ErrCodeOfficerPendingChain,
		HTTPStatus: http.StatusForbidden,
		MessageEN:  "Officer registration is awaiting finalized on-chain confirmation.",
		NextStepEN: "Wait for the OfficerSet transaction to finalize on Monad.",
		MessageTR:  "Yetkili (Officer) kaydı zincirde kesinleşme (finalized) bekliyor.",
		NextStepTR: "OfficerSet işleminin zincirde kesinleşmesini bekleyin.",
	},
	ErrCodeSetupInvalidState: {
		Code:       ErrCodeSetupInvalidState,
		HTTPStatus: http.StatusConflict,
		MessageEN:  "Setup operation is not permitted in the current node state.",
		NextStepEN: "Check /setup/status and proceed from the active setup step.",
		MessageTR:  "Bu kurulum adımı düğümün mevcut durumunda çalıştırılamaz.",
		NextStepTR: "/setup/status üzerinden aktif kurulum adımını kontrol edin.",
	},
	ErrCodePassphraseTooShort: {
		Code:       ErrCodePassphraseTooShort,
		HTTPStatus: http.StatusBadRequest,
		MessageEN:  "Vault passphrase must be at least 12 characters.",
		NextStepEN: "Choose a strong passphrase with 12 or more characters.",
		MessageTR:  "Kasa parolası en az 12 karakter olmalıdır.",
		NextStepTR: "12 veya daha fazla karakterden oluşan güçlü bir parola girin.",
	},
	ErrCodeNotFound: {
		Code:       ErrCodeNotFound,
		HTTPStatus: http.StatusNotFound,
		MessageEN:  "Requested resource was not found.",
		NextStepEN: "Check the endpoint path and identifier.",
		MessageTR:  "İstenen kaynak bulunamadı.",
		NextStepTR: "Adresi ve kaynak kimliğini kontrol edin.",
	},
	ErrCodeBadRequest: {
		Code:       ErrCodeBadRequest,
		HTTPStatus: http.StatusBadRequest,
		MessageEN:  "Invalid request payload or parameters.",
		NextStepEN: "Verify request fields and retry.",
		MessageTR:  "Geçersiz istek gövdesi veya parametreler.",
		NextStepTR: "İstek alanlarını kontrol edip tekrar deneyin.",
	},
	ErrCodeMethodNotAllowed: {
		Code:       ErrCodeMethodNotAllowed,
		HTTPStatus: http.StatusMethodNotAllowed,
		MessageEN:  "This endpoint does not accept that HTTP method.",
		NextStepEN: "Use POST for JSON-RPC endpoints.",
		MessageTR:  "Bu uç nokta bu HTTP yöntemini kabul etmiyor.",
		NextStepTR: "JSON-RPC uçları için POST kullanın.",
	},
	ErrCodePassphraseIncorrect: {
		Code:       ErrCodePassphraseIncorrect,
		HTTPStatus: http.StatusUnauthorized,
		MessageEN:  "The vault passphrase is incorrect.",
		NextStepEN: "Enter the passphrase chosen during node setup.",
		MessageTR:  "Kasa parolası yanlış.",
		NextStepTR: "Düğüm kurulumunda belirlediğiniz parolayı girin.",
	},
	ErrCodeVaultLocked: {
		Code:       ErrCodeVaultLocked,
		HTTPStatus: http.StatusLocked,
		MessageEN:  "The node vault is locked.",
		NextStepEN: "Unlock the vault with the node passphrase (POST /setup/unlock).",
		MessageTR:  "Düğüm kasası kilitli.",
		NextStepTR: "Kasayı düğüm parolasıyla açın (POST /setup/unlock).",
	},
	ErrCodeTemplateInvalid: {
		Code:       ErrCodeTemplateInvalid,
		HTTPStatus: http.StatusUnprocessableEntity,
		MessageEN:  "The report template is invalid or its example does not match it.",
		NextStepEN: "Fix the schema or column list and the example record, then save again.",
		MessageTR:  "Rapor şablonu geçersiz ya da örnek kayıt şablona uymuyor.",
		NextStepTR: "Şemayı veya kolon listesini ve örnek kaydı düzeltip yeniden kaydedin.",
	},
	ErrCodeRunLimitReached: {
		Code:       ErrCodeRunLimitReached,
		HTTPStatus: http.StatusConflict,
		MessageEN:  "The agreement has used all of its runs.",
		NextStepEN: "Propose a new agreement to continue.",
		MessageTR:  "Anlaşmanın çalıştırma hakkı doldu.",
		NextStepTR: "Devam etmek için yeni bir anlaşma önerin.",
	},
	ErrCodePeerReplay: {
		Code:       ErrCodePeerReplay,
		HTTPStatus: http.StatusConflict,
		MessageEN:  "This peer request was already received (replayed nonce).",
		NextStepEN: "Send the request again with a fresh nonce.",
		MessageTR:  "Bu düğüm isteği daha önce alındı (tekrarlanan nonce).",
		NextStepTR: "İsteği yeni bir nonce ile tekrar gönderin.",
	},
	ErrCodeToolConfidential: {
		Code:       ErrCodeToolConfidential,
		HTTPStatus: http.StatusUnprocessableEntity,
		MessageEN:  "A confidential tool cannot be in an agent's allow-list.",
		NextStepEN: "Remove the tool from the allow-list or reclassify it in the tool catalogue.",
		MessageTR:  "Gizli sınıftaki bir araç ajanın izin listesine eklenemez.",
		NextStepTR: "Aracı izin listesinden çıkarın ya da araç kataloğunda sınıfını değiştirin.",
	},
	ErrCodeRerunLimitReached: {
		Code:       ErrCodeRerunLimitReached,
		HTTPStatus: http.StatusConflict,
		MessageEN:  "This report was already rerun 3 times.",
		NextStepEN: "Reject it without a rerun, or adjust the binding and run again.",
		MessageTR:  "Bu rapor zaten 3 kez yeniden çalıştırıldı.",
		NextStepTR: "Yeniden çalıştırmadan reddedin ya da bağlamayı düzeltip yeniden çalıştırın.",
	},
	ErrCodeDryRunRequired: {
		Code:       ErrCodeDryRunRequired,
		HTTPStatus: http.StatusConflict,
		MessageEN:  "The bound agent has not passed its dry run yet.",
		NextStepEN: "Run the dry run and fix what it reports before scheduling.",
		MessageTR:  "Bağlanan ajan deneme çalıştırmasını henüz geçmedi.",
		NextStepTR: "Deneme çalıştırmasını başlatın, bildirdiklerini düzeltip sonra zamanlayın.",
	},
	ErrCodeNotOfficer: {
		Code:       ErrCodeNotOfficer,
		HTTPStatus: http.StatusForbidden,
		MessageEN:  "The signature does not come from an active Officer of this node.",
		NextStepEN: "Sign with an Officer wallet that is set on chain for this node.",
		MessageTR:  "İmza bu düğümün etkin bir Officer'ından gelmiyor.",
		NextStepTR: "Bu düğüm için zincirde tanımlı bir Officer cüzdanıyla imzalayın.",
	},
	ErrCodeTamperDetected: {
		Code:       ErrCodeTamperDetected,
		HTTPStatus: http.StatusConflict,
		MessageEN:  "The stored report no longer matches its approved and anchored hash; delivery stopped.",
		NextStepEN: "Check the node storage and the audit log; the report must be produced again.",
		MessageTR:  "Saklanan rapor onaylanan ve zincire yazılan hash ile artık eşleşmiyor; teslim durduruldu.",
		NextStepTR: "Düğüm depolamasını ve audit kaydını inceleyin; raporun yeniden üretilmesi gerekir.",
	},
	ErrCodePeerClockSkew: {
		Code:       ErrCodePeerClockSkew,
		HTTPStatus: http.StatusUnauthorized,
		MessageEN:  "The peer request time is more than 2 minutes off.",
		NextStepEN: "Synchronise the node clock (NTP) and retry.",
		MessageTR:  "Düğüm isteğinin zamanı 2 dakikadan fazla sapmış.",
		NextStepTR: "Düğüm saatini (NTP) eşitleyip tekrar deneyin.",
	},
	ErrCodeForbidden: {
		Code:       ErrCodeForbidden,
		HTTPStatus: http.StatusForbidden,
		MessageEN:  "You are not allowed to do this.",
		NextStepEN: "Sign in with an account that has the required permission.",
		MessageTR:  "Bu işlem için yetkiniz yok.",
		NextStepTR: "Gerekli yetkiye sahip bir hesapla giriş yapın.",
	},
	ErrCodeConflict: {
		Code:       ErrCodeConflict,
		HTTPStatus: http.StatusConflict,
		MessageEN:  "The request conflicts with the current state.",
		NextStepEN: "Reload the item and try again.",
		MessageTR:  "İstek mevcut durumla çakışıyor.",
		NextStepTR: "Kaydı yenileyip tekrar deneyin.",
	},
	ErrCodeUpstreamFailed: {
		Code:       ErrCodeUpstreamFailed,
		HTTPStatus: http.StatusBadGateway,
		MessageEN:  "An upstream service returned an error.",
		NextStepEN: "Try again later; if it persists, check the upstream service.",
		MessageTR:  "Bağlı bir servis hata döndürdü.",
		NextStepTR: "Daha sonra tekrar deneyin; sürerse bağlı servisi kontrol edin.",
	},
	ErrCodeServiceUnavailable: {
		Code:       ErrCodeServiceUnavailable,
		HTTPStatus: http.StatusServiceUnavailable,
		MessageEN:  "This feature is not available right now.",
		NextStepEN: "Check the service configuration or try again later.",
		MessageTR:  "Bu özellik şu an kullanılamıyor.",
		NextStepTR: "Servis yapılandırmasını kontrol edin ya da daha sonra tekrar deneyin.",
	},
	ErrCodeUpstreamTimeout: {
		Code:       ErrCodeUpstreamTimeout,
		HTTPStatus: http.StatusGatewayTimeout,
		MessageEN:  "An upstream service did not answer in time.",
		NextStepEN: "Try again later.",
		MessageTR:  "Bağlı bir servis zamanında yanıt vermedi.",
		NextStepTR: "Daha sonra tekrar deneyin.",
	},
	ErrCodeConfigInvalid: {
		Code:       ErrCodeConfigInvalid,
		HTTPStatus: http.StatusInternalServerError,
		MessageEN:  "Node configuration is invalid.",
		NextStepEN: "Fix the setting named in the node log and restart the node.",
		MessageTR:  "Düğüm yapılandırması geçersiz.",
		NextStepTR: "Düğüm kaydında adı geçen ayarı düzeltip düğümü yeniden başlatın.",
	},
	ErrCodeInternal: {
		Code:       ErrCodeInternal,
		HTTPStatus: http.StatusInternalServerError,
		MessageEN:  "An internal node error occurred.",
		NextStepEN: "Check node logs with the request ID.",
		MessageTR:  "Düğüm içinde beklenmeyen bir hata oluştu.",
		NextStepTR: "İstek kimliği (request_id) ile düğüm kayıtlarını kontrol edin.",
	},
	ErrCodeNodeFrozen: {
		Code:       ErrCodeNodeFrozen,
		HTTPStatus: http.StatusForbidden,
		MessageEN:  "This node has been permanently frozen on-chain.",
		NextStepEN: "Deploy and register a new node wallet; frozen nodes cannot transact.",
		MessageTR:  "Bu düğüm zincir üzerinde kalıcı olarak dondurulmuş.",
		NextStepTR: "Yeni bir düğüm cüzdanı kurup kaydedin; dondurulan düğümler işlem yapamaz.",
	},
	ErrCodeNodeInactive: {
		Code:       ErrCodeNodeInactive,
		HTTPStatus: http.StatusConflict,
		MessageEN:  "This node is not active in the on-chain registry.",
		NextStepEN: "Complete node registration or re-register the node before transacting.",
		MessageTR:  "Bu düğüm zincir kaydında aktif değil.",
		NextStepTR: "İşlem yapmadan önce düğüm kaydını tamamlayın veya yeniden kaydedin.",
	},
	ErrCodeOwnerMismatch: {
		Code:       ErrCodeOwnerMismatch,
		HTTPStatus: http.StatusForbidden,
		MessageEN:  "The owner signature does not match the node's bound owner.",
		NextStepEN: "Sign with the wallet address bound as the owner of this node.",
		MessageTR:  "Sahip imzası bu düğüme bağlı sahip adresiyle eşleşmiyor.",
		NextStepTR: "Bu düğümün sahibi olarak tanımlı cüzdan adresiyle imzalayın.",
	},
	ErrCodeInsufficientGas: {
		Code:       ErrCodeInsufficientGas,
		HTTPStatus: http.StatusConflict,
		MessageEN:  "The node wallet does not have enough native gas to pay for this transaction.",
		NextStepEN: "Fund the node operator wallet with MON and retry.",
		MessageTR:  "Düğüm cüzdanında bu işlem için yeterli gas bakiyesi yok.",
		NextStepTR: "Düğüm operatör cüzdanına MON yatırıp tekrar deneyin.",
	},
	ErrCodeTxAmbiguous: {
		Code:       ErrCodeTxAmbiguous,
		HTTPStatus: http.StatusGatewayTimeout,
		MessageEN:  "Transaction submission timed out or returned an ambiguous outcome.",
		NextStepEN: "Wait for confirmation and re-read chain state before retrying.",
		MessageTR:  "İşlem gönderimi zaman aşımına uğradı veya belirsiz bir sonuç döndü.",
		NextStepTR: "Yeniden denemeden önce onaylanmasını bekleyip zincir durumunu kontrol edin.",
	},
	ErrCodeContractRevert: {
		Code:       ErrCodeContractRevert,
		HTTPStatus: http.StatusConflict,
		MessageEN:  "The smart contract rejected this transaction.",
		NextStepEN: "Check node, agreement, and signature state, then retry.",
		MessageTR:  "Akıllı kontrat bu işlemi reddetti.",
		NextStepTR: "Düğüm, anlaşma ve imza durumunu kontrol edip tekrar deneyin.",
	},
	ErrCodeLinkNotActive: {
		Code:       ErrCodeLinkNotActive,
		HTTPStatus: http.StatusConflict,
		MessageEN:  "No active link with this peer.",
		NextStepEN: "Propose a link or ask the peer to accept it.",
		MessageTR:  "Bu düğümle etkin bir bağlantı yok.",
		NextStepTR: "Bağlantı önerin veya karşı tarafın kabul etmesini isteyin.",
	},
	ErrCodeLinkState: {
		Code:       ErrCodeLinkState,
		HTTPStatus: http.StatusConflict,
		MessageEN:  "The link is not in a state that allows this.",
		NextStepEN: "Refresh the link list and retry the step it shows.",
		MessageTR:  "Bağlantı bu işlem için uygun durumda değil.",
		NextStepTR: "Bağlantı listesini yenileyip gösterilen adımı tekrar deneyin.",
	},
	ErrCodeScopeMismatch: {
		Code:       ErrCodeScopeMismatch,
		HTTPStatus: http.StatusConflict,
		MessageEN:  "The tool list changed after you reviewed it.",
		NextStepEN: "Review the current tool list and decide again.",
		MessageTR:  "Araç listesi siz inceledikten sonra değişti.",
		NextStepTR: "Güncel araç listesini inceleyip yeniden karar verin.",
	},
	ErrCodeJobState: {
		Code:       ErrCodeJobState,
		HTTPStatus: http.StatusConflict,
		MessageEN:  "The job is no longer open for this action.",
		NextStepEN: "Refresh the job; another decision already landed.",
		MessageTR:  "İş bu işlem için artık açık değil.",
		NextStepTR: "İşi yenileyin; başka bir karar zincire yazılmış.",
	},
	ErrCodeKeyStale: {
		Code:       ErrCodeKeyStale,
		HTTPStatus: http.StatusConflict,
		MessageEN:  "The recipient rotated its encryption key.",
		NextStepEN: "Refresh the peer and send the job again.",
		MessageTR:  "Alıcı düğüm şifreleme anahtarını yeniledi.",
		NextStepTR: "Karşı düğümü yenileyip işi tekrar gönderin.",
	},
	ErrCodeChainWritesDisabled: {
		Code:       ErrCodeChainWritesDisabled,
		HTTPStatus: http.StatusServiceUnavailable,
		MessageEN:  "Chain writes are off on this server.",
		NextStepEN: "Start the chain worker (USE_TEMPORAL=true) and retry.",
		MessageTR:  "Bu sunucuda zincire yazma kapalı.",
		NextStepTR: "Zincir işçisini başlatın (USE_TEMPORAL=true) ve tekrar deneyin.",
	},
	ErrCodeNoToolCall: {
		Code:       ErrCodeNoToolCall,
		HTTPStatus: http.StatusUnprocessableEntity,
		MessageEN:  "The agent finished without calling any allowed tool.",
		NextStepEN: "Use a model that supports tool calls, then run again.",
		MessageTR:  "Ajan izin verilen hiçbir aracı çağırmadan bitirdi.",
		NextStepTR: "Araç çağırabilen bir model seçip yeniden çalıştırın.",
	},
	ErrCodeJobRejected: {
		Code:       ErrCodeJobRejected,
		HTTPStatus: http.StatusConflict,
		MessageEN:  "The recipient rejected the job.",
		NextStepEN: "Contact the recipient's operator.",
		MessageTR:  "Alıcı düğüm işi reddetti.",
		NextStepTR: "Alıcı düğümün operatörüyle görüşün.",
	},
	ErrCodeJobRejectedPolicyScope: {
		Code:       ErrCodeJobRejectedPolicyScope,
		HTTPStatus: http.StatusConflict,
		MessageEN:  "Rejected: the tool or arguments are outside the agreed scope.",
		NextStepEN: "Ask the recipient to widen the link scope or policy.",
		MessageTR:  "Reddedildi: araç veya argümanlar anlaşılan kapsamın dışında.",
		NextStepTR: "Alıcıdan bağlantı kapsamını veya politikayı genişletmesini isteyin.",
	},
	ErrCodeJobRejectedQuota: {
		Code:       ErrCodeJobRejectedQuota,
		HTTPStatus: http.StatusConflict,
		MessageEN:  "Rejected: the recipient's quota or rate limit was reached.",
		NextStepEN: "Wait and send the job again later.",
		MessageTR:  "Reddedildi: alıcının kotası veya hız sınırı doldu.",
		NextStepTR: "Bir süre bekleyip işi yeniden gönderin.",
	},
	ErrCodeJobRejectedSize: {
		Code:       ErrCodeJobRejectedSize,
		HTTPStatus: http.StatusConflict,
		MessageEN:  "Rejected: the job payload is too large.",
		NextStepEN: "Send smaller arguments.",
		MessageTR:  "Reddedildi: iş içeriği çok büyük.",
		NextStepTR: "Daha küçük argümanlarla gönderin.",
	},
	ErrCodeJobRejectedLink: {
		Code:       ErrCodeJobRejectedLink,
		HTTPStatus: http.StatusConflict,
		MessageEN:  "Rejected: the link was not active for this job.",
		NextStepEN: "Check the link with this peer and send again.",
		MessageTR:  "Reddedildi: bu iş için bağlantı etkin değildi.",
		NextStepTR: "Bu düğümle bağlantıyı kontrol edip yeniden gönderin.",
	},
	ErrCodeJobRejectedOfficer: {
		Code:       ErrCodeJobRejectedOfficer,
		HTTPStatus: http.StatusConflict,
		MessageEN:  "Rejected by the recipient's Officer.",
		NextStepEN: "Read the Officer's note and contact the recipient.",
		MessageTR:  "Alıcının yetkilisi (Officer) işi reddetti.",
		NextStepTR: "Officer notunu okuyup alıcıyla görüşün.",
	},
	ErrCodeJobRejectedKeyRevoked: {
		Code:       ErrCodeJobRejectedKeyRevoked,
		HTTPStatus: http.StatusConflict,
		MessageEN:  "Rejected: the recipient revoked the key used for this job.",
		NextStepEN: "Refresh the peer and send the job again.",
		MessageTR:  "Reddedildi: alıcı bu işte kullanılan anahtarı iptal etti.",
		NextStepTR: "Karşı düğümü yenileyip işi tekrar gönderin.",
	},
	ErrCodeJobRejectedBlobFetch: {
		Code:       ErrCodeJobRejectedBlobFetch,
		HTTPStatus: http.StatusConflict,
		MessageEN:  "Rejected: the recipient could not fetch or verify the payload.",
		NextStepEN: "Check this node's blob endpoint and send again.",
		MessageTR:  "Reddedildi: alıcı iş içeriğini alamadı veya doğrulayamadı.",
		NextStepTR: "Bu düğümün blob uç noktasını kontrol edip yeniden gönderin.",
	},
	ErrCodeJobRejectedDuplicateBlob: {
		Code:       ErrCodeJobRejectedDuplicateBlob,
		HTTPStatus: http.StatusConflict,
		MessageEN:  "Rejected: the same payload was already sent.",
		NextStepEN: "Send a new job instead of repeating the old one.",
		MessageTR:  "Reddedildi: aynı içerik daha önce gönderilmiş.",
		NextStepTR: "Eski işi tekrarlamak yerine yeni bir iş gönderin.",
	},
	ErrCodePairCodeInvalid: {
		Code:       ErrCodePairCodeInvalid,
		HTTPStatus: http.StatusUnauthorized,
		MessageEN:  "Pairing code is invalid, expired, or already used.",
		NextStepEN: "Generate a new QR pairing code from the Embassy dashboard.",
		MessageTR:  "Eşleştirme kodu geçersiz, süresi dolmuş veya daha önce kullanılmış.",
		NextStepTR: "Embassy panelinden yeni bir QR eşleştirme kodu oluşturun.",
	},
	ErrCodeDeviceRevoked: {
		Code:       ErrCodeDeviceRevoked,
		HTTPStatus: http.StatusUnauthorized,
		MessageEN:  "This paired device has been revoked.",
		NextStepEN: "Pair the device again from the Embassy dashboard using a new QR code.",
		MessageTR:  "Bu eşleştirilmiş cihazın erişimi iptal edildi.",
		NextStepTR: "Embassy panelinden yeni bir QR kodu ile cihazı yeniden eşleştirin.",
	},
	ErrCodePushNotConfigured: {
		Code:       ErrCodePushNotConfigured,
		HTTPStatus: http.StatusServiceUnavailable,
		MessageEN:  "Push notifications are not configured on this node.",
		NextStepEN: "Set EMBASSY_FCM_CREDENTIALS_FILE in the node environment and restart.",
		MessageTR:  "Bu düğümde push bildirimleri yapılandırılmamış.",
		NextStepTR: "Düğüm ortamında EMBASSY_FCM_CREDENTIALS_FILE değişkenini tanımlayıp yeniden başlatın.",
	},
	ErrCodeDeviceMismatch: {
		Code:       ErrCodeDeviceMismatch,
		HTTPStatus: http.StatusForbidden,
		MessageEN:  "Submitted device_id does not match the paired device session.",
		NextStepEN: "Retry from the paired mobile approver device or re-pair with a new QR code.",
		MessageTR:  "Gönderilen device_id eşleştirilmiş cihaz oturumuyla eşleşmiyor.",
		NextStepTR: "Eşleştirilmiş mobil onaylayıcı cihazdan tekrar deneyin veya yeni bir QR kodu ile yeniden eşleştirin.",
	},
}

// CatalogCodeForRejectReason maps a rejectJob reason code (ADR §3.3) to the
// catalogue code the requester is shown (F-FED-15). Unknown codes fall back
// to JOB_REJECTED.
func CatalogCodeForRejectReason(reason chain.ReasonCode) string {
	switch reason {
	case chain.ReasonPolicyScope:
		return ErrCodeJobRejectedPolicyScope
	case chain.ReasonQuota:
		return ErrCodeJobRejectedQuota
	case chain.ReasonSize:
		return ErrCodeJobRejectedSize
	case chain.ReasonLink:
		return ErrCodeJobRejectedLink
	case chain.ReasonOperator:
		return ErrCodeJobRejectedOfficer
	case chain.ReasonKeyRevoked:
		return ErrCodeJobRejectedKeyRevoked
	case chain.ReasonBlobFetch:
		return ErrCodeJobRejectedBlobFetch
	case chain.ReasonDuplicateBlob:
		return ErrCodeJobRejectedDuplicateBlob
	}
	return ErrCodeJobRejected
}

// codeForChainType maps a chaintq typed outcome (RegistryError.Type,
// LinkError.Type or a Temporal ApplicationError's Type()) to a code.
func codeForChainType(t string) (string, bool) {
	switch t {
	case chaintq.ErrTypeEmbassyNotOfficer:
		return ErrCodeNotOfficer, true
	case chaintq.ErrTypeEmbassyOfficerSignature, chaintq.ErrTypeEmbassyOwnerSignature:
		return ErrCodeSignatureInvalid, true
	case chaintq.ErrTypeEmbassyNodeFrozen:
		return ErrCodeNodeFrozen, true
	case chaintq.ErrTypeEmbassyNodeInactive:
		return ErrCodeNodeInactive, true
	case chaintq.ErrTypeEmbassyWrongParty, chaintq.ErrTypeEmbassyNotJobParty, chaintq.ErrTypeEmbassyNotAuthorized:
		return ErrCodeForbidden, true
	case chaintq.ErrTypeEmbassyAgreementState, chaintq.ErrTypeEmbassyNodeAlreadyActive:
		return ErrCodeConflict, true
	case chaintq.ErrTypeEmbassyAgreementBadInput, chaintq.ErrTypeEmbassyRegistryBadInput, chaintq.ErrTypeEmbassyBadScope:
		return ErrCodeBadRequest, true
	case chaintq.ErrTypeEmbassyPaused, chaintq.ErrTypeNotConfigured:
		return ErrCodeServiceUnavailable, true
	case chaintq.ErrTypeEmbassySignerMismatch:
		return ErrCodeConfigInvalid, true
	case chaintq.ErrTypeInsufficientFunds:
		return ErrCodeInsufficientGas, true
	case chaintq.ErrTypeSendAmbiguous:
		return ErrCodeTxAmbiguous, true
	case chaintq.ErrTypeTxFailed:
		return ErrCodeContractRevert, true
	case chaintq.ErrTypeEmbassyLinkNotActive:
		return ErrCodeLinkNotActive, true
	case chaintq.ErrTypeEmbassyLinkState:
		return ErrCodeLinkState, true
	case chaintq.ErrTypeEmbassyScopeMismatch:
		return ErrCodeScopeMismatch, true
	case chaintq.ErrTypeEmbassyJobNotOpen, chaintq.ErrTypeEmbassyJobNotAccepted:
		return ErrCodeJobState, true
	case chaintq.ErrTypeEmbassyStaleKey:
		return ErrCodeKeyStale, true
	}
	return "", false
}

// CatalogCodeForChainError maps pkg/chain, pkg/chaintq, and pkg/embassyfed
// errors to canonical gateway catalogue codes (F-CHN-09, z8tj1j3ra9).
func CatalogCodeForChainError(err error) (string, bool) {
	if err == nil {
		return "", false
	}
	var notOfficer *chain.ErrNotOfficer
	if errors.As(err, &notOfficer) {
		return ErrCodeNotOfficer, true
	}
	var nodeInactive *chain.ErrNodeInactive
	if errors.As(err, &nodeInactive) {
		return ErrCodeNodeInactive, true
	}
	var sendAmbiguous *chain.ErrSendAmbiguous
	if errors.As(err, &sendAmbiguous) {
		return ErrCodeTxAmbiguous, true
	}
	var regErr *chaintq.RegistryError
	if errors.As(err, &regErr) {
		if code, ok := codeForChainType(regErr.Type); ok {
			return code, true
		}
	}
	var linkErr *chaintq.LinkError
	if errors.As(err, &linkErr) {
		if code, ok := codeForChainType(linkErr.Type); ok {
			return code, true
		}
	}
	// Job writes come back as Temporal application errors; read their Type()
	// through an interface so the gateway does not import the SDK.
	var typed interface{ Type() string }
	if errors.As(err, &typed) {
		if code, ok := codeForChainType(typed.Type()); ok {
			return code, true
		}
	}
	switch {
	case errors.Is(err, embassyfed.ErrNotOfficer), errors.Is(err, embassyports.ErrNotOfficer):
		return ErrCodeNotOfficer, true
	case errors.Is(err, embassyfed.ErrSignatureExpired), errors.Is(err, chain.ErrSignatureExpired),
		errors.Is(err, chain.ErrInvalidSignature), errors.Is(err, chain.ErrZeroOwner),
		errors.Is(err, chain.ErrOwnerIsOperator):
		return ErrCodeSignatureInvalid, true
	case errors.Is(err, chain.ErrOwnerMismatch):
		return ErrCodeOwnerMismatch, true
	case errors.Is(err, chain.ErrNodeIsFrozen):
		return ErrCodeNodeFrozen, true
	case errors.Is(err, chain.ErrNodeNotActive):
		return ErrCodeNodeInactive, true
	case errors.Is(err, chain.ErrWrongParty), errors.Is(err, chain.ErrSelfAgreement):
		return ErrCodeForbidden, true
	case errors.Is(err, chain.ErrAgreementNotActive):
		return ErrCodeAgreementNotActive, true
	case errors.Is(err, chain.ErrInvalidState), errors.Is(err, chain.ErrAgreementExists),
		errors.Is(err, chain.ErrReportExists), errors.Is(err, chain.ErrReportNotAnchored),
		errors.Is(err, chain.ErrHashMatches), errors.Is(err, chain.ErrCancellationPending),
		errors.Is(err, chain.ErrInvalidAuditIndex), errors.Is(err, chain.ErrNodeAlreadyActive):
		return ErrCodeConflict, true
	case errors.Is(err, chain.ErrZeroAgreementID), errors.Is(err, chain.ErrZeroHash),
		errors.Is(err, chain.ErrInvalidValidity), errors.Is(err, chain.ErrZeroMaxRuns),
		errors.Is(err, chain.ErrInvalidOfficer), errors.Is(err, chain.ErrUnknownNode),
		errors.Is(err, chain.ErrInvalidEndpoint), errors.Is(err, chain.ErrInvalidDisplayName),
		errors.Is(err, chain.ErrZeroEncKey):
		return ErrCodeBadRequest, true
	case errors.Is(err, chain.ErrPaused):
		return ErrCodeServiceUnavailable, true
	case errors.Is(err, chain.ErrLinkNotActive):
		return ErrCodeLinkNotActive, true
	case errors.Is(err, chain.ErrNotProposed), errors.Is(err, chain.ErrNotCountered),
		errors.Is(err, chain.ErrNoPendingProposal), errors.Is(err, chain.ErrNothingToRevoke):
		return ErrCodeLinkState, true
	case errors.Is(err, chain.ErrJobNotOpen), errors.Is(err, chain.ErrJobNotAccepted):
		return ErrCodeJobState, true
	case errors.Is(err, chain.ErrNotAuthorized), errors.Is(err, chain.ErrNotJobSender),
		errors.Is(err, chain.ErrNotJobRecipient):
		return ErrCodeForbidden, true
	case errors.Is(err, chain.ErrNotPaused), errors.Is(err, chain.ErrRenounceDisabled):
		return ErrCodeConflict, true
	case errors.Is(err, chain.ErrSelfJob), errors.Is(err, chain.ErrSelfLink),
		errors.Is(err, chain.ErrZeroAddress), errors.Is(err, chain.ErrZeroPayloadHash),
		errors.Is(err, chain.ErrZeroPayloadSize), errors.Is(err, chain.ErrZeroResultHash),
		errors.Is(err, chain.ErrZeroScopeHash), errors.Is(err, chain.ErrInvalidScopeTool):
		return ErrCodeBadRequest, true
	case errors.Is(err, chain.ErrNoSigner), errors.Is(err, chain.ErrRegistryNotConfigured):
		return ErrCodeConfigInvalid, true
	case errors.Is(err, chaintq.ErrDisabled):
		return ErrCodeChainWritesDisabled, true
	case errors.Is(err, chain.ErrTxReverted), errors.Is(err, chain.ErrOutOfGas):
		return ErrCodeContractRevert, true
	case errors.Is(err, chain.ErrUnexpectedLog), errors.Is(err, chain.ErrLogWrongContract),
		errors.Is(err, chain.ErrLogRemoved), errors.Is(err, chain.ErrJobCreatedLogMissing),
		errors.Is(err, chain.ErrJobCreatedLogMismatch):
		return ErrCodeTxAmbiguous, true
	case errors.Is(err, netguard.ErrBodyTooLarge):
		return ErrCodeUpstreamFailed, true
	case chain.IsInsufficientFunds(err):
		return ErrCodeInsufficientGas, true
	case errors.Is(err, chain.ErrReceiptTimeout):
		return ErrCodeTxAmbiguous, true
	case errors.Is(err, chain.ErrContractRevert):
		return ErrCodeContractRevert, true
	}
	return "", false
}

// CatalogEntries returns all error catalogue entries sorted deterministically
// by code (used for tests and JSON export to Dart/Flutter; F-GW-07 §4).
func CatalogEntries() []CatalogEntry {
	keys := make([]string, 0, len(defaultCatalog))
	for k := range defaultCatalog {
		keys = append(keys, k)
	}
	sort.Strings(keys)
	out := make([]CatalogEntry, 0, len(keys))
	for _, k := range keys {
		out = append(out, defaultCatalog[k])
	}
	return out
}

// ExportCatalogJSON serializes the entire error catalogue as deterministic
// indented JSON for Dart/Flutter synchronization (F-GW-07 Step 3).
func ExportCatalogJSON() ([]byte, error) {
	b, err := json.MarshalIndent(CatalogEntries(), "", "  ")
	if err != nil {
		return nil, err
	}
	return append(b, '\n'), nil
}

// CatalogError is a typed domain error that maps directly to an ErrorCatalogue
// entry. Detail is for server-side logs only and is NEVER sent to the client.
type CatalogError struct {
	Code   string
	Detail string
	// Public: Detail may be shown to the operator (4xx only).
	Public bool
}

func (e *CatalogError) Error() string {
	if e.Detail != "" {
		return e.Code + ": " + e.Detail
	}
	return e.Code
}

// Is allows errors.Is comparisons against sentinel *CatalogError instances by
// matching on Code.
func (e *CatalogError) Is(target error) bool {
	t, ok := target.(*CatalogError)
	if !ok {
		return false
	}
	return e.Code == t.Code
}

// NewCatalogError creates a typed error for the given catalogue code.
func NewCatalogError(code, detail string) *CatalogError {
	return &CatalogError{Code: code, Detail: detail}
}

// NewPublicCatalogError is NewCatalogError whose detail the operator sees in
// the response's "detail" field (4xx only). Use it for validation messages
// that name a place (a line, a field path), never for values or internals.
func NewPublicCatalogError(code, detail string) *CatalogError {
	return &CatalogError{Code: code, Detail: detail, Public: true}
}

// LookupError resolves an error code to its HTTP status and localized
// ErrorBody. Unknown codes (or legacy "INTERNAL_ERROR") map safely to
// ErrCodeInternal ("INTERNAL", 500; F-GW-07 §4).
func LookupError(code, lang, requestID string) (int, ErrorBody) {
	if code == "INTERNAL_ERROR" {
		code = ErrCodeInternal
	}
	entry, ok := defaultCatalog[code]
	if !ok {
		entry = defaultCatalog[ErrCodeInternal]
		code = ErrCodeInternal
	}
	useTR := isTurkish(lang)
	msg := entry.MessageEN
	next := entry.NextStepEN
	if useTR && entry.MessageTR != "" {
		msg = entry.MessageTR
		next = entry.NextStepTR
	}
	return entry.HTTPStatus, ErrorBody{
		Code:      code,
		Message:   msg,
		NextStep:  next,
		RequestID: requestID,
		Error:     msg,
	}
}

// clientStatus is the status a node response goes out with. Cloudflare, which
// the panels sit behind, swaps the body of an origin's 502 or 504 for its own
// page, so the reason and next step would be lost. Those go out as 503; the
// catalogue code in the body still says what happened.
func clientStatus(status int) int {
	if status == http.StatusBadGateway || status == http.StatusGatewayTimeout {
		return http.StatusServiceUnavailable
	}
	return status
}

// WriteCatalogError writes a standardized JSON error response for the given
// catalogue code, pulling the request ID and language preference from r.
func WriteCatalogError(w http.ResponseWriter, r *http.Request, code string) {
	reqID := ensureRequestID(w, r)
	lang := ""
	if r != nil {
		lang = r.Header.Get("Accept-Language")
	}
	status, body := LookupError(code, lang, reqID)
	w.Header().Set("Content-Type", "application/json; charset=utf-8")
	w.Header().Set("X-Content-Type-Options", "nosniff")
	w.WriteHeader(clientStatus(status))
	_ = json.NewEncoder(w).Encode(body)
}

func writeCatalogErrorDetail(w http.ResponseWriter, r *http.Request, code, detail string) {
	reqID := ensureRequestID(w, r)
	lang := ""
	if r != nil {
		lang = r.Header.Get("Accept-Language")
	}
	status, body := LookupError(code, lang, reqID)
	body.Detail = detail
	w.Header().Set("Content-Type", "application/json; charset=utf-8")
	w.Header().Set("X-Content-Type-Options", "nosniff")
	w.WriteHeader(clientStatus(status))
	_ = json.NewEncoder(w).Encode(body)
}

// CodeForStatus is the generic catalogue code for an HTTP error status, used
// where a response has no domain code (F-GW-07).
func CodeForStatus(status int) string {
	switch status {
	case http.StatusBadRequest, http.StatusUnprocessableEntity:
		return ErrCodeBadRequest
	case http.StatusUnauthorized:
		return ErrCodeAuthFailed
	case http.StatusForbidden:
		return ErrCodeForbidden
	case http.StatusNotFound:
		return ErrCodeNotFound
	case http.StatusMethodNotAllowed:
		return ErrCodeMethodNotAllowed
	case http.StatusConflict:
		return ErrCodeConflict
	case http.StatusRequestEntityTooLarge:
		return ErrCodePayloadTooLarge
	case http.StatusTooManyRequests:
		return ErrCodeRateLimited
	case http.StatusBadGateway:
		return ErrCodeUpstreamFailed
	case http.StatusServiceUnavailable:
		return ErrCodeServiceUnavailable
	case http.StatusGatewayTimeout:
		return ErrCodeUpstreamTimeout
	}
	if status >= 400 && status < 500 {
		return ErrCodeBadRequest
	}
	return ErrCodeInternal
}

// DetailedErrorBody is the catalogue body for a response that keeps its own
// HTTP status, its specific (content-free) text in Error, and optionally a
// domain code instead of the generic one. It is the bridge for services
// whose clients already read "error" / domain "code" (embassy-service).
// For 500 the detail is logged with the request id and never returned.
func DetailedErrorBody(w http.ResponseWriter, r *http.Request, status int, domainCode, detail string) ErrorBody {
	reqID := ensureRequestID(w, r)
	lang := ""
	if r != nil {
		lang = r.Header.Get("Accept-Language")
	}
	generic := CodeForStatus(status)
	_, body := LookupError(generic, lang, reqID)
	if domainCode != "" {
		body.Code = domainCode
	}
	switch {
	case status >= 500 && status != http.StatusBadGateway && status != http.StatusServiceUnavailable && status != http.StatusGatewayTimeout:
		if detail != "" {
			slog.ErrorContext(logCtx(r, reqID), "5xx response", "component", "catalog", "code", body.Code, "detail", detail)
		}
	case detail != "":
		body.Error = detail
	}
	return body
}

// WriteError maps any Go error (including *CatalogError, http.MaxBytesError, or
// unknown internal errors) to a standardized ErrorBody response. For 5xx or
// unknown errors, internal details are logged server-side with request_id and
// NEVER leaked into the HTTP response (F-GW-07 §3, §4).
func WriteError(w http.ResponseWriter, r *http.Request, err error) {
	reqID := ensureRequestID(w, r)
	var catErr *CatalogError
	if errors.As(err, &catErr) {
		status, _ := LookupError(catErr.Code, "", reqID)
		if status >= 500 && catErr.Detail != "" {
			slog.ErrorContext(logCtx(r, reqID), "5xx catalog error", "component", "gateway", "code", catErr.Code, "detail", catErr.Detail)
		}
		if catErr.Public && status < 500 && catErr.Detail != "" {
			writeCatalogErrorDetail(w, r, catErr.Code, catErr.Detail)
			return
		}
		WriteCatalogError(w, r, catErr.Code)
		return
	}
	var maxBytesErr *http.MaxBytesError
	if errors.As(err, &maxBytesErr) {
		WriteCatalogError(w, r, ErrCodePayloadTooLarge)
		return
	}
	if err != nil {
		slog.ErrorContext(logCtx(r, reqID), "internal error", "component", "gateway", "code", ErrCodeInternal, "detail", err.Error())
	}
	WriteCatalogError(w, r, ErrCodeInternal)
}

// RecoverAndCatalogMiddleware catches any panic in next, logs the panic value
// server-side with the request ID (without sending any stack trace to the
// client), and writes a clean 500 INTERNAL ErrorBody response (F-GW-07 Step 2).
func RecoverAndCatalogMiddleware(next http.Handler) http.Handler {
	if next == nil {
		next = http.NotFoundHandler()
	}
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		defer func() {
			if rec := recover(); rec != nil {
				reqID := ensureRequestID(w, r)
				slog.ErrorContext(logCtx(r, reqID), "recovered panic", "component", "gateway", "code", ErrCodeInternal, "panic", fmt.Sprint(rec))
				WriteCatalogError(w, r, ErrCodeInternal)
			}
		}()
		next.ServeHTTP(w, r)
	})
}

func ensureRequestID(w http.ResponseWriter, r *http.Request) string {
	reqID := RequestIDFromRequest(r)
	if reqID == "" {
		reqID = newRequestID()
		if r != nil {
			r.Header.Set(HeaderRequestID, reqID)
		}
	}
	if w != nil {
		w.Header().Set(HeaderRequestID, reqID)
	}
	return reqID
}

func isTurkish(acceptLang string) bool {
	primary := strings.ToLower(strings.TrimSpace(acceptLang))
	if idx := strings.IndexAny(primary, ",;"); idx >= 0 {
		primary = primary[:idx]
	}
	return primary == "tr" || strings.HasPrefix(primary, "tr-")
}

type reqIDKeyType struct{}

// HeaderRequestID is the canonical request correlation header set by the edge.
const HeaderRequestID = "X-Request-Id"

// WithRequestID returns a copy of ctx carrying the request ID.
// The ID is also handed to elog so structured log lines written with this
// context carry request_id (F-FND-04).
func WithRequestID(ctx context.Context, id string) context.Context {
	return context.WithValue(elog.WithRequestID(ctx, id), reqIDKeyType{}, id)
}

// RequestIDFromContext extracts the request ID stored by the edge middleware.
func RequestIDFromContext(ctx context.Context) string {
	if ctx == nil {
		return ""
	}
	id, _ := ctx.Value(reqIDKeyType{}).(string)
	return id
}

// RequestIDFromRequest extracts the request ID from r's context or header.
func RequestIDFromRequest(r *http.Request) string {
	if r == nil {
		return ""
	}
	if id := RequestIDFromContext(r.Context()); id != "" {
		return id
	}
	return fmt.Sprint(strings.TrimSpace(r.Header.Get(HeaderRequestID)))
}

// logCtx is r's context with reqID, so the JSON log line carries request_id
// (and trace_id when the edge set one) as fields (F-FND-04).
func logCtx(r *http.Request, reqID string) context.Context {
	ctx := context.Background()
	if r != nil {
		ctx = r.Context()
	}
	if elog.RequestID(ctx) == "" && reqID != "" {
		ctx = elog.WithRequestID(ctx, reqID)
	}
	return ctx
}
