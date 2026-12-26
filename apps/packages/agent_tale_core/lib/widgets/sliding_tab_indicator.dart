// The selected-tab marker that slides between tabs (faz 4 motion language).
// SegmentedTabs (raised pill) and UnderlineTabs (2px line) share it, so every
// tab strip in the app moves the same way.
//
// The marker is positioned from the measured rect of the selected tab after
// layout. Until the first measurement lands (the very first frame) the strip
// asks the selected tab to draw its own marker, so nothing flashes.

import 'package:agent_tale_core/utils/animations.dart';
import 'package:flutter/material.dart';

mixin SlidingTabIndicator<T extends StatefulWidget> on State<T> {
  /// Key of the Row that holds the tabs; the marker is laid out in its frame.
  final rowKey = GlobalKey();
  final List<GlobalKey> _tabKeys = [];
  Rect? _marker;

  /// The selected tab's index in the row.
  int get selectedTab;

  /// The key for tab [i]; keys are kept across rebuilds.
  GlobalKey tabKey(int i) {
    while (_tabKeys.length <= i) {
      _tabKeys.add(GlobalKey());
    }
    return _tabKeys[i];
  }

  /// Null until the first measurement; tabs draw their own marker meanwhile.
  Rect? get markerRect => _marker;

  void _measure(Duration _) {
    if (!mounted) return;
    final i = selectedTab;
    if (i < 0 || i >= _tabKeys.length) return;
    final row = rowKey.currentContext?.findRenderObject() as RenderBox?;
    final tab = _tabKeys[i].currentContext?.findRenderObject() as RenderBox?;
    if (row == null || tab == null || !row.hasSize || !tab.hasSize) return;
    final rect = tab.localToGlobal(Offset.zero, ancestor: row) & tab.size;
    if (rect != _marker) setState(() => _marker = rect);
  }

  /// Call at the top of build: re-measures after every layout pass that
  /// rebuilt the strip (tab change, label change, text scale); a no-op when
  /// the rect did not move.
  void scheduleMarkerMeasure() =>
      WidgetsBinding.instance.addPostFrameCallback(_measure);

  /// The marker positioned behind (or under) the selected tab. [place] maps
  /// the measured tab rect to the rect the marker occupies.
  Widget slidingMarker(
    BuildContext context, {
    required Widget child,
    Rect Function(Rect tab)? place,
  }) {
    final m = _marker;
    if (m == null) return const SizedBox.shrink();
    final r = place == null ? m : place(m);
    final reduced = MediaQuery.maybeOf(context)?.disableAnimations ?? false;
    return AnimatedPositioned(
      duration: reduced ? Duration.zero : AppAnimations.transitionDuration,
      curve: AppAnimations.enterCurve,
      left: r.left,
      top: r.top,
      width: r.width,
      height: r.height,
      child: child,
    );
  }
}

/// Width of [label] in its bold (selected) weight, rounded up. Tab labels are
/// sized to it so selecting a tab never nudges the tabs after it.
double boldLabelWidth(BuildContext context, String label, TextStyle style) {
  final painter = TextPainter(
    text: TextSpan(
      text: label,
      style: style.copyWith(fontWeight: FontWeight.w700),
    ),
    maxLines: 1,
    textDirection: Directionality.of(context),
    textScaler: MediaQuery.textScalerOf(context),
  )..layout();
  final w = painter.width;
  painter.dispose();
  // Round up: a fractional width can wrap the last glyph.
  return w.ceilToDouble();
}
