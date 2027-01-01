// The proposed team: one card per member, drawn as its character.
part of '../dungeon_master_parts.dart';

/// Size of the figure on a member card, and where one card fills the column.
const Size _kGmFigure = Size(112, 179);
const Size _kGmFigureNarrow = Size(92, 147);

/// "8", "2.5" — credits without a trailing ".0".
String _credits(double v) =>
    v == v.roundToDouble() ? v.toStringAsFixed(0) : v.toStringAsFixed(1);

/// A member's face: the host's character ([GmPortraits]) or a plain icon.
class GmMemberAvatar extends StatelessWidget {
  final int agentId;
  final String type;
  final double size;

  const GmMemberAvatar({
    super.key,
    this.agentId = 0,
    required this.type,
    this.size = _kGmAvatar,
  });

  @override
  Widget build(BuildContext context) {
    final accent = _accentFor(type);
    final fallback = ColoredBox(
      color: accent.withValues(alpha: 0.16),
      child: Center(
        child: LineIcon(LineIconGlyph.bot, size: size * 0.55, color: accent),
      ),
    );
    return ClipRRect(
      borderRadius: BorderRadius.circular(AppRadius.sm),
      child: SizedBox.square(
        dimension: size,
        child: GmPortraits.of(context)?.call(
              context,
              agentId: agentId,
              type: type,
              size: Size.square(size),
              crop: GmPortraitCrop.bust,
              fallback: fallback,
            ) ??
            fallback,
      ),
    );
  }
}

/// The team Dungeon Master put together: one card per member, two in a row
/// where they fit. Store teams add their size and cost and "Save as Party"
/// (not built yet, so disabled and marked Planned).
class GmGuildBlock extends StatelessWidget {
  final String name;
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
    final cost = team.fold<double>(0, (sum, m) => sum + m.price);
    final title = name.trim();
    final store = onSwap != null;
    return Column(
      crossAxisAlignment: CrossAxisAlignment.stretch,
      children: [
        Wrap(
          spacing: AppSpacing.x8,
          crossAxisAlignment: WrapCrossAlignment.center,
          children: [
            _GmHeading(l.gmTeamHeading),
            if (title.isNotEmpty)
              Text(
                title,
                style: context.text.bodyMedium!.copyWith(color: c.textM),
              ),
          ],
        ),
        const Gap(AppSpacing.x16),
        LayoutBuilder(
          builder: (context, box) {
            final width = box.maxWidth >= _kGmTwoColumns
                ? (box.maxWidth - AppSpacing.x20) / 2
                : box.maxWidth;
            return Wrap(
              spacing: AppSpacing.x20,
              runSpacing: AppSpacing.x20,
              children: [
                for (final (i, m) in team.indexed)
                  SizedBox(
                    width: width,
                    child: GmMemberCard(
                      member: m,
                      narrow: box.maxWidth < _kGmTwoColumns,
                      inCollection: libraryIds.contains(m.agentId),
                      onSwap: store ? () => onSwap!(i) : null,
                      onOpen: onOpenAgent != null && m.hasAgent
                          ? () => onOpenAgent!(m.agentId)
                          : null,
                    ),
                  ),
              ],
            );
          },
        ),
        if (store ||
            onTalkToTeam != null ||
            onRegenerate != null ||
            onStartOver != null) ...[
          const Gap(AppSpacing.x16),
          Wrap(
            spacing: AppSpacing.x10,
            runSpacing: AppSpacing.x8,
            crossAxisAlignment: WrapCrossAlignment.center,
            children: [
              if (store)
                Text(
                  [
                    l.gmTeamCount('${team.length}'),
                    if (cost > 0) l.gmTeamCost(_credits(cost)),
                  ].join(' · '),
                  style: context.text.bodySmall!.copyWith(color: c.textM),
                ),
              if (onTalkToTeam != null)
                SecondaryButton(
                  label: l.gmTalkToTeam,
                  icon: LineIconGlyph.chat,
                  color: c.textH,
                  onPressed: onTalkToTeam,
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
              // Parties arrive with faz 10; until then the one output is
              // visible but off.
              if (store) ...[
                PrimaryButton(label: l.gmSaveAsParty, onPressed: null),
                const PhaseTag(),
              ],
            ],
          ),
        ],
      ],
    );
  }
}

/// One member: the character (tap opens a store agent), its name, role and
/// why it was picked. Store agents add whether they are yours, and Swap.
class GmMemberCard extends StatelessWidget {
  final SuggestedMember member;
  final bool inCollection;

  /// Null for a role without a store agent; the access row goes with it.
  final VoidCallback? onSwap;
  final VoidCallback? onOpen;

  /// A smaller figure, for a phone.
  final bool narrow;

  const GmMemberCard({
    super.key,
    required this.member,
    this.onSwap,
    this.inCollection = false,
    this.onOpen,
    this.narrow = false,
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
    final portraits = GmPortraits.of(context);
    final size = narrow ? _kGmFigureNarrow : _kGmFigure;
    final paper = Align(
      alignment: Alignment.topCenter,
      child: PaperCard(
        spec: PaperCardSpec.agent(
          name: member.title,
          seed: '${member.agentId}',
          rarity: CharacterRarityExt.fromString(member.rarity),
          archetype: characterTypeFromString(member.characterType),
        ),
      ),
    );
    final figure = ExcludeSemantics(
      child: SizedBox.fromSize(
        size: size,
        child: portraits == null
            ? paper
            : ClipRRect(
                borderRadius: BorderRadius.circular(AppRadius.sm),
                child: portraits(
                  context,
                  agentId: member.agentId,
                  type: member.characterType,
                  size: size,
                  crop: GmPortraitCrop.full,
                  fallback: paper,
                ),
              ),
      ),
    );
    return Row(
      crossAxisAlignment: CrossAxisAlignment.start,
      children: [
        if (onOpen == null)
          figure
        else
          AppPressable(
            onTap: onOpen,
            radius: AppRadius.sm,
            semanticLabel: member.title,
            builder: (_, __) => figure,
          ),
        const Gap(AppSpacing.x16),
        Expanded(
          child: Column(
            crossAxisAlignment: CrossAxisAlignment.start,
            children: [
              const Gap(AppSpacing.x4),
              Text(
                member.title,
                style: context.text.titleMedium!.copyWith(
                  color: c.textH,
                  fontWeight: FontWeight.w600,
                ),
              ),
              if (member.role.isNotEmpty) ...[
                const Gap(AppSpacing.x4),
                Text(
                  member.role,
                  style: context.text.bodyMedium!.copyWith(color: c.textH),
                ),
              ],
              if (member.reason.isNotEmpty) ...[
                const Gap(AppSpacing.x4),
                Text(
                  member.reason,
                  style: context.text.bodyMedium!.copyWith(color: c.textM),
                ),
              ],
              if (onSwap != null) ...[
                const Gap(AppSpacing.x10),
                Wrap(
                  spacing: AppSpacing.x8,
                  runSpacing: AppSpacing.x6,
                  crossAxisAlignment: WrapCrossAlignment.center,
                  children: [
                    Text(
                      access,
                      style: context.text.bodySmall!.copyWith(color: c.textM),
                    ),
                    TextLinkButton(
                      label: l.dungeonMasterSwap,
                      onPressed: onSwap,
                    ),
                  ],
                ),
              ],
            ],
          ),
        ),
      ],
    );
  }
}

// ═══════════════════════ CHATGPT-STYLE EMPTY CHAT PROMPT ═══════════════════════
