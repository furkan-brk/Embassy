// Editorial primitives of the redesign-2026-10 spec: hairline-ruled, boxless
// building blocks (rule, key/value list, note, status dot, mono).
// Spec: docs/urun/tasarim/redesign-2026-10/SPEC.md.

import 'package:agent_tale_core/tokens/ui.dart';
import 'package:agent_tale_core/widgets/line_icon.dart';
import 'package:flutter/material.dart';

/// 1px hairline divider with optional vertical [margin].
class HairlineRule extends StatelessWidget {
  final double margin;
  const HairlineRule({super.key, this.margin = 0});

  @override
  Widget build(BuildContext context) => Padding(
        padding: EdgeInsets.symmetric(vertical: margin),
        child: Container(height: 1, color: context.colors.hairline),
      );
}

/// Inline JetBrains Mono text (ids, addresses, counts).
class MonoText extends StatelessWidget {
  final String text;
  final Color? color;
  final TextAlign? textAlign;
  const MonoText(this.text, {super.key, this.color, this.textAlign});

  @override
  Widget build(BuildContext context) => Text(
        text,
        textAlign: textAlign,
        style: context.type.mono.copyWith(color: color),
      );
}

/// Label/value rows separated by hairlines. Each row is a `(key, value)` pair;
/// the value is a [Widget] so callers can drop in a [MonoText] or a status.
class KeyValueList extends StatelessWidget {
  final List<(String, Widget)> rows;
  final double keyWidth;
  final bool adaptive;

  /// Centres each label on its value, for one-line rows with a button.
  final bool centered;
  const KeyValueList({
    super.key,
    this.adaptive = false,
    this.centered = false,
    required this.rows,
    this.keyWidth = 170,
  });

  @override
  Widget build(BuildContext context) {
    final c = context.colors;
    return LayoutBuilder(
      builder: (context, box) {
        // Keep two columns when the value can still use twice the label width.
        final available =
            box.maxWidth / MediaQuery.textScalerOf(context).scale(1);
        final stack = adaptive &&
            AppBreakpoints.isMobile(available) &&
            available < keyWidth * 3 + AppSpacing.x16;
        Widget value(Widget v) => DefaultTextStyle.merge(
              style: context.text.titleSmall!
                  .copyWith(color: c.textH, fontWeight: FontWeight.w400),
              child: v,
            );
        return Column(
          children: [
            for (final (k, v) in rows)
              Container(
                padding: const EdgeInsets.symmetric(vertical: AppSpacing.x8),
                decoration: BoxDecoration(
                  border: Border(bottom: BorderSide(color: c.hairline)),
                ),
                child: stack
                    ? Column(
                        crossAxisAlignment: CrossAxisAlignment.stretch,
                        children: [
                          Text(k, style: context.type.small),
                          const Gap(AppSpacing.x4),
                          value(v),
                        ],
                      )
                    : Row(
                        crossAxisAlignment: centered
                            ? CrossAxisAlignment.center
                            : CrossAxisAlignment.start,
                        children: [
                          SizedBox(
                            width: keyWidth,
                            child: Text(k, style: context.type.small),
                          ),
                          const Gap(AppSpacing.x16),
                          Expanded(child: value(v)),
                        ],
                      ),
              ),
          ],
        );
      },
    );
  }
}

enum NoteTone { neutral, info, ok, warn, error }

/// Callout as a tone-coloured glyph beside the text — no rule, no box. A
/// neutral note has no glyph and reads as muted text. An empty list is not a
/// note: use `ModuleStateView.inline`.
class InlineNote extends StatelessWidget {
  final String text;
  final NoteTone tone;
  const InlineNote(this.text, {super.key, this.tone = NoteTone.neutral});

  static const double _glyphSize = 16;
  static const double _lineHeight = 1.6;

  /// Where the text starts beside a glyph; lines a follow-up up with it.
  static const double textIndent = _glyphSize + AppSpacing.x8;

  @override
  Widget build(BuildContext context) {
    final c = context.colors;
    final mark = switch (tone) {
      NoteTone.warn => (LineIconGlyph.alert, c.warning),
      NoteTone.error => (LineIconGlyph.alertCircle, c.error),
      NoteTone.ok => (LineIconGlyph.checkCircle, c.success),
      NoteTone.info => (LineIconGlyph.info, c.info),
      NoteTone.neutral => null,
    };
    final style = context.type.small.copyWith(
      color: mark == null ? c.textM : c.textB,
      height: _lineHeight,
    );
    final label = Text(text, style: style);
    return Semantics(
      liveRegion: tone == NoteTone.error,
      container: true,
      child: Padding(
        padding: const EdgeInsets.symmetric(vertical: AppSpacing.x12),
        child: mark == null
            ? label
            : Row(
                crossAxisAlignment: CrossAxisAlignment.start,
                children: [
                  // One text line tall, so the glyph centres on the first line
                  // at any text scale.
                  SizedBox(
                    height: MediaQuery.textScalerOf(context)
                            .scale(style.fontSize!) *
                        _lineHeight,
                    child: Center(
                      child: LineIcon(
                        mark.$1,
                        size: _glyphSize,
                        color: mark.$2,
                      ),
                    ),
                  ),
                  const Gap(AppSpacing.x8),
                  Expanded(child: label),
                ],
              ),
      ),
    );
  }
}

/// 7px dot, optionally followed by a label — the light sibling of StatusPill.
class StatusDot extends StatelessWidget {
  final Color color;
  final String? label;
  final double size;
  const StatusDot({super.key, required this.color, this.label, this.size = 7});

  @override
  Widget build(BuildContext context) {
    final dot = Container(
      width: size,
      height: size,
      decoration: BoxDecoration(color: color, shape: BoxShape.circle),
    );
    final l = label;
    if (l == null) return ExcludeSemantics(child: dot);
    return Row(
      mainAxisSize: MainAxisSize.min,
      children: [
        ExcludeSemantics(child: dot),
        const Gap(AppSpacing.x8),
        Text(
          l,
          style: context.type.small
              .copyWith(color: context.colors.textH, height: 1.2),
        ),
      ],
    );
  }
}
