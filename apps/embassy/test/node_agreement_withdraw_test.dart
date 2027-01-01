// Withdrawing a proposal: the page shows one button, the reason is asked in
// a dialog, and only confirming there sends anything to the node.
import 'dart:convert';

import 'package:agent_tale_core/agent_tale_core.dart';
import 'package:agent_tale_embassy_ui/agent_tale_embassy_ui.dart';
import 'package:flutter/material.dart';
import 'package:flutter/services.dart';
import 'package:flutter_test/flutter_test.dart';
import 'package:http/http.dart' as http;
import 'package:http/testing.dart';

import 'node_agreements_layout_test.dart' show loadBundledFonts;

const _self = '0x3333333333333333333333333333333333333333';
const _peer = '0x2222222222222222222222222222222222222222';
const _deadline = 1798761600;
final _id = '0x${'1' * 64}';
final _terms = '0x${'b' * 64}';

Map<String, Object?> _agreement({bool requester = true}) => {
      'agreement_id': _id,
      'local_role': requester ? 'requester' : 'provider',
      'counterparty_wallet': _peer,
      'counterparty_name': 'Kuzey Logistics',
      'requester_wallet': requester ? _self : _peer,
      'provider_wallet': requester ? _peer : _self,
      'template_name': 'Haftalık stok raporu',
      'template_hash': '0x${'a' * 64}',
      'terms_hash': _terms,
      'valid_from': DateTime.utc(2026, 12, 26).millisecondsSinceEpoch,
      'valid_until': DateTime.utc(2027, 1, 24).millisecondsSinceEpoch,
      'max_runs': 8,
      'status': 'proposed',
      'chain_status': 'proposed',
      'conditions': {'localLlmOnly': true, 'humanApproval': true},
    };

Map<String, Object?> _challenge() {
  final td = <String, dynamic>{
    'primaryType': 'AgreementDecision',
    'domain': {
      'name': 'EmbassyAgreements',
      'version': '1',
      'chainId': 10143,
      'verifyingContract': _peer,
    },
    'types': {
      'AgreementDecision': [
        {'name': 'agreementId', 'type': 'bytes32'},
        {'name': 'termsHash', 'type': 'bytes32'},
        {'name': 'decision', 'type': 'uint8'},
        {'name': 'deadline', 'type': 'uint256'},
      ],
    },
    'message': {
      'agreementId': _id,
      'termsHash': _terms,
      'decision': '3',
      'deadline': '$_deadline',
    },
  };
  td['digest'] = NodeTypedData.fromJson(td)!.localDigest();
  return {
    'status': 'signature_required',
    'deadline': _deadline,
    'digest': td['digest'],
    'typed_data': td,
  };
}

class _Wallet implements NodeWallet {
  @override
  Future<String?> connect() async => _self;
  @override
  Future<String?> personalSign(String m) async => null;
  @override
  Future<String?> signTypedData(String json, {String? signer}) async => '0xsig';
  @override
  Future<int?> chainId() async => kMonadTestnetChainId;
  @override
  Future<void> switchToMonad() async {}
}

/// Returns the POST requests the node received.
Future<List<http.Request>> _open(
  WidgetTester t, {
  Size size = const Size(1400, 1600),
  double textScale = 1,
  bool requester = true,
  bool list = false,
}) async {
  t.view.physicalSize = size;
  t.view.devicePixelRatio = 1;
  addTearDown(t.view.reset);
  final posts = <http.Request>[];
  final api = NodeApi(
    baseUrl: 'https://node.test',
    client: MockClient((r) async {
      final path = r.url.path;
      Object body = <String, Object?>{};
      if (r.method == 'POST') {
        posts.add(r);
        final signed = (jsonDecode(r.body) as Map)['officer_sig'] != null;
        body = signed ? _agreement(requester: requester) : _challenge();
      } else if (path == '/api/v1/agreements') {
        body = {
          'agreements': [_agreement(requester: requester)],
        };
      } else if (path.startsWith('/api/v1/agreements/')) {
        body = _agreement(requester: requester);
      }
      return http.Response.bytes(
        utf8.encode(jsonEncode(body)),
        200,
        headers: {'content-type': 'application/json; charset=utf-8'},
      );
    }),
  )..token = 'tok';
  final session = NodeSession(api: api, wallet: _Wallet())
    ..roles = {NodeRole.officer}
    ..address = '0x9999999999999999999999999999999999999999'
    ..nodeAddress = _self;
  final events = NodeEventStream(
    api: api,
    opener: (_, __) => const Stream.empty(),
  );
  addTearDown(events.dispose);
  addTearDown(session.dispose);
  await t.pumpWidget(
    MaterialApp(
      locale: const Locale('tr'),
      theme: NodeDesign.themeFor(AppColors.light),
      localizationsDelegates: AppLocalizations.localizationsDelegates,
      supportedLocales: AppLocalizations.supportedLocales,
      builder: (context, child) => MediaQuery(
        data: MediaQuery.of(context)
            .copyWith(textScaler: TextScaler.linear(textScale)),
        child: NodeScope(
          session: session,
          events: events,
          child: NodeDesign(child: child!),
        ),
      ),
      home: Scaffold(
        body: list
            ? const NodeAgreementsScreen()
            : NodeAgreementDetailScreen(id: _id),
      ),
    ),
  );
  await _frames(t);
  return posts;
}

/// The pressed button spins behind the dialogs; pump frames, not settle.
Future<void> _frames(WidgetTester t) async {
  for (var i = 0; i < 12; i++) {
    await t.pump(const Duration(milliseconds: 100));
  }
}

Finder get _pageButton => find.widgetWithText(DestructiveButton, 'Geri çek');
Finder get _dialog => find.byType(AppDialog);
Finder _inDialog(String text) =>
    find.descendant(of: _dialog, matching: find.text(text));
Finder _section(AppLocalizations l) => find.byWidgetPredicate(
      (w) => w is ModuleSection && w.label == l.embassyAgrDecide,
    );

Future<void> _tapWithdraw(WidgetTester t) async {
  final button = find.text('Geri çek');
  await t.ensureVisible(button);
  await t.pump();
  await t.tap(button);
  await _frames(t);
}

void main() {
  late AppLocalizations l;
  setUpAll(() async {
    await loadBundledFonts();
    l = await AppLocalizations.delegate.load(const Locale('tr'));
  });

  for (final (size, scale) in const [
    (Size(1400, 1600), 1.0),
    (Size(375, 812), 1.0),
    (Size(375, 812), 1.3),
  ]) {
    testWidgets('one button on the right at ${size.width}, x$scale', (t) async {
      await _open(t, size: size, textScale: scale);
      expect(_section(l), findsNothing);
      expect(find.byType(AppTextField), findsNothing);
      expect(_pageButton, findsOneWidget);

      final button = t.getRect(_pageButton);
      final card = t.getRect(find.byType(NodeAgreementReportCard));
      expect(button.right, closeTo(card.right, 1));
      expect(button.top, greaterThan(card.bottom));
      expect(button.width, lessThan(card.width / 2));
      expect(
        t.getTopLeft(find.byType(NodeAgreementTechnicalSection)).dy,
        greaterThanOrEqualTo(button.bottom),
      );

      await _tapWithdraw(t);
      expect(_dialog, findsOneWidget);
      expect(
        _inDialog('Haftalık stok raporu · Kuzey Logistics'),
        findsOneWidget,
      );
      expect(t.takeException(), isNull);
    });
  }

  for (final way in ['cancel', 'escape', 'outside']) {
    testWidgets('$way sends nothing', (t) async {
      final posts = await _open(t);
      await _tapWithdraw(t);
      switch (way) {
        case 'cancel':
          await t.tap(_inDialog(l.commonCancel));
        case 'escape':
          await t.sendKeyEvent(LogicalKeyboardKey.escape);
        default:
          await t.tapAt(const Offset(5, 5));
      }
      await _frames(t);
      expect(_dialog, findsNothing);
      expect(posts, isEmpty);
      expect(_pageButton, findsOneWidget);
    });
  }

  for (final list in [false, true]) {
    testWidgets(
        'the reason goes with both requests from the ${list ? 'list' : 'page'}',
        (t) async {
      final posts = await _open(t, list: list);
      await _tapWithdraw(t);
      expect(posts, isEmpty);

      // The field has the focus: typing needs no tap.
      final field = t.widget<EditableText>(
        find.descendant(of: _dialog, matching: find.byType(EditableText)),
      );
      expect(field.focusNode.hasFocus, isTrue);
      t.testTextInput.enterText('  Tarihler yanlış ');
      await t.pump();
      await t.tap(
        find.descendant(
          of: _dialog,
          matching: find.widgetWithText(DestructiveButton, 'Geri çek'),
        ),
      );
      await _frames(t);
      await t.tap(find.text(l.embassySignCta));
      await _frames(t);

      expect(posts, hasLength(2));
      for (final p in posts) {
        expect(p.url.path, '/api/v1/agreements/$_id/withdraw');
        expect((jsonDecode(p.body) as Map)['reason'], 'Tarihler yanlış');
      }
      expect((jsonDecode(posts.last.body) as Map)['officer_sig'], '0xsig');
    });
  }

  testWidgets('the provider still decides under the heading', (t) async {
    await _open(t, requester: false);
    expect(_section(l), findsOneWidget);
    expect(find.byType(AppTextField), findsOneWidget);
    expect(find.text('Geri çek'), findsNothing);
    expect(find.text(l.embassyAgrReject), findsOneWidget);
  });
}
