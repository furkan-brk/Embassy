// The panel's basic parts: dialog, status label, panel and figures.
import 'package:agent_tale_core/agent_tale_core.dart';
import 'package:flutter/material.dart';

import '../../../../tokens/node_theme.dart';

export '../../../../tokens/node_theme.dart';

/// Opens a centered, web-native modal dialog with the Embassy surface,
/// hairline frame, optional header/close button, and scrollable content
/// instead of a mobile-style bottom sheet.
Future<T?> showNodeModalDialog<T>(
  BuildContext context, {
  String? title,
  String? subtitle,
  required WidgetBuilder builder,
  List<Widget> Function(BuildContext context)? actionsBuilder,
  double maxWidth = AppSizing.sheetMax,
  bool scrollable = true,
  bool showClose = true,
  bool barrierDismissible = true,
  EdgeInsetsGeometry? contentPadding,
}) {
  return showAppDialog<T>(
    context: context,
    barrierDismissible: barrierDismissible,
    builder: (ctx) => NodeModalDialog(
      title: title,
      subtitle: subtitle,
      maxWidth: maxWidth,
      scrollable: scrollable,
      showClose: showClose,
      contentPadding: contentPadding,
      actionsBuilder: actionsBuilder,
      child: Builder(builder: builder),
    ),
  );
}

/// Centered, web-native modal dialog frame for Embassy node screens.
class NodeModalDialog extends StatelessWidget {
  const NodeModalDialog({
    super.key,
    required this.child,
    this.title,
    this.subtitle,
    this.actionsBuilder,
    this.maxWidth = AppSizing.sheetMax,
    this.scrollable = true,
    this.showClose = true,
    this.contentPadding,
  });

  final Widget child;
  final String? title;
  final String? subtitle;
  final List<Widget> Function(BuildContext context)? actionsBuilder;
  final double maxWidth;
  final bool scrollable;
  final bool showClose;
  final EdgeInsetsGeometry? contentPadding;

  @override
  Widget build(BuildContext context) {
    final hasHeader = title != null || subtitle != null || showClose;
    return LayoutBuilder(
      builder: (context, constraints) {
        final maxW = AppBreakpoints.dialogWidth(context, max: maxWidth);
        final maxH = constraints.maxHeight * 0.85;
        return Dialog(
          backgroundColor: AppColors.transparent,
          surfaceTintColor: AppColors.transparent,
          elevation: 0,
          insetPadding: const EdgeInsets.symmetric(
            horizontal: AppSpacing.x16,
            vertical: AppSpacing.x24,
          ),
          child: ConstrainedBox(
            constraints: BoxConstraints(maxWidth: maxW, maxHeight: maxH),
            child: ClipRRect(
              borderRadius: BorderRadius.circular(AppRadius.xl),
              child: NodeDesign(
                child: Builder(
                  builder: (innerCtx) {
                    final c = innerCtx.colors;
                    final actions = actionsBuilder?.call(innerCtx) ?? const [];
                    return DecoratedBox(
                      decoration: BoxDecoration(
                        color: c.elevated,
                        borderRadius: BorderRadius.circular(AppRadius.xl),
                        border: Border.all(color: c.border),
                        boxShadow: AppShadows.lg(innerCtx),
                      ),
                      child: Material(
                        type: MaterialType.transparency,
                        child: Column(
                          mainAxisSize: MainAxisSize.min,
                          crossAxisAlignment: CrossAxisAlignment.stretch,
                          children: [
                            if (hasHeader) ...[
                              Padding(
                                padding: const EdgeInsets.fromLTRB(
                                  AppSpacing.x24,
                                  AppSpacing.x20,
                                  AppSpacing.x16,
                                  AppSpacing.x12,
                                ),
                                child: Row(
                                  crossAxisAlignment: CrossAxisAlignment.start,
                                  children: [
                                    Expanded(
                                      child: Column(
                                        crossAxisAlignment:
                                            CrossAxisAlignment.start,
                                        mainAxisSize: MainAxisSize.min,
                                        children: [
                                          if (title != null)
                                            Semantics(
                                              header: true,
                                              child: Text(
                                                title!,
                                                style: innerCtx.type.h3,
                                              ),
                                            ),
                                          if (subtitle != null) ...[
                                            const Gap(AppSpacing.x4),
                                            Text(
                                              subtitle!,
                                              style: innerCtx.type.monoSmall
                                                  .copyWith(color: c.textM),
                                            ),
                                          ],
                                        ],
                                      ),
                                    ),
                                    if (showClose) ...[
                                      const Gap(AppSpacing.x8),
                                      AppIconButton(
                                        icon: LineIconGlyph.close,
                                        tooltip:
                                            MaterialLocalizations.of(innerCtx)
                                                .closeButtonTooltip,
                                        onPressed: () =>
                                            Navigator.of(innerCtx).maybePop(),
                                      ),
                                    ],
                                  ],
                                ),
                              ),
                              const HairlineRule(),
                            ],
                            Flexible(
                              child: scrollable
                                  ? SingleChildScrollView(
                                      padding: contentPadding ??
                                          const EdgeInsets.all(AppSpacing.x24),
                                      child: child,
                                    )
                                  : Padding(
                                      padding:
                                          contentPadding ?? EdgeInsets.zero,
                                      child: child,
                                    ),
                            ),
                            if (actions.isNotEmpty) ...[
                              const HairlineRule(),
                              Padding(
                                padding: const EdgeInsets.symmetric(
                                  horizontal: AppSpacing.x24,
                                  vertical: AppSpacing.x12,
                                ),
                                child: Wrap(
                                  alignment: WrapAlignment.end,
                                  spacing: AppSpacing.x8,
                                  runSpacing: AppSpacing.x8,
                                  children: actions,
                                ),
                              ),
                            ],
                          ],
                        ),
                      ),
                    );
                  },
                ),
              ),
            ),
          ),
        );
      },
    );
  }
}

/// Clean editorial status label: optional crisp [LineIcon] + sentence-case
/// semantic text. No pill border box, no colored dot, no ALL-CAPS shouting.
class NodeStatusLabel extends StatelessWidget {
  const NodeStatusLabel({
    super.key,
    required this.label,
    required this.color,
    this.icon,
  });

  final String label;
  final Color color;
  final LineIconGlyph? icon;

  @override
  Widget build(BuildContext context) {
    final trimmed = label.trim();
    if (trimmed.isEmpty) return const SizedBox.shrink();
    final c = context.colors;
    final boostContrast =
        c.isDark ? color == c.error : color == c.warning || color == c.textM;
    final ink = boostContrast
        ? Color.alphaBlend(c.textH.withValues(alpha: 0.18), color)
        : color;
    return Semantics(
      label: trimmed,
      container: true,
      excludeSemantics: true,
      child: Row(
        mainAxisSize: MainAxisSize.min,
        children: [
          if (icon != null) ...[
            LineIcon(icon!, size: 14, color: ink),
            const Gap(AppSpacing.x6),
          ],
          Flexible(
            child: Text(
              trimmed,
              maxLines: 1,
              overflow: TextOverflow.ellipsis,
              style: context.type.small.copyWith(
                color: ink,
                fontWeight: FontWeight.w600,
              ),
            ),
          ),
        ],
      ),
    );
  }
}

class NodePanel extends StatelessWidget {
  const NodePanel({
    super.key,
    required this.child,
    this.padding = AppSpacing.x20,
    this.footer,
  });
  final Widget child;
  final double padding;

  /// Edge-to-edge strip at the bottom of the card, below its actions.
  final Widget? footer;

  @override
  Widget build(BuildContext context) => Container(
        padding: footer == null ? EdgeInsets.all(padding) : null,
        decoration: BoxDecoration(
          color: context.colors.card,
          borderRadius: BorderRadius.circular(AppRadius.lg),
          border: Border.all(color: context.colors.hairline),
        ),
        child: footer == null
            ? child
            : Column(
                mainAxisSize: MainAxisSize.min,
                crossAxisAlignment: CrossAxisAlignment.stretch,
                children: [
                  Padding(padding: EdgeInsets.all(padding), child: child),
                  footer!,
                ],
              ),
      );
}

class NodeMetrics extends StatelessWidget {
  const NodeMetrics(
    this.values, {
    super.key,
    this.subtitles = const {},
    this.onTap = const {},
    this.tones = const {},
  });
  final Map<String, Object?> values;
  final Map<String, String> subtitles;
  final Map<String, VoidCallback> onTap;
  final Map<String, Color> tones;

  Widget _segment(
    BuildContext context,
    MapEntry<String, Object?> item,
  ) {
    final c = context.colors;
    final tap = onTap[item.key];
    final tone = tones[item.key];
    final sub = subtitles[item.key];
    final content = Padding(
      padding: const EdgeInsets.symmetric(
        horizontal: AppSpacing.x18,
        vertical: AppSpacing.x14,
      ),
      child: Column(
        crossAxisAlignment: CrossAxisAlignment.start,
        mainAxisSize: MainAxisSize.min,
        children: [
          Row(
            children: [
              Flexible(
                child: Text(
                  item.key,
                  style: context.type.small,
                  maxLines: 1,
                  overflow: TextOverflow.ellipsis,
                ),
              ),
              if (tap != null) ...[
                const Gap(AppSpacing.x4),
                LineIcon(LineIconGlyph.chevronRight, size: 14, color: c.textM),
              ],
            ],
          ),
          const Gap(AppSpacing.x8),
          FittedBox(
            fit: BoxFit.scaleDown,
            alignment: AlignmentDirectional.centerStart,
            child: Text(
              item.value?.toString() ?? '—',
              style: tone == null
                  ? context.type.h1
                  : context.type.h1.copyWith(color: tone),
            ),
          ),
          if (sub != null && sub.isNotEmpty) ...[
            const Gap(AppSpacing.x4),
            Text(
              sub,
              style: context.type.small,
              maxLines: 1,
              overflow: TextOverflow.ellipsis,
            ),
          ],
        ],
      ),
    );
    if (tap == null) return content;
    return Semantics(
      button: true,
      label: '${item.key}: ${item.value ?? '—'}',
      child: InkWell(
        onTap: tap,
        hoverColor: c.primary.withValues(alpha: 0.04),
        focusColor: c.primary.withValues(alpha: 0.07),
        child: content,
      ),
    );
  }

  @override
  Widget build(BuildContext context) {
    final c = context.colors;
    final items = values.entries.toList(growable: false);
    if (items.isEmpty) return const SizedBox.shrink();
    return LayoutBuilder(
      builder: (context, b) {
        final w = b.maxWidth / MediaQuery.textScalerOf(context).scale(1);
        final mobile = AppBreakpoints.isMobile(w);
        return Padding(
          padding: const EdgeInsets.only(bottom: AppSpacing.x20),
          child: SizedBox(
            width: b.maxWidth,
            child: Material(
              color: c.elevated,
              shape: RoundedRectangleBorder(
                borderRadius: BorderRadius.circular(AppRadius.lg),
                side: BorderSide(color: c.hairline),
              ),
              clipBehavior: Clip.antiAlias,
              child: mobile
                  ? Column(
                      crossAxisAlignment: CrossAxisAlignment.stretch,
                      children: [
                        for (var i = 0; i < items.length; i += 2) ...[
                          if (i > 0)
                            Divider(height: AppSpacing.x1, color: c.hairline),
                          IntrinsicHeight(
                            child: Row(
                              crossAxisAlignment: CrossAxisAlignment.stretch,
                              children: [
                                Expanded(child: _segment(context, items[i])),
                                if (i + 1 < items.length) ...[
                                  VerticalDivider(
                                    width: AppSpacing.x1,
                                    color: c.hairline,
                                  ),
                                  Expanded(
                                    child: _segment(context, items[i + 1]),
                                  ),
                                ],
                              ],
                            ),
                          ),
                        ],
                      ],
                    )
                  : IntrinsicHeight(
                      child: Row(
                        crossAxisAlignment: CrossAxisAlignment.stretch,
                        children: [
                          for (var i = 0; i < items.length; i++) ...[
                            if (i > 0)
                              VerticalDivider(
                                width: AppSpacing.x1,
                                color: c.hairline,
                              ),
                            Expanded(child: _segment(context, items[i])),
                          ],
                        ],
                      ),
                    ),
            ),
          ),
        );
      },
    );
  }
}
