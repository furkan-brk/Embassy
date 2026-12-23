// What the node answered, as readable rows instead of raw JSON: scalar fields
// become label/value lines, lists become one short entry per item.
import 'package:agent_tale_core/agent_tale_core.dart';
import 'package:flutter/material.dart';

import 'node_chat_editor.dart';
import 'node_delivery_widgets.dart';
import 'node_link_terms.dart';
import 'node_report_table.dart';
import 'node_role_labels.dart';

const _labels = {
  'status': ('Durum', 'Status'),
  'state': ('Durum', 'State'),
  'id': ('Kimlik', 'ID'),
  'reportId': ('Rapor', 'Report'),
  'envelopeId': ('İleti', 'Envelope'),
  'agreementId': ('Anlaşma', 'Agreement'),
  'assignmentId': ('Atama', 'Assignment'),
  'agentId': ('Ajan', 'Agent'),
  'jobId': ('İş', 'Job'),
  'peer': ('Kurum', 'Peer'),
  'peerWallet': ('Kurum', 'Peer'),
  'wallet': ('Cüzdan', 'Wallet'),
  'address': ('Adres', 'Address'),
  'sender': ('Gönderen', 'Sender'),
  'endpoint': ('Bağlantı adresi', 'Endpoint'),
  'name': ('Ad', 'Name'),
  'title': ('Başlık', 'Title'),
  'tool': ('Araç', 'Tool'),
  'tools': ('Araçlar', 'Tools'),
  'model': ('Model', 'Model'),
  'provider': ('Sağlayıcı', 'Provider'),
  'format': ('Biçim', 'Format'),
  'direction': ('Yön', 'Direction'),
  'attempts': ('Deneme', 'Attempts'),
  'maxAttempts': ('En fazla deneme', 'Max attempts'),
  'lastError': ('Son hata', 'Last error'),
  'failureReason': ('Hata nedeni', 'Failure reason'),
  'reason': ('Gerekçe', 'Reason'),
  'decision': ('Karar', 'Decision'),
  'total': ('Toplam', 'Total'),
  'count': ('Adet', 'Count'),
  'version': ('Sürüm', 'Version'),
  'createdAt': ('Oluşturuldu', 'Created'),
  'startedAt': ('Başladı', 'Started'),
  'finishedAt': ('Bitti', 'Finished'),
  'receivedAt': ('Alındı', 'Received'),
  'checkedAt': ('Denetlendi', 'Checked'),
  'nextAttemptAt': ('Sonraki deneme', 'Next attempt'),
  'validUntil': ('Geçerlilik sonu', 'Valid until'),
  'timestamp': ('Zaman', 'Time'),
  'ts': ('Zaman', 'Time'),
  'actor': ('Yapan', 'Actor'),
  'eventType': ('Olay', 'Event'),
  'accept': ('Kabul', 'Accept'),
  'approve': ('Onay', 'Approve'),
  'enabled': ('Açık', 'Enabled'),
  'dryRun': ('Deneme çalıştırması', 'Dry run'),
  'cron': ('Zamanlama', 'Schedule'),
  'db': ('Veritabanı', 'Database'),
  'rpc': ('Zincir bağlantısı', 'Chain RPC'),
  'llm': ('Dil modeli', 'Language model'),
  'peers': ('Eş düğümler', 'Peer nodes'),
  'terms': ('Şartlar', 'Terms'),
  'callsPerHour': ('Saatlik çağrı', 'Calls per hour'),
};

const _values = {
  'ok': ('Sorunsuz', 'OK'),
  'degraded': ('Kısmen çalışıyor', 'Degraded'),
  'down': ('Çalışmıyor', 'Down'),
  'disabled': ('Kapalı', 'Disabled'),
  'active': ('Etkin', 'Active'),
  'pending': ('Bekliyor', 'Pending'),
  'pending_approval': ('Onay bekliyor', 'Awaiting approval'),
  'waiting_approval': ('Onay bekliyor', 'Awaiting approval'),
  'approved': ('Onaylandı', 'Approved'),
  'rejected': ('Reddedildi', 'Rejected'),
  'delivering': ('Gönderiliyor', 'Delivering'),
  'delivered': ('Teslim edildi', 'Delivered'),
  'dead': ('Teslim edilemedi', 'Not delivered'),
  'verified': ('Doğrulandı', 'Verified'),
  'verified_with_violations': ('İhlal var', 'Has violations'),
  'disputed': ('İtiraz edildi', 'Disputed'),
  'success': ('Başarılı', 'Succeeded'),
  'completed': ('Tamamlandı', 'Completed'),
  'failed': ('Başarısız', 'Failed'),
  'running': ('Çalışıyor', 'Running'),
  'expired': ('Süresi doldu', 'Expired'),
  'cancelled': ('İptal edildi', 'Cancelled'),
  'accept': ('Kabul', 'Accept'),
  'approve': ('Onayla', 'Approve'),
  'reject': ('Reddet', 'Reject'),
  'in': ('Gelen', 'Inbound'),
  'out': ('Giden', 'Outbound'),
  'inbound': ('Gelen', 'Inbound'),
  'outbound': ('Giden', 'Outbound'),
};

String _camel(String key) => key.replaceAllMapped(
      RegExp('_([a-z])'),
      (m) => m[1]!.toUpperCase(),
    );

String chatFieldLabel(BuildContext context, String key) {
  final known = _labels[_camel(key)];
  if (known != null) return embassyText(context, known.$1, known.$2);
  final words = key
      .replaceAll('_', ' ')
      .replaceAllMapped(RegExp('([a-z0-9])([A-Z])'), (m) => '${m[1]} ${m[2]}')
      .toLowerCase();
  return words.isEmpty ? key : words[0].toUpperCase() + words.substring(1);
}

final _timeKey = RegExp(r'(At|Until|timestamp|ts)$');
final _hex = RegExp(r'^0x[0-9a-fA-F]{16,}$');

/// A field worth a line of text; null for empty values. [full] keeps ids and
/// addresses whole, for something the user is about to approve.
String? chatFieldValue(
  BuildContext context,
  String key,
  Object? value, {
  bool full = false,
}) {
  String t(String tr, String en) => embassyText(context, tr, en);
  switch (value) {
    case null || '':
      return null;
    case final bool v:
      return v ? t('Evet', 'Yes') : t('Hayır', 'No');
    case final num v when _timeKey.hasMatch(_camel(key)):
      if (v <= 0) return null;
      return deliveryTime(
        context,
        DateTime.fromMillisecondsSinceEpoch(
          v < 100000000000 ? v.toInt() * 1000 : v.toInt(),
        ),
        full: true,
      );
    case final String v:
      if (_timeKey.hasMatch(_camel(key))) {
        final time = DateTime.tryParse(v);
        if (time != null) {
          return time.year <= 1970
              ? null
              : deliveryTime(context, time, full: true);
        }
      }
      final known = full ? null : _values[v];
      if (known != null) return t(known.$1, known.$2);
      return !full && _hex.hasMatch(v) ? shortAddress(v) : v;
    case final List<dynamic> v:
      if (v.isEmpty) return null;
      return v.any((e) => e is Map || e is List)
          ? t('${v.length} kayıt', '${v.length} items')
          : v.join(', ');
    default:
      return '$value';
  }
}

/// Label/value lines of one object; nested objects are indented below their
/// name. [full] shows every field and whole values.
class NodeChatFields extends StatelessWidget {
  const NodeChatFields(this.data, {super.key, this.full = false});
  final Map<dynamic, dynamic> data;
  final bool full;

  static const _max = 8;

  @override
  Widget build(BuildContext context) {
    final lines = <Widget>[];
    void add(Map<dynamic, dynamic> map, double indent) {
      for (final e in map.entries) {
        final key = '${e.key}';
        final value = e.value;
        final nested = value is Map
            ? [value]
            : full && value is List && value.any((v) => v is Map)
                ? value.whereType<Map<dynamic, dynamic>>().toList()
                : const <Map<dynamic, dynamic>>[];
        if (nested.isNotEmpty) {
          for (final child in nested) {
            if (child.isEmpty) continue;
            lines.add(
              Padding(
                padding: EdgeInsets.only(left: indent, top: AppSpacing.x8),
                child: Text(
                  chatFieldLabel(context, key),
                  style: context.type.small,
                ),
              ),
            );
            add(child, indent + AppSpacing.x12);
          }
          continue;
        }
        final text = chatFieldValue(context, key, value, full: full);
        if (text != null) lines.add(_line(context, key, text, indent));
      }
    }

    add(data, 0);
    final shown = full ? lines : lines.take(_max).toList();
    return Column(
      crossAxisAlignment: CrossAxisAlignment.stretch,
      children: [
        ...shown,
        if (lines.length > shown.length)
          _more(context, lines.length - shown.length),
      ],
    );
  }

  Widget _line(BuildContext context, String key, String text, double indent) =>
      Padding(
        padding: EdgeInsets.only(left: indent, top: AppSpacing.x8),
        child: Row(
          crossAxisAlignment: CrossAxisAlignment.start,
          children: [
            Expanded(
              flex: 2,
              child: Text(
                chatFieldLabel(context, key),
                style: context.type.small,
              ),
            ),
            const Gap(AppSpacing.x12),
            Expanded(
              flex: 3,
              child: SelectableText(
                text,
                style: context.type.small.copyWith(color: context.colors.textH),
              ),
            ),
          ],
        ),
      );
}

Widget _more(BuildContext context, int n) => Padding(
      padding: const EdgeInsets.only(top: AppSpacing.x8),
      child: Text(
        embassyText(context, 've $n tane daha', 'and $n more'),
        style: context.type.small,
      ),
    );

class NodeChatResult extends StatelessWidget {
  const NodeChatResult({super.key, required this.name, required this.data});
  final String name;
  final Object? data;

  static const _maxItems = 6;

  @override
  Widget build(BuildContext context) => Padding(
        padding: const EdgeInsets.only(top: AppSpacing.x12),
        child: Column(
          crossAxisAlignment: CrossAxisAlignment.stretch,
          children: [
            Text(
              chatLabel(context, name),
              style: context.type.body.copyWith(
                color: context.colors.textH,
                fontWeight: FontWeight.w600,
              ),
            ),
            _content(context),
          ],
        ),
      );

  Widget _content(BuildContext context) {
    final value = data;
    if (value is String) {
      final table =
          ReportTable.parse(value, '') ?? ReportTable.parse(value, 'csv');
      return Padding(
        padding: const EdgeInsets.only(top: AppSpacing.x8),
        child: table != null
            ? NodeReportTable(table, pageSize: 10)
            : SelectableText(value, style: context.type.monoSmall),
      );
    }
    if (value is List) return _items(context, value);
    if (value is! Map) {
      return Text(
        value == null ? _none(context) : '$value',
        style: context.type.small,
      );
    }
    // {"envelopes": [...], "total": 3} is a list with a wrapper.
    final lists = [
      for (final e in value.entries)
        if (e.value is List && (e.value as List).every((v) => v is Map))
          e.value as List<dynamic>,
    ];
    final flat = value.values.every((v) => v is List || v is num || v == null);
    if (lists.length == 1 && flat) return _items(context, lists.single);
    return NodeChatFields(value);
  }

  String _none(BuildContext context) =>
      embassyText(context, 'Kayıt yok.', 'Nothing found.');

  Widget _items(BuildContext context, List<dynamic> items) {
    if (items.isEmpty) {
      return Padding(
        padding: const EdgeInsets.only(top: AppSpacing.x4),
        child: Text(_none(context), style: context.type.small),
      );
    }
    return Column(
      crossAxisAlignment: CrossAxisAlignment.stretch,
      children: [
        const Gap(AppSpacing.x6),
        for (final item in items.take(_maxItems))
          DecoratedBox(
            decoration: BoxDecoration(
              border: Border(top: BorderSide(color: context.colors.hairline)),
            ),
            child: Padding(
              padding: const EdgeInsets.symmetric(vertical: AppSpacing.x8),
              child: item is Map
                  ? _item(context, item)
                  : Text(item.toString(), style: context.type.body),
            ),
          ),
        if (items.length > _maxItems) _more(context, items.length - _maxItems),
      ],
    );
  }

  static const _titleKeys = [
    'title', 'name', 'summary', 'toolName', 'tool', 'eventType',
    'event_type', //
    'reportId', 'envelopeId', 'agreementId', 'peerWallet', 'peer', 'wallet',
    'id',
  ];
  static const _stateKeys = ['state', 'status', 'decision'];
  static const _timeKeys = [
    'receivedAt', 'finishedAt', 'startedAt', 'createdAt', 'created_at', //
    'timestamp', 'ts',
  ];

  Widget _item(BuildContext context, Map<dynamic, dynamic> item) {
    String? pick(List<String> keys) {
      for (final key in keys) {
        final text = chatFieldValue(context, key, item[key]);
        if (text != null) return text;
      }
      return null;
    }

    final title = pick(_titleKeys);
    if (title == null) return NodeChatFields(item);
    final sub = [pick(_stateKeys), pick(_timeKeys)].nonNulls.join(' · ');
    return Column(
      crossAxisAlignment: CrossAxisAlignment.start,
      children: [
        Text(title, style: context.type.body),
        if (sub.isNotEmpty) Text(sub, style: context.type.small),
      ],
    );
  }
}
