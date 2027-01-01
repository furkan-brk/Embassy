/// Page-section tabs using the app’s shared sliding indicator.
library;

import 'package:agent_tale_core/tokens/ui.dart';
import 'package:agent_tale_core/widgets/line_icon.dart';
import 'package:agent_tale_core/widgets/sliding_tab_indicator.dart';
import 'package:flutter/material.dart';
import 'package:flutter/services.dart';

class AppTab {
  final String label;
  final int? count;

  /// A formatted counter for values such as 99+.
  final String? countLabel;
  final LineIconGlyph? icon;

  const AppTab({required this.label, this.count, this.countLabel, this.icon})
      : assert(count == null || countLabel == null);
}

class AppTabs extends StatefulWidget {
  final List<AppTab> tabs;
  final int selected;
  final ValueChanged<int> onChanged;
  final double horizontalPadding;

  /// Space between tabs, for a strip whose first label sits on the page edge
  /// (with [horizontalPadding] zero).
  final double gap;
  final bool revealSelected;

  const AppTabs({
    super.key,
    required this.tabs,
    required this.selected,
    required this.onChanged,
    this.revealSelected = false,
    this.horizontalPadding = AppSpacing.x16,
    this.gap = 0,
  });

  @override
  State<AppTabs> createState() => _AppTabsState();
}

/// The active tab's 2px line slides between tabs ([SlidingTabIndicator]).
class _AppTabsState extends State<AppTabs> with SlidingTabIndicator {
  @override
  int get selectedTab => widget.selected;

  @override
  void didChangeDependencies() {
    super.didChangeDependencies();
    if (widget.revealSelected) {
      MediaQuery.sizeOf(context);
      MediaQuery.textScalerOf(context);
      _reveal();
    }
  }

  @override
  void didUpdateWidget(AppTabs oldWidget) {
    super.didUpdateWidget(oldWidget);
    if (widget.revealSelected &&
        (oldWidget.selected != widget.selected ||
            oldWidget.tabs.length != widget.tabs.length)) {
      _reveal();
    }
  }

  void _reveal() {
    WidgetsBinding.instance.addPostFrameCallback((_) {
      if (!mounted ||
          widget.selected < 0 ||
          widget.selected >= widget.tabs.length) {
        return;
      }
      final tab = tabKey(widget.selected).currentContext;
      final target = tab?.findRenderObject();
      if (tab == null || target == null || !target.attached) return;
      Scrollable.maybeOf(tab, axis: Axis.horizontal)
          ?.position
          .ensureVisible(target, alignment: .5);
    });
  }

  final _focusNodes = <FocusNode>[];

  FocusNode _focusNode(int index) {
    while (_focusNodes.length <= index) {
      _focusNodes.add(FocusNode());
    }
    return _focusNodes[index];
  }

  @override
  void dispose() {
    for (final node in _focusNodes) {
      node.dispose();
    }
    super.dispose();
  }

  KeyEventResult _moveFocus(KeyEvent event, int index) {
    if (event is! KeyDownEvent) return KeyEventResult.ignored;
    final forward = Directionality.of(context) == TextDirection.ltr ? 1 : -1;
    final length = widget.tabs.length;
    final next = switch (event.logicalKey) {
      LogicalKeyboardKey.arrowRight => (index + forward) % length,
      LogicalKeyboardKey.arrowLeft => (index - forward) % length,
      LogicalKeyboardKey.home => 0,
      LogicalKeyboardKey.end => length - 1,
      _ => null,
    };
    if (next == null) return KeyEventResult.ignored;
    _focusNode(next).requestFocus();
    return KeyEventResult.handled;
  }

  // Which edges have tabs scrolled out of view. A strip that overflows (a
  // narrow screen, text zoom) fades on that edge so the cut-off tab reads as
  // "scroll for more" instead of a clipped label.
  bool _moreBefore = false;
  bool _moreAfter = false;

  bool _onMetrics(ScrollMetrics m) {
    final before = m.extentBefore > 0;
    final after = m.extentAfter > 0;
    if (before != _moreBefore || after != _moreAfter) {
      setState(() {
        _moreBefore = before;
        _moreAfter = after;
      });
    }
    return false;
  }

  @override
  Widget build(BuildContext context) {
    if (widget.tabs.isEmpty) return const SizedBox.shrink();
    final c = context.colors;
    scheduleMarkerMeasure();
    final linePlaced = widget.selected >= 0 &&
        widget.selected < widget.tabs.length &&
        markerRect != null;
    Widget strip = SingleChildScrollView(
      scrollDirection: Axis.horizontal,
      child: Stack(
        children: [
          Row(
            key: rowKey,
            children: [
              for (var i = 0; i < widget.tabs.length; i++) ...[
                if (i > 0 && widget.gap > 0) Gap(widget.gap),
                _Tab(
                  key: tabKey(i),
                  tab: widget.tabs[i],
                  active: i == widget.selected,
                  drawsLine: !linePlaced,
                  horizontalPadding: widget.horizontalPadding,
                  focusNode: _focusNode(i),
                  onKeyEvent: (_, event) => _moveFocus(event, i),
                  onTap: () => widget.onChanged(i),
                ),
              ],
            ],
          ),
          if (linePlaced)
            slidingMarker(
              context,
              place: (t) => Rect.fromLTWH(t.left, t.bottom - 2, t.width, 2),
              child: ColoredBox(color: c.primary),
            ),
        ],
      ),
    );
    // Always masked (opaque when nothing overflows) so toggling the fade
    // never rebuilds the scroll view and resets its offset.
    strip = ShaderMask(
      blendMode: BlendMode.dstIn,
      shaderCallback: (rect) {
        final fade = (AppSpacing.x32 / rect.width).clamp(0.0, 0.5);
        return LinearGradient(
          colors: [
            _moreBefore ? AppColors.transparent : c.textH,
            c.textH,
            c.textH,
            _moreAfter ? AppColors.transparent : c.textH,
          ],
          stops: [0, fade, 1 - fade, 1],
        ).createShader(rect);
      },
      child: strip,
    );
    return DecoratedBox(
      decoration: BoxDecoration(
        border: Border(bottom: BorderSide(color: c.hairline)),
      ),
      child: NotificationListener<ScrollMetricsNotification>(
        onNotification: (n) => _onMetrics(n.metrics),
        child: NotificationListener<ScrollNotification>(
          onNotification: (n) => _onMetrics(n.metrics),
          child: strip,
        ),
      ),
    );
  }
}

class _Tab extends StatelessWidget {
  final AppTab tab;
  final bool active;

  /// False once the strip's sliding line is in place (it draws the line).
  final bool drawsLine;
  final VoidCallback onTap;
  final double horizontalPadding;
  final FocusNode focusNode;
  final FocusOnKeyEventCallback onKeyEvent;

  const _Tab({
    super.key,
    required this.tab,
    required this.active,
    required this.drawsLine,
    required this.onTap,
    required this.horizontalPadding,
    required this.focusNode,
    required this.onKeyEvent,
  });

  @override
  Widget build(BuildContext context) {
    final c = context.colors;
    final count = tab.countLabel ?? tab.count?.toString();
    final labelStyle = context.type.tabLabel;
    return Semantics(
      button: true,
      selected: active,
      label: count == null ? tab.label : '${tab.label}, $count',
      child: Focus(
        canRequestFocus: false,
        onKeyEvent: onKeyEvent,
        child: InkWell(
          focusNode: focusNode,
          onFocusChange: (focused) {
            if (!focused) return;
            final tab = context.findRenderObject();
            if (tab != null) {
              Scrollable.maybeOf(context, axis: Axis.horizontal)
                  ?.position
                  .ensureVisible(tab, alignment: 0.5);
            }
          },
          onTap: onTap,
          focusColor: c.gold.withValues(alpha: 0.12),
          child: Container(
            constraints: const BoxConstraints(
              minHeight: AppSizing.minTapTarget,
            ),
            padding: EdgeInsets.symmetric(horizontal: horizontalPadding),
            decoration: BoxDecoration(
              border: Border(
                bottom: BorderSide(
                  color:
                      active && drawsLine ? c.primary : AppColors.transparent,
                  width: 2,
                ),
              ),
            ),
            child: ExcludeSemantics(
              child: Row(
                mainAxisSize: MainAxisSize.min,
                children: [
                  if (tab.icon != null) ...[
                    LineIcon(
                      tab.icon!,
                      size: 16,
                      color: active ? c.textH : c.textM,
                    ),
                    const Gap(AppSpacing.x8),
                  ],
                  // Sized to the bold width so selecting a tab never nudges the
                  // tabs after it (the line would then chase a moving target).
                  SizedBox(
                    width: boldLabelWidth(context, tab.label, labelStyle),
                    child: Text(
                      tab.label,
                      maxLines: 1,
                      textAlign: TextAlign.center,
                      style: labelStyle.copyWith(
                        fontWeight: active ? FontWeight.w700 : FontWeight.w500,
                        color: active ? c.textH : c.textM,
                      ),
                    ),
                  ),
                  if (count != null) ...[
                    const Gap(AppSpacing.x8),
                    Text(
                      count,
                      style: context.type.tabCount.copyWith(
                        color: active ? c.primaryText : c.textM,
                      ),
                    ),
                  ],
                ],
              ),
            ),
          ),
        ),
      ),
    );
  }
}
