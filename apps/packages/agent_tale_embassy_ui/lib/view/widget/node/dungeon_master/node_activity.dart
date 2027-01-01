// What a Dungeon Master turn did, one line per event: roles called, the
// model's thinking, records read and changes asked for. Each line opens.
import 'dart:math';

import 'package:agent_tale_core/agent_tale_core.dart';
import 'package:agent_tale_core/dungeon_master/dungeon_master_parts.dart';
import 'package:agent_tale_core/dungeon_master/guild_suggestion_model.dart';
import 'package:agent_tale_core/widgets/app_pressable.dart';
import 'package:flutter/material.dart';

import '../../../../model/node/node_models.dart';
import '../common/embassy_error_note.dart';
import 'node_chat_editor.dart';
import 'node_chat_result.dart';

String _seconds(BuildContext context, int ms) =>
    context.l10n.gmStepSeconds(max(1, (ms / 1000).round()));

/// "3 agents, 5 tools, 42 s", without the parts that are zero.
String activitySummary(
  BuildContext context, {
  required int agents,
  required int tools,
  required int ms,
}) =>
    [
      if (agents > 0) context.l10n.embassyActivityAgents(agents),
      if (tools > 0) context.l10n.gmStepTools(tools),
      if (ms > 0) _seconds(context, ms),
    ].join(', ');

/// A line that opens to show [child]. Without a child it is only a line.
class NodeFold extends StatefulWidget {
  const NodeFold({
    super.key,
    required this.title,
    this.titleStyle,
    this.code = '',
    this.meta = '',
    this.leading,
    this.trailing,
    this.open = false,
    this.indent = 0,
    required this.child,
  });

  final String title;
  final TextStyle? titleStyle;

  /// Technical name after the title.
  final String code;
  final String meta;
  final Widget? leading;
  final Widget? trailing;

  /// Open until the user says otherwise.
  final bool open;
  final double indent;
  final Widget? child;

  @override
  State<NodeFold> createState() => _NodeFoldState();
}

class _NodeFoldState extends State<NodeFold> {
  bool? _open;

  @override
  Widget build(BuildContext context) {
    final c = context.colors;
    final child = widget.child;
    final open = child != null && (_open ?? widget.open);
    final header = Padding(
      padding: const EdgeInsets.symmetric(vertical: AppSpacing.x8),
      child: Row(
        children: [
          if (widget.leading case final leading?) ...[
            SizedBox.square(
              dimension: AppSpacing.x20,
              child: Center(child: leading),
            ),
            const Gap(AppSpacing.x10),
          ],
          Expanded(
            child: Wrap(
              spacing: AppSpacing.x8,
              crossAxisAlignment: WrapCrossAlignment.center,
              children: [
                Text(widget.title, style: widget.titleStyle),
                if (widget.code.isNotEmpty)
                  Text(
                    widget.code,
                    style: context.monoWith(size: 12, color: c.textM),
                  ),
                if (widget.meta.isNotEmpty)
                  Text(widget.meta, style: context.type.small),
              ],
            ),
          ),
          if (widget.trailing case final trailing?) ...[
            const Gap(AppSpacing.x8),
            trailing,
          ],
          const Gap(AppSpacing.x8),
          SizedBox(
            width: AppSpacing.x16,
            child: child == null
                ? null
                : LineIcon(
                    open ? LineIconGlyph.caret : LineIconGlyph.chevronRight,
                    size: 14,
                    color: c.textM,
                  ),
          ),
        ],
      ),
    );
    return Column(
      crossAxisAlignment: CrossAxisAlignment.stretch,
      children: [
        if (child == null)
          header
        else
          AppPressable(
            onTap: () => setState(() => _open = !open),
            radius: AppRadius.xs,
            builder: (_, __) => header,
          ),
        if (open)
          Padding(
            padding: EdgeInsets.only(
              left: widget.indent,
              bottom: AppSpacing.x8,
            ),
            child: child,
          ),
      ],
    );
  }
}

class NodeActivity extends StatelessWidget {
  const NodeActivity(this.events, {super.key});
  final List<GuildActivityEvent> events;

  @override
  Widget build(BuildContext context) => Column(
        crossAxisAlignment: CrossAxisAlignment.stretch,
        children: [for (final e in events) _line(context, e)],
      );

  Widget _line(BuildContext context, GuildActivityEvent e) {
    final l = context.l10n;
    final c = context.colors;
    final name = chatLabel(context, e.name);
    final failed = e.error > 0;
    final (title, icon) = switch (e.kind) {
      'agent' => (
          l.embassyActivityAgent(
            e.name.isEmpty
                ? l.dungeonMasterTitle
                : characterTypeFromString(e.name).displayName,
          ),
          null,
        ),
      'thinking' => (
          e.running ? l.embassyActivityThinking : l.embassyActivityThought,
          LineIconGlyph.brain,
        ),
      'tool' => (
          e.running
              ? l.embassyActivityReading(name)
              : failed
                  ? l.embassyActivityReadFailed(name)
                  : l.embassyActivityRead(name),
          LineIconGlyph.wrench,
        ),
      'approval' => (l.embassyActivityApproval(name), LineIconGlyph.shield),
      _ => (e.name, LineIconGlyph.circle),
    };
    return NodeFold(
      key: ValueKey(e.id),
      leading: icon == null
          ? GmMemberAvatar(type: e.name, size: AppSpacing.x20)
          : LineIcon(icon, size: 15, color: failed ? c.error : c.textM),
      title: title,
      titleStyle: context.type.body.copyWith(color: failed ? c.error : c.textB),
      code: e.kind == 'tool' ? e.name : '',
      // A called role works until the turn ends, which shows elsewhere.
      trailing: e.running
          ? e.kind == 'agent'
              ? null
              : const AppSpinner(size: AppSpinnerSize.sm)
          : e.ms >= 500
              ? Text(_seconds(context, e.ms), style: context.type.small)
              : null,
      // Thinking is worth reading while it is written.
      open: e.kind == 'thinking' && e.running,
      indent: AppSpacing.x30,
      child: _detail(context, e),
    );
  }

  Widget? _detail(BuildContext context, GuildActivityEvent e) {
    final l = context.l10n;
    final small = context.type.small;
    if (e.kind != 'tool') {
      final text = e.hidden ? l.embassyActivityHidden : e.text;
      return text.isEmpty ? null : Text(text, style: small);
    }
    final data = e.data;
    final empty = data == null ||
        (data is Map && data.isEmpty) ||
        (data is List && data.isEmpty);
    if (e.running && e.args.isEmpty) return null;
    return Column(
      crossAxisAlignment: CrossAxisAlignment.stretch,
      children: [
        if (e.args.isNotEmpty) NodeChatFields(e.args, full: true),
        if (e.error > 0)
          Text(
            embassyErrorCopy(
              context,
              NodeError(
                status: e.error,
                code: e.error == 403 ? 'ROLE_MISSING' : '',
              ),
            ).$1,
            style: small,
          )
        else if (e.text.isNotEmpty)
          Text(e.text, style: small)
        else if (!empty)
          NodeChatFields(data is Map ? data : {l.gmStepResult: data})
        else if (!e.running)
          Text(l.embassyActivityNothing, style: small),
      ],
    );
  }
}

/// The events of a finished answer, folded into one line above it.
class NodeActivitySummary extends StatelessWidget {
  const NodeActivitySummary(this.events, {super.key});
  final List<GuildActivityEvent> events;

  @override
  Widget build(BuildContext context) {
    final summary = activitySummary(
      context,
      agents: {
        for (final e in events)
          if (e.kind == 'agent') e.name,
      }.length,
      tools: events.where((e) => e.kind == 'tool').length,
      ms: events.fold(0, (ms, e) => max(ms, e.ms)),
    );
    return NodeFold(
      title: summary,
      titleStyle: context.type.small,
      child: NodeActivity(events),
    );
  }
}
