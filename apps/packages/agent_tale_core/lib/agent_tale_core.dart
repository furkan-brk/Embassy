// ignore: unnecessary_library_name
library agent_tale_core;

export 'auth/auth.dart';
// ── Embassy EIP-712 Signing Layer (F-UI-02 / F-UI-20) ────────────────────────
export 'embassy/embassy_eip712.dart';
export 'embassy/embassy_keccak.dart';
// ── Localization ─────────────────────────────────────────────────────────────
export 'l10n/gen/app_localizations.dart';
export 'l10n/locale_controller.dart';
// ── Core Domain Models ───────────────────────────────────────────────────────
export 'models/models.dart';
// ── Network Client & Auth Hooks ──────────────────────────────────────────────
export 'network/network.dart';
// ── Browser push ────────────────────────────────────────────────────────────
export 'push/push.dart';
export 'storage/storage.dart';
export 'theme/theme.dart';
// ── Design Tokens & UI System ────────────────────────────────────────────────
export 'tokens/tokens.dart';
// ── Utilities & Codecs ───────────────────────────────────────────────────────
export 'utils/utils.dart';
// ── Foundational Shared Widgets ──────────────────────────────────────────────
export 'widgets/widgets.dart';
