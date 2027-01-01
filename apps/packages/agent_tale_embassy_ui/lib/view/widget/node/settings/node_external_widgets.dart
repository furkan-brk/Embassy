// Parts of the External MCP pages: page head, numbered steps, commands to
// copy, connection rows and permission rows.
import 'dart:async';

import 'package:agent_tale_core/agent_tale_core.dart';
import 'package:agent_tale_core/widgets/app_pressable.dart';
import 'package:flutter/material.dart';
import 'package:flutter/services.dart';

import '../../../../tokens/node_page_type.dart';

/// Back link, title and one line of text over the page's own content.
class NodeExternalHead extends StatelessWidget {
  const NodeExternalHead({
    super.key,
    required this.back,
    required this.onBack,
    required this.title,
    required this.intro,
  });
  final String back, title, intro;
  final VoidCallback onBack;

  @override
  Widget build(BuildContext context) => Column(
        crossAxisAlignment: CrossAxisAlignment.start,
        children: [
          AppPressable(
            onTap: onBack,
            button: false,
            builder: (context, hovered) => Row(
              mainAxisSize: MainAxisSize.min,
              children: [
                LineIcon(
                  LineIconGlyph.arrowL,
                  size: 16,
                  color: context.colors.textM,
                ),
                const Gap(AppSpacing.x4),
                Text(
                  back,
                  style: context.pageType.back.copyWith(
                    color: hovered ? context.colors.textH : null,
                  ),
                ),
              ],
            ),
          ),
          const Gap(AppSpacing.x8),
          Semantics(
            header: true,
            child: Text(title, style: context.pageType.title),
          ),
          if (intro.isNotEmpty) ...[
            const Gap(AppSpacing.x8),
            ConstrainedBox(
              constraints: const BoxConstraints(maxWidth: AppSizing.ledeMax),
              child: Text(intro, style: context.pageType.body),
            ),
          ],
        ],
      );
}

/// Two columns on a wide page; one below the other when narrow.
/// [fixed] is the width of the fixed column: [side], placed right or left.
class NodeExternalColumns extends StatelessWidget {
  const NodeExternalColumns({
    super.key,
    required this.main,
    required this.side,
    required this.fixed,
    this.sideFirst = false,
  });
  final Widget Function(bool phone) main;
  final Widget side;
  final double fixed;
  final bool sideFirst;

  @override
  Widget build(BuildContext context) => LayoutBuilder(
        builder: (context, box) {
          if (AppBreakpoints.isMedium(box.maxWidth)) {
            return Column(
              crossAxisAlignment: CrossAxisAlignment.stretch,
              children: [
                side,
                const Gap(AppSpacing.x28),
                main(AppBreakpoints.isMobile(box.maxWidth)),
              ],
            );
          }
          final aside = SizedBox(width: fixed, child: side);
          final body = Expanded(child: main(false));
          const gap = SizedBox(width: AppSpacing.x32 * 2);
          return Row(
            crossAxisAlignment: CrossAxisAlignment.start,
            children: sideFirst ? [aside, gap, body] : [body, gap, aside],
          );
        },
      );
}

class NodeExternalLabel extends StatelessWidget {
  const NodeExternalLabel(this.text, {super.key, this.line = true});
  final String text;
  final bool line;

  @override
  Widget build(BuildContext context) => Semantics(
        header: true,
        child: Container(
          width: double.infinity,
          padding: EdgeInsets.only(bottom: line ? AppSpacing.x12 : 0),
          decoration: line
              ? BoxDecoration(
                  border: Border(
                    bottom: BorderSide(color: context.colors.hairline),
                  ),
                )
              : null,
          child: Text(text, style: context.pageType.section),
        ),
      );
}

/// A sentence whose first part is bold.
class NodeLeadText extends StatelessWidget {
  const NodeLeadText(this.lead, {super.key, this.rest = ''});
  final String lead, rest;

  @override
  Widget build(BuildContext context) => Text.rich(
        TextSpan(
          children: [
            TextSpan(text: lead, style: context.pageType.strong),
            if (rest.isNotEmpty) TextSpan(text: ' $rest'),
          ],
        ),
        style: context.pageType.body,
      );
}

class NodeSteps extends StatelessWidget {
  const NodeSteps(this.steps, {super.key});
  final List<List<Widget>> steps;

  @override
  Widget build(BuildContext context) => Column(
        crossAxisAlignment: CrossAxisAlignment.stretch,
        children: [
          for (final (i, step) in steps.indexed) ...[
            if (i > 0) const Gap(AppSpacing.x20),
            Row(
              crossAxisAlignment: CrossAxisAlignment.start,
              children: [
                SizedBox(
                  width: AppSpacing.x24,
                  child: Text((i + 1).toString(), style: context.pageType.step),
                ),
                const Gap(AppSpacing.x8),
                Expanded(
                  child: Column(
                    crossAxisAlignment: CrossAxisAlignment.start,
                    children: [
                      for (final (j, part) in step.indexed) ...[
                        if (j > 0) const Gap(AppSpacing.x10),
                        part,
                      ],
                    ],
                  ),
                ),
              ],
            ),
          ],
        ],
      );
}

/// Text to paste elsewhere, on the shell colour with a copy button.
class NodeCopyBlock extends StatefulWidget {
  const NodeCopyBlock(this.text, {super.key});
  final String text;

  @override
  State<NodeCopyBlock> createState() => _NodeCopyBlockState();
}

class _NodeCopyBlockState extends State<NodeCopyBlock> {
  Timer? _reset;
  bool _copied = false;

  @override
  void didUpdateWidget(NodeCopyBlock old) {
    super.didUpdateWidget(old);
    if (old.text != widget.text) _copied = false;
  }

  @override
  void dispose() {
    _reset?.cancel();
    super.dispose();
  }

  Future<void> _copy() async {
    try {
      await Clipboard.setData(ClipboardData(text: widget.text));
    } catch (_) {
      if (mounted) AppSnackBar.error(context, context.l10n.embassyCopyError);
      return;
    }
    if (!mounted) return;
    setState(() => _copied = true);
    _reset?.cancel();
    _reset = Timer(const Duration(seconds: 2), () {
      if (mounted) setState(() => _copied = false);
    });
  }

  @override
  Widget build(BuildContext context) {
    final c = context.colors;
    final label =
        _copied ? context.l10n.embassyCopied : context.l10n.embassyExternalCopy;
    return Container(
      width: double.infinity,
      decoration: BoxDecoration(
        color: c.shellBg,
        borderRadius: BorderRadius.circular(AppRadius.md),
      ),
      child: Stack(
        children: [
          Padding(
            padding: const EdgeInsets.fromLTRB(
              AppSpacing.x16,
              AppSpacing.x13,
              AppSpacing.x28 * 2,
              AppSpacing.x13,
            ),
            child: SelectableText(widget.text, style: context.pageType.code),
          ),
          Positioned(
            right: AppSpacing.x2,
            top: AppSpacing.x1,
            child: Tooltip(
              message: label,
              excludeFromSemantics: true,
              child: Semantics(
                liveRegion: _copied,
                child: AppPressable(
                  onTap: _copy,
                  semanticLabel: label,
                  ringColor: c.shellAccent,
                  builder: (context, hovered) => SizedBox.square(
                    dimension: AppSizing.minTapTarget,
                    child: Center(
                      child: LineIcon(
                        LineIconGlyph.copy,
                        size: 16,
                        color: _copied
                            ? c.shellScoped.success
                            : hovered
                                ? c.onShell
                                : c.onShellMuted,
                      ),
                    ),
                  ),
                ),
              ),
            ),
          ),
        ],
      ),
    );
  }
}

/// One connected app with its permissions and remaining time.
class NodeConnectionRow extends StatelessWidget {
  const NodeConnectionRow({
    super.key,
    required this.name,
    required this.permissions,
    required this.status,
    required this.expired,
    required this.onManage,
    required this.onRevoke,
  });
  final String name, permissions, status;
  final bool expired;
  final VoidCallback? onManage, onRevoke;

  @override
  Widget build(BuildContext context) {
    final l = context.l10n;
    final c = context.colors;
    final type = context.pageType;
    return Container(
      padding: const EdgeInsets.symmetric(vertical: AppSpacing.x16),
      decoration: BoxDecoration(
        border: Border(bottom: BorderSide(color: c.hairline)),
      ),
      child: Row(
        crossAxisAlignment: CrossAxisAlignment.start,
        children: [
          Expanded(
            child: Column(
              crossAxisAlignment: CrossAxisAlignment.start,
              children: [
                Text(name, style: type.name),
                Text(permissions, style: type.body),
                Text(
                  status,
                  style: type.meta.copyWith(color: expired ? c.warning : null),
                ),
              ],
            ),
          ),
          const Gap(AppSpacing.x8),
          PopupMenuButton<VoidCallback>(
            tooltip: l.embassyExternalOptions(name),
            enabled: onManage != null,
            position: PopupMenuPosition.under,
            constraints: const BoxConstraints.tightFor(width: 200),
            menuPadding: const EdgeInsets.all(AppSpacing.x4),
            borderRadius: BorderRadius.circular(AppRadius.md),
            onSelected: (run) => run(),
            itemBuilder: (_) => [
              PopupMenuItem(
                value: onManage,
                height: AppSizing.minTapTarget,
                child: Text(l.embassyExternalManage, style: type.menu),
              ),
              PopupMenuItem(
                value: onRevoke,
                height: AppSizing.minTapTarget,
                child: Text(
                  l.embassyExternalRevoke,
                  style: type.menu.copyWith(color: c.error),
                ),
              ),
            ],
            child: SizedBox.square(
              dimension: AppSizing.minTapTarget,
              child: Center(
                child: LineIcon(LineIconGlyph.more, color: c.textH),
              ),
            ),
          ),
        ],
      ),
    );
  }
}

/// A permission to tick, with what it allows.
class NodePermissionRow extends StatelessWidget {
  const NodePermissionRow({
    super.key,
    required this.title,
    required this.body,
    required this.value,
    required this.onChanged,
    this.tag = '',
    this.id = '',
  });
  final String title, body, tag, id;
  final bool value;
  final ValueChanged<bool>? onChanged;

  @override
  Widget build(BuildContext context) {
    final type = context.pageType;
    final change = onChanged;
    return MergeSemantics(
      child: InkWell(
        onTap: change == null ? null : () => change(!value),
        excludeFromSemantics: true,
        canRequestFocus: false,
        child: Container(
          padding: const EdgeInsets.symmetric(vertical: AppSpacing.x14),
          decoration: BoxDecoration(
            border: Border(bottom: BorderSide(color: context.colors.hairline)),
          ),
          child: Row(
            crossAxisAlignment: CrossAxisAlignment.start,
            children: [
              SizedBox(
                width: AppSpacing.x24,
                height: AppSpacing.x22,
                child: Align(
                  alignment: Alignment.centerLeft,
                  child: SizedBox.square(
                    dimension: AppSpacing.x20,
                    child: FittedBox(
                      child: SizedBox.square(
                        dimension: Checkbox.width,
                        child: Checkbox(
                          value: value,
                          materialTapTargetSize:
                              MaterialTapTargetSize.shrinkWrap,
                          visualDensity: VisualDensity.compact,
                          onChanged: change == null
                              ? null
                              : (next) => change(next ?? false),
                        ),
                      ),
                    ),
                  ),
                ),
              ),
              const Gap(AppSpacing.x12),
              Expanded(
                child: Column(
                  crossAxisAlignment: CrossAxisAlignment.start,
                  children: [
                    Text.rich(
                      TextSpan(
                        text: title,
                        style: type.strong,
                        children: [
                          if (tag.isNotEmpty)
                            TextSpan(text: ' $tag', style: type.tag),
                          if (id.isNotEmpty)
                            TextSpan(text: ' $id', style: type.id),
                        ],
                      ),
                    ),
                    if (body.isNotEmpty) Text(body, style: type.body),
                  ],
                ),
              ),
            ],
          ),
        ),
      ),
    );
  }
}

/// Gives a button of these pages a full touch target in height.
class NodeTallButton extends StatelessWidget {
  const NodeTallButton(this.button, {super.key});
  final Widget button;

  @override
  Widget build(BuildContext context) => ConstrainedBox(
        constraints: const BoxConstraints(minHeight: AppSizing.minTapTarget),
        child: button,
      );
}
