import 'dart:convert';

import 'package:agent_tale_core/agent_tale_core.dart';
import 'package:agent_tale_embassy_ui/agent_tale_embassy_ui.dart';
import 'package:flutter/material.dart';
import 'package:flutter/services.dart';
import 'package:flutter_test/flutter_test.dart';
import 'package:http/http.dart' as http;
import 'package:http/testing.dart';

class _NoWallet implements NodeWallet {
  @override
  dynamic noSuchMethod(Invocation invocation) => super.noSuchMethod(invocation);
}

/// The header lede must stay on one line, or the tabs and the list jump when
/// the filter or the tab changes. Line breaks depend on glyph widths, so the
/// panel's own fonts are loaded instead of the square test font.
void main() {
  setUpAll(() async {
    for (final name in ['HankenExt', 'Hanken', 'JetBrains']) {
      final loader = FontLoader('packages/agent_tale_embassy_ui/$name')
        ..addFont(
          rootBundle
              .load('packages/agent_tale_embassy_ui/assets/fonts/$name.ttf'),
        );
      await loader.load();
    }
  });

  for (final (lang, filters, jobsTab) in [
    ('tr', ['Onaylanan', 'Reddedilen', 'Bekleyen'], 'İş onayları'),
    ('en', ['Approved', 'Rejected', 'Pending'], 'Job approvals'),
  ]) {
    for (final total in [0, 12]) {
      testWidgets('tabs stay put across filters and tabs ($lang, $total)',
          (t) async {
        t.view.physicalSize = const Size(1440, 1000);
        t.view.devicePixelRatio = 1;
        addTearDown(t.view.reset);

        final api = NodeApi(
          baseUrl: 'https://node.test',
          client: MockClient(
            (r) async => http.Response(
              jsonEncode({'items': [], 'total': total, 'page': 1, 'size': 20}),
              200,
              headers: {'content-type': 'application/json'},
            ),
          ),
        )..token = 'tok';
        final session = NodeSession(api: api, wallet: _NoWallet())
          ..roles = {NodeRole.officer}
          ..address = '0x9999999999999999999999999999999999999999';
        final events = NodeEventStream(
          api: api,
          opener: (_, __) => const Stream.empty(),
        );
        addTearDown(events.stop);

        await t.pumpWidget(
          MaterialApp(
            locale: Locale(lang),
            theme: NodeDesign.themeFor(AppColors.light),
            localizationsDelegates: AppLocalizations.localizationsDelegates,
            supportedLocales: AppLocalizations.supportedLocales,
            builder: (_, child) => NodeDesign(child: Scaffold(body: child)),
            home: NodeScope(
              session: session,
              events: events,
              child: const NodeApprovalsScreen(),
            ),
          ),
        );
        await t.pumpAndSettle();

        double tabsTop() => t.getTopLeft(find.byType(AppTabs)).dy;
        final top = tabsTop();
        for (final filter in filters) {
          await t.tap(find.widgetWithText(AppChip, filter));
          await t.pumpAndSettle();
          expect(tabsTop(), top, reason: filter);
        }
        await t.tap(find.text(jobsTab));
        await t.pumpAndSettle();
        expect(find.byType(NodeJobApprovalsView), findsOneWidget);
        expect(tabsTop(), top, reason: jobsTab);
      });
    }
  }
}
