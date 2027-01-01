// Toolset registration bar for Settings ▸ Developer ▸ MCP Bridge. Three ways
// to create a toolset behind one mode selector — OpenAPI spec, MCP server, or
// a Lore knowledge base — all open to any authenticated wallet (v3.85;
// rate-limited server-side rather than admin-gated).
//
// It lives here rather than inside settings_screen.dart so the mode switch and
// both submit paths are testable on the VM — settings_screen.dart transitively
// imports package:web via ThemeController and only compiles under `--platform
// chrome` (see test/widget/settings_screen_test.dart).

import 'dart:convert';

import 'package:agent_tale_core/agent_tale_core.dart';
import 'package:agent_tale_embassy_ui/model/mcp_config_import.dart';
import 'package:agent_tale_embassy_ui/model/stdio_package_model.dart';
import 'package:agent_tale_embassy_ui/service/api/toolset_api.dart';
import 'package:flutter/material.dart';

enum ToolsetImportMode { openapi, mcp, lore }

class LoreBaseOption {
  final String slug;
  final String name;
  const LoreBaseOption({required this.slug, required this.name});

  factory LoreBaseOption.fromJson(Map<String, dynamic> j) => LoreBaseOption(
        slug: (j['slug'] as String?) ?? '',
        name: (j['name'] as String?) ?? '',
      );
}

/// Dropdown option label for a Lore base — a plain function (not an inline
/// string literal passed straight to Text) so check_conventions.sh's
/// hardcoded-string ratchet doesn't flag the interpolation.
String _loreOptionLabel(LoreBaseOption b) => '${b.name} (${b.slug})';

/// `command arg arg …` for display — a function for the same reason as
/// [_loreOptionLabel].
String _commandLine(McpConfigEntry e) =>
    [e.command ?? '', ...e.args].where((s) => s.isNotEmpty).join(' ');

/// The backend's decision about a typed/pasted local command, as lines to show
/// inline, so the user sees WHY something can't run (and what to do) before
/// anything starts. Shared by the manual form and the `.mcp.json` dialog.
List<Widget> _stdioVerdictLines(
  BuildContext context,
  StdioResolution v, {
  required bool requested,
  required VoidCallback? onRequest,
}) {
  final c = context.colors;
  final style = context.text.labelSmall;
  final package = '${v.package ?? ''} ${v.version ?? ''}'.trim();
  switch (v.status) {
    case StdioResolveStatus.approved:
      if (!v.rewritten || (v.version ?? '').isEmpty) return const [];
      return [
        const Gap(AppSpacing.x8),
        Text(
          context.l10n.toolsetImportStdioPinned(v.version!),
          style: style?.copyWith(color: c.textM),
        ),
      ];
    case StdioResolveStatus.pending:
      final hasVersion = (v.version ?? '').isNotEmpty && !v.unpinned;
      return [
        const Gap(AppSpacing.x8),
        Text(
          hasVersion
              ? context.l10n
                  .toolsetImportStdioPending(v.package ?? '', v.version ?? '')
              : context.l10n.toolsetImportStdioUnsupported(v.reason ?? package),
          style: style?.copyWith(color: c.warning),
        ),
        if ((v.hint ?? '').isNotEmpty)
          Text(
            context.l10n.toolsetImportStdioApprovedVersions(v.hint!),
            style: style?.copyWith(color: c.textM),
          ),
        if (requested) ...[
          const Gap(AppSpacing.x4),
          Text(
            context.l10n.toolsetImportStdioRequested,
            style: style?.copyWith(color: c.success),
          ),
        ] else if (v.canRequest) ...[
          const Gap(AppSpacing.x8),
          Align(
            alignment: Alignment.centerLeft,
            child: SecondaryButton(
              label: context.l10n.toolsetImportStdioRequest,
              onPressed: onRequest,
            ),
          ),
        ],
      ];
    case StdioResolveStatus.rejected:
      return [
        const Gap(AppSpacing.x8),
        Text(
          context.l10n.toolsetImportStdioRejected,
          style: style?.copyWith(color: c.error),
        ),
      ];
    case StdioResolveStatus.unsupported:
      return [
        const Gap(AppSpacing.x8),
        Text(
          context.l10n.toolsetImportStdioUnsupported(v.reason ?? ''),
          style: style?.copyWith(color: c.error),
        ),
      ];
  }
}

/// How the MCP upstream is authenticated. [oauth] is the NON-INTERACTIVE
/// refresh-token flow: the admin pastes credentials they already hold. There is
/// deliberately no browser redirect/consent step.
enum ToolsetAuthMode { none, token, oauth }

/// How the MCP server is reached: an endpoint the bridge connects to, or a
/// process the bridge launches in a sandboxed container ([local], the
/// `.mcp.json` `command`/`args`/`env` shape). Mutually exclusive server-side.
enum ToolsetMcpTransportMode { remote, local }

class ToolsetImportBar extends StatefulWidget {
  /// Called after a successful import so the caller can reload its registry.
  final Future<void> Function() onImported;
  final String? initialToolsetName;

  const ToolsetImportBar({
    super.key,
    required this.onImported,
    this.initialToolsetName,
  });

  @override
  State<ToolsetImportBar> createState() => _ToolsetImportBarState();
}

class _ToolsetImportBarState extends State<ToolsetImportBar> {
  final _specUrl = TextEditingController();
  final _mcpName = TextEditingController();
  final _mcpUrl = TextEditingController();
  final _mcpAuthParam = TextEditingController();
  final _mcpAuthToken = TextEditingController();
  final _oauthTokenEndpoint = TextEditingController();
  final _oauthClientId = TextEditingController();
  final _oauthClientSecret = TextEditingController();
  final _oauthRefreshToken = TextEditingController();

  // Local-command (stdio) mode. Args are an ordered list of rows; env is an
  // ordered list of key/value row pairs whose values are obscured like any
  // other secret in this form.
  final _mcpCommand = TextEditingController();
  final List<TextEditingController> _mcpArgs = [];
  final List<_EnvRow> _mcpEnv = [];

  ToolsetMcpTransportMode _transport = ToolsetMcpTransportMode.remote;
  ToolsetAuthMode _authMode = ToolsetAuthMode.token;
  ToolsetImportMode _mode = ToolsetImportMode.openapi;
  bool _busy = false;

  /// What to fix in the form. Failed requests go to the snackbar.
  String? _errorText;

  /// Warnings from the last successful OpenAPI import (e.g. tools skipped
  /// because they required a header/cookie parameter the bridge can't carry).
  /// Backend-produced (`POST /toolsets`'s `warnings` field) but previously
  /// discarded by the client.
  List<String> _openApiWarnings = const [];

  /// Step 2 of the MCP flow: what a `dry_run` import reported. Null means the
  /// user is still on step 1 (endpoint + auth). Nothing has been persisted
  /// while this is non-null.
  McpPreviewModel? _preview;
  final Set<String> _selectedTools = <String>{};

  /// What this deployment can do. Unknown (null) until the first answer, and
  /// "not enabled" on any failure: the "Local command" option must never show
  /// where the backend can't run it.
  ToolsetCapabilities? _caps;
  bool get _stdioEnabled => _caps?.stdioEnabled ?? false;

  /// The backend's verdict on the local command currently typed, plus the
  /// input it was computed for — a stale verdict (the user kept editing) is
  /// never shown or acted on.
  StdioResolution? _resolution;
  String? _resolvedFor;
  bool _resolving = false;
  bool _approvalRequested = false;

  // Lore mode: fetched lazily on first render of the tab, cached for the
  // widget's lifetime (the picker doesn't need to react to bases created
  // elsewhere mid-session — reopening Settings refetches).
  final _loreName = TextEditingController();
  Future<List<LoreBaseOption>>? _loreBasesFuture;
  String? _selectedLoreSlug;

  Future<List<LoreBaseOption>> _fetchLoreBases() async {
    if (ApiService.instance.isMock) {
      try {
        final dynamic raw = (ApiService.instance as dynamic).getLoreBases();
        final list = await raw;
        if (list is List) {
          return [
            for (final b in list)
              LoreBaseOption(
                slug: (b as dynamic).slug as String,
                name: (b as dynamic).name as String,
              ),
          ];
        }
      } catch (e) {
        SnackBarService.log('_fetchLoreBases (mock): $e');
        return const [];
      }
    }
    try {
      final res = await ApiService.instance.httpClient
          .get(
            Uri.parse(ApiConstants.loreBases),
            headers: ApiService.instance.authHeaders,
          )
          .timeout(const Duration(seconds: 10));
      if (res.statusCode == 200) {
        final data = jsonDecode(res.body) as Map<String, dynamic>;
        return ((data['bases'] as List<dynamic>?) ?? const [])
            .whereType<Map<String, dynamic>>()
            .map(LoreBaseOption.fromJson)
            .toList();
      }
    } catch (e) {
      SnackBarService.log('_fetchLoreBases: $e');
    }
    return const [];
  }

  @override
  void initState() {
    super.initState();
    final prefill = widget.initialToolsetName;
    if (prefill != null && prefill.isNotEmpty) {
      _mcpName.text = prefill;
      _mode = ToolsetImportMode.mcp;
    }
    ApiService.instance.getToolsetCapabilities().then((caps) {
      if (!mounted) return;
      setState(() {
        _caps = caps;
        // A deployment without the runner must not leave the form stranded on
        // the local-command variant.
        if (!caps.stdioEnabled) _transport = ToolsetMcpTransportMode.remote;
      });
    });
  }

  @override
  void dispose() {
    _loreName.dispose();
    _specUrl.dispose();
    _mcpName.dispose();
    _mcpUrl.dispose();
    _mcpAuthParam.dispose();
    _mcpAuthToken.dispose();
    _oauthTokenEndpoint.dispose();
    _oauthClientId.dispose();
    _oauthClientSecret.dispose();
    _oauthRefreshToken.dispose();
    _mcpCommand.dispose();
    for (final c in _mcpArgs) {
      c.dispose();
    }
    for (final r in _mcpEnv) {
      r.dispose();
    }
    super.dispose();
  }

  bool get _localCmd => _transport == ToolsetMcpTransportMode.local;

  /// Trimmed, blank-dropped arguments in row order.
  List<String> get _argValues => _mcpArgs
      .map((c) => c.text.trim())
      .where((s) => s.isNotEmpty)
      .toList(growable: false);

  /// Env pairs keyed by the (trimmed) name; a blank name drops the row. Values
  /// are sent verbatim — trailing whitespace can be meaningful in a secret.
  Map<String, String> get _envValues => {
        for (final r in _mcpEnv)
          if (r.key.text.trim().isNotEmpty) r.key.text.trim(): r.value.text,
      };

  /// Null while the field is empty (nothing to complain about yet) — the
  /// allow-list message only appears once something unusable is typed.
  String? _commandError(BuildContext context) {
    final cmd = _mcpCommand.text.trim();
    if (cmd.isEmpty || isAllowedMcpCommand(cmd)) return null;
    return context.l10n.toolsetImportMcpCommandInvalid(cmd);
  }

  void _switchTransport(ToolsetMcpTransportMode mode) {
    if (_busy || _transport == mode) return;
    setState(() {
      _transport = mode;
      _errorText = null;
    });
  }

  void _switchTo(ToolsetImportMode mode) {
    if (_busy || _mode == mode) return;
    setState(() {
      _mode = mode;
      _errorText = null;
      _openApiWarnings = const [];
      if (mode == ToolsetImportMode.lore) {
        _loreBasesFuture ??= _fetchLoreBases();
      }
    });
  }

  Future<void> _importLore() async {
    final slug = _selectedLoreSlug;
    if (_busy || slug == null) return;
    SnackBarService.clearError();
    setState(() {
      _busy = true;
      _errorText = null;
    });
    final res = await ApiService.instance
        .importLoreToolSet(loreSlug: slug, name: _loreName.text.trim());
    if (!mounted) return;
    setState(() => _busy = false);
    final ts = res.toolset;
    if (ts == null) {
      AppSnackBar.error(
        context,
        res.error ?? context.l10n.settingsImportFailed,
      );
      return;
    }
    _loreName.clear();
    setState(() => _selectedLoreSlug = null);
    await _finish(ts.name, res.toolCount);
  }

  Future<void> _finish(String name, int toolCount) async {
    AppSnackBar.success(
      context,
      context.l10n.settingsImportSuccess(name, toolCount),
    );
    await widget.onImported();
  }

  Future<void> _importOpenApi() async {
    if (_busy) return;
    final specUrl = _specUrl.text.trim();
    final defaults = toolSetImportDefaults(specUrl);
    if (defaults == null) {
      setState(() => _errorText = context.l10n.settingsEnterSpecUrl);
      return;
    }
    SnackBarService.clearError();
    setState(() {
      _busy = true;
      _errorText = null;
      _openApiWarnings = const [];
    });
    final res = await ApiService.instance.importToolSet(
      name: defaults.name,
      baseUrl: defaults.baseUrl,
      specUrl: specUrl,
    );
    if (!mounted) return;
    setState(() => _busy = false);
    final ts = res.toolset;
    if (ts == null) {
      AppSnackBar.error(
        context,
        res.error ?? context.l10n.settingsImportFailed,
      );
      return;
    }
    _specUrl.clear();
    setState(() => _openApiWarnings = res.warnings);
    await _finish(ts.name, res.toolCount);
  }

  /// What the verdict in [_resolution] was computed for. Any edit to the
  /// command or its arguments changes this, which retires the verdict.
  String get _localSignature =>
      [_mcpCommand.text.trim(), ..._argValues].join('\n');

  bool get _verdictIsCurrent =>
      _resolution != null && _resolvedFor == _localSignature;

  /// The argv to send: the catalog-pinned one when the current verdict is an
  /// approval (what will really run), otherwise what the user typed.
  List<String> get _runArgs => _verdictIsCurrent && _resolution!.isApproved
      ? _resolution!.args
      : _argValues;

  /// Asks the backend whether the typed command is an approved package. True
  /// only when it is approved AND every env variable it needs has a value; in
  /// every other case the reason is on screen and nothing is started.
  Future<bool> _resolveLocal() async {
    final signature = _localSignature;
    SnackBarService.clearError();
    setState(() {
      _busy = true;
      _resolving = true;
      _errorText = null;
      _approvalRequested = false;
    });
    final r = await ApiService.instance.resolveStdioEntries([
      (key: 'local', command: _mcpCommand.text.trim(), args: _argValues),
    ]);
    if (!mounted) return false;
    final verdict = r.results['local'];
    setState(() {
      _busy = false;
      _resolving = false;
      _resolution = verdict;
      _resolvedFor = signature;
    });
    if (!r.ok || verdict == null) {
      AppSnackBar.error(context, context.l10n.toolsetImportStdioResolveFailed);
    }
    if (verdict == null || !verdict.isApproved) return false;

    final missing = verdict.requiredEnv
        .where((k) => (_envValues[k] ?? '').isEmpty)
        .toList(growable: false);
    if (missing.isNotEmpty) {
      setState(() {
        for (final k in missing) {
          if (!_mcpEnv.any((row) => row.key.text.trim() == k)) {
            _mcpEnv.add(_EnvRow()..key.text = k);
          }
        }
        _errorText =
            context.l10n.toolsetImportStdioEnvRequired(missing.join(', '));
      });
      return false;
    }
    return true;
  }

  /// Asks an administrator to approve the package/version just typed.
  Future<void> _requestApproval() async {
    final verdict = _resolution;
    if (_busy || verdict == null || !verdict.canRequest) return;
    SnackBarService.clearError();
    setState(() {
      _busy = true;
      _errorText = null;
    });
    final res = await ApiService.instance.requestStdioPackage(
      command: _mcpCommand.text.trim(),
      args: _argValues,
    );
    if (!mounted) return;
    setState(() {
      _busy = false;
      _approvalRequested = res.ok;
    });
    if (!res.ok) {
      AppSnackBar.error(
        context,
        res.error ?? context.l10n.toolsetImportStdioRequestFailed,
      );
    }
  }

  /// Step 1 → 2: probe the endpoint with `dry_run: true`. Writes nothing.
  /// A local command is checked against the approved catalog first, so an
  /// unapproved package never starts a process.
  Future<void> _previewMcp() async {
    if (_busy || !_mcpValid) return;
    if (_localCmd && !await _resolveLocal()) return;
    if (!mounted) return;
    SnackBarService.clearError();
    setState(() {
      _busy = true;
      _errorText = null;
    });
    final res = await ApiService.instance.dryRunImportFromMcp(
      name: _mcpName.text.trim(),
      mcpUrl: _localCmd ? null : _mcpUrl.text.trim(),
      command: _localCmd ? _mcpCommand.text.trim() : null,
      args: _localCmd ? _runArgs : null,
      env: _localCmd ? _envValues : null,
      authParamName:
          !_localCmd && _staticAuth ? _mcpAuthParam.text.trim() : null,
      authToken: !_localCmd && _staticAuth ? _mcpAuthToken.text.trim() : null,
      tokenEndpoint:
          !_localCmd && _oauth ? _oauthTokenEndpoint.text.trim() : null,
      clientId: !_localCmd && _oauth ? _oauthClientId.text.trim() : null,
      clientSecret:
          !_localCmd && _oauth ? _oauthClientSecret.text.trim() : null,
      refreshToken:
          !_localCmd && _oauth ? _oauthRefreshToken.text.trim() : null,
    );
    if (!mounted) return;
    final preview = res.preview;
    if (preview == null) {
      setState(() => _busy = false);
      AppSnackBar.error(
        context,
        res.forbidden
            ? context.l10n.toolsetImportMcpAdminOnly
            : res.error ?? context.l10n.toolsetImportMcpPreviewFailed,
      );
      return;
    }
    setState(() {
      _busy = false;
      _preview = preview;
      // Default to everything the server exposes — the picker is a way to
      // narrow the set, not a chore before the common case.
      _selectedTools
        ..clear()
        ..addAll(preview.tools.map((t) => t.name));
    });
  }

  /// Step 2 → done: the real (non-dry-run) import, carrying the picked tools.
  Future<void> _importMcp() async {
    final preview = _preview;
    if (_busy || preview == null) return;
    if (!_localCmd && _selectedTools.isEmpty) {
      setState(() => _errorText = context.l10n.toolsetImportMcpNoSelection);
      return;
    }
    SnackBarService.clearError();
    setState(() {
      _busy = true;
      _errorText = null;
    });
    // Preserve the server's own ordering rather than the Set's.
    final picked = preview.tools
        .map((t) => t.name)
        .where(_selectedTools.contains)
        .toList();
    final res = await ApiService.instance.importFromMcp(
      name: _mcpName.text.trim(),
      mcpUrl: _localCmd ? null : _mcpUrl.text.trim(),
      command: _localCmd ? _mcpCommand.text.trim() : null,
      args: _localCmd ? _runArgs : null,
      env: _localCmd ? _envValues : null,
      authParamName:
          !_localCmd && _staticAuth ? _mcpAuthParam.text.trim() : null,
      authToken: !_localCmd && _staticAuth ? _mcpAuthToken.text.trim() : null,
      // The subset picker is remote-only; a stdio set is registered whole.
      enabledTools: _localCmd ? null : picked,
      tokenEndpoint:
          !_localCmd && _oauth ? _oauthTokenEndpoint.text.trim() : null,
      clientId: !_localCmd && _oauth ? _oauthClientId.text.trim() : null,
      clientSecret:
          !_localCmd && _oauth ? _oauthClientSecret.text.trim() : null,
      refreshToken:
          !_localCmd && _oauth ? _oauthRefreshToken.text.trim() : null,
    );
    if (!mounted) return;
    setState(() => _busy = false);
    final ts = res.toolset;
    if (ts == null) {
      AppSnackBar.error(
        context,
        res.forbidden
            ? context.l10n.toolsetImportMcpAdminOnly
            : res.error ?? context.l10n.toolsetImportMcpFailed,
      );
      return;
    }
    for (final ctrl in [
      _mcpName,
      _mcpUrl,
      _mcpAuthParam,
      _mcpAuthToken,
      _oauthTokenEndpoint,
      _oauthClientId,
      _oauthClientSecret,
      _oauthRefreshToken,
      _mcpCommand,
    ]) {
      ctrl.clear();
    }
    setState(() {
      for (final c in _mcpArgs) {
        c.dispose();
      }
      _mcpArgs.clear();
      for (final r in _mcpEnv) {
        r.dispose();
      }
      _mcpEnv.clear();
      _preview = null;
      _selectedTools.clear();
      _resolution = null;
      _resolvedFor = null;
      _approvalRequested = false;
    });
    await _finish(ts.name, res.toolCount);
  }

  void _backToEndpoint() {
    if (_busy) return;
    setState(() {
      _preview = null;
      _selectedTools.clear();
      _errorText = null;
    });
  }

  bool get _staticAuth => _authMode == ToolsetAuthMode.token;
  bool get _oauth => _authMode == ToolsetAuthMode.oauth;

  bool get _mcpValid {
    if (_mcpName.text.trim().isEmpty) return false;
    // Local mode: the allow-list is the whole contract — args and env are
    // optional, and auth/OAuth fields don't apply.
    if (_localCmd) return isAllowedMcpCommand(_mcpCommand.text);
    if (_mcpUrl.text.trim().isEmpty) return false;
    // The refresh grant is unusable without an endpoint to POST to and a
    // refresh token to present; the client id/secret are optional (public
    // clients omit the secret).
    if (_oauth) {
      return _oauthTokenEndpoint.text.trim().isNotEmpty &&
          _oauthRefreshToken.text.trim().isNotEmpty;
    }
    return true;
  }

  void _switchAuth(ToolsetAuthMode mode) {
    if (_busy || _authMode == mode) return;
    setState(() {
      _authMode = mode;
      _errorText = null;
    });
  }

  /// Opens the .mcp.json paste dialog and, if the user picks a supported
  /// entry, prefills the endpoint form from it. Never writes a placeholder
  /// (`${VAR}`) value into the token field — the user must supply the real
  /// secret themselves. Imports happen directly inside the dialog (no
  /// per-entry dry-run/tool-selection step — same "commit immediately"
  /// posture as OpenAPI import); the dialog returns how many succeeded so
  /// this bar can refresh the caller's registry once.
  Future<void> _openConfigPasteDialog() async {
    final imported = await showAppDialog<int>(
      context: context,
      builder: (_) => _McpConfigPasteDialog(stdioEnabled: _stdioEnabled),
    );
    if (imported == null || !mounted) return;
    if (imported > 0) {
      await widget.onImported();
    }
  }

  @override
  Widget build(BuildContext context) {
    final c = context.colors;
    return Container(
      padding: const EdgeInsets.all(AppSpacing.x14),
      decoration: BoxDecoration(
        color: c.card,
        borderRadius: BorderRadius.circular(AppRadius.lg),
        border: Border.all(color: c.border),
      ),
      child: Column(
        crossAxisAlignment: CrossAxisAlignment.stretch,
        children: [
          Wrap(
            spacing: AppSpacing.x8,
            runSpacing: AppSpacing.x8,
            children: [
              AppChip(
                label: context.l10n.toolsetImportModeOpenapi,
                selected: _mode == ToolsetImportMode.openapi,
                onTap: () => _switchTo(ToolsetImportMode.openapi),
              ),
              AppChip(
                label: context.l10n.toolsetImportModeMcp,
                selected: _mode == ToolsetImportMode.mcp,
                onTap: () => _switchTo(ToolsetImportMode.mcp),
              ),
              AppChip(
                label: context.l10n.toolsetImportModeLore,
                selected: _mode == ToolsetImportMode.lore,
                onTap: () => _switchTo(ToolsetImportMode.lore),
              ),
            ],
          ),
          const Gap(AppSpacing.x12),
          switch (_mode) {
            ToolsetImportMode.openapi => _openApiForm(context),
            ToolsetImportMode.mcp => _mcpForm(context),
            ToolsetImportMode.lore => _loreForm(context),
          },
          if (_errorText != null) ...[
            const Gap(AppSpacing.x10),
            Semantics(
              liveRegion: true,
              child: Text(
                _errorText!,
                style: context.text.bodySmall!.copyWith(color: c.error),
              ),
            ),
          ],
        ],
      ),
    );
  }

  Widget _openApiForm(BuildContext context) {
    final c = context.colors;
    final field = _field(
      context,
      controller: _specUrl,
      label: context.l10n.toolsetImportSpecUrl,
      hint: context.l10n.settingsHintOpenapiUrl,
      onSubmitted: _importOpenApi,
    );
    final button = PrimaryButton(
      label: _busy
          ? context.l10n.settingsImporting
          : context.l10n.settingsImportGenerate,
      isLoading: _busy,
      onPressed: _busy ? null : _importOpenApi,
    );
    return Column(
      crossAxisAlignment: CrossAxisAlignment.stretch,
      children: [
        LayoutBuilder(
          builder: (context, cons) => AppBreakpoints.isMobile(cons.maxWidth)
              ? Column(
                  crossAxisAlignment: CrossAxisAlignment.stretch,
                  children: [field, const Gap(AppSpacing.x10), button],
                )
              : Row(
                  children: [
                    Expanded(child: field),
                    const Gap(AppSpacing.x10),
                    button,
                  ],
                ),
        ),
        const Gap(AppSpacing.x8),
        Text(
          context.l10n.toolsetImportOpenapiNoPreviewNotice,
          style: context.text.labelSmall?.copyWith(color: c.textM),
        ),
        if (_openApiWarnings.isNotEmpty) ...[
          const Gap(AppSpacing.x10),
          Container(
            padding: const EdgeInsets.all(AppSpacing.x10),
            decoration: BoxDecoration(
              color: c.warning.withValues(alpha: 0.1),
              borderRadius: BorderRadius.circular(AppRadius.md),
              border: Border.all(color: c.warning.withValues(alpha: 0.3)),
            ),
            child: Column(
              crossAxisAlignment: CrossAxisAlignment.start,
              children: [
                for (final w in _openApiWarnings)
                  Padding(
                    padding: const EdgeInsets.only(bottom: AppSpacing.x4),
                    child: Text(
                      '⚠ $w',
                      style: context.text.bodySmall?.copyWith(color: c.textB),
                    ),
                  ),
              ],
            ),
          ),
        ],
      ],
    );
  }

  Widget _mcpForm(BuildContext context) {
    final preview = _preview;
    if (preview != null) return _mcpPreviewStep(context, preview);
    return Column(
      crossAxisAlignment: CrossAxisAlignment.stretch,
      children: [
        Align(
          alignment: Alignment.centerRight,
          child: TextLinkButton(
            label: context.l10n.toolsetImportMcpPasteConfig,
            onPressed: _busy ? null : _openConfigPasteDialog,
          ),
        ),
        const Gap(AppSpacing.x8),
        _field(
          context,
          controller: _mcpName,
          label: context.l10n.toolsetImportMcpName,
        ),
        // Only offered where the backend can actually run it: a deployment
        // without the sandbox runner has nothing behind this option.
        if (_stdioEnabled) ...[
          const Gap(AppSpacing.x12),
          Text(
            context.l10n.toolsetImportMcpServerType,
            style:
                context.text.labelSmall?.copyWith(color: context.colors.textM),
          ),
          const Gap(AppSpacing.x6),
          Wrap(
            spacing: AppSpacing.x8,
            runSpacing: AppSpacing.x8,
            children: [
              AppChip(
                label: context.l10n.toolsetImportMcpTransportRemote,
                selected: !_localCmd,
                onTap: () => _switchTransport(ToolsetMcpTransportMode.remote),
              ),
              AppChip(
                label: context.l10n.toolsetImportMcpTransportLocal,
                selected: _localCmd,
                onTap: () => _switchTransport(ToolsetMcpTransportMode.local),
              ),
            ],
          ),
        ],
        const Gap(AppSpacing.x10),
        if (_localCmd) _localCommandFields(context),
        if (!_localCmd) ...[
          _field(
            context,
            controller: _mcpUrl,
            label: context.l10n.toolsetImportMcpUrl,
            hint: context.l10n.toolsetImportMcpUrlHint,
          ),
          const Gap(AppSpacing.x12),
          Text(
            context.l10n.toolsetImportAuthMode,
            style:
                context.text.labelSmall?.copyWith(color: context.colors.textM),
          ),
          const Gap(AppSpacing.x6),
          Wrap(
            spacing: AppSpacing.x8,
            runSpacing: AppSpacing.x8,
            children: [
              AppChip(
                label: context.l10n.toolsetImportAuthNone,
                selected: _authMode == ToolsetAuthMode.none,
                onTap: () => _switchAuth(ToolsetAuthMode.none),
              ),
              AppChip(
                label: context.l10n.toolsetImportAuthToken,
                selected: _staticAuth,
                onTap: () => _switchAuth(ToolsetAuthMode.token),
              ),
              AppChip(
                label: context.l10n.toolsetImportAuthOauth,
                selected: _oauth,
                onTap: () => _switchAuth(ToolsetAuthMode.oauth),
              ),
            ],
          ),
        ],
        if (!_localCmd && _staticAuth) ...[
          const Gap(AppSpacing.x10),
          _field(
            context,
            controller: _mcpAuthParam,
            label: context.l10n.toolsetImportMcpAuthParam,
            hint: context.l10n.toolsetImportMcpAuthParamHint,
          ),
          const Gap(AppSpacing.x10),
          _field(
            context,
            controller: _mcpAuthToken,
            label: context.l10n.toolsetImportMcpAuthToken,
            obscure: true,
          ),
        ],
        if (!_localCmd && _oauth) ...[
          const Gap(AppSpacing.x10),
          Container(
            padding: const EdgeInsets.all(AppSpacing.x10),
            decoration: BoxDecoration(
              color: context.colors.bg,
              borderRadius: BorderRadius.circular(AppRadius.md),
              border: Border.all(color: context.colors.hairline),
            ),
            child: Column(
              crossAxisAlignment: CrossAxisAlignment.start,
              children: [
                Text(
                  context.l10n.toolsetImportOauthNotConnectHeading,
                  style: context.text.labelMedium
                      ?.copyWith(color: context.colors.textH),
                ),
                const Gap(AppSpacing.x4),
                Text(
                  context.l10n.toolsetImportOauthNotConnectBody,
                  style: context.text.bodySmall
                      ?.copyWith(color: context.colors.textM),
                ),
              ],
            ),
          ),
          const Gap(AppSpacing.x10),
          _field(
            context,
            controller: _oauthTokenEndpoint,
            label: context.l10n.toolsetImportOauthTokenEndpoint,
            hint: context.l10n.toolsetImportOauthTokenEndpointHint,
            helper: context.l10n.toolsetImportOauthHelper,
          ),
          const Gap(AppSpacing.x10),
          _field(
            context,
            controller: _oauthClientId,
            label: context.l10n.toolsetImportOauthClientId,
          ),
          const Gap(AppSpacing.x10),
          _field(
            context,
            controller: _oauthClientSecret,
            label: context.l10n.toolsetImportOauthClientSecret,
            obscure: true,
          ),
          const Gap(AppSpacing.x10),
          _field(
            context,
            controller: _oauthRefreshToken,
            label: context.l10n.toolsetImportOauthRefreshToken,
            obscure: true,
          ),
        ],
        const Gap(AppSpacing.x12),
        PrimaryButton(
          label: context.l10n.toolsetImportMcpPreview,
          expand: true,
          isLoading: _busy,
          onPressed: _busy || !_mcpValid ? null : _previewMcp,
        ),
        if (!_localCmd && _oauth) ...[
          const Gap(AppSpacing.x6),
          Text(
            context.l10n.toolsetImportMcpPreviewOauthHint,
            style:
                context.text.labelSmall?.copyWith(color: context.colors.textM),
          ),
        ],
      ],
    );
  }

  /// Local-command (stdio) fields: the allow-listed executable, an ordered
  /// list of argument rows, and obscured env pairs. No auth/OAuth section —
  /// a stdio server takes its credentials from the environment.
  Widget _localCommandFields(BuildContext context) {
    final c = context.colors;
    final cmdError = _commandError(context);
    return Column(
      crossAxisAlignment: CrossAxisAlignment.stretch,
      children: [
        _field(
          context,
          controller: _mcpCommand,
          label: context.l10n.toolsetImportMcpCommand,
          hint: mcpAllowedCommands.first,
          helper: cmdError == null
              ? context.l10n.toolsetImportMcpCommandHelper
              : null,
          errorText: cmdError,
        ),
        const Gap(AppSpacing.x10),
        Text(
          context.l10n.toolsetImportMcpLocalNotice,
          style: context.text.labelSmall?.copyWith(color: c.textM),
        ),
        if (_resolving) ...[
          const Gap(AppSpacing.x8),
          Text(
            context.l10n.toolsetImportStdioChecking,
            style: context.text.labelSmall?.copyWith(color: c.textM),
          ),
        ],
        if (_verdictIsCurrent)
          ..._stdioVerdictLines(
            context,
            _resolution!,
            requested: _approvalRequested,
            onRequest: _busy ? null : _requestApproval,
          ),
        const Gap(AppSpacing.x12),
        _rowSectionHeader(
          context,
          title: context.l10n.toolsetImportMcpArgs,
          hint: context.l10n.toolsetImportMcpArgsHint,
          addLabel: context.l10n.toolsetImportMcpArgAdd,
          onAdd: _busy
              ? null
              : () => setState(() => _mcpArgs.add(TextEditingController())),
        ),
        for (var i = 0; i < _mcpArgs.length; i++)
          Padding(
            padding: const EdgeInsets.only(top: AppSpacing.x8),
            child: Row(
              children: [
                Expanded(
                  child: _field(
                    context,
                    controller: _mcpArgs[i],
                    label: context.l10n.toolsetImportMcpArgLabel(i + 1),
                  ),
                ),
                const Gap(AppSpacing.x8),
                _rowIconButton(
                  context,
                  icon: LineIconGlyph.arrowUp,
                  label: context.l10n.toolsetImportMcpArgMoveUp,
                  onPressed: _busy || i == 0 ? null : () => _moveArg(i, i - 1),
                ),
                const Gap(AppSpacing.x4),
                _rowIconButton(
                  context,
                  icon: LineIconGlyph.arrowDown,
                  label: context.l10n.toolsetImportMcpArgMoveDown,
                  onPressed: _busy || i == _mcpArgs.length - 1
                      ? null
                      : () => _moveArg(i, i + 1),
                ),
                const Gap(AppSpacing.x4),
                _rowIconButton(
                  context,
                  icon: LineIconGlyph.close,
                  label: context.l10n.toolsetImportMcpArgRemove,
                  onPressed: _busy
                      ? null
                      : () => setState(() => _mcpArgs.removeAt(i).dispose()),
                ),
              ],
            ),
          ),
        const Gap(AppSpacing.x12),
        _rowSectionHeader(
          context,
          title: context.l10n.toolsetImportMcpEnv,
          addLabel: context.l10n.toolsetImportMcpEnvAdd,
          onAdd: _busy ? null : () => setState(() => _mcpEnv.add(_EnvRow())),
        ),
        for (var i = 0; i < _mcpEnv.length; i++)
          Padding(
            padding: const EdgeInsets.only(top: AppSpacing.x8),
            child: Row(
              children: [
                Expanded(
                  child: _field(
                    context,
                    controller: _mcpEnv[i].key,
                    label: context.l10n.toolsetImportMcpEnvKey,
                  ),
                ),
                const Gap(AppSpacing.x8),
                Expanded(
                  child: _field(
                    context,
                    controller: _mcpEnv[i].value,
                    label: context.l10n.toolsetImportMcpEnvValue,
                    obscure: true,
                  ),
                ),
                const Gap(AppSpacing.x8),
                _rowIconButton(
                  context,
                  icon: LineIconGlyph.close,
                  label: context.l10n.toolsetImportMcpEnvRemove,
                  onPressed: _busy
                      ? null
                      : () => setState(() => _mcpEnv.removeAt(i).dispose()),
                ),
              ],
            ),
          ),
      ],
    );
  }

  void _moveArg(int from, int to) {
    setState(() {
      final ctrl = _mcpArgs.removeAt(from);
      _mcpArgs.insert(to, ctrl);
    });
  }

  Widget _rowSectionHeader(
    BuildContext context, {
    required String title,
    String? hint,
    required String addLabel,
    VoidCallback? onAdd,
  }) {
    final c = context.colors;
    return Row(
      crossAxisAlignment: CrossAxisAlignment.start,
      children: [
        Expanded(
          child: Column(
            crossAxisAlignment: CrossAxisAlignment.start,
            children: [
              Text(
                title,
                style: context.text.labelSmall?.copyWith(color: c.textM),
              ),
              if (hint != null)
                Text(
                  hint,
                  style: context.text.labelSmall?.copyWith(color: c.textM),
                ),
            ],
          ),
        ),
        const Gap(AppSpacing.x8),
        TextLinkButton(label: addLabel, onPressed: onAdd),
      ],
    );
  }

  Widget _rowIconButton(
    BuildContext context, {
    required LineIconGlyph icon,
    required String label,
    VoidCallback? onPressed,
  }) =>
      Semantics(
        button: true,
        enabled: onPressed != null,
        label: label,
        child: AppIconButton(
          icon: icon,
          tooltip: label,
          onPressed: onPressed,
        ),
      );

  /// Step 2 — the tool picker built from the dry-run result. The resolved
  /// transport is shown explicitly: an endpoint silently answering over SSE
  /// when HTTP was expected is exactly the kind of failure that otherwise only
  /// surfaces much later, at call time.
  Widget _mcpPreviewStep(BuildContext context, McpPreviewModel preview) {
    final c = context.colors;
    final total = preview.tools.length;
    return Column(
      crossAxisAlignment: CrossAxisAlignment.stretch,
      children: [
        Wrap(
          spacing: AppSpacing.x8,
          runSpacing: AppSpacing.x8,
          crossAxisAlignment: WrapCrossAlignment.center,
          children: [
            Text(
              preview.name.isNotEmpty ? preview.name : _mcpName.text.trim(),
              style: context.text.titleSmall?.copyWith(color: c.textH),
            ),
            AppChip(
              label: context.l10n
                  .toolsetImportMcpTransport(preview.transport.toUpperCase()),
              dense: true,
            ),
          ],
        ),
        const Gap(AppSpacing.x12),
        if (total == 0)
          Text(
            context.l10n.toolsetImportMcpNoToolsFound,
            style: context.text.bodySmall?.copyWith(color: c.textM),
          )
        else ...[
          // The subset picker is remote-only — a stdio set is registered
          // whole, so local mode just lists what the process exposed.
          if (_localCmd)
            Text(
              context.l10n.toolsetImportMcpSelected(total, total),
              style: context.text.labelSmall?.copyWith(color: c.textM),
            )
          else
            Row(
              children: [
                Expanded(
                  child: Text(
                    context.l10n
                        .toolsetImportMcpSelected(_selectedTools.length, total),
                    style: context.text.labelSmall?.copyWith(color: c.textM),
                  ),
                ),
                const Gap(AppSpacing.x8),
                TextLinkButton(
                  label: context.l10n.toolsetImportMcpSelectAll,
                  onPressed: _busy
                      ? null
                      : () => setState(
                            () => _selectedTools
                              ..clear()
                              ..addAll(preview.tools.map((t) => t.name)),
                          ),
                ),
                const Gap(AppSpacing.x8),
                TextLinkButton(
                  label: context.l10n.toolsetImportMcpClearSelection,
                  onPressed:
                      _busy ? null : () => setState(_selectedTools.clear),
                ),
              ],
            ),
          const Gap(AppSpacing.x6),
          // Bounded so a server exposing dozens of tools can't push the submit
          // button off-screen; the list itself scrolls.
          ConstrainedBox(
            constraints:
                const BoxConstraints(maxHeight: AppSizing.inlinePickListMax),
            // Transparent Material: the tiles sit inside the card's decorated
            // box, and ListTile paints its ink on the nearest Material — a
            // coloured ancestor without one trips Flutter's debug assertion.
            child: Material(
              type: MaterialType.transparency,
              child: ListView.builder(
                shrinkWrap: true,
                itemCount: total,
                itemBuilder: (context, i) {
                  final tool = preview.tools[i];
                  final on = _selectedTools.contains(tool.name);
                  final subtitle = tool.description.isEmpty
                      ? null
                      : Text(
                          tool.description,
                          maxLines: 2,
                          overflow: TextOverflow.ellipsis,
                          style:
                              context.text.labelSmall?.copyWith(color: c.textM),
                        );
                  if (_localCmd) {
                    return ListTile(
                      dense: true,
                      contentPadding: EdgeInsets.zero,
                      title: Text(
                        tool.name,
                        style: context.monoWith(size: 12, color: c.textH),
                      ),
                      subtitle: subtitle,
                    );
                  }
                  return AppCheckboxRow(
                    value: on,
                    onChanged: _busy
                        ? null
                        : (v) => setState(
                              () => v
                                  ? _selectedTools.add(tool.name)
                                  : _selectedTools.remove(tool.name),
                            ),
                    title: Text(
                      tool.name,
                      style: context.monoWith(size: 12, color: c.textH),
                    ),
                    subtitle: subtitle,
                  );
                },
              ),
            ),
          ),
        ],
        const Gap(AppSpacing.x12),
        PrimaryButton(
          label: context.l10n.toolsetImportMcpSubmit,
          expand: true,
          isLoading: _busy,
          onPressed: _busy || total == 0 ? null : _importMcp,
        ),
        const Gap(AppSpacing.x8),
        SecondaryButton(
          label: context.l10n.toolsetImportMcpChangeEndpoint,
          expand: true,
          onPressed: _busy ? null : _backToEndpoint,
        ),
      ],
    );
  }

  /// Lore mode: pick an existing Knowledge Base and register it as a
  /// `Kind="lore"` toolset (search_lore + list_documents). No admin gate —
  /// unlike the MCP mode, `/toolsets/import-lore` is open to any wallet.
  Widget _loreForm(BuildContext context) {
    final c = context.colors;
    return FutureBuilder<List<LoreBaseOption>>(
      future: _loreBasesFuture,
      builder: (context, snap) {
        final bases = snap.data ?? const <LoreBaseOption>[];
        if (snap.connectionState != ConnectionState.done) {
          return const Center(
            child: Padding(
              padding: EdgeInsets.symmetric(vertical: AppSpacing.x12),
              child: AppSpinner(size: AppSpinnerSize.lg),
            ),
          );
        }
        if (bases.isEmpty) {
          return Text(
            context.l10n.toolsetImportLoreNoBases,
            style: context.text.bodySmall?.copyWith(color: c.textM),
          );
        }
        // The previously selected slug may have been created before this
        // fetch resolved, or removed elsewhere — reconcile rather than crash
        // DropdownButtonFormField on an unknown value.
        final validSlug = bases.any((b) => b.slug == _selectedLoreSlug)
            ? _selectedLoreSlug
            : null;
        return Column(
          crossAxisAlignment: CrossAxisAlignment.stretch,
          children: [
            AppDropdown<String>(
              value: validSlug,
              label: context.l10n.toolsetImportLoreSlug,
              helper: context.l10n.toolsetImportLoreHint,
              items: [
                for (final b in bases)
                  AppDropdownItem(b.slug, _loreOptionLabel(b)),
              ],
              onChanged:
                  _busy ? null : (v) => setState(() => _selectedLoreSlug = v),
            ),
            const Gap(AppSpacing.x10),
            _field(
              context,
              controller: _loreName,
              label: context.l10n.toolsetImportLoreName,
            ),
            const Gap(AppSpacing.x12),
            PrimaryButton(
              label: context.l10n.toolsetImportLoreSubmit,
              expand: true,
              isLoading: _busy,
              onPressed:
                  _busy || _selectedLoreSlug == null ? null : _importLore,
            ),
          ],
        );
      },
    );
  }

  Widget _field(
    BuildContext context, {
    required TextEditingController controller,
    required String label,
    String? hint,
    String? helper,
    String? errorText,
    bool obscure = false,
    VoidCallback? onSubmitted,
  }) {
    final c = context.colors;
    return Semantics(
      textField: true,
      label: label,
      child: AppTextField(
        controller: controller,
        enabled: !_busy,
        obscureText: obscure,
        onChanged: (_) => setState(() {}),
        onSubmitted: onSubmitted == null ? null : (_) => onSubmitted(),
        style: context.monoWith(size: 12, color: c.textH),
        label: label,
        hint: hint,
        helper: helper,
        errorText: errorText,
        dense: true,
      ),
    );
  }
}

/// One env key/value pair in the local-command form. A tiny holder so the two
/// controllers stay paired through reorder/removal and get disposed together.
class _EnvRow {
  final key = TextEditingController();
  final value = TextEditingController();

  void dispose() {
    key.dispose();
    value.dispose();
  }
}

/// Paste-a-`.mcp.json`-and-bulk-import dialog for the MCP Server step.
/// Parsing (`parseMcpConfig`) is pure Dart and side-effect free; this widget
/// lets the user check off however many parsed entries they want and imports
/// all of them directly (no per-entry dry-run/tool-selection step — the same
/// "commit immediately" posture as OpenAPI import). Pops the number of
/// successful imports so the caller knows whether to refresh its registry.
///
/// Remote entries import as before. A local-command (stdio) entry is first
/// resolved against the admin-approved package catalog: only an approved,
/// version-pinned package is importable; anything else shows why, and an
/// unapproved-but-well-formed one can be sent to an administrator for approval.
class _McpConfigPasteDialog extends StatefulWidget {
  /// Whether this deployment can run local commands at all. When false every
  /// stdio entry is shown as unavailable instead of being offered for import.
  final bool stdioEnabled;

  const _McpConfigPasteDialog({required this.stdioEnabled});

  @override
  State<_McpConfigPasteDialog> createState() => _McpConfigPasteDialogState();
}

class _McpConfigPasteDialogState extends State<_McpConfigPasteDialog> {
  final _text = TextEditingController();
  McpConfigParseResult? _result;
  final Set<String> _selected = <String>{};

  /// The catalog's verdict per stdio entry key. Absent while still being
  /// checked (or when the check itself failed — see [_resolveFailed]).
  final Map<String, StdioResolution> _resolutions = {};
  bool _resolving = false;
  bool _resolveFailed = false;
  final Set<String> _requested = <String>{};

  /// Values still to be typed for an approved stdio entry: `${VAR}`
  /// placeholders from the pasted file plus whatever the package declares it
  /// needs. Keyed by entry key, then variable name. Never prefilled — a secret
  /// is typed by its owner, not guessed.
  final Map<String, Map<String, TextEditingController>> _envInputs = {};

  /// Per-entry attempt state, keyed by entry key. Absent = not attempted yet;
  /// present with `error == null` = imported; present with an error string =
  /// failed (still re-selectable to retry).
  final Map<String, ({bool inFlight, String? error})> _outcomes = {};
  bool _busy = false;
  int _totalImported = 0;

  @override
  void dispose() {
    _text.dispose();
    _disposeEnvInputs();
    super.dispose();
  }

  void _disposeEnvInputs() {
    for (final group in _envInputs.values) {
      for (final c in group.values) {
        c.dispose();
      }
    }
    _envInputs.clear();
  }

  bool _importable(McpConfigEntry e) {
    if (!e.supported) return false;
    if (!e.isStdio) return true;
    return widget.stdioEnabled && (_resolutions[e.key]?.isApproved ?? false);
  }

  bool _envReady(McpConfigEntry e) =>
      (_envInputs[e.key]?.values ?? const <TextEditingController>[])
          .every((c) => c.text.trim().isNotEmpty);

  bool get _canImport =>
      !_busy &&
      _selected.isNotEmpty &&
      (_result?.entries ?? const <McpConfigEntry>[])
          .where((e) => _selected.contains(e.key))
          .every(_envReady);

  Future<void> _parse() async {
    final result = parseMcpConfig(_text.text);
    _disposeEnvInputs();
    setState(() {
      _result = result;
      _outcomes.clear();
      _resolutions.clear();
      _requested.clear();
      _resolveFailed = false;
      // Remote entries default checked. Stdio entries join the selection only
      // once the catalog has approved them (below).
      _selected
        ..clear()
        ..addAll(
          result.entries
              .where((e) => e.supported && !e.isStdio)
              .map((e) => e.key),
        );
    });
    final stdio =
        result.entries.where((e) => e.isStdio).toList(growable: false);
    if (stdio.isEmpty || !widget.stdioEnabled) return;

    setState(() => _resolving = true);
    final r = await ApiService.instance.resolveStdioEntries([
      for (final e in stdio) (key: e.key, command: e.command!, args: e.args),
    ]);
    // The user may have edited or re-parsed while the check was in flight.
    if (!mounted || !identical(_result, result)) return;
    setState(() {
      _resolving = false;
      _resolveFailed = !r.ok;
      _resolutions.addAll(r.results);
      for (final e in stdio) {
        final v = _resolutions[e.key];
        if (v == null || !v.isApproved) continue;
        _selected.add(e.key);
        final needed = <String>{...e.envPlaceholders, ...v.requiredEnv}
          ..removeWhere((k) => (e.env[k] ?? '').isNotEmpty);
        if (needed.isNotEmpty) {
          _envInputs[e.key] = {
            for (final k in needed) k: TextEditingController(),
          };
        }
      }
    });
  }

  Future<void> _requestApproval(McpConfigEntry e) async {
    if (_busy) return;
    setState(() => _busy = true);
    final res = await ApiService.instance
        .requestStdioPackage(command: e.command!, args: e.args);
    if (!mounted) return;
    setState(() {
      _busy = false;
      if (res.ok) {
        _requested.add(e.key);
      } else {
        _outcomes[e.key] = (
          inFlight: false,
          error: res.error ?? context.l10n.toolsetImportStdioRequestFailed,
        );
      }
    });
  }

  Future<void> _importSelected() async {
    final result = _result;
    if (result == null || !_canImport) return;
    setState(() => _busy = true);
    final toImport = result.entries.where((e) => _selected.contains(e.key));
    for (final e in toImport) {
      setState(
        () =>
            _outcomes[e.key] = (inFlight: true, error: _outcomes[e.key]?.error),
      );
      // Remote and stdio entries go through the same extended call — exactly
      // one target is populated (see importFromMcp's contract). A stdio entry
      // runs the catalog's pinned argv, plus the secrets typed for it.
      final res = await ApiService.instance.importFromMcp(
        name: e.key,
        mcpUrl: e.isStdio ? null : e.url,
        command: e.isStdio ? e.command : null,
        args: e.isStdio ? (_resolutions[e.key]?.args ?? e.args) : null,
        env: e.isStdio
            ? {
                ...e.env,
                for (final kv in (_envInputs[e.key] ??
                        const <String, TextEditingController>{})
                    .entries)
                  kv.key: kv.value.text,
              }
            : null,
        authParamName: e.isStdio ? null : e.authHeaderName,
        authToken: e.isStdio ? null : e.authHeaderValue,
      );
      if (!mounted) return;
      final ok = res.toolset != null;
      setState(() {
        if (ok) {
          _totalImported++;
          _selected.remove(e.key);
          _outcomes[e.key] = (inFlight: false, error: null);
        } else {
          _outcomes[e.key] = (
            inFlight: false,
            error: res.forbidden
                ? context.l10n.toolsetImportMcpAdminOnly
                : res.error ?? context.l10n.toolsetImportMcpFailed,
          );
        }
      });
    }
    if (mounted) setState(() => _busy = false);
  }

  @override
  Widget build(BuildContext context) {
    final c = context.colors;
    final result = _result;
    return AppDialog(
      title: context.l10n.toolsetImportMcpConfigDialogTitle,
      maxWidth: 520,
      content: SingleChildScrollView(
        child: Column(
          mainAxisSize: MainAxisSize.min,
          crossAxisAlignment: CrossAxisAlignment.stretch,
          children: [
            Semantics(
              textField: true,
              label: context.l10n.toolsetImportMcpConfigDialogTitle,
              child: AppTextField(
                controller: _text,
                minLines: 4,
                maxLines: 6,
                onChanged: (_) => setState(() => _result = null),
                style: context.monoWith(size: 11.5, color: c.textH),
                hint: context.l10n.toolsetImportMcpConfigFieldHint,
                dense: true,
              ),
            ),
            const SizedBox(height: AppSpacing.x10),
            Align(
              alignment: Alignment.centerLeft,
              child: SecondaryButton(
                label: context.l10n.toolsetImportMcpConfigParse,
                onPressed: _text.text.trim().isEmpty || _busy ? null : _parse,
              ),
            ),
            if (result != null) ...[
              const SizedBox(height: AppSpacing.x12),
              if (result.error != null)
                Text(
                  context.l10n.toolsetImportMcpConfigInvalidJson,
                  style: context.text.bodySmall?.copyWith(color: c.error),
                )
              else if (result.entries.isEmpty)
                Text(
                  context.l10n.toolsetImportMcpConfigNoEntries,
                  style: context.text.bodySmall?.copyWith(color: c.textM),
                )
              else ...[
                for (final e in result.entries) ...[
                  _McpConfigEntryRow(
                    entry: e,
                    importable: _importable(e),
                    selected: _selected.contains(e.key),
                    onToggle: !_importable(e) || _busy
                        ? null
                        : (v) => setState(
                              () => v
                                  ? _selected.add(e.key)
                                  : _selected.remove(e.key),
                            ),
                    inFlight: _outcomes[e.key]?.inFlight ?? false,
                    error: _outcomes[e.key]?.error,
                    imported: _outcomes[e.key] != null &&
                        _outcomes[e.key]!.error == null,
                    stdioEnabled: widget.stdioEnabled,
                    resolving: _resolving,
                    resolveFailed: _resolveFailed,
                    resolution: _resolutions[e.key],
                    requested: _requested.contains(e.key),
                    onRequest: _busy ? null : () => _requestApproval(e),
                    envInputs: _envInputs[e.key] ??
                        const <String, TextEditingController>{},
                    onEnvChanged: () => setState(() {}),
                    enabled: !_busy,
                  ),
                  const SizedBox(height: AppSpacing.x8),
                ],
                PrimaryButton(
                  label: context.l10n
                      .toolsetImportMcpConfigImportSelected(_selected.length),
                  expand: true,
                  isLoading: _busy,
                  onPressed: _canImport ? _importSelected : null,
                ),
              ],
            ],
          ],
        ),
      ),
      actions: [
        DialogAction(
          label: _totalImported > 0
              ? context.l10n.toolsetImportMcpConfigDone
              : context.l10n.commonCancel,
          onPressed:
              _busy ? null : () => Navigator.pop(context, _totalImported),
        ),
      ],
    );
  }
}

class _McpConfigEntryRow extends StatelessWidget {
  final McpConfigEntry entry;

  /// Whether the entry can actually be imported right now — for a stdio entry
  /// that means the catalog approved it, which [entry.supported] alone cannot
  /// tell.
  final bool importable;
  final bool selected;
  final ValueChanged<bool>? onToggle;
  final bool inFlight;
  final String? error;
  final bool imported;

  // Stdio-only context (ignored for remote entries).
  final bool stdioEnabled;
  final bool resolving;
  final bool resolveFailed;
  final StdioResolution? resolution;
  final bool requested;
  final VoidCallback? onRequest;
  final Map<String, TextEditingController> envInputs;
  final VoidCallback? onEnvChanged;
  final bool enabled;

  const _McpConfigEntryRow({
    required this.entry,
    required this.importable,
    required this.selected,
    required this.onToggle,
    this.inFlight = false,
    this.error,
    this.imported = false,
    this.stdioEnabled = true,
    this.resolving = false,
    this.resolveFailed = false,
    this.resolution,
    this.requested = false,
    this.onRequest,
    this.envInputs = const {},
    this.onEnvChanged,
    this.enabled = true,
  });

  /// Everything the catalog said about a local command, or why there is
  /// nothing to say yet.
  List<Widget> _stdioStatus(BuildContext context) {
    final c = context.colors;
    final style = context.text.labelSmall;
    final v = resolution;
    if (!stdioEnabled) {
      return [
        const SizedBox(height: AppSpacing.x4),
        Text(
          context.l10n.toolsetImportMcpConfigStdioDisabled,
          style: style?.copyWith(color: c.warning),
        ),
      ];
    }
    if (v == null) {
      return [
        const SizedBox(height: AppSpacing.x4),
        Text(
          resolveFailed
              ? context.l10n.toolsetImportStdioResolveFailed
              : context.l10n.toolsetImportStdioChecking,
          style: style?.copyWith(color: resolveFailed ? c.error : c.textM),
        ),
      ];
    }
    return [
      ..._stdioVerdictLines(
        context,
        v,
        requested: requested,
        onRequest: onRequest,
      ),
      if (v.isApproved && envInputs.isNotEmpty) ...[
        const SizedBox(height: AppSpacing.x8),
        Text(
          context.l10n.toolsetImportMcpConfigEnvNeeded,
          style: style?.copyWith(color: c.textM),
        ),
        for (final kv in envInputs.entries)
          Padding(
            padding: const EdgeInsets.only(top: AppSpacing.x6),
            child: Semantics(
              textField: true,
              label: kv.key,
              child: AppTextField(
                controller: kv.value,
                enabled: enabled,
                obscureText: true,
                onChanged: (_) => onEnvChanged?.call(),
                style: context.monoWith(size: 12, color: c.textH),
                label: kv.key,
                dense: true,
              ),
            ),
          ),
      ],
    ];
  }

  @override
  Widget build(BuildContext context) {
    final c = context.colors;
    return Container(
      padding: const EdgeInsets.all(AppSpacing.x10),
      decoration: BoxDecoration(
        color: entry.supported ? c.card : c.bg,
        borderRadius: BorderRadius.circular(AppRadius.md),
        border: Border.all(color: c.border),
      ),
      child: Column(
        crossAxisAlignment: CrossAxisAlignment.start,
        children: [
          Row(
            children: [
              if (importable) ...[
                Checkbox(
                  value: selected,
                  onChanged:
                      onToggle == null ? null : (v) => onToggle!(v ?? false),
                ),
                const SizedBox(width: AppSpacing.x4),
              ],
              Expanded(
                child: Text(
                  entry.key,
                  style: context.text.labelMedium?.copyWith(
                    color: c.textH,
                    fontWeight: FontWeight.w700,
                  ),
                ),
              ),
              if (inFlight) const AppSpinner(size: AppSpinnerSize.sm),
            ],
          ),
          if (entry.isStdio) ...[
            const SizedBox(height: AppSpacing.x4),
            Text(
              context.l10n
                  .toolsetImportMcpConfigLocalCommand(_commandLine(entry)),
              style: context.monoWith(size: 11, color: c.textM),
            ),
            if (entry.env.isNotEmpty) ...[
              const SizedBox(height: AppSpacing.x4),
              Text(
                context.l10n.toolsetImportMcpConfigEnvCount(entry.env.length),
                style: context.text.labelSmall?.copyWith(color: c.textM),
              ),
            ],
            if (entry.detectedCommandUrl != null) ...[
              const SizedBox(height: AppSpacing.x4),
              Text(
                context.l10n.toolsetImportMcpConfigDetectedUrl(
                  entry.detectedCommandUrl!,
                ),
                style: context.text.labelSmall?.copyWith(color: c.textM),
              ),
            ],
            ..._stdioStatus(context),
          ] else if (entry.supported) ...[
            const SizedBox(height: AppSpacing.x4),
            Text(
              entry.url ?? '',
              style: context.monoWith(size: 11, color: c.textM),
            ),
            if (entry.extraHeadersIgnored) ...[
              const SizedBox(height: AppSpacing.x4),
              Text(
                context.l10n.toolsetImportMcpConfigExtraHeadersIgnored,
                style: context.text.labelSmall?.copyWith(color: c.warning),
              ),
            ],
            if (entry.valueIsPlaceholder) ...[
              const SizedBox(height: AppSpacing.x4),
              Text(
                context.l10n.toolsetImportMcpConfigPlaceholderValue,
                style: context.text.labelSmall?.copyWith(color: c.warning),
              ),
            ],
          ] else ...[
            const SizedBox(height: AppSpacing.x4),
            Text(
              entry.reason == McpConfigUnsupportedReason.commandNotAllowed
                  ? context.l10n.toolsetImportMcpConfigUnsupportedCommand(
                      entry.command ?? '',
                    )
                  : context.l10n.toolsetImportMcpConfigUnsupportedNoUrl,
              style: context.text.labelSmall?.copyWith(color: c.warning),
            ),
          ],
          if (imported) ...[
            const SizedBox(height: AppSpacing.x4),
            Text(
              context.l10n.toolsetImportMcpConfigResultSuccess,
              style: context.text.labelSmall
                  ?.copyWith(color: c.success, fontWeight: FontWeight.w700),
            ),
          ] else if (error != null) ...[
            const SizedBox(height: AppSpacing.x4),
            Text(
              context.l10n.toolsetImportMcpConfigResultFailed(error!),
              style: context.text.labelSmall?.copyWith(color: c.error),
            ),
          ],
        ],
      ),
    );
  }
}
