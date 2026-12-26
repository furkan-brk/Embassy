// Readable schedule and duration text for the Jobs pages. The node evaluates
// cron in UTC (embassy/schedule.go), so times are shown in the viewer's zone.
import 'package:agent_tale_core/agent_tale_core.dart';
import 'package:flutter/material.dart';
import 'package:intl/intl.dart';

/// Weekdays named by a cron field (`1`, `1,3`, `1-5`), or null for any other
/// form. 0 is Sunday.
Set<int>? _weekdays(String field) {
  final days = <int>{};
  for (final part in field.split(',')) {
    final m = RegExp(r'^([0-6])(?:-([0-6]))?$').firstMatch(part);
    if (m == null) return null;
    final from = int.parse(m[1]!);
    final to = int.parse(m[2] ?? m[1]!);
    if (to < from) return null;
    for (var d = from; d <= to; d++) {
      days.add(d);
    }
  }
  return days;
}

/// "Her gün 11:00" for `0 8 * * *` in a UTC+3 zone. Daily and weekly forms
/// become a sentence; every other expression stays as written, marked UTC.
/// [offset] is the viewer's zone and defaults to the device's.
String nodeScheduleText(BuildContext context, String cron, {Duration? offset}) {
  final raw = context.l10n.embassyUiUtc(cron);
  final f = cron.trim().split(RegExp(r'\s+'));
  if (f.length != 5 || f[2] != '*' || f[3] != '*') return raw;
  final minute = RegExp(r'^\d+$').hasMatch(f[0]) ? int.parse(f[0]) : 60;
  final hour = RegExp(r'^\d+$').hasMatch(f[1]) ? int.parse(f[1]) : 24;
  if (minute > 59 || hour > 23) return raw;
  final everyDay = f[4] == '*';
  final utcDays = everyDay ? const <int>{} : _weekdays(f[4]);
  if (utcDays == null) return raw;

  final local =
      hour * 60 + minute + (offset ?? DateTime.now().timeZoneOffset).inMinutes;
  final shift = (local / (24 * 60)).floor();
  final inDay = local - shift * 24 * 60;
  final time = TimeOfDay(hour: inDay ~/ 60, minute: inDay % 60).format(context);
  final l = context.l10n;
  if (everyDay || utcDays.length == 7) {
    return l.embassyUiDaily(time);
  }
  final days = {for (final d in utcDays) (d + shift + 7) % 7};
  if (days.length == 5 && !days.contains(0) && !days.contains(6)) {
    return l.embassyUiWeekdays(time);
  }
  // Monday first.
  final sorted = days.toList()
    ..sort((a, b) => ((a + 6) % 7).compareTo((b + 6) % 7));
  final names = sorted
      .map((d) => DateFormat.EEEE(l.localeName).dateSymbols.WEEKDAYS[d])
      .join(', ');
  return l.embassyUiWeekly(names, time);
}

/// "100 sn" → "1 dk 40 sn"; "24 sa 55 dk" from an hour up.
String nodeDuration(BuildContext context, Duration d) {
  final l = context.l10n;
  final h = d.inHours;
  final m = d.inMinutes % 60;
  final s = d.inSeconds % 60;
  return [
    if (h > 0) l.embassyUiHours(h),
    if (m > 0) l.embassyUiMinutes(m),
    if (h == 0 && (s > 0 || m == 0)) l.embassyUiSeconds(s),
  ].join(' ');
}
