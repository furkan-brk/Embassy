// Assignments view of the Jobs page (F-UI-12): the bound assignments as a
// list, and the selected one as a panel with its next step, its last runs and,
// on demand, its frozen prompt and limits.
import 'package:agent_tale_core/agent_tale_core.dart';
import 'package:agent_tale_core/widgets/app_pressable.dart';
import 'package:flutter/material.dart';

import '../../../model/node/node_run_models.dart';
import 'node_agreement_widgets.dart';
import 'node_design.dart';
import 'node_expandable_section.dart';
import 'node_link_terms.dart';
import 'node_list_card.dart';
import 'node_names.dart';
import 'node_report_path.dart';
import 'node_role_labels.dart';
import 'node_run_widgets.dart';
import 'node_schedule.dart';
import 'node_table.dart';

DateTime? _date(Object? v) =>
    v is String && v.isNotEmpty && !v.startsWith('0001-')
        ? DateTime.tryParse(v)
        : null;

/// "in 2 d 19 h" / "2 g 19 sa sonra" until [at], or null when past.
String? nodeUntil(BuildContext context, DateTime? at) {
  if (at == null) return null;
  final d = at.difference(DateTime.now());
  if (d.isNegative) return null;
  final tr = Localizations.localeOf(context).languageCode == 'tr';
  final days = d.inDays;
  final hours = d.inHours % 24;
  final mins = d.inMinutes % 60;
  final parts = [
    if (days > 0) tr ? '$days g' : '$days d',
    if (hours > 0) tr ? '$hours sa' : '$hours h',
    if (days == 0) tr ? '$mins dk' : '$mins min',
  ].join(' ');
  return tr ? '$parts sonra' : 'in $parts';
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
        : '${embassyText(context, 'Anlaşma', 'Agreement')} '
            '${shortAddress(agreementId)}';
  }

  String schedule(BuildContext context) {
    final cron = '${data['schedule'] ?? ''}'.trim();
    return cron.isEmpty
        ? embassyText(context, 'Elle', 'Manual')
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
        label: embassyText(context, 'Geçti', 'Passed'),
        color: c.success,
        icon: LineIconGlyph.checkCircle,
      );
    }
    if (run.dryRun && run.failed) {
      return NodeStatusLabel(
        label: embassyText(context, 'Geçmedi', 'Did not pass'),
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
    String t(String tr, String en) => embassyText(context, tr, en);
    final (label, color, icon) = switch (item.step) {
      NodeAssignmentStep.dryRunFailed => (
          t('Deneme geçmedi', 'Dry run failed'),
          c.error,
          LineIconGlyph.alertCircle
        ),
      NodeAssignmentStep.needsDryRun => (
          t('Deneme gerekli', 'Dry run needed'),
          c.warning,
          LineIconGlyph.clock
        ),
      NodeAssignmentStep.running => (
          item.stepRun!.dryRun
              ? t('Deneme sürüyor', 'Dry run in progress')
              : t('Çalışıyor', 'Running'),
          c.info,
          LineIconGlyph.refresh
        ),
      NodeAssignmentStep.ready => (
          t('Hazır', 'Ready'),
          c.success,
          LineIconGlyph.checkCircle
        ),
      NodeAssignmentStep.off => (t('Kapalı', 'Off'), c.textM, null),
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
    String t(String tr, String en) => embassyText(context, tr, en);
    final titles = [for (final i in items) i.title(context)];
    return NodeListCard(
      header: NodeListCount(
        t(
          '${items.length} görev',
          items.length == 1 ? '1 assignment' : '${items.length} assignments',
        ),
      ),
      columns: [
        NodeColumn(t('Görev', 'Assignment'), flex: 36),
        NodeColumn(t('Zamanlama', 'Schedule'), flex: 21),
        NodeColumn(t('Son çalışma', 'Last run'), flex: 18),
        NodeColumn(t('Durum', 'State'), flex: 27),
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
                '${t('Son:', 'Last:')} ${nodeDateTime(context, i.lastRunAt)}',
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
/// that comes next, then its facts and last runs.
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
  });

  static const runsShown = 5;

  final NodeAssignmentItem item;

  /// A request of this page is on its way.
  final bool busy;
  final VoidCallback onDryRun;
  final VoidCallback onRun;
  final ValueChanged<NodeRun> onOpenRun;
  final VoidCallback onHistory;
  final VoidCallback onOpenAgreement;
  final VoidCallback onRemove;

  String _meaning(BuildContext context) {
    String t(String tr, String en) => embassyText(context, tr, en);
    switch (item.step) {
      case NodeAssignmentStep.dryRunFailed:
        final why = nodeRunFailure(context, item.stepRun!);
        return why.isNotEmpty
            ? why
            : t(
                'Nedeni son denemenin sayfasında.',
                'The last dry run’s page says why.',
              );
      case NodeAssignmentStep.needsDryRun:
        return t(
          'Çalışmadan önce bir deneme geçmeli. Deneme raporu kimseye gönderilmez.',
          'A dry run has to pass first. Its report is not sent to anyone.',
        );
      case NodeAssignmentStep.running:
        return item.stepRun!.dryRun
            ? t(
                'Geçerse görev çalıştırılabilir olur.',
                'The assignment can run once it passes.',
              )
            : t(
                'Bitince rapor Yetkili onayına gider.',
                'The report goes to the Officer when it ends.',
              );
      case NodeAssignmentStep.ready:
        return t(
          'Çalıştırınca rapor Yetkili onayına gider.',
          'A run sends its report to the Officer for approval.',
        );
      case NodeAssignmentStep.off:
        return t(
          'Platformda kapatılmış; oradan açılır.',
          'Turned off on the platform; turn it on there.',
        );
    }
  }

  Widget? _action(BuildContext context) {
    String t(String tr, String en) => embassyText(context, tr, en);
    return switch (item.step) {
      NodeAssignmentStep.dryRunFailed => PrimaryButton(
          label: t('Yeniden dene', 'Try again'),
          icon: LineIconGlyph.refresh,
          expand: true,
          onPressed: busy ? null : onDryRun,
        ),
      NodeAssignmentStep.needsDryRun => PrimaryButton(
          label: t('Denemeyi başlat', 'Start dry run'),
          icon: LineIconGlyph.play,
          expand: true,
          onPressed: busy ? null : onDryRun,
        ),
      NodeAssignmentStep.running => SecondaryButton(
          label: t('İzle', 'Watch'),
          expand: true,
          onPressed: () => onOpenRun(item.stepRun!),
        ),
      NodeAssignmentStep.ready => PrimaryButton(
          label: t('Şimdi çalıştır', 'Run now'),
          icon: LineIconGlyph.play,
          expand: true,
          onPressed: busy ? null : onRun,
        ),
      NodeAssignmentStep.off => null,
    };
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
        : '${embassyText(context, 'Bitiş', 'Ends')} '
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
                        ? embassyText(context, 'Deneme', 'Dry run')
                        : embassyText(context, 'Rapor', 'Report'),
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
    String t(String tr, String en) => embassyText(context, tr, en);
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
          t('Görev', 'Assignment'),
          Text(context.l10n.embassyRunAssignment(item.id)),
        ),
        _fact(
          context,
          t('İzinli araçlar', 'Tools allowed'),
          allow.isEmpty
              ? Text(t('Hiç araç yok', 'No tools'))
              : Text(allow.join(', '), style: context.type.monoSmall),
        ),
        if (format.isNotEmpty)
          _fact(context, t('Biçim', 'Format'), Text(format.toUpperCase())),
        if (a['max_turns'] != null)
          _fact(
            context,
            t('Tur sınırı', 'Turn limit'),
            Text(t('${a['max_turns']} tur', '${a['max_turns']} turns')),
          ),
        if (a['prompt_version'] != null || hash.isNotEmpty)
          _fact(
            context,
            t('İstem sürümü', 'Prompt version'),
            Text(
              [
                if (a['prompt_version'] != null) 'v${a['prompt_version']}',
                if (hash.isNotEmpty) shortAddress(hash),
              ].join(' · '),
              style: context.type.monoSmall,
            ),
          ),
        _fact(
          context,
          t('Kaynak', 'Source'),
          Text(
            item.local
                ? t('Bu düğümde bağlandı', 'Bound on this node')
                : t('Platformdan eşitlendi', 'Synced from platform'),
          ),
        ),
        if (prompt.isNotEmpty) ...[
          const Gap(AppSpacing.x8),
          Text(
            t('Ajanın istemi', 'The agent’s prompt'),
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
    String t(String tr, String en) => embassyText(context, tr, en);
    final partner = item.partner(context);
    final next = _date(item.data['next_run_at']);
    final until = nodeUntil(context, next);
    final going = item.stepRun;
    final rule = Divider(height: 1, color: c.hairline);
    return NodePanel(
      child: Column(
        crossAxisAlignment: CrossAxisAlignment.stretch,
        children: [
          Wrap(
            spacing: AppSpacing.x8,
            crossAxisAlignment: WrapCrossAlignment.center,
            children: [
              NodeAssignmentStatus(item),
              if (item.step == NodeAssignmentStep.running &&
                  going?.startedAt != null)
                NodeElapsed(since: going!.startedAt!),
            ],
          ),
          const Gap(AppSpacing.x6),
          Semantics(
            header: true,
            child: Text(item.title(context), style: context.type.h3),
          ),
          if (partner.isNotEmpty) ...[
            const Gap(AppSpacing.x2),
            Text(partner, style: context.type.body.copyWith(color: c.textB)),
          ],
          const Gap(AppSpacing.x12),
          Text(
            _meaning(context),
            style: context.type.body.copyWith(color: c.textB),
          ),
          if (_action(context) case final action?) ...[
            const Gap(AppSpacing.x16),
            action,
          ],
          const Gap(AppSpacing.x16),
          rule,
          const Gap(AppSpacing.x8),
          _fact(
            context,
            t('Zamanlama', 'Schedule'),
            Text(item.schedule(context)),
          ),
          if (next != null)
            _fact(
              context,
              t('Sonraki çalışma', 'Next run'),
              Text(
                [nodeDateTime(context, next), if (until != null) until]
                    .join('\n'),
              ),
            ),
          if (item.agreementId.isNotEmpty)
            _fact(context, t('Anlaşma', 'Agreement'), _agreement(context)),
          const Gap(AppSpacing.x8),
          rule,
          const Gap(AppSpacing.x8),
          Row(
            children: [
              Expanded(
                child: Text(
                  t('Son çalıştırmalar', 'Last runs'),
                  style: context.type.body.copyWith(
                    color: c.textH,
                    fontWeight: FontWeight.w600,
                  ),
                ),
              ),
              if (item.runs.isNotEmpty)
                AppPressable(
                  onTap: onHistory,
                  button: false,
                  radius: AppRadius.sm,
                  // A text button would centre the word in its minimum width.
                  builder: (context, _) => Container(
                    constraints: const BoxConstraints(
                      minWidth: AppSizing.minTapTarget,
                      minHeight: AppSizing.minTapTarget,
                    ),
                    alignment: AlignmentDirectional.centerEnd,
                    child: Text(
                      t('Tümü', 'All'),
                      style: context.type.body.copyWith(color: c.textB),
                    ),
                  ),
                ),
            ],
          ),
          if (item.runs.isEmpty)
            Padding(
              padding: const EdgeInsets.symmetric(vertical: AppSpacing.x8),
              child: Text(
                t('Henüz çalışmadı.', 'It has not run yet.'),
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
            Wrap(
              spacing: AppSpacing.x16,
              alignment: WrapAlignment.spaceBetween,
              children: [
                // Elsewhere the dry run is the panel's own action.
                if (item.step == NodeAssignmentStep.ready)
                  TextLinkButton(
                    label: t('Yeni deneme', 'Dry run again'),
                    flush: true,
                    onPressed: busy ? null : onDryRun,
                  ),
                TextLinkButton(
                  label: t('Görevi sil', 'Remove assignment'),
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
