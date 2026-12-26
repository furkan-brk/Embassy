// Shared stat tile — an uppercase label + big JetBrains-Mono value + optional
// sub-line, on a bordered card. Used by the Wallet scorecards.

import 'package:agent_tale_core/tokens/ui.dart';
import 'package:flutter/material.dart';

class StatTile extends StatelessWidget {
  final String label;
  final String value;
  final String? sub;

  /// Colour for the big value. Defaults to [AppColors.textH].
  final Color? valueColor;

  const StatTile({
    super.key,
    required this.label,
    required this.value,
    this.sub,
    this.valueColor,
  });

  @override
  Widget build(BuildContext context) {
    final c = context.colors;
    return Container(
      padding: const EdgeInsets.symmetric(
        horizontal: AppSpacing.x16,
        vertical: AppSpacing.x15,
      ),
      decoration: BoxDecoration(
        color: c.card,
        borderRadius: BorderRadius.circular(AppRadius.lg),
        border: Border.all(color: c.border),
        boxShadow: AppShadows.sm(context),
      ),
      child: Column(
        crossAxisAlignment: CrossAxisAlignment.start,
        mainAxisSize: MainAxisSize.min,
        children: [
          Text(
            context.upper(label),
            maxLines: 1,
            overflow: TextOverflow.ellipsis,
            style: context.text.labelSmall!.copyWith(
              color: c.textM,
              fontWeight: FontWeight.w700,
              letterSpacing: 1.3,
            ),
          ),
          const SizedBox(height: AppSpacing.x9),
          Text(
            value,
            maxLines: 1,
            overflow: TextOverflow.ellipsis,
            style: context
                .monoWith(
                  size: 24,
                  weight: FontWeight.w700,
                  color: valueColor ?? c.textH,
                )
                .copyWith(letterSpacing: -0.5),
          ),
          if (sub != null) ...[
            const SizedBox(height: AppSpacing.x3),
            Text(
              sub!,
              maxLines: 1,
              overflow: TextOverflow.ellipsis,
              style: context.text.bodySmall!.copyWith(color: c.textM),
            ),
          ],
        ],
      ),
    );
  }
}
