// Shared modal bottom sheet. Every bottom sheet goes through [AppSheet.show]
// so the surface, top radius, scrim, width cap, height cap and keyboard inset
// come from one place (raw `showModalBottomSheet` is ratcheted at 0 by
// `raw-bottomsheet` in apps/web/tool/check_conventions.sh).
//
// The sheet surface itself (fill, hairline frame, `xl` top corners) is the
// app theme's `bottomSheetTheme`; bodies never draw their own card around
// themselves. [AppSheet] is the optional body layout: drag handle, optional
// title row and footer actions.

import 'package:agent_tale_core/tokens/ui.dart';
import 'package:flutter/material.dart';

class AppSheet extends StatelessWidget {
  /// Header text; omitted when null (the body brings its own heading).
  final String? title;

  /// Widget before the title (a back button once a detail view is pushed).
  final Widget? leading;

  /// Widget at the end of the title row (a count, a "new" action).
  final Widget? trailing;

  final Widget child;

  /// Footer widgets (typically `DialogAction`s), right-aligned in a row.
  final List<Widget> actions;

  /// True wraps [child] in a scroll view; false hands it the remaining
  /// height instead, for bodies that host their own scrollable (a
  /// `ListView`, a rail).
  final bool scrollable;

  const AppSheet({
    super.key,
    required this.child,
    this.title,
    this.leading,
    this.trailing,
    this.actions = const [],
    this.scrollable = true,
  });

  /// Opens a modal bottom sheet. [maxWidth] caps the sheet on wide windows;
  /// [maxHeightFactor] is the share of the viewport height it may take.
  static Future<T?> show<T>(
    BuildContext context, {
    required WidgetBuilder builder,
    double maxWidth = AppSizing.sheetMax,
    double maxHeightFactor = 0.85,
    bool isDismissible = true,
    Color? backgroundColor,
  }) {
    final height = MediaQuery.sizeOf(context).height;
    return showModalBottomSheet<T>(
      context: context,
      isScrollControlled: true,
      useSafeArea: true,
      isDismissible: isDismissible,
      barrierColor: AppColors.scrim,
      // Null keeps the theme's sheet surface; the mobile More sheet passes
      // the shell colour.
      backgroundColor: backgroundColor,
      clipBehavior: Clip.antiAlias,
      constraints: BoxConstraints(
        maxWidth: maxWidth,
        maxHeight: height * maxHeightFactor,
      ),
      // Lift the body above the on-screen keyboard.
      builder: (ctx) => Padding(
        padding: EdgeInsets.only(bottom: MediaQuery.viewInsetsOf(ctx).bottom),
        child: builder(ctx),
      ),
    );
  }

  @override
  Widget build(BuildContext context) {
    final c = context.colors;
    final head = title;
    final body = scrollable
        ? Flexible(child: SingleChildScrollView(child: child))
        : Flexible(child: child);
    return SafeArea(
      top: false,
      child: Padding(
        padding: const EdgeInsets.fromLTRB(
          AppSpacing.lg,
          0,
          AppSpacing.lg,
          AppSpacing.lg,
        ),
        child: Column(
          mainAxisSize: MainAxisSize.min,
          crossAxisAlignment: CrossAxisAlignment.stretch,
          children: [
            const AppSheetHandle(),
            if (head != null || leading != null || trailing != null) ...[
              Row(
                children: [
                  if (leading != null) ...[
                    leading!,
                    const Gap(AppSpacing.sm),
                  ],
                  Expanded(
                    child: head == null
                        ? const SizedBox.shrink()
                        : Semantics(
                            header: true,
                            child: Text(
                              head,
                              maxLines: 1,
                              overflow: TextOverflow.ellipsis,
                              style: context.text.titleSmall!
                                  .copyWith(color: c.textH),
                            ),
                          ),
                  ),
                  if (trailing != null) trailing!,
                ],
              ),
              const Gap(AppSpacing.md),
            ],
            body,
            if (actions.isNotEmpty) ...[
              const Gap(AppSpacing.lg),
              Row(
                mainAxisAlignment: MainAxisAlignment.end,
                children: [
                  for (var i = 0; i < actions.length; i++) ...[
                    if (i > 0) const Gap(AppSpacing.sm),
                    actions[i],
                  ],
                ],
              ),
            ],
          ],
        ),
      ),
    );
  }
}

/// The grab bar at the top of a bottom sheet. [AppSheet] draws it; bodies
/// with their own layout (the shell's "More" sheet) place it themselves.
class AppSheetHandle extends StatelessWidget {
  const AppSheetHandle({super.key});

  @override
  Widget build(BuildContext context) {
    return ExcludeSemantics(
      child: Padding(
        padding:
            const EdgeInsets.only(top: AppSpacing.x10, bottom: AppSpacing.x10),
        child: Center(
          child: Container(
            width: AppSpacing.x36,
            height: AppSpacing.x4,
            decoration: BoxDecoration(
              color: context.colors.border2,
              borderRadius: BorderRadius.circular(AppRadius.pill),
            ),
          ),
        ),
      ),
    );
  }
}
