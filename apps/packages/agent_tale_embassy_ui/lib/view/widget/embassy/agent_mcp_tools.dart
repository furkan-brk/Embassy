// lib/view/widget/store/agent_mcp_tools.dart — creator-only half of the agent
// detail page's TOOLS section. The free-text `agent.tools` chips (AI-generated
// labels) stay for everyone; for the agent's creator this adds the MCP
// toolsets the agent is actually granted (GET /toolsets?agent_id=N) as chips
// with an "MCP" marker, plus an inline "Add tool" / "Manage tools" action that
// expands the shared [AgentToolGrantsCard] (the Card Editor's grant surface).
//
// Self-contained: own loading / empty / error state, quiet inline text rather
// than spinners so the detail page doesn't flash while it loads.

import 'package:flutter/material.dart';

import 'package:agent_tale_core/agent_tale_core.dart';
import 'package:agent_tale_embassy_ui/service/api/toolset_api.dart';
import 'package:agent_tale_embassy_ui/view/widget/embassy/agent_tool_grants_card.dart';

class AgentMcpTools extends StatefulWidget {
  final int agentId;

  /// The agent's archetype accent — tints the MCP marker like the rest of
  /// the detail page's section chrome.
  final Color accent;
  const AgentMcpTools({super.key, required this.agentId, required this.accent});

  @override
  State<AgentMcpTools> createState() => _AgentMcpToolsState();
}

class _AgentMcpToolsState extends State<AgentMcpTools> {
  bool _loading = true;
  bool _failed = false;
  List<ToolSetModel> _toolsets = const [];
  bool _expanded = false;

  /// Monotonic request id — a slow earlier fetch must not overwrite the
  /// result of a later one (grant toggles can fire refreshes back to back).
  int _req = 0;

  @override
  void initState() {
    super.initState();
    _fetch(initial: true);
  }

  /// [initial] shows the loading line; a refresh after a grant change keeps
  /// the current chips on screen until the new list arrives.
  Future<void> _fetch({bool initial = false}) async {
    final req = ++_req;
    if (initial) {
      setState(() {
        _loading = true;
        _failed = false;
      });
    }
    final res = await ApiService.instance.getToolSetsForAgent(widget.agentId);
    if (!mounted || req != _req) return;
    setState(() {
      _loading = false;
      // A failed background refresh keeps the last good list.
      if (res.ok) {
        _toolsets = res.toolsets;
        _failed = false;
      } else if (initial) {
        _failed = true;
      }
    });
  }

  void _toggle() => setState(() => _expanded = !_expanded);

  @override
  Widget build(BuildContext context) {
    final l10n = context.l10n;
    final c = context.colors;
    final muted = context.text.bodySmall!.copyWith(color: c.textM);

    final Widget summary;
    if (_loading) {
      summary = Text(l10n.agentDetailToolsLoading, style: muted);
    } else if (_failed) {
      summary = Wrap(
        crossAxisAlignment: WrapCrossAlignment.center,
        spacing: AppSpacing.x8,
        children: [
          Text(l10n.agentDetailToolsLoadFailed, style: muted),
          TextLinkButton(
            label: l10n.agentDetailToolsRetry,
            icon: Icons.refresh_rounded,
            onPressed: () => _fetch(initial: true),
          ),
        ],
      );
    } else {
      summary = Wrap(
        spacing: AppSpacing.x7,
        runSpacing: AppSpacing.x7,
        crossAxisAlignment: WrapCrossAlignment.center,
        children: [
          if (_toolsets.isEmpty)
            Text(l10n.agentDetailToolsNone, style: muted)
          else
            for (final ts in _toolsets)
              _McpChip(toolset: ts, accent: widget.accent),
          TextLinkButton(
            label: _expanded
                ? l10n.agentDetailToolsDone
                : _toolsets.isEmpty
                    ? l10n.agentDetailToolsAdd
                    : l10n.agentDetailToolsManage,
            icon: _expanded
                ? Icons.expand_less_rounded
                : _toolsets.isEmpty
                    ? Icons.add_rounded
                    : Icons.tune_rounded,
            color: widget.accent,
            onPressed: _toggle,
          ),
        ],
      );
    }

    return Column(
      crossAxisAlignment: CrossAxisAlignment.stretch,
      mainAxisSize: MainAxisSize.min,
      children: [
        Align(alignment: Alignment.centerLeft, child: summary),
        AppContentSwitcher(
          animateSize: true,
          child: _expanded && !_loading && !_failed
              ? Padding(
                  key: const ValueKey('mcp-grants-open'),
                  padding: const EdgeInsets.only(top: AppSpacing.x10),
                  child: AgentToolGrantsCard(
                    agentId: widget.agentId,
                    onChanged: _fetch,
                  ),
                )
              : const SizedBox.shrink(key: ValueKey('mcp-grants-closed')),
        ),
      ],
    );
  }
}

/// A granted MCP toolset — the free-text tool chip's shape with an accent
/// border and a small "MCP" marker so it reads as a real, callable binding.
class _McpChip extends StatelessWidget {
  final ToolSetModel toolset;
  final Color accent;
  const _McpChip({required this.toolset, required this.accent});

  @override
  Widget build(BuildContext context) {
    final c = context.colors;
    final badge = context.l10n.agentDetailToolsMcpBadge;
    return Tooltip(
      message: context.l10n.agentDetailToolsMcpTooltip(toolset.slug),
      child: Semantics(
        label: '$badge ${toolset.name}',
        excludeSemantics: true,
        child: Container(
          padding: const EdgeInsets.symmetric(
              horizontal: AppSpacing.x11, vertical: AppSpacing.x6),
          decoration: BoxDecoration(
            color: Color.alphaBlend(accent.withValues(alpha: 0.08), c.card),
            borderRadius: BorderRadius.circular(8),
            border: Border.all(color: accent.withValues(alpha: 0.45)),
          ),
          child: Row(
            mainAxisSize: MainAxisSize.min,
            children: [
              Text(badge,
                  style: context.monoWith(
                      size: 9.5, weight: FontWeight.w800, color: accent)),
              const Gap(AppSpacing.x6),
              Flexible(
                child: Text(toolset.name,
                    maxLines: 1,
                    overflow: TextOverflow.ellipsis,
                    style: context.monoWith(size: 12, color: c.textB)),
              ),
            ],
          ),
        ),
      ),
    );
  }
}
