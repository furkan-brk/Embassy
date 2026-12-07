// "Tools & authority" card — Card Editor's agent↔toolset grant surface. Lists
// every toolset this wallet can already see (owned + published) with a toggle
// that grants/revokes this specific agent's access to it; a grant can only
// narrow a toolset's own tool list, never widen it (mcpbridge enforces the
// same rule server-side — this UI mirrors it, it doesn't police it).
//
// Self-contained (own loading/error/saving state) so it drops into any screen
// that owns an agent id, matching the styling of the surrounding
// card_editor_screen.dart cards (_cardBox/_fieldLabel) without importing its
// private widgets.

import 'package:agent_tale_core/agent_tale_core.dart';
import 'package:agent_tale_embassy_ui/model/agent_grant_model.dart';
import 'package:agent_tale_embassy_ui/service/api/toolset_api.dart';
import 'package:flutter/material.dart';

class AgentToolGrantsCard extends StatefulWidget {
  final int agentId;

  /// Fires after a grant was successfully created, toggled or narrowed, so a
  /// host showing a summary of this agent's toolsets (agent detail's TOOLS
  /// section) can refresh it.
  final VoidCallback? onChanged;
  const AgentToolGrantsCard({super.key, required this.agentId, this.onChanged});

  @override
  State<AgentToolGrantsCard> createState() => _AgentToolGrantsCardState();
}

class _AgentToolGrantsCardState extends State<AgentToolGrantsCard> {
  bool _loading = true;
  List<ToolSetModel> _visible = const [];
  // Keyed by toolset slug — the shape the grant endpoints address by.
  Map<String, AgentToolGrantModel> _grants = const {};
  final Set<String> _busySlugs = <String>{};

  @override
  void initState() {
    super.initState();
    _load();
  }

  // Both calls below fail soft to an empty list on any network/HTTP error
  // (see ApiService.getToolSets / listAgentGrants) — there is no distinct
  // "load failed" signal to surface, so an empty result renders the same
  // empty state as "you have no visible toolsets yet".
  Future<void> _load() async {
    setState(() => _loading = true);
    final results = await Future.wait([
      ApiService.instance.getToolSets(),
      ApiService.instance.listAgentGrants(widget.agentId),
    ]);
    if (!mounted) return;
    final visible = results[0] as List<ToolSetModel>;
    final grants = results[1] as List<AgentToolGrantModel>;
    setState(() {
      _loading = false;
      _visible = visible;
      _grants = {for (final g in grants) g.toolSetSlug: g};
    });
  }

  /// A platform-default toolset (v3.85) is usable by every agent with no
  /// grant row at all — see mcpbridge's authority.go resolver. An explicit
  /// row (either direction) always wins over that implicit default.
  bool _granted(ToolSetModel ts) => _grants[ts.slug]?.enabled ?? ts.isDefault;

  Future<void> _setGranted(ToolSetModel ts, bool on) async {
    if (_busySlugs.contains(ts.slug)) return;
    setState(() => _busySlugs.add(ts.slug));
    bool ok;
    final existing = _grants[ts.slug];
    if (on) {
      // Upserts an enabled grant — also how a default toolset's earlier
      // explicit opt-out is undone (a fresh row simply reads enabled:true).
      final res =
          await ApiService.instance.createAgentGrant(widget.agentId, ts.slug);
      ok = res.grant != null;
      if (ok) _grants = {..._grants, ts.slug: res.grant!};
    } else if (existing != null) {
      // A row already exists (default or not) — flip it off in place rather
      // than deleting, so any narrowed enabledTools list survives the toggle
      // and, for a default toolset, the opt-out stays recorded.
      ok = await ApiService.instance
          .updateAgentGrant(widget.agentId, ts.slug, enabled: false);
      if (ok) {
        _grants = {
          ..._grants,
          ts.slug: AgentToolGrantModel(
            id: existing.id,
            agentId: existing.agentId,
            toolSetId: existing.toolSetId,
            toolSetSlug: existing.toolSetSlug,
            enabledTools: existing.enabledTools,
            enabled: false,
          ),
        };
      }
    } else if (ts.isDefault) {
      // Implicitly on with no row yet — opting out requires materialising
      // one: create (always enabled:true), then flip it off.
      final created =
          await ApiService.instance.createAgentGrant(widget.agentId, ts.slug);
      ok = created.grant != null;
      if (ok) {
        ok = await ApiService.instance
            .updateAgentGrant(widget.agentId, ts.slug, enabled: false);
      }
      if (ok) {
        _grants = {
          ..._grants,
          ts.slug: AgentToolGrantModel(
            id: created.grant!.id,
            agentId: created.grant!.agentId,
            toolSetId: created.grant!.toolSetId,
            toolSetSlug: created.grant!.toolSetSlug,
            enabledTools: created.grant!.enabledTools,
            enabled: false,
          ),
        };
      }
    } else {
      // Non-default with no row — already off, nothing to do.
      ok = true;
    }
    if (!mounted) return;
    setState(() => _busySlugs.remove(ts.slug));
    if (ok) widget.onChanged?.call();
    if (!ok && mounted) {
      final msg = on
          ? context.l10n.cardEditorToolsGrantFailed
          : context.l10n.cardEditorToolsUpdateFailed;
      AppSnackBar.error(context, msg);
    }
  }

  Future<void> _manageTools(ToolSetModel ts) async {
    final result = await ApiService.instance.getToolSet(ts.slug);
    if (!mounted) return;
    if (!result.ok || result.toolset == null) {
      AppSnackBar.error(context, context.l10n.cardEditorToolsUpdateFailed);
      return;
    }
    final detail = result;
    final grant = _grants[ts.slug];
    // Empty selection means "every tool the toolset itself allows" — start
    // from that so opening the dialog without touching anything is a no-op.
    final selected = <String>{
      if (grant != null && grant.enabledTools.isNotEmpty)
        ...grant.enabledTools
      else
        ...detail.tools.map((t) => t.name),
    };
    if (!mounted) return;
    final saved = await showAppDialog<bool>(
      context: context,
      builder: (dialogCtx) => StatefulBuilder(
        builder: (dialogCtx, setDialogState) => AppDialog(
          title: dialogCtx.l10n.cardEditorToolsManageTitle(ts.name),
          content: detail.tools.isEmpty
              ? Text(dialogCtx.l10n.cardEditorToolsManageEmpty)
              : ConstrainedBox(
                  constraints: const BoxConstraints(
                    maxHeight: AppSizing.inlinePickListMax,
                  ),
                  child: ListView(
                    shrinkWrap: true,
                    children: [
                      for (final tool in detail.tools)
                        CheckboxListTile(
                          dense: true,
                          contentPadding: EdgeInsets.zero,
                          controlAffinity: ListTileControlAffinity.leading,
                          value: selected.contains(tool.name),
                          onChanged: (v) => setDialogState(
                            () => v == true
                                ? selected.add(tool.name)
                                : selected.remove(tool.name),
                          ),
                          title: Text(
                            tool.name,
                            style: dialogCtx.monoWith(
                              size: 12,
                              color: dialogCtx.colors.textH,
                            ),
                          ),
                        ),
                    ],
                  ),
                ),
          actions: [
            DialogAction(
              label: dialogCtx.l10n.cardEditorToolsManageCancel,
              onPressed: () => Navigator.of(dialogCtx).pop(false),
            ),
            DialogAction(
              label: dialogCtx.l10n.cardEditorToolsManageSave,
              isPrimary: true,
              onPressed: () => Navigator.of(dialogCtx).pop(true),
            ),
          ],
        ),
      ),
    );
    if (saved != true || !mounted) return;
    // Selecting every tool is equivalent to "no narrowing" — send an empty
    // list rather than a full enumeration so a later tool added upstream
    // isn't silently excluded from an agent that was meant to see "all of
    // them".
    final allNames = detail.tools.map((t) => t.name).toSet();
    final toSend = selected.length == allNames.length && allNames.isNotEmpty
        ? <String>[]
        : selected.toList();
    final ok = await ApiService.instance
        .updateAgentGrant(widget.agentId, ts.slug, enabledTools: toSend);
    if (!mounted) return;
    if (ok) {
      final existing = _grants[ts.slug];
      if (existing != null) {
        setState(
          () => _grants = {
            ..._grants,
            ts.slug: AgentToolGrantModel(
              id: existing.id,
              agentId: existing.agentId,
              toolSetId: existing.toolSetId,
              toolSetSlug: existing.toolSetSlug,
              enabledTools: toSend,
              enabled: existing.enabled,
            ),
          },
        );
      }
      widget.onChanged?.call();
    } else {
      AppSnackBar.error(context, context.l10n.cardEditorToolsUpdateFailed);
    }
  }

  @override
  Widget build(BuildContext context) {
    final col = context.colors;
    return Container(
      padding: const EdgeInsets.all(AppSpacing.lg),
      decoration: BoxDecoration(
        color: col.card,
        borderRadius: BorderRadius.circular(AppRadius.lg),
        border: Border.all(color: col.border),
      ),
      child: Column(
        crossAxisAlignment: CrossAxisAlignment.start,
        children: [
          Text(
            context.l10n.cardEditorToolsTitle,
            style: context.text.labelSmall!.copyWith(
              color: col.textM,
              fontWeight: FontWeight.w700,
              letterSpacing: 1.2,
            ),
          ),
          const Gap(AppSpacing.x6),
          Text(
            context.l10n.cardEditorToolsSubtitle,
            style:
                context.text.bodySmall!.copyWith(color: col.textM, height: 1.4),
          ),
          const Gap(AppSpacing.md),
          _body(context),
        ],
      ),
    );
  }

  Widget _body(BuildContext context) {
    final col = context.colors;
    if (_loading) {
      return Padding(
        padding: const EdgeInsets.symmetric(vertical: AppSpacing.lg),
        child: Center(
          child: Text(
            context.l10n.cardEditorToolsLoading,
            style: context.text.bodySmall!.copyWith(color: col.textM),
          ),
        ),
      );
    }
    if (_visible.isEmpty) {
      return Text(
        context.l10n.cardEditorToolsEmpty,
        style: context.text.bodySmall!.copyWith(color: col.textM),
      );
    }
    return Column(
      children: [
        for (final ts in _visible) _row(context, ts),
      ],
    );
  }

  Widget _row(BuildContext context, ToolSetModel ts) {
    final col = context.colors;
    final on = _granted(ts);
    final grant = _grants[ts.slug];
    final subtitle = !on
        ? null
        : (grant == null || grant.enabledTools.isEmpty)
            ? context.l10n.cardEditorToolsAllEnabled
            : context.l10n
                .cardEditorToolsCountEnabled(grant.enabledTools.length);
    final busy = _busySlugs.contains(ts.slug);
    return Container(
      margin: const EdgeInsets.only(bottom: AppSpacing.x8),
      padding: const EdgeInsets.symmetric(
        horizontal: AppSpacing.md,
        vertical: AppSpacing.x10,
      ),
      decoration: BoxDecoration(
        color: col.bg,
        borderRadius: BorderRadius.circular(AppRadius.sm),
        border: Border.all(color: col.border2),
      ),
      child: Row(
        children: [
          Expanded(
            child: Column(
              crossAxisAlignment: CrossAxisAlignment.start,
              children: [
                Row(
                  mainAxisSize: MainAxisSize.min,
                  children: [
                    Flexible(
                      child: Text(
                        ts.name,
                        overflow: TextOverflow.ellipsis,
                        style: context.text.labelMedium!.copyWith(
                          color: col.textH,
                          fontWeight: FontWeight.w600,
                        ),
                      ),
                    ),
                    if (ts.isDefault) ...[
                      const SizedBox(width: AppSpacing.x6),
                      Text(
                        context.l10n.toolsetDefaultBadge,
                        style: context.text.labelSmall?.copyWith(
                          color: col.gold,
                          fontWeight: FontWeight.w800,
                        ),
                      ),
                    ],
                  ],
                ),
                if (subtitle != null)
                  Text(
                    subtitle,
                    style: context.text.bodySmall!.copyWith(color: col.textM),
                  ),
              ],
            ),
          ),
          if (on && ts.isNativeMcp) ...[
            TextLinkButton(
              label: context.l10n.cardEditorToolsManage,
              onPressed: busy ? null : () => _manageTools(ts),
            ),
            const Gap(AppSpacing.x10),
          ],
          ToggleSwitch(
            value: on,
            semanticLabel: context.l10n.cardEditorToolsGrantSemantic(ts.name),
            onChanged: busy ? null : (v) => _setGranted(ts, v),
          ),
        ],
      ),
    );
  }
}
