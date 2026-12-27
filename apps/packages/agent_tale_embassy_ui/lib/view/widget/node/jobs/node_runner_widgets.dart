// Assignments view of the Jobs page (F-UI-12): the bound assignments as a
// list, and the selected one as a panel with its next step, its last runs and,
// on demand, its frozen prompt and limits.
import 'package:agent_tale_core/agent_tale_core.dart';
import 'package:agent_tale_core/widgets/app_pressable.dart';
import 'package:flutter/material.dart';

import '../../../../model/node/node_models.dart';
import '../../../../model/node/node_run_models.dart';
import '../agreements/node_agreement_widgets.dart';
import '../common/node_design.dart';
import '../common/node_expandable_section.dart';
import '../common/node_list_card.dart';
import '../common/node_names.dart';
import '../common/node_table.dart';
import '../delivery/node_delivery_path.dart';
import '../delivery/node_report_path.dart';
import '../shell/node_role_labels.dart';
import 'node_run_widgets.dart';
import 'node_schedule.dart';

DateTime? _date(Object? v) =>
    v is String && v.isNotEmpty && !v.startsWith('0001-')
        ? DateTime.tryParse(v)
        : null;

/// "in 2 d 19 h" / "2 g 19 sa sonra" until [at], or null when past.
String? nodeUntil(BuildContext context, DateTime? at) {
  if (at == null) return null;
  final d = at.difference(DateTime.now());
  if (d.isNegative) return null;
  final l = context.l10n;
  final days = d.inDays;
  final hours = d.inHours % 24;
  final mins = d.inMinutes % 60;
  final parts = [
    if (days > 0) l.embassyUiDays(days),
    if (hours > 0) l.embassyUiHours(hours),
    if (days == 0) l.embassyUiMinutes(mins),
  ].join(' ');
  return l.embassyUiUntil(parts);
}

/// What an assignment needs next, most urgent first.
enum NodeAssignmentStep { dryRunFailed, needsDryRun, running, ready, off }

/// The next step of [assignment] and the run it is about, from its [runs]
/// (newest first). A real run starts only after a dry run passed.
(NodeAssignmentStep, NodeRun?) nodeAssignmentStep(
  Map<String, dynamic> assignment,
  List<NodeRun> runs,
) {
  final going = runs.where((r) => r.running).firstOrNull;
  if (going != null) return (NodeAssignmentStep.running, going);
  if (assignment['enabled'] == true) return (NodeAssignmentStep.ready, null);
  if (assignment['local'] != true) return (NodeAssignmentStep.off, null);
  final dry = runs.where((r) => r.dryRun).firstOrNull;
  return dry != null && dry.failed
      ? (NodeAssignmentStep.dryRunFailed, dry)
      : (NodeAssignmentStep.needsDryRun, null);
}

/// One bound assignment (an agent on an agreement) with its own runs.
class NodeAssignmentItem {
  factory NodeAssignmentItem(
    Map<String, dynamic> data,
    List<NodeRun> allRuns,
  ) {
    final runs = [
      for (final r in allRuns)
        if (r.assignmentId == data['id']) r,
    ];
    final (step, stepRun) = nodeAssignmentStep(data, runs);
    return NodeAssignmentItem._(data, runs, step, stepRun);
  }
  const NodeAssignmentItem._(this.data, this.runs, this.step, this.stepRun);
  final Map<String, dynamic> data;

  /// Newest first.
  final List<NodeRun> runs;
  final NodeAssignmentStep step;

  /// The run [step] is about, if any.
  final NodeRun? stepRun;

  int get id => int.tryParse('${data['id']}') ?? 0;
  bool get local => data['local'] == true;
  String get agreementId => '${data['agreement_id'] ?? ''}';
  DateTime? get lastRunAt =>
      runs.firstOrNull?.startedAt ?? _date(data['last_run_at']);

  String title(BuildContext context) {
    final title = '${data['agent_title'] ?? ''}'.trim();
    if (title.isNotEmpty) return title;
    final template = NodeNames.of(context).template(agreementId: agreementId);
    return template.isNotEmpty
        ? template
        : context.l10n.embassyRunAssignment(id);
  }

  /// The partner, else the report, else the agreement it is bound to.
  String partner(BuildContext context) {
    final names = NodeNames.of(context);
    final org = names.organisation(agreementId);
    if (org.isNotEmpty) return org;
    final template = names.template(agreementId: agreementId);
    if (template.isNotEmpty) return template;
    return agreementId.isEmpty
        ? ''
        : '${context.l10n.embassyAgrDetailTitle} '
            '${shortAddress(agreementId)}';
  }

  String schedule(BuildContext context) {
    final cron = '${data['schedule'] ?? ''}'.trim();
    return cron.isEmpty
        ? context.l10n.embassyRunnerManual
        : nodeScheduleText(context, cron);
  }
}

/// The [assignments] with their [runs], those that wait for the operator
/// first; the rest keep the node's order.
List<NodeAssignmentItem> nodeAssignmentItems(
  List<Map<String, dynamic>> assignments,
  List<NodeRun> runs,
) {
  final items = [for (final a in assignments) NodeAssignmentItem(a, runs)];
  return [
    for (final step in NodeAssignmentStep.values)
      for (final i in items)
        if (i.step == step) i,
  ];
}

/// How a run ended. Next to its kind a dry run says "Passed", not "Dry run".
class NodeRunOutcome extends StatelessWidget {
  const NodeRunOutcome(this.run, {super.key});
  final NodeRun run;

  @override
  Widget build(BuildContext context) {
    final c = context.colors;
    if (run.state == 'dry_run') {
      return NodeStatusLabel(
        label: context.l10n.embassyRunnerPassed,
        color: c.success,
        icon: LineIconGlyph.checkCircle,
      );
    }
    if (run.dryRun && run.failed) {
      return NodeStatusLabel(
        label: context.l10n.embassyRunnerDidNotPass,
        color: c.error,
        icon: LineIconGlyph.alertCircle,
      );
    }
    return NodeRunStatePill(run);
  }
}

class NodeAssignmentStatus extends StatelessWidget {
  const NodeAssignmentStatus(this.item, {super.key});
  final NodeAssignmentItem item;

  @override
  Widget build(BuildContext context) {
    final c = context.colors;

    final (label, color, icon) = switch (item.step) {
      NodeAssignmentStep.dryRunFailed => (
          context.l10n.embassyRunnerDryRunFailed,
          c.error,
          LineIconGlyph.alertCircle
        ),
      NodeAssignmentStep.needsDryRun => (
          context.l10n.embassyRunnerDryRunNeeded,
          c.warning,
          LineIconGlyph.clock
        ),
      NodeAssignmentStep.running => (
          item.stepRun!.dryRun
              ? context.l10n.embassyRunnerDryRunInProgress
              : context.l10n.embassyJobStateRunning,
          c.info,
          LineIconGlyph.refresh
        ),
      NodeAssignmentStep.ready => (
          context.l10n.embassyRunnerReady,
          c.success,
          LineIconGlyph.checkCircle
        ),
      NodeAssignmentStep.off => (context.l10n.embassyRunnerOff, c.textM, null),
    };
    return NodeStatusLabel(label: label, color: color, icon: icon);
  }
}

/// The assignments as a list: name and partner, schedule, last run, state.
class NodeAssignmentTable extends StatelessWidget {
  const NodeAssignmentTable({
    super.key,
    required this.items,
    required this.selectedId,
    required this.onSelect,
  });
  final List<NodeAssignmentItem> items;
  final int? selectedId;
  final ValueChanged<NodeAssignmentItem> onSelect;

  @override
  Widget build(BuildContext context) {
    final titles = [for (final i in items) i.title(context)];
    return NodeListCard(
      header: NodeListCount(
        context.l10n.embassyRunnerCountAssignments(items.length),
      ),
      columns: [
        NodeColumn(context.l10n.embassyRunDetailAssignment, flex: 36),
        NodeColumn(context.l10n.embassyAgrSchedule, flex: 21),
        NodeColumn(context.l10n.embassyRunnerLastRun, flex: 18),
        NodeColumn(context.l10n.embassyAgrColState, flex: 27),
      ],
      rows: [
        for (final (n, i) in items.indexed)
          NodeListCardRow(
            key: ValueKey('asn-${i.id}'),
            title: titles[n],
            sub: [
              i.partner(context),
              // Another assignment has the same name: tell them apart.
              if (titles.where((x) => x == titles[n]).length > 1)
                context.l10n.embassyRunAssignment(i.id),
            ].where((s) => s.isNotEmpty).join(' · '),
            narrowSub: [
              i.schedule(context),
              if (i.lastRunAt != null)
                '${context.l10n.embassyRunnerLast} ${nodeDateTime(context, i.lastRunAt)}',
            ].join(' · '),
            cells: [i.schedule(context), nodeDateTime(context, i.lastRunAt)],
            state: NodeAssignmentStatus(i),
            selected: i.id == selectedId,
            onTap: () => onSelect(i),
          ),
      ],
    );
  }
}

/// The selected assignment: its state, what that means and the one action
/// that comes next, the run being followed, then its facts and last runs.
class NodeAssignmentPanel extends StatelessWidget {
  const NodeAssignmentPanel({
    super.key,
    required this.item,
    required this.busy,
    required this.onDryRun,
    required this.onRun,
    required this.onOpenRun,
    required this.onHistory,
    required this.onOpenAgreement,
    required this.onRemove,
    this.live,
    this.events = const [],
  });

  static const runsShown = 5;

  final NodeAssignmentItem item;

  /// The run followed here: the one going now, or the one that just ended.
  final NodeRun? live;

  /// The live events of [live], oldest first.
  final List<NodeEvent> events;

  /// A request of this page is on its way.
  final bool busy;
  final VoidCallback onDryRun;
  final VoidCallback onRun;
  final ValueChanged<NodeRun> onOpenRun;
  final VoidCallback onHistory;
  final VoidCallback onOpenAgreement;
  final VoidCallback onRemove;

  String _meaning(BuildContext context) {
    switch (item.step) {
      case NodeAssignmentStep.dryRunFailed:
        final why = nodeRunFailure(context, item.stepRun!);
        return why.isNotEmpty
            ? why
            : context.l10n.embassyRunnerTheLastDryRunSPageSaysWhy;
      case NodeAssignmentStep.needsDryRun:
        return context.l10n.embassyRunnerDryRunHelp;
      case NodeAssignmentStep.running:
        return item.stepRun!.dryRun
            ? context.l10n.embassyRunnerTheAssignmentCanRunOnceItPasses
            : context.l10n.embassyRunnerTheReportGoesToTheOfficerWhenItEnds;
      case NodeAssignmentStep.ready:
        return context
            .l10n.embassyRunnerARunSendsItsReportToTheOfficerForApproval;
      case NodeAssignmentStep.off:
        return context.l10n.embassyRunnerTurnedOffOnThePlatformTurnItOnThere;
    }
  }

  Widget? _action(BuildContext context) {
    return switch (item.step) {
      NodeAssignmentStep.dryRunFailed => PrimaryButton(
          label: context.l10n.embassyRunnerTryAgain,
          icon: LineIconGlyph.refresh,
          expand: true,
          onPressed: busy ? null : onDryRun,
        ),
      NodeAssignmentStep.needsDryRun => PrimaryButton(
          label: context.l10n.embassyRunnerStartDryRun,
          icon: LineIconGlyph.play,
          expand: true,
          onPressed: busy ? null : onDryRun,
        ),
      NodeAssignmentStep.ready => PrimaryButton(
          label: context.l10n.embassyBindRunNow,
          icon: LineIconGlyph.play,
          expand: true,
          onPressed: busy ? null : onRun,
        ),
      // The run itself is on show below.
      NodeAssignmentStep.running || NodeAssignmentStep.off => null,
    };
  }

  /// A link at the panel's right edge. A text button would centre the word in
  /// its minimum width.
  Widget _edgeLink(BuildContext context, String label, VoidCallback onTap) =>
      AppPressable(
        onTap: onTap,
        button: false,
        radius: AppRadius.sm,
        builder: (context, _) => Container(
          constraints: const BoxConstraints(
            minWidth: AppSizing.minTapTarget,
            minHeight: AppSizing.minTapTarget,
          ),
          alignment: AlignmentDirectional.centerEnd,
          child: Text(
            label,
            style: context.type.body.copyWith(color: context.colors.textB),
          ),
        ),
      );

  /// The report's path and, while the agent works, its newest steps.
  Widget _live(BuildContext context, NodeRun r) {
    final label = context.type.body.copyWith(
      color: context.colors.textH,
      fontWeight: FontWeight.w600,
    );
    return Column(
      crossAxisAlignment: CrossAxisAlignment.stretch,
      children: [
        Row(
          children: [
            Expanded(
              child: Text(
                context.l10n.embassyRunDetailReportPath,
                style: label,
              ),
            ),
            _edgeLink(
              context,
              context.l10n.embassyRunnerRunDetails,
              () => onOpenRun(r),
            ),
          ],
        ),
        const Gap(AppSpacing.x8),
        DeliveryPath(
          steps: reportPathSteps(
            context,
            r,
            last: events.lastOrNull,
            approval: nodeGoToApproval(context, r),
          ),
        ),
        if (r.running) ...[
          const Gap(AppSpacing.x16),
          Text(context.l10n.embassyRunLiveTitle, style: label),
          const Gap(AppSpacing.x4),
          NodeRunLiveSteps(events: events),
        ],
      ],
    );
  }

  Widget _fact(BuildContext context, String label, Widget value) => Padding(
        padding: const EdgeInsets.symmetric(vertical: AppSpacing.x6),
        child: Row(
          crossAxisAlignment: CrossAxisAlignment.start,
          children: [
            Text(
              label,
              style: context.type.body.copyWith(color: context.colors.textM),
            ),
            const Gap(AppSpacing.x16),
            Expanded(
              child: Align(
                alignment: AlignmentDirectional.centerEnd,
                child: DefaultTextStyle.merge(
                  style: context.type.body.copyWith(
                    color: context.colors.textH,
                    fontWeight: FontWeight.w600,
                  ),
                  textAlign: TextAlign.end,
                  child: value,
                ),
              ),
            ),
          ],
        ),
      );

  Widget _agreement(BuildContext context) {
    final ends = NodeNames.of(context).agreement(item.agreementId);
    final label = ends == null
        ? shortAddress(item.agreementId)
        : '${context.l10n.embassyAgrColEnds} '
            '${nodeAgreementEndDate(context, ends)}';
    return AppPressable(
      onTap: onOpenAgreement,
      button: false,
      radius: AppRadius.sm,
      builder: (_, __) => Text(
        label,
        style: const TextStyle(decoration: TextDecoration.underline),
      ),
    );
  }

  Widget _run(BuildContext context, NodeRun r) => AppPressable(
        key: ValueKey('last-${r.id}'),
        onTap: () => onOpenRun(r),
        radius: AppRadius.sm,
        builder: (context, hovered) => Container(
          constraints: const BoxConstraints(minHeight: AppSizing.minTapTarget),
          decoration: BoxDecoration(
            color: hovered ? context.colors.card2 : null,
            borderRadius: BorderRadius.circular(AppRadius.sm),
          ),
          child: Row(
            children: [
              Expanded(
                child: Text(
                  [
                    nodeDateTime(context, r.startedAt),
                    r.dryRun
                        ? context.l10n.embassyRunStateDryRun
                        : context.l10n.embassyAppSignReport,
                  ].join(' · '),
                  style:
                      context.type.small.copyWith(color: context.colors.textB),
                ),
              ),
              const Gap(AppSpacing.x8),
              NodeRunOutcome(r),
            ],
          ),
        ),
      );

  Widget _technical(BuildContext context) {
    final c = context.colors;

    final a = item.data;
    final allow = [
      for (final x in (a['allow_list'] as List?) ?? const []) '$x',
    ];
    final prompt = '${a['prompt'] ?? ''}';
    final hash = '${a['prompt_hash'] ?? ''}';
    final format = '${a['format'] ?? ''}';
    return Column(
      crossAxisAlignment: CrossAxisAlignment.stretch,
      children: [
        _fact(
          context,
          context.l10n.embassyRunDetailAssignment,
          Text(context.l10n.embassyRunAssignment(item.id)),
        ),
        _fact(
          context,
          context.l10n.embassyRunnerToolsAllowed,
          allow.isEmpty
              ? Text(context.l10n.embassyRunnerNoTools)
              : Text(allow.join(', '), style: context.type.monoSmall),
        ),
        if (format.isNotEmpty)
          _fact(
            context,
            context.l10n.embassyTplFormat,
            Text(format.toUpperCase()),
          ),
        if (a['max_turns'] != null)
          _fact(
            context,
            context.l10n.embassyBindMaxTurns,
            Text(
              context.l10n
                  .embassyRunnerTurnCount((a['max_turns'] as num?) ?? 0),
            ),
          ),
        if (a['prompt_version'] != null || hash.isNotEmpty)
          _fact(
            context,
            context.l10n.embassyRunnerPromptVersion,
            Text(
              [
                if (a['prompt_version'] != null)
                  context.l10n.embassyUiVersion(a['prompt_version'].toString()),
                if (hash.isNotEmpty) shortAddress(hash),
              ].join(' · '),
              style: context.type.monoSmall,
            ),
          ),
        _fact(
          context,
          context.l10n.embassyRunnerSource,
          Text(
            item.local
                ? context.l10n.embassyRunnerBoundOnThisNode
                : context.l10n.embassyRunnerSyncedFromPlatform,
          ),
        ),
        if (prompt.isNotEmpty) ...[
          const Gap(AppSpacing.x8),
          Text(
            context.l10n.embassyRunnerTheAgentSPrompt,
            style: context.type.small,
          ),
          const Gap(AppSpacing.x6),
          Container(
            constraints: const BoxConstraints(maxHeight: 220),
            padding: const EdgeInsets.all(AppSpacing.x12),
            decoration: BoxDecoration(
              color: c.card2,
              borderRadius: BorderRadius.circular(AppRadius.md),
            ),
            child: SingleChildScrollView(
              child: SelectableText(prompt, style: context.type.monoSmall),
            ),
          ),
        ],
      ],
    );
  }

  @override
  Widget build(BuildContext context) {
    final c = context.colors;

    final partner = item.partner(context);
    final next = _date(item.data['next_run_at']);
    final until = nodeUntil(context, next);
    final live = this.live;
    // The path already says why the followed run failed.
    final explained = live != null &&
        live.failed &&
        item.step == NodeAssignmentStep.dryRunFailed;
    final rule = Divider(height: 1, color: c.hairline);
    return NodePanel(
      child: Column(
        crossAxisAlignment: CrossAxisAlignment.stretch,
        children: [
          NodeAssignmentStatus(item),
          const Gap(AppSpacing.x6),
          Semantics(
            header: true,
            child: Text(item.title(context), style: context.type.h3),
          ),
          if (partner.isNotEmpty) ...[
            const Gap(AppSpacing.x2),
            Text(partner, style: context.type.body.copyWith(color: c.textB)),
          ],
          if (!explained) ...[
            const Gap(AppSpacing.x12),
            Text(
              _meaning(context),
              style: context.type.body.copyWith(color: c.textB),
            ),
          ],
          if (_action(context) case final action?) ...[
            const Gap(AppSpacing.x16),
            action,
          ],
          if (live != null) ...[
            const Gap(AppSpacing.x16),
            rule,
            const Gap(AppSpacing.x8),
            _live(context, live),
          ],
          const Gap(AppSpacing.x16),
          rule,
          const Gap(AppSpacing.x8),
          _fact(
            context,
            context.l10n.embassyAgrSchedule,
            Text(item.schedule(context)),
          ),
          if (next != null)
            _fact(
              context,
              context.l10n.embassyRunnerNextRun,
              Text(
                [nodeDateTime(context, next), if (until != null) until]
                    .join('\n'),
              ),
            ),
          if (item.agreementId.isNotEmpty)
            _fact(
              context,
              context.l10n.embassyAgrDetailTitle,
              _agreement(context),
            ),
          const Gap(AppSpacing.x8),
          rule,
          const Gap(AppSpacing.x8),
          Row(
            children: [
              Expanded(
                child: Text(
                  context.l10n.embassyRunnerLastRuns,
                  style: context.type.body.copyWith(
                    color: c.textH,
                    fontWeight: FontWeight.w600,
                  ),
                ),
              ),
              if (item.runs.isNotEmpty)
                _edgeLink(
                  context,
                  context.l10n.embassyAgrFilterAll,
                  onHistory,
                ),
            ],
          ),
          if (item.runs.isEmpty)
            Padding(
              padding: const EdgeInsets.symmetric(vertical: AppSpacing.x8),
              child: Text(
                context.l10n.embassyRunnerItHasNotRunYet,
                style: context.type.small,
              ),
            ),
          for (final r in item.runs.take(runsShown)) _run(context, r),
          NodeExpandableSection(
            label: context.l10n.embassyTechnicalDetails,
            initiallyOpen: false,
            child: _technical(context),
          ),
          if (item.local) ...[
            const Gap(AppSpacing.x8),
            Wrap(
              spacing: AppSpacing.x16,
              alignment: WrapAlignment.spaceBetween,
              children: [
                // Elsewhere the dry run is the panel's own action.
                if (item.step == NodeAssignmentStep.ready)
                  TextLinkButton(
                    label: context.l10n.embassyRunnerDryRunAgain,
                    flush: true,
                    onPressed: busy ? null : onDryRun,
                  ),
                TextLinkButton(
                  label: context.l10n.embassyRunsRemoveAssignment,
                  color: c.error,
                  flush: true,
                  onPressed: busy || item.step == NodeAssignmentStep.running
                      ? null
                      : onRemove,
                ),
              ],
            ),
          ],
        ],
      ),
    );
  }
}
