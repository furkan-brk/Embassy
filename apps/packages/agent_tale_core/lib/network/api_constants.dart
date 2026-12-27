// Addresses of the API.

class ApiConstants {
  static const String baseUrl = String.fromEnvironment(
    'API_BASE_URL',
    defaultValue: 'http://localhost:9080',
  );
  static const String apiV1 = '$baseUrl/api/v1';

  /// Resolves a server-supplied media reference to a loadable URL.
  ///
  /// The backend now stores relative paths for every storage backend (the
  /// object store is private and read back through /api/v1/images/*), but
  /// legacy rows and genuine external CDN URLs are still absolute. Blindly
  /// prefixing [baseUrl] double-prefixes the absolute case into an unreachable
  /// URL, and the resulting silent image error is indistinguishable from an
  /// agent that simply has no image — the card falls back to its procedural
  /// placeholder either way. The Go side already guards this in three places
  /// (image_service.go, seo.go, social.go); this is the client's copy.
  static String resolveMediaUrl(String ref) =>
      ref.startsWith('http://') || ref.startsWith('https://')
          ? ref
          : '$baseUrl$ref';

  // ── Auth ──────────────────────────────────────────────────────────────────
  static const String authNonce = '$apiV1/auth/nonce';
  static const String authVerify = '$apiV1/auth/verify';
  static const String authGoogle = '$apiV1/auth/google';
  static const String authLogin = '$apiV1/auth/login';
  static const String authRegister = '$apiV1/auth/register';
  static const String authPasswordReset = '$apiV1/auth/reset-password';
  // Frontend → backend "I dropped the signing request" hint so the stored
  // nonce can be invalidated even when no verify call ever happens (user
  // closed the popup, MetaMask threw, signature timed out, etc.).
  static const String authAbandon = '$apiV1/auth/abandon';

  // Optional cache invalidation hints; normal API/TTL behavior is the fallback.
  static const String eventsTicket = '$apiV1/events/ticket';
  static const String events = '$apiV1/events';

  // ── Agents ────────────────────────────────────────────────────────────────
  static const String agents = '$apiV1/agents';
  static const String agentCategories = '$agents/categories';
  static const String agentsForYou = '$agents/for-you';
  static const String agentSearchStatus = '$agents/search-status';

  // ── User ──────────────────────────────────────────────────────────────────
  static const String userLibrary = '$apiV1/user/library';
  static const String userCredits = '$apiV1/user/credits';
  static const String userCreditHistory = '$apiV1/user/credits/history';
  static const String userCreditsTopup = '$apiV1/user/credits/topup';
  static const String userProfile = '$apiV1/user/profile';
  static const String userApiKeys = '$apiV1/user/api-keys';
  static const String userNotifPrefs = '$apiV1/user/notifications/prefs';
  static const String userNotifInbox = '$apiV1/user/notifications/inbox';
  static const String userNotifPushKey =
      '$apiV1/user/notifications/push/vapid-public-key';
  static const String userNotifPushSubs =
      '$apiV1/user/notifications/push/subscriptions';
  static const String userNotifUnreadCount =
      '$apiV1/user/notifications/unread-count';
  static const String users = '$apiV1/users';

  // ── Developer tooling (v3.31) ─────────────────────────────────────────────
  static const String userTesterBugReports = '$apiV1/user/tester/bug-reports';
  static const String userTesterRuns = '$apiV1/user/tester/runs';
  static const String userConnectors = '$apiV1/user/connectors';
  // Bring-your-own-key AI provider for the user's agent chats.
  static const String userAiProvider = '$apiV1/user/ai-provider';

  // ── Guilds ────────────────────────────────────────────────────────────────
  static const String guilds = '$apiV1/guilds';
  static const String dungeonMaster = '$apiV1/dungeon-master';

  // ── Workspace (missions + legend) ─────────────────────────────────────────
  static const String userMissions = '$apiV1/user/missions';
  static const String userLegendWorkflows = '$apiV1/user/legend/workflows';

  /// Named secrets for imported components (values are write-only).
  static const String foreignCredentials = '$apiV1/foreign-credentials';
  static const String userLegendCatalog = '$apiV1/user/legend/catalog';
  static const String userLegendExecutions = '$apiV1/user/legend/executions';
  static const String userRuns = '$apiV1/user/runs';
  static const String userParties = '$apiV1/user/parties';
  static const String missionsPublic = '$apiV1/missions/public';
  static const String legendWorkflowsPublic = '$apiV1/legend/workflows/public';

  // ── MCP Bridge ────────────────────────────────────────────────────────────
  static const String toolsets = '$apiV1/toolsets';

  // ── Lore — agent memory (E8) ──────────────────────────────────────────
  static const String loreBases = '$apiV1/lore/bases';
  static const String loreCapabilities = '$apiV1/lore/capabilities';
  static const String loreSearch = '$apiV1/lore/search';
  static const String loreHub = '$apiV1/lore/hub';

  // ── Platform-wide admin AI provider config (v3.80) — hosted by
  // lore-service but covers every AI usage, not just Lore's.
  static const String aiConfig = '$apiV1/ai-config';
  static const String roles = '$apiV1/roles';

  // ── Embassy federation (E9 #17–#21) — embassyjobs behind core-service; 404
  // when the deployment runs without it.
  static const String embassy = '$apiV1/embassy';

  // ── Assistant (v3.42 in-app "Zephyr-style" chat) ──────────────────────────
  static const String assistantChat = '$apiV1/assistant/chat';

  /// Platform treasury wallet that credit top-up MON transfers are sent to.
  /// Supplied at build time: --dart-define TREASURY_WALLET=0x…
  static const String treasuryWallet = String.fromEnvironment(
    'TREASURY_WALLET',
    defaultValue: '0x0000000000000000000000000000000000000001',
  );
}
