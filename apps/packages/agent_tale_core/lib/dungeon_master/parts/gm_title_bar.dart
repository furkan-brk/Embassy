// Title bar of Dungeon Master: session name, active project and the
// chat/work switch.
part of '../dungeon_master_parts.dart';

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
                            style: context.text.bodyMedium!.copyWith(
                              color: c.textM,
                            ),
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
                  child: LineIcon(
                    LineIconGlyph.close,
                    size: 12,
                    color: c.textM,
                  ),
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
