// Shared module-page skeleton — lifted from the Guilds / Collection redesign
// (docs/urun/tasarim/redesign-2026-07) where it was copy-pasted privately. A module
// screen is: centred max-width column → gold-eyebrow header with one primary
// CTA → section panels. Use these instead of re-deriving padding / typography.

import 'dart:math' as math;

import 'package:agent_tale_core/tokens/ui.dart';
import 'package:agent_tale_core/utils/animations.dart';
import 'package:agent_tale_core/widgets/app_buttons.dart';
import 'package:agent_tale_core/widgets/editorial.dart';
import 'package:agent_tale_core/widgets/line_icon.dart';
import 'package:flutter/material.dart';
import 'package:scroll_animator/scroll_animator.dart';
import 'page_float.dart';

/// Page frame shared by every module screen.
///
/// Every page sits in the same [AppSizing.pageMaxWide] column, centred in the
/// viewport, and its content is laid out from that column's LEFT edge. A page
/// that wants a narrower measure ([maxWidth], e.g. Settings' 820px form) is
/// capped inside the column instead of being centred on its own — so the
/// eyebrow/title of every page starts at the exact same x, whatever its width.
///
/// [scrollable] true (default) scrolls the whole page; false lays [child] out
/// in the remaining height, so it may contain an `Expanded` body (Lore's
/// master-detail pane).
///
/// Scrolling: each page owns its own controller (smooth wheel scrolling,
/// like the shell's) instead of the shell-wide primary one, so a page always
/// opens at the top and never inherits another page's offset. The scroll view
/// spans the whole content area — the scrollbar sits at the window edge and
/// the wheel works over the gutters too. Pass [controller] when the screen
/// needs to drive the scroll itself (Discover's tab switch).
class ModulePage extends StatefulWidget {
  final Widget child;

  /// Lazy sections after [child], sharing its gutters and scroll position.
  /// Pass an empty list while loading to keep the header and filters mounted.
  final List<Widget>? slivers;
  final double maxWidth;

  /// Use all available space between the standard gutters for split views.
  final bool fullWidth;
  final bool scrollable;
  final ScrollController? controller;
  final bool showScrollbar;
  final double? topPadding;
  final double? bottomPadding;

  /// Pinned form actions sharing the scrollable content's left and right edges.
  final Widget? footer;

  const ModulePage({
    super.key,
    required this.child,
    this.slivers,
    this.maxWidth = AppSizing.pageMax,
    this.fullWidth = false,
    this.scrollable = true,
    this.controller,
    this.showScrollbar = false,
    this.topPadding,
    this.bottomPadding,
    this.footer,
  }) : assert(scrollable || (slivers == null && footer == null));

  /// Scrolls the most recently mounted (i.e. the visible) module page back to
  /// the top. The shell calls it when the user re-taps the nav item of the
  /// page they are already on. Returns false when no page is attached.
  static bool scrollToTop() {
    for (final state in _mounted.reversed) {
      final ctrl = state._effective;
      if (!ctrl.hasClients) continue;
      if (ctrl.offset > 0) {
        ctrl.animateTo(
          0,
          duration: AppAnimations.pageEnter,
          curve: AppAnimations.enterCurve,
        );
      }
      return true;
    }
    return false;
  }

  static final List<_ModulePageState> _mounted = [];

  @override
  State<ModulePage> createState() => _ModulePageState();
}

class _ModulePageState extends State<ModulePage> {
  ScrollController? _own;

  ScrollController get _effective =>
      widget.controller ??
      (_own ??= AnimatedScrollController(
        animationFactory: const ChromiumEaseInOut(),
      ));

  @override
  void initState() {
    super.initState();
    ModulePage._mounted.add(this);
  }

  @override
  void dispose() {
    ModulePage._mounted.remove(this);
    _own?.dispose();
    super.dispose();
  }

  @override
  Widget build(BuildContext context) {
    final c = context.colors;
    return Scaffold(
      backgroundColor: c.bg,
      // Width via LayoutBuilder — a raw `MediaQuery.size` read trips the
      // `raw-mediaquery-size` convention gate.
      body: LayoutBuilder(
        builder: (_, constraints) {
          final width = constraints.maxWidth;
          final isMobile = AppBreakpoints.isMobile(width);
          final hPad = AppSpacing.screenH(width);
          final bottomInset =
              isMobile ? AppSizing.mobileNavBarInset : AppSpacing.x24;
          // Same frame for every page: the pageMaxWide column, centred, minus
          // the gutters. The page's own [maxWidth] only trims the right side.
          final frame =
              widget.fullWidth ? width : math.min(width, AppSizing.pageMaxWide);
          final left = (width - frame) / 2 + hPad;
          final limit = widget.fullWidth ? width : widget.maxWidth;
          final contentWidth = math.max(0.0, math.min(frame - hPad * 2, limit));

          final top =
              widget.topPadding ?? (isMobile ? AppSpacing.x20 : AppSpacing.x40);
          final ownBottom = widget.bottomPadding ??
              bottomInset + (widget.scrollable ? AppSpacing.x24 : 0);
          final bottom = PageFloat.maybeOf(context) == null
              ? ownBottom
              : math.max(ownBottom, PageFloat.extent);
          final slivers = widget.slivers;
          final controller = widget.showScrollbar ? _effective : null;
          final Widget scrollView;
          if (slivers != null) {
            final gutters = EdgeInsets.only(
              left: left,
              right: math.max(0.0, width - left - contentWidth),
            );
            // Keep each section on the viewport so ensureVisible can account
            // for all preceding rows when focusing a control after a long list.
            scrollView = CustomScrollView(
              controller: controller,
              slivers: [
                SliverPadding(
                  padding: gutters.copyWith(top: top),
                  sliver: SliverToBoxAdapter(child: widget.child),
                ),
                for (final section in slivers)
                  SliverPadding(padding: gutters, sliver: section),
                SliverToBoxAdapter(child: SizedBox(height: bottom)),
              ],
            );
          } else {
            final column = Padding(
              padding: EdgeInsets.fromLTRB(left, top, 0, bottom),
              child: Align(
                alignment: Alignment.topLeft,
                child: SizedBox(
                  width: contentWidth,
                  height: widget.scrollable ? null : double.infinity,
                  child: widget.child,
                ),
              ),
            );
            if (!widget.scrollable) return column;
            scrollView = SingleChildScrollView(
              controller: controller,
              child: column,
            );
          }
          // Descendant scrollables must not attach to the shell's primary
          // controller either: the page's scroll view inherits THIS controller
          // as primary and (as a primary-inheriting ScrollView) hides it from
          // everything beneath, exactly as before.
          final body = PrimaryScrollController(
            controller: _effective,
            automaticallyInheritForPlatforms: TargetPlatform.values.toSet(),
            child: widget.showScrollbar
                ? Scrollbar(controller: _effective, child: scrollView)
                : scrollView,
          );
          final footer = widget.footer;
          if (footer == null) return body;
          return Column(
            crossAxisAlignment: CrossAxisAlignment.start,
            children: [
              Expanded(child: body),
              PageFloatFooter(
                child: Padding(
                  padding: EdgeInsets.only(left: left),
                  child: SizedBox(
                    width: contentWidth,
                    child: ConstrainedBox(
                      constraints:
                          BoxConstraints(maxHeight: constraints.maxHeight * .4),
                      child: SingleChildScrollView(
                        primary: false,
                        child: SafeArea(top: false, child: footer),
                      ),
                    ),
                  ),
                ),
              ),
            ],
          );
        },
      ),
    );
  }
}

/// Gold eyebrow + title + subtitle, with an optional primary CTA. The CTA sits
/// right-aligned on wide layouts and drops below the text on mobile.
class ModulePageHeader extends StatelessWidget {
  final String eyebrow;
  final String title;
  final String? subtitle;
  final TextStyle? titleStyle;
  final TextStyle? subtitleStyle;
  final double subtitleMaxWidth;

  /// Label / icon / handler of the page's single primary action.
  final String? ctaLabel;
  final VoidCallback? onCta;
  final LineIconGlyph ctaIcon;

  /// Gives the CTA the full width once the header stacks (phones). Only for a
  /// header without [actions].
  final bool expandStackedCta;

  /// Extra trailing actions (secondary buttons, toggles). Rendered before the
  /// CTA, on the same row on wide layouts and below the text on mobile.
  final List<Widget> actions;

  /// Optional "← Back" link above the title (detail pages). When set, it
  /// takes the eyebrow's place and [eyebrow] is not shown.
  final String? backLabel;
  final VoidCallback? onBack;

  /// Optional quiet tag on the title's baseline, e.g. [PhaseTag].
  final Widget? tag;

  const ModulePageHeader({
    super.key,
    required this.eyebrow,
    required this.title,
    this.subtitle,
    this.titleStyle,
    this.subtitleStyle,
    this.subtitleMaxWidth = AppSizing.ledeMax,
    this.ctaLabel,
    this.onCta,
    this.ctaIcon = LineIconGlyph.plus,
    this.expandStackedCta = false,
    this.actions = const [],
    this.backLabel,
    this.onBack,
    this.tag,
  });

  @override
  Widget build(BuildContext context) {
    final c = context.colors;
    final back = backLabel;
    final titleText = Text(title, style: titleStyle ?? context.type.h1);
    final tagged = tag;
    final text = Semantics(
      header: true,
      container: true,
      child: Column(
        crossAxisAlignment: CrossAxisAlignment.start,
        children: [
          // A back link already names where the page sits ("← Guilds"), so
          // the eyebrow is dropped there: "← Guilds" over "GUILD" read as the
          // same label twice.
          if (back != null) ...[
            TextLinkButton(
              onPressed: onBack,
              icon: LineIconGlyph.arrowL,
              label: back,
            ),
            const Gap(AppSpacing.x12),
          ] else if (eyebrow.isNotEmpty) ...[
            Text(eyebrow, style: context.type.eyebrow),
            const Gap(AppSpacing.x8),
          ],
          if (tagged == null)
            titleText
          else
            Row(
              crossAxisAlignment: CrossAxisAlignment.baseline,
              textBaseline: TextBaseline.alphabetic,
              children: [
                Flexible(child: titleText),
                const Gap(AppSpacing.x10),
                tagged,
              ],
            ),
          if (subtitle != null) ...[
            const Gap(AppSpacing.x8),
            ConstrainedBox(
              constraints: BoxConstraints(maxWidth: subtitleMaxWidth),
              child: Text(
                subtitle!,
                style:
                    subtitleStyle ?? context.type.lede.copyWith(color: c.textB),
              ),
            ),
          ],
        ],
      ),
    );

    final label = ctaLabel;
    if (label == null && actions.isEmpty) return text;
    final cta = Wrap(
      spacing: AppSpacing.x8,
      runSpacing: AppSpacing.x8,
      crossAxisAlignment: WrapCrossAlignment.center,
      children: [
        ...actions,
        if (label != null)
          PrimaryButton(onPressed: onCta, icon: ctaIcon, label: label),
      ],
    );

    // The header's own width, not the viewport: inside a padded panel it is a
    // little narrower than the page, which is the right thing to stack on.
    return LayoutBuilder(
      builder: (_, constraints) {
        final stack = AppBreakpoints.isMobile(constraints.maxWidth) ||
            (actions.length > 1 &&
                AppBreakpoints.isNarrow(constraints.maxWidth));
        final fullCta = expandStackedCta && label != null && actions.isEmpty;
        return stack
            ? Column(
                crossAxisAlignment: CrossAxisAlignment.start,
                children: [
                  text,
                  const Gap(AppSpacing.x16),
                  if (fullCta)
                    PrimaryButton(
                      onPressed: onCta,
                      icon: ctaIcon,
                      label: label,
                      expand: true,
                    )
                  else
                    cta,
                ],
              )
            : Row(
                crossAxisAlignment: CrossAxisAlignment.end,
                children: [
                  Expanded(child: text),
                  const Gap(AppSpacing.x20),
                  cta,
                ],
              );
      },
    );
  }
}

/// Default module-page block: an uppercase [label] over a hairline rule, then
/// the content — no box. Optional [trailing] (count, link, button) sits at the
/// right end of the label row. Spec: docs/urun/tasarim/redesign-2026-10/SPEC.md.
class ModuleSection extends StatelessWidget {
  final String label;
  final Widget? trailing;
  final Widget child;
  final double topGap;

  /// Space under the heading's rule; 0 for rows with their own padding.
  final double contentGap;

  const ModuleSection({
    super.key,
    required this.label,
    required this.child,
    this.trailing,
    this.topGap = AppSpacing.x28,
    this.contentGap = AppSpacing.x16,
  });

  @override
  Widget build(BuildContext context) {
    return Padding(
      padding: EdgeInsets.only(top: topGap),
      child: Column(
        crossAxisAlignment: CrossAxisAlignment.start,
        children: [
          ModuleSectionHeader(label: label, trailing: trailing),
          Gap(contentGap),
          child,
        ],
      ),
    );
  }
}

/// A section heading that can also precede independently laid out content.
class ModuleSectionHeader extends StatelessWidget {
  const ModuleSectionHeader({
    super.key,
    required this.label,
    this.trailing,
    this.labelColor,
    this.ruleGap = AppSpacing.x8,
  });

  final String label;
  final Widget? trailing;
  final Color? labelColor;
  final double ruleGap;

  @override
  Widget build(BuildContext context) => Column(
        crossAxisAlignment: CrossAxisAlignment.stretch,
        children: [
          Row(
            children: [
              Expanded(
                child: Semantics(
                  header: true,
                  child: Text(
                    context.upper(label),
                    style: context.type.label.copyWith(color: labelColor),
                  ),
                ),
              ),
              if (trailing != null) ...[const Gap(AppSpacing.x12), trailing!],
            ],
          ),
          Gap(ruleGap),
          const HairlineRule(),
        ],
      );
}

/// Section *surface* — `surface` fill + hairline frame + large radius. Only for
/// content that genuinely is a surface (modal body, canvas side panel, a card
/// the user acts on). Ordinary page blocks use [ModuleSection] — the redesign
/// rejects boxed-panel dashboards.
class SectionPanel extends StatelessWidget {
  final Widget child;
  final EdgeInsetsGeometry padding;

  const SectionPanel({
    super.key,
    required this.child,
    this.padding = const EdgeInsets.all(AppSpacing.x20),
  });

  @override
  Widget build(BuildContext context) {
    final c = context.colors;
    return Container(
      padding: padding,
      decoration: BoxDecoration(
        color: c.surface,
        borderRadius: BorderRadius.circular(AppRadius.lg),
        border: Border.all(color: c.hairline),
      ),
      child: child,
    );
  }
}
