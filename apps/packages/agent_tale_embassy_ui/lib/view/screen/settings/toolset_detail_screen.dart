// Toolset Detail — design port of design_spec/Agent Tale.dc.html lines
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

Color _acc(Color a, double pct) => a.withValues(alpha: pct / 100);

const _stripeAccent = AppAccents.toolsetStripeDemo;

class ToolsetTool {
  final String method;
  final Color mc;
  final String path;
  final String calls;
  const ToolsetTool(this.method, this.mc, this.path, this.calls);
}

const _demoToolsetTools = <ToolsetTool>[
  ToolsetTool('POST', Color(0xFF10B981), '/v1/charges', '412 calls'),
  ToolsetTool('GET', Color(0xFF0EA5E9), '/v1/customers', '1.1k calls'),
  ToolsetTool('POST', Color(0xFF10B981), '/v1/refunds', '38 calls'),
  ToolsetTool('GET', Color(0xFF0EA5E9), '/v1/balance', '690 calls'),
  ToolsetTool('DELETE', Color(0xFFEF4444), '/v1/subscriptions/:id', '12 calls'),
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
    // Scaffold gives this route an opaque backdrop so GoRouter's cross-fade
    // transition doesn't show the outgoing screen through this one — see
    // discover_store_screen.dart for the full explanation.
    return Scaffold(
      backgroundColor: context.colors.bg,
      body: _body(context),
    );
  }

  Widget _body(BuildContext context) {
    if (_loading) {
      return const Center(
        child: Padding(
          padding: EdgeInsets.symmetric(vertical: AppSpacing.x120),
          child: CircularProgressIndicator(),
        ),
      );
    }
    if (_failed) {
      return SingleChildScrollView(
        child: Padding(
          padding: const EdgeInsets.all(AppSpacing.xl),
          child: Column(
            crossAxisAlignment: CrossAxisAlignment.start,
            children: [
              _BackLink(),
              const SizedBox(height: AppSpacing.lg),
              ErrorStatePanel(
                title: context.l10n.toolsetLoadFailedTitle,
                message: context.l10n.toolsetLoadFailedBody,
                actionLabel: context.l10n.commonRetry,
                onAction: _load,
              ),
            ],
          ),
        ),
      );
    }
    final demo = _toolset == null;
    return SingleChildScrollView(
      child: Center(
        child: ConstrainedBox(
          constraints: const BoxConstraints(maxWidth: 1240),
          child: Padding(
            padding: const EdgeInsets.fromLTRB(
                AppSpacing.xl, AppSpacing.xl, AppSpacing.xl, AppSpacing.x96),
            child: Column(
              crossAxisAlignment: CrossAxisAlignment.start,
              children: [
                _BackLink(),
                const SizedBox(height: AppSpacing.lg),
                _Header(toolset: _toolset, isDemo: demo),
                const SizedBox(height: AppSpacing.x20),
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
                    // Re-sync only makes sense for a toolset whose tools come
                    // from a live upstream tools/list — openapi toolsets are
                    // regenerated by re-importing the spec instead.
                    onResync:
                        !demo && _toolset!.isNativeMcp ? _resync : null,
                    onChanged: demo ? null : _load,
                  );
                  final twoCol = cons.maxWidth >= 260 * 2 + 18;
                  if (!twoCol) {
                    return Column(
                      crossAxisAlignment: CrossAxisAlignment.stretch,
                      children: [
                        left,
                        const SizedBox(height: AppSpacing.x18),
                        right
                      ],
                    );
                  }
                  return Row(
                    crossAxisAlignment: CrossAxisAlignment.start,
                    children: [
                      Expanded(child: left),
                      const SizedBox(width: AppSpacing.x18),
                      Expanded(child: right),
                    ],
                  );
                }),
              ],
            ),
          ),
        ),
      ),
    );
  }
}

class _BackLink extends StatefulWidget {
  @override
  State<_BackLink> createState() => _BackLinkState();
}

class _BackLinkState extends State<_BackLink> {
  bool _hovered = false;

  @override
  Widget build(BuildContext context) {
    final c = context.colors;
    final fg = _hovered ? c.textH : c.textM;
    return MouseRegion(
      cursor: SystemMouseCursors.click,
      onEnter: (_) => setState(() => _hovered = true),
      onExit: (_) => setState(() => _hovered = false),
      child: GestureDetector(
        onTap: () {
          context.go('/settings');
        },
        child: Row(
          mainAxisSize: MainAxisSize.min,
          children: [
            LineIcon(LineIconGlyph.arrowL, size: 15, color: fg),
            const SizedBox(width: AppSpacing.x6),
            Text(context.l10n.toolsetBackLink,
                style: TextStyle(
                    color: fg, fontSize: 12.5, fontWeight: FontWeight.w600)),
          ],
        ),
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
    final name = toolset?.name ?? 'Stripe';
    final source = toolset != null
        ? context.l10n.toolsetImportedFrom(toolset!.sourceHost)
        : 'imported from openapi.stripe.com · v2024-10';
    final initials = name.isEmpty
        ? '?'
        : name.length >= 2
            ? name.substring(0, 2)
            : name;
    final (Color badgeColor, String badgeLabel) = switch (toolset?.status) {
      null => (
          c.success,
          context.l10n.toolsetStatusEnabled
        ), // demo body mirrors the prototype
      'active' => (c.success, context.l10n.toolsetStatusEnabled),
      'degraded' => (c.warning, context.l10n.toolsetStatusDegraded),
      _ => (c.error, context.l10n.toolsetStatusBroken),
    };
    return Wrap(
      crossAxisAlignment: WrapCrossAlignment.center,
      spacing: AppSpacing.x14,
      runSpacing: AppSpacing.md,
      children: [
        Container(
          width: 52,
          height: 52,
          decoration: BoxDecoration(
            color: _acc(_stripeAccent, 14),
            borderRadius: BorderRadius.circular(13),
          ),
          alignment: Alignment.center,
          child: Text(initials,
              style: context.monoWith(
                  size: 20, weight: FontWeight.w800, color: _stripeAccent)),
        ),
        ConstrainedBox(
          constraints: const BoxConstraints(minWidth: 180),
          child: Column(
            crossAxisAlignment: CrossAxisAlignment.start,
            mainAxisSize: MainAxisSize.min,
            children: [
              Text(name,
                  style: TextStyle(
                      color: c.textH,
                      fontSize: 24,
                      fontWeight: FontWeight.w800,
                      letterSpacing: -0.4)),
              Text(source, style: context.monoWith(size: 12, color: c.textM)),
            ],
          ),
        ),
        Container(
          padding: const EdgeInsets.symmetric(
              horizontal: AppSpacing.x13, vertical: AppSpacing.x7),
          decoration: BoxDecoration(
            color: _acc(badgeColor, 12),
            borderRadius: BorderRadius.circular(9),
            border: Border.all(color: _acc(badgeColor, 35)),
          ),
          child: Row(
            mainAxisSize: MainAxisSize.min,
            children: [
              Container(
                width: 8,
                height: 8,
                decoration:
                    BoxDecoration(color: badgeColor, shape: BoxShape.circle),
              ),
              const SizedBox(width: AppSpacing.x6),
              Text(badgeLabel,
                  style: TextStyle(
                      color: badgeColor,
                      fontSize: 12,
                      fontWeight: FontWeight.w700)),
            ],
          ),
        ),
        if (!isDemo && toolset!.isDefault) const _DefaultChip(),
        if (isDemo) const _DemoChip(),
      ],
    );
  }
}

/// Marks a platform-curated (admin-set) default toolset — see
/// mcpbridge's authority.go resolver for what this actually grants.
class _DefaultChip extends StatelessWidget {
  const _DefaultChip();

  @override
  Widget build(BuildContext context) {
    final c = context.colors;
    return Container(
      padding: const EdgeInsets.symmetric(
          horizontal: AppSpacing.x10, vertical: AppSpacing.x5),
      decoration: BoxDecoration(
        color: _acc(c.gold, 12),
        borderRadius: BorderRadius.circular(7),
        border: Border.all(color: _acc(c.gold, 35)),
      ),
      child: Text(context.l10n.toolsetDefaultBadge,
          style: context.text.labelSmall!.copyWith(
              color: c.gold, fontWeight: FontWeight.w800, letterSpacing: 1.2)),
    );
  }
}

/// Explicit "this is sample data" marker shown whenever the slug couldn't be
/// resolved against the live registry.
class _DemoChip extends StatelessWidget {
  const _DemoChip();

  @override
  Widget build(BuildContext context) {
    final c = context.colors;
    return Container(
      padding: const EdgeInsets.symmetric(
          horizontal: AppSpacing.x10, vertical: AppSpacing.x5),
      decoration: BoxDecoration(
        color: _acc(c.gold, 12),
        borderRadius: BorderRadius.circular(7),
        border: Border.all(color: _acc(c.gold, 35)),
      ),
      child: Text(context.l10n.toolsetDemoData,
          style: context.text.labelSmall!.copyWith(
              color: c.gold, fontWeight: FontWeight.w800, letterSpacing: 1.2)),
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
    final c = context.colors;
    return Column(
      crossAxisAlignment: CrossAxisAlignment.stretch,
      children: [
        Text(context.l10n.toolsetCallableTools,
            style: TextStyle(
                color: c.textM,
                fontSize: 10.5,
                fontWeight: FontWeight.w700,
                letterSpacing: 1.4)),
        const SizedBox(height: AppSpacing.md),
        if (isDemo)
          // Demo fallback: the prototype's static Stripe tool list.
          for (var i = 0; i < _demoToolsetTools.length; i++) ...[
            if (i > 0) const SizedBox(height: AppSpacing.sm),
            _DemoToolRow(tool: _demoToolsetTools[i]),
          ]
        else if (tools.isEmpty)
          Container(
            padding: const EdgeInsets.all(AppSpacing.lg),
            decoration: BoxDecoration(
              color: c.card,
              borderRadius: BorderRadius.circular(10),
              border: Border.all(color: c.border),
            ),
            child: Text(context.l10n.toolsetNoTools,
                style: context.text.bodySmall!.copyWith(color: c.textM)),
          )
        else
          for (var i = 0; i < tools.length; i++) ...[
            if (i > 0) const SizedBox(height: AppSpacing.sm),
            _ToolRow(
              tool: tools[i],
              // Empty allow-list means "every tool callable" — the same rule
              // mcpbridge's toolEnabled() applies server-side.
              enabled: enabledTools.isEmpty ||
                  enabledTools.contains(tools[i].name),
              onChanged: onToggleTool == null
                  ? null
                  : saving
                      ? null
                      : (v) => onToggleTool!(tools[i].name, v),
            ),
          ],
      ],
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
    final mc = _CallableTools.methodColor(context, tool.httpMethod);
    return Container(
      padding: const EdgeInsets.symmetric(
          horizontal: AppSpacing.x13, vertical: AppSpacing.x11),
      decoration: BoxDecoration(
        color: c.card,
        borderRadius: BorderRadius.circular(10),
        border: Border.all(color: c.border),
      ),
      child: Row(
        children: [
          Container(
            padding: const EdgeInsets.symmetric(
                horizontal: AppSpacing.x7, vertical: AppSpacing.x3),
            decoration: BoxDecoration(
              color: _acc(mc, 16),
              borderRadius: BorderRadius.circular(6),
            ),
            child: Text(tool.httpMethod,
                style: context.monoWith(
                    size: 9, weight: FontWeight.w800, color: mc)),
          ),
          const SizedBox(width: AppSpacing.x11),
          Expanded(
            child: Text(tool.pathTemplate,
                maxLines: 1,
                overflow: TextOverflow.ellipsis,
                style: context.monoWith(size: 12, color: c.textH)),
          ),
          const SizedBox(width: AppSpacing.sm),
          Text(
            switch (tool.status) {
              'pending' => context.l10n.toolsetToolPending,
              'broken' => context.l10n.toolsetToolBroken,
              _ => tool.name,
            },
            maxLines: 1,
            overflow: TextOverflow.ellipsis,
            style: context.text.bodySmall!.copyWith(
                color: switch (tool.status) {
              'pending' => c.warning,
              'broken' => c.error,
              _ => c.textM,
            }),
          ),
          if (onChanged != null) ...[
            const SizedBox(width: AppSpacing.md),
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
  Widget build(BuildContext context) {
    final c = context.colors;
    return Container(
      padding: const EdgeInsets.symmetric(
          horizontal: AppSpacing.x13, vertical: AppSpacing.x11),
      decoration: BoxDecoration(
        color: c.card,
        borderRadius: BorderRadius.circular(10),
        border: Border.all(color: c.border),
      ),
      child: Row(
        children: [
          Container(
            padding: const EdgeInsets.symmetric(
                horizontal: AppSpacing.x7, vertical: AppSpacing.x3),
            decoration: BoxDecoration(
              color: _acc(tool.mc, 16),
              borderRadius: BorderRadius.circular(6),
            ),
            child: Text(tool.method,
                style: context.monoWith(
                    size: 9, weight: FontWeight.w800, color: tool.mc)),
          ),
          const SizedBox(width: AppSpacing.x11),
          Expanded(
            child: Text(tool.path,
                maxLines: 1,
                overflow: TextOverflow.ellipsis,
                style: context.monoWith(size: 12, color: c.textH)),
          ),
          const SizedBox(width: AppSpacing.sm),
          Text(tool.calls, style: TextStyle(color: c.textM, fontSize: 11)),
        ],
      ),
    );
  }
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
  /// the demo body, where both cards are decorative.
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
    final ts = toolset;
    return Column(
      crossAxisAlignment: CrossAxisAlignment.stretch,
      children: [
        if (onResync != null) ...[
          SecondaryButton(
            label: context.l10n.toolsetResync,
            isLoading: resyncing,
            onPressed: resyncing ? null : onResync,
          ),
          const SizedBox(height: AppSpacing.lg),
        ],
        // Platform-default toggle (v3.85, admin-only) — reuses the same
        // reactive admin probe as the AI Configuration tab
        // (/api/v1/ai-config 403s for non-admins) rather than a new endpoint.
        if (!isDemo && ts != null && showAdminConfig)
          Column(
            crossAxisAlignment: CrossAxisAlignment.stretch,
            children: [
              Container(
                padding: const EdgeInsets.all(AppSpacing.lg),
                decoration: BoxDecoration(
                  color: c.card,
                  borderRadius: BorderRadius.circular(12),
                  border: Border.all(color: c.border),
                ),
                child: Row(
                  children: [
                    Expanded(
                      child: Column(
                        crossAxisAlignment: CrossAxisAlignment.start,
                        children: [
                          Text(context.l10n.toolsetSetDefaultLabel,
                              style: context.text.labelMedium?.copyWith(
                                  color: c.textH, fontWeight: FontWeight.w700)),
                          const SizedBox(height: AppSpacing.x4),
                          Text(context.l10n.toolsetSetDefaultHint,
                              style: context.text.labelSmall
                                  ?.copyWith(color: c.textM)),
                        ],
                      ),
                    ),
                    const SizedBox(width: AppSpacing.md),
                    ToggleSwitch(
                      value: ts.isDefault,
                      semanticLabel: context.l10n.toolsetSetDefaultLabel,
                      onChanged: (v) => _setDefault(context, v),
                    ),
                  ],
                ),
              ),
              const SizedBox(height: AppSpacing.lg),
            ],
          ),
        // Quota card — live limits (usage aggregation is owner-only via
        // /toolsets/:slug/metrics and not shown here); demo keeps the
        // prototype's illustrative bars.
        Container(
          padding: const EdgeInsets.all(AppSpacing.lg),
          decoration: BoxDecoration(
            color: c.card,
            borderRadius: BorderRadius.circular(12),
            border: Border.all(color: c.border),
          ),
          child: Column(
            crossAxisAlignment: CrossAxisAlignment.stretch,
            children: [
              Row(
                children: [
                  Expanded(
                    child: Text(context.l10n.toolsetQuota,
                        style: TextStyle(
                            color: c.textM,
                            fontSize: 10.5,
                            fontWeight: FontWeight.w700,
                            letterSpacing: 1.2)),
                  ),
                  if (!isDemo)
                    TextLinkButton(
                      label: context.l10n.toolsetQuotaEdit,
                      onPressed: () => _editQuota(context),
                    ),
                ],
              ),
              const SizedBox(height: AppSpacing.md),
              if (isDemo) ...[
                _QuotaLine(
                    label: context.l10n.toolsetQuotaDaily,
                    value: '1,240 / 5,000⚡',
                    pct: 25,
                    color: c.info),
                const SizedBox(height: AppSpacing.x14),
                _QuotaLine(
                    label: context.l10n.toolsetQuotaMonthly,
                    value: '38k / 100k⚡',
                    pct: 38,
                    color: c.gold),
              ] else ...[
                _KvLine(
                    label: context.l10n.toolsetDailyLimit,
                    value: _quota(context, ts!.dailyCreditQuota)),
                const SizedBox(height: AppSpacing.x10),
                _KvLine(
                    label: context.l10n.toolsetMonthlyLimit,
                    value: _quota(context, ts.monthlyCreditQuota)),
                const SizedBox(height: AppSpacing.x10),
                _KvLine(
                    label: context.l10n.toolsetSpendPerCall,
                    value: '${ts.spendCost}⚡'),
              ],
            ],
          ),
        ),
        const SizedBox(height: AppSpacing.lg),
        // Credentials card.
        Container(
          padding: const EdgeInsets.all(AppSpacing.lg),
          decoration: BoxDecoration(
            color: c.card,
            borderRadius: BorderRadius.circular(12),
            border: Border.all(color: c.border),
          ),
          child: Column(
            crossAxisAlignment: CrossAxisAlignment.stretch,
            children: [
              Row(
                children: [
                  Expanded(
                    child: Text(context.l10n.toolsetCredentials,
                        style: TextStyle(
                            color: c.textM,
                            fontSize: 10.5,
                            fontWeight: FontWeight.w700,
                            letterSpacing: 1.2)),
                  ),
                  if (!isDemo)
                    TextLinkButton(
                      label: context.l10n.toolsetCredentialEdit,
                      onPressed: () => _editCredential(context),
                    ),
                ],
              ),
              const SizedBox(height: AppSpacing.x10),
              _credentialRow(context),
            ],
          ),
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
    return Container(
      padding: const EdgeInsets.symmetric(
          horizontal: AppSpacing.md, vertical: AppSpacing.x10),
      decoration: BoxDecoration(
        color: c.bg,
        borderRadius: BorderRadius.circular(9),
        border: Border.all(color: c.border),
      ),
      child: Row(
        children: [
          LineIcon(hasCredential ? LineIconGlyph.check : LineIconGlyph.shield,
              size: 16, color: hasCredential ? c.success : c.textM),
          const SizedBox(width: AppSpacing.x10),
          Expanded(
            child:
                Text(label, style: context.monoWith(size: 12, color: c.textM)),
          ),
          const SizedBox(width: AppSpacing.sm),
          Text(
              hasCredential
                  ? context.l10n.toolsetCredStored
                  : context.l10n.toolsetCredNone,
              style: context.text.labelSmall!.copyWith(
                  color: hasCredential ? c.success : c.textM,
                  fontWeight: FontWeight.w700)),
        ],
      ),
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
  late final _daily = TextEditingController(
      text: '${widget.toolset.dailyCreditQuota}');
  late final _monthly = TextEditingController(
      text: '${widget.toolset.monthlyCreditQuota}');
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
                    child:
                        Text(context.l10n.toolsetCredentialLocationHeader)),
                DropdownMenuItem(
                    value: 'query',
                    child:
                        Text(context.l10n.toolsetCredentialLocationQuery)),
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

class _KvLine extends StatelessWidget {
  final String label;
  final String value;
  const _KvLine({required this.label, required this.value});

  @override
  Widget build(BuildContext context) {
    final c = context.colors;
    return Row(
      children: [
        Text(label, style: TextStyle(color: c.textM, fontSize: 12)),
        const Spacer(),
        Text(value, style: context.monoWith(size: 12, color: c.textB)),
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
            Text(label, style: TextStyle(color: c.textM, fontSize: 12)),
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
