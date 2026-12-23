import 'dart:convert';

import 'package:agent_tale_core/agent_tale_core.dart';
import 'package:flutter/material.dart';

import 'node_chat_actions.dart';
import 'node_design.dart';
import 'node_link_terms.dart';

const _queries = {
  'health': ('Düğüm sağlığı', 'Health'),
  'identity': ('Düğüm kimliği', 'Identity'),
  'overview': ('Genel bakış', 'Overview'),
  'settings': ('Ayarlar', 'Settings'),
  'officers': ('Yetkili listesi', 'Officers'),
  'tools': ('Araçlar', 'Tools'),
  'peers': ('Eşleşmeler', 'Peers'),
  'directory': ('Kurum dizini', 'Directory'),
  'links': ('Bağlantılar', 'Links'),
  'capabilities': ('Yetenekler', 'Capabilities'),
  'jobs': ('İşler', 'Jobs'),
  'pendingJobs': ('Bekleyen işler', 'Pending Jobs'),
  'job': ('İş ayrıntıları', 'Job'),
  'policies': ('Politikalar', 'Policies'),
  'templates': ('Şablonlar', 'Templates'),
  'versions': ('Şablon sürümleri', 'Versions'),
  'workspace': ('Şablon taslakları', 'Workspace'),
  'agreements': ('Anlaşmalar', 'Agreements'),
  'agreement': ('Anlaşma ayrıntıları', 'Agreement'),
  'assignments': ('Atamalar', 'Assignments'),
  'runs': ('Çalıştırmalar', 'Runs'),
  'run': ('Çalıştırma ayrıntıları', 'Run'),
  'approvals': ('Onaylar', 'Approvals'),
  'approval': ('Onay ayrıntıları', 'Approval'),
  'outbox': ('Teslimat kuyruğu', 'Outbox'),
  'inbound': ('Gelen raporlar', 'Inbound'),
  'report': ('Rapor ayrıntıları', 'Report'),
  'previewReport': ('Rapor önizlemesi', 'Report preview'),
  'searchLore': ('Lore’da ara', 'Search Lore'),
  'audit': ('Denetim kayıtları', 'Audit'),
  'devices': ('Cihazlar', 'Devices'),
  'verifyAudit': ('Denetimi doğrula', 'Verify Audit'),
};

String chatLabel(BuildContext context, String name) {
  final labels = nodeActionLabels[name] ?? _queries[name];
  return labels == null ? name : embassyText(context, labels.$1, labels.$2);
}

// Both manual edits and model proposals return to the same gateway validator.
Future<NodeChatAction?> editChatStep(
  BuildContext context,
  Map<String, dynamic> catalog, {
  NodeChatAction? step,
  bool onlyChanges = false,
}) async {
  String t(String tr, String en) => embassyText(context, tr, en);
  final name = step?.name ??
      await showNodeModalDialog<String>(
        context,
        title: t('İşlem seç', 'Choose an action'),
        builder: (inner) => Column(
          crossAxisAlignment: CrossAxisAlignment.stretch,
          children: [
            for (final changes in [false, true])
              if (changes || !onlyChanges) ...[
                Text(
                  changes
                      ? t('Onay gerektirir', 'Requires review')
                      : t('Sorgular', 'Queries'),
                  style: inner.type.label,
                ),
                for (final key in (catalog.keys.toList()..sort()))
                  if ((changes ? nodeActionLabels : _queries)
                          .containsKey(key) &&
                      catalog[key]['preview'] == changes)
                    Align(
                      alignment: Alignment.centerLeft,
                      child: TextLinkButton(
                        label: chatLabel(inner, key),
                        onPressed: () => Navigator.pop(inner, key),
                      ),
                    ),
              ],
          ],
        ),
      );
  if (!context.mounted || name == null || !catalog.containsKey(name)) {
    return null;
  }
  final fields = (catalog[name]['fields'] as String)
      .split(' ')
      .where((e) => e.isNotEmpty)
      .toList();
  if (fields.isEmpty) return NodeChatAction(name, {});
  return showNodeModalDialog<NodeChatAction>(
    context,
    title: chatLabel(context, name),
    builder: (_) => _Fields(name, fields, step?.args ?? {}),
  );
}

class _Fields extends StatefulWidget {
  const _Fields(this.name, this.fields, this.args);
  final String name;
  final List<String> fields;
  final Map<String, dynamic> args;
  @override
  State<_Fields> createState() => _FieldsState();
}

class _FieldsState extends State<_Fields> {
  late final values = {
    for (final e in widget.args.entries)
      e.key: e.value is String ? e.value as String : jsonEncode(e.value),
  };
  String? invalid;
  String t(String tr, String en) => embassyText(context, tr, en);
  String keyOf(String spec) => spec.split(':').first.replaceAll('?', '');
  String kindOf(String spec) =>
      spec.contains(':') ? spec.split(':').last.replaceAll('?', '') : '';
  String hint(String spec) => switch (kindOf(spec)) {
        'b' => 'true / false',
        'i' =>
          keyOf(spec) == 'validUntil' ? 'Unix (UTC)' : t('Tam sayı', 'Integer'),
        'l' => t('Virgülle ayırın', 'Comma separated'),
        'm' => 'JSON {…}',
        'any' => 'JSON',
        final kind => kind.replaceAll(',', ' / '),
      };
  void submit() {
    final args = <String, dynamic>{};
    for (final spec in widget.fields) {
      final key = keyOf(spec);
      final raw = values[key]?.trim() ?? '';
      if (raw.isEmpty && spec.endsWith('?')) continue;
      try {
        final kind = kindOf(spec);
        if (raw.isEmpty) throw const FormatException();
        args[key] = switch (kind) {
          'b' => bool.parse(raw),
          'i' => int.parse(raw),
          'l' => raw.startsWith('[')
              ? jsonDecode(raw)
              : raw.split(',').map((s) => s.trim()).toList(),
          'm' || 'any' => jsonDecode(raw),
          '' => raw,
          _ =>
            kind.split(',').contains(raw) ? raw : throw const FormatException(),
        };
      } catch (_) {
        setState(() => invalid = key);
        return;
      }
    }
    Navigator.pop(context, NodeChatAction(widget.name, args));
  }

  @override
  Widget build(BuildContext context) => Column(
        crossAxisAlignment: CrossAxisAlignment.stretch,
        children: [
          Text(
            t(
              'Yıldızlı alanlar zorunludur. Gizli bilgi girmeyin.',
              'Starred fields are required. Do not enter secrets.',
            ),
            style: context.type.small,
          ),
          for (final spec in widget.fields) ...[
            const Gap(AppSpacing.x12),
            AppTextField(
              label: '${keyOf(spec)}${spec.endsWith('?') ? '' : ' *'}',
              hint: hint(spec),
              initialValue: values[keyOf(spec)],
              onChanged: (v) => values[keyOf(spec)] = v,
              maxLines: kindOf(spec) == 'm' ? 4 : 1,
              errorText: invalid == keyOf(spec)
                  ? t('Değeri kontrol edin', 'Check this value')
                  : null,
            ),
          ],
          const Gap(AppSpacing.x16),
          PrimaryButton(
            label: nodeActionLabels.containsKey(widget.name)
                ? t('Özeti göster', 'Review')
                : t('Sorgula', 'Query'),
            onPressed: submit,
          ),
        ],
      );
}
