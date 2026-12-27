// A section that opens on demand.
import 'package:agent_tale_core/agent_tale_core.dart';
import 'package:agent_tale_core/widgets/app_pressable.dart';
import 'package:flutter/material.dart';

/// Keeps long forms out of the way while browsing lists.
class NodeExpandableSection extends StatefulWidget {
  const NodeExpandableSection({
    super.key,
    required this.label,
    required this.child,
    this.initiallyOpen = true,
    this.compactOnly = false,
    this.maintainState = false,
    this.topGap = AppSpacing.x28,
  });
  final String label;
  final Widget child;
  final bool initiallyOpen;
  final bool compactOnly;
  final bool maintainState;
  final double topGap;

  @override
  State<NodeExpandableSection> createState() => _NodeExpandableSectionState();
}

class _NodeExpandableSectionState extends State<NodeExpandableSection> {
  /// Rounded on top like a card, straight below.
  static const _corners = BorderRadius.vertical(
    top: Radius.circular(AppRadius.lg),
  );

  late bool _open = widget.initiallyOpen;

  /// The whole row folds and unfolds; the sign only shows which.
  Widget _header(BuildContext context) {
    final c = context.colors;
    final material = MaterialLocalizations.of(context);
    final hint =
        _open ? material.expandedIconTapHint : material.collapsedIconTapHint;
    return Tooltip(
      message: '$hint · ${widget.label}',
      excludeFromSemantics: true,
      child: MergeSemantics(
        child: Semantics(
          expanded: _open,
          header: true,
          child: AppPressable(
            onTap: () => setState(() => _open = !_open),
            radius: AppRadius.lg,
            // Inside the frame, which the ring would otherwise cross.
            ringGap: -kFocusRingWidth,
            builder: (context, hovered) => Container(
              constraints: const BoxConstraints(
                minHeight: AppSizing.minTapTarget,
              ),
              padding: const EdgeInsets.symmetric(
                horizontal: AppSpacing.x12,
                vertical: AppSpacing.x8,
              ),
              decoration: BoxDecoration(
                color: hovered ? c.card2 : AppColors.transparent,
                borderRadius: _corners,
              ),
              child: Row(
                children: [
                  Expanded(
                    child: Text(
                      context.upper(widget.label),
                      style: context.type.label,
                    ),
                  ),
                  const Gap(AppSpacing.x8),
                  LineIcon(
                    _open ? LineIconGlyph.minus : LineIconGlyph.plus,
                    size: 18,
                    color: c.textB,
                  ),
                ],
              ),
            ),
          ),
        ),
      ),
    );
  }

  @override
  Widget build(BuildContext context) {
    return LayoutBuilder(
      builder: (context, box) {
        final collapsible = !widget.compactOnly ||
            AppBreakpoints.isMobile(
              box.maxWidth / MediaQuery.textScalerOf(context).scale(1),
            );
        if (!collapsible) {
          return ModuleSection(
            label: widget.label,
            topGap: widget.topGap,
            child: widget.child,
          );
        }
        return Padding(
          padding: EdgeInsets.only(top: widget.topGap),
          child: DecoratedBox(
            decoration: BoxDecoration(
              borderRadius: _corners,
              border: Border.all(color: context.colors.hairline),
            ),
            // DecoratedBox leaves no room for its border.
            child: Padding(
              padding: const EdgeInsets.all(AppSpacing.x1),
              child: Column(
                crossAxisAlignment: CrossAxisAlignment.stretch,
                children: [
                  _header(context),
                  Visibility(
                    visible: _open,
                    maintainState: widget.maintainState,
                    child: Column(
                      crossAxisAlignment: CrossAxisAlignment.stretch,
                      children: [
                        const HairlineRule(),
                        Padding(
                          padding: const EdgeInsets.fromLTRB(
                            AppSpacing.x12,
                            AppSpacing.x16,
                            AppSpacing.x12,
                            AppSpacing.x12,
                          ),
                          child: widget.child,
                        ),
                      ],
                    ),
                  ),
                ],
              ),
            ),
          ),
        );
      },
    );
  }
}
