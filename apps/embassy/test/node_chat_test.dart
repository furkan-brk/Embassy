import 'package:agent_tale_core/agent_tale_core.dart';
import 'package:agent_tale_embassy_ui/agent_tale_embassy_ui.dart';
import 'package:flutter/material.dart';
import 'package:flutter_test/flutter_test.dart';
import 'package:google_fonts/google_fonts.dart';

class _ChatApi extends NodeApi {
  _ChatApi() : super(baseUrl: 'https://requester.test');
  final turns = <Map>[];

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
    if (path == '/api/v1/assistant/chat') {
      turns.add(body! as Map);
      if (turns.last['catalog'] == true) {
        return NodeResult<T>.ok(
          parse!({
            'catalog': {
              'audit': {'fields': 'limit:i?', 'preview': false},
            },
          }),
        );
      }
      return NodeResult<T>.ok(
        parse!({
          'reply': 'Düğüm hazır.',
          'results': [
            {
              'name': 'health',
              'data': {'state': 'ok'},
            },
          ],
        }),
      );
    }
    return const NodeResult.fail(NodeError(status: 404));
  }
}

void main() {
  setUpAll(() => GoogleFonts.config.allowRuntimeFetching = false);
  for (final width in [375.0, 768.0, 1440.0]) {
    testWidgets('Standalone Turkish conversation at $width', (t) async {
      await t.binding.setSurfaceSize(Size(width, 900));
      addTearDown(() => t.binding.setSurfaceSize(null));
      final api = _ChatApi()..token = 'local-only';
      final session = NodeSession(api: api)
        ..address = '0xaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaa'
        ..roles = {NodeRole.auditor};
      final stream = NodeEventStream(api: api);
      addTearDown(() {
        stream.dispose();
        session.dispose();
        api.close();
      });
      await t.pumpWidget(
        MaterialApp(
          theme: AppTheme.darkTheme,
          locale: const Locale('tr'),
          localizationsDelegates: AppLocalizations.localizationsDelegates,
          supportedLocales: AppLocalizations.supportedLocales,
          home: Scaffold(
            body: NodeScope(
              session: session,
              events: stream,
              child: const NodeShell(
                location: '/audit',
                child: SizedBox.shrink(),
              ),
            ),
          ),
        ),
      );
      await t.tap(find.byTooltip('Dungeon Master'));
      await t.pumpAndSettle();
      expect(find.text('Onay bekleyen raporları göster'), findsNothing);
      await t.tap(find.text('Düğümün durumunu göster'));
      await t.pumpAndSettle();
      expect(api.turns.single['page'], '/audit');
      expect(api.turns.single['history'], isEmpty);
      expect(find.text('Düğüm hazır.'), findsOneWidget);
      await t.enterText(
        find.descendant(
          of: find.byType(ShellAssistantComposer),
          matching: find.byType(EditableText),
        ),
        'Son denetim?',
      );
      await t.pump();
      await t.tap(find.byType(ChatSendButton));
      await t.pumpAndSettle();
      expect(api.turns.last['history'], isNotEmpty);
      expect(api.turns.toString(), isNot(contains('local-only')));
      await t.tap(find.text('Tüm işlemler'));
      await t.pumpAndSettle();
      await t.tap(find.text('Denetim kayıtları'));
      await t.pumpAndSettle();
      await t.enterText(find.byType(EditableText).last, '12');
      await t.tap(find.text('Sorgula'));
      await t.pumpAndSettle();
      expect(api.turns.last['review'], [
        {
          'name': 'audit',
          'args': {'limit': 12},
        },
      ]);
      session.signOut();
      await t.pumpAndSettle();
      expect(find.text('Düğüm hazır.'), findsNothing);
    });
  }
}
