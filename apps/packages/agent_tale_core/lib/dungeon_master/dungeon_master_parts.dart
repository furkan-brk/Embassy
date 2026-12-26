// Dungeon Master's presentational pieces. Deliberately outside
// screen/guild/dungeon_master_screen.dart: that file reaches ApiService →
// package:web and cannot be loaded in a widget test, while everything here is
// data + callbacks and therefore testable.
//
// Design: docs/urun/tasarim/redesign-2026-07/dungeon-master.html — a 248px session
// rail, a 60px title bar, and one scrolling body that swaps between the input,
// thinking and result phases.

import 'dart:async';
import 'dart:math' show max, min;

import 'package:agent_tale_core/agent_tale_core.dart';
import 'package:agent_tale_core/dungeon_master/guild_markdown_parser.dart';
import 'package:agent_tale_core/dungeon_master/guild_session_model.dart';
import 'package:agent_tale_core/dungeon_master/guild_suggestion_model.dart';
import 'package:agent_tale_core/dungeon_master/mention_filter.dart';
import 'package:agent_tale_core/widgets/app_pressable.dart';
import 'package:flutter/material.dart';
import 'package:flutter/services.dart';

/// Session rail width from the spec.
const double kGmRailWidth = 248;

/// Shared container width for Phase 1's example-chip grid and pinned goal
/// composer, so the two sit flush with the same left/right edges instead of
/// the composer reading narrower and off-center underneath the wider chips.
const double kGmInputContainerWidth = 820;

Color _accentFor(String characterType) =>
    characterTypeFromString(characterType).accentColor;

String _archetypeLabel(String characterType) =>
    characterTypeFromString(characterType).displayName.toUpperCase();

// ═══════════════════════ SHELL & MODES ═══════════════════════

/// Modes for the Dungeon Master conversational workspace.
enum GmWorkspaceMode {
  /// Conversational view: empty prompt or active transcript + composer.
  chat,

  /// Structured view: active project context, proposed team roster, plan details.
  work,
}

/// Title bar above every phase: gold master glyph, the product name, centered
/// segmented mode toggle (Sohbet / Çalışma), project indicator, and the active
/// session's title as a suffix.
class GmTitleBar extends StatelessWidget {
  final String? sessionTitle;

  /// Narrow-only: opens the session history sheet (the rail is hidden there).
  final VoidCallback? onHistory;
  final VoidCallback? onBack;

  /// Current workspace mode (Chat vs Work).
  final GmWorkspaceMode mode;

  /// Called when the user selects a different workspace mode.
  final ValueChanged<GmWorkspaceMode>? onModeChanged;

  /// True when the session navigation rail is collapsed.
  final bool sidebarCollapsed;

  /// Called when the user taps the button to expand the sidebar.
  final VoidCallback? onToggleSidebar;

  /// Active project context, if scoped.
  final DungeonMasterProject? activeProject;

  /// Called to clear the active project filter/scope.
  final VoidCallback? onClearProject;

  /// Called to export the active session transcript and plan as a markdown file.
  final VoidCallback? onExportMarkdown;

  const GmTitleBar({
    super.key,
    this.sessionTitle,
    this.onHistory,
    this.onBack,
    this.mode = GmWorkspaceMode.chat,
    this.onModeChanged,
    this.sidebarCollapsed = false,
    this.onToggleSidebar,
    this.activeProject,
    this.onClearProject,
    this.onExportMarkdown,
  });

  @override
  Widget build(BuildContext context) {
    final c = context.colors;
    return LayoutBuilder(
      builder: (context, constraints) {
        // Larger text needs the same room as a narrower bar.
        final width =
            constraints.maxWidth / MediaQuery.textScalerOf(context).scale(1);
        final isCompact = width < 640;
        final isUltraNarrow = width < 420;
        return Container(
          height: 60,
          padding: EdgeInsets.symmetric(
            horizontal: isCompact ? AppSpacing.x10 : AppSpacing.x16,
          ),
          decoration: BoxDecoration(
            border: Border(bottom: BorderSide(color: c.hairline)),
          ),
          child: Row(
            children: [
              if (onBack != null) ...[
                Semantics(
                  button: true,
                  label: MaterialLocalizations.of(context).backButtonTooltip,
                  child: AppIconButton(
                    onPressed: onBack,
                    icon: LineIconGlyph.arrowL,
                    tooltip: context.l10n.commonBack,
                  ),
                ),
                const Gap(AppSpacing.x6),
              ],
              if (sidebarCollapsed && onToggleSidebar != null) ...[
                Semantics(
                  button: true,
                  label: context.l10n.gmSidebarExpand,
                  child: AppIconButton(
                    onPressed: onToggleSidebar,
                    icon: LineIconGlyph.sidebarLeft,
                    tooltip: context.l10n.gmSidebarExpand,
                  ),
                ),
                const Gap(AppSpacing.x8),
              ],
              const DungeonMasterMark.plain(),
              const Gap(AppSpacing.x8),
              if (!isUltraNarrow || onModeChanged == null)
                Expanded(
                  child: Row(
                    children: [
                      Flexible(
                        child: Text(
                          context.l10n.dungeonMasterTitle,
                          maxLines: 1,
                          overflow: TextOverflow.ellipsis,
                          style: context.text.titleLarge!.copyWith(
                            color: c.textH,
                            fontWeight: FontWeight.w700,
                          ),
                        ),
                      ),
                      if (!isCompact &&
                          sessionTitle != null &&
                          sessionTitle!.isNotEmpty) ...[
                        const Gap(AppSpacing.x8),
                        Flexible(
                          child: Text(
                            context.l10n.gmTitleSuffix(sessionTitle!),
                            maxLines: 1,
                            overflow: TextOverflow.ellipsis,
                            style: context.text.bodyMedium!
                                .copyWith(color: c.textM),
                          ),
                        ),
                      ],
                      if (!isCompact && activeProject != null) ...[
                        const Gap(AppSpacing.x10),
                        _ActiveProjectBadge(
                          project: activeProject!,
                          onClear: onClearProject,
                        ),
                      ],
                    ],
                  ),
                ),
              if (onModeChanged != null) ...[
                // A phone has no room for the title: the toggle takes it, and
                // shrinks when longer labels or larger text still do not fit.
                if (isUltraNarrow)
                  Expanded(
                    child: FittedBox(
                      fit: BoxFit.scaleDown,
                      alignment: AlignmentDirectional.centerEnd,
                      child: _ModeToggle(mode: mode, onChanged: onModeChanged!),
                    ),
                  )
                else
                  _ModeToggle(mode: mode, onChanged: onModeChanged!),
                const Gap(AppSpacing.x8),
              ],
              if (onExportMarkdown != null) ...[
                Semantics(
                  button: true,
                  label: context.l10n.gmExportMarkdown,
                  child: AppIconButton(
                    onPressed: onExportMarkdown,
                    icon: LineIconGlyph.download,
                    tooltip: context.l10n.gmExportMarkdown,
                  ),
                ),
                const Gap(AppSpacing.x8),
              ],
              if (onHistory != null)
                Semantics(
                  button: true,
                  label: context.l10n.dungeonMasterSessionsHistory,
                  child: AppIconButton(
                    onPressed: onHistory,
                    icon: LineIconGlyph.history,
                    tooltip: context.l10n.dungeonMasterSessionsHistory,
                  ),
                ),
            ],
          ),
        );
      },
    );
  }
}

class _ActiveProjectBadge extends StatelessWidget {
  final DungeonMasterProject project;
  final VoidCallback? onClear;

  const _ActiveProjectBadge({required this.project, this.onClear});

  @override
  Widget build(BuildContext context) {
    final c = context.colors;
    return Container(
      padding: const EdgeInsets.symmetric(
        horizontal: AppSpacing.x8,
        vertical: AppSpacing.x4,
      ),
      decoration: BoxDecoration(
        color: c.card2,
        borderRadius: BorderRadius.circular(AppRadius.sm),
        border: Border.all(color: c.border2),
      ),
      child: Row(
        mainAxisSize: MainAxisSize.min,
        children: [
          LineIcon(LineIconGlyph.folder, size: 13, color: c.gold),
          const Gap(AppSpacing.x6),
          ConstrainedBox(
            constraints: const BoxConstraints(maxWidth: 130),
            child: Text(
              project.name,
              maxLines: 1,
              overflow: TextOverflow.ellipsis,
              style: context.text.bodySmall!.copyWith(
                color: c.textH,
                fontWeight: FontWeight.w600,
              ),
            ),
          ),
          if (onClear != null) ...[
            const Gap(AppSpacing.x4),
            Semantics(
              button: true,
              label: context.l10n.gmClearProjectFilter,
              child: InkWell(
                onTap: onClear,
                borderRadius: BorderRadius.circular(AppRadius.xs),
                child: Padding(
                  padding: const EdgeInsets.all(2),
                  child:
                      LineIcon(LineIconGlyph.close, size: 12, color: c.textM),
                ),
              ),
            ),
          ],
        ],
      ),
    );
  }
}

class _ModeToggle extends StatelessWidget {
  final GmWorkspaceMode mode;
  final ValueChanged<GmWorkspaceMode> onChanged;

  const _ModeToggle({required this.mode, required this.onChanged});

  @override
  Widget build(BuildContext context) {
    final c = context.colors;
    return Container(
      height: 36,
      padding: const EdgeInsets.all(2),
      decoration: BoxDecoration(
        color: c.card2,
        borderRadius: BorderRadius.circular(AppRadius.pill),
        border: Border.all(color: c.border2),
      ),
      child: Row(
        mainAxisSize: MainAxisSize.min,
        children: [
          _ModePill(
            label: context.l10n.gmChatMode,
            icon: LineIconGlyph.chat,
            selected: mode == GmWorkspaceMode.chat,
            onTap: () => onChanged(GmWorkspaceMode.chat),
          ),
          _ModePill(
            label: context.l10n.gmWorkMode,
            icon: LineIconGlyph.network,
            selected: mode == GmWorkspaceMode.work,
            onTap: () => onChanged(GmWorkspaceMode.work),
          ),
        ],
      ),
    );
  }
}

class _ModePill extends StatelessWidget {
  final String label;
  final LineIconGlyph icon;
  final bool selected;
  final VoidCallback onTap;

  const _ModePill({
    required this.label,
    required this.icon,
    required this.selected,
    required this.onTap,
  });

  @override
  Widget build(BuildContext context) {
    final c = context.colors;
    return Semantics(
      button: true,
      selected: selected,
      label: label,
      child: InkWell(
        onTap: onTap,
        borderRadius: BorderRadius.circular(AppRadius.pill),
        child: AnimatedContainer(
          duration: AppAnimations.hoverDuration,
          padding: const EdgeInsets.symmetric(
            horizontal: AppSpacing.x14,
            vertical: AppSpacing.x4,
          ),
          decoration: BoxDecoration(
            color: selected ? c.elevated : AppColors.transparent,
            borderRadius: BorderRadius.circular(AppRadius.pill),
            border: Border.all(
              color: selected
                  ? c.gold.withValues(alpha: 0.5)
                  : AppColors.transparent,
            ),
          ),
          child: Row(
            mainAxisSize: MainAxisSize.min,
            children: [
              LineIcon(icon, size: 14, color: selected ? c.gold : c.textM),
              const Gap(AppSpacing.x6),
              Text(
                label,
                style: context.text.labelMedium!.copyWith(
                  color: selected ? c.textH : c.textM,
                  fontWeight: selected ? FontWeight.w600 : FontWeight.w500,
                ),
              ),
            ],
          ),
        ),
      ),
    );
  }
}

// ═══════════════════════ SESSION RAIL ═══════════════════════

class GmSessionRail extends StatefulWidget {
  final List<GuildSessionListItem> sessions;
  final List<DungeonMasterProject> projects;
  final int? activeId;
  final int? selectedProjectId;
  final bool collapsed;
  final VoidCallback? onToggleCollapse;
  final ValueChanged<int> onOpen;
  final VoidCallback onNew;
  final ValueChanged<GuildSessionListItem>? onTogglePin;
  final ValueChanged<GuildSessionListItem>? onRename;
  final ValueChanged<GuildSessionListItem>? onDelete;
  final ValueChanged<GuildSessionListItem>? onMoveToProject;
  final ValueChanged<String>? onSearchChanged;
  final ValueChanged<int?>? onSelectProject;
  final VoidCallback? onCreateProject;
  final ValueChanged<DungeonMasterProject>? onEditProject;
  final ValueChanged<DungeonMasterProject>? onDeleteProject;

  const GmSessionRail({
    super.key,
    required this.sessions,
    required this.activeId,
    required this.onOpen,
    required this.onNew,
    this.projects = const [],
    this.selectedProjectId,
    this.collapsed = false,
    this.onToggleCollapse,
    this.onTogglePin,
    this.onRename,
    this.onDelete,
    this.onMoveToProject,
    this.onSearchChanged,
    this.onSelectProject,
    this.onCreateProject,
    this.onEditProject,
    this.onDeleteProject,
  });

  @override
  State<GmSessionRail> createState() => _GmSessionRailState();
}

class _GmSessionRailState extends State<GmSessionRail> {
  final _searchCtrl = TextEditingController();
  String _query = '';
  bool _pinnedExpanded = true;
  bool _projectsExpanded = true;
  bool _recentsExpanded = true;

  @override
  void dispose() {
    _searchCtrl.dispose();
    super.dispose();
  }

  @override
  Widget build(BuildContext context) {
    if (widget.collapsed) {
      return const SizedBox.shrink();
    }

    final c = context.colors;
    final partition = GuildSessionPartition.fromList(
      widget.sessions,
      projectId: widget.selectedProjectId,
      query: _query,
    );

    return Container(
      width: kGmRailWidth,
      decoration: BoxDecoration(
        color: c.surface,
        border: Border(right: BorderSide(color: c.hairline)),
      ),
      child: Column(
        crossAxisAlignment: CrossAxisAlignment.stretch,
        children: [
          // Header: Title & Collapse Button
          Padding(
            padding: const EdgeInsets.fromLTRB(
              AppSpacing.x16,
              AppSpacing.x16,
              AppSpacing.x12,
              AppSpacing.x8,
            ),
            child: Row(
              children: [
                Expanded(
                  child: Text(
                    context.l10n.dungeonMasterSessionsTitle,
                    style: context.text.labelSmall!.copyWith(
                      color: c.textM,
                      fontWeight: FontWeight.w600,
                    ),
                  ),
                ),
                if (widget.onToggleCollapse != null)
                  Semantics(
                    button: true,
                    label: context.l10n.gmSidebarCollapse,
                    child: AppIconButton(
                      icon: LineIconGlyph.sidebarLeft,
                      size: AppIconButtonSize.xs,
                      tooltip: context.l10n.gmSidebarCollapse,
                      onPressed: widget.onToggleCollapse!,
                    ),
                  ),
              ],
            ),
          ),

          // Prominent "Yeni sohbet" (+ New chat) button
          Padding(
            padding: const EdgeInsets.symmetric(
              horizontal: AppSpacing.x12,
              vertical: AppSpacing.x4,
            ),
            child: Semantics(
              button: true,
              label: context.l10n.gmNewChat,
              child: InkWell(
                onTap: widget.onNew,
                borderRadius: BorderRadius.circular(AppRadius.md),
                child: Container(
                  height: 38,
                  padding:
                      const EdgeInsets.symmetric(horizontal: AppSpacing.x12),
                  decoration: BoxDecoration(
                    color: c.card2,
                    borderRadius: BorderRadius.circular(AppRadius.md),
                    border: Border.all(color: c.gold.withValues(alpha: 0.4)),
                  ),
                  child: Row(
                    mainAxisAlignment: MainAxisAlignment.center,
                    children: [
                      LineIcon(LineIconGlyph.plus, size: 15, color: c.gold),
                      const Gap(AppSpacing.x8),
                      Text(
                        context.l10n.gmNewChat,
                        style: context.text.labelMedium!.copyWith(
                          color: c.textH,
                          fontWeight: FontWeight.w600,
                        ),
                      ),
                    ],
                  ),
                ),
              ),
            ),
          ),

          // Inline search box (🔍 with clear button)
          Padding(
            padding: const EdgeInsets.symmetric(
              horizontal: AppSpacing.x12,
              vertical: AppSpacing.x6,
            ),
            child: Container(
              height: 32,
              decoration: BoxDecoration(
                color: c.card,
                borderRadius: BorderRadius.circular(AppRadius.sm),
                border: Border.all(color: c.border),
              ),
              padding: const EdgeInsets.symmetric(horizontal: AppSpacing.x8),
              child: Row(
                children: [
                  LineIcon(LineIconGlyph.search, size: 13, color: c.textM),
                  const Gap(AppSpacing.x6),
                  Expanded(
                    child: AppTextField(
                      controller: _searchCtrl,
                      fieldStyle: AppFieldStyle.bare,
                      onChanged: (val) {
                        setState(() => _query = val);
                        widget.onSearchChanged?.call(val);
                      },
                      style: context.text.bodySmall!.copyWith(color: c.textH),
                      hint: context.l10n.gmSearchPlaceholder,
                    ),
                  ),
                  if (_query.isNotEmpty)
                    Semantics(
                      button: true,
                      label: context.l10n.searchClear,
                      child: InkWell(
                        onTap: () {
                          _searchCtrl.clear();
                          setState(() => _query = '');
                          widget.onSearchChanged?.call('');
                        },
                        child: Padding(
                          padding: const EdgeInsets.all(2),
                          child: LineIcon(
                            LineIconGlyph.close,
                            size: 12,
                            color: c.textM,
                          ),
                        ),
                      ),
                    ),
                ],
              ),
            ),
          ),

          const Divider(height: 1),

          // Scrollable sections: Pinned, Projects, Recents
          Expanded(
            child: ListView(
              padding: const EdgeInsets.symmetric(
                horizontal: AppSpacing.x10,
                vertical: AppSpacing.x8,
              ),
              children: [
                // 1. "Sabitlenenler" (Pinned)
                _buildSectionHeader(
                  context,
                  icon: LineIconGlyph.pin,
                  title: context.l10n.gmPinnedSection,
                  count: partition.pinned.length,
                  expanded: _pinnedExpanded,
                  onToggle: () =>
                      setState(() => _pinnedExpanded = !_pinnedExpanded),
                ),
                if (_pinnedExpanded) ...[
                  if (partition.pinned.isEmpty)
                    Padding(
                      padding: const EdgeInsets.symmetric(
                        horizontal: AppSpacing.x8,
                        vertical: AppSpacing.x4,
                      ),
                      child: Text(
                        context.l10n.gmNoPinnedSessions,
                        style: context.text.bodySmall!.copyWith(color: c.textM),
                      ),
                    )
                  else
                    for (final s in partition.pinned)
                      GmSessionTile(
                        session: s,
                        active: s.id == widget.activeId,
                        onTap: () => widget.onOpen(s.id),
                        onTogglePin: widget.onTogglePin == null
                            ? null
                            : () => widget.onTogglePin!(s),
                        onRename: widget.onRename == null
                            ? null
                            : () => widget.onRename!(s),
                        onDelete: widget.onDelete == null
                            ? null
                            : () => widget.onDelete!(s),
                        onMoveToProject: widget.onMoveToProject == null
                            ? null
                            : () => widget.onMoveToProject!(s),
                      ),
                  const Gap(AppSpacing.x10),
                ],

                // 2. "Projeler" (Projects)
                _buildSectionHeader(
                  context,
                  icon: LineIconGlyph.folder,
                  title: context.l10n.gmProjectsSection,
                  count: widget.projects.length,
                  expanded: _projectsExpanded,
                  onToggle: () =>
                      setState(() => _projectsExpanded = !_projectsExpanded),
                  trailingAction: widget.onCreateProject == null
                      ? null
                      : AppIconButton(
                          icon: LineIconGlyph.plus,
                          size: AppIconButtonSize.xs,
                          tooltip: context.l10n.gmProjectNewTitle,
                          onPressed: widget.onCreateProject!,
                        ),
                ),
                if (_projectsExpanded) ...[
                  if (widget.selectedProjectId != null) ...[
                    _ProjectTile(
                      title: context.l10n.gmAllProjects,
                      isAll: true,
                      selected: false,
                      onTap: () => widget.onSelectProject?.call(null),
                    ),
                  ],
                  if (widget.projects.isEmpty)
                    Padding(
                      padding: const EdgeInsets.symmetric(
                        horizontal: AppSpacing.x8,
                        vertical: AppSpacing.x4,
                      ),
                      child: Text(
                        context.l10n.gmNoProjects,
                        style: context.text.bodySmall!.copyWith(color: c.textM),
                      ),
                    )
                  else
                    for (final p in widget.projects)
                      _ProjectTile(
                        project: p,
                        selected: widget.selectedProjectId == p.id,
                        onTap: () => widget.onSelectProject?.call(p.id),
                        onEdit: widget.onEditProject == null
                            ? null
                            : () => widget.onEditProject!(p),
                        onDelete: widget.onDeleteProject == null
                            ? null
                            : () => widget.onDeleteProject!(p),
                      ),
                  const Gap(AppSpacing.x10),
                ],

                // 3. "Yakın zamanlılar" (Recents)
                _buildSectionHeader(
                  context,
                  icon: LineIconGlyph.clock,
                  title: context.l10n.gmRecentsSection,
                  count: partition.recents.length,
                  expanded: _recentsExpanded,
                  onToggle: () =>
                      setState(() => _recentsExpanded = !_recentsExpanded),
                ),
                if (_recentsExpanded) ...[
                  if (partition.recents.isEmpty)
                    Padding(
                      padding: const EdgeInsets.symmetric(
                        horizontal: AppSpacing.x8,
                        vertical: AppSpacing.x4,
                      ),
                      child: Text(
                        widget.sessions.isEmpty
                            ? context.l10n.dungeonMasterSessionsEmpty
                            : context.l10n.gmNoRecentSessions,
                        style: context.text.bodySmall!.copyWith(color: c.textM),
                      ),
                    )
                  else
                    for (final s in partition.recents)
                      GmSessionTile(
                        session: s,
                        active: s.id == widget.activeId,
                        onTap: () => widget.onOpen(s.id),
                        onTogglePin: widget.onTogglePin == null
                            ? null
                            : () => widget.onTogglePin!(s),
                        onRename: widget.onRename == null
                            ? null
                            : () => widget.onRename!(s),
                        onDelete: widget.onDelete == null
                            ? null
                            : () => widget.onDelete!(s),
                        onMoveToProject: widget.onMoveToProject == null
                            ? null
                            : () => widget.onMoveToProject!(s),
                      ),
                ],
              ],
            ),
          ),
        ],
      ),
    );
  }

  Widget _buildSectionHeader(
    BuildContext context, {
    required LineIconGlyph icon,
    required String title,
    required int count,
    required bool expanded,
    required VoidCallback onToggle,
    Widget? trailingAction,
  }) {
    final c = context.colors;
    return InkWell(
      onTap: onToggle,
      borderRadius: BorderRadius.circular(AppRadius.xs),
      child: Padding(
        padding: const EdgeInsets.symmetric(
          horizontal: AppSpacing.x6,
          vertical: AppSpacing.x6,
        ),
        child: Row(
          children: [
            LineIcon(icon, size: 13, color: c.gold),
            const Gap(AppSpacing.x6),
            Expanded(
              child: Row(
                children: [
                  Flexible(
                    child: Text(
                      title,
                      maxLines: 1,
                      overflow: TextOverflow.ellipsis,
                      style: context.text.labelSmall!.copyWith(
                        color: c.textM,
                        fontWeight: FontWeight.w600,
                      ),
                    ),
                  ),
                  const Gap(AppSpacing.x4),
                  Text(
                    context.l10n.commonCountInParens(count),
                    style: context.monoWith(size: 10, color: c.textM),
                  ),
                ],
              ),
            ),
            if (trailingAction != null) trailingAction,
            LineIcon(
              expanded ? LineIconGlyph.chevronDown : LineIconGlyph.chevronRight,
              size: 13,
              color: c.textM,
            ),
          ],
        ),
      ),
    );
  }
}

class _ProjectTile extends StatelessWidget {
  final DungeonMasterProject? project;
  final String? title;
  final bool isAll;
  final bool selected;
  final VoidCallback onTap;
  final VoidCallback? onEdit;
  final VoidCallback? onDelete;

  const _ProjectTile({
    this.project,
    this.title,
    this.isAll = false,
    required this.selected,
    required this.onTap,
    this.onEdit,
    this.onDelete,
  });

  @override
  Widget build(BuildContext context) {
    final c = context.colors;
    final name = title ?? project?.name ?? '';
    final count = project?.sessionCount ?? 0;
    final hasActions = onEdit != null || onDelete != null;

    return Padding(
      padding: const EdgeInsets.only(bottom: AppSpacing.x2),
      child: ListRow(
        style: ListRowStyle.tile,
        selected: selected,
        selectedAccent: c.primary,
        semanticLabel: name,
        onTap: onTap,
        padding: const EdgeInsets.symmetric(
          horizontal: AppSpacing.x10,
          vertical: AppSpacing.x6,
        ),
        leading: LineIcon(
          isAll ? LineIconGlyph.messages : LineIconGlyph.folder,
          size: 14,
          color: selected ? c.gold : c.textM,
        ),
        trailing: count > 0
            ? Container(
                padding: const EdgeInsets.symmetric(
                  horizontal: AppSpacing.x5,
                  vertical: AppSpacing.x1,
                ),
                decoration: BoxDecoration(
                  color: c.card,
                  borderRadius: BorderRadius.circular(AppRadius.pill),
                ),
                child: Text(
                  count.toString(),
                  style: context.monoWith(size: 9, color: c.textM),
                ),
              )
            : null,
        hoverTrailing: hasActions
            ? Row(
                mainAxisSize: MainAxisSize.min,
                children: [
                  if (onEdit != null)
                    AppIconButton(
                      icon: LineIconGlyph.pencil,
                      size: AppIconButtonSize.xs,
                      tooltip: context.l10n.gmEditProject,
                      onPressed: onEdit!,
                    ),
                  if (onDelete != null)
                    AppIconButton(
                      icon: LineIconGlyph.trash,
                      size: AppIconButtonSize.xs,
                      tooltip: context.l10n.gmDeleteProject,
                      onPressed: onDelete!,
                    ),
                ],
              )
            : null,
        child: Text(
          name,
          maxLines: 1,
          overflow: TextOverflow.ellipsis,
          style: context.text.bodySmall!.copyWith(
            color: selected ? c.textH : c.textB,
            fontWeight: selected ? FontWeight.w600 : FontWeight.w400,
          ),
        ),
      ),
    );
  }
}

class GmSessionTile extends StatelessWidget {
  final GuildSessionListItem session;
  final bool active;
  final VoidCallback onTap;
  final VoidCallback? onRename;
  final VoidCallback? onDelete;
  final VoidCallback? onTogglePin;
  final VoidCallback? onMoveToProject;

  const GmSessionTile({
    super.key,
    required this.session,
    required this.active,
    required this.onTap,
    this.onRename,
    this.onDelete,
    this.onTogglePin,
    this.onMoveToProject,
  });

  /// Coarse "when" label. Deliberately not a full date formatter — the rail
  /// only needs to convey recency at a glance.
  String _when(BuildContext context, DateTime? at) {
    if (at == null) return '';
    final d = DateTime.now().difference(at);
    if (d.inMinutes < 60) return '${d.inMinutes}m';
    if (d.inHours < 24) return '${d.inHours}h';
    return '${d.inDays}d';
  }

  @override
  Widget build(BuildContext context) {
    final c = context.colors;
    final s = session;
    final hasActions = onRename != null ||
        onDelete != null ||
        onTogglePin != null ||
        onMoveToProject != null;

    return Padding(
      padding: const EdgeInsets.only(bottom: AppSpacing.x4),
      child: ListRow(
        style: ListRowStyle.tile,
        selected: active,
        semanticLabel: s.title,
        onTap: onTap,
        crossAxisAlignment: CrossAxisAlignment.start,
        padding: const EdgeInsets.symmetric(
          horizontal: AppSpacing.x12,
          vertical: AppSpacing.x11,
        ),
        hoverTrailing: hasActions
            ? Row(
                mainAxisSize: MainAxisSize.min,
                children: [
                  if (onTogglePin != null)
                    AppIconButton(
                      icon: s.pinned ? LineIconGlyph.pinOff : LineIconGlyph.pin,
                      size: AppIconButtonSize.xs,
                      tooltip: s.pinned
                          ? context.l10n.gmUnpinChat
                          : context.l10n.gmPinChat,
                      onPressed: onTogglePin!,
                    ),
                  if (onMoveToProject != null)
                    AppIconButton(
                      icon: LineIconGlyph.folder,
                      size: AppIconButtonSize.xs,
                      tooltip: s.projectId != null
                          ? context.l10n.embassyUiChangeProject
                          : context.l10n.embassyUiMoveProject,
                      onPressed: onMoveToProject!,
                    ),
                  if (onRename != null)
                    AppIconButton(
                      icon: LineIconGlyph.pencil,
                      size: AppIconButtonSize.xs,
                      tooltip: context.l10n.dungeonMasterSessionsRename,
                      onPressed: onRename!,
                    ),
                  if (onDelete != null)
                    AppIconButton(
                      icon: LineIconGlyph.trash,
                      size: AppIconButtonSize.xs,
                      tooltip: context.l10n.commonDelete,
                      onPressed: onDelete!,
                    ),
                ],
              )
            : null,
        child: Column(
          crossAxisAlignment: CrossAxisAlignment.start,
          children: [
            Row(
              children: [
                if (s.pinned) ...[
                  LineIcon(LineIconGlyph.pin, size: 12, color: c.gold),
                  const Gap(AppSpacing.x4),
                ],
                Expanded(
                  child: Text(
                    s.title,
                    maxLines: 1,
                    overflow: TextOverflow.ellipsis,
                    style: context.text.titleSmall!.copyWith(color: c.textH),
                  ),
                ),
              ],
            ),
            const Gap(AppSpacing.x4),
            Row(
              children: [
                LineIcon(LineIconGlyph.clock, size: 13, color: c.textM),
                const Gap(AppSpacing.x4),
                Text(
                  _when(context, s.updatedAt),
                  style: context.text.bodySmall!.copyWith(color: c.textM),
                ),
                const Gap(AppSpacing.x8),
                Flexible(
                  child: Text(
                    context.l10n.dungeonMasterSessionsMessages(s.messageCount),
                    maxLines: 1,
                    overflow: TextOverflow.ellipsis,
                    style: context.text.bodySmall!.copyWith(color: c.textM),
                  ),
                ),
              ],
            ),
          ],
        ),
      ),
    );
  }
}

// ═══════════════════════ PHASE 1 — INPUT ═══════════════════════

class GmInputPhase extends StatelessWidget {
  final TextEditingController controller;
  final VoidCallback onFindTeam;
  final ValueChanged<String> onExample;

  const GmInputPhase({
    super.key,
    required this.controller,
    required this.onFindTeam,
    required this.onExample,
  });

  @override
  Widget build(BuildContext context) {
    final c = context.colors;
    final examples = [
      context.l10n.gmExample1,
      context.l10n.gmExample2,
      context.l10n.gmExample3,
      context.l10n.gmExample4,
    ];

    // Intro block sits in the upper area, composer pinned at the bottom, both
    // centered on the same axis at the same width (kGmInputContainerWidth) so
    // their left/right edges line up. The empty space between them is
    // deliberate — it is the reference layout's shape, not a gap to collapse.
    return Column(
      children: [
        Expanded(
          child: LayoutBuilder(
            builder: (_, constraints) {
              final pad = AppSpacing.screenH(constraints.maxWidth);
              return SingleChildScrollView(
                padding: EdgeInsets.symmetric(
                  horizontal: pad,
                  vertical: AppSpacing.x40,
                ),
                child: Column(
                  children: [
                    Container(
                      width: 56,
                      height: 56,
                      decoration: BoxDecoration(
                        gradient: LinearGradient(
                          begin: Alignment.topLeft,
                          end: Alignment.bottomRight,
                          colors: [c.primary, c.gold],
                        ),
                        borderRadius: BorderRadius.circular(AppRadius.lg),
                      ),
                      alignment: Alignment.center,
                      child: LineIcon(
                        LineIconGlyph.master,
                        size: 28,
                        color: c.onPrimary,
                      ),
                    ),
                    const Gap(AppSpacing.x20),
                    Text(
                      context.l10n.gmInputTitle,
                      textAlign: TextAlign.center,
                      style:
                          context.text.headlineMedium!.copyWith(color: c.textH),
                    ),
                    const Gap(AppSpacing.x8),
                    ConstrainedBox(
                      constraints: const BoxConstraints(maxWidth: 440),
                      child: Text(
                        context.l10n.gmInputBody,
                        textAlign: TextAlign.center,
                        style: context.text.bodyLarge!.copyWith(color: c.textB),
                      ),
                    ),
                    const Gap(AppSpacing.x28),
                    // All four chips on ONE row, in order, each taking an equal
                    // quarter of the container. A Wrap would break them onto
                    // separate lines (no two of these sentences fit side by
                    // side at their natural width); equal Expanded slots plus
                    // the chip's own 3-line allowance keeps them in one row.
                    ConstrainedBox(
                      constraints: const BoxConstraints(
                        maxWidth: kGmInputContainerWidth,
                      ),
                      child: IntrinsicHeight(
                        child: Row(
                          crossAxisAlignment: CrossAxisAlignment.stretch,
                          children: [
                            for (var i = 0; i < examples.length; i++) ...[
                              if (i > 0) const Gap(AppSpacing.x8),
                              Expanded(
                                child: _ExampleChip(
                                  label: examples[i],
                                  onTap: () => onExample(examples[i]),
                                ),
                              ),
                            ],
                          ],
                        ),
                      ),
                    ),
                  ],
                ),
              );
            },
          ),
        ),
        _GoalComposer(controller: controller, onFindTeam: onFindTeam),
      ],
    );
  }
}

/// Pins the goal card to the bottom of the phase. Shares the chip row's
/// horizontal box (same width, same centering) so the two line up, and paints
/// the phase's own `c.bg` with no border so it reads as one surface rather
/// than a separate bar.
class _GoalComposer extends StatelessWidget {
  final TextEditingController controller;
  final VoidCallback onFindTeam;
  const _GoalComposer({required this.controller, required this.onFindTeam});

  @override
  Widget build(BuildContext context) {
    final c = context.colors;
    return LayoutBuilder(
      builder: (_, constraints) {
        final pad = AppSpacing.screenH(constraints.maxWidth);
        return Container(
          padding: EdgeInsets.fromLTRB(
            pad,
            AppSpacing.x16,
            pad,
            max(
              AppSpacing.x24,
              MediaQuery.paddingOf(context).bottom + AppSpacing.x8,
            ),
          ),
          color: c.bg,
          child: Center(
            child: ConstrainedBox(
              constraints:
                  const BoxConstraints(maxWidth: kGmInputContainerWidth),
              child: _GoalCard(controller: controller, onFindTeam: onFindTeam),
            ),
          ),
        );
      },
    );
  }
}

/// The goal composer: a raised card holding the textarea and its action row.
class _GoalCard extends StatelessWidget {
  final TextEditingController controller;
  final VoidCallback onFindTeam;
  const _GoalCard({required this.controller, required this.onFindTeam});

  @override
  Widget build(BuildContext context) {
    final c = context.colors;
    return Container(
      padding: const EdgeInsets.all(AppSpacing.x16),
      decoration: BoxDecoration(
        color: c.card,
        borderRadius: BorderRadius.circular(AppRadius.lg),
        border: Border.all(color: c.border2),
        boxShadow: AppShadows.md(context),
      ),
      child: Column(
        crossAxisAlignment: CrossAxisAlignment.stretch,
        children: [
          ConstrainedBox(
            constraints: const BoxConstraints(minHeight: 70),
            child: AppTextField(
              controller: controller,
              maxLines: null,
              minLines: 2,
              textInputAction: TextInputAction.newline,
              fieldStyle: AppFieldStyle.bare,
              style: context.text.bodyLarge!.copyWith(color: c.textH),
              hint: context.l10n.gmInputHint,
            ),
          ),
          const Gap(AppSpacing.x12),
          Container(
            padding: const EdgeInsets.only(top: AppSpacing.x12),
            decoration: BoxDecoration(
              border: Border(top: BorderSide(color: c.hairline)),
            ),
            // Spec footer: `justify-content:space-between; align-items:center`
            // — hint hard left, CTA hard right, nothing in between.
            child: Row(
              mainAxisAlignment: MainAxisAlignment.spaceBetween,
              children: [
                Flexible(
                  child: Text(
                    context.l10n.gmComposeHint,
                    maxLines: 1,
                    overflow: TextOverflow.ellipsis,
                    style: context.text.bodySmall!.copyWith(color: c.textM),
                  ),
                ),
                const Gap(AppSpacing.x12),
                _FindTeamButton(onTap: onFindTeam),
              ],
            ),
          ),
        ],
      ),
    );
  }
}

/// "Find my team" CTA, built local rather than from the shared PrimaryButton:
/// the design (`dungeon-master.html` phaseInput) specifies exact numbers —
/// height 42, radius 11, `0 20px` padding, an 8px icon/label gap, and a
/// primary-tinted glow — that don't match PrimaryButton's app-wide sizing.
class _FindTeamButton extends StatelessWidget {
  final VoidCallback onTap;
  const _FindTeamButton({required this.onTap});

  @override
  Widget build(BuildContext context) {
    final c = context.colors;
    return Semantics(
      button: true,
      label: context.l10n.dungeonMasterFindTeam,
      excludeSemantics: true,
      child: InkWell(
        onTap: onTap,
        borderRadius: BorderRadius.circular(AppRadius.md),
        child: Container(
          height: 42,
          padding: const EdgeInsets.symmetric(horizontal: AppSpacing.x20),
          decoration: BoxDecoration(
            color: c.primary,
            borderRadius: BorderRadius.circular(AppRadius.md),
            // Spec's `0 8px 24px rgba(207,67,50,0.35)` is exactly this token.
            boxShadow: AppShadows.primaryGlow(context),
          ),
          child: Row(
            mainAxisSize: MainAxisSize.min,
            children: [
              LineIcon(LineIconGlyph.master, size: 19, color: c.onPrimary),
              const Gap(AppSpacing.x8),
              Text(
                context.l10n.dungeonMasterFindTeam,
                style: context.text.bodyLarge!.copyWith(
                  color: c.onPrimary,
                  fontWeight: FontWeight.w600,
                ),
              ),
            ],
          ),
        ),
      ),
    );
  }
}

class _ExampleChip extends StatelessWidget {
  final String label;
  final VoidCallback onTap;
  const _ExampleChip({required this.label, required this.onTap});

  @override
  Widget build(BuildContext context) {
    final c = context.colors;
    return AppPressable(
      onTap: onTap,
      semanticLabel: label,
      builder: (context, hovered) => ExcludeSemantics(
        child: Container(
          constraints: const BoxConstraints(minHeight: 34),
          padding: const EdgeInsets.symmetric(
            horizontal: AppSpacing.x14,
            vertical: AppSpacing.x8,
          ),
          alignment: Alignment.center,
          decoration: BoxDecoration(
            color: hovered ? c.elevated : c.card2,
            borderRadius: BorderRadius.circular(AppRadius.md),
            border: Border.all(color: hovered ? c.border2 : c.border),
          ),
          child: Text(
            label,
            textAlign: TextAlign.center,
            maxLines: 3,
            overflow: TextOverflow.ellipsis,
            style: context.text.bodyMedium!.copyWith(color: c.textB),
          ),
        ),
      ),
    );
  }
}

// ═══════════════════════ PHASE 2 — THINKING ═══════════════════════

/// Progressive status list plus placeholder team cards. The steps advance on a
/// timer: this phase has no progress signal from the backend, so the list
/// conveys "work is happening in stages" without claiming to measure it.
class GmThinkingPhase extends StatefulWidget {
  final String goal;
  final int? currentStep;
  final String? streamingReasoning;

  const GmThinkingPhase({
    super.key,
    this.goal = '',
    this.currentStep,
    this.streamingReasoning,
  });

  @override
  State<GmThinkingPhase> createState() => _GmThinkingPhaseState();
}

class _GmThinkingPhaseState extends State<GmThinkingPhase> {
  int _step = 0;
  Timer? _timer;

  @override
  void initState() {
    super.initState();
    if (widget.currentStep != null) {
      _step = _mapServerStep(widget.currentStep!);
    } else {
      _timer = Timer.periodic(AppAnimations.thinkingStep, (t) {
        if (!mounted) return;
        setState(() => _step = _step + 1);
        if (_step >= 4) t.cancel();
      });
    }
  }

  @override
  void didUpdateWidget(covariant GmThinkingPhase oldWidget) {
    super.didUpdateWidget(oldWidget);
    if (widget.currentStep != null &&
        widget.currentStep != oldWidget.currentStep) {
      _timer?.cancel();
      setState(() => _step = _mapServerStep(widget.currentStep!));
    }
  }

  int _mapServerStep(int serverStep) {
    return switch (serverStep) {
      0 => 0, // reading goal
      1 => 1, // scanning store
      2 => 2, // matching & balance
      _ => 4, // drafting roles
    };
  }

  @override
  void dispose() {
    _timer?.cancel();
    super.dispose();
  }

  @override
  Widget build(BuildContext context) {
    final c = context.colors;
    final steps = [
      context.l10n.gmStepReadGoal,
      context.l10n.gmStepScanStore,
      context.l10n.gmStepMatch,
      context.l10n.gmStepBalance,
      context.l10n.gmStepRoles,
    ];

    return LayoutBuilder(
      builder: (_, constraints) {
        final pad = AppSpacing.screenH(constraints.maxWidth);
        return SingleChildScrollView(
          padding:
              EdgeInsets.symmetric(horizontal: pad, vertical: AppSpacing.x32),
          child: Column(
            crossAxisAlignment: CrossAxisAlignment.stretch,
            children: [
              if (widget.goal.isNotEmpty) GmUserMessage(text: widget.goal),
              GmAiMessage(
                child: Column(
                  crossAxisAlignment: CrossAxisAlignment.start,
                  children: [
                    Text(
                      context.l10n.gmThinkingTitle,
                      style: context.text.labelLarge!.copyWith(color: c.textH),
                    ),
                    const Gap(AppSpacing.x16),
                    for (var i = 0; i < steps.length; i++) ...[
                      _Step(
                        label: steps[i],
                        state: i < _step
                            ? _StepState.done
                            : (i == _step
                                ? _StepState.active
                                : _StepState.pending),
                      ),
                      if (i != steps.length - 1) const Gap(AppSpacing.x12),
                    ],
                    if (widget.streamingReasoning != null &&
                        widget.streamingReasoning!.isNotEmpty) ...[
                      const Gap(AppSpacing.x16),
                      Container(
                        padding: const EdgeInsets.all(AppSpacing.x12),
                        decoration: BoxDecoration(
                          color: c.card2,
                          borderRadius: BorderRadius.circular(AppRadius.md),
                          border: Border.all(color: c.hairline),
                        ),
                        child: GmMarkdownBody(data: widget.streamingReasoning!),
                      ),
                    ],
                    const Gap(AppSpacing.x22),
                    SizedBox(
                      height: 186,
                      child: ListView.separated(
                        scrollDirection: Axis.horizontal,
                        itemCount: 3,
                        separatorBuilder: (_, __) => const Gap(AppSpacing.x12),
                        itemBuilder: (_, __) => const SizedBox(
                          width: 186 * PaperCard.aspectRatio,
                          child: PaperCardSkeleton(),
                        ),
                      ),
                    ),
                  ],
                ),
              ),
            ],
          ),
        );
      },
    );
  }
}

enum _StepState { done, active, pending }

class _Step extends StatelessWidget {
  final String label;
  final _StepState state;
  const _Step({required this.label, required this.state});

  @override
  Widget build(BuildContext context) {
    final c = context.colors;
    final marker = switch (state) {
      _StepState.done => Container(
          width: 20,
          height: 20,
          decoration: BoxDecoration(
            shape: BoxShape.circle,
            color: c.success.withValues(alpha: 0.15),
            border: Border.all(color: c.success),
          ),
          alignment: Alignment.center,
          child: LineIcon(LineIconGlyph.check, size: 13, color: c.success),
        ),
      _StepState.active => SizedBox.square(
          dimension: 20,
          child: Center(child: AppSpinner(color: c.gold)),
        ),
      _StepState.pending => Container(
          width: 20,
          height: 20,
          decoration: BoxDecoration(
            shape: BoxShape.circle,
            border: Border.all(color: c.border, width: 1.5),
          ),
        ),
    };

    return Row(
      children: [
        marker,
        const Gap(AppSpacing.x11),
        Flexible(
          child: Text(
            label,
            style: context.text.bodyLarge!.copyWith(
              color: switch (state) {
                _StepState.pending => c.textM,
                _StepState.active => c.textH,
                _StepState.done => c.textB,
              },
              fontWeight: state == _StepState.active
                  ? FontWeight.w600
                  : FontWeight.w500,
            ),
          ),
        ),
      ],
    );
  }
}

// ═══════════════════════ MARKDOWN RENDERING ═══════════════════════

/// Renders tokenized markdown with vintage RPG theme styling, headings,
/// code fences with language badge and copy action, bullet/numbered lists,
/// and inline bold/italic/code styling.
class GmMarkdownBody extends StatelessWidget {
  final String data;
  final bool isUser;

  const GmMarkdownBody({
    super.key,
    required this.data,
    this.isUser = false,
  });

  @override
  Widget build(BuildContext context) {
    final c = context.colors;
    final nodes = GuildMarkdownParser.parse(data);

    if (nodes.isEmpty) return const SizedBox.shrink();

    return Column(
      crossAxisAlignment: CrossAxisAlignment.stretch,
      mainAxisSize: MainAxisSize.min,
      children: [
        for (var i = 0; i < nodes.length; i++) ...[
          _buildNode(context, nodes[i], c),
          if (i < nodes.length - 1) const Gap(AppSpacing.x10),
        ],
      ],
    );
  }

  Widget _buildNode(BuildContext context, GmMarkdownNode node, AppColors c) {
    return switch (node) {
      GmHeadingNode(:final level, :final text) => Padding(
          padding:
              const EdgeInsets.only(top: AppSpacing.x6, bottom: AppSpacing.x2),
          child: Text(
            text,
            style: switch (level) {
              1 => context.text.titleLarge!.copyWith(
                  color: c.textH,
                  fontWeight: FontWeight.w700,
                ),
              2 => context.text.titleMedium!.copyWith(
                  color: c.textH,
                  fontWeight: FontWeight.w600,
                ),
              _ => context.text.titleSmall!.copyWith(
                  color: c.textH,
                  fontWeight: FontWeight.w600,
                ),
            },
          ),
        ),
      GmCodeBlockNode(:final language, :final code) =>
        GmCodeBlock(language: language, code: code),
      GmListNode(:final isOrdered, :final items) => Column(
          crossAxisAlignment: CrossAxisAlignment.start,
          mainAxisSize: MainAxisSize.min,
          children: [
            for (var j = 0; j < items.length; j++) ...[
              Padding(
                padding: const EdgeInsets.only(bottom: AppSpacing.x4),
                child: Row(
                  crossAxisAlignment: CrossAxisAlignment.start,
                  children: [
                    SizedBox(
                      width: isOrdered ? 24 : 16,
                      child: Text(
                        isOrdered ? '${j + 1}.' : '•',
                        style: context.text.bodyMedium!.copyWith(
                          color: c.gold,
                          fontWeight: FontWeight.bold,
                        ),
                      ),
                    ),
                    Expanded(
                      child: Text.rich(
                        TextSpan(
                          children: _buildInlineSpans(context, items[j], c),
                        ),
                      ),
                    ),
                  ],
                ),
              ),
            ],
          ],
        ),
      GmParagraphNode(:final text) => Text.rich(
          TextSpan(
            children: _buildInlineSpans(context, text, c),
          ),
        ),
    };
  }

  List<InlineSpan> _buildInlineSpans(
    BuildContext context,
    String text,
    AppColors c,
  ) {
    final spans = GuildMarkdownParser.parseInline(text);
    final baseColor = isUser ? c.textH : c.textB;
    final baseStyle = context.text.bodyLarge!.copyWith(color: baseColor);

    return spans.map<InlineSpan>((s) {
      switch (s.type) {
        case GmInlineType.text:
          return TextSpan(text: s.text, style: baseStyle);
        case GmInlineType.bold:
          return TextSpan(
            text: s.text,
            style: baseStyle.copyWith(
              fontWeight: FontWeight.w700,
              color: c.textH,
            ),
          );
        case GmInlineType.italic:
          return TextSpan(
            text: s.text,
            style: baseStyle.copyWith(
              fontStyle: FontStyle.italic,
            ),
          );
        case GmInlineType.code:
          return WidgetSpan(
            alignment: PlaceholderAlignment.middle,
            child: Container(
              padding: const EdgeInsets.symmetric(
                horizontal: AppSpacing.x5,
                vertical: AppSpacing.x2,
              ),
              decoration: BoxDecoration(
                color: c.card2,
                borderRadius: BorderRadius.circular(AppRadius.xs),
                border: Border.all(color: c.border2),
              ),
              child: Text(
                s.text,
                style: context.monoWith(size: 12.5, color: c.gold),
              ),
            ),
          );
      }
    }).toList();
  }
}

/// Standalone or embedded monospace code block widget with language pill
/// and copy-to-clipboard button with visual feedback.
class GmCodeBlock extends StatefulWidget {
  final String language;
  final String code;

  const GmCodeBlock({
    super.key,
    required this.language,
    required this.code,
  });

  @override
  State<GmCodeBlock> createState() => _GmCodeBlockState();
}

class _GmCodeBlockState extends State<GmCodeBlock> {
  bool _copied = false;
  Timer? _timer;

  @override
  void dispose() {
    _timer?.cancel();
    super.dispose();
  }

  Future<void> _handleCopy() async {
    await Clipboard.setData(ClipboardData(text: widget.code));
    if (!mounted) return;
    setState(() => _copied = true);
    _timer?.cancel();
    _timer = Timer(const Duration(seconds: 2), () {
      if (mounted) setState(() => _copied = false);
    });
    AppSnackBar.success(
      context,
      context.l10n.gmCodeCopied,
    );
  }

  @override
  Widget build(BuildContext context) {
    final c = context.colors;
    final langLabel =
        widget.language.trim().isEmpty ? 'CODE' : widget.language.toUpperCase();

    return Container(
      margin: const EdgeInsets.symmetric(vertical: AppSpacing.x6),
      decoration: BoxDecoration(
        color: c.surface,
        borderRadius: BorderRadius.circular(AppRadius.md),
        border: Border.all(color: c.border2),
      ),
      clipBehavior: Clip.antiAlias,
      child: Column(
        crossAxisAlignment: CrossAxisAlignment.stretch,
        mainAxisSize: MainAxisSize.min,
        children: [
          Container(
            padding: const EdgeInsets.symmetric(
              horizontal: AppSpacing.x12,
              vertical: AppSpacing.x6,
            ),
            decoration: BoxDecoration(
              color: c.card2,
              border: Border(bottom: BorderSide(color: c.hairline)),
            ),
            child: Row(
              mainAxisAlignment: MainAxisAlignment.spaceBetween,
              children: [
                Row(
                  mainAxisSize: MainAxisSize.min,
                  children: [
                    LineIcon(LineIconGlyph.code, size: 14, color: c.gold),
                    const Gap(AppSpacing.x6),
                    Text(
                      langLabel,
                      style: context.text.labelSmall!.copyWith(
                        color: c.gold,
                        fontWeight: FontWeight.w700,
                        letterSpacing: 0.5,
                      ),
                    ),
                  ],
                ),
                Semantics(
                  button: true,
                  label: context.l10n.gmCopyCode,
                  child: AppIconButton(
                    onPressed: _handleCopy,
                    icon: _copied ? LineIconGlyph.check : LineIconGlyph.copy,
                    tooltip: context.l10n.gmCopyCode,
                    size: AppIconButtonSize.sm,
                  ),
                ),
              ],
            ),
          ),
          SingleChildScrollView(
            scrollDirection: Axis.horizontal,
            padding: const EdgeInsets.all(AppSpacing.x12),
            child: SelectableText(
              widget.code,
              style: context
                  .monoWith(size: 13, color: c.textH)
                  .copyWith(height: 1.45),
            ),
          ),
        ],
      ),
    );
  }
}

/// Interactive copy button with 2-second check indicator and snackbar toast.
class _GmMessageCopyButton extends StatefulWidget {
  final String text;
  final VoidCallback? onCustomCopy;

  const _GmMessageCopyButton({required this.text, this.onCustomCopy});

  @override
  State<_GmMessageCopyButton> createState() => _GmMessageCopyButtonState();
}

class _GmMessageCopyButtonState extends State<_GmMessageCopyButton> {
  bool _copied = false;
  Timer? _resetTimer;

  @override
  void dispose() {
    _resetTimer?.cancel();
    super.dispose();
  }

  Future<void> _handleCopy() async {
    if (widget.onCustomCopy != null) {
      widget.onCustomCopy!();
    } else {
      await Clipboard.setData(ClipboardData(text: widget.text));
    }
    if (!mounted) return;
    setState(() => _copied = true);
    _resetTimer?.cancel();
    _resetTimer = Timer(const Duration(seconds: 2), () {
      if (mounted) setState(() => _copied = false);
    });
    AppSnackBar.success(
      context,
      context.l10n.gmMessageCopied,
    );
  }

  @override
  Widget build(BuildContext context) {
    return Semantics(
      button: true,
      label: context.l10n.gmCopyMessage,
      child: AppIconButton(
        onPressed: _handleCopy,
        icon: _copied ? LineIconGlyph.check : LineIconGlyph.copy,
        tooltip: context.l10n.gmCopyMessage,
        size: AppIconButtonSize.sm,
      ),
    );
  }
}

// ═══════════════════════ MESSAGES ═══════════════════════

/// Dungeon Master's or member agent's turn: avatar + free-form content.
class GmAiMessage extends StatelessWidget {
  final Widget child;
  final String? agentTitle;
  final String? characterType;
  final String? rawText;
  final VoidCallback? onCopy;

  const GmAiMessage({
    super.key,
    required this.child,
    this.agentTitle,
    this.characterType,
    this.rawText,
    this.onCopy,
  });

  @override
  Widget build(BuildContext context) {
    final c = context.colors;
    final isAttributedAgent = agentTitle != null && agentTitle!.isNotEmpty;
    final canCopy = (rawText != null && rawText!.isNotEmpty) || onCopy != null;

    return Padding(
      padding: const EdgeInsets.only(bottom: AppSpacing.x20),
      child: Row(
        crossAxisAlignment: CrossAxisAlignment.start,
        children: [
          Container(
            width: 34,
            height: 34,
            decoration: BoxDecoration(
              gradient: isAttributedAgent
                  ? null
                  : LinearGradient(
                      begin: Alignment.topLeft,
                      end: Alignment.bottomRight,
                      colors: [c.primary, c.gold],
                    ),
              color: isAttributedAgent
                  ? _accentFor(characterType ?? '').withValues(alpha: 0.16)
                  : null,
              borderRadius: BorderRadius.circular(AppRadius.sm),
              border: isAttributedAgent
                  ? Border.all(
                      color: _accentFor(characterType ?? '')
                          .withValues(alpha: 0.4),
                    )
                  : null,
            ),
            alignment: Alignment.center,
            child: isAttributedAgent
                ? LineIcon(
                    LineIconGlyph.bot,
                    size: 19,
                    color: _accentFor(characterType ?? ''),
                  )
                : const DungeonMasterMark(size: 24),
          ),
          const Gap(AppSpacing.x12),
          Expanded(
            child: Column(
              crossAxisAlignment: CrossAxisAlignment.start,
              children: [
                Row(
                  children: [
                    if (isAttributedAgent) ...[
                      Expanded(
                        child: Row(
                          children: [
                            Text(
                              agentTitle!,
                              style: context.text.titleSmall!.copyWith(
                                color: c.textH,
                                fontWeight: FontWeight.w600,
                              ),
                            ),
                            if (characterType != null &&
                                characterType!.isNotEmpty) ...[
                              const Gap(AppSpacing.x6),
                              AppChip(
                                label: _archetypeLabel(characterType!),
                                accentColor: _accentFor(characterType!),
                                dense: true,
                              ),
                            ],
                          ],
                        ),
                      ),
                    ] else
                      const Spacer(),
                    if (canCopy)
                      _GmMessageCopyButton(
                        text: rawText ?? '',
                        onCustomCopy: onCopy,
                      ),
                  ],
                ),
                const Gap(AppSpacing.x6),
                child,
              ],
            ),
          ),
        ],
      ),
    );
  }
}

/// The user's turn: right-aligned bubble with the corner notch on the side it
/// is anchored to.
class GmUserMessage extends StatelessWidget {
  final String text;
  final VoidCallback? onCopy;

  const GmUserMessage({
    super.key,
    required this.text,
    this.onCopy,
  });

  @override
  Widget build(BuildContext context) {
    final c = context.colors;
    return Padding(
      padding: const EdgeInsets.only(bottom: AppSpacing.x20),
      child: Row(
        mainAxisAlignment: MainAxisAlignment.end,
        crossAxisAlignment: CrossAxisAlignment.start,
        children: [
          _GmMessageCopyButton(
            text: text,
            onCustomCopy: onCopy,
          ),
          const Gap(AppSpacing.x6),
          Flexible(
            child: Container(
              padding: const EdgeInsets.symmetric(
                horizontal: AppSpacing.x15,
                vertical: AppSpacing.x11,
              ),
              decoration: BoxDecoration(
                color: c.card2,
                border: Border.all(color: c.border),
                borderRadius: const BorderRadius.only(
                  topLeft: Radius.circular(AppRadius.lg),
                  topRight: Radius.circular(AppRadius.lg),
                  bottomLeft: Radius.circular(AppRadius.lg),
                  bottomRight: Radius.circular(AppRadius.xxs),
                ),
              ),
              child: GmMarkdownBody(data: text, isUser: true),
            ),
          ),
        ],
      ),
    );
  }
}

/// A compact horizontal row of filter chips above the composer in Sohbet mode
/// when the session has proposed team agents.
class GmMentionBar extends StatelessWidget {
  final List<SuggestedMember> team;
  final int?
      selectedTarget; // null = Dungeon Master, 0 = All Team, >0 = agentId
  final ValueChanged<int?> onSelectTarget;

  const GmMentionBar({
    super.key,
    required this.team,
    required this.selectedTarget,
    required this.onSelectTarget,
  });

  @override
  Widget build(BuildContext context) {
    final c = context.colors;
    final concreteMembers = team.where((m) => m.hasAgent).toList();
    if (concreteMembers.isEmpty) return const SizedBox.shrink();

    return Container(
      padding: const EdgeInsets.symmetric(
        horizontal: AppSpacing.x16,
        vertical: AppSpacing.x8,
      ),
      decoration: BoxDecoration(
        color: c.surface,
        border: Border(top: BorderSide(color: c.hairline)),
      ),
      child: SingleChildScrollView(
        scrollDirection: Axis.horizontal,
        child: Row(
          children: [
            AppChip(
              label: context.l10n.gmMentionAll,
              icon: LineIconGlyph.guilds,
              selected: selectedTarget == 0,
              onTap: () => onSelectTarget(0),
            ),
            const Gap(AppSpacing.x6),
            for (final m in concreteMembers) ...[
              AppChip(
                label: '@${m.title}',
                accentColor: _accentFor(m.characterType),
                selected: selectedTarget == m.agentId,
                onTap: () => onSelectTarget(m.agentId),
              ),
              const Gap(AppSpacing.x6),
            ],
            AppChip(
              label: context.l10n.gmMentionReplan,
              icon: LineIconGlyph.master,
              selected: selectedTarget == null,
              onTap: () => onSelectTarget(null),
            ),
          ],
        ),
      ),
    );
  }
}

// ═══════════════════════ CLARIFYING QUESTION ═══════════════════════

/// The one question Dungeon Master may ask before it assembles a team: option
/// chips and a quiet "Skip". Once answered the chips stay visible but inert,
/// so the transcript still reads as a conversation.
class GmClarifyQuestion extends StatelessWidget {
  final String question;
  final List<String> options;
  final ValueChanged<String>? onAnswer;
  final VoidCallback? onSkip;

  const GmClarifyQuestion({
    super.key,
    required this.question,
    required this.options,
    this.onAnswer,
    this.onSkip,
  });

  @override
  Widget build(BuildContext context) {
    final c = context.colors;
    final open = onAnswer != null;
    return Column(
      crossAxisAlignment: CrossAxisAlignment.start,
      children: [
        Text(
          context.l10n.gmClarifyIntro,
          style: context.text.bodyLarge!.copyWith(color: c.textB),
        ),
        const Gap(AppSpacing.x6),
        Text(question, style: context.text.bodyLarge!.copyWith(color: c.textH)),
        const Gap(AppSpacing.x10),
        Wrap(
          spacing: AppSpacing.x8,
          runSpacing: AppSpacing.x8,
          crossAxisAlignment: WrapCrossAlignment.center,
          children: [
            for (final o in options)
              SecondaryButton(
                label: o,
                size: AppButtonSize.compact,
                color: c.textH,
                onPressed: open ? () => onAnswer!(o) : null,
              ),
            if (open && onSkip != null)
              TextLinkButton(
                label: context.l10n.gmClarifySkip,
                color: c.gold,
                onPressed: onSkip,
              ),
          ],
        ),
      ],
    );
  }
}

// ═══════════════════════ TEAM ═══════════════════════

/// Width of the guild crest beside the members — Discover's smallest card.
const double kGmCrestWidth = 150;

/// Member cards shrink to this before the row wraps.
const double kGmMemberMinWidth = 112;

/// "8", "2.5" — credits without a trailing ".0".
String _credits(double v) =>
    v == v.roundToDouble() ? v.toStringAsFixed(0) : v.toStringAsFixed(1);

/// The proposed team as a guild Dungeon Master has already put together: its
/// crest and name on the left, the members as their own paper cards beside
/// it, each with its role, why it was picked, how you can use it, and Swap.
/// Under it the team's size and cost, "Talk to the team" and "Save as Party"
/// (not built yet, so disabled and marked Planned).
class GmGuildBlock extends StatelessWidget {
  final String name;
  final String goal;

  /// Seeds the crest, so one session keeps one crest.
  final String seed;
  final List<SuggestedMember> team;

  /// Agent ids in the user's collection.
  final Set<int> libraryIds;

  /// Null when the members are plain roles instead of store agents: Swap,
  /// access and "Save as Party" are then left out.
  final ValueChanged<int>? onSwap;
  final ValueChanged<int>? onOpenAgent;
  final VoidCallback? onTalkToTeam;
  final VoidCallback? onRegenerate;
  final VoidCallback? onStartOver;
  final bool busy;

  const GmGuildBlock({
    super.key,
    required this.name,
    required this.team,
    this.onSwap,
    this.goal = '',
    this.seed = '',
    this.libraryIds = const {},
    this.onOpenAgent,
    this.onTalkToTeam,
    this.onRegenerate,
    this.onStartOver,
    this.busy = false,
  });

  @override
  Widget build(BuildContext context) {
    final c = context.colors;
    final l = context.l10n;
    final title = name.trim().isEmpty ? l.gmTeamFallbackName : name.trim();
    final cost = team.fold<double>(0, (sum, m) => sum + m.price);
    final crest = PaperCard(
      spec: PaperCardSpec.guild(
        name: title,
        seed: seed.isEmpty ? title.toLowerCase() : seed,
      ),
      semanticLabel: title,
    );
    final heading = Column(
      crossAxisAlignment: CrossAxisAlignment.start,
      children: [
        Text(
          l.gmAssembledBy.toUpperCase(),
          style: context.text.labelSmall!.copyWith(color: c.gold),
        ),
        const Gap(AppSpacing.x4),
        Text(title, style: context.text.titleMedium!.copyWith(color: c.textH)),
        if (goal.trim().isNotEmpty) ...[
          const Gap(AppSpacing.x4),
          Text(
            goal.trim(),
            maxLines: 3,
            overflow: TextOverflow.ellipsis,
            style: context.text.bodySmall!.copyWith(color: c.textM),
          ),
        ],
      ],
    );
    final members = LayoutBuilder(
      builder: (context, box) {
        // As many columns as fit at the minimum width, at most one per member.
        final cols = max(
          1,
          min(
            team.length,
            ((box.maxWidth + AppSpacing.x12) /
                    (kGmMemberMinWidth + AppSpacing.x12))
                .floor(),
          ),
        );
        final w = (box.maxWidth - AppSpacing.x12 * (cols - 1)) / cols;
        return Wrap(
          spacing: AppSpacing.x12,
          runSpacing: AppSpacing.x16,
          children: [
            for (var i = 0; i < team.length; i++)
              SizedBox(
                width: min(w, kGmCrestWidth),
                child: GmMemberCard(
                  member: team[i],
                  inCollection: libraryIds.contains(team[i].agentId),
                  onSwap: onSwap == null ? null : () => onSwap!(i),
                  onOpen: onOpenAgent != null && team[i].hasAgent
                      ? () => onOpenAgent!(team[i].agentId)
                      : null,
                ),
              ),
          ],
        );
      },
    );

    return LayoutBuilder(
      builder: (context, box) {
        final wide = box.maxWidth >= 520;
        final top = wide
            ? Row(
                crossAxisAlignment: CrossAxisAlignment.start,
                children: [
                  SizedBox(
                    width: kGmCrestWidth,
                    child: Column(
                      crossAxisAlignment: CrossAxisAlignment.start,
                      children: [crest, const Gap(AppSpacing.x10), heading],
                    ),
                  ),
                  const Gap(AppSpacing.x16),
                  Expanded(child: members),
                ],
              )
            : Column(
                crossAxisAlignment: CrossAxisAlignment.start,
                children: [
                  Row(
                    crossAxisAlignment: CrossAxisAlignment.start,
                    children: [
                      SizedBox(width: 64, child: crest),
                      const Gap(AppSpacing.x12),
                      Expanded(child: heading),
                    ],
                  ),
                  const Gap(AppSpacing.x14),
                  members,
                ],
              );
        return Column(
          crossAxisAlignment: CrossAxisAlignment.stretch,
          children: [
            top,
            const Gap(AppSpacing.x14),
            Divider(height: 1, color: c.hairline),
            const Gap(AppSpacing.x12),
            Wrap(
              spacing: AppSpacing.x12,
              runSpacing: AppSpacing.x10,
              alignment: WrapAlignment.spaceBetween,
              crossAxisAlignment: WrapCrossAlignment.center,
              children: [
                Wrap(
                  spacing: AppSpacing.x4,
                  crossAxisAlignment: WrapCrossAlignment.center,
                  children: [
                    Text(
                      [
                        onSwap == null
                            ? l.gmRoleCount('${team.length}')
                            : l.gmTeamCount('${team.length}'),
                        if (cost > 0) l.gmTeamCost(_credits(cost)),
                      ].join(' · '),
                      style: context.text.bodySmall!.copyWith(color: c.textM),
                    ),
                    if (onRegenerate != null)
                      TextLinkButton(
                        label: l.gmRegenerate,
                        color: c.gold,
                        onPressed: busy ? null : onRegenerate,
                      ),
                    if (onStartOver != null)
                      TextLinkButton(
                        label: l.gmStartOver,
                        color: c.textM,
                        onPressed: busy ? null : onStartOver,
                      ),
                  ],
                ),
                Wrap(
                  spacing: AppSpacing.x10,
                  runSpacing: AppSpacing.x8,
                  crossAxisAlignment: WrapCrossAlignment.center,
                  children: [
                    if (onTalkToTeam != null)
                      SecondaryButton(
                        label: l.gmTalkToTeam,
                        icon: LineIconGlyph.chat,
                        color: c.textH,
                        onPressed: onTalkToTeam,
                      ),
                    // Parties arrive with faz 10; until then the one output is
                    // visible but off.
                    if (onSwap != null) ...[
                      PrimaryButton(label: l.gmSaveAsParty, onPressed: null),
                      const PhaseTag(),
                    ],
                  ],
                ),
              ],
            ),
          ],
        );
      },
    );
  }
}

/// One member: the agent's paper card (tap opens the agent), then its role,
/// why Dungeon Master picked it, and whether it is yours, in the store or free.
class GmMemberCard extends StatelessWidget {
  final SuggestedMember member;
  final bool inCollection;

  /// Null for a role without a store agent; the access row goes with it.
  final VoidCallback? onSwap;
  final VoidCallback? onOpen;

  const GmMemberCard({
    super.key,
    required this.member,
    this.onSwap,
    this.inCollection = false,
    this.onOpen,
  });

  @override
  Widget build(BuildContext context) {
    final c = context.colors;
    final l = context.l10n;
    final access = inCollection
        ? l.gmAccessCollection
        : member.price > 0
            ? l.gmAccessStore(_credits(member.price))
            : l.gmAccessFree;
    return Column(
      crossAxisAlignment: CrossAxisAlignment.stretch,
      children: [
        PaperCard(
          spec: PaperCardSpec.agent(
            name: member.title,
            seed: '${member.agentId}',
            rarity: CharacterRarityExt.fromString(member.rarity),
            archetype: characterTypeFromString(member.characterType),
          ),
          onTap: onOpen,
        ),
        const Gap(AppSpacing.x8),
        if (member.role.isNotEmpty)
          Text(
            member.role,
            maxLines: 1,
            overflow: TextOverflow.ellipsis,
            style: context.text.labelLarge!.copyWith(color: c.textH),
          ),
        if (member.reason.isNotEmpty) ...[
          const Gap(AppSpacing.x2),
          Text(
            member.reason,
            maxLines: 2,
            overflow: TextOverflow.ellipsis,
            style:
                context.text.bodySmall!.copyWith(color: c.textM, height: 1.35),
          ),
        ],
        if (onSwap != null) ...[
          const Gap(AppSpacing.x6),
          Divider(height: 1, color: c.hairline),
          Row(
            children: [
              Expanded(
                child: Text(
                  access,
                  maxLines: 1,
                  overflow: TextOverflow.ellipsis,
                  style: context.text.bodySmall!.copyWith(color: c.textM),
                ),
              ),
              TextLinkButton(
                label: l.dungeonMasterSwap,
                color: c.gold,
                onPressed: onSwap,
              ),
            ],
          ),
        ],
      ],
    );
  }
}

// ═══════════════════════ CHATGPT-STYLE EMPTY CHAT PROMPT ═══════════════════════

/// Centered ChatGPT-style welcome hero and prompt view with starter chips and
/// rounded composer.
class GmEmptyChatPrompt extends StatefulWidget {
  final TextEditingController? controller;
  final ValueChanged<String>? onSelectPrompt;

  /// Null turns sending off.
  final ValueChanged<String>? onSend;

  /// Shown above the composer: why sending is off, or what went wrong.
  final Widget? notice;

  /// Placeholder of the composer; null shows the usual invitation.
  final String? hint;

  /// Starter prompts; null shows the platform's own four.
  final List<String>? examples;

  /// Line under the headline; null shows the platform's own.
  final String? subtitle;

  const GmEmptyChatPrompt({
    super.key,
    this.controller,
    this.onSelectPrompt,
    this.onSend,
    this.notice,
    this.hint,
    this.examples,
    this.subtitle,
  });

  @override
  State<GmEmptyChatPrompt> createState() => _GmEmptyChatPromptState();
}

class _GmEmptyChatPromptState extends State<GmEmptyChatPrompt> {
  late final TextEditingController _ctrl;
  bool _internalCtrl = false;

  @override
  void initState() {
    super.initState();
    if (widget.controller != null) {
      _ctrl = widget.controller!;
    } else {
      _ctrl = TextEditingController();
      _internalCtrl = true;
    }
  }

  @override
  void dispose() {
    if (_internalCtrl) {
      _ctrl.dispose();
    }
    super.dispose();
  }

  void _submit() {
    final text = _ctrl.text.trim();
    if (text.isEmpty) return;
    widget.onSend?.call(text);
  }

  @override
  Widget build(BuildContext context) {
    final c = context.colors;
    final examples = widget.examples ??
        [
          context.l10n.gmExample1,
          context.l10n.gmExample2,
          context.l10n.gmExample3,
          context.l10n.gmExample4,
        ];

    return Center(
      child: ConstrainedBox(
        constraints: const BoxConstraints(maxWidth: 780),
        child: SingleChildScrollView(
          padding: const EdgeInsets.symmetric(
            horizontal: AppSpacing.x24,
            vertical: AppSpacing.x32,
          ),
          child: Column(
            mainAxisSize: MainAxisSize.min,
            children: [
              Container(
                width: 52,
                height: 52,
                decoration: BoxDecoration(
                  gradient: LinearGradient(
                    begin: Alignment.topLeft,
                    end: Alignment.bottomRight,
                    colors: [c.primary, c.gold],
                  ),
                  borderRadius: BorderRadius.circular(AppRadius.lg),
                ),
                alignment: Alignment.center,
                child: const DungeonMasterMark(size: 36),
              ),
              const Gap(AppSpacing.x16),
              Text(
                context.l10n.gmEmptyChatTitle,
                textAlign: TextAlign.center,
                style: context.text.headlineMedium!.copyWith(
                  color: c.textH,
                  fontWeight: FontWeight.w700,
                ),
              ),
              const Gap(AppSpacing.x8),
              ConstrainedBox(
                constraints: const BoxConstraints(maxWidth: 520),
                child: Text(
                  widget.subtitle ?? context.l10n.gmEmptyChatSubtitle,
                  textAlign: TextAlign.center,
                  style: context.text.bodyMedium!.copyWith(color: c.textM),
                ),
              ),
              const Gap(AppSpacing.x28),
              // Quick starter prompt chips in a responsive grid
              LayoutBuilder(
                builder: (context, constraints) {
                  final isNarrow = constraints.maxWidth < 600;
                  return Wrap(
                    spacing: AppSpacing.x12,
                    runSpacing: AppSpacing.x12,
                    alignment: WrapAlignment.center,
                    children: [
                      for (final ex in examples)
                        SizedBox(
                          width: isNarrow
                              ? constraints.maxWidth
                              : (constraints.maxWidth - AppSpacing.x12) / 2,
                          child: _ExampleChip(
                            label: ex,
                            onTap: () {
                              _ctrl.text = ex;
                              widget.onSelectPrompt?.call(ex);
                            },
                          ),
                        ),
                    ],
                  );
                },
              ),
              const Gap(AppSpacing.x24),
              if (widget.notice != null) ...[
                widget.notice!,
                const Gap(AppSpacing.x12),
              ],
              // Rounded pill/card composer
              Container(
                padding: const EdgeInsets.fromLTRB(
                  AppSpacing.x16,
                  AppSpacing.x8,
                  AppSpacing.x8,
                  AppSpacing.x8,
                ),
                decoration: BoxDecoration(
                  color: c.card2,
                  borderRadius: BorderRadius.circular(AppRadius.xl),
                  border: Border.all(color: c.border2),
                  boxShadow: [
                    BoxShadow(
                      color: c.shadow.withValues(alpha: 0.15),
                      blurRadius: 16,
                      offset: const Offset(0, 4),
                    ),
                  ],
                ),
                child: Row(
                  children: [
                    Expanded(
                      child: Padding(
                        padding:
                            const EdgeInsets.symmetric(vertical: AppSpacing.x8),
                        child: AppTextField(
                          controller: _ctrl,
                          fieldStyle: AppFieldStyle.bare,
                          minLines: 1,
                          maxLines: 4,
                          onSubmitted: (_) => _submit(),
                          style:
                              context.text.bodyLarge!.copyWith(color: c.textH),
                          hint: widget.hint ??
                              context.l10n.dungeonMasterInputHint,
                        ),
                      ),
                    ),
                    const Gap(AppSpacing.x8),
                    Semantics(
                      button: true,
                      enabled: widget.onSend != null,
                      label: context.l10n.commonSend,
                      child: InkWell(
                        onTap: widget.onSend == null ? null : _submit,
                        borderRadius: BorderRadius.circular(AppRadius.pill),
                        child: Container(
                          width: 36,
                          height: 36,
                          decoration: BoxDecoration(
                            color:
                                widget.onSend == null ? c.border2 : c.primary,
                            shape: BoxShape.circle,
                          ),
                          alignment: Alignment.center,
                          child: LineIcon(
                            LineIconGlyph.arrowUp,
                            size: 16,
                            color: c.onPrimary,
                          ),
                        ),
                      ),
                    ),
                  ],
                ),
              ),
            ],
          ),
        ),
      ),
    );
  }
}

/// Panel displaying post-execution reflections for the active session, with an
/// action button to record a new reflection.
class GmReflectionsPanel extends StatelessWidget {
  final List<GuildSessionReflection> reflections;
  final VoidCallback? onAddReflection;

  const GmReflectionsPanel({
    super.key,
    required this.reflections,
    this.onAddReflection,
  });

  String _formatWhen(DateTime? at) {
    if (at == null) return '';
    final d = DateTime.now().difference(at);
    if (d.inMinutes < 60) return '${d.inMinutes}m';
    if (d.inHours < 24) return '${d.inHours}h';
    return '${d.inDays}d';
  }

  @override
  Widget build(BuildContext context) {
    final c = context.colors;
    return Container(
      padding: const EdgeInsets.all(AppSpacing.x16),
      decoration: BoxDecoration(
        color: c.card,
        borderRadius: BorderRadius.circular(AppRadius.lg),
        border: Border.all(color: c.border),
      ),
      child: Column(
        crossAxisAlignment: CrossAxisAlignment.start,
        children: [
          Row(
            children: [
              LineIcon(LineIconGlyph.sparkles, size: 16, color: c.gold),
              const Gap(AppSpacing.x8),
              Expanded(
                child: Text(
                  context.l10n.gmReflectionsTitle,
                  style: context.text.labelSmall!.copyWith(
                    color: c.gold,
                    fontWeight: FontWeight.w700,
                    letterSpacing: 0.5,
                  ),
                ),
              ),
              if (onAddReflection != null)
                SecondaryButton(
                  label: context.l10n.gmAddReflection,
                  icon: LineIconGlyph.plus,
                  onPressed: onAddReflection,
                ),
            ],
          ),
          const Gap(AppSpacing.x12),
          if (reflections.isEmpty)
            Container(
              padding: const EdgeInsets.all(AppSpacing.x16),
              alignment: Alignment.center,
              decoration: BoxDecoration(
                color: c.card2,
                borderRadius: BorderRadius.circular(AppRadius.md),
                border: Border.all(color: c.border),
              ),
              child: Row(
                mainAxisAlignment: MainAxisAlignment.center,
                children: [
                  LineIcon(LineIconGlyph.sparkles, size: 16, color: c.textM),
                  const Gap(AppSpacing.x8),
                  Flexible(
                    child: Text(
                      context.l10n.gmNoReflections,
                      style: context.text.bodyMedium!.copyWith(color: c.textM),
                      textAlign: TextAlign.center,
                    ),
                  ),
                ],
              ),
            )
          else
            for (final r in reflections) ...[
              Container(
                padding: const EdgeInsets.all(AppSpacing.x12),
                decoration: BoxDecoration(
                  color: c.card2,
                  borderRadius: BorderRadius.circular(AppRadius.md),
                  border: Border.all(color: c.border),
                ),
                child: Column(
                  crossAxisAlignment: CrossAxisAlignment.start,
                  children: [
                    Row(
                      children: [
                        Container(
                          padding: const EdgeInsets.symmetric(
                            horizontal: AppSpacing.x6,
                            vertical: AppSpacing.x2,
                          ),
                          decoration: BoxDecoration(
                            color: c.gold.withValues(alpha: 0.15),
                            borderRadius: BorderRadius.circular(AppRadius.xs),
                            border: Border.all(
                              color: c.gold.withValues(alpha: 0.4),
                            ),
                          ),
                          child: Text(
                            context.l10n.commonHashId(r.executionId),
                            style: context.text.labelSmall!.copyWith(
                              color: c.gold,
                              fontWeight: FontWeight.bold,
                            ),
                          ),
                        ),
                        if (r.createdAt != null) ...[
                          const Gap(AppSpacing.x8),
                          LineIcon(
                            LineIconGlyph.clock,
                            size: 12,
                            color: c.textM,
                          ),
                          const Gap(AppSpacing.x4),
                          Text(
                            _formatWhen(r.createdAt),
                            style: context.text.bodySmall!
                                .copyWith(color: c.textM),
                          ),
                        ],
                      ],
                    ),
                    const Gap(AppSpacing.x8),
                    Text(
                      r.summary,
                      style: context.text.bodyMedium!
                          .copyWith(color: c.textH, height: 1.4),
                    ),
                  ],
                ),
              ),
              const Gap(AppSpacing.x8),
            ],
        ],
      ),
    );
  }
}

// ═══════════════════════ STRUCTURED WORK VIEW ═══════════════════════

/// Structured workspace for `Çalışma` mode showing active project context,
/// proposed team roster, and plan details.
class GmWorkView extends StatelessWidget {
  final DungeonMasterProject? project;
  final VoidCallback? onEditProject;
  final String goal;
  final List<SuggestedMember> team;

  /// Null for a team of plain roles, see [GmGuildBlock.onSwap].
  final ValueChanged<int>? onSwap;
  final List<GuildPlanStep>? plan;
  final List<GuildOwnerAssignment>? owners;
  final List<String>? risks;
  final List<String>? successCriteria;
  final String? planSummary;
  final List<GuildSessionReflection> reflections;
  final VoidCallback? onAddReflection;
  final String teamName;
  final String teamSeed;
  final Set<int> libraryIds;
  final ValueChanged<int>? onOpenAgent;
  final VoidCallback? onTalkToTeam;
  final VoidCallback? onRegenerate;
  final VoidCallback? onStartOver;
  final bool busy;
  final VoidCallback? onSwitchToChat;

  const GmWorkView({
    super.key,
    this.project,
    this.onEditProject,
    this.goal = '',
    required this.team,
    this.onSwap,
    this.plan,
    this.owners,
    this.risks,
    this.successCriteria,
    this.planSummary,
    this.reflections = const [],
    this.onAddReflection,
    this.teamName = '',
    this.teamSeed = '',
    this.libraryIds = const {},
    this.onOpenAgent,
    this.onTalkToTeam,
    this.onRegenerate,
    this.onStartOver,
    this.busy = false,
    this.onSwitchToChat,
  });

  @override
  Widget build(BuildContext context) {
    final c = context.colors;

    if (team.isEmpty) {
      return Center(
        child: SingleChildScrollView(
          padding: const EdgeInsets.all(AppSpacing.x32),
          child: Column(
            mainAxisSize: MainAxisSize.min,
            children: [
              if (project != null) ...[
                ConstrainedBox(
                  constraints: const BoxConstraints(maxWidth: 640),
                  child: _ProjectContextCard(
                    project: project!,
                    onEdit: onEditProject,
                  ),
                ),
                const Gap(AppSpacing.x24),
              ],
              Container(
                width: 64,
                height: 64,
                decoration: BoxDecoration(
                  color: c.card2,
                  borderRadius: BorderRadius.circular(AppRadius.xl),
                  border: Border.all(color: c.border),
                ),
                alignment: Alignment.center,
                child:
                    LineIcon(LineIconGlyph.network, size: 28, color: c.textM),
              ),
              const Gap(AppSpacing.x16),
              ConstrainedBox(
                constraints: const BoxConstraints(maxWidth: 440),
                child: Text(
                  context.l10n.gmWorkNoTeam,
                  textAlign: TextAlign.center,
                  style: context.text.bodyMedium!.copyWith(color: c.textM),
                ),
              ),
              if (onSwitchToChat != null) ...[
                const Gap(AppSpacing.x20),
                PrimaryButton(
                  label: context.l10n.gmSwitchToChat,
                  icon: LineIconGlyph.chat,
                  onPressed: onSwitchToChat,
                ),
              ],
            ],
          ),
        ),
      );
    }

    final hasPlan = plan != null && plan!.isNotEmpty;
    final hasOwners = owners != null && owners!.isNotEmpty;
    final hasRisks = risks != null && risks!.isNotEmpty;
    final hasSuccessCriteria =
        successCriteria != null && successCriteria!.isNotEmpty;

    return LayoutBuilder(
      builder: (context, constraints) {
        final pad = AppSpacing.screenH(constraints.maxWidth);
        return SingleChildScrollView(
          padding:
              EdgeInsets.symmetric(horizontal: pad, vertical: AppSpacing.x24),
          child: Column(
            crossAxisAlignment: CrossAxisAlignment.stretch,
            children: [
              // 1. Active project context card
              if (project != null) ...[
                _ProjectContextCard(project: project!, onEdit: onEditProject),
                const Gap(AppSpacing.x20),
              ],

              // 2. Current goal / problem card
              if (goal.isNotEmpty) ...[
                Container(
                  padding: const EdgeInsets.all(AppSpacing.x16),
                  decoration: BoxDecoration(
                    color: c.card2,
                    borderRadius: BorderRadius.circular(AppRadius.lg),
                    border: Border.all(color: c.border),
                  ),
                  child: Column(
                    crossAxisAlignment: CrossAxisAlignment.start,
                    children: [
                      Text(
                        context.l10n.gmGoalCardTitle,
                        style: context.text.labelSmall!.copyWith(color: c.gold),
                      ),
                      const Gap(AppSpacing.x8),
                      Text(
                        goal,
                        style: context.text.bodyLarge!.copyWith(color: c.textH),
                      ),
                    ],
                  ),
                ),
                const Gap(AppSpacing.x20),
              ],

              // 3. The assembled team, same block as in the chat
              Container(
                padding: const EdgeInsets.all(AppSpacing.x16),
                decoration: BoxDecoration(
                  color: c.card,
                  borderRadius: BorderRadius.circular(AppRadius.lg),
                  border: Border.all(color: c.border),
                ),
                // The goal card above already states the goal.
                child: GmGuildBlock(
                  name: teamName,
                  seed: teamSeed,
                  team: team,
                  libraryIds: libraryIds,
                  onSwap: onSwap,
                  onOpenAgent: onOpenAgent,
                  onTalkToTeam: onTalkToTeam,
                  onRegenerate: onRegenerate,
                  onStartOver: onStartOver,
                  busy: busy,
                ),
              ),
              const Gap(AppSpacing.x20),

              // 4. Action Plan: numbered steps with badge, title, description
              if (hasPlan) ...[
                Container(
                  padding: const EdgeInsets.all(AppSpacing.x16),
                  decoration: BoxDecoration(
                    color: c.card,
                    borderRadius: BorderRadius.circular(AppRadius.lg),
                    border: Border.all(color: c.border),
                  ),
                  child: Column(
                    crossAxisAlignment: CrossAxisAlignment.start,
                    children: [
                      Row(
                        children: [
                          LineIcon(
                            LineIconGlyph.workflow,
                            size: 15,
                            color: c.gold,
                          ),
                          const Gap(AppSpacing.x6),
                          Text(
                            context.l10n.gmPlanActionPlan,
                            style: context.text.labelSmall!.copyWith(
                              color: c.gold,
                              fontWeight: FontWeight.w700,
                              letterSpacing: 0.5,
                            ),
                          ),
                        ],
                      ),
                      const Gap(AppSpacing.x12),
                      for (final s in plan!) ...[
                        Row(
                          crossAxisAlignment: CrossAxisAlignment.start,
                          children: [
                            Container(
                              width: 24,
                              height: 24,
                              decoration: BoxDecoration(
                                color: c.card2,
                                shape: BoxShape.circle,
                                border: Border.all(color: c.gold),
                              ),
                              alignment: Alignment.center,
                              child: Text(
                                s.step.toString(),
                                style: context.text.labelSmall!.copyWith(
                                  color: c.gold,
                                  fontWeight: FontWeight.bold,
                                ),
                              ),
                            ),
                            const Gap(AppSpacing.x10),
                            Expanded(
                              child: Column(
                                crossAxisAlignment: CrossAxisAlignment.start,
                                children: [
                                  Text(
                                    s.title,
                                    style: context.text.titleSmall!.copyWith(
                                      color: c.textH,
                                      fontWeight: FontWeight.w600,
                                    ),
                                  ),
                                  if (s.description.isNotEmpty) ...[
                                    const Gap(AppSpacing.x2),
                                    Text(
                                      s.description,
                                      style: context.text.bodySmall!.copyWith(
                                        color: c.textM,
                                        height: 1.35,
                                      ),
                                    ),
                                  ],
                                ],
                              ),
                            ),
                          ],
                        ),
                        const Gap(AppSpacing.x10),
                      ],
                    ],
                  ),
                ),
                const Gap(AppSpacing.x20),
              ],

              // 5. Owner Assignments: character type bar/badge, role, responsibility
              if (hasOwners) ...[
                Container(
                  padding: const EdgeInsets.all(AppSpacing.x16),
                  decoration: BoxDecoration(
                    color: c.card,
                    borderRadius: BorderRadius.circular(AppRadius.lg),
                    border: Border.all(color: c.border),
                  ),
                  child: Column(
                    crossAxisAlignment: CrossAxisAlignment.start,
                    children: [
                      Row(
                        children: [
                          LineIcon(
                            LineIconGlyph.guilds,
                            size: 15,
                            color: c.gold,
                          ),
                          const Gap(AppSpacing.x6),
                          Text(
                            context.l10n.gmPlanOwners,
                            style: context.text.labelSmall!.copyWith(
                              color: c.gold,
                              fontWeight: FontWeight.w700,
                              letterSpacing: 0.5,
                            ),
                          ),
                        ],
                      ),
                      const Gap(AppSpacing.x12),
                      for (final o in owners!) ...[
                        Container(
                          padding: const EdgeInsets.symmetric(
                            horizontal: AppSpacing.x10,
                            vertical: AppSpacing.x8,
                          ),
                          decoration: BoxDecoration(
                            color: c.card2,
                            borderRadius: BorderRadius.circular(AppRadius.sm),
                            border: Border.all(color: c.border),
                          ),
                          child: Row(
                            children: [
                              Container(
                                width: 4,
                                height: 28,
                                decoration: BoxDecoration(
                                  color: _accentFor(o.type),
                                  borderRadius:
                                      BorderRadius.circular(AppRadius.xs),
                                ),
                              ),
                              const Gap(AppSpacing.x8),
                              AppChip(
                                label: _archetypeLabel(o.type),
                                accentColor: _accentFor(o.type),
                                dense: true,
                              ),
                              const Gap(AppSpacing.x10),
                              Expanded(
                                child: Column(
                                  crossAxisAlignment: CrossAxisAlignment.start,
                                  children: [
                                    if (o.role.isNotEmpty)
                                      Text(
                                        o.role,
                                        style:
                                            context.text.titleSmall!.copyWith(
                                          color: c.textH,
                                          fontWeight: FontWeight.w600,
                                        ),
                                      ),
                                    if (o.responsibility.isNotEmpty) ...[
                                      const Gap(AppSpacing.x2),
                                      Text(
                                        o.responsibility,
                                        style: context.text.bodySmall!.copyWith(
                                          color: c.textM,
                                          height: 1.35,
                                        ),
                                      ),
                                    ],
                                  ],
                                ),
                              ),
                            ],
                          ),
                        ),
                        const Gap(AppSpacing.x8),
                      ],
                    ],
                  ),
                ),
                const Gap(AppSpacing.x20),
              ],

              // 6. Identified Risks: warning icon + risk string
              if (hasRisks) ...[
                Container(
                  padding: const EdgeInsets.all(AppSpacing.x16),
                  decoration: BoxDecoration(
                    color: c.card,
                    borderRadius: BorderRadius.circular(AppRadius.lg),
                    border: Border.all(color: c.border),
                  ),
                  child: Column(
                    crossAxisAlignment: CrossAxisAlignment.start,
                    children: [
                      Row(
                        children: [
                          LineIcon(
                            LineIconGlyph.alert,
                            size: 15,
                            color: c.warning,
                          ),
                          const Gap(AppSpacing.x6),
                          Text(
                            context.l10n.gmPlanRisks,
                            style: context.text.labelSmall!.copyWith(
                              color: c.warning,
                              fontWeight: FontWeight.w700,
                              letterSpacing: 0.5,
                            ),
                          ),
                        ],
                      ),
                      const Gap(AppSpacing.x10),
                      for (final r in risks!) ...[
                        Row(
                          crossAxisAlignment: CrossAxisAlignment.start,
                          children: [
                            LineIcon(
                              LineIconGlyph.alert,
                              size: 14,
                              color: c.warning,
                            ),
                            const Gap(AppSpacing.x8),
                            Expanded(
                              child: Text(
                                r,
                                style: context.text.bodyMedium!.copyWith(
                                  color: c.textB,
                                  height: 1.4,
                                ),
                              ),
                            ),
                          ],
                        ),
                        const Gap(AppSpacing.x6),
                      ],
                    ],
                  ),
                ),
                const Gap(AppSpacing.x20),
              ],

              // 7. Success Criteria: check icon + criterion string
              if (hasSuccessCriteria) ...[
                Container(
                  padding: const EdgeInsets.all(AppSpacing.x16),
                  decoration: BoxDecoration(
                    color: c.card,
                    borderRadius: BorderRadius.circular(AppRadius.lg),
                    border: Border.all(color: c.border),
                  ),
                  child: Column(
                    crossAxisAlignment: CrossAxisAlignment.start,
                    children: [
                      Row(
                        children: [
                          LineIcon(
                            LineIconGlyph.check,
                            size: 15,
                            color: c.success,
                          ),
                          const Gap(AppSpacing.x6),
                          Text(
                            context.l10n.gmPlanSuccess,
                            style: context.text.labelSmall!.copyWith(
                              color: c.success,
                              fontWeight: FontWeight.w700,
                              letterSpacing: 0.5,
                            ),
                          ),
                        ],
                      ),
                      const Gap(AppSpacing.x10),
                      for (final sc in successCriteria!) ...[
                        Row(
                          crossAxisAlignment: CrossAxisAlignment.start,
                          children: [
                            LineIcon(
                              LineIconGlyph.check,
                              size: 14,
                              color: c.success,
                            ),
                            const Gap(AppSpacing.x8),
                            Expanded(
                              child: Text(
                                sc,
                                style: context.text.bodyMedium!.copyWith(
                                  color: c.textB,
                                  height: 1.4,
                                ),
                              ),
                            ),
                          ],
                        ),
                        const Gap(AppSpacing.x6),
                      ],
                    ],
                  ),
                ),
                const Gap(AppSpacing.x20),
              ],

              // 8. Fallback plan summary if structured items are empty
              if (!hasPlan &&
                  !hasOwners &&
                  !hasRisks &&
                  !hasSuccessCriteria &&
                  planSummary != null &&
                  planSummary!.isNotEmpty) ...[
                Container(
                  padding: const EdgeInsets.all(AppSpacing.x16),
                  decoration: BoxDecoration(
                    color: c.card,
                    borderRadius: BorderRadius.circular(AppRadius.lg),
                    border: Border.all(color: c.border),
                  ),
                  child: Column(
                    crossAxisAlignment: CrossAxisAlignment.start,
                    children: [
                      Text(
                        context.l10n.gmPlanExplain,
                        style: context.text.labelSmall!.copyWith(color: c.gold),
                      ),
                      const Gap(AppSpacing.x8),
                      Text(
                        planSummary!,
                        style: context.text.bodyMedium!.copyWith(
                          color: c.textB,
                          height: 1.4,
                        ),
                      ),
                    ],
                  ),
                ),
                const Gap(AppSpacing.x20),
              ],

              // 9. Reflections Panel
              if (reflections.isNotEmpty || onAddReflection != null)
                GmReflectionsPanel(
                  reflections: reflections,
                  onAddReflection: onAddReflection,
                ),
            ],
          ),
        );
      },
    );
  }
}

class _ProjectContextCard extends StatelessWidget {
  final DungeonMasterProject project;
  final VoidCallback? onEdit;

  const _ProjectContextCard({required this.project, this.onEdit});

  @override
  Widget build(BuildContext context) {
    final c = context.colors;
    final hasLore = project.loreId != null && project.loreId! > 0;
    final hasToolsets = project.toolsetSlugs.isNotEmpty;

    return Container(
      padding: const EdgeInsets.all(AppSpacing.x16),
      decoration: BoxDecoration(
        color: c.card,
        borderRadius: BorderRadius.circular(AppRadius.lg),
        border: Border.all(color: c.gold.withValues(alpha: 0.3)),
      ),
      child: Column(
        crossAxisAlignment: CrossAxisAlignment.start,
        children: [
          Row(
            children: [
              LineIcon(LineIconGlyph.folder, size: 15, color: c.gold),
              const Gap(AppSpacing.x6),
              Text(
                context.l10n.gmProjectContextCardTitle,
                style: context.text.labelSmall!.copyWith(
                  color: c.gold,
                  fontWeight: FontWeight.w700,
                  letterSpacing: 0.5,
                ),
              ),
              const Spacer(),
              if (onEdit != null)
                AppIconButton(
                  icon: LineIconGlyph.pencil,
                  size: AppIconButtonSize.xs,
                  tooltip: context.l10n.gmEditProject,
                  onPressed: onEdit!,
                ),
            ],
          ),
          const Gap(AppSpacing.x8),
          Text(
            project.name,
            style: context.text.titleMedium!.copyWith(
              color: c.textH,
              fontWeight: FontWeight.w600,
            ),
          ),
          if (project.customInstructions.isNotEmpty) ...[
            const Gap(AppSpacing.x4),
            Text(
              project.customInstructions,
              style: context.text.bodyMedium!.copyWith(
                color: c.textB,
                height: 1.4,
              ),
            ),
          ],
          if (hasLore || hasToolsets) ...[
            const Gap(AppSpacing.x12),
            Wrap(
              spacing: AppSpacing.x8,
              runSpacing: AppSpacing.x6,
              crossAxisAlignment: WrapCrossAlignment.center,
              children: [
                if (hasLore)
                  AppBadge(
                    label: context.l10n.embassyUiLoreId(project.loreId!),
                    color: c.gold,
                    icon: LineIconGlyph.sparkles,
                    tooltip: context.l10n.embassyUiLoreBound(project.loreId!),
                  ),
                if (hasToolsets)
                  for (final slug in project.toolsetSlugs)
                    AppBadge(
                      label: slug,
                      color: c.olive,
                      icon: LineIconGlyph.wrench,
                      mono: true,
                      tooltip: context.l10n.embassyUiToolsBound(slug),
                    ),
              ],
            ),
          ],
        ],
      ),
    );
  }
}

// ═══════════════════════ CHAT COMPOSER & AUTOCOMPLETE ═══════════════════════

/// Full-featured chat composer with inline '@' keyboard autocomplete popup,
/// supporting Up/Down arrow selection, Enter/Tab completion, Escape dismissal,
/// and pointer tap selection.
class GmChatComposer extends StatefulWidget {
  final TextEditingController controller;
  final VoidCallback onSend;
  final List<SuggestedMember> team;
  final int? selectedTarget;
  final ValueChanged<int?>? onSelectTarget;
  final FocusNode? focusNode;
  final bool enabled;

  /// Placeholder; null shows the usual invitation.
  final String? hint;

  const GmChatComposer({
    super.key,
    required this.controller,
    required this.onSend,
    this.team = const [],
    this.selectedTarget,
    this.onSelectTarget,
    this.focusNode,
    this.enabled = true,
    this.hint,
  });

  @override
  State<GmChatComposer> createState() => _GmChatComposerState();
}

class _GmChatComposerState extends State<GmChatComposer> {
  late FocusNode _focusNode;
  bool _ownsFocusNode = false;

  MentionMatch? _currentMatch;
  List<MentionCandidate> _filteredCandidates = const [];
  int _selectedIndex = -1;
  bool _showPopup = false;

  @override
  void initState() {
    super.initState();
    if (widget.focusNode != null) {
      _focusNode = widget.focusNode!;
    } else {
      _focusNode = FocusNode(onKeyEvent: _onKey);
      _ownsFocusNode = true;
    }
    _focusNode.addListener(_onFocusChanged);
    widget.controller.addListener(_onTextChanged);
  }

  @override
  void didUpdateWidget(covariant GmChatComposer oldWidget) {
    super.didUpdateWidget(oldWidget);
    if (oldWidget.controller != widget.controller) {
      oldWidget.controller.removeListener(_onTextChanged);
      widget.controller.addListener(_onTextChanged);
    }
    if (oldWidget.team != widget.team) {
      _evaluateMention();
    }
  }

  @override
  void dispose() {
    widget.controller.removeListener(_onTextChanged);
    _focusNode.removeListener(_onFocusChanged);
    if (_ownsFocusNode) {
      _focusNode.dispose();
    }
    super.dispose();
  }

  void _onFocusChanged() {
    if (!_focusNode.hasFocus && _showPopup) {
      setState(() => _showPopup = false);
    }
  }

  void _onTextChanged() {
    _evaluateMention();
  }

  void _evaluateMention() {
    if (!_focusNode.hasFocus) {
      if (_showPopup) setState(() => _showPopup = false);
      return;
    }

    final text = widget.controller.text;
    final cursor = widget.controller.selection.baseOffset;
    final match = MentionFilter.extractMention(text, cursor);

    if (match.isMentioning && widget.team.isNotEmpty) {
      final allCandidates = MentionFilter.buildCandidates(
        widget.team,
      );
      final filtered = MentionFilter.filterCandidates(
        query: match.query,
        candidates: allCandidates,
        limit: 8,
      );

      setState(() {
        _currentMatch = match;
        _filteredCandidates = filtered;
        _selectedIndex = filtered.isNotEmpty ? 0 : -1;
        _showPopup = filtered.isNotEmpty;
      });
    } else {
      if (_showPopup) {
        setState(() {
          _currentMatch = null;
          _filteredCandidates = const [];
          _selectedIndex = -1;
          _showPopup = false;
        });
      }
    }
  }

  KeyEventResult _onKey(FocusNode node, KeyEvent event) {
    if (event is! KeyDownEvent && event is! KeyRepeatEvent) {
      return KeyEventResult.ignored;
    }
    if (!_showPopup || _filteredCandidates.isEmpty) {
      return KeyEventResult.ignored;
    }

    if (event.logicalKey == LogicalKeyboardKey.escape) {
      setState(() {
        _showPopup = false;
        _currentMatch = null;
        _selectedIndex = -1;
      });
      return KeyEventResult.handled;
    }

    if (event.logicalKey == LogicalKeyboardKey.arrowDown) {
      setState(() {
        _selectedIndex = (_selectedIndex + 1) % _filteredCandidates.length;
      });
      return KeyEventResult.handled;
    }

    if (event.logicalKey == LogicalKeyboardKey.arrowUp) {
      setState(() {
        _selectedIndex = (_selectedIndex - 1 + _filteredCandidates.length) %
            _filteredCandidates.length;
      });
      return KeyEventResult.handled;
    }

    if (event.logicalKey == LogicalKeyboardKey.enter ||
        event.logicalKey == LogicalKeyboardKey.tab) {
      if (_selectedIndex >= 0 && _selectedIndex < _filteredCandidates.length) {
        _applyCandidate(_filteredCandidates[_selectedIndex]);
        return KeyEventResult.handled;
      }
    }

    return KeyEventResult.ignored;
  }

  void _applyCandidate(MentionCandidate candidate) {
    final match = _currentMatch;
    final range = match?.replaceRange;
    if (range != null) {
      final result = MentionFilter.applyCandidate(
        text: widget.controller.text,
        range: range,
        candidate: candidate,
      );
      widget.controller.value = TextEditingValue(
        text: result.text,
        selection: TextSelection.collapsed(offset: result.newCursorPosition),
      );
    }
    widget.onSelectTarget?.call(candidate.agentId);

    setState(() {
      _showPopup = false;
      _currentMatch = null;
      _filteredCandidates = const [];
      _selectedIndex = -1;
    });
    _focusNode.requestFocus();
  }

  @override
  Widget build(BuildContext context) {
    final c = context.colors;

    return Container(
      padding: EdgeInsets.fromLTRB(
        AppSpacing.x18,
        AppSpacing.x12,
        AppSpacing.x18,
        max(AppSpacing.x12, MediaQuery.paddingOf(context).bottom),
      ),
      decoration: BoxDecoration(
        color: c.surface,
        border: Border(top: BorderSide(color: c.hairline)),
      ),
      child: Center(
        child: ConstrainedBox(
          constraints: const BoxConstraints(maxWidth: 760),
          child: Column(
            mainAxisSize: MainAxisSize.min,
            crossAxisAlignment: CrossAxisAlignment.stretch,
            children: [
              if (_showPopup && _filteredCandidates.isNotEmpty) ...[
                _MentionCandidatePopup(
                  candidates: _filteredCandidates,
                  selectedIndex: _selectedIndex,
                  onSelect: _applyCandidate,
                ),
                const Gap(AppSpacing.x8),
              ],
              Container(
                padding: const EdgeInsets.fromLTRB(
                  AppSpacing.x14,
                  AppSpacing.x8,
                  AppSpacing.x8,
                  AppSpacing.x8,
                ),
                decoration: BoxDecoration(
                  color: c.bg,
                  borderRadius: BorderRadius.circular(AppRadius.lg),
                  border: Border.all(color: c.border),
                ),
                child: Row(
                  crossAxisAlignment: CrossAxisAlignment.end,
                  children: [
                    Expanded(
                      child: Padding(
                        padding:
                            const EdgeInsets.symmetric(vertical: AppSpacing.x7),
                        child: Focus(
                          onKeyEvent: _ownsFocusNode ? null : _onKey,
                          child: AppTextField(
                            controller: widget.controller,
                            focusNode: _focusNode,
                            enabled: widget.enabled,
                            maxLines: 4,
                            minLines: 1,
                            fieldStyle: AppFieldStyle.bare,
                            style: context.text.bodyMedium!
                                .copyWith(color: c.textH),
                            hint: widget.hint ??
                                context.l10n.dungeonMasterInputHint,
                            onSubmitted: (_) {
                              if (!_showPopup) widget.onSend();
                            },
                          ),
                        ),
                      ),
                    ),
                    const Gap(AppSpacing.x8),
                    _SendBtn(onTap: widget.enabled ? widget.onSend : () {}),
                  ],
                ),
              ),
            ],
          ),
        ),
      ),
    );
  }
}

class _MentionCandidatePopup extends StatelessWidget {
  final List<MentionCandidate> candidates;
  final int selectedIndex;
  final ValueChanged<MentionCandidate> onSelect;

  const _MentionCandidatePopup({
    required this.candidates,
    required this.selectedIndex,
    required this.onSelect,
  });

  @override
  Widget build(BuildContext context) {
    final c = context.colors;

    return Container(
      constraints: const BoxConstraints(maxHeight: 230),
      decoration: BoxDecoration(
        color: c.card,
        borderRadius: BorderRadius.circular(AppRadius.lg),
        border: Border.all(color: c.border2),
        boxShadow: AppShadows.md(context),
      ),
      clipBehavior: Clip.antiAlias,
      child: Column(
        mainAxisSize: MainAxisSize.min,
        crossAxisAlignment: CrossAxisAlignment.stretch,
        children: [
          Container(
            padding: const EdgeInsets.symmetric(
              horizontal: AppSpacing.x12,
              vertical: AppSpacing.x8,
            ),
            decoration: BoxDecoration(
              color: c.card2,
              border: Border(bottom: BorderSide(color: c.hairline)),
            ),
            child: Row(
              children: [
                LineIcon(LineIconGlyph.sparkles, size: 13, color: c.gold),
                const Gap(AppSpacing.x6),
                Text(
                  context.l10n.gmMentionPopupTitle,
                  style: context.text.labelSmall!.copyWith(
                    color: c.gold,
                    fontWeight: FontWeight.w700,
                  ),
                ),
              ],
            ),
          ),
          Flexible(
            child: ListView.separated(
              shrinkWrap: true,
              padding: const EdgeInsets.symmetric(vertical: AppSpacing.x4),
              itemCount: candidates.length,
              separatorBuilder: (_, __) =>
                  Divider(height: 1, color: c.hairline),
              itemBuilder: (context, i) {
                final cand = candidates[i];
                final isSelected = i == selectedIndex;
                return InkWell(
                  onTap: () => onSelect(cand),
                  child: Container(
                    padding: const EdgeInsets.symmetric(
                      horizontal: AppSpacing.x12,
                      vertical: AppSpacing.x8,
                    ),
                    color: isSelected
                        ? c.primary.withValues(alpha: 0.14)
                        : AppColors.transparent,
                    child: Row(
                      children: [
                        Container(
                          width: 24,
                          height: 24,
                          decoration: BoxDecoration(
                            color: cand.isAllTeam
                                ? c.gold.withValues(alpha: 0.2)
                                : _accentFor(cand.characterType ?? '')
                                    .withValues(alpha: 0.2),
                            shape: BoxShape.circle,
                          ),
                          alignment: Alignment.center,
                          child: LineIcon(
                            cand.isAllTeam
                                ? LineIconGlyph.guilds
                                : LineIconGlyph.bot,
                            size: 13,
                            color: cand.isAllTeam
                                ? c.gold
                                : _accentFor(cand.characterType ?? ''),
                          ),
                        ),
                        const Gap(AppSpacing.x8),
                        Expanded(
                          child: Column(
                            crossAxisAlignment: CrossAxisAlignment.start,
                            children: [
                              Text(
                                cand.mentionText,
                                style: context.text.bodyMedium!.copyWith(
                                  color: isSelected ? c.textH : c.textB,
                                  fontWeight: isSelected
                                      ? FontWeight.w700
                                      : FontWeight.w500,
                                ),
                              ),
                              if (cand.isAllTeam)
                                Text(
                                  context.l10n.gmMentionAllTeamDesc,
                                  style: context.text.bodySmall!
                                      .copyWith(color: c.textM),
                                )
                              else if (cand.characterType != null)
                                Text(
                                  _archetypeLabel(cand.characterType!),
                                  style: context.text.bodySmall!.copyWith(
                                    color: _accentFor(cand.characterType!),
                                  ),
                                ),
                            ],
                          ),
                        ),
                        if (isSelected)
                          LineIcon(
                            LineIconGlyph.arrowRight,
                            size: 13,
                            color: c.primary,
                          ),
                      ],
                    ),
                  ),
                );
              },
            ),
          ),
        ],
      ),
    );
  }
}

class _SendBtn extends StatelessWidget {
  final VoidCallback onTap;
  const _SendBtn({required this.onTap});

  @override
  Widget build(BuildContext context) {
    final c = context.colors;
    return Semantics(
      button: true,
      enabled: true,
      label: context.l10n.dungeonMasterSend,
      excludeSemantics: true,
      child: InkWell(
        onTap: onTap,
        borderRadius: BorderRadius.circular(AppRadius.sm),
        child: Container(
          width: 36,
          height: 36,
          decoration: BoxDecoration(
            color: c.primary,
            borderRadius: BorderRadius.circular(AppRadius.sm),
          ),
          alignment: Alignment.center,
          child: LineIcon(LineIconGlyph.arrowUp, size: 18, color: c.onPrimary),
        ),
      ),
    );
  }
}
