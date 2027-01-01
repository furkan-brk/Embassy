// What the node answered, as readable rows instead of raw JSON: scalar fields
// become label/value lines, lists become one short entry per item.
import 'package:agent_tale_core/agent_tale_core.dart';
import 'package:flutter/material.dart';

import '../delivery/node_delivery_widgets.dart';
import '../delivery/node_report_table.dart';
import '../shell/node_role_labels.dart';
import 'node_chat_editor.dart';

final _labels = <String, String Function(AppLocalizations)>{
  'status': (l) => l.embassyAgrFilterStatus,
  'state': (l) => l.embassyAgrColState,
  'id': (l) => l.embassyChatResultID,
  'reportId': (l) => l.embassyAppSignReport,
  'envelopeId': (l) => l.embassyChatResultEnvelope,
  'agreementId': (l) => l.embassyAgrDetailTitle,
  'assignmentId': (l) => l.embassyChatResultAssignment,
  'agentId': (l) => l.embassyChatResultAgent,
  'jobId': (l) => l.embassyJobsBoardJob,
  'peer': (l) => l.embassyChatResultPeer,
  'peerWallet': (l) => l.embassyChatResultPeer,
  'wallet': (l) => l.embassyProfileWallet,
  'address': (l) => l.embassyChatResultAddress,
  'sender': (l) => l.embassyLoreSender,
  'endpoint': (l) => l.embassyChatResultEndpoint,
  'templateId': (l) => l.embassyTplId,
  'name': (l) => l.embassyTplName,
  'title': (l) => l.embassyChatResultTitle,
  'tool': (l) => l.embassyToolLabel,
  'tools': (l) => l.embassyScopeLabel,
  'model': (l) => l.embassyRunModel,
  'provider': (l) => l.embassyAgrSignProvider,
  'format': (l) => l.embassyTplFormat,
  'direction': (l) => l.embassyToolLinksDirection,
  'attempts': (l) => l.embassyDeliveryPathAttempts,
  'maxAttempts': (l) => l.embassyChatResultMaxAttempts,
  'lastError': (l) => l.embassyChatResultLastError,
  'failureReason': (l) => l.embassyChatResultFailureReason,
  'reason': (l) => l.embassyAppSignReason,
  'decision': (l) => l.embassyAgrDecide,
  'total': (l) => l.embassyChatResultTotal,
  'count': (l) => l.embassyChatResultCount,
  'version': (l) => l.embassyChatResultVersion,
  'createdAt': (l) => l.embassyChatResultCreated,
  'startedAt': (l) => l.embassyChatResultStarted,
  'finishedAt': (l) => l.embassyChatResultFinished,
  'receivedAt': (l) => l.embassyJobStateReceived,
  'checkedAt': (l) => l.embassyChatResultChecked,
  'nextAttemptAt': (l) => l.embassyChatResultNextAttempt,
  'validUntil': (l) => l.embassyAgrSignValidUntil,
  'timestamp': (l) => l.embassyChatResultTime,
  'ts': (l) => l.embassyChatResultTime,
  'actor': (l) => l.embassyChatResultActor,
  'eventType': (l) => l.embassyAuditDetailEvent,
  'accept': (l) => l.embassyChatResultAccept,
  'approve': (l) => l.embassyChatResultApprove,
  'enabled': (l) => l.embassyToolEnabled,
  'dryRun': (l) => l.embassyChatResultDryRun,
  'cron': (l) => l.embassyAgrSchedule,
  'db': (l) => l.embassyHealthDb,
  'rpc': (l) => l.embassyChatResultChainRPC,
  'llm': (l) => l.embassyHealthLlm,
  'peers': (l) => l.embassyTopologyPanelsPeerNodes,
  'terms': (l) => l.embassyChatResultTerms,
  'callsPerHour': (l) => l.embassyChatResultCallsPerHour,
};

final _values = <String, String Function(AppLocalizations)>{
  'ok': (l) => l.embassyChatResultOK,
  'degraded': (l) => l.embassyChatResultDegraded,
  'down': (l) => l.embassyChatResultDown,
  'disabled': (l) => l.embassyToolDisabled,
  'active': (l) => l.embassyAgrStatusActive,
  'pending': (l) => l.embassyPeerTrustPending,
  'pending_approval': (l) => l.embassyJobsBoardAwaitingApproval,
  'waiting_approval': (l) => l.embassyJobsBoardAwaitingApproval,
  'approved': (l) => l.embassyRunStateApproved,
  'rejected': (l) => l.embassyJobStateRejected,
  'delivering': (l) => l.embassyOutboxStateDelivering,
  'delivered': (l) => l.embassyRunStateDelivered,
  'dead': (l) => l.embassyNotificationsNotDelivered,
  'verified': (l) => l.embassyInbStateVerified,
  'verified_with_violations': (l) => l.embassyChatResultHasViolations,
  'disputed': (l) => l.embassyChatResultDisputed,
  'success': (l) => l.embassyToolResultOk,
  'completed': (l) => l.embassyJobStateCompleted,
  'failed': (l) => l.embassyJobStateFailed,
  'running': (l) => l.embassyJobStateRunning,
  'expired': (l) => l.embassyJobStateExpired,
  'cancelled': (l) => l.embassyJobStateCancelled,
  'accept': (l) => l.embassyChatResultAccept,
  'approve': (l) => l.embassyApprove,
  'reject': (l) => l.embassyReject,
  'in': (l) => l.embassyLjDirectionIn,
  'out': (l) => l.embassyLjDirectionOut,
  'inbound': (l) => l.embassyLjDirectionIn,
  'outbound': (l) => l.embassyLjDirectionOut,
};

String _camel(String key) => key.replaceAllMapped(
      RegExp('_([a-z])'),
      (m) => m[1]!.toUpperCase(),
    );

String chatFieldLabel(BuildContext context, String key) {
  final known = _labels[_camel(key)];
  if (known != null) return known(context.l10n);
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
  switch (value) {
    case null || '':
      return null;
    case final bool v:
      return v ? context.l10n.embassyYes : context.l10n.embassyNo;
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
      if (known != null) return known(context.l10n);
      return !full && _hex.hasMatch(v) ? shortAddress(v) : v;
    case final List<dynamic> v:
      if (v.isEmpty) return null;
      return v.any((e) => e is Map || e is List)
          ? context.l10n.embassyChatResultCountItems(v.length)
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
        context.l10n.embassyChatResultAndNMore(n),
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
      context.l10n.embassyChatResultNothingFound;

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
