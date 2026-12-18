import 'package:agent_tale_core/agent_tale_core.dart';
import 'package:flutter/material.dart';
import '../../../model/embassy_models.dart';
import '../embassy/embassy_shared.dart';

String embassyText(BuildContext context, String tr, String en) =>
    Localizations.localeOf(context).languageCode == 'tr' ? tr : en;

class LinkTermsSummary extends StatelessWidget {
  const LinkTermsSummary(this.terms, {super.key, this.remaining, this.nextAt});
  final LinkTerms terms;
  final int? remaining, nextAt;
  @override
  Widget build(BuildContext context) {
    String t(String tr, String en) => embassyText(context, tr, en);
    final until = terms.validUntil;
    return Text(
      [
        '${terms.callsPerHour} ${t("iş / son 60 dk", "jobs / rolling hour")}',
        if (remaining != null && !terms.expired)
          '${t("Kalan", "Remaining")} $remaining',
        if (nextAt != null && !terms.expired)
          '${t("Sonraki hak", "Next slot")} ${DateTime.fromMillisecondsSinceEpoch(nextAt! * 1000)}',
        terms.expired ? t("Süresi doldu", "Expired") : t("Bitiş", "Expires"),
        '${until.toLocal()} (${until.toIso8601String()})',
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
    String t(String tr, String en) => embassyText(context, tr, en);
    return Column(
      crossAxisAlignment: CrossAxisAlignment.stretch,
      children: [
        if (!widget.required)
          SwitchListTile(
            contentPadding: EdgeInsets.zero,
            title: Text(t('Kota ve bitiş tarihi', 'Quota and expiry')),
            value: enabled,
            onChanged: (v) => setState(() => enabled = v),
          ),
        if (enabled) ...[
          EmbassyField(
            controller: limit,
            label: t(
              'Son 60 dakikada kabul edilebilecek iş sayısı',
              'Maximum accepted jobs in a rolling hour',
            ),
          ),
          TextButton.icon(
            icon: const LineIcon(LineIconGlyph.clock),
            label: Text(
              expiry == null
                  ? t(
                      'Bitiş tarihini ve saatini seçin',
                      'Choose expiry date and time',
                    )
                  : '$expiry · ${expiry!.toUtc().toIso8601String()}',
            ),
            onPressed: pick,
          ),
          if (invalid)
            InlineNote(
              t(
                'Pozitif bir kota ve ileri bir tarih girin.',
                'Enter a positive quota and a future date.',
              ),
              tone: NoteTone.warn,
            ),
        ],
      ],
    );
  }
}
