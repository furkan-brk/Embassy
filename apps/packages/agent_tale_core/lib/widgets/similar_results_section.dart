// Shared "similar results" section (v3.45) — the labelled home for the
// fallback set every searchable listing endpoint can attach.
//
// The point of the section is honesty: these rows are NOT matches. The backend
// decides "did anything really match?" with a strict lexical probe, and
// everything else (fuzzy near-misses, vector neighbours) arrives separately so
// the client can say so out loud instead of quietly padding the results grid.
// Callers keep their existing empty state and render this *underneath* it,
// passing their own already-built grid as [child] — no new card type.

import 'package:agent_tale_core/tokens/ui.dart';
import 'package:flutter/material.dart';

import '../models/similar_results.dart';

class SimilarResultsSection extends StatelessWidget {
  /// `similar_reason` as sent by the backend — see [SimilarReason]. An
  /// unrecognised value still renders the heading and grid, just without the
  /// explanatory line, so a future reason string can't break the section.
  final String reason;

  /// The query these neighbours are related to (used in the explanation).
  final String query;

  /// The caller's grid, already built with its own card type and sizing.
  final Widget child;

  const SimilarResultsSection({
    super.key,
    required this.reason,
    required this.query,
    required this.child,
  });

  @override
  Widget build(BuildContext context) {
    final c = context.colors;
    final blurb = switch (reason) {
      SimilarReason.noExactMatch =>
        context.l10n.searchSimilarNoExactMatch(query),
      SimilarReason.partialPage => context.l10n.searchSimilarPartialPage,
      _ => null,
    };
    return Column(
      crossAxisAlignment: CrossAxisAlignment.start,
      children: [
        const Gap(AppSpacing.x32),
        Divider(color: c.hairline, height: 1),
        const Gap(AppSpacing.x16),
        // Accent-ruled eyebrow, matching the section labels on agent detail.
        Container(
          padding: const EdgeInsets.only(left: AppSpacing.x8),
          decoration: BoxDecoration(
            border: Border(left: BorderSide(color: c.primary, width: 2)),
          ),
          child: Text(
            context.l10n.searchSimilarHeading,
            style: context.text.labelSmall!.copyWith(
              color: c.textM,
              fontWeight: FontWeight.w700,
              letterSpacing: 1.4,
            ),
          ),
        ),
        if (blurb != null) ...[
          const Gap(AppSpacing.x8),
          Text(blurb, style: context.text.bodySmall!.copyWith(color: c.textM)),
        ],
        const Gap(AppSpacing.x16),
        child,
      ],
    );
  }
}
