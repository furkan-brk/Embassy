// `context.l10n.<key>` — the ONLY way user-visible strings enter widgets.
// Keys live in lib/l10n/app_en.arb (naming: <feature><Item>, shared strings
// use the `common` prefix); `flutter gen-l10n` regenerates lib/l10n/gen/.

import 'package:agent_tale_core/l10n/gen/app_localizations.dart';
import 'package:flutter/widgets.dart';

export 'package:agent_tale_core/l10n/gen/app_localizations.dart';

extension L10nX on BuildContext {
  AppLocalizations get l10n => AppLocalizations.of(this);

  /// Upper-cases a label; Turkish keeps its dotted and dotless i apart.
  String upper(String s) =>
      Localizations.maybeLocaleOf(this)?.languageCode == 'tr'
          ? s.replaceAll('i', 'İ').replaceAll('ı', 'I').toUpperCase()
          : s.toUpperCase();
}
