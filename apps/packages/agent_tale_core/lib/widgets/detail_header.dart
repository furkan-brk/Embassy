// Heading of a detail page.
import 'package:agent_tale_core/tokens/ui.dart';
import 'package:agent_tale_core/widgets/app_icon_button.dart';
import 'package:agent_tale_core/widgets/line_icon.dart';
import 'package:agent_tale_core/widgets/module_page.dart';
import 'package:flutter/material.dart';

/// Heading, navigation, status and actions for a detail screen.
class DetailHeader extends StatelessWidget {
  final String eyebrow;
  final String title;
  final String? subtitle;
  final String? backLabel;
  final VoidCallback? onBack;
  final Widget? leading;
  final Widget? status;
  final Widget? primaryAction;
  final List<Widget> actions;
  final bool _compact;

  const DetailHeader({
    super.key,
    required this.eyebrow,
    required this.title,
    this.subtitle,
    this.backLabel,
    this.onBack,
    this.leading,
    this.status,
    this.primaryAction,
    this.actions = const [],
  }) : _compact = false;

  /// Keeps the heading and transcript controls within the chat viewport.
  const DetailHeader.compact({
    super.key,
    required this.title,
    required this.backLabel,
    required this.onBack,
    this.subtitle,
    this.leading,
    this.status,
    this.primaryAction,
    this.actions = const [],
  })  : eyebrow = '',
        _compact = true;

  @override
  Widget build(BuildContext context) {
    final controls = Wrap(
      spacing: AppSpacing.x8,
      runSpacing: AppSpacing.x8,
      crossAxisAlignment: WrapCrossAlignment.center,
      children: [if (primaryAction != null) primaryAction!, ...actions],
    );
    final hasControls = primaryAction != null || actions.isNotEmpty;
    final heading = _compact
        ? _compactHeading(context)
        : ModulePageHeader(
            eyebrow: eyebrow,
            title: title,
            subtitle: subtitle,
            backLabel: backLabel,
            onBack: onBack,
            tag: status,
          );
    final identity = Row(
      children: [
        if (_compact) ...[
          AppIconButton(
            icon: LineIconGlyph.arrowL,
            framed: true,
            tooltip: backLabel!,
            onPressed: onBack,
          ),
          const Gap(AppSpacing.x12),
        ],
        if (leading != null) ...[leading!, const Gap(AppSpacing.x12)],
        Expanded(child: heading),
      ],
    );
    if (!hasControls) return identity;

    return LayoutBuilder(
      builder: (_, constraints) {
        if (!_compact && AppBreakpoints.isNarrow(constraints.maxWidth)) {
          return Column(
            crossAxisAlignment: CrossAxisAlignment.start,
            children: [identity, const Gap(AppSpacing.x16), controls],
          );
        }
        return Row(
          crossAxisAlignment:
              _compact ? CrossAxisAlignment.center : CrossAxisAlignment.end,
          children: [
            Expanded(child: identity),
            const Gap(AppSpacing.x12),
            ConstrainedBox(
              constraints: BoxConstraints(maxWidth: constraints.maxWidth * .44),
              child: controls,
            ),
          ],
        );
      },
    );
  }

  Widget _compactHeading(BuildContext context) => Semantics(
        header: true,
        child: Column(
          crossAxisAlignment: CrossAxisAlignment.start,
          mainAxisSize: MainAxisSize.min,
          children: [
            Text(
              title,
              maxLines: 1,
              overflow: TextOverflow.ellipsis,
              style: context.text.titleMedium!.copyWith(
                color: context.colors.textH,
                fontWeight: FontWeight.w800,
              ),
            ),
            if (status != null || subtitle != null) ...[
              const Gap(AppSpacing.x2),
              Row(
                children: [
                  if (status != null) ...[status!, const Gap(AppSpacing.x5)],
                  if (subtitle != null)
                    Flexible(
                      child: Text(
                        subtitle!,
                        maxLines: 1,
                        overflow: TextOverflow.ellipsis,
                        style: context.type.small,
                      ),
                    ),
                ],
              ),
            ],
          ],
        ),
      );
}
