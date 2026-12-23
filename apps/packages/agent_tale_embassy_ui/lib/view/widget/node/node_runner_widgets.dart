// Agent runner pieces of the Jobs page (F-UI-12): one bound assignment as a
// row, with its frozen prompt, execution limits and extra actions on demand.
import 'package:agent_tale_core/agent_tale_core.dart';
import 'package:flutter/material.dart';

import '../../../model/node/node_run_models.dart';
import 'node_design.dart';
import 'node_link_terms.dart';
import 'node_names.dart';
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

/// One bound assignment (an agent on an agreement) as a row. The frozen
/// prompt, limits, dry run and history open under "Details".
class NodeAssignmentRow extends StatefulWidget {
  const NodeAssignmentRow({
    super.key,
    required this.assignment,
    required this.running,
    required this.onHistory,
    required this.onDryRun,
    required this.onRun,
    this.verdict,
    this.initiallyOpen = false,
  });

  final Map<String, dynamic> assignment;
  final bool running;
  final VoidCallback onHistory;
  final VoidCallback onDryRun;
  final VoidCallback onRun;
  final NodeBindResult? verdict;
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
    final enabled = a['enabled'] == true;
    final schedule = (a['schedule'] ?? '').toString().trim();
    final agreement = (a['agreement_id'] ?? '').toString();
    final title = (a['agent_title'] ?? '').toString();
    final names = NodeNames.of(context);
    final template = names.template(agreementId: agreement);
    final org = names.organisation(agreement);

    return Column(
      crossAxisAlignment: CrossAxisAlignment.stretch,
      children: [
        ListRow(
          adaptiveTrailing: true,
          title: title.isEmpty ? t('Görev', 'Assignment') : title,
          subtitle: [
            schedule.isEmpty
                ? t('Elle tetiklenir', 'Manual trigger')
                : nodeScheduleText(context, schedule),
            if (template.isNotEmpty) template,
            if (org.isNotEmpty) org,
            if (template.isEmpty && org.isEmpty && agreement.isNotEmpty)
              '${t('Anlaşma', 'Agreement')} ${shortAddress(agreement)}',
          ].join(' · '),
          trailing: Wrap(
            spacing: AppSpacing.x8,
            runSpacing: AppSpacing.x8,
            crossAxisAlignment: WrapCrossAlignment.center,
            children: [
              NodeStatusLabel(
                label:
                    enabled ? t('Etkin', 'Enabled') : t('Kapalı', 'Disabled'),
                color: enabled ? c.success : c.textM,
                icon: enabled ? LineIconGlyph.checkCircle : null,
              ),
              Semantics(
                expanded: _open,
                child: TextLinkButton(
                  label: _open
                      ? t('Ayrıntıları gizle', 'Hide details')
                      : t('Ayrıntılar', 'Details'),
                  onPressed: () => setState(() => _open = !_open),
                ),
              ),
              PrimaryButton(
                label: t('Şimdi çalıştır', 'Run now'),
                icon: LineIconGlyph.play,
                onPressed: widget.running || !enabled ? null : widget.onRun,
              ),
            ],
          ),
        ),
        if (_open) _details(context, agreement),
        if (widget.verdict != null) NodeDryRunVerdict(result: widget.verdict!),
      ],
    );
  }

  Widget _details(BuildContext context, String agreement) {
    final c = context.colors;
    String t(String tr, String en) => embassyText(context, tr, en);
    final a = widget.assignment;
    final local = a['local'] == true;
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
                Text(
                  context.l10n
                      .embassyRunAssignment(int.tryParse('${a['id']}') ?? 0),
                ),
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
              if (local)
                SecondaryButton(
                  label: t('Deneme çalıştırması', 'Dry run'),
                  onPressed: widget.running ? null : widget.onDryRun,
                ),
              TextLinkButton(
                label: t('Bu görevin geçmişi', 'This assignment’s runs'),
                onPressed: widget.onHistory,
              ),
            ],
          ),
        ],
      ),
    );
  }
}
