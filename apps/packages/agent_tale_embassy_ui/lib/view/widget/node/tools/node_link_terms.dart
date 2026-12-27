// Terms of a tool link: view and edit.
import 'package:agent_tale_core/agent_tale_core.dart';
import 'package:flutter/material.dart';
import 'package:intl/intl.dart';

import '../../../../model/embassy_models.dart';
import '../../embassy/embassy_shared.dart';

class LinkTermsSummary extends StatelessWidget {
  const LinkTermsSummary(this.terms, {super.key, this.remaining, this.nextAt});
  final LinkTerms terms;
  final int? remaining, nextAt;
  @override
  Widget build(BuildContext context) {
    final until = terms.validUntil;
    final date = DateFormat.yMd(context.l10n.localeName).add_jm();
    return Text(
      [
        context.l10n.embassyUiRollingQuota(terms.callsPerHour),
        if (remaining != null && !terms.expired)
          context.l10n.embassyUiQuotaRemaining(remaining!),
        if (nextAt != null && !terms.expired)
          context.l10n.embassyUiNextSlot(
            date.format(DateTime.fromMillisecondsSinceEpoch(nextAt! * 1000)),
          ),
        terms.expired
            ? context.l10n.embassyJobStateExpired
            : context.l10n.embassyLinkTermsExpires,
        '${date.format(until.toLocal())} (${until.toIso8601String()})',
      ].join(' · '),
      style: context.type.small
          .copyWith(color: terms.expired ? context.colors.error : null),
    );
  }
}

class LinkTermsEditor extends StatefulWidget {
  const LinkTermsEditor({super.key, this.initial, this.required = false});
  final LinkTerms? initial;
  final bool required;
  @override
  State<LinkTermsEditor> createState() => LinkTermsEditorState();
}

class LinkTermsEditorState extends State<LinkTermsEditor> {
  late bool enabled = widget.required;
  late final limit = TextEditingController(
    text: (widget.initial?.callsPerHour ?? 60).toString(),
  );
  late DateTime? expiry = widget.initial?.validUntil.toLocal();
  bool invalid = false;
  @override
  void dispose() {
    limit.dispose();
    super.dispose();
  }

  LinkTerms? get terms {
    final n = int.tryParse(limit.text.trim());
    return !enabled ||
            n == null ||
            n < 1 ||
            n > 9007199254740991 ||
            expiry == null ||
            !expiry!.isAfter(DateTime.now())
        ? null
        : LinkTerms(n, expiry!.toUtc());
  }

  bool validate() {
    setState(() => invalid = enabled && terms == null);
    return !invalid;
  }

  Future<void> pick() async {
    final now = DateTime.now();
    final date = await showDatePicker(
      context: context,
      firstDate: now,
      lastDate: DateTime(9999),
      initialDate: expiry?.isAfter(now) == true
          ? expiry
          : now.add(const Duration(days: 30)),
    );
    if (date == null || !mounted) return;
    final time = await showTimePicker(
      context: context,
      initialTime: TimeOfDay.fromDateTime(expiry ?? now),
    );
    if (time != null && mounted) {
      setState(
        () => expiry =
            DateTime(date.year, date.month, date.day, time.hour, time.minute),
      );
    }
  }

  @override
  Widget build(BuildContext context) {
    return Column(
      crossAxisAlignment: CrossAxisAlignment.stretch,
      children: [
        if (!widget.required)
          SwitchListTile(
            contentPadding: EdgeInsets.zero,
            title: Text(context.l10n.embassyLinkTermsQuotaAndExpiry),
            value: enabled,
            onChanged: (v) => setState(() => enabled = v),
          ),
        if (enabled) ...[
          EmbassyField(
            controller: limit,
            label:
                context.l10n.embassyLinkTermsMaximumAcceptedJobsInARollingHour,
          ),
          Padding(
            padding: const EdgeInsets.symmetric(vertical: AppSpacing.x8),
            child: TextLinkButton(
              icon: LineIconGlyph.clock,
              label: expiry == null
                  ? context.l10n.embassyLinkTermsChooseExpiryDateAndTime
                  : '${DateFormat.yMd(context.l10n.localeName).add_jm().format(expiry!)} · ${expiry!.toUtc().toIso8601String()}',
              onPressed: pick,
            ),
          ),
          if (invalid)
            InlineNote(
              context.l10n.embassyLinkTermsEnterAPositiveQuotaAndAFutureDate,
              tone: NoteTone.warn,
            ),
        ],
      ],
    );
  }
}
