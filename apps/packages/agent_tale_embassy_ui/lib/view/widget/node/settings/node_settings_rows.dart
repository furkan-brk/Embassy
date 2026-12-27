// Layout pieces of the node Settings screen: a section title, hairline rows
// with the name on the left and the control on the right, and a plain status
// line. Design: Claude Design canvas "Embassy düğüm ayarları", direction A.
import 'package:agent_tale_core/agent_tale_core.dart';
import 'package:flutter/material.dart';

/// Sentence-case section title. The shared section label upper-cases its text
/// without a locale, which turns "Dil" into "DIL" in Turkish.
class NodeSettingsTitle extends StatelessWidget {
  const NodeSettingsTitle(this.text, {super.key, this.trailing});
  final String text;
  final Widget? trailing;

  @override
  Widget build(BuildContext context) => Container(
        // Same height with or without an action, level with the menu's first line.
        constraints: const BoxConstraints(minHeight: AppSizing.minTapTarget),
        margin: const EdgeInsets.only(bottom: AppSpacing.x8),
        child: Row(
          children: [
            Expanded(
              child: Semantics(
                header: true,
                child: Text(text, style: context.type.h3),
              ),
            ),
            if (trailing != null) trailing!,
          ],
        ),
      );
}

/// Rows closed by a hairline on top; each row draws the one below it.
class NodeSettingGroup extends StatelessWidget {
  const NodeSettingGroup({super.key, required this.children});
  final List<Widget> children;

  @override
  Widget build(BuildContext context) => Column(
        crossAxisAlignment: CrossAxisAlignment.stretch,
        children: [const HairlineRule(), ...children],
      );
}

/// One setting. A field column has a fixed measure and moves below the name
/// when the row is narrow; an [inline] control (switch, text action) keeps its
/// own width and stays on the right.
class NodeSettingRow extends StatelessWidget {
  const NodeSettingRow({
    super.key,
    required this.label,
    required this.control,
    this.description,
    this.inline = false,
    this.stackBelow,
    this.alignTop = false,
  });

  final String label;
  final String? description;
  final Widget control;
  final bool inline;

  /// Row width under which the control moves below the name. Set it for a wide
  /// [inline] control, which would squeeze the name on a phone.
  final double? stackBelow;

  /// Line the name up with the first field of a taller control.
  final bool alignTop;

  static const controlWidth = 360.0;

  @override
  Widget build(BuildContext context) {
    final name = Column(
      crossAxisAlignment: CrossAxisAlignment.start,
      mainAxisSize: MainAxisSize.min,
      children: [
        Text(
          label,
          style: context.type.body.copyWith(
            color: context.colors.textH,
            fontWeight: FontWeight.w600,
          ),
        ),
        if (description case final description?)
          Text(description, style: context.type.small),
      ],
    );
    return Container(
      padding: const EdgeInsets.symmetric(vertical: AppSpacing.x16),
      decoration: BoxDecoration(
        border: Border(bottom: BorderSide(color: context.colors.hairline)),
      ),
      child: LayoutBuilder(
        builder: (context, box) {
          final width =
              box.maxWidth / MediaQuery.textScalerOf(context).scale(1);
          final stack = width <
              (stackBelow ??
                  (inline ? controlWidth * 0.75 : AppBreakpoints.mobile));
          if (stack) {
            return Column(
              crossAxisAlignment: inline
                  ? CrossAxisAlignment.start
                  : CrossAxisAlignment.stretch,
              children: [name, const Gap(AppSpacing.x8), control],
            );
          }
          return Row(
            crossAxisAlignment:
                alignTop ? CrossAxisAlignment.start : CrossAxisAlignment.center,
            children: [
              Expanded(
                child: Padding(
                  padding: EdgeInsets.only(top: alignTop ? AppSpacing.x12 : 0),
                  child: name,
                ),
              ),
              const Gap(AppSpacing.x32),
              if (inline)
                control
              else
                SizedBox(width: controlWidth, child: control),
            ],
          );
        },
      ),
    );
  }
}

/// Coloured sentence without a frame or rule, announced when it appears.
class NodeSettingNote extends StatelessWidget {
  const NodeSettingNote(this.text, {super.key, this.color});
  final String text;
  final Color? color;

  @override
  Widget build(BuildContext context) => Semantics(
        liveRegion: true,
        child: Text(
          text,
          style: context.type.body.copyWith(
            color: color ?? context.colors.textM,
            fontWeight: FontWeight.w600,
          ),
        ),
      );
}

/// "What is live right now" line above the rows.
class NodeSettingLead extends StatelessWidget {
  const NodeSettingLead({
    super.key,
    required this.label,
    required this.value,
    this.detail,
    this.status,
    this.statusColor,
  });

  final String label, value;
  final String? detail, status;
  final Color? statusColor;

  @override
  Widget build(BuildContext context) {
    final c = context.colors;
    return Padding(
      padding: const EdgeInsets.only(bottom: AppSpacing.x20),
      child: Wrap(
        spacing: AppSpacing.x16,
        runSpacing: AppSpacing.x4,
        crossAxisAlignment: WrapCrossAlignment.center,
        children: [
          Text(label, style: context.type.body.copyWith(color: c.textM)),
          SelectableText(
            value,
            style: context.type.mono.copyWith(color: c.textH),
          ),
          if (detail case final detail?) Text(detail, style: context.type.body),
          if (status case final status?)
            Text(
              status,
              style: context.type.body.copyWith(
                color: statusColor ?? c.textM,
                fontWeight: FontWeight.w600,
              ),
            ),
        ],
      ),
    );
  }
}

/// Text action inside a settings row. Unlike a Material text button it has no
/// minimum width, so a short label still sits on the edge of its column.
/// [semanticLabel] tells apart rows whose visible action is the same word.
class NodeSettingAction extends StatelessWidget {
  const NodeSettingAction({
    super.key,
    required this.label,
    required this.onPressed,
    this.color,
    this.semanticLabel,
    this.busy = false,
  });

  final String label;
  final VoidCallback? onPressed;
  final Color? color;
  final String? semanticLabel;

  /// Shows a spinner after the label and blocks the action.
  final bool busy;

  @override
  Widget build(BuildContext context) {
    final c = context.colors;
    final onTap = busy ? null : onPressed;
    return Semantics(
      button: true,
      enabled: onTap != null,
      label: semanticLabel ?? label,
      onTap: onTap,
      excludeSemantics: true,
      child: AppFocusRing(
        radius: AppRadius.sm,
        onTap: onTap,
        child: Container(
          color: AppColors.transparent,
          constraints: const BoxConstraints(minHeight: AppSizing.minTapTarget),
          child: Row(
            mainAxisSize: MainAxisSize.min,
            children: [
              Flexible(
                child: Text(
                  label,
                  style: context.type.body.copyWith(
                    color: onTap == null ? c.textM : color ?? c.primaryText,
                    fontWeight: FontWeight.w600,
                  ),
                ),
              ),
              if (busy) ...[
                const Gap(AppSpacing.x8),
                const AppSpinner(size: AppSpinnerSize.sm),
              ],
            ],
          ),
        ),
      ),
    );
  }
}
