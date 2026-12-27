// The four states of a module screen (redesign-2026-10): loading, empty,
// error, offline — a small glyph mark, one eyebrow, one sentence, one action.
// No illustrated boxes: the mark is a ringed glyph, tinted by the state (muted
// for empty, error for error, warning for offline), so every module's empty
// and failure states read alike. Use instead of hand-rolled spinners / text.

import 'package:agent_tale_core/tokens/ui.dart';
import 'package:agent_tale_core/widgets/app_buttons.dart';
import 'package:agent_tale_core/widgets/app_spinner.dart';
import 'package:agent_tale_core/widgets/line_icon.dart';
import 'package:agent_tale_core/widgets/skeleton_box.dart';
import 'package:flutter/material.dart';

enum ModuleStateKind {
  loading,
  empty,
  error,
  offline,
  signInRequired,
  forbidden,
}

class ModuleStateView extends StatelessWidget {
  final ModuleStateKind kind;

  /// Module name shown as the gold eyebrow ("Discover", "Collection").
  final String eyebrow;

  /// The one sentence. Also labels the inline loading spinner.
  final String message;
  final bool _inline;

  /// Optional secondary line (what the user can try, or what was preserved).
  final String? detail;

  /// Mono diagnostic code for error/offline (`CATALOG_FETCH_FAILED · 503`).
  final String? code;

  final String? actionLabel;
  final VoidCallback? onAction;

  /// Number of skeleton rows while loading.
  final int skeletonRows;

  /// Glyph in the state mark. Defaults per kind (empty: star, error: alert,
  /// offline: plug); pass the module's own nav glyph for an empty state that
  /// names the module at a glance. Not shown while loading.
  final LineIconGlyph? glyph;

  /// Whether to draw the ringed [StateMark] above the eyebrow. Set false for
  /// quiet list/filter empty states where a decorative icon is noise.
  final bool showMark;

  const ModuleStateView({
    super.key,
    required this.kind,
    required this.eyebrow,
    this.message = '',
    this.detail,
    this.code,
    this.actionLabel,
    this.onAction,
    this.skeletonRows = 6,
    this.glyph,
    this.showMark = true,
  }) : _inline = false;

  /// Short status inside a section that already has its own header.
  const ModuleStateView.inline({
    super.key,
    required this.kind,
    required this.message,
    this.actionLabel,
    this.onAction,
  })  : _inline = true,
        eyebrow = '',
        detail = null,
        code = null,
        skeletonRows = 0,
        glyph = null,
        showMark = false;

  @override
  Widget build(BuildContext context) {
    final c = context.colors;
    final isLoading = kind == ModuleStateKind.loading;
    final isProblem = kind == ModuleStateKind.error ||
        kind == ModuleStateKind.offline ||
        kind == ModuleStateKind.forbidden;

    if (_inline) {
      if (isLoading) {
        return Padding(
          padding: const EdgeInsets.symmetric(vertical: AppSpacing.x12),
          child: Center(
            child: AppSpinner(size: AppSpinnerSize.lg, semanticLabel: message),
          ),
        );
      }
      final text = Text(
        message,
        style: context.text.bodySmall?.copyWith(
          color: isProblem ? c.error : c.textM,
        ),
      );
      return Semantics(
        liveRegion: isProblem,
        child: actionLabel == null || onAction == null
            ? text
            : Row(
                children: [
                  Expanded(child: text),
                  Padding(
                    padding: const EdgeInsets.only(left: AppSpacing.x12),
                    child: TextLinkButton(
                      label: actionLabel!,
                      onPressed: onAction,
                    ),
                  ),
                ],
              ),
      );
    }

    final body = isLoading
        ? _Loading(rows: skeletonRows)
        : Column(
            crossAxisAlignment: CrossAxisAlignment.start,
            children: [
              Semantics(
                liveRegion: isProblem,
                child: Text(
                  message,
                  style: context.text.titleLarge!.copyWith(
                    height: 1.45,
                    color: c.textH,
                  ),
                ),
              ),
              if (detail != null) ...[
                const Gap(AppSpacing.x8),
                Text(detail!, style: context.type.small),
              ],
              if (code != null) ...[
                const Gap(AppSpacing.x8),
                MonoStateCode(code!),
              ],
              if (actionLabel != null && onAction != null) ...[
                const Gap(AppSpacing.x16),
                kind == ModuleStateKind.empty ||
                        kind == ModuleStateKind.signInRequired
                    ? PrimaryButton(label: actionLabel!, onPressed: onAction)
                    : SecondaryButton(
                        label: actionLabel!,
                        onPressed: onAction!,
                      ),
              ],
            ],
          );

    final content = Align(
      alignment: Alignment.topLeft,
      child: ConstrainedBox(
        constraints: const BoxConstraints(maxWidth: 640),
        child: Padding(
          padding: const EdgeInsets.only(
            top: AppSpacing.x8,
            bottom: AppSpacing.x40,
          ),
          child: Column(
            crossAxisAlignment: CrossAxisAlignment.start,
            children: [
              if (!isLoading && showMark) ...[
                StateMark(kind: kind, glyph: glyph),
                const Gap(AppSpacing.x16),
              ],
              if (eyebrow.trim().isNotEmpty) ...[
                Text(context.upper(eyebrow), style: context.type.eyebrow),
                const Gap(AppSpacing.x12),
              ],
              body,
            ],
          ),
        ),
      ),
    );
    // A short box (a phone under a page header and tabs) scrolls the state
    // instead of overflowing; unbounded parents (lists) lay it out as before.
    return LayoutBuilder(
      builder: (context, constraints) => constraints.hasBoundedHeight
          ? SingleChildScrollView(child: content)
          : content,
    );
  }
}

/// The small ringed glyph at the top of a [ModuleStateView]: an outer hairline
/// ring around a filled disc, both tinted by the state.
class StateMark extends StatelessWidget {
  final ModuleStateKind kind;
  final LineIconGlyph? glyph;
  const StateMark({super.key, required this.kind, this.glyph});

  static const double size = 52;

  @override
  Widget build(BuildContext context) {
    final c = context.colors;
    final (tint, fallback) = switch (kind) {
      ModuleStateKind.error => (c.error, LineIconGlyph.alert),
      ModuleStateKind.offline => (c.warning, LineIconGlyph.plug),
      ModuleStateKind.signInRequired => (c.primaryText, LineIconGlyph.user),
      ModuleStateKind.forbidden => (c.warning, LineIconGlyph.lock),
      _ => (c.gold, LineIconGlyph.star),
    };
    return ExcludeSemantics(
      child: Container(
        width: size,
        height: size,
        padding: const EdgeInsets.all(AppSpacing.x6),
        decoration: BoxDecoration(
          shape: BoxShape.circle,
          border: Border.all(color: tint.withValues(alpha: 0.18)),
        ),
        child: DecoratedBox(
          decoration: BoxDecoration(
            shape: BoxShape.circle,
            color: Color.alphaBlend(tint.withValues(alpha: 0.10), c.card),
            border: Border.all(color: tint.withValues(alpha: 0.32)),
          ),
          child: Center(
            child: LineIcon(glyph ?? fallback, size: 18, color: tint),
          ),
        ),
      ),
    );
  }
}

/// Mono diagnostic line used by error/offline states.
class MonoStateCode extends StatelessWidget {
  final String code;
  const MonoStateCode(this.code, {super.key});

  @override
  Widget build(BuildContext context) => Text(
        code,
        style: context.type.mono.copyWith(color: context.colors.textM),
      );
}

class _Loading extends StatelessWidget {
  final int rows;
  const _Loading({required this.rows});

  @override
  Widget build(BuildContext context) {
    final c = context.colors;
    return Semantics(
      label: 'Loading',
      liveRegion: true,
      child: Column(
        crossAxisAlignment: CrossAxisAlignment.start,
        children: [
          const SkeletonBox(widthFactor: 0.46, height: 26),
          const Gap(AppSpacing.x16),
          const SkeletonBox(widthFactor: 0.7, height: 12),
          for (var i = 0; i < rows; i++)
            Container(
              margin: const EdgeInsets.only(top: AppSpacing.x16),
              padding: const EdgeInsets.only(bottom: AppSpacing.x16),
              decoration: BoxDecoration(
                border: Border(bottom: BorderSide(color: c.hairline)),
              ),
              child: const Row(
                children: [
                  Expanded(flex: 28, child: SkeletonBox(height: 12)),
                  Gap(AppSpacing.x16),
                  Expanded(flex: 18, child: SkeletonBox(height: 12)),
                  Gap(AppSpacing.x16),
                  Expanded(flex: 22, child: SkeletonBox(height: 12)),
                  Gap(AppSpacing.x16),
                  Expanded(flex: 12, child: SkeletonBox(height: 12)),
                ],
              ),
            ),
        ],
      ),
    );
  }
}
