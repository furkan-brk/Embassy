// Toolset Detail (editorial layout, redesign-2026-10) — design port of design_spec/Agent Tale.dc.html lines
// 1763-1798 (+ toolsetTools 3141-3147). Reached from the Settings →
// Developer → MCP Bridge toolset grid (`/settings/toolsets/:slug`).
//
// Wired to the real registry: GET /api/v1/toolsets/:slug ({toolset, tools})
// renders the actual name/source/status, callable tool list, quota limits and
// credential presence. A failed request gets an explicit error state with a
// retry; only a *successful* lookup that resolves no toolset (demo entries)
// falls back to the prototype's static Stripe example, labelled with a DEMO
// DATA chip so sample data never masquerades as live data.

import 'package:flutter/material.dart';
import 'package:go_router/go_router.dart';

import 'package:agent_tale_core/agent_tale_core.dart';
import 'package:agent_tale_embassy_ui/service/api/toolset_api.dart';

/// One row of the DEMO DATA fallback. The method tint is resolved from the
/// theme at render time (see `_CallableTools.methodColor`).
class ToolsetTool {
  final String method;
  final String path;
  final String calls;
  const ToolsetTool(this.method, this.path, this.calls);
}

const _demoToolsetTools = <ToolsetTool>[
  ToolsetTool('POST', '/v1/charges', '412 calls'),
  ToolsetTool('GET', '/v1/customers', '1.1k calls'),
  ToolsetTool('POST', '/v1/refunds', '38 calls'),
  ToolsetTool('GET', '/v1/balance', '690 calls'),
  ToolsetTool('DELETE', '/v1/subscriptions/:id', '12 calls'),
];

class ToolsetDetailScreen extends StatefulWidget {
  final String slug;
  final bool showAdminConfig;
  const ToolsetDetailScreen({
    super.key,
    required this.slug,
    this.showAdminConfig = false,
  });

  @override
  State<ToolsetDetailScreen> createState() => _ToolsetDetailScreenState();
}

class _ToolsetDetailScreenState extends State<ToolsetDetailScreen> {
  bool _loading = true;
  bool _failed = false;
  // Null after a *successful* load = the slug isn't a live toolset, which is
  // the demo fallback. A failed request sets _failed instead, so a real error
  // is never dressed up as sample data.
  ToolSetModel? _toolset;
  List<ToolDefModel> _tools = const [];
  bool _resyncing = false;
  bool _savingAccess = false;

  /// Working copy of the toolset's allow-list while the user toggles tools.
  /// Empty means "every tool callable", exactly as the backend reads it.
  final Set<String> _enabled = <String>{};

  @override
  void initState() {
    super.initState();
    _load();
  }

  Future<void> _load() async {
    setState(() {
      _loading = true;
      _failed = false;
    });
    final result = await ApiService.instance.getToolSet(widget.slug);
    if (!mounted) return;
    setState(() {
      _loading = false;
      _failed = !result.ok;
      _toolset = result.toolset;
      _tools = result.tools;
      _enabled
        ..clear()
        ..addAll(result.toolset?.enabledTools ?? const []);
    });
  }

  Future<void> _resync() async {
    if (_resyncing) return;
    setState(() => _resyncing = true);
    final res = await ApiService.instance.resyncToolSet(widget.slug);
    if (!mounted) return;
    setState(() => _resyncing = false);
    if (res == null) {
      AppSnackBar.error(context, context.l10n.toolsetResyncFailed);
      return;
    }
    AppSnackBar.success(
        context, context.l10n.toolsetResyncDone(res.added, res.deactivated));
    await _load();
  }

  /// Optimistic toggle: the row flips immediately and reverts if the PUT fails,
  /// so a dropped request can never leave the UI claiming access it doesn't
  /// have.
  Future<void> _toggleTool(String name, bool on) async {
    if (_savingAccess) return;
    final previous = Set<String>.from(_enabled);
    setState(() {
      _savingAccess = true;
      on ? _enabled.add(name) : _enabled.remove(name);
    });
    final ok = await ApiService.instance
        .updateEnabledTools(widget.slug, _enabled.toList());
    if (!mounted) return;
    setState(() {
      _savingAccess = false;
      if (!ok) {
        _enabled
          ..clear()
          ..addAll(previous);
      }
    });
    ok
        ? AppSnackBar.success(context, context.l10n.toolsetToolAccessSaved)
        : AppSnackBar.error(context, context.l10n.toolsetToolAccessFailed);
  }

  @override
  Widget build(BuildContext context) {
    final l10n = context.l10n;
    if (_loading || _failed) {
      return ModulePage(
        child: Column(
          crossAxisAlignment: CrossAxisAlignment.start,
          children: [
            ModulePageHeader(
              eyebrow: l10n.toolsetEyebrow,
              title: widget.slug,
              backLabel: l10n.toolsetBackLink,
              onBack: () => context.go('/settings'),
            ),
            const Gap(AppSpacing.x28),
            _loading
                ? ModuleStateView(
                    kind: ModuleStateKind.loading,
                    eyebrow: l10n.toolsetEyebrow,
                    skeletonRows: 5)
                : ModuleStateView(
                    kind: ModuleStateKind.error,
                    eyebrow: l10n.toolsetEyebrow,
                    message: l10n.toolsetLoadFailedTitle,
                    detail: l10n.toolsetLoadFailedBody,
                    actionLabel: l10n.commonRetry,
                    onAction: _load,
                  ),
          ],
        ),
      );
    }
    final demo = _toolset == null;
    return ModulePage(
      child: Column(
        crossAxisAlignment: CrossAxisAlignment.start,
        children: [
          _Header(toolset: _toolset, isDemo: demo),
          LayoutBuilder(builder: (context, cons) {
            final left = _CallableTools(
              tools: _tools,
              isDemo: demo,
              enabledTools: _enabled,
              saving: _savingAccess,
              onToggleTool: demo ? null : _toggleTool,
            );
            final right = _RightColumn(
              toolset: _toolset,
              isDemo: demo,
              resyncing: _resyncing,
              showAdminConfig: widget.showAdminConfig,
              // Re-sync only makes sense for a toolset whose tools come from a
              // live upstream tools/list — openapi toolsets are regenerated by
              // re-importing the spec instead.
              onResync: !demo && _toolset!.isNativeMcp ? _resync : null,
              onChanged: demo ? null : _load,
            );
            final twoCol = !AppBreakpoints.isMobile(cons.maxWidth);
            if (!twoCol) {
              return Column(
                crossAxisAlignment: CrossAxisAlignment.stretch,
                children: [left, right],
              );
            }
            return Row(
              crossAxisAlignment: CrossAxisAlignment.start,
              children: [
                Expanded(child: left),
                const Gap(AppSpacing.x32),
                Expanded(child: right),
              ],
            );
          }),
        ],
      ),
    );
  }
}

class _Header extends StatelessWidget {
  final ToolSetModel? toolset;
  final bool isDemo;
  const _Header({required this.toolset, required this.isDemo});

  @override
  Widget build(BuildContext context) {
    final c = context.colors;
    final l10n = context.l10n;
    final name = toolset?.name ?? 'Stripe';
    final source = toolset != null
        ? l10n.toolsetImportedFrom(toolset!.sourceHost)
        : 'imported from openapi.stripe.com · v2024-10';
    final (Color badgeColor, String badgeLabel) = switch (toolset?.status) {
      // The demo body mirrors the prototype.
      null => (c.success, l10n.toolsetStatusEnabled),
      'active' => (c.success, l10n.toolsetStatusEnabled),
      'degraded' => (c.warning, l10n.toolsetStatusDegraded),
      _ => (c.error, l10n.toolsetStatusBroken),
    };
    return ModulePageHeader(
      eyebrow: l10n.toolsetEyebrow,
      title: name,
      subtitle: source,
      backLabel: l10n.toolsetBackLink,
      onBack: () => context.go('/settings'),
      actions: [
        StatusDot(color: badgeColor, label: badgeLabel),
        // Marks a platform-curated (admin-set) default toolset — see
        // mcpbridge's authority.go resolver for what this actually grants.
        if (!isDemo && toolset!.isDefault)
          StatusPill(
              label: l10n.toolsetDefaultBadge, color: c.gold, showDot: false),
        // Explicit "this is sample data" marker whenever the slug couldn't be
        // resolved against the live registry.
        if (isDemo)
          StatusPill(
              label: l10n.toolsetDemoData, color: c.gold, showDot: false),
      ],
    );
  }
}

class _CallableTools extends StatelessWidget {
  final List<ToolDefModel> tools;
  final bool isDemo;

  /// The toolset's own allow-list — empty means every tool is callable,
  /// mirroring how the backend's toolEnabled() reads it.
  final Set<String> enabledTools;
  final bool saving;

  /// Null in the demo fallback — the toggle is decorative there, matching the
  /// rest of the screen's read-only demo body.
  final void Function(String name, bool on)? onToggleTool;

  const _CallableTools({
    required this.tools,
    required this.isDemo,
    this.enabledTools = const {},
    this.saving = false,
    this.onToggleTool,
  });

  /// Method → accent colour, matching the prototype's per-method tints.
  static Color methodColor(BuildContext context, String method) {
    final c = context.colors;
    return switch (method) {
      'GET' => c.info,
      'POST' => c.success,
      'PUT' || 'PATCH' => c.gold,
      'DELETE' => c.error,
      _ => c.textM,
    };
  }

  @override
  Widget build(BuildContext context) {
    return ModuleSection(
      label: context.l10n.toolsetCallableTools,
      child: Column(
        crossAxisAlignment: CrossAxisAlignment.stretch,
        children: [
          if (isDemo)
            // Demo fallback: the prototype's static Stripe tool list.
            for (final t in _demoToolsetTools) _DemoToolRow(tool: t)
          else if (tools.isEmpty)
            Text(context.l10n.toolsetNoTools, style: context.type.small)
          else
            for (final t in tools)
              _ToolRow(
                tool: t,
                // Empty allow-list means "every tool callable" — the same rule
                // mcpbridge's toolEnabled() applies server-side.
                enabled: enabledTools.isEmpty || enabledTools.contains(t.name),
                onChanged: onToggleTool == null || saving
                    ? null
                    : (v) => onToggleTool!(t.name, v),
              ),
        ],
      ),
    );
  }
}

/// One hairline-ruled tool row: method · path · trailing.
class _ToolLine extends StatelessWidget {
  final String method;
  final String path;
  final Widget trailing;
  const _ToolLine(
      {required this.method, required this.path, required this.trailing});

  @override
  Widget build(BuildContext context) {
    final c = context.colors;
    final mc = _CallableTools.methodColor(context, method);
    return Container(
      padding: const EdgeInsets.symmetric(vertical: AppSpacing.x11),
      decoration: BoxDecoration(
        border: Border(bottom: BorderSide(color: c.hairline)),
      ),
      child: Row(
        children: [
          SizedBox(
            width: AppSpacing.x60,
            child: Text(method,
                style: context.type.mono
                    .copyWith(color: mc, fontWeight: FontWeight.w800)),
          ),
          Expanded(
            child: Text(path,
                maxLines: 1,
                overflow: TextOverflow.ellipsis,
                style: context.type.mono.copyWith(color: c.textH)),
          ),
          const Gap(AppSpacing.sm),
          trailing,
        ],
      ),
    );
  }
}

class _ToolRow extends StatelessWidget {
  final ToolDefModel tool;
  final bool enabled;
  final ValueChanged<bool>? onChanged;
  const _ToolRow({
    required this.tool,
    this.enabled = true,
    this.onChanged,
  });

  @override
  Widget build(BuildContext context) {
    final c = context.colors;
    return _ToolLine(
      method: tool.httpMethod,
      path: tool.pathTemplate,
      trailing: Row(
        mainAxisSize: MainAxisSize.min,
        children: [
          Text(
            switch (tool.status) {
              'pending' => context.l10n.toolsetToolPending,
              'broken' => context.l10n.toolsetToolBroken,
              _ => tool.name,
            },
            maxLines: 1,
            overflow: TextOverflow.ellipsis,
            style: context.type.small.copyWith(
                color: switch (tool.status) {
              'pending' => c.warning,
              'broken' => c.error,
              _ => c.textM,
            }),
          ),
          if (onChanged != null) ...[
            const Gap(AppSpacing.md),
            ToggleSwitch(
              value: enabled,
              semanticLabel: tool.name,
              onChanged: onChanged,
            ),
          ],
        ],
      ),
    );
  }
}

/// Prototype's static Stripe rows (SettingsController.toolsetTools) — only
/// rendered in the DEMO DATA fallback.
class _DemoToolRow extends StatelessWidget {
  final ToolsetTool tool;
  const _DemoToolRow({required this.tool});

  @override
  Widget build(BuildContext context) => _ToolLine(
        method: tool.method,
        path: tool.path,
        trailing: Text(tool.calls, style: context.type.small),
      );
}

class _RightColumn extends StatelessWidget {
  final ToolSetModel? toolset;
  final bool isDemo;
  final bool resyncing;
  final bool showAdminConfig;

  /// Null hides the button entirely — the demo body and openapi toolsets
  /// (regenerated by re-importing their spec, not by re-syncing) never show
  /// re-sync.
  final VoidCallback? onResync;

  /// Reloads the toolset after a successful credential/quota edit — null in
  /// the demo body, where both sections are decorative.
  final Future<void> Function()? onChanged;
  const _RightColumn({
    required this.toolset,
    required this.isDemo,
    this.resyncing = false,
    this.showAdminConfig = false,
    this.onResync,
    this.onChanged,
  });

  String _quota(BuildContext context, int v) =>
      v == 0 ? context.l10n.toolsetUnlimited : '$v⚡';

  @override
  Widget build(BuildContext context) {
    final c = context.colors;
    final l10n = context.l10n;
    final ts = toolset;
    return Column(
      crossAxisAlignment: CrossAxisAlignment.stretch,
      children: [
        // Platform-default toggle (v3.85, admin-only) — reuses the same
        // reactive admin probe as the AI Configuration tab
        // (/api/v1/ai-config 403s for non-admins) rather than a new endpoint.
        if (onResync != null || (!isDemo && ts != null && showAdminConfig))
          ModuleSection(
            label: l10n.toolsetManageSection,
            child: Column(
              crossAxisAlignment: CrossAxisAlignment.stretch,
              children: [
                if (onResync != null)
                  Align(
                    alignment: Alignment.centerLeft,
                    child: SecondaryButton(
                      label: l10n.toolsetResync,
                      isLoading: resyncing,
                      onPressed: resyncing ? null : onResync,
                    ),
                  ),
                if (onResync != null &&
                    !isDemo &&
                    ts != null &&
                    showAdminConfig)
                  const Gap(AppSpacing.lg),
                if (!isDemo && ts != null && showAdminConfig)
                  Row(
                    children: [
                      Expanded(
                        child: Column(
                          crossAxisAlignment: CrossAxisAlignment.start,
                          children: [
                            Text(l10n.toolsetSetDefaultLabel,
                                style: context.text.labelMedium?.copyWith(
                                    color: c.textH,
                                    fontWeight: FontWeight.w700)),
                            const Gap(AppSpacing.x4),
                            Text(l10n.toolsetSetDefaultHint,
                                style: context.type.small),
                          ],
                        ),
                      ),
                      const Gap(AppSpacing.md),
                      ToggleSwitch(
                        value: ts.isDefault,
                        semanticLabel: l10n.toolsetSetDefaultLabel,
                        onChanged: (v) => _setDefault(context, v),
                      ),
                    ],
                  ),
              ],
            ),
          ),
        // Quota — live limits (usage aggregation is owner-only via
        // /toolsets/:slug/metrics and not shown here); demo keeps the
        // prototype's illustrative bars.
        ModuleSection(
          label: l10n.toolsetQuota,
          trailing: isDemo
              ? null
              : TextLinkButton(
                  label: l10n.toolsetQuotaEdit,
                  onPressed: () => _editQuota(context),
                ),
          child: isDemo
              ? Column(
                  crossAxisAlignment: CrossAxisAlignment.stretch,
                  children: [
                    _QuotaLine(
                        label: l10n.toolsetQuotaDaily,
                        value: '1,240 / 5,000⚡',
                        pct: 25,
                        color: c.info),
                    const Gap(AppSpacing.x14),
                    _QuotaLine(
                        label: l10n.toolsetQuotaMonthly,
                        value: '38k / 100k⚡',
                        pct: 38,
                        color: c.gold),
                  ],
                )
              : KeyValueList(rows: [
                  (
                    l10n.toolsetDailyLimit,
                    MonoText(_quota(context, ts!.dailyCreditQuota))
                  ),
                  (
                    l10n.toolsetMonthlyLimit,
                    MonoText(_quota(context, ts.monthlyCreditQuota))
                  ),
                  (l10n.toolsetSpendPerCall, MonoText('${ts.spendCost}⚡')),
                ]),
        ),
        ModuleSection(
          label: l10n.toolsetCredentials,
          trailing: isDemo
              ? null
              : TextLinkButton(
                  label: l10n.toolsetCredentialEdit,
                  onPressed: () => _editCredential(context),
                ),
          child: _credentialRow(context),
        ),
      ],
    );
  }

  Widget _credentialRow(BuildContext context) {
    final c = context.colors;
    final hasCredential = isDemo || (toolset!.authType != 'none');
    final label = isDemo
        ? 'sk_live_••••••••4f2a'
        : hasCredential
            ? context.l10n.toolsetCredentialStored(toolset!.authType)
            : context.l10n.toolsetCredentialNone;
    return Row(
      children: [
        LineIcon(hasCredential ? LineIconGlyph.check : LineIconGlyph.shield,
            size: AppSpacing.x16, color: hasCredential ? c.success : c.textM),
        const Gap(AppSpacing.x10),
        Expanded(child: MonoText(label, color: c.textM)),
        const Gap(AppSpacing.sm),
        StatusDot(
          color: hasCredential ? c.success : c.textM,
          label: hasCredential
              ? context.l10n.toolsetCredStored
              : context.l10n.toolsetCredNone,
        ),
      ],
    );
  }

  Future<void> _setDefault(BuildContext context, bool isDefault) async {
    final ts = toolset;
    if (ts == null) return;
    final res = await ApiService.instance
        .updateToolSetDefault(ts.slug, isDefault: isDefault);
    if (!context.mounted) return;
    if (res.toolset == null) {
      AppSnackBar.error(
          context,
          res.forbidden
              ? context.l10n.toolsetSetDefaultForbidden
              : res.error ?? context.l10n.toolsetSetDefaultFailed);
      return;
    }
    AppSnackBar.success(context, context.l10n.toolsetSetDefaultUpdated);
    await onChanged?.call();
  }

  Future<void> _editQuota(BuildContext context) async {
    final ts = toolset;
    if (ts == null) return;
    final input = await showDialog<_QuotaFormResult>(
      context: context,
      builder: (_) => _QuotaFormDialog(toolset: ts),
    );
    if (input == null || !context.mounted) return;
    final res = await ApiService.instance.updateQuota(
      ts.slug,
      dailyCreditQuota: input.daily,
      monthlyCreditQuota: input.monthly,
    );
    if (!context.mounted) return;
    if (res.toolset == null) {
      AppSnackBar.error(
          context,
          res.forbidden
              ? context.l10n.toolsetQuotaForbidden
              : res.error ?? context.l10n.toolsetQuotaUpdateFailed);
      return;
    }
    AppSnackBar.success(context, context.l10n.toolsetQuotaUpdated);
    await onChanged?.call();
  }

  Future<void> _editCredential(BuildContext context) async {
    final ts = toolset;
    if (ts == null) return;
    if (ts.authType == 'oauth2_refresh') {
      await showDialog<void>(
        context: context,
        builder: (_) => AppDialog(
          title: context.l10n.toolsetCredentialEditTitle,
          content: Text(context.l10n.toolsetCredentialOauthNotice),
          actions: [
            DialogAction(
              label: context.l10n.commonCancel,
              onPressed: () => Navigator.pop(context),
            ),
          ],
        ),
      );
      return;
    }
    final input = await showDialog<_CredentialFormResult>(
      context: context,
      builder: (_) => _CredentialFormDialog(toolset: ts),
    );
    if (input == null || !context.mounted) return;
    final res = await ApiService.instance.updateCredential(
      ts.slug,
      credential: input.credential,
      authType: input.authType,
      authLocation: input.authLocation,
      authParamName: input.authParamName,
    );
    if (!context.mounted) return;
    if (!res.ok) {
      AppSnackBar.error(
          context,
          res.forbidden
              ? context.l10n.toolsetCredentialForbidden
              : res.error ?? context.l10n.toolsetCredentialUpdateFailed);
      return;
    }
    AppSnackBar.success(context, context.l10n.toolsetCredentialUpdated);
    await onChanged?.call();
  }
}

class _QuotaFormResult {
  final int? daily;
  final int? monthly;
  const _QuotaFormResult({required this.daily, required this.monthly});
}

class _QuotaFormDialog extends StatefulWidget {
  final ToolSetModel toolset;
  const _QuotaFormDialog({required this.toolset});

  @override
  State<_QuotaFormDialog> createState() => _QuotaFormDialogState();
}

class _QuotaFormDialogState extends State<_QuotaFormDialog> {
  late final _daily =
      TextEditingController(text: '${widget.toolset.dailyCreditQuota}');
  late final _monthly =
      TextEditingController(text: '${widget.toolset.monthlyCreditQuota}');
  String? _error;

  @override
  void dispose() {
    _daily.dispose();
    _monthly.dispose();
    super.dispose();
  }

  Widget _field(TextEditingController ctrl, String label) {
    return Padding(
      padding: const EdgeInsets.only(bottom: AppSpacing.x10),
      child: Semantics(
        textField: true,
        label: label,
        child: TextField(
          controller: ctrl,
          keyboardType: TextInputType.number,
          onChanged: (_) => setState(() => _error = null),
          style: context.text.bodySmall,
          decoration: InputDecoration(
            isDense: true,
            labelText: label,
            labelStyle: context.text.bodySmall,
          ),
        ),
      ),
    );
  }

  @override
  Widget build(BuildContext context) {
    return AppDialog(
      title: context.l10n.toolsetQuotaEditTitle,
      maxWidth: 360,
      content: Column(
        mainAxisSize: MainAxisSize.min,
        children: [
          _field(_daily, context.l10n.toolsetQuotaFieldDaily),
          _field(_monthly, context.l10n.toolsetQuotaFieldMonthly),
          if (_error != null)
            Align(
              alignment: Alignment.centerLeft,
              child: Text(_error!,
                  style: context.text.bodySmall
                      ?.copyWith(color: context.colors.error)),
            ),
        ],
      ),
      actions: [
        DialogAction(
          label: context.l10n.commonCancel,
          onPressed: () => Navigator.pop(context),
        ),
        DialogAction(
          label: context.l10n.commonSave,
          isPrimary: true,
          onPressed: () {
            final daily = int.tryParse(_daily.text.trim());
            final monthly = int.tryParse(_monthly.text.trim());
            if (daily == null || daily < 0 || monthly == null || monthly < 0) {
              setState(() => _error = context.l10n.toolsetQuotaInvalid);
              return;
            }
            Navigator.pop(
                context, _QuotaFormResult(daily: daily, monthly: monthly));
          },
        ),
      ],
    );
  }
}

class _CredentialFormResult {
  final String credential;
  final String authType;
  final String authLocation;
  final String authParamName;
  const _CredentialFormResult({
    required this.credential,
    required this.authType,
    required this.authLocation,
    required this.authParamName,
  });
}

class _CredentialFormDialog extends StatefulWidget {
  final ToolSetModel toolset;
  const _CredentialFormDialog({required this.toolset});

  @override
  State<_CredentialFormDialog> createState() => _CredentialFormDialogState();
}

class _CredentialFormDialogState extends State<_CredentialFormDialog> {
  // oauth2_refresh never reaches this dialog (handled by a separate notice),
  // so a stored 'none'/'' auth type defaults the picker to the most common
  // real-world case rather than an unusable "no auth" choice.
  late String _authType =
      const {'bearer', 'api_key', 'basic'}.contains(widget.toolset.authType)
          ? widget.toolset.authType
          : 'bearer';
  late String _authLocation =
      widget.toolset.authType == 'api_key' ? 'query' : 'header';
  final _credential = TextEditingController();
  late final _authParamName =
      TextEditingController(text: widget.toolset.authParamName);

  @override
  void dispose() {
    _credential.dispose();
    _authParamName.dispose();
    super.dispose();
  }

  @override
  Widget build(BuildContext context) {
    return AppDialog(
      title: context.l10n.toolsetCredentialEditTitle,
      maxWidth: 420,
      content: Column(
        mainAxisSize: MainAxisSize.min,
        crossAxisAlignment: CrossAxisAlignment.stretch,
        children: [
          DropdownButtonFormField<String>(
            value: _authType,
            isExpanded: true,
            decoration: InputDecoration(
              isDense: true,
              labelText: context.l10n.toolsetCredentialFieldType,
              labelStyle: context.text.bodySmall,
            ),
            items: [
              DropdownMenuItem(
                  value: 'bearer',
                  child: Text(context.l10n.toolsetCredentialAuthBearer)),
              DropdownMenuItem(
                  value: 'api_key',
                  child: Text(context.l10n.toolsetCredentialAuthApiKey)),
              DropdownMenuItem(
                  value: 'basic',
                  child: Text(context.l10n.toolsetCredentialAuthBasic)),
            ],
            onChanged: (v) => setState(() => _authType = v ?? _authType),
          ),
          const SizedBox(height: AppSpacing.x10),
          Semantics(
            textField: true,
            label: context.l10n.toolsetCredentialFieldValue,
            child: TextField(
              controller: _credential,
              obscureText: true,
              style: context.text.bodySmall,
              decoration: InputDecoration(
                isDense: true,
                labelText: context.l10n.toolsetCredentialFieldValue,
                labelStyle: context.text.bodySmall,
                hintText: context.l10n.toolsetCredentialFieldValueHint,
                helperText: context.l10n.toolsetCredentialFieldValueHint,
                helperMaxLines: 2,
              ),
            ),
          ),
          if (_authType == 'api_key') ...[
            const SizedBox(height: AppSpacing.x10),
            DropdownButtonFormField<String>(
              value: _authLocation,
              isExpanded: true,
              decoration: InputDecoration(
                isDense: true,
                labelText: context.l10n.toolsetCredentialFieldLocation,
                labelStyle: context.text.bodySmall,
              ),
              items: [
                DropdownMenuItem(
                    value: 'header',
                    child: Text(context.l10n.toolsetCredentialLocationHeader)),
                DropdownMenuItem(
                    value: 'query',
                    child: Text(context.l10n.toolsetCredentialLocationQuery)),
              ],
              onChanged: (v) =>
                  setState(() => _authLocation = v ?? _authLocation),
            ),
          ],
          const SizedBox(height: AppSpacing.x10),
          Semantics(
            textField: true,
            label: context.l10n.toolsetCredentialFieldParamName,
            child: TextField(
              controller: _authParamName,
              style: context.text.bodySmall,
              decoration: InputDecoration(
                isDense: true,
                labelText: context.l10n.toolsetCredentialFieldParamName,
                labelStyle: context.text.bodySmall,
                hintText: context.l10n.toolsetCredentialFieldParamNameHint,
              ),
            ),
          ),
        ],
      ),
      actions: [
        DialogAction(
          label: context.l10n.commonCancel,
          onPressed: () => Navigator.pop(context),
        ),
        DialogAction(
          label: context.l10n.commonSave,
          isPrimary: true,
          onPressed: () => Navigator.pop(
            context,
            _CredentialFormResult(
              credential: _credential.text,
              authType: _authType,
              authLocation: _authLocation,
              authParamName: _authParamName.text.trim(),
            ),
          ),
        ),
      ],
    );
  }
}

class _QuotaLine extends StatelessWidget {
  final String label;
  final String value;
  final int pct;
  final Color color;
  const _QuotaLine({
    required this.label,
    required this.value,
    required this.pct,
    required this.color,
  });

  @override
  Widget build(BuildContext context) {
    final c = context.colors;
    return Column(
      crossAxisAlignment: CrossAxisAlignment.stretch,
      children: [
        Row(
          children: [
            Text(label, style: context.type.small),
            const Spacer(),
            Text(value, style: context.monoWith(size: 12, color: c.textB)),
          ],
        ),
        const SizedBox(height: AppSpacing.x6),
        ClipRRect(
          borderRadius: BorderRadius.circular(999),
          child: LinearProgressIndicator(
            value: pct / 100,
            minHeight: 7,
            backgroundColor: c.card2,
            valueColor: AlwaysStoppedAnimation(color),
          ),
        ),
      ],
    );
  }
}
