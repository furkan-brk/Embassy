// Shared chip — a single selectable/static pill used for filters, tags and
// status badges. Consolidates the ad-hoc `BoxDecoration` chips scattered across
// the store/library/mission screens.

import 'package:agent_tale_core/tokens/ui.dart';
import 'package:agent_tale_core/utils/animations.dart';
import 'package:agent_tale_core/widgets/app_focus_ring.dart';
import 'package:agent_tale_core/widgets/line_icon.dart';
import 'package:flutter/material.dart';

class AppChip extends StatefulWidget {
  final String label;
  final bool selected;
  final VoidCallback? onTap;

  /// Accent used when [selected]. Defaults to the theme primary (its text
  /// variant, so the selected label keeps 4.5:1).
  final Color? accentColor;
  final LineIconGlyph? icon;

  /// Custom leading mark (an agent's accent dot) in place of [icon].
  final Widget? leading;

  /// Monospace label (option values, slugs).
  final bool mono;

  /// Accessible name when it should say more than [label].
  final String? semanticLabel;

  /// Card-scale variant: tighter padding, smaller radius and label. Used by the
  /// tag pills on [AgentCard], where a full-size filter chip would eat the
  /// card. Same widget on purpose — the Semantics contract above (and the test
  /// pinning it) applies to every chip in the app, dense or not.
  final bool dense;

  const AppChip({
    super.key,
    required this.label,
    this.selected = false,
    this.onTap,
    this.accentColor,
    this.icon,
    this.leading,
    this.mono = false,
    this.semanticLabel,
    this.dense = false,
  });

  @override
  State<AppChip> createState() => _AppChipState();
}

class _AppChipState extends State<AppChip> {
  bool _hovered = false;

  @override
  Widget build(BuildContext context) {
    final c = context.colors;
    final accent = widget.accentColor ?? c.primaryText;
    final fg = widget.selected ? accent : c.textB;

    final interactive = widget.onTap != null;
    return Semantics(
      label: widget.semanticLabel ?? widget.label,
      button: interactive,
      selected: interactive ? widget.selected : null,
      container: true,
      excludeSemantics: true,
      child: MouseRegion(
        cursor:
            widget.onTap != null ? SystemMouseCursors.click : MouseCursor.defer,
        onEnter: (_) => setState(() => _hovered = true),
        onExit: (_) => setState(() => _hovered = false),
        child: AppFocusRing(
          onTap: widget.onTap,
          radius: widget.dense ? AppRadius.xs : AppRadius.xl,
          child: AnimatedContainer(
            duration: AppAnimations.chipPulse,
            padding: widget.dense
                ? const EdgeInsets.symmetric(
                    horizontal: AppSpacing.x7,
                    vertical: AppSpacing.x3,
                  )
                : const EdgeInsets.symmetric(
                    horizontal: AppSpacing.x12,
                    vertical: AppSpacing.x6,
                  ),
            decoration: BoxDecoration(
              color: widget.selected
                  ? accent.withValues(alpha: 0.15)
                  : _hovered
                      ? c.card2.withValues(alpha: 0.8)
                      : c.card,
              borderRadius: BorderRadius.circular(widget.dense ? 6 : 16),
              border: Border.all(
                color: widget.selected
                    ? accent
                    : _hovered
                        ? c.border2
                        : c.border,
              ),
            ),
            child: Row(
              mainAxisSize: MainAxisSize.min,
              children: [
                if (widget.leading != null) ...[
                  widget.leading!,
                  const SizedBox(width: AppSpacing.x6),
                ] else if (widget.icon != null) ...[
                  LineIcon(widget.icon!, size: 13, color: fg),
                  const SizedBox(width: AppSpacing.x5),
                ],
                Flexible(
                  child: Text(
                    widget.label,
                    maxLines: 1,
                    overflow: TextOverflow.ellipsis,
                    style: (widget.mono
                            ? context.monoWith(size: widget.dense ? 10.5 : 11.5)
                            : widget.dense
                                ? context.text.labelSmall!
                                : context.text.labelMedium!)
                        .copyWith(
                      color: fg,
                      fontWeight:
                          widget.selected ? FontWeight.w600 : FontWeight.normal,
                    ),
                  ),
                ),
              ],
            ),
          ),
        ),
      ),
    );
  }
}

/// Static tinted label: counts, kinds, states and ownership marks ("Mine",
/// rarity, "2 skipped"). The tint is the meaning; [color] defaults to a
/// neutral `textM`. Not interactive — for a filter use [AppChip], for a live
/// state with a dot use `StatusPill`.
class AppBadge extends StatelessWidget {
  final String label;
  final Color? color;
  final LineIconGlyph? icon;

  /// Monospace label (ids, codes, versions).
  final bool mono;

  /// Hover explanation; also replaces the accessible name when given.
  final String? tooltip;

  /// Leading status dot in the badge colour (rarity).
  final bool dot;

  /// Card-art scale: micro text, tighter padding, a stronger tint so it
  /// reads over a sigil plate.
  final bool onPlate;

  /// Filled count pill (the bell's unread count): solid [color] fill, a
  /// surface-coloured ring so it reads over whatever it overlaps, and
  /// `onPrimary` text — meant for a `primary` fill.
  final bool solid;

  const AppBadge({
    super.key,
    required this.label,
    this.color,
    this.icon,
    this.mono = false,
    this.tooltip,
    this.dot = false,
    this.onPlate = false,
    this.solid = false,
  });

  @override
  Widget build(BuildContext context) {
    final tone = color ?? context.colors.textM;
    if (solid) return _solid(context, tone);
    final style = onPlate
        ? context.type.micro.copyWith(color: tone)
        : mono
            ? context.monoWith(color: tone, size: 10.5, weight: FontWeight.w600)
            : context.text.labelSmall!
                .copyWith(color: tone, fontWeight: FontWeight.w700);
    final badge = Semantics(
      label: tooltip ?? label,
      container: true,
      excludeSemantics: true,
      child: Container(
        padding: EdgeInsets.symmetric(
          horizontal: onPlate ? AppSpacing.x6 : AppSpacing.x7,
          vertical: AppSpacing.x3,
        ),
        decoration: BoxDecoration(
          color: tone.withValues(alpha: onPlate ? 0.2 : 0.12),
          borderRadius: BorderRadius.circular(AppRadius.xs),
          border:
              Border.all(color: tone.withValues(alpha: onPlate ? 0.55 : 0.32)),
        ),
        child: Row(
          mainAxisSize: MainAxisSize.min,
          children: [
            if (dot) ...[
              Container(
                width: 6,
                height: 6,
                decoration: BoxDecoration(color: tone, shape: BoxShape.circle),
              ),
              const SizedBox(width: AppSpacing.x5),
            ],
            if (icon != null) ...[
              LineIcon(icon!, size: 11, color: tone),
              const SizedBox(width: AppSpacing.x4),
            ],
            Flexible(
              child: Text(
                label,
                maxLines: 1,
                overflow: TextOverflow.ellipsis,
                style: style,
              ),
            ),
          ],
        ),
      ),
    );
    return tooltip == null
        ? badge
        : Tooltip(
            message: tooltip!,
            waitDuration: AppAnimations.tooltipWait,
            excludeFromSemantics: true,
            child: badge,
          );
  }

  Widget _solid(BuildContext context, Color tone) {
    final c = context.colors;
    return Semantics(
      label: tooltip ?? label,
      container: true,
      excludeSemantics: true,
      child: Container(
        constraints: const BoxConstraints(minWidth: AppSpacing.x20),
        padding: const EdgeInsets.symmetric(
          horizontal: AppSpacing.x5,
          vertical: AppSpacing.x2,
        ),
        decoration: BoxDecoration(
          color: tone,
          borderRadius: BorderRadius.circular(AppRadius.pill),
          border: Border.all(color: c.surface, width: 2),
        ),
        child: Text(
          label,
          maxLines: 1,
          textAlign: TextAlign.center,
          textScaler: TextScaler.noScaling,
          style: context.text.labelSmall!.copyWith(
            color: c.onPrimary,
            fontWeight: FontWeight.w700,
            height: 1.2,
          ),
        ),
      ),
    );
  }
}

/// A bound resource on an agent (an MCP toolset, a Lore base): a short
/// accent kicker ("MCP", "RW") before the resource's mono name, on an
/// accent-tinted card. Tappable when [onTap] is set.
class KickerChip extends StatefulWidget {
  final String kicker;
  final String label;
  final Color accent;
  final VoidCallback? onTap;
  final String? tooltip;

  const KickerChip({
    super.key,
    required this.kicker,
    required this.label,
    required this.accent,
    this.onTap,
    this.tooltip,
  });

  @override
  State<KickerChip> createState() => _KickerChipState();
}

class _KickerChipState extends State<KickerChip> {
  bool _hovered = false;

  @override
  Widget build(BuildContext context) {
    final c = context.colors;
    final accent = widget.accent;
    final onTap = widget.onTap;
    final lit = onTap != null && _hovered;
    Widget chip = AnimatedContainer(
      duration: AppAnimations.hoverDuration,
      padding: const EdgeInsets.symmetric(
        horizontal: AppSpacing.x11,
        vertical: AppSpacing.x6,
      ),
      decoration: BoxDecoration(
        color: Color.alphaBlend(
          accent.withValues(alpha: lit ? 0.14 : 0.08),
          c.card,
        ),
        borderRadius: BorderRadius.circular(AppRadius.sm),
        border: Border.all(color: accent.withValues(alpha: lit ? 0.7 : 0.45)),
      ),
      child: Row(
        mainAxisSize: MainAxisSize.min,
        children: [
          Text(
            widget.kicker,
            style: context.monoWith(
              size: 9.5,
              weight: FontWeight.w800,
              color: accent,
            ),
          ),
          const SizedBox(width: AppSpacing.x6),
          Flexible(
            child: Text(
              widget.label,
              maxLines: 1,
              overflow: TextOverflow.ellipsis,
              style: context.monoWith(size: 12, color: c.textB),
            ),
          ),
        ],
      ),
    );
    if (onTap != null) {
      chip = MouseRegion(
        cursor: SystemMouseCursors.click,
        onEnter: (_) => setState(() => _hovered = true),
        onExit: (_) => setState(() => _hovered = false),
        child: AppFocusRing(onTap: onTap, child: chip),
      );
    }
    chip = Semantics(
      label: '${widget.kicker} ${widget.label}',
      button: onTap != null,
      onTap: onTap,
      container: true,
      excludeSemantics: true,
      child: chip,
    );
    final tip = widget.tooltip;
    return tip == null
        ? chip
        : Tooltip(
            message: tip,
            waitDuration: AppAnimations.tooltipWait,
            excludeFromSemantics: true,
            child: chip,
          );
  }
}
