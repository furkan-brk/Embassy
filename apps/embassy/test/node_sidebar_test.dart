// The standalone node menu: profile and settings at its foot, and the rail.
import 'package:agent_tale_core/agent_tale_core.dart';
import 'package:agent_tale_embassy_ui/agent_tale_embassy_ui.dart';
import 'package:agent_tale_embassy_ui/view/widget/node/shell/node_sidebar.dart';
import 'package:agent_tale_embassy_ui/view/widget/node/shell/node_sidebar_foot.dart';
import 'package:flutter/material.dart';
import 'package:flutter_test/flutter_test.dart';
import 'package:go_router/go_router.dart';
import 'package:google_fonts/google_fonts.dart';
import 'package:http/http.dart' as http;
import 'package:http/testing.dart';

const _address = '0x49ba00000000000000000000000000000000f11d';

Future<(NodeSession, GoRouter)> _pump(
  WidgetTester t, {
  Set<NodeRole> roles = const {NodeRole.owner, NodeRole.operator},
  double width = 1440,
  double textScale = 1,
  String location = '/audit',
  AppColors colors = AppColors.dark,
}) async {
  GoogleFonts.config.allowRuntimeFetching = false;
  t.view.physicalSize = Size(width, 900);
  t.view.devicePixelRatio = 1;
  addTearDown(t.view.reset);
  final api = NodeApi(
    baseUrl: 'https://node.test',
    client: MockClient(
      (r) async => r.url.path == '/api/v1/jobs/approvals/pending'
          ? http.Response('{"pending_count": 3}', 200)
          : http.Response('{}', 404),
    ),
  )..token = 'test';
  final session = NodeSession(api: api)
    ..address = _address
    ..roles = roles;
  final events = NodeEventStream(
    api: api,
    opener: (_, __) => const Stream.empty(),
    delay: (_) async {},
  );
  final router = GoRouter(
    initialLocation: location,
    routes: [
      ShellRoute(
        builder: (_, state, child) =>
            NodeShell(location: state.uri.path, child: child),
        routes: [
          for (final p in [...kNodePages.map((p) => p.path), '/profile'])
            GoRoute(path: p, builder: (_, __) => const SizedBox.expand()),
        ],
      ),
    ],
  );
  addTearDown(() {
    router.dispose();
    events.dispose();
    session.dispose();
    api.close();
  });
  await t.pumpWidget(
    MaterialApp.router(
      key: UniqueKey(),
      theme: NodeDesign.themeFor(colors),
      locale: const Locale('tr'),
      localizationsDelegates: AppLocalizations.localizationsDelegates,
      supportedLocales: AppLocalizations.supportedLocales,
      routerConfig: router,
      builder: (context, child) => MediaQuery(
        data: MediaQuery.of(context)
            .copyWith(textScaler: TextScaler.linear(textScale)),
        child: NodeScope(
          session: session,
          events: events,
          child: Scaffold(body: child),
        ),
      ),
    ),
  );
  await t.pumpAndSettle();
  return (session, router);
}

final _settings = find.byWidgetPredicate(
  (w) => w is ShellIconButton && w.icon == LineIconGlyph.settings,
);

void main() {
  setUp(LocalKvStore.instance.clear);

  testWidgets('settings sits beside the profile and opens the page', (t) async {
    final (_, router) = await _pump(t);
    final profile = t.getRect(find.text('0x49ba…f11d'));
    final gear = t.getRect(_settings);
    expect(gear.left, greaterThan(profile.right));
    expect(gear.top, lessThan(profile.bottom));
    expect(find.text('Ayarlar'), findsNothing);
    expect(t.widget<ShellIconButton>(_settings).selected, isFalse);

    await t.tap(_settings);
    await t.pumpAndSettle();
    expect(router.state.uri.path, '/settings');
    expect(t.widget<ShellIconButton>(_settings).selected, isTrue);

    router.go('/profile');
    await t.pumpAndSettle();
    expect(t.widget<ShellIconButton>(_settings).selected, isFalse);
  });

  testWidgets('settings is hidden from roles that cannot open it', (t) async {
    await _pump(t, roles: {NodeRole.auditor});
    expect(find.byType(NodeSidebarFoot), findsOneWidget);
    expect(_settings, findsNothing);
  });

  testWidgets('the profile row shortens the roles and lines up', (t) async {
    await _pump(
      t,
      roles: {NodeRole.owner, NodeRole.operator, NodeRole.officer},
    );
    expect(find.text('Sahip +2'), findsOneWidget);
    // The full list stays in the tooltip and the accessible name.
    expect(find.byTooltip('Sahip, Operatör, Yetkili'), findsOneWidget);
    expect(
      t
          .widget<ShellControl>(
            find.ancestor(
              of: find.text('Sahip +2'),
              matching: find.byType(ShellControl),
            ),
          )
          .semanticLabel,
      contains('Sahip, Operatör, Yetkili'),
    );
    expect(
      t.getTopLeft(find.text('0x49ba…f11d')).dx,
      t.getTopLeft(find.text('Menüyü daralt')).dx,
    );

    await _pump(t, roles: {NodeRole.auditor});
    expect(find.text('Denetçi'), findsOneWidget);
    expect(find.byTooltip('Denetçi'), findsNothing);
  });

  testWidgets('the profile opens its page and lights no menu entry', (t) async {
    final (_, router) = await _pump(t);
    final face = find.ancestor(
      of: find.text('0x49ba…f11d'),
      matching: find.byType(ShellControl),
    );
    expect(t.widget<ShellControl>(face).selected, isFalse);
    await t.tap(face);
    await t.pumpAndSettle();
    expect(router.state.uri.path, '/profile');
    expect(t.widget<ShellControl>(face).selected, isTrue);
    expect(
      t
          .widgetList<ShellNavTile>(find.byType(ShellNavTile))
          .where((tile) => tile.active),
      isEmpty,
    );
  });

  testWidgets('collapses to the rail, keeps the choice, expands', (t) async {
    await _pump(t);
    expect(t.getSize(find.byType(NodeSidebar)).width, NodeSidebar.width);
    await t.tap(find.text('Menüyü daralt'));
    await t.pumpAndSettle();
    expect(t.getSize(find.byType(NodeSidebar)).width, AppSizing.navRail);
    expect(find.text('0x49ba…f11d'), findsNothing);
    expect(_settings, findsOneWidget);
    // Every page icon sits in the middle of the rail.
    final icons = find.descendant(
      of: find.byType(ShellNavTile),
      matching: find.byType(LineIcon),
    );
    expect(icons, findsWidgets);
    for (final e in icons.evaluate()) {
      expect(
        t.getCenter(find.byElementPredicate((x) => x == e)).dx,
        closeTo(AppSizing.navRail / 2, 0.5),
      );
    }
    // The waiting approvals stay visible as a dot, and are read out.
    expect(
      t
          .widget<ShellNavTile>(
            find.byWidgetPredicate(
              (w) => w is ShellNavTile && w.icon == LineIconGlyph.verified,
            ),
          )
          .badgeCount,
      3,
    );

    // A fresh app reads the stored choice.
    await _pump(t);
    expect(t.getSize(find.byType(NodeSidebar)).width, AppSizing.navRail);
    await t.tap(find.byTooltip('Menüyü genişlet'));
    await t.pumpAndSettle();
    expect(t.getSize(find.byType(NodeSidebar)).width, NodeSidebar.width);
  });

  testWidgets('holds with large text, open and collapsed', (t) async {
    for (final scale in [1.0, 1.3]) {
      for (final width in [1340.0, 1440.0]) {
        await LocalKvStore.instance.clear();
        await _pump(
          t,
          width: width,
          textScale: scale,
          roles: NodeRole.values.toSet(),
        );
        expect(t.takeException(), isNull);
        // One account entry: no second one in the top bar.
        expect(find.byTooltip('Düğüm hesabı'), findsNothing);
        await t.tap(find.text('Menüyü daralt'));
        await t.pumpAndSettle();
        expect(t.takeException(), isNull);
      }
    }
  });

  testWidgets('menu, page frame and chat take the shell palette', (t) async {
    for (final colors in [AppColors.midnight, AppColors.light]) {
      await _pump(t, colors: colors);
      // The count keeps its own height inside the taller menu row.
      expect(t.getSize(find.byType(ShellNavBadge)).height, lessThan(24));
      Color bg(Finder f) => t.element(f).colors.bg;
      expect(bg(find.byType(NodeSidebarFoot)), colors.shellBg);
      final frame = t.widget<Material>(
        find
            .descendant(
              of: find.byKey(const ValueKey('node-body')),
              matching: find.byType(Material),
            )
            .first,
      );
      expect(frame.color, colors.bg);
      expect(
        (frame.shape! as RoundedRectangleBorder).borderRadius,
        BorderRadius.circular(AppRadius.lg),
      );
      expect(find.byType(BrandWordmark), findsOneWidget);
      // Only bundled fonts: the node's CSP blocks Google Fonts.
      for (final text in t.widgetList<RichText>(find.byType(RichText))) {
        text.text.visitChildren((s) {
          if (s is TextSpan && (s.text ?? '').isNotEmpty) {
            expect(
              s.style?.fontFamily ?? text.text.style?.fontFamily,
              startsWith('packages/agent_tale_embassy_ui/'),
              reason: s.text,
            );
          }
          return true;
        });
      }
      await t.tap(find.byTooltip('Dungeon Master'));
      await t.pumpAndSettle();
      final column = t.element(find.byType(ShellAssistantColumn)).colors;
      expect(column.shellBg, colors.shellBg);
      expect(column.bg, colors.shellBg);
    }
  });

  testWidgets('desktop top bar omits redundant active-tab label', (t) async {
    final (_, router) = await _pump(t, location: '/dashboard');
    final body = find.byKey(const ValueKey('node-body'));
    expect(
      find.descendant(of: body, matching: find.text('Genel bakış')),
      findsNothing,
    );
    expect(find.text('RAPORLAMA'), findsOneWidget);
    expect(find.text('ÇALIŞMA ALANI'), findsOneWidget);
    expect(find.text('AĞ VE GÜVENLİK'), findsOneWidget);
    expect(find.text('FEDERASYON VE DENETİM'), findsNothing);
    expect(find.text('YEREL ÇALIŞMA'), findsNothing);
    router.go('/audit');
    await t.pumpAndSettle();
    expect(
      find.descendant(of: body, matching: find.text('Denetim')),
      findsNothing,
    );
  });

  testWidgets('narrow screens keep the account button and tabs', (t) async {
    final (_, router) = await _pump(t, width: 390);
    expect(find.byType(NodeSidebar), findsNothing);
    expect(find.text('Ayarlar'), findsOneWidget);
    await t.tap(find.byTooltip('Düğüm hesabı'));
    await t.pumpAndSettle();
    expect(router.state.uri.path, '/profile');
    expect(t.takeException(), isNull);
  });
}
