// Shared segmented tab bar — the pill-group tab selector from the design spec
// (Discover hub, Tester Squad). A rounded container holding equal/auto-width
// segments; the selected segment's raised card fill slides between them.

import 'package:agent_tale_core/tokens/ui.dart';
import 'package:agent_tale_core/widgets/app_focus_ring.dart';
import 'package:agent_tale_core/widgets/line_icon.dart';
import 'package:agent_tale_core/widgets/sliding_tab_indicator.dart';
import 'package:flutter/material.dart';

class SegmentedTab {
  final String label;
  final LineIconGlyph? icon;

  /// Optional trailing count (rendered in JetBrains Mono).
  final String? count;

  const SegmentedTab({required this.label, this.icon, this.count});
}

class SegmentedTabs extends StatefulWidget {
  final List<SegmentedTab> tabs;
  final int selectedIndex;
  final ValueChanged<int> onSelected;

  /// Accent for the selected segment text. Defaults to theme primary.
  final Color? accentColor;

  /// Scroll the frame together with its segments when the strip overflows.
  /// Otherwise the frame stays visible at both edges.
  final bool scrollFrame;

  const SegmentedTabs({
    super.key,
    required this.tabs,
    required this.selectedIndex,
    required this.onSelected,
    this.accentColor,
    this.scrollFrame = false,
  });

  @override
  State<SegmentedTabs> createState() => _SegmentedTabsState();
}

/// The selected segment's raised fill is one pill that slides between
/// segments ([SlidingTabIndicator]) instead of each segment fading its own
/// background in and out.
class _SegmentedTabsState extends State<SegmentedTabs>
    with SlidingTabIndicator {
  @override
  int get selectedTab => widget.selectedIndex;

  @override
  Widget build(BuildContext context) {
    final c = context.colors;
    final accent = widget.accentColor ?? c.primaryText;
    scheduleMarkerMeasure();
    final pillPlaced = markerRect != null;

    final strip = Stack(
      children: [
        slidingMarker(
          context,
          child: DecoratedBox(decoration: _selectedDecoration(c)),
        ),
        Row(
          key: rowKey,
          mainAxisSize: MainAxisSize.min,
          children: [
            for (var i = 0; i < widget.tabs.length; i++)
              _Segment(
                key: tabKey(i),
                tab: widget.tabs[i],
                selected: i == widget.selectedIndex,
                drawsBackground: !pillPlaced,
                accent: accent,
                onTap: () => widget.onSelected(i),
              ),
          ],
        ),
      ],
    );
    Widget scroll(Widget child) => SingleChildScrollView(
          scrollDirection: Axis.horizontal,
          child: child,
        );
    final frame = Container(
      padding: const EdgeInsets.all(AppSpacing.x4),
      decoration: BoxDecoration(
        color: c.card2,
        borderRadius: BorderRadius.circular(AppRadius.md),
        border: Border.all(color: c.hairline),
      ),
      child: widget.scrollFrame ? strip : scroll(strip),
    );
    return widget.scrollFrame ? scroll(frame) : frame;
  }
}

BoxDecoration _selectedDecoration(AppColors c) => BoxDecoration(
      color: c.card,
      borderRadius: BorderRadius.circular(AppRadius.sm),
      border: Border.all(color: c.border),
      boxShadow: [
        BoxShadow(color: c.shadow, blurRadius: 4, offset: const Offset(0, 1)),
      ],
    );

class _Segment extends StatelessWidget {
  final SegmentedTab tab;
  final bool selected;

  /// False once the strip's sliding pill is in place (it draws the selected
  /// background instead).
  final bool drawsBackground;
  final Color accent;
  final VoidCallback onTap;

  const _Segment({
    super.key,
    required this.tab,
    required this.selected,
    required this.drawsBackground,
    required this.accent,
    required this.onTap,
  });

  @override
  Widget build(BuildContext context) {
    final c = context.colors;
    final fg = selected ? accent : c.textM;
    final labelStyle = context.text.labelMedium!;

    return Semantics(
      button: true,
      selected: selected,
      label: tab.label,
      excludeSemantics: true,
      child: MouseRegion(
        cursor: SystemMouseCursors.click,
        child: AppFocusRing(
          onTap: onTap,
          radius: AppRadius.sm,
          child: Container(
            padding: const EdgeInsets.symmetric(
              horizontal: AppSpacing.x14,
              vertical: AppSpacing.x8,
            ),
            decoration: selected && drawsBackground
                ? _selectedDecoration(c)
                : BoxDecoration(
                    borderRadius: BorderRadius.circular(AppRadius.sm),
                    border: Border.all(color: AppColors.transparent),
                  ),
            child: Row(
              mainAxisSize: MainAxisSize.min,
              children: [
                if (tab.icon != null) ...[
                  LineIcon(tab.icon!, size: 15, color: fg),
                  const SizedBox(width: AppSpacing.x6),
                ],
                // Sized to the bold width so selecting a segment never
                // nudges the segments after it (the pill would then chase a
                // moving target).
                SizedBox(
                  width: boldLabelWidth(context, tab.label, labelStyle),
                  child: Text(
                    tab.label,
                    maxLines: 1,
                    textAlign: TextAlign.center,
                    style: labelStyle.copyWith(
                      color: fg,
                      fontWeight: selected ? FontWeight.w700 : FontWeight.w600,
                    ),
                  ),
                ),
                if (tab.count != null) ...[
                  const SizedBox(width: AppSpacing.x6),
                  Text(
                    tab.count!,
                    style: context
                        .monoWith(size: 10, color: fg)
                        .copyWith(height: 1),
                  ),
                ],
              ],
            ),
          ),
        ),
      ),
    );
  }
}
