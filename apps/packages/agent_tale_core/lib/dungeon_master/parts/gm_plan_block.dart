// Dungeon Master's proposal in the conversation: the team, then the plan it
// will follow, its risks and how success is measured.
part of '../dungeon_master_parts.dart';

/// The whole proposal under one answer. [onChangePlan] and [onRegenerate] are
/// left out when null.
class GmProposal extends StatelessWidget {
  final String name;
  final List<SuggestedMember> team;
  final List<GuildPlanStep> plan;
  final List<String> risks;
  final List<String> successCriteria;
  final Set<int> libraryIds;
  final ValueChanged<int>? onSwap;
  final ValueChanged<int>? onOpenAgent;

  /// Runs the plan; shown as the main action while it has not started.
  final VoidCallback? onStartWork;
  final VoidCallback? onChangePlan;
  final VoidCallback? onRegenerate;
  final bool busy;

  const GmProposal({
    super.key,
    required this.name,
    required this.team,
    this.plan = const [],
    this.risks = const [],
    this.successCriteria = const [],
    this.libraryIds = const {},
    this.onSwap,
    this.onOpenAgent,
    this.onStartWork,
    this.onChangePlan,
    this.onRegenerate,
    this.busy = false,
  });

  @override
  Widget build(BuildContext context) {
    final l = context.l10n;
    return Column(
      crossAxisAlignment: CrossAxisAlignment.stretch,
      children: [
        GmGuildBlock(
          name: name,
          team: team,
          libraryIds: libraryIds,
          onSwap: onSwap,
          onOpenAgent: onOpenAgent,
        ),
        if (plan.isNotEmpty || risks.isNotEmpty || successCriteria.isNotEmpty)
          Padding(
            padding: const EdgeInsets.only(top: AppSpacing.x28),
            child: GmPlanBlock(
              plan: plan,
              team: team,
              risks: risks,
              successCriteria: successCriteria,
            ),
          ),
        if ((onStartWork ?? onChangePlan ?? onRegenerate) != null) ...[
          const Gap(AppSpacing.x20),
          Wrap(
            spacing: AppSpacing.x8,
            runSpacing: AppSpacing.x8,
            crossAxisAlignment: WrapCrossAlignment.center,
            children: [
              if (onStartWork != null)
                PrimaryButton(
                  label: l.gmStartWork,
                  onPressed: busy ? null : onStartWork,
                ),
              if (onChangePlan != null)
                SecondaryButton(
                  label: l.gmChangePlan,
                  color: context.colors.textH,
                  onPressed: busy ? null : onChangePlan,
                ),
              if (onRegenerate != null)
                TextLinkButton(
                  label: l.gmRegenerate,
                  onPressed: busy ? null : onRegenerate,
                ),
            ],
          ),
        ],
      ],
    );
  }
}

/// Numbered steps with the member responsible for each, then risks and
/// success criteria side by side where they fit.
class GmPlanBlock extends StatelessWidget {
  final List<GuildPlanStep> plan;
  final List<SuggestedMember> team;
  final List<String> risks;
  final List<String> successCriteria;

  const GmPlanBlock({
    super.key,
    required this.plan,
    this.team = const [],
    this.risks = const [],
    this.successCriteria = const [],
  });

  @override
  Widget build(BuildContext context) {
    final l = context.l10n;
    final c = context.colors;
    return LayoutBuilder(
      builder: (context, box) {
        final wide = box.maxWidth >= _kGmTwoColumns;
        final lists = [
          if (risks.isNotEmpty) _GmBullets(l.gmRisksSection, risks),
          if (successCriteria.isNotEmpty)
            _GmBullets(l.gmSuccessCriteriaSection, successCriteria),
        ];
        return Column(
          crossAxisAlignment: CrossAxisAlignment.stretch,
          children: [
            if (plan.isNotEmpty) ...[
              _GmHeading(l.gmPlanSection),
              const Gap(AppSpacing.x12),
              for (final s in plan) ...[
                Divider(height: 1, color: c.hairline),
                _GmPlanRow(
                  step: s,
                  owner: team
                      .where(
                        (m) => s.owner.isNotEmpty && m.characterType == s.owner,
                      )
                      .firstOrNull,
                  wide: wide,
                ),
              ],
              Divider(height: 1, color: c.hairline),
              if (lists.isNotEmpty) const Gap(AppSpacing.x20),
            ],
            if (wide && lists.length == 2)
              Row(
                crossAxisAlignment: CrossAxisAlignment.start,
                children: [
                  Expanded(child: lists[0]),
                  const Gap(AppSpacing.x20),
                  Expanded(child: lists[1]),
                ],
              )
            else
              for (final (i, list) in lists.indexed) ...[
                if (i > 0) const Gap(AppSpacing.x20),
                list,
              ],
          ],
        );
      },
    );
  }
}

class _GmPlanRow extends StatelessWidget {
  final GuildPlanStep step;
  final SuggestedMember? owner;
  final bool wide;
  const _GmPlanRow({required this.step, this.owner, required this.wide});

  @override
  Widget build(BuildContext context) {
    final c = context.colors;
    final member = owner;
    final who = member == null
        ? null
        : Row(
            mainAxisSize: MainAxisSize.min,
            children: [
              GmMemberAvatar(
                agentId: member.agentId,
                type: member.characterType,
                size: 24,
              ),
              const Gap(AppSpacing.x8),
              Flexible(
                child: Text(
                  member.title,
                  maxLines: 1,
                  overflow: TextOverflow.ellipsis,
                  style: context.text.bodyMedium!.copyWith(color: c.textB),
                ),
              ),
            ],
          );
    return Padding(
      padding: const EdgeInsets.symmetric(vertical: AppSpacing.x14),
      child: Row(
        crossAxisAlignment: CrossAxisAlignment.start,
        children: [
          ConstrainedBox(
            constraints: const BoxConstraints(minWidth: AppSpacing.x24),
            child: Text(
              '${step.step}',
              style: context.text.bodyLarge!.copyWith(color: c.textM),
            ),
          ),
          const Gap(AppSpacing.x12),
          Expanded(
            child: Column(
              crossAxisAlignment: CrossAxisAlignment.start,
              children: [
                Text(
                  step.title,
                  style: context.text.bodyLarge!.copyWith(
                    color: c.textH,
                    fontWeight: FontWeight.w600,
                  ),
                ),
                if (step.description.isNotEmpty) ...[
                  const Gap(AppSpacing.x2),
                  Text(
                    step.description,
                    style: context.text.bodyMedium!.copyWith(color: c.textB),
                  ),
                ],
                if (!wide && who != null) ...[const Gap(AppSpacing.x8), who],
              ],
            ),
          ),
          if (wide && who != null) ...[
            const Gap(AppSpacing.x12),
            SizedBox(width: AppSpacing.x120, child: who),
          ],
        ],
      ),
    );
  }
}

class _GmHeading extends StatelessWidget {
  final String text;
  const _GmHeading(this.text);

  @override
  Widget build(BuildContext context) => Semantics(
        header: true,
        child: Text(
          text,
          style: context.text.titleMedium!.copyWith(
            color: context.colors.textH,
            fontWeight: FontWeight.w600,
          ),
        ),
      );
}

class _GmBullets extends StatelessWidget {
  final String title;
  final List<String> items;
  const _GmBullets(this.title, this.items);

  @override
  Widget build(BuildContext context) {
    final c = context.colors;
    final style = context.text.bodyMedium!.copyWith(color: c.textB);
    return Column(
      crossAxisAlignment: CrossAxisAlignment.start,
      children: [
        Semantics(
          header: true,
          child: Text(
            title,
            style: context.text.titleSmall!.copyWith(
              color: c.textH,
              fontWeight: FontWeight.w600,
            ),
          ),
        ),
        for (final item in items) ...[
          const Gap(AppSpacing.x6),
          Row(
            crossAxisAlignment: CrossAxisAlignment.start,
            children: [
              Text('•', style: style),
              const Gap(AppSpacing.x10),
              Expanded(child: Text(item, style: style)),
            ],
          ),
        ],
      ],
    );
  }
}
