// Sign summary sheet and error note (F-UI-01, F-UI-03).
import 'dart:convert';
import 'dart:io';

import 'package:agent_tale_core/agent_tale_core.dart';
import 'package:agent_tale_embassy_ui/agent_tale_embassy_ui.dart';
import 'package:flutter/material.dart';
import 'package:flutter_test/flutter_test.dart';

class _Wallet implements NodeWallet {
  String? signedJson;
  int activeChain = kMonadTestnetChainId;
  @override
  Future<String?> connect() async => null;
  @override
  Future<String?> personalSign(String m) async => null;
  @override
  Future<String?> signTypedData(String json, {String? signer}) async {
    signedJson = json;
    return '0xsigned';
  }

  @override
  Future<int?> chainId() async => activeChain;
  @override
  Future<void> switchToMonad() async {}
}

Map registerVector() => ((jsonDecode(
      File(
        '../../contracts/test/vectors/eip712.json',
      ).readAsStringSync(),
    ) as Map)['vectors'] as List)
        .cast<Map>()
        .firstWhere((v) => v['name'] == 'register_node');

Future<void> pump(WidgetTester t, Widget child) => t.pumpWidget(
      MaterialApp(
        localizationsDelegates: AppLocalizations.localizationsDelegates,
        supportedLocales: AppLocalizations.supportedLocales,
        home: Scaffold(body: SizedBox(width: 900, height: 1400, child: child)),
      ),
    );

void main() {
  testWidgets('matching digest: sign button signs exactly the typed data', (
    t,
  ) async {
    t.view.physicalSize = const Size(1000, 1600);
    t.view.devicePixelRatio = 1;
    addTearDown(t.view.reset);
    final w = _Wallet();
    final td = NodeTypedData.fromJson(registerVector())!;
    await pump(t, SignSummarySheet(data: td, wallet: w));
    expect(find.text('Digest matches the node'), findsOneWidget);
    await t.tap(find.text('Sign with wallet'));
    await t.pumpAndSettle();
    expect(
      jsonDecode(w.signedJson!)['message']['owner'],
      registerVector()['message']['owner'],
    );
  });

  testWidgets('local registration waits for Hardhat and permits a retry', (
    t,
  ) async {
    t.view.physicalSize = const Size(1000, 1600);
    t.view.devicePixelRatio = 1;
    addTearDown(t.view.reset);
    final w = _Wallet();
    final v = registerVector();
    v['domain']['chainId'] = 31337;
    v['digest'] = NodeTypedData.fromJson(v)!.localDigest();
    await pump(
      t,
      SignSummarySheet(data: NodeTypedData.fromJson(v)!, wallet: w),
    );
    await t.tap(find.text('Sign with wallet'));
    await t.pumpAndSettle();
    expect(w.signedJson, isNull);
    expect(find.textContaining('http://127.0.0.1:18545'), findsOneWidget);
    w.activeChain = 31337;
    await t.tap(find.text('Sign with wallet'));
    await t.pumpAndSettle();
    expect(jsonDecode(w.signedJson!)['domain']['chainId'], 31337);
  });

  testWidgets('digest mismatch: sign stays disabled', (t) async {
    t.view.physicalSize = const Size(1000, 1600);
    t.view.devicePixelRatio = 1;
    addTearDown(t.view.reset);
    final v = jsonDecode(jsonEncode(registerVector())) as Map;
    v['digest'] = '0x${'00' * 32}';
    final w = _Wallet();
    await pump(
      t,
      SignSummarySheet(data: NodeTypedData.fromJson(v)!, wallet: w),
    );
    expect(
      find.text('What the node asked to sign does not match the fields shown.'),
      findsOneWidget,
    );
    final btn = t.widget<PrimaryButton>(find.byType(PrimaryButton));
    expect(btn.onPressed, isNull);
  });

  testWidgets('error note shows message, next step and request id', (t) async {
    await pump(
      t,
      const EmbassyErrorNote(
        NodeError(
          status: 429,
          code: 'WALLET_BLOCKED',
          message: 'Too many attempts',
          nextStep: 'Wait 15 minutes',
          requestId: 'req-9',
        ),
      ),
    );
    expect(find.text('Too many attempts'), findsOneWidget);
    expect(find.text('Wait 15 minutes'), findsOneWidget);
    expect(find.textContaining('req-9'), findsOneWidget);
  });

  testWidgets('unreachable node explains CORS', (t) async {
    await pump(t, const EmbassyErrorNote(NodeError(status: 0)));
    expect(find.text('The node did not answer.'), findsOneWidget);
    expect(find.textContaining('EMBASSY_CORS_ORIGINS'), findsOneWidget);
  });
}
