// Node messages in the shared snackbar: which ones, how often, and what they
// offer to copy.
import 'dart:async';
import 'dart:convert';

import 'package:agent_tale_core/agent_tale_core.dart';
import 'package:agent_tale_embassy_ui/agent_tale_embassy_ui.dart';
import 'package:agent_tale_embassy_ui/view/widget/node/common/node_feedback.dart';
import 'package:flutter/material.dart';
import 'package:flutter/services.dart';
import 'package:flutter_test/flutter_test.dart';
import 'package:google_fonts/google_fonts.dart';
import 'package:http/http.dart' as http;
import 'package:http/testing.dart';

const _rpc = NodeError(
  status: 503,
  code: 'RPC_UNREACHABLE',
  message: 'rpc',
  nextStep: 'check the address',
  requestId: 'req-1',
);

class _Wallet implements NodeWallet {
  _Wallet(this.chain);
  int? chain;
  int switches = 0;
  @override
  Future<void> switchToMonad() async => switches++;
  @override
  Future<int?> chainId() async => chain;
  @override
  dynamic noSuchMethod(Invocation invocation) => super.noSuchMethod(invocation);
}

Finder _inSnack(Finder f) =>
    find.descendant(of: find.byType(SnackBar), matching: f);

Future<BuildContext> _pump(WidgetTester t, Widget child) async {
  await t.pumpWidget(
    MaterialApp(
      scaffoldMessengerKey: SnackBarService.messengerKey,
      localizationsDelegates: AppLocalizations.localizationsDelegates,
      supportedLocales: AppLocalizations.supportedLocales,
      locale: const Locale('tr'),
      home: Scaffold(body: child),
    ),
  );
  await t.pump();
  return t.element(find.byWidget(child));
}

/// Lets the visible snackbar run out, so no timer outlives the test.
Future<void> _expire(WidgetTester t) async {
  await t.pump(const Duration(seconds: 10));
  await t.pumpAndSettle();
}

void main() {
  setUpAll(() => GoogleFonts.config.allowRuntimeFetching = false);

  testWidgets('an error names the next step and copies its details', (t) async {
    String? copied;
    t.binding.defaultBinaryMessenger.setMockMethodCallHandler(
      SystemChannels.platform,
      (call) async {
        if (call.method == 'Clipboard.setData') {
          copied = (call.arguments as Map)['text'] as String;
        }
        return null;
      },
    );
    final context = await _pump(t, const SizedBox());
    final (message, next) = embassyErrorCopy(context, _rpc);
    showEmbassyError(context, _rpc);
    await t.pumpAndSettle();
    expect(_inSnack(find.textContaining(message)), findsOneWidget);
    expect(_inSnack(find.textContaining(next)), findsOneWidget);
    await t.tap(find.text('Ayrıntıyı kopyala'));
    await t.pumpAndSettle();
    expect(copied, 'RPC_UNREACHABLE · 503 · req-1');
    expect(_inSnack(find.text(context.l10n.embassyCopied)), findsOneWidget);
    await _expire(t);
  });

  testWidgets('a repeated refresh error is announced once', (t) async {
    final context = await _pump(t, const SizedBox());
    showEmbassyRefreshError(context, _rpc, previous: _rpc);
    await t.pump();
    expect(find.byType(SnackBar), findsNothing);
    showEmbassyRefreshError(context, _rpc, previous: null);
    await t.pumpAndSettle();
    expect(find.byType(SnackBar), findsOneWidget);
    await _expire(t);
  });

  for (final (chain, text) in [
    (kMonadTestnetChainId, 'Cüzdanınız Monad Testnet ağında.'),
    (1, 'Monad Testnet ağına geçilemedi'),
  ]) {
    testWidgets('network switch reports chain $chain', (t) async {
      final context = await _pump(t, const SizedBox());
      final wallet = _Wallet(chain);
      await switchWalletToMonad(context, wallet);
      await t.pumpAndSettle();
      expect(wallet.switches, 1);
      expect(_inSnack(find.textContaining(text)), findsOneWidget);
      await _expire(t);
    });
  }

  Widget node(MockClient client, Widget child) {
    final api = NodeApi(baseUrl: 'https://node.test', client: client);
    return NodeScope(
      session: NodeSession(api: api, wallet: _Wallet(kMonadTestnetChainId)),
      events: NodeEventStream(
        api: api,
        opener: (_, __) => const Stream.empty(),
      ),
      child: child,
    );
  }

  testWidgets('the owner step explains EIP-712 once, in a snackbar', (t) async {
    await _pump(
      t,
      node(
        MockClient(
          (_) async => http.Response(
            jsonEncode({'state': 'keys_ready', 'vaultUnlocked': true}),
            200,
          ),
        ),
        const NodeSetupScreen(),
      ),
    );
    await t.pumpAndSettle();
    final hint = t
        .element(find.byType(NodeSetupScreen))
        .l10n
        .embassyNetworkMonadSwitchHint;
    expect(find.text(hint), findsOneWidget);
    expect(_inSnack(find.text(hint)), findsOneWidget);
    await _expire(t);
    expect(find.text(hint), findsNothing);
  });

  testWidgets('a second wrong passphrase is reported again', (t) async {
    final client = MockClient(
      (r) async => r.method == 'GET'
          ? http.Response(
              jsonEncode({'state': 'keys_ready', 'vaultUnlocked': false}),
              200,
            )
          : http.Response(
              jsonEncode({'code': 'BAD_PASSPHRASE', 'message': 'wrong'}),
              401,
            ),
    );
    await _pump(t, node(client, const NodeSetupScreen()));
    await t.pumpAndSettle();
    for (var i = 0; i < 2; i++) {
      await t.enterText(find.byType(TextField).first, 'correct horse battery');
      await t.testTextInput.receiveAction(TextInputAction.done);
      await t.pumpAndSettle();
      if (find.byType(SnackBar).evaluate().isEmpty) {
        await t.tap(find.byType(PrimaryButton).first);
        await t.pumpAndSettle();
      }
      expect(find.byType(SnackBar), findsOneWidget, reason: 'attempt $i');
      await _expire(t);
      expect(find.byType(SnackBar), findsNothing);
    }
  });

  testWidgets('templates stay listed when an action on one fails', (t) async {
    var fail = false;
    final client = MockClient(
      (_) async => fail
          ? http.Response(
              jsonEncode({'code': 'RPC_UNREACHABLE', 'message': 'rpc'}),
              503,
            )
          : http.Response(
              jsonEncode({
                'templates': [
                  {
                    'template_id': 'stock',
                    'name': 'Stock summary',
                    'version': 1,
                    'format': 'json',
                  },
                ],
              }),
              200,
            ),
    );
    await _pump(
      t,
      node(
        client,
        const SingleChildScrollView(child: NodeTemplatesPanel(canEdit: false)),
      ),
    );
    await t.pumpAndSettle();
    expect(find.text('Stock summary'), findsOneWidget);
    fail = true;
    await t.tap(find.text('Sürümler'));
    await t.pumpAndSettle();
    expect(find.text('Stock summary'), findsOneWidget);
    expect(find.byType(EmbassyErrorNote), findsNothing);
    expect(find.byType(SnackBar), findsOneWidget);
    await _expire(t);
  });

  testWidgets('a refused template is reported over its dialog, each time',
      (t) async {
    String? copied;
    t.binding.defaultBinaryMessenger.setMockMethodCallHandler(
      SystemChannels.platform,
      (call) async {
        if (call.method == 'Clipboard.setData') {
          copied = (call.arguments as Map)['text'] as String;
        }
        return null;
      },
    );
    t.view
      ..physicalSize = const Size(1440, 1200)
      ..devicePixelRatio = 1;
    addTearDown(t.view.reset);
    final client = MockClient(
      (_) async => http.Response(
        jsonEncode({
          'code': 'TEMPLATE_INVALID',
          'message': 'Template refused',
          'next_step': 'Fix the schema',
          'detail': 'embassyfed: template invalid',
          'request_id': 'req-7',
        }),
        422,
      ),
    );
    await t.pumpWidget(
      MaterialApp(
        scaffoldMessengerKey: SnackBarService.messengerKey,
        localizationsDelegates: AppLocalizations.localizationsDelegates,
        supportedLocales: AppLocalizations.supportedLocales,
        locale: const Locale('tr'),
        builder: (_, child) => node(client, SnackBarHost(child: child!)),
        home: const SizedBox(),
      ),
    );
    final context = t.element(find.byType(SizedBox).last);
    unawaited(
      showAppDialog<void>(
        context: context,
        builder: (_) => const Center(
          child: Material(
            child: SizedBox(width: 720, child: NodeTemplateEditor()),
          ),
        ),
      ),
    );
    await t.pumpAndSettle();
    await t.enterText(find.byType(EditableText).first, 'stock');
    for (var i = 0; i < 2; i++) {
      await t.tap(find.text('Sürümü kaydet'));
      // The first frame has no message: the previous one was taken away.
      await t.pump();
      await t.pumpAndSettle();
      expect(
        _inSnack(find.textContaining('Şema')).hitTestable(),
        findsOneWidget,
        reason: 'attempt $i',
      );
    }
    expect(find.byType(EmbassyErrorNote), findsNothing);
    expect(find.textContaining('embassyfed'), findsNothing);
    expect(find.textContaining('req-7'), findsNothing);
    expect(find.text('stock'), findsOneWidget);
    await t.tap(find.text('Ayrıntıyı kopyala').hitTestable());
    await t.pumpAndSettle();
    expect(
      copied,
      'TEMPLATE_INVALID · 422 · req-7\nembassyfed: template invalid',
    );
    await _expire(t);
  });
}
