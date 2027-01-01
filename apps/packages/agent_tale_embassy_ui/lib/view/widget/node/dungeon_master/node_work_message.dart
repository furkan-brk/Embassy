// Dungeon Master's Work message: where the run stands, every step with its
// result, and the changes that wait for the user's approval.
import 'package:agent_tale_core/agent_tale_core.dart';
import 'package:agent_tale_core/dungeon_master/dungeon_master_parts.dart';
import 'package:agent_tale_core/dungeon_master/guild_suggestion_model.dart';
import 'package:flutter/material.dart';

import '../../../../model/node/node_models.dart';
import '../agreements/node_agreement_report.dart';
import '../common/embassy_error_note.dart';
import '../common/node_design.dart';
import 'node_activity.dart';
import 'node_chat_editor.dart';
import 'node_chat_result.dart';

class NodeWorkMessage extends StatelessWidget {
  const NodeWorkMessage({
    super.key,
    required this.suggestion,
    required this.running,
    required this.error,
    required this.live,
    required this.argsOf,
    required this.onContinue,
    required this.onBackToPlan,
    required this.onDecide,
    required this.onEdit,
  });

  final GuildSuggestionModel suggestion;
  final bool running;

  /// Why the next step failed.
  final NodeError? error;

  /// What the step being worked on did so far; kept when it fails.
  final List<GuildActivityEvent> live;

  /// A change's fields, with the user's edits.
  final Map<String, dynamic> Function(GuildPlanStep, int index) argsOf;

  /// Null while something else is being answered or applied.
  final VoidCallback? onContinue;
  final VoidCallback onBackToPlan;
  final void Function(GuildPlanStep, int index, {required bool approve})?
      onDecide;
  final void Function(GuildPlanStep, int index)? onEdit;

  GmStepState _state(GuildPlanStep s) => switch (s.status) {
        GuildStepStatus.done => GmStepState.done,
        GuildStepStatus.waiting => GmStepState.waiting,
        GuildStepStatus.queued when s != suggestion.nextStep =>
          GmStepState.queued,
        _ when running => GmStepState.running,
        _ when error != null => GmStepState.failed,
        _ => GmStepState.queued,
      };

  @override
  Widget build(BuildContext context) {
    final l = context.l10n;
    final next = suggestion.nextStep;
    final state = next == null ? GmStepState.done : _state(next);
    final text = switch (state) {
      GmStepState.done => l.embassyWorkDone,
      GmStepState.running => l.embassyWorkRunning,
      GmStepState.waiting => l.embassyWorkWaiting(next!.step),
      _ => l.embassyWorkStopped(next!.step),
    };
    return GmAiMessage(
      role: l.gmWorkMode,
      rawText: running
          ? null
          : [
              text,
              for (final s in suggestion.plan)
                if (s.result.isNotEmpty) '${s.step}. ${s.title}\n${s.result}',
            ].join('\n\n'),
      child: Column(
        crossAxisAlignment: CrossAxisAlignment.stretch,
        children: [
          if (next == null)
            ..._finished(context, text)
          else ...[
            Semantics(liveRegion: true, child: GmMarkdownBody(data: text)),
            const Gap(AppSpacing.x16),
            _steps(context),
          ],
          // Stopped without an error: the step itself has nothing to show.
          if (state == GmStepState.queued) ...[
            const Gap(AppSpacing.x16),
            _actions(context, l.embassyWorkContinue),
          ],
        ],
      ),
    );
  }

  Widget _steps(BuildContext context) => GmWorkSteps(
        plan: suggestion.plan,
        team: suggestion.team,
        stateOf: _state,
        detail: (s) => _detail(context, s),
      );

  /// A small model may write "delivered" about a step that only talked, so the
  /// panel says itself when nothing on the node changed.
  List<Widget> _unchanged(BuildContext context, GuildPlanStep s) => [
        if (s.status == GuildStepStatus.done &&
            !s.proposals.any((p) => p.state == 'applied')) ...[
          const Gap(AppSpacing.x8),
          Text(
            context.l10n.embassyWorkUnchanged,
            style: context.type.small,
          ),
        ],
      ];

  /// The whole run in one line, and the last result under it.
  List<Widget> _finished(BuildContext context, String text) {
    final c = context.colors;
    final plan = suggestion.plan;
    final line = Divider(height: 1, color: c.hairline);
    return [
      line,
      NodeFold(
        leading: LineIcon(LineIconGlyph.check, size: 15, color: c.success),
        title: text,
        titleStyle: context.type.body.copyWith(
          color: c.textH,
          fontWeight: FontWeight.w600,
        ),
        meta: activitySummary(
          context,
          agents: {
            for (final s in plan)
              if (s.owner.isNotEmpty) s.owner,
          }.length,
          tools: plan.fold(0, (n, s) => n + s.tools.length),
          ms: plan.fold(0, (n, s) => n + s.ms),
        ),
        child: _steps(context),
      ),
      line,
      if (plan.last.result.isNotEmpty) ...[
        const Gap(AppSpacing.x12),
        GmMarkdownBody(data: plan.last.result),
        ..._unchanged(context, plan.last),
      ],
    ];
  }

  Widget _actions(BuildContext context, String label) => Wrap(
        spacing: AppSpacing.x8,
        runSpacing: AppSpacing.x8,
        children: [
          PrimaryButton(label: label, onPressed: onContinue),
          SecondaryButton(
            label: context.l10n.embassyWorkBackToPlan,
            color: context.colors.textH,
            onPressed: onBackToPlan,
          ),
        ],
      );

  Widget? _detail(BuildContext context, GuildPlanStep s) {
    final l = context.l10n;
    switch (_state(s)) {
      case GmStepState.queued:
        return null;
      case GmStepState.running:
        return live.isEmpty
            ? Text(l.embassyWorkStepRunning, style: context.type.small)
            : NodeActivity(live);
      case GmStepState.failed:
        final (message, next) = embassyErrorCopy(context, error!);
        return Column(
          crossAxisAlignment: CrossAxisAlignment.start,
          children: [
            if (live.isNotEmpty) ...[
              NodeActivity(live),
              const Gap(AppSpacing.x8),
            ],
            Text(
              [message, next].where((e) => e.isNotEmpty).join(' '),
              style: context.type.small.copyWith(color: context.colors.error),
            ),
            const Gap(AppSpacing.x12),
            _actions(context, l.embassyWorkRetry),
          ],
        );
      case GmStepState.done || GmStepState.waiting:
        final read = {for (final t in s.tools) chatLabel(context, t)};
        return Column(
          crossAxisAlignment: CrossAxisAlignment.stretch,
          children: [
            if (s.events.isNotEmpty)
              NodeFold(
                title: l.embassyActivityTitle,
                titleStyle: context.type.small,
                open: s.status == GuildStepStatus.done,
                child: NodeActivity(s.events),
              )
            else if (read.isNotEmpty) ...[
              Text(
                l.embassyWorkRead(read.join(', ')),
                style: context.type.small,
              ),
              const Gap(AppSpacing.x8),
            ],
            GmMarkdownBody(data: s.result),
            ..._unchanged(context, s),
            for (final (i, p) in s.proposals.indexed) ...[
              const Gap(AppSpacing.x16),
              _proposal(context, s, i, p),
            ],
          ],
        );
    }
  }

  Widget _proposal(
    BuildContext context,
    GuildPlanStep s,
    int index,
    GuildStepProposal p,
  ) {
    final l = context.l10n;
    final args = argsOf(s, index);
    final csv = args['csv'];
    final columns = csv is Map ? csv['columns'] : null;
    final decide = onDecide;
    final edit = onEdit;
    return NodePanel(
      child: Column(
        crossAxisAlignment: CrossAxisAlignment.stretch,
        children: [
          Text(
            chatLabel(context, p.name),
            style: context.type.body.copyWith(
              color: context.colors.textH,
              fontWeight: FontWeight.w600,
            ),
          ),
          NodeChatFields(
            {
              for (final e in args.entries)
                if (e.key != 'csv' || columns is! List) e.key: e.value,
            },
            full: true,
          ),
          if (columns is List) _Columns(columns),
          const Gap(AppSpacing.x16),
          if (!p.waiting)
            Text(
              p.state == 'applied'
                  ? l.embassyWorkApplied
                  : l.embassyWorkRejected,
              style: context.type.small,
            )
          else
            Wrap(
              spacing: AppSpacing.x8,
              runSpacing: AppSpacing.x8,
              crossAxisAlignment: WrapCrossAlignment.center,
              children: [
                PrimaryButton(
                  label: l.embassyChatConfirmAndApply,
                  onPressed: decide == null
                      ? null
                      : () => decide(s, index, approve: true),
                ),
                SecondaryButton(
                  label: l.embassyPolicyEdit,
                  color: context.colors.textH,
                  onPressed: edit == null ? null : () => edit(s, index),
                ),
                TextLinkButton(
                  label: l.embassyReject,
                  destructive: true,
                  onPressed: decide == null
                      ? null
                      : () => decide(s, index, approve: false),
                ),
              ],
            ),
        ],
      ),
    );
  }
}

/// The columns of a proposed CSV template: name and type.
class _Columns extends StatelessWidget {
  const _Columns(this.columns);
  final List<dynamic> columns;

  @override
  Widget build(BuildContext context) {
    final c = context.colors;
    return Padding(
      padding: const EdgeInsets.only(top: AppSpacing.x12),
      child: Column(
        children: [
          for (final col in columns.whereType<Map<dynamic, dynamic>>()) ...[
            Divider(height: 1, color: c.hairline),
            Padding(
              padding: const EdgeInsets.symmetric(vertical: AppSpacing.x8),
              child: Row(
                children: [
                  Expanded(
                    flex: 3,
                    child: Text(
                      col['name']?.toString() ?? '',
                      style: context.monoWith(size: 13, color: c.textH),
                    ),
                  ),
                  const Gap(AppSpacing.x12),
                  Expanded(
                    flex: 2,
                    child: Text(
                      nodeTemplateFieldTypeLabel(
                        context,
                        switch (col['type']) {
                          null || '' => 'string',
                          'int' => 'integer',
                          'bool' => 'boolean',
                          final t => '$t',
                        },
                      ),
                      style: context.type.small,
                    ),
                  ),
                ],
              ),
            ),
          ],
        ],
      ),
    );
  }
}
