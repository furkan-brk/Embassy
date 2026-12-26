// Agent runner pieces of the Jobs page (F-UI-12): one bound assignment as a
// row, with its frozen prompt, execution limits and extra actions on demand.
import 'package:agent_tale_core/agent_tale_core.dart';
import 'package:flutter/material.dart';

import '../../../model/node/node_run_models.dart';
import 'node_design.dart';
import 'node_link_terms.dart';
import 'node_names.dart';
import 'node_report_path.dart';
import 'node_role_labels.dart';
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

/// What an assignment needs next.
enum NodeAssignmentStep { needsDryRun, dryRunFailed, running, ready, off }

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

/// One bound assignment (an agent on an agreement) as a row: its state, what
/// that means and the one action that comes next. The frozen prompt, limits
/// and the other actions open under "Details".
class NodeAssignmentRow extends StatefulWidget {
  const NodeAssignmentRow({
    super.key,
    required this.assignment,
    required this.runs,
    required this.busy,
    required this.onHistory,
    required this.onDryRun,
    required this.onRun,
    required this.onOpenRun,
    required this.onRemove,
    this.showId = false,
    this.initiallyOpen = false,
  });

  final Map<String, dynamic> assignment;

  /// This assignment's runs, newest first.
  final List<NodeRun> runs;

  /// A request of this page is on its way.
  final bool busy;
  final VoidCallback onHistory;
  final VoidCallback onDryRun;
  final VoidCallback onRun;
  final void Function(NodeRun) onOpenRun;
  final VoidCallback onRemove;

  /// Another assignment has the same name: tell them apart.
  final bool showId;
  final bool initiallyOpen;

  @override
  State<NodeAssignmentRow> createState() => _NodeAssignmentRowState();
}

class _NodeAssignmentRowState extends State<NodeAssignmentRow> {
  late bool _open = widget.initiallyOpen;

  @override
  Widget build(BuildContext context) {
    final c = context.colors;
    String t(String tr, String en) => embassyText(context, tr, en);
    final a = widget.assignment;
    final schedule = (a['schedule'] ?? '').toString().trim();
    final agreement = (a['agreement_id'] ?? '').toString();
    final title = (a['agent_title'] ?? '').toString();
    final names = NodeNames.of(context);
    final template = names.template(agreementId: agreement);
    final org = names.organisation(agreement);
    final (step, run) = nodeAssignmentStep(a, widget.runs);
    final lastDry = widget.runs.where((r) => r.dryRun).firstOrNull;
    final (state, color, icon) = switch (step) {
      NodeAssignmentStep.needsDryRun => (
          t('Deneme gerekli', 'Dry run needed'),
          c.warning,
          LineIconGlyph.clock
        ),
      NodeAssignmentStep.dryRunFailed => (
          t('Deneme geçmedi', 'Dry run failed'),
          c.error,
          LineIconGlyph.alertCircle
        ),
      NodeAssignmentStep.running => (
          run!.dryRun
              ? t('Deneme sürüyor', 'Dry run in progress')
              : t('Çalışıyor', 'Running'),
          c.warning,
          LineIconGlyph.refresh
        ),
      NodeAssignmentStep.ready => (
          t('Hazır', 'Ready'),
          c.success,
          LineIconGlyph.checkCircle
        ),
      NodeAssignmentStep.off => (t('Kapalı', 'Off'), c.textM, null),
    };
    final meaning = switch (step) {
      NodeAssignmentStep.needsDryRun => t(
          'Önce bir deneme geçmeli. Deneme raporu kimseye gönderilmez.',
          'A dry run has to pass first. Its report is not sent to anyone.',
        ),
      NodeAssignmentStep.dryRunFailed => nodeRunFailure(context, run!),
      NodeAssignmentStep.running => run!.dryRun
          ? t(
              'Geçerse görev çalıştırılabilir olur.',
              'The assignment can run once it passes.',
            )
          : t(
              'Bitince rapor Yetkili onayına gider.',
              'The report goes to the Officer when it ends.',
            ),
      NodeAssignmentStep.ready => t(
          'Çalıştırınca rapor Yetkili onayına gider.',
          'A run sends its report to the Officer for approval.',
        ),
      NodeAssignmentStep.off => t(
          'Platformda kapatılmış; oradan açılır.',
          'Turned off on the platform; turn it on there.',
        ),
    };

    return Column(
      crossAxisAlignment: CrossAxisAlignment.stretch,
      children: [
        ListRow(
          adaptiveTrailing: true,
          title: title.isEmpty ? t('Görev', 'Assignment') : title,
          subtitle: [
            if (meaning.isNotEmpty) meaning,
            [
              schedule.isEmpty
                  ? t('Elle tetiklenir', 'Manual trigger')
                  : nodeScheduleText(context, schedule),
              if (template.isNotEmpty) template,
              if (org.isNotEmpty) org,
              if (template.isEmpty && org.isEmpty && agreement.isNotEmpty)
                '${t('Anlaşma', 'Agreement')} ${shortAddress(agreement)}',
            ].join(' · '),
            if (widget.showId)
              [
                context.l10n.embassyRunAssignment(_id),
                if (lastDry?.startedAt != null)
                  '${t('Son deneme', 'Last dry run')} '
                      '${nodeDateTime(context, lastDry!.startedAt)}',
              ].join(' · '),
          ].join('\n'),
          trailing: Wrap(
            spacing: AppSpacing.x8,
            runSpacing: AppSpacing.x8,
            crossAxisAlignment: WrapCrossAlignment.center,
            children: [
              NodeStatusLabel(label: state, color: color, icon: icon),
              if (run != null && run.running && run.startedAt != null)
                NodeElapsed(since: run.startedAt!),
              Semantics(
                expanded: _open,
                child: TextLinkButton(
                  label: _open
                      ? t('Ayrıntıları gizle', 'Hide details')
                      : t('Ayrıntılar', 'Details'),
                  onPressed: () => setState(() => _open = !_open),
                ),
              ),
              if (step == NodeAssignmentStep.dryRunFailed)
                TextLinkButton(
                  label: t('Hatayı gör', 'See the error'),
                  onPressed: () => widget.onOpenRun(run!),
                ),
              if (_nextAction(t, step, run) case final action?) action,
            ],
          ),
        ),
        if (_open) _details(context, agreement),
      ],
    );
  }

  int get _id => int.tryParse('${widget.assignment['id']}') ?? 0;

  Widget? _nextAction(
    String Function(String tr, String en) t,
    NodeAssignmentStep step,
    NodeRun? run,
  ) =>
      switch (step) {
        NodeAssignmentStep.needsDryRun => PrimaryButton(
            label: t('Denemeyi başlat', 'Start dry run'),
            icon: LineIconGlyph.play,
            onPressed: widget.busy ? null : widget.onDryRun,
          ),
        NodeAssignmentStep.dryRunFailed => PrimaryButton(
            label: t('Yeniden dene', 'Try again'),
            icon: LineIconGlyph.refresh,
            onPressed: widget.busy ? null : widget.onDryRun,
          ),
        NodeAssignmentStep.running => SecondaryButton(
            label: t('İzle', 'Watch'),
            onPressed: () => widget.onOpenRun(run!),
          ),
        NodeAssignmentStep.ready => PrimaryButton(
            label: t('Şimdi çalıştır', 'Run now'),
            icon: LineIconGlyph.play,
            onPressed: widget.busy ? null : widget.onRun,
          ),
        NodeAssignmentStep.off => null,
      };

  Widget _details(BuildContext context, String agreement) {
    final c = context.colors;
    String t(String tr, String en) => embassyText(context, tr, en);
    final a = widget.assignment;
    final local = a['local'] == true;
    final ready =
        nodeAssignmentStep(a, widget.runs).$1 == NodeAssignmentStep.ready;
    final next = _date(a['next_run_at']);
    final last = _date(a['last_run_at']);
    final until = nodeUntil(context, next);
    final format = (a['format'] ?? '').toString();
    final allow = [
      for (final x in (a['allow_list'] as List?) ?? const []) x.toString(),
    ];
    final prompt = (a['prompt'] ?? '').toString();
    final hash = (a['prompt_hash'] ?? '').toString();
    return Padding(
      padding: const EdgeInsets.symmetric(vertical: AppSpacing.x16),
      child: Column(
        crossAxisAlignment: CrossAxisAlignment.stretch,
        children: [
          KeyValueList(
            adaptive: true,
            rows: [
              (
                t('Görev', 'Assignment'),
                Text(context.l10n.embassyRunAssignment(_id)),
              ),
              if (agreement.isNotEmpty)
                (
                  t('Bağlı anlaşma', 'Bound to'),
                  Text(
                    [
                      shortAddress(agreement),
                      if (format.isNotEmpty) format.toUpperCase(),
                    ].join(' · '),
                  ),
                ),
              if (next != null)
                (
                  t('Sonraki çalışma', 'Next run'),
                  Text(
                    [
                      nodeDateTime(context, next),
                      if (until != null) until,
                    ].join(' · '),
                  ),
                ),
              if (last != null)
                (
                  t('Son çalışma', 'Last run'),
                  Text(nodeDateTime(context, last)),
                ),
              (
                t('İzinli araçlar', 'Tools allowed'),
                allow.isEmpty
                    ? Text(t('Hiç araç yok', 'No tools'))
                    : Text(allow.join(', '), style: context.type.mono),
              ),
              (
                t('Tur sınırı', 'Turn limit'),
                Text(t('${a['max_turns']} tur', '${a['max_turns']} turns')),
              ),
              (
                t('İstem sürümü', 'Prompt version'),
                Text(
                  [
                    'v${a['prompt_version']}',
                    if (hash.isNotEmpty) shortAddress(hash),
                  ].join(' · '),
                  style: context.type.monoSmall,
                ),
              ),
              (
                t('Kaynak', 'Source'),
                Text(
                  local
                      ? t('Bu düğümde bağlandı', 'Bound on this node')
                      : t('Platformdan eşitlendi', 'Synced from platform'),
                ),
              ),
            ],
          ),
          const Gap(AppSpacing.x16),
          Text(
            t('Dondurulmuş istem', 'Frozen system prompt').toUpperCase(),
            style: context.type.label,
          ),
          const Gap(AppSpacing.x8),
          Container(
            constraints: const BoxConstraints(maxHeight: 220),
            padding: const EdgeInsets.all(AppSpacing.x12),
            color: c.surface,
            child: SingleChildScrollView(
              child: SelectableText(
                prompt.isEmpty ? '—' : prompt,
                style: context.type.monoSmall,
              ),
            ),
          ),
          const Gap(AppSpacing.x12),
          Wrap(
            spacing: AppSpacing.x8,
            runSpacing: AppSpacing.x8,
            crossAxisAlignment: WrapCrossAlignment.center,
            children: [
              // Elsewhere the dry run is the row's own action.
              if (local && ready)
                SecondaryButton(
                  label: t('Yeni deneme', 'Dry run again'),
                  onPressed: widget.busy ? null : widget.onDryRun,
                ),
              TextLinkButton(
                label: t('Bu görevin geçmişi', 'This assignment’s runs'),
                onPressed: widget.onHistory,
              ),
              if (local)
                TextLinkButton(
                  label: t('Görevi sil', 'Remove assignment'),
                  color: c.error,
                  onPressed: widget.busy || widget.runs.any((r) => r.running)
                      ? null
                      : widget.onRemove,
                ),
            ],
          ),
        ],
      ),
    );
  }
}
