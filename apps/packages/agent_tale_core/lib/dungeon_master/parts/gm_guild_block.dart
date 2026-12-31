// The proposed team drawn as a guild: its crest and one card per member.
part of '../dungeon_master_parts.dart';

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
                  spacing: AppSpacing.x8,
                  runSpacing: AppSpacing.x8,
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
                        onPressed: busy ? null : onRegenerate,
                      ),
                    if (onStartOver != null)
                      TextLinkButton(
                        label: l.gmStartOver,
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
            style: context.text.bodySmall!.copyWith(
              color: c.textM,
              height: 1.35,
            ),
          ),
        ],
        if (onSwap != null) ...[
          const Gap(AppSpacing.x6),
          Divider(height: 1, color: c.hairline),
          const Gap(AppSpacing.x8),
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
              const Gap(AppSpacing.x8),
              TextLinkButton(
                label: l.dungeonMasterSwap,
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
