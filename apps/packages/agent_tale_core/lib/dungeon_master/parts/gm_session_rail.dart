// Left rail: projects and the sessions under them.
part of '../dungeon_master_parts.dart';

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
                  padding: const EdgeInsets.symmetric(
                    horizontal: AppSpacing.x12,
                  ),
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
