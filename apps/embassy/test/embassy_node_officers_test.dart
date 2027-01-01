// Owner & Officer management tests (F-UI-20, ADR-K01, ADR-K02):
// - Pure-Dart Officer address validation (zero, malformed, operator, duplicate)
// - Admin proposes Officer -> awaiting_owner_sig -> cancel proposal
// - Owner reviews Admin proposal with Who/What/Which-node summary & eip712.json
//   set_officer_add / set_officer_remove vector digest check -> pending_chain ->
//   live SSE OfficerSet refresh to active
// - Emergency Freeze Node double confirmation (FREEZE) + freeze_node vector
//   digest verification + tampered digest blocks Sign CTA
// - Signing moves the wallet to Monad Testnet; a refusal stops the signature
// - Responsive layout checks (360 TR / 768 TR / 1440 EN)
import 'dart:async';
import 'dart:convert';
import 'dart:io';

import 'package:agent_tale_core/agent_tale_core.dart';
import 'package:agent_tale_embassy_ui/agent_tale_embassy_ui.dart';
import 'package:flutter/material.dart';
import 'package:flutter_test/flutter_test.dart';
import 'package:http/http.dart' as http;
import 'package:http/testing.dart';

const _nodeAddr = '0x3762ec0Df9eD163E5Ffb7a7b2C60c0b14bf6be57';
const _ownerAddr = '0xea9bE66dd378317ff0b0a322310E54383Ac8B759';
const _officerAddr = '0x3303Ef23F8b37b187eF69156bDD33F9013C089E6';
const _registryAddr = '0x1111111111111111111111111111111111111111';

Map<String, dynamic> _eip712Vector(String name) {
  final raw = jsonDecode(
    File('../../contracts/test/vectors/eip712.json').readAsStringSync(),
  ) as Map<String, dynamic>;
  return (raw['vectors'] as List<dynamic>)
      .cast<Map<String, dynamic>>()
      .firstWhere((v) => v['name'] == name);
}

class _TestWallet implements NodeWallet {
  int? activeChainId = 1;
  String? sigToReturn = '0xownersig_fui20';
  int switchCalls = 0;
  bool refuseSwitch = false;
  int signTypedCalls = 0;
  String? lastSigner;
  String? lastTypedJson;

  @override
  Future<String?> connect() async => _ownerAddr;

  @override
  Future<String?> personalSign(String message) async => null;

  @override
  Future<String?> signTypedData(String json, {String? signer}) async {
    signTypedCalls++;
    lastSigner = signer;
    lastTypedJson = json;
    return sigToReturn;
  }

  @override
  Future<int?> chainId() async => activeChainId;

  @override
  Future<void> switchToMonad() async {
    switchCalls++;
    if (refuseSwitch) return;
    activeChainId = kMonadTestnetChainId;
  }
}

class _OfficersHarness {
  _OfficersHarness({
    required this.roles,
    this.address = _ownerAddr,
    _TestWallet? wallet,
  }) : wallet = wallet ?? _TestWallet() {
    api = NodeApi(baseUrl: 'https://node.test', client: MockClient(_handle))
      ..token = 'tok';
    session = NodeSession(api: api, wallet: this.wallet)
      ..roles = roles
      ..address = address;
    events = NodeEventStream(
      api: api,
      opener: (_, __) => _sseController.stream,
      delay: (_) async {},
    )..start();
  }

  final Set<NodeRole> roles;
  final String address;
  final _TestWallet wallet;
  final _sseController = StreamController<List<int>>.broadcast();

  bool frozen = false;
  bool tamperFreezeDigest = false;
  final List<Map<String, dynamic>> officers = [];
  final List<Map<String, dynamic>> pending = [];
  final List<Map<String, dynamic>> putBodies = [];
  final List<Map<String, dynamic>> freezeBodies = [];

  late final NodeApi api;
  late final NodeSession session;
  late final NodeEventStream events;

  void emitGovernanceEvent(String auditEvent) {
    final payload = jsonEncode({
      'idx': 99,
      'type': 'node.governance',
      'audit_event': auditEvent,
      'ts': 1798761600000,
    });
    final frame = 'id: 99\nevent: node.governance\ndata: $payload\n\n';
    _sseController.add(utf8.encode(frame));
  }

  Future<http.Response> _handle(http.Request req) async {
    final body = req.body.isEmpty
        ? <String, dynamic>{}
        : jsonDecode(req.body) as Map<String, dynamic>;
    switch ('${req.method} ${req.url.path}') {
      case 'GET /api/v1/node':
        return http.Response(
          jsonEncode({
            'displayName': 'Kuzey Logistics',
            'operatorAddr': _nodeAddr,
            'ownerAddr': _ownerAddr,
            'registryAddress': _registryAddr,
            'chainId': kMonadTestnetChainId,
            'registered': !frozen,
            'frozen': frozen,
          }),
          200,
        );
      case 'GET /api/v1/officers':
        return http.Response(
          jsonEncode({
            'officers': officers,
            'pending': pending,
          }),
          200,
        );
      case 'PUT /api/v1/officers':
        putBodies.add(body);
        if (body['cancelProposal'] == true) {
          final target = '${body['officer']}'.toLowerCase();
          pending.removeWhere(
            (p) => '${p['officer']}'.toLowerCase() == target,
          );
          return http.Response(
            jsonEncode({'status': 'cancelled', 'officer': body['officer']}),
            200,
          );
        }
        final active = body['active'] == true;
        final walletAddr = '${body['officer']}';
        final sig = '${body['ownerSig'] ?? ''}';
        if (sig.isEmpty) {
          pending.removeWhere(
            (p) => '${p['officer']}'.toLowerCase() == walletAddr.toLowerCase(),
          );
          pending.add({
            'officer': walletAddr,
            'active': active,
            'status': 'awaiting_owner_sig',
            'proposedBy': address,
            'proposedAt': 1798761600000,
          });
          final vec =
              _eip712Vector(active ? 'set_officer_add' : 'set_officer_remove');
          return http.Response(
            jsonEncode({
              'needsSignature': true,
              'owner': _ownerAddr,
              'typed_data': vec,
            }),
            200,
          );
        }
        pending.removeWhere(
          (p) => '${p['officer']}'.toLowerCase() == walletAddr.toLowerCase(),
        );
        pending.add({
          'officer': walletAddr,
          'active': active,
          'status': 'pending_chain',
          'proposedBy': address,
          'proposedAt': 1798761600000,
          'txHash': '0xtx_set_officer',
        });
        return http.Response(
          jsonEncode({'status': 'pending', 'txHash': '0xtx_set_officer'}),
          200,
        );
      case 'POST /api/v1/node/freeze':
        freezeBodies.add(body);
        final sig = '${body['ownerSig'] ?? ''}';
        if (sig.isEmpty) {
          final vec = Map<String, dynamic>.from(_eip712Vector('freeze_node'));
          if (tamperFreezeDigest) {
            vec['digest'] =
                '0xffffffffffffffffffffffffffffffffffffffffffffffffffffffffffffffff';
          }
          return http.Response(
            jsonEncode({
              'needsSignature': true,
              'owner': _ownerAddr,
              'typed_data': vec,
            }),
            200,
          );
        }
        return http.Response(
          jsonEncode({'status': 'pending', 'txHash': '0xtx_freeze_node'}),
          200,
        );
    }
    return http.Response('', 404);
  }

  void dispose() {
    events.dispose();
    _sseController.close();
    session.dispose();
  }
}

Future<void> _pumpOfficers(
  WidgetTester t,
  _OfficersHarness h, {
  Locale locale = const Locale('en'),
  Size size = const Size(1280, 1200),
}) async {
  t.view.physicalSize = size;
  t.view.devicePixelRatio = 1;
  addTearDown(t.view.reset);
  await t.pumpWidget(
    MaterialApp(
      locale: locale,
      localizationsDelegates: AppLocalizations.localizationsDelegates,
      supportedLocales: AppLocalizations.supportedLocales,
      home: NodeScope(
        session: h.session,
        events: h.events,
        child: const Scaffold(
          body: SingleChildScrollView(child: NodeOfficersPanel()),
        ),
      ),
    ),
  );
  await t.pumpAndSettle();
}

void main() {
  group('node_officers_models pure-Dart validation', () {
    test('rejects empty, malformed, zero, operator, duplicate active/pending',
        () {
      expect(validateOfficerCandidate(''), OfficerValidationIssue.empty);
      expect(
        validateOfficerCandidate('0x1234'),
        OfficerValidationIssue.invalidAddress,
      );
      expect(
        validateOfficerCandidate('0x0000000000000000000000000000000000000000'),
        OfficerValidationIssue.invalidAddress,
      );
      expect(
        validateOfficerCandidate(_nodeAddr, operatorAddr: _nodeAddr),
        OfficerValidationIssue.matchesOperator,
      );
      expect(
        validateOfficerCandidate(
          _officerAddr,
          existingOfficers: const [
            NodeOfficerEntry(wallet: _officerAddr, active: true),
          ],
        ),
        OfficerValidationIssue.alreadyActive,
      );
      expect(
        validateOfficerCandidate(
          _officerAddr,
          pendingProposals: const [
            NodeOfficerProposal(
              officer: _officerAddr,
              active: true,
              status: NodeOfficerProposalStatus.awaitingOwnerSig,
            ),
          ],
        ),
        OfficerValidationIssue.alreadyPending,
      );
      expect(
        validateOfficerCandidate(_officerAddr, operatorAddr: _nodeAddr),
        isNull,
      );
    });

    test('parses NodeOfficersSnapshot and NodeOwnerActionResult', () {
      final snap = NodeOfficersSnapshot.fromJson({
        'officers': [
          {'wallet': _officerAddr, 'active': true, 'blockNumber': 42},
        ],
        'pending': [
          {
            'officer': _officerAddr,
            'active': false,
            'status': 'pending_chain',
            'txHash': '0xabc',
          },
        ],
      });
      expect(snap.officers.single.blockNumber, 42);
      expect(snap.pending.single.pendingChain, isTrue);
      expect(snap.pending.single.txHash, '0xabc');

      final res = NodeOwnerActionResult.fromJson({
        'status': 'pending',
        'txHash': '0xdef',
      });
      expect(res.isSubmitted, isTrue);
    });
  });

  testWidgets('Admin proposes Officer (no wallet sign), cannot freeze, cancels',
      (t) async {
    final h = _OfficersHarness(
      roles: {NodeRole.operator},
      address: '0xaaaa000000000000000000000000000000000001',
    );
    addTearDown(h.dispose);
    await _pumpOfficers(t, h);

    // Operator cannot freeze.
    expect(find.text('Freeze node'), findsNothing);
    expect(
      find.textContaining('Only the Owner can freeze the node.'),
      findsOneWidget,
    );

    // An empty pending list takes no space.
    expect(find.text('Awaiting Owner signature'), findsNothing);

    // The dialog catches the Operator address and stays open.
    await t.tap(find.text('Propose Officer'));
    await t.pumpAndSettle();
    final field = find.widgetWithText(AppTextField, 'Officer wallet address');
    await t.enterText(field, _nodeAddr);
    await t.tap(find.text('Send proposal'));
    await t.pumpAndSettle();
    expect(
      find.text('The node’s Operator wallet cannot be an Officer.'),
      findsOneWidget,
    );

    expect(h.putBodies, isEmpty);

    // Propose valid Officer wallet -> persists awaiting_owner_sig, no wallet sign.
    await t.enterText(field, _officerAddr);
    await t.tap(find.text('Send proposal'));
    await t.pumpAndSettle();
    expect(find.byType(NodeAddOfficerDialog), findsNothing);

    expect(h.wallet.signTypedCalls, 0);
    expect(h.putBodies.last['officer'], _officerAddr);
    expect(h.putBodies.last['active'], isTrue);
    expect(h.putBodies.last.containsKey('ownerSig'), isFalse);
    expect(find.text('Awaiting Owner signature'), findsOneWidget);

    // Cancel pending proposal.
    final cancelBtn = find.text('Cancel proposal');
    await t.ensureVisible(cancelBtn);
    await t.tap(cancelBtn);
    await t.pumpAndSettle();

    expect(h.putBodies.last['cancelProposal'], isTrue);
    expect(find.text('Awaiting Owner signature'), findsNothing);
    expect(find.text(_officerAddr), findsNothing);
  });

  testWidgets(
      'Owner signs Admin proposal (set_officer_add vector + Who/What/Node summary) -> pending_chain -> SSE OfficerSet active -> removes Officer',
      (t) async {
    final h = _OfficersHarness(roles: {NodeRole.owner});
    h.pending.add({
      'officer': _officerAddr,
      'active': true,
      'status': 'awaiting_owner_sig',
      'proposedBy': '0xaaaa000000000000000000000000000000000001',
      'proposedAt': 1798761600000,
    });
    addTearDown(h.dispose);
    await _pumpOfficers(t, h);

    // 1. Owner reviews Admin proposal and signs SetOfficer (add).
    final reviewBtn = find.text('Review & sign');
    await t.ensureVisible(reviewBtn);
    await t.tap(reviewBtn);
    for (var i = 0; i < 6; i++) {
      await t.pump(const Duration(milliseconds: 100));
    }

    // Pre-signature summary: Who · What · Target node + verified digest.
    expect(find.text('Signer (Who)'), findsOneWidget);
    expect(
      find.textContaining('You are signing: Grant Officer role'),
      findsOneWidget,
    );
    expect(find.text('Target node'), findsOneWidget);
    expect(
      find.text('You are signing: Grant Officer role to $_officerAddr'),
      findsOneWidget,
    );
    expect(
      find.text('Kuzey Logistics · $_nodeAddr'),
      findsOneWidget,
    );
    expect(find.text('Digest matches the node'), findsOneWidget);

    await t.tap(find.text('Sign with wallet'));
    // pending_chain renders a pulsing StatusPill, so pump bounded frames.
    for (var i = 0; i < 6; i++) {
      await t.pump(const Duration(milliseconds: 100));
    }

    // The wallet started on another chain: signing moved it first.
    expect(h.wallet.switchCalls, 1);
    expect(h.wallet.signTypedCalls, 1);
    expect(h.putBodies.last['ownerSig'], '0xownersig_fui20');
    expect(h.putBodies.last['deadline'], '1798761600');
    expect(find.text('Pending on chain'), findsOneWidget);
    expect(find.textContaining('0xtx_set_officer'), findsOneWidget);

    // 2. Finalized OfficerSet arrives over SSE -> pending clears, Officer active.
    h.pending.clear();
    h.officers.add({
      'wallet': _officerAddr,
      'active': true,
      'blockNumber': 42000,
    });
    h.emitGovernanceEvent('OFFICER_SET');
    await t.pump(const Duration(seconds: 2));
    await t.pumpAndSettle();

    expect(find.text('Finalized at block #42000'), findsOneWidget);
    expect(find.text('Active'), findsOneWidget);

    // 3. Owner removes Officer (set_officer_remove vector).
    final removeBtn = find.text('Remove Officer');
    await t.ensureVisible(removeBtn);
    await t.tap(removeBtn);
    for (var i = 0; i < 6; i++) {
      await t.pump(const Duration(milliseconds: 100));
    }
    expect(
      find.text('You are signing: Revoke Officer role from $_officerAddr'),
      findsOneWidget,
    );
    expect(find.text('Digest matches the node'), findsOneWidget);

    await t.tap(find.text('Sign with wallet'));
    for (var i = 0; i < 6; i++) {
      await t.pump(const Duration(milliseconds: 100));
    }
    expect(h.putBodies.last['active'], isFalse);
    expect(h.putBodies.last['ownerSig'], '0xownersig_fui20');
  });

  testWidgets('a refused network switch stops the signature; retry works',
      (t) async {
    final h = _OfficersHarness(
      roles: {NodeRole.owner},
      wallet: _TestWallet()..refuseSwitch = true,
    );
    h.pending.add({
      'officer': _officerAddr,
      'active': true,
      'status': 'awaiting_owner_sig',
      'proposedBy': '0xaaaa000000000000000000000000000000000001',
      'proposedAt': 1798761600000,
    });
    addTearDown(h.dispose);
    await _pumpOfficers(t, h);

    Future<void> tapAndPump(Finder f) async {
      await t.ensureVisible(f);
      await t.tap(f);
      for (var i = 0; i < 6; i++) {
        await t.pump(const Duration(milliseconds: 100));
      }
    }

    await tapAndPump(find.text('Review & sign'));
    await tapAndPump(find.text('Sign with wallet'));
    expect(h.wallet.switchCalls, 1);
    expect(h.wallet.signTypedCalls, 0);
    expect(
      find.textContaining('Could not switch to Monad Testnet'),
      findsOneWidget,
    );

    h.wallet.refuseSwitch = false;
    await tapAndPump(find.text('Sign with wallet'));
    expect(h.wallet.signTypedCalls, 1);
  });

  testWidgets('Owner adds an Officer from the dialog and signs right away',
      (t) async {
    final h = _OfficersHarness(
      roles: {NodeRole.owner},
      wallet: _TestWallet()..activeChainId = kMonadTestnetChainId,
    );
    addTearDown(h.dispose);
    await _pumpOfficers(t, h);

    await t.tap(find.text('Add Officer'));
    await t.pumpAndSettle();
    await t.enterText(
      find.widgetWithText(AppTextField, 'Officer wallet address'),
      _officerAddr,
    );
    await t.tap(find.text('Review & sign'));
    for (var i = 0; i < 6; i++) {
      await t.pump(const Duration(milliseconds: 100));
    }
    await t.tap(find.text('Sign with wallet'));
    for (var i = 0; i < 6; i++) {
      await t.pump(const Duration(milliseconds: 100));
    }
    expect(h.putBodies.last['officer'], _officerAddr);
    expect(h.putBodies.last['ownerSig'], '0xownersig_fui20');
    expect(find.text('Pending on chain'), findsOneWidget);
  });

  testWidgets('a frozen node only shows the note and the list', (t) async {
    final h = _OfficersHarness(roles: {NodeRole.owner})..frozen = true;
    addTearDown(h.dispose);
    await _pumpOfficers(t, h);
    expect(find.textContaining('permanently frozen'), findsOneWidget);
    expect(find.text('This node is not registered on chain.'), findsNothing);
    expect(find.text('Add Officer'), findsNothing);
    expect(find.text('Freeze node'), findsNothing);
  });

  testWidgets(
      'Owner emergency Freeze Node: double confirm (FREEZE), tampered digest guard, and valid freeze_node vector',
      (t) async {
    final h = _OfficersHarness(roles: {NodeRole.owner});
    addTearDown(h.dispose);
    await _pumpOfficers(t, h);

    // 1. Tampered digest blocks the Sign button.
    h.tamperFreezeDigest = true;
    final freezeBtn = find.text('Freeze node');
    await t.ensureVisible(freezeBtn);
    await t.tap(freezeBtn);
    await t.pumpAndSettle();

    expect(find.text('Emergency freeze this node?'), findsOneWidget);
    expect(find.textContaining('This action is permanent.'), findsOneWidget);
    DestructiveButton confirmCta() => t.widget<DestructiveButton>(
          find.widgetWithText(DestructiveButton, 'Continue to Owner signature'),
        );
    expect(confirmCta().onPressed, isNull);

    await t.tap(
      find.descendant(
        of: find.widgetWithText(
          SettingsRow,
          'Step 1 — Acknowledge immediate halt',
        ),
        matching: find.byType(ToggleSwitch),
      ),
    );
    await t.pump();
    expect(confirmCta().onPressed, isNull);

    final phraseField = find.widgetWithText(
      AppTextField,
      'Step 2 — Type FREEZE to proceed to EIP-712 signature',
    );
    await t.enterText(phraseField, 'freeze');
    await t.pump();
    expect(confirmCta().onPressed, isNotNull);

    await t.tap(find.text('Continue to Owner signature'));
    for (var i = 0; i < 6; i++) {
      await t.pump(const Duration(milliseconds: 100));
    }

    // Tampered digest must keep Sign with wallet disabled.
    final signBtn = t.widget<PrimaryButton>(
      find.widgetWithText(PrimaryButton, 'Sign with wallet'),
    );
    expect(signBtn.onPressed, isNull);
    await t.tap(find.text('Cancel'));
    await t.pumpAndSettle();

    // 2. Real freeze_node vector succeeds and submits FreezeNode signature.
    h.tamperFreezeDigest = false;
    await t.ensureVisible(freezeBtn);
    await t.tap(freezeBtn);
    await t.pumpAndSettle();

    await t.tap(
      find.descendant(
        of: find.widgetWithText(
          SettingsRow,
          'Step 1 — Acknowledge immediate halt',
        ),
        matching: find.byType(ToggleSwitch),
      ),
    );
    await t.enterText(
      find.widgetWithText(
        AppTextField,
        'Step 2 — Type FREEZE to proceed to EIP-712 signature',
      ),
      'FREEZE',
    );
    await t.pump();
    await t.tap(find.text('Continue to Owner signature'));
    for (var i = 0; i < 6; i++) {
      await t.pump(const Duration(milliseconds: 100));
    }

    expect(
      find.text(
        'You are signing: Emergency freeze node (stops all operations)',
      ),
      findsOneWidget,
    );
    expect(find.text('Digest matches the node'), findsOneWidget);

    await t.tap(find.text('Sign with wallet'));
    await t.pumpAndSettle();

    expect(h.freezeBodies.last['deadline'], '1798761600');
    expect(h.freezeBodies.last['ownerSig'], '0xownersig_fui20');
    expect(
      find.textContaining('0xtx_freeze_node'),
      findsOneWidget,
    );
  });

  testWidgets(
      'Responsive layout renders without overflow (360 TR / 768 TR / 1440 EN)',
      (t) async {
    final cases = [
      (const Size(360, 900), const Locale('tr')),
      (const Size(768, 960), const Locale('tr')),
      (const Size(1440, 1000), const Locale('en')),
    ];
    for (final (size, locale) in cases) {
      final h = _OfficersHarness(roles: {NodeRole.owner});
      h.pending.add({
        'officer': _officerAddr,
        'active': true,
        'status': 'awaiting_owner_sig',
        'proposedBy': _nodeAddr,
        'proposedAt': 1798761600000,
      });
      h.officers.add({
        'wallet': '0x4444444444444444444444444444444444444444',
        'active': true,
        'blockNumber': 10240,
      });
      addTearDown(h.dispose);
      await _pumpOfficers(t, h, size: size, locale: locale);
      expect(t.takeException(), isNull, reason: 'overflow at $size $locale');
    }
  });

  tearDownAll(() => Timer.run(() {}));
}
