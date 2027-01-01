// The audit page's filters: what is typed, what is applied, and the fields.
import 'package:agent_tale_core/agent_tale_core.dart';
import 'package:flutter/material.dart';

import '../../../../model/node/node_ops_models.dart';
import '../common/node_table.dart';
import 'node_audit_list.dart';

/// What the audit list and its export are narrowed to. [range] is empty for
/// all time, `1`, `7` or `30` days, or [kAuditCustomRange] for [from]–[to].
typedef NodeAuditFilters = ({
  String search,
  String type,
  String actor,
  String range,
  String from,
  String to,
});

const NodeAuditFilters kNoAuditFilters = (
  search: '',
  type: '',
  actor: '',
  range: '',
  from: '',
  to: '',
);
const kAuditCustomRange = 'custom';

/// The dates of [f] as the node reads them, or null when one is malformed.
(String, String)? nodeAuditDates(NodeAuditFilters f, {DateTime? now}) {
  if (f.range == kAuditCustomRange) {
    final from = normalizeAuditDateFilter(f.from, endOfDay: false);
    final to = normalizeAuditDateFilter(f.to, endOfDay: true);
    return from == null || to == null ? null : (from, to);
  }
  final days = int.tryParse(f.range);
  if (days == null) return ('', '');
  final today = now ?? DateTime.now();
  final start = DateTime(today.year, today.month, today.day - days + 1);
  return (start.toUtc().toIso8601String(), '');
}

/// True when the custom range ends before it starts.
bool nodeAuditReversed(NodeAuditFilters f) {
  final dates = nodeAuditDates(f);
  if (dates == null || dates.$1.isEmpty || dates.$2.isEmpty) return false;
  int millis(String s) =>
      int.tryParse(s) ?? DateTime.parse(s).millisecondsSinceEpoch;
  return millis(dates.$1) > millis(dates.$2);
}

/// One spelling for the Turkish and English i, upper and lower case.
String _fold(String s) => s
    .replaceAll('İ', 'i')
    .replaceAll('I', 'i')
    .replaceAll('ı', 'i')
    .toLowerCase();

/// Events whose readable name contains [search]; the node knows the codes only.
List<String> nodeAuditSearchTypes(AppLocalizations l, String search) {
  final text = _fold(search.trim());
  if (text.isEmpty) return const [];
  return [
    for (final e in nodeAuditLabels(l).entries)
      if (_fold(e.value).contains(text) ||
          (e.key == 'HEALTH_ALERT' &&
              _fold(l.embassyAuditHealthResolved).contains(text)))
        e.key,
  ];
}

/// The filters as they are being edited.
class NodeAuditDraft extends ChangeNotifier {
  NodeAuditDraft() {
    for (final field in _fields) {
      field.addListener(_changed);
    }
  }

  final search = TextEditingController();
  final actor = TextEditingController();
  final from = TextEditingController();
  final to = TextEditingController();
  late final _fields = [search, actor, from, to];
  String _type = '';
  String _range = '';
  NodeAuditFilters _last = kNoAuditFilters;

  /// Set when Apply met a date it cannot read; editing clears it.
  bool invalidDate = false;

  String get type => _type;
  set type(String v) {
    _type = v;
    _changed();
  }

  String get range => _range;
  set range(String v) {
    _range = v;
    _changed();
  }

  NodeAuditFilters get value => (
        search: search.text.trim(),
        type: _type,
        actor: actor.text.trim(),
        range: _range,
        // Dates of a range that is not chosen change nothing.
        from: _range == kAuditCustomRange ? from.text.trim() : '',
        to: _range == kAuditCustomRange ? to.text.trim() : '',
      );

  set value(NodeAuditFilters v) {
    _type = v.type;
    _range = v.range;
    search.text = v.search;
    actor.text = v.actor;
    from.text = v.from;
    to.text = v.to;
    _changed();
  }

  void refuseDate() {
    invalidDate = true;
    notifyListeners();
  }

  // A text field also reports cursor moves.
  void _changed() {
    if (value == _last) return;
    _last = value;
    invalidDate = false;
    notifyListeners();
  }

  @override
  void dispose() {
    for (final field in _fields) {
      field.dispose();
    }
    super.dispose();
  }
}

/// Event, actor and date, in one row with [action] when [wide], else stacked.
class NodeAuditFilterFields extends StatelessWidget {
  const NodeAuditFilterFields({
    super.key,
    required this.draft,
    required this.onSubmit,
    this.wide = false,
    this.action,
  });
  final NodeAuditDraft draft;
  final VoidCallback onSubmit;
  final bool wide;
  final Widget? action;

  Future<void> _pickDate(
    BuildContext context,
    TextEditingController field,
  ) async {
    final date = DateTime.tryParse(field.text.trim()) ?? DateTime.now();
    final picked = await showDatePicker(
      context: context,
      firstDate: DateTime(1),
      lastDate: DateTime(9999, 12, 31),
      initialDate: date.year >= 1 && date.year <= 9999 ? date : null,
      helpText: context.l10n.embassyAuditPickDate,
    );
    if (picked == null || !context.mounted) return;
    field.text = picked.toIso8601String().split('T').first;
  }

  Widget _date(
    BuildContext context,
    String label,
    TextEditingController field,
  ) =>
      NodeLabeledField(
        label: label,
        child: NodeTextField(
          controller: field,
          semanticLabel: label,
          hint: context.l10n.embassyAuditDateHint,
          onSubmitted: (_) => onSubmit(),
          trailing: AppIconButton(
            icon: LineIconGlyph.clock,
            tooltip: '$label · ${context.l10n.embassyAuditPickDate}',
            onPressed: () => _pickDate(context, field),
          ),
        ),
      );

  @override
  Widget build(BuildContext context) => ListenableBuilder(
        listenable: draft,
        builder: (context, _) {
          final l = context.l10n;
          final labels = nodeAuditLabels(l);
          // An event the node no longer writes shares its name with the new
          // one; it stays out of the list.
          final events = [
            for (final e in labels.entries)
              if (e.key != 'RUN_COMPLETED') e,
          ]..sort((a, b) => _fold(a.value).compareTo(_fold(b.value)));
          final event = NodeFilterSelect(
            label: l.embassyAuditType,
            value: draft.type,
            allLabel: l.embassyAuditAllEvents,
            options: {for (final e in events) e.key: e.value},
            onChanged: (v) => draft.type = v,
          );
          final actor = NodeLabeledField(
            label: l.embassyAuditActor,
            child: NodeTextField(
              controller: draft.actor,
              semanticLabel: l.embassyAuditActor,
              hint: l.embassyAuditActorHint,
              onSubmitted: (_) => onSubmit(),
            ),
          );
          final date = NodeFilterSelect(
            label: l.embassyAuditDate,
            value: draft.range,
            allLabel: l.embassyAuditAllTime,
            options: {
              '1': l.embassyAuditToday,
              '7': l.embassyAuditLastDays(7),
              '30': l.embassyAuditLastDays(30),
              kAuditCustomRange: l.embassyAuditCustomRange,
            },
            onChanged: (v) => draft.range = v,
          );
          final custom = draft.range == kAuditCustomRange;
          final from = _date(context, l.embassyAuditFromDate, draft.from);
          final to = _date(context, l.embassyAuditToDate, draft.to);
          final error = draft.invalidDate
              ? l.embassyAuditInvalidDate
              : nodeAuditReversed(draft.value)
                  ? l.embassyAuditRange
                  : '';
          const gap = Gap(AppSpacing.x12);
          return Column(
            crossAxisAlignment: CrossAxisAlignment.stretch,
            mainAxisSize: MainAxisSize.min,
            children: [
              if (wide)
                Row(
                  crossAxisAlignment: CrossAxisAlignment.end,
                  children: [
                    Expanded(flex: 13, child: event),
                    gap,
                    Expanded(flex: 15, child: actor),
                    gap,
                    Expanded(flex: 10, child: date),
                    if (action != null) ...[gap, action!],
                  ],
                )
              else ...[
                event,
                gap,
                actor,
                gap,
                date,
              ],
              if (custom) ...[
                gap,
                if (wide)
                  Row(
                    children: [
                      SizedBox(width: 200, child: from),
                      gap,
                      SizedBox(width: 200, child: to),
                    ],
                  )
                else ...[
                  from,
                  gap,
                  to,
                ],
                if (error.isNotEmpty) ...[
                  const Gap(AppSpacing.x8),
                  InlineNote(error, tone: NoteTone.error),
                ],
              ],
            ],
          );
        },
      );
}
