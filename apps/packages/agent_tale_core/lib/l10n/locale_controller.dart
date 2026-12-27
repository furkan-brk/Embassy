// The chosen language, or the browser's language until one is chosen.
import 'package:flutter/widgets.dart';
import 'package:get/get.dart';

import '../storage/local_kv_store.dart';
import 'document_locale_stub.dart'
    if (dart.library.ui_web) 'document_locale_web.dart';
import 'gen/app_localizations.dart';

/// Null follows the browser until the user chooses a language.
class LocaleController extends GetxController {
  static const storageKey = 'app_locale_v1';
  static LocaleController get to => Get.find();
  final selected = Rxn<Locale>();

  static String documentTitle(BuildContext context, {bool embassy = false}) {
    final l = AppLocalizations.of(context);
    setDocumentLocale(l.localeName, embassy ? l.embassyUiWebDescription : null);
    return embassy ? l.embassyUiAppTitle : l.appTitle;
  }

  static Locale? supported(String? code) {
    for (final locale in AppLocalizations.supportedLocales) {
      if (locale.languageCode == code) return locale;
    }
    return null;
  }

  Future<void> restore() async {
    try {
      final code = await LocalKvStore.instance.getString(storageKey);
      selected.value ??= supported(code);
    } on Object {
      // Private browsing may deny storage access. Keep following the device.
    }
  }

  Future<void> select(String code) async {
    final locale = supported(code);
    if (locale == null) return;
    selected.value = locale;
    try {
      await LocalKvStore.instance.setString(storageKey, code);
    } on Object {
      // The selection still applies to this tab.
    }
  }
}
