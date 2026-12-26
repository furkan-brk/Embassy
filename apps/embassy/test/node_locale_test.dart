import 'package:agent_tale_core/agent_tale_core.dart';
import 'package:agent_tale_embassy_ui/agent_tale_embassy_ui.dart';
import 'package:embassy_node_app/main.dart';
import 'package:flutter/material.dart';
import 'package:flutter_test/flutter_test.dart';
import 'package:get/get.dart';
import 'package:google_fonts/google_fonts.dart';

void main() {
  setUpAll(() => GoogleFonts.config.allowRuntimeFetching = false);
  tearDown(() async {
    Get.reset();
    await LocalKvStore.instance.remove(LocaleController.storageKey);
  });

  test('only explicit supported choices survive a reload', () async {
    final languages = LocaleController();
    await LocalKvStore.instance.setString(LocaleController.storageKey, 'de');
    await languages.restore();
    expect(languages.selected.value, isNull);
    await languages.select('tr');
    final restored = LocaleController();
    await restored.restore();
    expect(restored.selected.value, const Locale('tr'));
    await restored.select('fr');
    expect(restored.selected.value, const Locale('tr'));
  });

  testWidgets('standalone login follows device until changed', (t) async {
    final platform = t.binding.platformDispatcher;
    platform.localesTestValue = const [Locale('tr', 'TR')];
    addTearDown(platform.clearLocalesTestValue);
    Get.put(ThemeController());
    Get.put(LocaleController());
    final api = NodeApi(baseUrl: 'https://node.test');
    final session = NodeSession(api: api);
    final events = NodeEventStream(api: api);
    addTearDown(events.dispose);
    addTearDown(session.dispose);
    await t.pumpWidget(EmbassyNodeApp(session: session, events: events));
    await t.pumpAndSettle();
    expect(api.language, 'tr');
    await t.tap(find.byTooltip('Dil'));
    await t.pumpAndSettle();
    await t.tap(find.widgetWithText(CheckedPopupMenuItem<String>, 'English'));
    await t.pumpAndSettle();
    expect(api.language, 'en');
    expect(find.byTooltip('Language'), findsOneWidget);
    final restored = LocaleController();
    await restored.restore();
    expect(restored.selected.value, const Locale('en'));
  });

  testWidgets('a stored error switches language without losing its id',
      (t) async {
    final error = NodeError.fromJson(
      400,
      {
        'code': 'BAD_REQUEST',
        'message': 'Invalid settings',
        'request_id': 'req123',
        'detail_code': 'model_id',
        'detail': 'invalid LLM model ID',
      },
      language: 'en',
    );
    for (final locale in AppLocalizations.supportedLocales) {
      await t.pumpWidget(
        MaterialApp(
          locale: locale,
          supportedLocales: AppLocalizations.supportedLocales,
          localizationsDelegates: AppLocalizations.localizationsDelegates,
          home: Scaffold(body: EmbassyErrorNote(error)),
        ),
      );
      await t.pumpAndSettle();
      final l = lookupAppLocalizations(locale);
      expect(find.text(l.embassyDetailModelId), findsOneWidget);
      expect(find.textContaining('req123'), findsOneWidget);
      expect(
        find.text('Invalid settings'),
        locale.languageCode == 'tr' ? findsNothing : findsOneWidget,
      );
    }
  });
}
