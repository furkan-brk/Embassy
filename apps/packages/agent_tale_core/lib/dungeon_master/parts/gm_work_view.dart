// Work mode: the team, its tasks and the project context in one page.
part of '../dungeon_master_parts.dart';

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
                child: LineIcon(
                  LineIconGlyph.network,
                  size: 28,
                  color: c.textM,
                ),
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
          padding: EdgeInsets.symmetric(
            horizontal: pad,
            vertical: AppSpacing.x24,
          ),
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
                                  borderRadius: BorderRadius.circular(
                                    AppRadius.xs,
                                  ),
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
