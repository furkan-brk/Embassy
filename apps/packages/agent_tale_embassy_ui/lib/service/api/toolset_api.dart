// lib/service/api/toolset_api.dart — ApiService domain surface for the MCP
// Bridge toolset registry (Settings ▸ Developer ▸ MCP Bridge). Part of the
// api_service.dart library. Covers the list + OpenAPI-import paths; per-slug
// admin operations (publish/validate/quota) land with the toolset detail work.

import 'dart:async';
import 'dart:convert';

import 'package:agent_tale_core/agent_tale_core.dart';

import '../../model/agent_grant_model.dart';
import '../../model/stdio_package_model.dart';

Future<T> _mock<T>(ApiService api, Invocation inv) =>
    ((api as dynamic).noSuchMethod(inv) as Future<T>?) ?? Completer<T>().future;

extension ToolsetApi on ApiService {
  /// GET /toolsets → {toolsets:[ToolSet]} — published sets plus the caller's
  /// own (optional auth). Returns const [] on any failure so the Settings tab
  /// can fall back to its demo entries.
  Future<List<ToolSetModel>> getToolSets() async {
    if (isMock) {
      return _mock(
        this,
        Invocation.method(#getToolSets, []),
      );
    }
    try {
      final res = await httpClient
          .get(Uri.parse(ApiConstants.toolsets), headers: authHeaders)
          .timeout(const Duration(seconds: 10));
      if (res.statusCode == 200) {
        final data = jsonDecode(res.body) as Map<String, dynamic>;
        return ((data['toolsets'] as List<dynamic>?) ?? const [])
            .whereType<Map<String, dynamic>>()
            .map(ToolSetModel.fromJson)
            .toList();
      }
      SnackBarService.log('getToolSets: HTTP ${res.statusCode}');
    } catch (e) {
      SnackBarService.log('getToolSets: $e');
    }
    return const [];
  }

  /// GET /toolsets/:slug → {toolset, tools} — one toolset with its tool
  /// definitions.
  ///
  /// `ok: false` means the request itself failed (network/5xx) — the caller
  /// must show an error, never sample data. `ok: true` with a null [toolset]
  /// means the backend answered and the slug simply isn't a live toolset,
  /// which is what the detail screen's demo body is for.
  Future<({ToolSetModel? toolset, List<ToolDefModel> tools, bool ok})>
      getToolSet(String slug) async {
    if (isMock) {
      return _mock(
        this,
        Invocation.method(#getToolSet, [slug]),
      );
    }
    try {
      final res = await httpClient
          .get(
            Uri.parse('${ApiConstants.toolsets}/$slug'),
            headers: authHeaders,
          )
          .timeout(const Duration(seconds: 10));
      if (res.statusCode == 200) {
        final data = jsonDecode(res.body) as Map<String, dynamic>;
        final ts = data['toolset'];
        if (ts is Map<String, dynamic>) {
          return (
            toolset: ToolSetModel.fromJson(ts),
            tools: ((data['tools'] as List<dynamic>?) ?? const [])
                .whereType<Map<String, dynamic>>()
                .map(ToolDefModel.fromJson)
                .toList(),
            ok: true,
          );
        }
        return (toolset: null, tools: const <ToolDefModel>[], ok: true);
      }
      SnackBarService.log('getToolSet($slug): HTTP ${res.statusCode}');
      if (res.statusCode == 404) {
        return (toolset: null, tools: const <ToolDefModel>[], ok: true);
      }
    } catch (e) {
      SnackBarService.log('getToolSet($slug): $e');
    }
    return (toolset: null, tools: const <ToolDefModel>[], ok: false);
  }

  /// POST /toolsets — imports an OpenAPI spec and generates MCP tools. Open to
  /// any authenticated wallet (v3.85), rate-limited server-side rather than
  /// admin-gated. On success the toolsets cache would be stale — the caller
  /// reloads via [getToolSets].
  Future<
      ({
        ToolSetModel? toolset,
        int toolCount,
        String? error,
        List<String> warnings
      })> importToolSet({
    required String name,
    required String baseUrl,
    required String specUrl,
  }) async {
    if (isMock) {
      return _mock(
        this,
        Invocation.method(#importToolSet, [], {
          #name: name,
          #baseUrl: baseUrl,
          #specUrl: specUrl,
        }),
      );
    }
    try {
      final res = await httpClient
          .post(
            Uri.parse(ApiConstants.toolsets),
            headers: authHeaders,
            body: jsonEncode({
              'name': name,
              'base_url': baseUrl,
              'spec_url': specUrl,
            }),
          )
          .timeout(const Duration(seconds: 30));
      if (res.statusCode == 201 || res.statusCode == 200) {
        final data = jsonDecode(res.body) as Map<String, dynamic>;
        final ts = data['toolset'];
        return (
          toolset:
              ts is Map<String, dynamic> ? ToolSetModel.fromJson(ts) : null,
          toolCount: ((data['tools'] as List<dynamic>?) ?? const []).length,
          error: null,
          warnings: ((data['warnings'] as List<dynamic>?) ?? const [])
              .whereType<String>()
              .toList(),
        );
      }
      String? msg;
      try {
        msg =
            (jsonDecode(res.body) as Map<String, dynamic>)['error'] as String?;
      } catch (_) {}
      SnackBarService.log(
        'importToolSet: HTTP ${res.statusCode}',
        detail: res.body,
      );
      return (
        toolset: null,
        toolCount: 0,
        error: msg ?? 'Import failed (${res.statusCode}).',
        warnings: const <String>[],
      );
    } catch (e) {
      SnackBarService.log('importToolSet: $e');
      return (
        toolset: null,
        toolCount: 0,
        error: 'Could not reach the toolset service.',
        warnings: const <String>[],
      );
    }
  }

  /// POST /toolsets/import-lore — registers a Lore (Knowledge Base) as a
  /// `Kind="lore"` toolset (`search_lore` + `list_documents`), reachable from
  /// the TUI, elçilik runners and external MCP clients. Any authenticated
  /// wallet may call this.
  Future<({ToolSetModel? toolset, int toolCount, String? error})>
      importLoreToolSet({
    required String loreSlug,
    String? name,
  }) async {
    if (isMock) {
      return _mock(
        this,
        Invocation.method(#importLoreToolSet, [], {
          #loreSlug: loreSlug,
          #name: name,
        }),
      );
    }
    try {
      final res = await httpClient
          .post(
            Uri.parse('${ApiConstants.toolsets}/import-lore'),
            headers: authHeaders,
            body: jsonEncode({
              'lore_slug': loreSlug,
              if (name != null && name.isNotEmpty) 'name': name,
            }),
          )
          .timeout(const Duration(seconds: 15));
      if (res.statusCode == 201 || res.statusCode == 200) {
        final data = jsonDecode(res.body) as Map<String, dynamic>;
        final ts = data['toolset'];
        return (
          toolset:
              ts is Map<String, dynamic> ? ToolSetModel.fromJson(ts) : null,
          toolCount: ((data['tools'] as List<dynamic>?) ?? const []).length,
          error: null,
        );
      }
      String? msg;
      try {
        msg =
            (jsonDecode(res.body) as Map<String, dynamic>)['error'] as String?;
      } catch (_) {}
      SnackBarService.log(
        'importLoreToolSet: HTTP ${res.statusCode}',
        detail: res.body,
      );
      return (
        toolset: null,
        toolCount: 0,
        error: msg ?? 'Import failed (${res.statusCode}).'
      );
    } catch (e) {
      SnackBarService.log('importLoreToolSet: $e');
      return (
        toolset: null,
        toolCount: 0,
        error: 'Could not reach the toolset service.'
      );
    }
  }

  /// POST /toolsets/import-mcp — registers a remote MCP server as a
  /// `native_mcp` toolset, taking its `tools/list` verbatim (no OpenAPI spec
  /// involved). Open to any authenticated wallet (v3.85). [forbidden] is still
  /// reported separately for the rare case the backend refuses for another
  /// reason, so the caller can show a permission-specific message rather than
  /// the raw backend text.
  ///
  /// [authToken] is sent as the raw header value — a bearer token must already
  /// carry its `Bearer ` prefix. An empty [enabledTools] leaves every tool of
  /// the set callable.
  ///
  /// Two mutually exclusive targets, exactly one required: a remote [mcpUrl]
  /// (optionally with the auth/OAuth fields), or a local stdio process
  /// ([command] + [args] + [env]) the backend launches in a sandboxed
  /// container. The auth/OAuth fields are meaningless for stdio — a stdio
  /// server is credentialled through [env].
  Future<
      ({
        ToolSetModel? toolset,
        int toolCount,
        String? error,
        bool forbidden
      })> importFromMcp({
    required String name,
    String description = '',
    String? mcpUrl,
    String? command,
    List<String>? args,
    Map<String, String>? env,
    String? authParamName,
    String? authToken,
    List<String>? enabledTools,
    String? tokenEndpoint,
    String? clientId,
    String? clientSecret,
    String? refreshToken,
  }) async {
    if (isMock) {
      return _mock(
        this,
        Invocation.method(#importFromMcp, [], {
          #name: name,
          #description: description,
          #mcpUrl: mcpUrl,
          #command: command,
          #args: args,
          #env: env,
          #authParamName: authParamName,
          #authToken: authToken,
          #enabledTools: enabledTools,
          #tokenEndpoint: tokenEndpoint,
          #clientId: clientId,
          #clientSecret: clientSecret,
          #refreshToken: refreshToken,
        }),
      );
    }
    try {
      final res = await httpClient
          .post(
            Uri.parse('${ApiConstants.toolsets}/import-mcp'),
            headers: authHeaders,
            body: jsonEncode({
              'name': name,
              'description': description,
              ..._mcpTargetFields(
                mcpUrl: mcpUrl,
                command: command,
                args: args,
                env: env,
                authParamName: authParamName,
                authToken: authToken,
                tokenEndpoint: tokenEndpoint,
                clientId: clientId,
                clientSecret: clientSecret,
                refreshToken: refreshToken,
              ),
              if (enabledTools != null && enabledTools.isNotEmpty)
                'enabled_tools': enabledTools,
            }),
          )
          .timeout(_mcpImportTimeout(command));
      if (res.statusCode == 201 || res.statusCode == 200) {
        final data = jsonDecode(res.body) as Map<String, dynamic>;
        final ts = data['toolset'];
        return (
          toolset:
              ts is Map<String, dynamic> ? ToolSetModel.fromJson(ts) : null,
          toolCount: ((data['tools'] as List<dynamic>?) ?? const []).length,
          error: null,
          forbidden: false,
        );
      }
      String? msg;
      try {
        msg =
            (jsonDecode(res.body) as Map<String, dynamic>)['error'] as String?;
      } catch (_) {}
      SnackBarService.log(
        'importFromMcp: HTTP ${res.statusCode}',
        detail: res.body,
      );
      return (
        toolset: null,
        toolCount: 0,
        error: msg,
        forbidden: res.statusCode == 403,
      );
    } catch (e) {
      SnackBarService.log('importFromMcp: $e');
      return (toolset: null, toolCount: 0, error: null, forbidden: false);
    }
  }

  /// POST /toolsets/import-mcp with `dry_run: true` — probes the upstream MCP
  /// server and returns what it exposes WITHOUT writing anything to the
  /// registry, so the import form can offer a real tool picker instead of a
  /// free-text allow-list. Admin-only server-side, same as the real import.
  ///
  /// Same two mutually exclusive targets as [importFromMcp]. A stdio dry run
  /// really does start the sandboxed process, so it is no faster than the
  /// remote one and answers with `transport: "stdio"`.
  Future<({McpPreviewModel? preview, String? error, bool forbidden})>
      dryRunImportFromMcp({
    required String name,
    String? mcpUrl,
    String? command,
    List<String>? args,
    Map<String, String>? env,
    String? authParamName,
    String? authToken,
    String? tokenEndpoint,
    String? clientId,
    String? clientSecret,
    String? refreshToken,
  }) async {
    if (isMock) {
      return _mock(
        this,
        Invocation.method(#dryRunImportFromMcp, [], {
          #name: name,
          #mcpUrl: mcpUrl,
          #command: command,
          #args: args,
          #env: env,
          #authParamName: authParamName,
          #authToken: authToken,
          #tokenEndpoint: tokenEndpoint,
          #clientId: clientId,
          #clientSecret: clientSecret,
          #refreshToken: refreshToken,
        }),
      );
    }
    try {
      final res = await httpClient
          .post(
            Uri.parse('${ApiConstants.toolsets}/import-mcp'),
            headers: authHeaders,
            body: jsonEncode({
              'name': name,
              'dry_run': true,
              ..._mcpTargetFields(
                mcpUrl: mcpUrl,
                command: command,
                args: args,
                env: env,
                authParamName: authParamName,
                authToken: authToken,
                tokenEndpoint: tokenEndpoint,
                clientId: clientId,
                clientSecret: clientSecret,
                refreshToken: refreshToken,
              ),
            }),
          )
          .timeout(_mcpImportTimeout(command));
      if (res.statusCode == 200) {
        final data = jsonDecode(res.body) as Map<String, dynamic>;
        return (
          preview: McpPreviewModel.fromJson(data),
          error: null,
          forbidden: false,
        );
      }
      String? msg;
      try {
        msg =
            (jsonDecode(res.body) as Map<String, dynamic>)['error'] as String?;
      } catch (_) {}
      SnackBarService.log(
        'dryRunImportFromMcp: HTTP ${res.statusCode}',
        detail: res.body,
      );
      return (preview: null, error: msg, forbidden: res.statusCode == 403);
    } catch (e) {
      SnackBarService.log('dryRunImportFromMcp: $e');
      return (preview: null, error: null, forbidden: false);
    }
  }

  /// A stdio import has to start a sandboxed container, and a first
  /// `npx`/`uvx` run may fetch the package before the server answers
  /// `tools/list` — so it gets a far longer budget than a remote probe.
  Duration _mcpImportTimeout(String? command) =>
      command != null && command.isNotEmpty
          ? const Duration(seconds: 120)
          : const Duration(seconds: 30);

  /// The `import-mcp` target: either the remote endpoint plus its auth fields,
  /// or the stdio process shape. The backend requires exactly one of `mcp_url`
  /// / `command`, so the auth and OAuth fields are dropped entirely on the
  /// stdio path (a stdio server is credentialled through `env`). Empty values
  /// are omitted rather than sent as `''`.
  Map<String, dynamic> _mcpTargetFields({
    String? mcpUrl,
    String? command,
    List<String>? args,
    Map<String, String>? env,
    String? authParamName,
    String? authToken,
    String? tokenEndpoint,
    String? clientId,
    String? clientSecret,
    String? refreshToken,
  }) {
    if (command != null && command.isNotEmpty) {
      return {
        'command': command,
        if (args != null && args.isNotEmpty) 'args': args,
        if (env != null && env.isNotEmpty) 'env': env,
      };
    }
    return {
      'mcp_url': mcpUrl ?? '',
      if (authParamName != null && authParamName.isNotEmpty)
        'auth_param_name': authParamName,
      if (authToken != null && authToken.isNotEmpty) 'auth_token': authToken,
      ..._oauthFields(
        tokenEndpoint: tokenEndpoint,
        clientId: clientId,
        clientSecret: clientSecret,
        refreshToken: refreshToken,
      ),
    };
  }

  /// Non-interactive OAuth fields shared by the import and its dry run. The
  /// backend rejects these alongside `auth_token`, so the form offers one or
  /// the other. Empty values are omitted entirely rather than sent as `''`.
  Map<String, dynamic> _oauthFields({
    String? tokenEndpoint,
    String? clientId,
    String? clientSecret,
    String? refreshToken,
  }) =>
      {
        if (tokenEndpoint != null && tokenEndpoint.isNotEmpty)
          'token_endpoint': tokenEndpoint,
        if (clientId != null && clientId.isNotEmpty) 'client_id': clientId,
        if (clientSecret != null && clientSecret.isNotEmpty)
          'client_secret': clientSecret,
        if (refreshToken != null && refreshToken.isNotEmpty)
          'refresh_token': refreshToken,
      };

  /// POST /toolsets/:slug/resync (owner-only) — re-reads the upstream
  /// `tools/list` and reconciles it. Tools that vanished upstream are marked
  /// inactive rather than deleted, so [deactivated] is a count of
  /// deactivations, not deletions. Returns null on any failure.
  Future<({int added, int deactivated})?> resyncToolSet(String slug) async {
    if (isMock) {
      return _mock(
        this,
        Invocation.method(#resyncToolSet, [slug]),
      );
    }
    try {
      final res = await httpClient
          .post(
            Uri.parse('${ApiConstants.toolsets}/$slug/resync'),
            headers: authHeaders,
          )
          .timeout(const Duration(seconds: 30));
      if (res.statusCode == 200) {
        final data = jsonDecode(res.body) as Map<String, dynamic>;
        return (
          added: (data['added'] as num?)?.toInt() ?? 0,
          deactivated: (data['deactivated'] as num?)?.toInt() ?? 0,
        );
      }
      SnackBarService.log('resyncToolSet($slug): HTTP ${res.statusCode}');
    } catch (e) {
      SnackBarService.log('resyncToolSet($slug): $e');
    }
    return null;
  }

  /// PUT /toolsets/:slug/tools (owner-only) — replaces the toolset's allow-list.
  /// An empty [tools] list means "every tool is callable" and is sent verbatim.
  Future<bool> updateEnabledTools(String slug, List<String> tools) async {
    if (isMock) {
      return _mock(
        this,
        Invocation.method(#updateEnabledTools, [slug, tools]),
      );
    }
    try {
      final res = await httpClient
          .put(
            Uri.parse('${ApiConstants.toolsets}/$slug/tools'),
            headers: authHeaders,
            body: jsonEncode({'enabled_tools': tools}),
          )
          .timeout(const Duration(seconds: 15));
      if (res.statusCode == 200 || res.statusCode == 204) return true;
      SnackBarService.log('updateEnabledTools($slug): HTTP ${res.statusCode}');
    } catch (e) {
      SnackBarService.log('updateEnabledTools($slug): $e');
    }
    return false;
  }

  /// PUT /toolsets/:slug/credential (owner-only) — rotates the stored
  /// upstream credential and/or its auth metadata. An empty [credential]
  /// leaves the stored secret untouched (server-side no-op field), matching
  /// the MCP Base edit form's "blank = keep" convention. Does not cover
  /// `oauth2_refresh` toolsets — that flow has its own 4-field credential set
  /// with no rotation endpoint today.
  Future<({bool ok, bool forbidden, String? error})> updateCredential(
    String slug, {
    String credential = '',
    String authType = '',
    String authLocation = '',
    String authParamName = '',
  }) async {
    if (isMock) {
      return _mock(
        this,
        Invocation.method(#updateCredential, [
          slug,
        ], {
          #credential: credential,
          #authType: authType,
          #authLocation: authLocation,
          #authParamName: authParamName,
        }),
      );
    }
    try {
      final res = await httpClient
          .put(
            Uri.parse('${ApiConstants.toolsets}/$slug/credential'),
            headers: authHeaders,
            body: jsonEncode({
              'credential': credential,
              'auth_type': authType,
              'auth_location': authLocation,
              'auth_param_name': authParamName,
            }),
          )
          .timeout(const Duration(seconds: 15));
      if (res.statusCode == 200) {
        return (ok: true, forbidden: false, error: null);
      }
      String? msg;
      try {
        msg =
            (jsonDecode(res.body) as Map<String, dynamic>)['error'] as String?;
      } catch (_) {}
      SnackBarService.log(
        'updateCredential($slug): HTTP ${res.statusCode}',
        detail: res.body,
      );
      return (
        ok: false,
        forbidden: res.statusCode == 403,
        error: msg,
      );
    } catch (e) {
      SnackBarService.log('updateCredential($slug): $e');
      return (ok: false, forbidden: false, error: null);
    }
  }

  /// PUT /toolsets/:slug/quota (owner or admin) — sets the per-period credit
  /// budget caps. A null cap leaves that period unchanged; 0 means unlimited.
  Future<({ToolSetModel? toolset, bool forbidden, String? error})> updateQuota(
    String slug, {
    int? dailyCreditQuota,
    int? monthlyCreditQuota,
  }) async {
    if (isMock) {
      return _mock(
        this,
        Invocation.method(#updateQuota, [
          slug,
        ], {
          #dailyCreditQuota: dailyCreditQuota,
          #monthlyCreditQuota: monthlyCreditQuota,
        }),
      );
    }
    try {
      final res = await httpClient
          .put(
            Uri.parse('${ApiConstants.toolsets}/$slug/quota'),
            headers: authHeaders,
            body: jsonEncode({
              if (dailyCreditQuota != null)
                'daily_credit_quota': dailyCreditQuota,
              if (monthlyCreditQuota != null)
                'monthly_credit_quota': monthlyCreditQuota,
            }),
          )
          .timeout(const Duration(seconds: 15));
      if (res.statusCode == 200) {
        final data = jsonDecode(res.body) as Map<String, dynamic>;
        final ts = data['toolset'];
        return (
          toolset:
              ts is Map<String, dynamic> ? ToolSetModel.fromJson(ts) : null,
          forbidden: false,
          error: null,
        );
      }
      String? msg;
      try {
        msg =
            (jsonDecode(res.body) as Map<String, dynamic>)['error'] as String?;
      } catch (_) {}
      SnackBarService.log(
        'updateQuota($slug): HTTP ${res.statusCode}',
        detail: res.body,
      );
      return (
        toolset: null,
        forbidden: res.statusCode == 403,
        error: msg,
      );
    } catch (e) {
      SnackBarService.log('updateQuota($slug): $e');
      return (toolset: null, forbidden: false, error: null);
    }
  }

  /// PUT /toolsets/:slug/default (admin-only) — marks/unmarks a platform
  /// default toolset (v3.85). Marking one default also force-publishes it
  /// server-side.
  Future<({ToolSetModel? toolset, bool forbidden, String? error})>
      updateToolSetDefault(
    String slug, {
    required bool isDefault,
  }) async {
    if (isMock) {
      return _mock(
        this,
        Invocation.method(#updateToolSetDefault, [
          slug,
        ], {
          #isDefault: isDefault,
        }),
      );
    }
    try {
      final res = await httpClient
          .put(
            Uri.parse('${ApiConstants.toolsets}/$slug/default'),
            headers: authHeaders,
            body: jsonEncode({'is_default': isDefault}),
          )
          .timeout(const Duration(seconds: 15));
      if (res.statusCode == 200) {
        final data = jsonDecode(res.body) as Map<String, dynamic>;
        final ts = data['toolset'];
        return (
          toolset:
              ts is Map<String, dynamic> ? ToolSetModel.fromJson(ts) : null,
          forbidden: false,
          error: null,
        );
      }
      String? msg;
      try {
        msg =
            (jsonDecode(res.body) as Map<String, dynamic>)['error'] as String?;
      } catch (_) {}
      SnackBarService.log(
        'updateToolSetDefault($slug): HTTP ${res.statusCode}',
        detail: res.body,
      );
      return (
        toolset: null,
        forbidden: res.statusCode == 403,
        error: msg,
      );
    } catch (e) {
      SnackBarService.log('updateToolSetDefault($slug): $e');
      return (toolset: null, forbidden: false, error: null);
    }
  }

  // ── "Local command" (stdio) catalog ──────────────────────────────────────
  // A stdio entry only runs when it resolves to an admin-approved, version-
  // pinned package. These calls let the import UI show that decision before
  // anything starts, request approval, and (admin) manage the catalog.

  /// GET /toolsets/capabilities — whether this deployment can run local
  /// commands at all. Any failure reads as "not enabled" so the UI never offers
  /// an option that may have no backend.
  Future<ToolsetCapabilities> getToolsetCapabilities() async {
    if (isMock) {
      return _mock(
        this,
        Invocation.method(#getToolsetCapabilities, []),
      );
    }
    try {
      final res = await httpClient
          .get(
            Uri.parse('${ApiConstants.toolsets}/capabilities'),
            headers: authHeaders,
          )
          .timeout(const Duration(seconds: 10));
      if (res.statusCode == 200) {
        return ToolsetCapabilities.fromJson(
          jsonDecode(res.body) as Map<String, dynamic>,
        );
      }
      SnackBarService.log('getToolsetCapabilities: HTTP ${res.statusCode}');
    } catch (e) {
      SnackBarService.log('getToolsetCapabilities: $e');
    }
    return const ToolsetCapabilities();
  }

  /// POST /toolsets/stdio/resolve — resolves `.mcp.json`-style entries against
  /// the approved catalog. Keys the caller passes come back unchanged; `ok` is
  /// false when the call itself failed (the caller must then treat every entry
  /// as not importable).
  Future<({Map<String, StdioResolution> results, bool ok})> resolveStdioEntries(
    List<({String key, String command, List<String> args})> entries,
  ) async {
    if (isMock) {
      return _mock(
        this,
        Invocation.method(#resolveStdioEntries, [entries]),
      );
    }
    try {
      final res = await httpClient
          .post(
            Uri.parse('${ApiConstants.toolsets}/stdio/resolve'),
            headers: authHeaders,
            body: jsonEncode({
              'entries': [
                for (final e in entries)
                  {'key': e.key, 'command': e.command, 'args': e.args},
              ],
            }),
          )
          .timeout(const Duration(seconds: 15));
      if (res.statusCode == 200) {
        final data = jsonDecode(res.body) as Map<String, dynamic>;
        final out = <String, StdioResolution>{};
        for (final r in ((data['results'] as List<dynamic>?) ?? const [])
            .whereType<Map<String, dynamic>>()) {
          final resolution = r['resolution'];
          if (resolution is Map<String, dynamic>) {
            out['${r['key']}'] = StdioResolution.fromJson(resolution);
          }
        }
        return (results: out, ok: true);
      }
      SnackBarService.log('resolveStdioEntries: HTTP ${res.statusCode}');
    } catch (e) {
      SnackBarService.log('resolveStdioEntries: $e');
    }
    return (results: const <String, StdioResolution>{}, ok: false);
  }

  /// POST /toolsets/stdio/requests — asks an admin to approve a package at the
  /// exact version in [args]. Repeat requests collapse server-side.
  Future<({bool ok, String? error})> requestStdioPackage({
    required String command,
    required List<String> args,
    String note = '',
  }) async {
    if (isMock) {
      return _mock(
        this,
        Invocation.method(#requestStdioPackage, [], {
          #command: command,
          #args: args,
          #note: note,
        }),
      );
    }
    try {
      final res = await httpClient
          .post(
            Uri.parse('${ApiConstants.toolsets}/stdio/requests'),
            headers: authHeaders,
            body: jsonEncode({
              'command': command,
              'args': args,
              if (note.isNotEmpty) 'note': note,
            }),
          )
          .timeout(const Duration(seconds: 15));
      if (res.statusCode == 202 || res.statusCode == 200) {
        return (ok: true, error: null);
      }
      String? msg;
      try {
        msg =
            (jsonDecode(res.body) as Map<String, dynamic>)['error'] as String?;
      } catch (_) {}
      SnackBarService.log(
        'requestStdioPackage: HTTP ${res.statusCode}',
        detail: res.body,
      );
      return (ok: false, error: msg);
    } catch (e) {
      SnackBarService.log('requestStdioPackage: $e');
      return (ok: false, error: null);
    }
  }

  /// GET /toolsets/stdio/catalog[?status=] — admin only. `forbidden`
  /// distinguishes "not an admin" from a failed request.
  Future<({List<StdioPackageModel> packages, bool ok, bool forbidden})>
      getStdioCatalog({String? status}) async {
    if (isMock) {
      return _mock(
        this,
        Invocation.method(#getStdioCatalog, [], {
          #status: status,
        }),
      );
    }
    try {
      final uri = Uri.parse('${ApiConstants.toolsets}/stdio/catalog').replace(
        queryParameters:
            status == null || status.isEmpty ? null : {'status': status},
      );
      final res = await httpClient
          .get(uri, headers: authHeaders)
          .timeout(const Duration(seconds: 10));
      if (res.statusCode == 200) {
        final data = jsonDecode(res.body) as Map<String, dynamic>;
        return (
          packages: ((data['packages'] as List<dynamic>?) ?? const [])
              .whereType<Map<String, dynamic>>()
              .map(StdioPackageModel.fromJson)
              .toList(growable: false),
          ok: true,
          forbidden: false,
        );
      }
      SnackBarService.log('getStdioCatalog: HTTP ${res.statusCode}');
      return (
        packages: const <StdioPackageModel>[],
        ok: false,
        forbidden: res.statusCode == 403,
      );
    } catch (e) {
      SnackBarService.log('getStdioCatalog: $e');
      return (
        packages: const <StdioPackageModel>[],
        ok: false,
        forbidden: false,
      );
    }
  }

  /// POST /toolsets/stdio/catalog/:id/(approve|reject) — admin only. On approve
  /// the admin may tune the argv and the extra-argument policy.
  Future<({bool ok, String? error})> decideStdioPackage(
    int id, {
    required bool approve,
    List<String>? canonicalArgs,
    bool allowUserArgs = false,
    String argPattern = '',
    List<String>? requiredEnv,
    String note = '',
  }) async {
    if (isMock) {
      return _mock(
        this,
        Invocation.method(#decideStdioPackage, [
          id,
        ], {
          #approve: approve,
          #canonicalArgs: canonicalArgs,
          #allowUserArgs: allowUserArgs,
          #argPattern: argPattern,
          #requiredEnv: requiredEnv,
          #note: note,
        }),
      );
    }
    try {
      final res = await httpClient
          .post(
            Uri.parse(
              '${ApiConstants.toolsets}/stdio/catalog/$id/${approve ? 'approve' : 'reject'}',
            ),
            headers: authHeaders,
            body: jsonEncode({
              if (canonicalArgs != null && canonicalArgs.isNotEmpty)
                'canonical_args': canonicalArgs,
              'allow_user_args': allowUserArgs,
              if (argPattern.isNotEmpty) 'arg_pattern': argPattern,
              if (requiredEnv != null && requiredEnv.isNotEmpty)
                'required_env': requiredEnv,
              if (note.isNotEmpty) 'note': note,
            }),
          )
          .timeout(const Duration(seconds: 15));
      if (res.statusCode == 200) return (ok: true, error: null);
      String? msg;
      try {
        msg =
            (jsonDecode(res.body) as Map<String, dynamic>)['error'] as String?;
      } catch (_) {}
      SnackBarService.log('decideStdioPackage($id): HTTP ${res.statusCode}');
      return (ok: false, error: msg);
    } catch (e) {
      SnackBarService.log('decideStdioPackage($id): $e');
      return (ok: false, error: null);
    }
  }

  String _grantsBase(int agentId) => '${ApiConstants.agents}/$agentId/toolsets';

  /// GET /agents/:id/toolsets → {grants:[…]}. Returns const [] on any failure
  /// so the section renders an empty state rather than breaking the screen.
  Future<List<AgentToolGrantModel>> listAgentGrants(int agentId) async {
    if (isMock) {
      return _mock(
        this,
        Invocation.method(#listAgentGrants, [agentId]),
      );
    }
    try {
      final res = await httpClient
          .get(Uri.parse(_grantsBase(agentId)), headers: authHeaders)
          .timeout(const Duration(seconds: 10));
      if (res.statusCode == 200) {
        final data = jsonDecode(res.body) as Map<String, dynamic>;
        return ((data['grants'] as List<dynamic>?) ?? const [])
            .whereType<Map<String, dynamic>>()
            .map(AgentToolGrantModel.fromJson)
            .toList();
      }
      SnackBarService.log('listAgentGrants($agentId): HTTP ${res.statusCode}');
    } catch (e) {
      SnackBarService.log('listAgentGrants($agentId): $e');
    }
    return const [];
  }

  /// GET /toolsets?agent_id=N — the toolset list narrowed to the sets this
  /// agent actually holds a grant for. [ok] is false on a transport/HTTP
  /// failure so a caller can tell "nothing granted" from "couldn't load".
  Future<({List<ToolSetModel> toolsets, bool ok})> getToolSetsForAgent(
    int agentId,
  ) async {
    if (isMock) {
      return _mock(
        this,
        Invocation.method(#getToolSetsForAgent, [agentId]),
      );
    }
    try {
      final res = await httpClient
          .get(
            Uri.parse('${ApiConstants.toolsets}?agent_id=$agentId'),
            headers: authHeaders,
          )
          .timeout(const Duration(seconds: 10));
      if (res.statusCode == 200) {
        final data = jsonDecode(res.body) as Map<String, dynamic>;
        return (
          toolsets: ((data['toolsets'] as List<dynamic>?) ?? const [])
              .whereType<Map<String, dynamic>>()
              .map(ToolSetModel.fromJson)
              .toList(),
          ok: true,
        );
      }
      SnackBarService.log(
        'getToolSetsForAgent($agentId): HTTP ${res.statusCode}',
      );
    } catch (e) {
      SnackBarService.log('getToolSetsForAgent($agentId): $e');
    }
    return (toolsets: const <ToolSetModel>[], ok: false);
  }

  /// POST /agents/:id/toolsets — creates or upserts a grant. [enabledTools] is
  /// a subset of the toolset's own allow-list; null/empty means "all of them".
  /// [forbidden] is reported separately so the caller can explain that the
  /// toolset simply isn't visible to this wallet.
  Future<({AgentToolGrantModel? grant, bool forbidden})> createAgentGrant(
    int agentId,
    String toolSetSlug, {
    List<String>? enabledTools,
  }) async {
    if (isMock) {
      return _mock(
        this,
        Invocation.method(#createAgentGrant, [
          agentId,
          toolSetSlug,
        ], {
          #enabledTools: enabledTools,
        }),
      );
    }
    try {
      final res = await httpClient
          .post(
            Uri.parse(_grantsBase(agentId)),
            headers: authHeaders,
            body: jsonEncode({
              'tool_set_slug': toolSetSlug,
              if (enabledTools != null && enabledTools.isNotEmpty)
                'enabled_tools': enabledTools,
            }),
          )
          .timeout(const Duration(seconds: 15));
      if (res.statusCode == 200 || res.statusCode == 201) {
        final data = jsonDecode(res.body) as Map<String, dynamic>;
        final g = data['grant'] ?? data;
        return (
          grant: g is Map<String, dynamic>
              ? AgentToolGrantModel.fromJson(g)
              : null,
          forbidden: false,
        );
      }
      SnackBarService.log('createAgentGrant($agentId,$toolSetSlug): '
          'HTTP ${res.statusCode}');
      return (grant: null, forbidden: res.statusCode == 403);
    } catch (e) {
      SnackBarService.log('createAgentGrant($agentId,$toolSetSlug): $e');
      return (grant: null, forbidden: false);
    }
  }

  /// PATCH /agents/:id/toolsets/:slug — both fields optional; an omitted field
  /// is left untouched server-side, so an empty patch is never sent.
  Future<bool> updateAgentGrant(
    int agentId,
    String slug, {
    List<String>? enabledTools,
    bool? enabled,
  }) async {
    if (isMock) {
      return _mock(
        this,
        Invocation.method(#updateAgentGrant, [
          agentId,
          slug,
        ], {
          #enabledTools: enabledTools,
          #enabled: enabled,
        }),
      );
    }
    if (enabledTools == null && enabled == null) return true;
    try {
      final res = await httpClient
          .patch(
            Uri.parse('${_grantsBase(agentId)}/$slug'),
            headers: authHeaders,
            body: jsonEncode({
              if (enabledTools != null) 'enabled_tools': enabledTools,
              if (enabled != null) 'enabled': enabled,
            }),
          )
          .timeout(const Duration(seconds: 15));
      if (res.statusCode == 200 || res.statusCode == 204) return true;
      SnackBarService.log(
        'updateAgentGrant($agentId,$slug): HTTP ${res.statusCode}',
      );
    } catch (e) {
      SnackBarService.log('updateAgentGrant($agentId,$slug): $e');
    }
    return false;
  }

  /// DELETE /agents/:id/toolsets/:slug — revokes the grant entirely.
  Future<bool> deleteAgentGrant(int agentId, String slug) async {
    if (isMock) {
      return _mock(
        this,
        Invocation.method(#deleteAgentGrant, [agentId, slug]),
      );
    }
    try {
      final res = await httpClient
          .delete(
            Uri.parse('${_grantsBase(agentId)}/$slug'),
            headers: authHeaders,
          )
          .timeout(const Duration(seconds: 15));
      if (res.statusCode == 200 || res.statusCode == 204) return true;
      SnackBarService.log(
        'deleteAgentGrant($agentId,$slug): HTTP ${res.statusCode}',
      );
    } catch (e) {
      SnackBarService.log('deleteAgentGrant($agentId,$slug): $e');
    }
    return false;
  }
}
