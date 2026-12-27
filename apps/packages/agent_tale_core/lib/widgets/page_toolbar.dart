// Row with search, filters and sorting.
import 'package:agent_tale_core/tokens/ui.dart';
import 'package:flutter/material.dart';

/// Orders search, filters, sort and view controls without owning their state.
class PageToolbar extends StatelessWidget {
  const PageToolbar({
    super.key,
    this.search,
    this.filters = const [],
    this.sort,
    this.view,
  });

  final Widget? search;
  final List<Widget> filters;
  final Widget? sort;
  final Widget? view;

  @override
  Widget build(BuildContext context) {
    final controls = [
      ...filters,
      if (sort != null) sort!,
      if (view != null) view!,
    ];
    final actions = Wrap(
      spacing: AppSpacing.x8,
      runSpacing: AppSpacing.x8,
      crossAxisAlignment: WrapCrossAlignment.center,
      children: controls,
    );
    if (search == null) return actions;
    if (controls.isEmpty) return search!;

    return LayoutBuilder(
      builder: (context, constraints) {
        if (AppBreakpoints.isNarrow(constraints.maxWidth) ||
            !constraints.hasBoundedWidth) {
          return Column(
            crossAxisAlignment: CrossAxisAlignment.start,
            children: [search!, const Gap(AppSpacing.x8), actions],
          );
        }
        return Row(
          crossAxisAlignment: CrossAxisAlignment.start,
          children: [
            Expanded(child: search!),
            const Gap(AppSpacing.x12),
            Flexible(flex: 2, child: actions),
          ],
        );
      },
    );
  }
}
