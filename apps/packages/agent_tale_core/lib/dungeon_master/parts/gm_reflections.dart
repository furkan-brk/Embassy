// Panel with the results of earlier runs that the session remembers.
part of '../dungeon_master_parts.dart';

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
                            style: context.text.bodySmall!.copyWith(
                              color: c.textM,
                            ),
                          ),
                        ],
                      ],
                    ),
                    const Gap(AppSpacing.x8),
                    Text(
                      r.summary,
                      style: context.text.bodyMedium!.copyWith(
                        color: c.textH,
                        height: 1.4,
                      ),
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
