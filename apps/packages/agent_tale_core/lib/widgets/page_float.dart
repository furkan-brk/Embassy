// Room for a round button floating over the bottom right corner of a page.
// The shell that draws the button provides [PageFloat]; ModulePage then keeps
// its last content clear of it and reports how tall its pinned footer is, so
// the button can sit above the footer instead of covering its actions.
import 'package:flutter/rendering.dart';
import 'package:flutter/widgets.dart';

import '../tokens/ui.dart';

class PageFloat extends InheritedWidget {
  const PageFloat({super.key, required this.footer, required super.child});

  /// Height of the visible page's pinned footer; 0 without one.
  final ValueNotifier<double> footer;

  /// Bottom space a page leaves free: the button, its margin and a little air.
  static const extent =
      AppSizing.floatingAction + AppSpacing.x24 + AppSpacing.x8;

  static PageFloat? maybeOf(BuildContext context) =>
      context.dependOnInheritedWidgetOfExactType<PageFloat>();

  /// Same lookup without a dependency, for callbacks outside build.
  static PageFloat? read(BuildContext context) =>
      context.getInheritedWidgetOfExactType<PageFloat>();

  @override
  bool updateShouldNotify(PageFloat oldWidget) => footer != oldWidget.footer;
}

/// Reports its child's height to [PageFloat.footer] while mounted.
class PageFloatFooter extends StatefulWidget {
  const PageFloatFooter({super.key, required this.child});

  final Widget child;

  @override
  State<PageFloatFooter> createState() => _PageFloatFooterState();
}

class _PageFloatFooterState extends State<PageFloatFooter> {
  // During a route change two footers can be mounted; the newest one counts.
  static final _owners = Expando<Object>();
  ValueNotifier<double>? _target;

  @override
  void didChangeDependencies() {
    super.didChangeDependencies();
    _target = PageFloat.maybeOf(context)?.footer;
    if (_target case final target?) _owners[target] = this;
  }

  void _report(double height) =>
      WidgetsBinding.instance.addPostFrameCallback((_) {
        final target = _target;
        if (mounted && target != null && _owners[target] == this) {
          target.value = height;
        }
      });

  @override
  void dispose() {
    final target = _target;
    if (target != null && _owners[target] == this) {
      _owners[target] = null;
      WidgetsBinding.instance.addPostFrameCallback((_) {
        if (_owners[target] == null) target.value = 0;
      });
    }
    super.dispose();
  }

  @override
  Widget build(BuildContext context) =>
      _HeightReporter(onHeight: _report, child: widget.child);
}

class _HeightReporter extends SingleChildRenderObjectWidget {
  const _HeightReporter({required this.onHeight, required super.child});

  final ValueChanged<double> onHeight;

  @override
  RenderObject createRenderObject(BuildContext context) =>
      _RenderHeightReporter(onHeight);
}

class _RenderHeightReporter extends RenderProxyBox {
  _RenderHeightReporter(this.onHeight);

  final ValueChanged<double> onHeight;
  double? _last;

  @override
  void performLayout() {
    super.performLayout();
    if (size.height == _last) return;
    _last = size.height;
    onHeight(size.height);
  }
}
