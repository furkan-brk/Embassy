import 'package:agent_tale_core/agent_tale_core.dart';
import 'package:agent_tale_embassy_ui/agent_tale_embassy_ui.dart';
import 'package:flutter/material.dart';
import 'package:flutter_test/flutter_test.dart';
import 'package:google_fonts/google_fonts.dart';

class _Node extends NodeApi {
  _Node() : super(baseUrl: 'https://node.test');

  @override
  Future<NodeResult<T>> send<T>(
    String method,
    String path, {
    Object? body,
    Map<String, String>? query,
    T Function(Object? json)? parse,
    Duration? timeout,
    Future<void>? abort,
    void Function(Map<String, dynamic> event)? onEvent,
  }) async {
    if (path == '/api/v1/settings') {
      return NodeResult<T>.ok(
        parse!({
          'llm': {'provider': 'ollama', 'model': 'local'},
        }),
      );
    }
    // A missing identity must not block editing or navigation.
    return const NodeResult.fail(NodeError(status: 503));
  }
}

void main() {
  testWidgets('Phone opens standalone settings deep links and returns to list',
      (t) async {
    GoogleFonts.config.allowRuntimeFetching = false;
    await t.binding.setSurfaceSize(const Size(390, 850));
    addTearDown(() => t.binding.setSurfaceSize(null));
    final api = _Node()..token = 'test';
    final session = NodeSession(api: api)
      ..address = '0xaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaa'
      ..roles = {NodeRole.operator};
    final stream = NodeEventStream(api: api);
    final router = buildNodeRouter(session);
    addTearDown(() {
      router.dispose();
      stream.dispose();
      session.dispose();
      api.close();
    });
    router.go('/settings?tab=data');
    await t.pumpWidget(
      MaterialApp.router(
        theme: NodeDesign.themeFor(AppColors.dark),
        locale: const Locale('tr'),
        localizationsDelegates: AppLocalizations.localizationsDelegates,
        supportedLocales: AppLocalizations.supportedLocales,
        routerConfig: router,
        builder: (_, child) => NodeScope(
          session: session,
          events: stream,
          child: NodeDesign(child: Scaffold(body: child)),
        ),
      ),
    );
    await t.pumpAndSettle();
    expect(find.text('Ağ ekle'), findsOneWidget);
    await t.tap(find.text('Ayarlara dön'));
    await t.pumpAndSettle();
    expect(router.state.uri.toString(), '/settings');
    await t.tap(find.byKey(const ValueKey('settings-model')));
    await t.pumpAndSettle();
    expect(router.state.uri.toString(), '/settings?tab=model');
    // The live model line and the editable field.
    expect(find.text('local'), findsNWidgets(2));
    expect(t.takeException(), isNull);
    await t.pumpWidget(const SizedBox.shrink());
  });
}
