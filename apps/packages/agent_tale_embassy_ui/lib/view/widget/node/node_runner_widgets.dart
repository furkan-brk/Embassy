// Agent runner pieces of the Runs page (F-UI-12): one bound assignment as a
// section (schedule, agreement, frozen prompt, execution limits, actions) and
// the "Last runs" table. Follows the design's Agent runner page.
import 'package:agent_tale_core/agent_tale_core.dart';
import 'package:flutter/material.dart';

import '../../../model/node/node_run_models.dart';
import 'node_agreement_widgets.dart';
import 'node_design.dart';
import 'node_link_terms.dart';
import 'node_role_labels.dart';
import 'node_run_widgets.dart';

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

/// One bound assignment (an agent on an agreement) as a section.
class NodeAssignmentSection extends StatelessWidget {
  const NodeAssignmentSection({
    super.key,
    required this.assignment,
    required this.running,
    required this.onHistory,
    required this.onDryRun,
    required this.onRun,
    this.verdict,
  });

  final Map<String, dynamic> assignment;
  final bool running;
  final VoidCallback onHistory;
  final VoidCallback onDryRun;
  final VoidCallback onRun;
  final NodeBindResult? verdict;

  @override
  Widget build(BuildContext context) {
    final c = context.colors;
    String t(String tr, String en) => embassyText(context, tr, en);
    final a = assignment;
    final id = a['id'];
    final enabled = a['enabled'] == true;
    final local = a['local'] == true;
    final schedule = (a['schedule'] ?? '').toString().trim();
    final next = _date(a['next_run_at']);
    final last = _date(a['last_run_at']);
    final agreement = (a['agreement_id'] ?? '').toString();
    final format = (a['format'] ?? '').toString();
    final allow = [
      for (final x in (a['allow_list'] as List?) ?? const []) x.toString(),
    ];
    final prompt = (a['prompt'] ?? '').toString();
    final hash = (a['prompt_hash'] ?? '').toString();
    final title = (a['agent_title'] ?? '').toString();
    final until = nodeUntil(context, next);

    return ModuleSection(
      label: '${title.isEmpty ? t('Görev', 'Assignment') : title} · #$id',
      trailing: NodeStatusLabel(
        label: enabled ? t('Etkin', 'Enabled') : t('Kapalı', 'Disabled'),
        color: enabled ? c.success : c.textM,
        icon: enabled ? LineIconGlyph.checkCircle : null,
      ),
      child: Column(
        crossAxisAlignment: CrossAxisAlignment.stretch,
        children: [
          Wrap(
            spacing: AppSpacing.x12,
            runSpacing: AppSpacing.x4,
            crossAxisAlignment: WrapCrossAlignment.center,
            children: [
              if (schedule.isNotEmpty) Text(schedule, style: context.type.mono),
              Text(
                [
                  if (schedule.isEmpty) t('Elle tetiklenir', 'Manual trigger'),
                  if (next != null)
                    '${t('Sonraki', 'Next')} ${nodeDate(context, next)}'
                        '${until == null ? '' : ' · $until'}',
                  if (last != null)
                    '${t('Son', 'Last')} ${nodeDate(context, last)}',
                ].join(' · '),
                style: context.type.small,
              ),
            ],
          ),
          if (agreement.isNotEmpty) ...[
            const Gap(AppSpacing.x4),
            Text(
              [
                '${t('Bağlı anlaşma', 'Bound to')} ${shortAddress(agreement)}',
                if (format.isNotEmpty) format.toUpperCase(),
              ].join(' · '),
              style: context.type.small,
            ),
          ],
          const Gap(AppSpacing.x16),
          Text(
            t('Dondurulmuş istem', 'Frozen system prompt').toUpperCase(),
            style: context.type.label,
          ),
          const Gap(AppSpacing.x8),
          Container(
            constraints: const BoxConstraints(maxHeight: 220),
            padding: const EdgeInsets.all(AppSpacing.x12),
            decoration: BoxDecoration(
              color: c.surface,
              border: Border(left: BorderSide(color: c.border2, width: 2)),
            ),
            child: SingleChildScrollView(
              child: SelectableText(
                prompt.isEmpty ? '—' : prompt,
                style: context.type.monoSmall,
              ),
            ),
          ),
          const Gap(AppSpacing.x16),
          Text(
            t('Çalışma sınırları', 'Execution limits').toUpperCase(),
            style: context.type.label,
          ),
          const Gap(AppSpacing.x4),
          KeyValueList(
            adaptive: true,
            rows: [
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
          if (verdict != null) NodeDryRunVerdict(result: verdict!),
          const Gap(AppSpacing.x12),
          Wrap(
            spacing: AppSpacing.x8,
            runSpacing: AppSpacing.x8,
            crossAxisAlignment: WrapCrossAlignment.center,
            children: [
              PrimaryButton(
                label: t('Şimdi çalıştır', 'Run now'),
                icon: LineIconGlyph.play,
                onPressed: running || !enabled ? null : onRun,
              ),
              if (local)
                SecondaryButton(
                  label: t('Deneme çalıştırması', 'Dry run'),
                  onPressed: running ? null : onDryRun,
                ),
              TextLinkButton(
                label: t('Bu görevin geçmişi', 'This assignment’s runs'),
                onPressed: onHistory,
              ),
            ],
          ),
        ],
      ),
    );
  }
}
