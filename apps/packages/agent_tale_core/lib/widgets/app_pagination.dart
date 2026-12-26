// Numbered pager for server- or client-paged lists (Discover agents …):
// prev / next arrows, page chips with ellipsis gaps and an optional
// "x–y of N" range. One widget so every paged list has the same controls,
// focus ring and accessible names. Below [AppBreakpoints.mobile] it collapses to
// prev · "n / N" · next so it never overflows a phone.

import 'package:agent_tale_core/tokens/ui.dart';
import 'package:agent_tale_core/widgets/app_chips.dart';
import 'package:agent_tale_core/widgets/app_icon_button.dart';
import 'package:agent_tale_core/widgets/line_icon.dart';
import 'package:flutter/material.dart';

/// Number of pages needed for [total] items at [pageSize] (0 when empty).
int paginationPageCount(int total, int pageSize) =>
    (total <= 0 || pageSize <= 0) ? 0 : (total + pageSize - 1) ~/ pageSize;

/// The page entries to render for [current] of [pageCount] (both 1-based):
/// first and last page always, [siblings] pages around the current one, and
/// `null` where a run of pages is elided (an ellipsis).
List<int?> paginationItems(int current, int pageCount, {int siblings = 1}) {
  if (pageCount <= 0) return const [];
  // first + last + current + 2 siblings + 2 ellipsis slots.
  final maxFull = siblings * 2 + 5;
  if (pageCount <= maxFull) return [for (var p = 1; p <= pageCount; p++) p];
  final cur = current.clamp(1, pageCount);
  final left = (cur - siblings).clamp(1, pageCount);
  final right = (cur + siblings).clamp(1, pageCount);
  final showLeftGap = left > 3;
  final showRightGap = right < pageCount - 2;
  final items = <int?>[];
  if (!showLeftGap) {
    for (var p = 1; p <= siblings * 2 + 3; p++) {
      items.add(p);
    }
    items
      ..add(null)
      ..add(pageCount);
  } else if (!showRightGap) {
    items
      ..add(1)
      ..add(null);
    for (var p = pageCount - (siblings * 2 + 2); p <= pageCount; p++) {
      items.add(p);
    }
  } else {
    items
      ..add(1)
      ..add(null);
    for (var p = left; p <= right; p++) {
      items.add(p);
    }
    items
      ..add(null)
      ..add(pageCount);
  }
  return items;
}

class AppPagination extends StatelessWidget {
  /// Current page, 1-based.
  final int page;
  final int pageCount;
  final ValueChanged<int> onPageChanged;

  /// With [pageSize], shows the "x–y of N" range beside the pager.
  final int? totalItems;
  final int? pageSize;

  const AppPagination({
    super.key,
    required this.page,
    required this.pageCount,
    required this.onPageChanged,
    this.totalItems,
    this.pageSize,
  });

  @override
  Widget build(BuildContext context) {
    if (pageCount <= 1) return const SizedBox.shrink();
    final l10n = context.l10n;
    final c = context.colors;
    final compact = AppBreakpoints.isMobile(MediaQuery.sizeOf(context).width);
    final cur = page.clamp(1, pageCount);

    final prev = AppIconButton(
      icon: LineIconGlyph.arrowL,
      tooltip: l10n.paginationPrevious,
      size: AppIconButtonSize.lg,
      onPressed: cur > 1 ? () => onPageChanged(cur - 1) : null,
    );
    final next = AppIconButton(
      icon: LineIconGlyph.arrowRight,
      tooltip: l10n.paginationNext,
      size: AppIconButtonSize.lg,
      onPressed: cur < pageCount ? () => onPageChanged(cur + 1) : null,
    );

    final total = totalItems;
    final size = pageSize;
    Widget? range;
    if (total != null && size != null && total > 0 && !compact) {
      final from = (cur - 1) * size + 1;
      final to = (cur * size).clamp(from, total);
      range = Text(
        l10n.paginationRange(from, to, total),
        style: context.text.bodySmall!.copyWith(color: c.textM),
      );
    }

    final Widget controls;
    if (compact) {
      controls = Row(
        mainAxisSize: MainAxisSize.min,
        children: [
          prev,
          const Gap(AppSpacing.md),
          Semantics(
            label: l10n.paginationPage(cur),
            excludeSemantics: true,
            child: Text(
              l10n.paginationPageOf(cur, pageCount),
              style: context.text.labelMedium!.copyWith(color: c.textB),
            ),
          ),
          const Gap(AppSpacing.md),
          next,
        ],
      );
    } else {
      controls = Wrap(
        crossAxisAlignment: WrapCrossAlignment.center,
        alignment: WrapAlignment.center,
        spacing: AppSpacing.xs,
        runSpacing: AppSpacing.xs,
        children: [
          prev,
          for (final p in paginationItems(cur, pageCount))
            if (p == null)
              Padding(
                padding: const EdgeInsets.symmetric(horizontal: AppSpacing.xs),
                child: ExcludeSemantics(
                  child: Text(
                    '…',
                    style: context.text.labelMedium!.copyWith(color: c.textM),
                  ),
                ),
              )
            else
              AppChip(
                label: '$p',
                selected: p == cur,
                semanticLabel: l10n.paginationPage(p),
                onTap: p == cur ? null : () => onPageChanged(p),
              ),
          next,
        ],
      );
    }

    return Semantics(
      container: true,
      label: l10n.paginationLabel,
      child: Column(
        mainAxisSize: MainAxisSize.min,
        children: [
          controls,
          if (range != null) ...[const Gap(AppSpacing.sm), range],
        ],
      ),
    );
  }
}
