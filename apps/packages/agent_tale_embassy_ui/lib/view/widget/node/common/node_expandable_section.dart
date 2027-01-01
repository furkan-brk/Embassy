// A section that opens on demand.
import 'package:agent_tale_core/agent_tale_core.dart';
import 'package:agent_tale_core/widgets/app_pressable.dart';
import 'package:flutter/material.dart';

/// One quiet row under a hairline that opens what belongs to it: the single
/// look of "Technical details" everywhere. In a card it is the card's footer
/// ([NodePanel.footer]), elsewhere it runs as wide as the content around it.
class NodeExpandableSection extends StatefulWidget {
  const NodeExpandableSection({
    super.key,
    required this.label,
    required this.child,
    this.initiallyOpen = true,
    this.compactOnly = false,
    this.maintainState = false,
    this.topGap = AppSpacing.x24,
  }) : inset = 0;

  /// The bottom strip of a card, edge to edge; [inset] is the card's padding.
  const NodeExpandableSection.footer({
    super.key,
    required this.label,
    required this.child,
    this.initiallyOpen = false,
    this.maintainState = false,
    this.inset = AppSpacing.x20,
  })  : compactOnly = false,
        topGap = 0;

  final String label;
  final Widget child;
  final bool initiallyOpen;
  final bool compactOnly;
  final bool maintainState;
  final double topGap;
  final double inset;

  @override
  State<NodeExpandableSection> createState() => _NodeExpandableSectionState();
}

class _NodeExpandableSectionState extends State<NodeExpandableSection> {
  late bool _open = widget.initiallyOpen;

  bool get _footer => widget.inset > 0;

  /// The whole row folds and unfolds; the arrow only shows which.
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
            radius: _footer ? AppRadius.lg : AppRadius.xs,
            // Inside the row: the card's edge would otherwise cross the ring.
            ringGap: _footer ? -kFocusRingWidth : 0,
            builder: (context, hovered) {
              final color = hovered ? c.textH : c.textM;
              return Container(
                constraints: const BoxConstraints(
                  minHeight: AppSizing.minTapTarget,
                ),
                padding: EdgeInsets.symmetric(
                  horizontal: widget.inset,
                  vertical: AppSpacing.x8,
                ),
                decoration: BoxDecoration(
                  color: _footer && hovered ? c.card2 : AppColors.transparent,
                  // A closed footer ends where the card's corners do.
                  borderRadius: _footer && !_open
                      ? const BorderRadius.vertical(
                          bottom: Radius.circular(AppRadius.lg),
                        )
                      : null,
                ),
                child: Row(
                  children: [
                    Expanded(
                      child: Text(
                        widget.label,
                        style: context.type.small.copyWith(
                          color: color,
                          fontWeight: FontWeight.w500,
                        ),
                      ),
                    ),
                    const Gap(AppSpacing.x8),
                    LineIcon(
                      _open
                          ? LineIconGlyph.chevronDown
                          : LineIconGlyph.chevronRight,
                      size: 16,
                      color: color,
                    ),
                  ],
                ),
              );
            },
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
          child: Column(
            crossAxisAlignment: CrossAxisAlignment.stretch,
            children: [
              const HairlineRule(),
              _header(context),
              Visibility(
                visible: _open,
                maintainState: widget.maintainState,
                child: Padding(
                  padding: EdgeInsets.fromLTRB(
                    widget.inset,
                    AppSpacing.x4,
                    widget.inset,
                    AppSpacing.x16,
                  ),
                  child: widget.child,
                ),
              ),
            ],
          ),
        );
      },
    );
  }
}
