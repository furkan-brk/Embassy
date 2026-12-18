import 'package:agent_tale_core/agent_tale_core.dart';
import 'package:flutter/material.dart';

export '../../../tokens/node_theme.dart';

class NodePanel extends StatelessWidget {
  const NodePanel({
    super.key,
    required this.child,
    this.padding = AppSpacing.x20,
  });
  final Widget child;
  final double padding;
  @override
  Widget build(BuildContext context) => Container(
        padding: EdgeInsets.all(padding),
        decoration: BoxDecoration(
          color: context.colors.card,
          borderRadius: BorderRadius.circular(AppRadius.lg),
          border: Border.all(color: context.colors.hairline),
        ),
        child: child,
      );
}

class NodeMetrics extends StatelessWidget {
  const NodeMetrics(this.values, {super.key});
  final Map<String, Object?> values;
  @override
  Widget build(BuildContext context) => LayoutBuilder(
        builder: (context, b) {
          final w = b.maxWidth / MediaQuery.textScalerOf(context).scale(1);
          final cols = AppBreakpoints.isMobile(w) ? 2 : values.length;
          const gap = AppSpacing.x12;
          return Padding(
            padding: const EdgeInsets.only(bottom: AppSpacing.x20),
            child: Wrap(
              spacing: gap,
              runSpacing: gap,
              children: [
                for (final item in values.entries)
                  SizedBox(
                    width: (b.maxWidth - gap * (cols - 1)) / cols,
                    child: NodePanel(
                      padding: AppSpacing.x16,
                      child: Column(
                        crossAxisAlignment: CrossAxisAlignment.start,
                        children: [
                          Text(
                            item.key,
                            style: context.type.small,
                            maxLines: 2,
                            overflow: TextOverflow.ellipsis,
                          ),
                          const Gap(AppSpacing.x8),
                          FittedBox(
                            fit: BoxFit.scaleDown,
                            child: Text(
                              item.value?.toString() ?? '—',
                              style: context.type.h1,
                            ),
                          ),
                        ],
                      ),
                    ),
                  ),
              ],
            ),
          );
        },
      );
}
