// Embassy node Settings tests (F-UI-17, FR-W5):
// - Pure-Dart cloud LLM host detection, URL/CIDR validation, snapshot overrides
// - RBAC routing for /settings and /officers (Owner/Operator only)
// - Save settings + Test connection (ok & LLM_UNREACHABLE)
// - Risk #6 double-confirmation Cloud LLM dialog (Step 1 toggle + Step 2 "CLOUD")
// - Owner read-only mode, finalized Officer list, and F-UI-20 link
// - Deployment credential lock (omits provider/baseUrl on save)
// - Responsive layout checks at 360px TR, 768px TR, and 1440px EN
import 'dart:async';
import 'dart:convert';

import 'package:agent_tale_core/agent_tale_core.dart';
import 'package:agent_tale_embassy_ui/agent_tale_embassy_ui.dart';
import 'package:flutter/material.dart';
import 'package:flutter/services.dart';
import 'package:flutter_test/flutter_test.dart';
import 'package:http/http.dart' as http;
import 'package:http/testing.dart';

class _NoopWallet implements NodeWallet {
  @override
  Future<String?> connect() async => null;

  @override
  Future<String?> personalSign(String message) async => null;

  @override
  Future<String?> signTypedData(String json, {String? signer}) async => null;

  @override
  Future<int?> chainId() async => kMonadTestnetChainId;

  @override
  Future<void> switchToMonad() async {}
}

class _Push extends Fake implements BrowserPush {
  String endpoint = '';

  @override
  BrowserPushPermission get permission => endpoint.isEmpty
      ? BrowserPushPermission.prompt
      : BrowserPushPermission.granted;

  @override
  Future<String> currentEndpoint() async => endpoint;

  @override
  Future<Map<String, dynamic>> subscribe(String vapidKey) async =>
      {'endpoint': endpoint = 'https://push.example/1'};

  @override
  Future<String> unsubscribe() async {
    final was = endpoint;
    endpoint = '';
    return was;
  }
}

class _SettingsHarness {
  _SettingsHarness({
    required this.roles,
    this.credentialLocked = false,
  }) {
    api = NodeApi(baseUrl: 'https://node.test', client: MockClient(_handle))
      ..token = 'tok';
    session = NodeSession(api: api, wallet: _NoopWallet())..roles = roles;
    events = NodeEventStream(
      api: api,
      opener: (_, __) => StreamController<List<int>>().stream,
      delay: (_) async {},
    );
  }

  final Set<NodeRole> roles;
  final bool credentialLocked;
  bool cloudEnabled = false;
  bool testFailsUnreachable = false;
  bool officersUnavailable = false;
  bool saveFails = false;
  bool testUnsupported = false;
  final requests = <String>[];
  bool? rotation;
  Map<String, dynamic>? pushBody;

  late final NodeApi api;
  late final NodeSession session;
  late final NodeEventStream events;

  Map<String, dynamic>? lastPutBody;
  Map<String, dynamic>? lastTestBody;

  Map<String, dynamic> _settingsResponse({
    Map<String, dynamic>? overrides,
    bool restartRequired = false,
  }) =>
      {
        'llm': {
          'provider': 'ollama',
          'baseUrl': 'http://ollama:11434/v1',
          'model': 'phi-3.5-mini',
          'cloudEnabled': cloudEnabled,
          'credentialLocked': credentialLocked,
        },
        'defaultDataClass': 'internal',
        'cidrs': ['172.20.0.0/16'],
        'notifications': {
          'panelEnabled': true,
          'approvals': true,
          'approvalReminders': true,
          'deliveries': true,
          'agreements': true,
          'health': true,
          'supportedChannels': ['panel'],
          'unsupportedChannels': ['email', 'slack', 'webhook', 'mobile_push'],
        },
        if (overrides != null) 'savedOverrides': overrides,
        if (restartRequired) 'restartRequired': true,
      };

  Future<http.Response> _handle(http.Request req) async {
    final body = req.body.isEmpty
        ? <String, dynamic>{}
        : jsonDecode(req.body) as Map<String, dynamic>;
    requests.add(req.url.path);
    switch ('${req.method} ${req.url.path}') {
      case 'GET /api/v1/health':
        return http.Response('{"status":"ok","llm":"ok"}', 200);
      case 'GET /api/v1/notifications/push':
        return http.Response('{"enabled":true,"public_key":"KEY"}', 200);
      case 'POST /api/v1/notifications/push/subscriptions':
        pushBody = body;
        return http.Response('{"ok":true}', 200);
      case 'DELETE /api/v1/notifications/push/subscriptions':
        pushBody = null;
        return http.Response('{"ok":true}', 200);
      case 'GET /api/v1/settings':
        return http.Response(jsonEncode(_settingsResponse()), 200);
      case 'PUT /api/v1/settings':
        lastPutBody = body;
        if (saveFails) {
          return http.Response(
            jsonEncode({
              'code': 'SERVICE_UNAVAILABLE',
              'message': 'Cannot write settings.',
            }),
            503,
          );
        }
        return http.Response(
          jsonEncode(
            _settingsResponse(overrides: body, restartRequired: true),
          ),
          200,
        );
      case 'POST /api/v1/settings/llm/test':
        lastTestBody = body;
        if (testUnsupported) return http.Response('{}', 404);
        if (testFailsUnreachable) {
          return http.Response(
            jsonEncode({
              'code': 'LLM_UNREACHABLE',
              'message': 'LLM runtime is unreachable.',
              'next_step': 'Check Ollama at Settings > LLM.',
              'request_id': 'req-llm-1',
            }),
            503,
          );
        }
        return http.Response(
          jsonEncode({
            'ok': true,
            'status': 'ok',
            'httpStatus': 200,
            'latencyMs': 18,
            'provider': body['provider'] ?? 'ollama',
            'endpoint': body['baseUrl'] ?? 'http://ollama:11434/v1',
            'model': body['model'] ?? 'phi-3.5-mini',
            'models': ['phi-3.5-mini', 'llama3.1:8b'],
            'modelFound': true,
          }),
          200,
        );
      case 'GET /api/v1/officers':
        if (officersUnavailable) {
          return http.Response(
            jsonEncode({
              'code': 'SERVICE_UNAVAILABLE',
              'message': 'Unavailable',
              'next_step': 'Check DB',
              'request_id': 'req-off',
            }),
            503,
          );
        }
        return http.Response(
          jsonEncode({
            'officers': [
              {
                'wallet': '0x4444444444444444444444444444444444444444',
                'active': true,
                'blockNumber': 10240,
              },
              {
                'wallet': '0x5555555555555555555555555555555555555555',
                'active': false,
                'blockNumber': 9900,
              },
            ],
          }),
          200,
        );
      case 'POST /api/v1/node/rotate-key':
        rotation = jsonDecode(req.body)['compromised'] as bool;
        return http.Response(jsonEncode({'status': 'pending'}), 200);
      case 'GET /api/v1/node':
        return http.Response(
          jsonEncode({
            'displayName': 'Kuzey Logistics',
            'keyVersion': rotation == null ? 1 : 2,
            'operatorAddr': '0x1111111111111111111111111111111111111111',
            'ownerAddr': '0x2222222222222222222222222222222222222222',
            'registered': true,
          }),
          200,
        );
    }
    return http.Response('', 404);
  }

  void dispose() {
    events.dispose();
    session.dispose();
  }
}

Future<void> _pumpScreen(
  WidgetTester t,
  _SettingsHarness h, {
  Locale locale = const Locale('en'),
  Size size = const Size(1280, 960),
  double scale = 1,
  String? tab,
  bool dark = false,
}) async {
  t.view.physicalSize = size;
  t.view.devicePixelRatio = 1;
  addTearDown(t.view.reset);
  await t.pumpWidget(
    MaterialApp(
      locale: locale,
      localizationsDelegates: AppLocalizations.localizationsDelegates,
      supportedLocales: AppLocalizations.supportedLocales,
      theme: NodeDesign.themeFor(dark ? AppColors.dark : AppColors.light),
      builder: (context, child) => MediaQuery(
        data: MediaQuery.of(context)
            .copyWith(textScaler: TextScaler.linear(scale)),
        child: NodeDesign(child: child!),
      ),
      home: NodeScope(
        session: h.session,
        events: h.events,
        child: Scaffold(
          body: NodeSettingsScreen(tab: tab),
        ),
      ),
    ),
  );
  await t.pumpAndSettle();
}

Future<void> _select(WidgetTester t, String section) async {
  final row = find.byKey(ValueKey('settings-$section'));
  await t.ensureVisible(row);
  await t.tap(row);
  await t.pumpAndSettle();
}

void main() {
  group('node_settings_models validation & cloud checks', () {
    test('detects hosted cloud LLM endpoints and anthropic provider', () {
      expect(isCloudLlmEndpoint('https://api.openai.com/v1'), isTrue);
      expect(isCloudLlmEndpoint('https://eu.api.openai.com/v1'), isTrue);
      expect(isCloudLlmEndpoint('https://api.anthropic.com/v1'), isTrue);
      expect(isCloudLlmEndpoint('http://ollama:11434/v1'), isFalse);
      expect(isCloudLlmEndpoint('http://127.0.0.1:11434/v1'), isFalse);
      expect(
        isCloudLlmConfig(provider: 'anthropic', baseUrl: ''),
        isTrue,
      );
      expect(
        isCloudLlmConfig(
          provider: 'ollama',
          baseUrl: 'http://ollama:11434/v1',
        ),
        isFalse,
      );
    });

    test('validates LLM base URLs and CIDR prefixes', () {
      expect(isValidLlmBaseUrl('http://ollama:11434/v1'), isTrue);
      expect(isValidLlmBaseUrl('https://llm.internal.example/v1'), isTrue);
      expect(isValidLlmBaseUrl('https://user:pass@host/v1'), isFalse);
      expect(isValidLlmBaseUrl('https://host/v1?key=1'), isFalse);
      expect(isValidLlmBaseUrl('ftp://host/v1'), isFalse);

      expect(isValidCidrPrefix('172.20.0.0/16'), isTrue);
      expect(isValidCidrPrefix('10.0.0.1/32'), isTrue);
      expect(isValidCidrPrefix('fd00::/8'), isTrue);
      expect(isValidCidrPrefix('172.20.0.0'), isFalse);
      expect(isValidCidrPrefix('999.0.0.1/24'), isFalse);
      expect(parseCidrsInput('10.0.0.0/8, 172.20.0.0/16\n192.168.1.0/24'), [
        '10.0.0.0/8',
        '172.20.0.0/16',
        '192.168.1.0/24',
      ]);
    });

    test('merges savedOverrides into effective getters', () {
      final snap = NodeSettingsSnapshot.fromJson({
        'llm': {
          'provider': 'ollama',
          'baseUrl': 'http://ollama:11434/v1',
          'model': 'old',
          'cloudEnabled': false,
        },
        'defaultDataClass': 'auto',
        'cidrs': ['10.0.0.0/8'],
        'savedOverrides': {
          'llm': {'model': 'llama3.1:8b'},
          'defaultDataClass': 'confidential',
        },
      });
      expect(snap.effectiveLlm.model, 'llama3.1:8b');
      expect(snap.effectiveDefaultDataClass, 'confidential');
      expect(snap.hasPendingRestart, isTrue);
    });
  });

  group('RBAC routing for /settings and /officers', () {
    test('allows Owner and Operator; blocks Officer and Auditor', () {
      expect(nodeRouteAllowed('/settings', {NodeRole.operator}), isTrue);
      expect(nodeRouteAllowed('/settings', {NodeRole.owner}), isTrue);
      expect(nodeRouteAllowed('/settings', {NodeRole.officer}), isFalse);
      expect(nodeRouteAllowed('/settings', {NodeRole.auditor}), isFalse);

      expect(nodeRouteAllowed('/officers', {NodeRole.owner}), isTrue);
      expect(nodeRouteAllowed('/officers', {NodeRole.operator}), isTrue);
      expect(nodeRouteAllowed('/officers', {NodeRole.officer}), isFalse);
      expect(nodeRouteAllowed('/officers', {NodeRole.auditor}), isFalse);
      expect(nodeHomeFor({NodeRole.officer}), '/agreements');
    });
  });

  testWidgets('Emergency rotation needs confirmation and clears after finality',
      (
    t,
  ) async {
    final h = _SettingsHarness(roles: {NodeRole.operator});
    addTearDown(h.dispose);
    await _pumpScreen(t, h);
    await _select(t, 'identity');
    final rotate = find.text('Rotate key');
    await t.ensureVisible(rotate);
    await t.tap(rotate);
    await t.pumpAndSettle();
    await t.tap(find.text('The old key is compromised'));
    await t.pumpAndSettle();
    await t.tap(rotate.last, warnIfMissed: false);
    await t.pumpAndSettle();
    expect(h.rotation, isNull);
    await t.tap(find.textContaining('I understand that jobs'));
    await t.pumpAndSettle();
    await t.tap(rotate.last);
    await t.pumpAndSettle();
    expect(h.rotation, isTrue);
    expect(find.textContaining('pending on chain'), findsNothing);
  });

  testWidgets('Operator tests LLM connection (ok & 503) and saves settings', (
    t,
  ) async {
    final h = _SettingsHarness(roles: {NodeRole.operator});
    addTearDown(h.dispose);
    await _pumpScreen(t, h);

    // Test connection succeeds and renders latency + models count.
    await t.tap(find.text('Test connection'));
    await t.pumpAndSettle();
    expect(h.lastTestBody?['provider'], 'ollama');
    expect(
      find.text('Connection succeeded in 18 ms (2 models reported).'),
      findsOneWidget,
    );

    // 503 surfaces Error Catalogue LLM_UNREACHABLE.
    h.testFailsUnreachable = true;
    await t.tap(find.text('Test connection'));
    await t.pumpAndSettle();
    expect(find.text('LLM runtime is unreachable.'), findsOneWidget);
    expect(find.textContaining('req-llm-1'), findsOneWidget);

    // Edit model ID, then save.
    final modelField = find.byKey(const ValueKey('settings-field-model'));
    await t.enterText(modelField, 'llama3.1:8b');
    await t.pump();

    expect(find.text('LLM runtime is unreachable.'), findsNothing);
    await t.tap(find.text('Save'));
    await t.pumpAndSettle();
    expect(h.lastPutBody, {
      'llm': {'model': 'llama3.1:8b'},
    });
    // Only the changed field names the value that is still running.
    expect(find.text('In use now: phi-3.5-mini'), findsOneWidget);
    expect(find.textContaining('In use now'), findsOneWidget);
    expect(
      find.text(
        'Saved changes will apply when the node restarts.',
      ),
      findsOneWidget,
    );
  });

  testWidgets('Risk #6: Cloud LLM toggle requires double confirmation', (
    t,
  ) async {
    final h = _SettingsHarness(roles: {NodeRole.operator});
    addTearDown(h.dispose);
    await _pumpScreen(t, h);

    final cloudSwitch = find.descendant(
      of: find.widgetWithText(NodeSettingRow, 'Allow cloud LLM'),
      matching: find.byType(ToggleSwitch),
    );
    await t.ensureVisible(cloudSwitch);
    await t.tap(cloudSwitch);
    await t.pumpAndSettle();

    expect(find.text('Enable cloud LLM opt-in?'), findsOneWidget);
    DestructiveButton confirmButton() => t.widget<DestructiveButton>(
          find.widgetWithText(DestructiveButton, 'Enable cloud LLM'),
        );

    // Initially disabled.
    expect(confirmButton().onPressed, isNull);

    // Only Step 1 checked -> still disabled.
    await t.tap(
      find.descendant(
        of: find.widgetWithText(
          SettingsRow,
          'Step 1 — Acknowledge external data transfer',
        ),
        matching: find.byType(ToggleSwitch),
      ),
    );
    await t.pump();
    expect(confirmButton().onPressed, isNull);

    // Wrong keyword -> still disabled.
    final phraseField =
        find.widgetWithText(AppTextField, 'Step 2 — Type CLOUD to confirm');
    await t.enterText(phraseField, 'YES');
    await t.pump();
    expect(confirmButton().onPressed, isNull);

    // Exact keyword CLOUD -> confirm button becomes active.
    await t.enterText(phraseField, 'cloud');
    await t.pump();
    expect(confirmButton().onPressed, isNotNull);

    await t.tap(find.widgetWithText(DestructiveButton, 'Enable cloud LLM'));
    await t.pumpAndSettle();

    // Cloud warning note now visible, and Save sends cloudEnabled: true.
    expect(
      find.textContaining('Cloud LLM opt-in is enabled.'),
      findsOneWidget,
    );
    final saveBtn = find.text('Save');
    await t.ensureVisible(saveBtn);
    await t.tap(saveBtn);
    await t.pumpAndSettle();
    expect(h.lastPutBody?['llm']?['cloudEnabled'], isTrue);
  });

  testWidgets('Owner views read-only settings and manages Officers in place', (
    t,
  ) async {
    final h = _SettingsHarness(roles: {NodeRole.owner});
    addTearDown(h.dispose);
    await _pumpScreen(t, h);

    expect(
      find.textContaining('Viewing as Owner (read-only).'),
      findsOneWidget,
    );
    expect(find.text('Save'), findsNothing);
    await _select(t, 'roles');
    expect(
      find.text('0x4444444444444444444444444444444444444444'),
      findsOneWidget,
    );
    expect(find.text('Active'), findsOneWidget);
    expect(find.text('Revoked'), findsOneWidget);
    expect(find.text('Out of scope'), findsNothing);

    // No detour to another page: the freeze action is here.
    expect(find.text('Manage permissions'), findsNothing);
    expect(find.text('Freeze node'), findsWidgets);
  });

  testWidgets(
      'Credential lock keeps provider/URL locked and omits them on save', (
    t,
  ) async {
    final h = _SettingsHarness(
      roles: {NodeRole.operator},
      credentialLocked: true,
    );
    addTearDown(h.dispose);
    await _pumpScreen(t, h);

    expect(
      find.textContaining('Provider and endpoint URL are locked'),
      findsOneWidget,
    );
    final modelField = find.byKey(const ValueKey('settings-field-model'));
    await t.enterText(modelField, 'llama3.1:70b');
    await t.pump();

    final saveBtn = find.text('Save');
    await t.ensureVisible(saveBtn);
    await t.tap(saveBtn);
    await t.pumpAndSettle();

    final llm = h.lastPutBody?['llm'] as Map<String, dynamic>?;
    expect(llm?['model'], 'llama3.1:70b');
    expect(llm?.containsKey('provider'), isFalse);
    expect(llm?.containsKey('baseUrl'), isFalse);
  });

  testWidgets(
      'Responsive layout renders without overflow (360 TR / 768 TR / 1440 EN)',
      (
    t,
  ) async {
    final cases = [
      (const Size(360, 840), const Locale('tr')),
      (const Size(768, 960), const Locale('tr')),
      (const Size(1440, 960), const Locale('en')),
    ];
    for (final (size, locale) in cases) {
      final h = _SettingsHarness(roles: {NodeRole.operator});
      addTearDown(h.dispose);
      await _pumpScreen(t, h, size: size, locale: locale);
      expect(t.takeException(), isNull, reason: 'overflow at $size $locale');
    }
  });

  test('applied overrides no longer require a restart', () {
    final values = {
      'llm': {'provider': 'foundry', 'model': 'm'},
      'cidrs': ['10.0.0.0/8', '::1/128'],
    };
    final s = NodeSettingsSnapshot.fromJson({
      ...values,
      'savedOverrides': {
        ...values,
        'llm': {'provider': 'foundry-local', 'model': 'm'},
        'cidrs': ['::1/128', '10.0.0.0/8'],
      },
    });
    expect(s.hasPendingRestart, isFalse);
  });

  testWidgets('network rows validate and save only the CIDR change', (t) async {
    final h = _SettingsHarness(roles: {NodeRole.operator});
    addTearDown(h.dispose);
    await _pumpScreen(t, h, tab: 'data');
    await t.tap(find.text('Add network'));
    await t.pumpAndSettle();
    final row = find.byKey(const ValueKey('settings-field-cidr-2'));
    await t.enterText(row, 'invalid');
    await t.pump();
    await t.tap(find.text('Save'));
    await t.pumpAndSettle();
    expect(find.textContaining('Invalid CIDR'), findsOneWidget);
    expect(h.lastPutBody, isNull);
    await t.enterText(row, 'fd00::/8');
    await t.pump();
    await t.tap(find.byTooltip('Remove network 1'));
    await t.pumpAndSettle();
    await t.tap(find.text('Save'));
    await t.pumpAndSettle();
    expect(h.lastPutBody, {
      'cidrs': ['fd00::/8'],
    });
    expect(find.text('Save'), findsNothing);
  });

  testWidgets('mobile list returns to the draft or discards it', (t) async {
    final h = _SettingsHarness(roles: {NodeRole.operator});
    addTearDown(h.dispose);
    await _pumpScreen(t, h, size: const Size(390, 900));
    expect(find.byType(AppTextField), findsNothing);
    await _select(t, 'model');
    await t.enterText(
      find.byKey(const ValueKey('settings-field-model')),
      'temp',
    );
    await t.pumpAndSettle();
    expect(t.testTextInput.isVisible, isTrue);
    await t.tap(find.text('Back to Settings'));
    await t.pumpAndSettle();
    await t.tap(find.text('Keep editing'));
    await t.pumpAndSettle();
    expect(find.text('temp'), findsOneWidget);
    await t.tap(find.text('Discard changes'));
    await t.pumpAndSettle();
    expect(find.text('temp'), findsNothing);
    await t.tap(find.text('Back to Settings'));
    await t.pumpAndSettle();
    expect(find.byKey(const ValueKey('settings-data')), findsOneWidget);
  });

  for (final width in [360.0, 390.0, 768.0, 1024.0, 1440.0]) {
    testWidgets('All sections, large text at $width', (t) async {
      final h = _SettingsHarness(roles: {NodeRole.operator});
      addTearDown(h.dispose);
      for (final tab in [
        'model',
        'data',
        'notifications',
        'identity',
        'roles',
      ]) {
        await _pumpScreen(
          t,
          h,
          size: Size(width, 920),
          locale: Locale(width == 390 || width == 1024 ? 'en' : 'tr'),
          tab: tab,
          dark: width == 390 || width == 768,
          scale: 2,
        );
        expect(t.takeException(), isNull, reason: tab);
      }
    });
  }

  testWidgets('failed writes preserve the draft for retry', (t) async {
    final h = _SettingsHarness(roles: {NodeRole.operator})..saveFails = true;
    addTearDown(h.dispose);
    await _pumpScreen(t, h);
    await t.enterText(
      find.byKey(const ValueKey('settings-field-model')),
      'retry-model',
    );
    await t.pump();
    await t.tap(find.text('Save'));
    await t.pumpAndSettle();
    expect(find.text('Cannot write settings.'), findsOneWidget);
    expect(find.text('retry-model'), findsOneWidget);
    h.saveFails = false;
    await t.tap(find.text('Save'));
    await t.pumpAndSettle();
    expect(find.text('Restart pending'), findsOneWidget);
    expect(find.text('Save'), findsNothing);
  });

  testWidgets('legacy health does not claim the draft passed a probe',
      (t) async {
    final h = _SettingsHarness(roles: {NodeRole.operator})
      ..testUnsupported = true;
    addTearDown(h.dispose);
    await _pumpScreen(t, h);
    await t.tap(find.text('Test connection'));
    await t.pumpAndSettle();
    expect(find.textContaining('were not tested'), findsOneWidget);
    expect(h.lastPutBody, isNull);
  });

  testWidgets(
      'keyboard navigation opens sections and isolates a failed officer request',
      (t) async {
    final h = _SettingsHarness(roles: {NodeRole.operator})
      ..officersUnavailable = true;
    addTearDown(h.dispose);
    await _pumpScreen(t, h);
    expect(h.requests, isNot(contains('/api/v1/officers')));
    await t.sendKeyEvent(LogicalKeyboardKey.tab);
    await t.sendKeyEvent(LogicalKeyboardKey.tab);
    await t.sendKeyEvent(LogicalKeyboardKey.enter);
    await t.pumpAndSettle();
    expect(find.text('Add network'), findsOneWidget);
    await _select(t, 'roles');
    expect(find.text('Retry'), findsOneWidget);
    h.officersUnavailable = false;
    await t.tap(find.text('Retry'));
    await t.pumpAndSettle();
    expect(find.text('Active'), findsOneWidget);
    await _select(t, 'model');
    expect(find.text('Model ID'), findsOneWidget);
  });

  testWidgets('fields share one column and height; the live model leads',
      (t) async {
    final h = _SettingsHarness(roles: {NodeRole.operator});
    addTearDown(h.dispose);
    await _pumpScreen(t, h, locale: const Locale('tr'));
    final provider = t.getRect(find.byType(AppDropdown<String>));
    final model = t.getRect(find.byKey(const ValueKey('settings-field-model')));
    final url = t.getRect(find.byKey(const ValueKey('settings-field-url')));
    expect(provider.width, NodeSettingRow.controlWidth);
    for (final field in [model, url]) {
      expect(field.left, provider.left);
      expect(field.width, provider.width);
      expect(field.height, closeTo(provider.height, 1));
    }
    // Menu entry and section title, with the Turkish letters intact.
    expect(find.text('Dil modeli'), findsNWidgets(2));
    expect(find.text('DIL MODELI'), findsNothing);
    expect(find.text('Şu anda etkin'), findsOneWidget);
    expect(find.text('Çalışıyor'), findsOneWidget);
  });

  testWidgets('narrow rows stack and the save bar fits at large text',
      (t) async {
    final h = _SettingsHarness(roles: {NodeRole.operator});
    addTearDown(h.dispose);
    await _pumpScreen(
      t,
      h,
      size: const Size(360, 900),
      locale: const Locale('tr'),
      tab: 'model',
      scale: 2,
    );
    final field = find.byKey(const ValueKey('settings-field-model'));
    expect(
      t.getTopLeft(field).dy,
      greaterThan(t.getBottomLeft(find.text('Model kimliği')).dy),
    );
    await t.enterText(field, 'yeni');
    await t.pumpAndSettle();
    expect(find.text('Kaydet'), findsOneWidget);
    expect(t.takeException(), isNull);
  });

  testWidgets('FR-W5: notification preferences save live and note scope',
      (t) async {
    final h = _SettingsHarness(roles: {NodeRole.operator});
    addTearDown(h.dispose);
    await _pumpScreen(t, h, tab: 'notifications');
    expect(
      find.textContaining('Email, Slack and webhook are not supported'),
      findsOneWidget,
    );
    await t.tap(find.byKey(const ValueKey('settings-notif-reminders')));
    await t.pumpAndSettle();
    await t.tap(find.text('Save'));
    await t.pumpAndSettle();
    final notif = h.lastPutBody?['notifications'] as Map<String, dynamic>?;
    expect(notif?['panelEnabled'], isTrue);
    expect(notif?['approvalReminders'], isFalse);
  });

  for (final width in [375.0, 1280.0]) {
    testWidgets('Anyone turns notifications on for their own browser, $width',
        (t) async {
      final push = _Push();
      BrowserPush.instance = push;
      addTearDown(() => BrowserPush.instance = BrowserPush());
      // An Officer cannot edit the node's settings, but can do this.
      final h = _SettingsHarness(roles: {NodeRole.officer});
      addTearDown(h.dispose);
      await _pumpScreen(
        t,
        h,
        size: Size(width, 1600),
        locale: const Locale('tr'),
        tab: 'notifications',
      );
      final toggle = find.byKey(const ValueKey('settings-notif-push'));
      await t.ensureVisible(toggle);
      expect(push.endpoint, isEmpty, reason: 'no permission question on load');
      await t.tap(toggle);
      await t.pumpAndSettle();
      expect(h.pushBody, {'endpoint': 'https://push.example/1', 'lang': 'tr'});
      expect(find.textContaining('Bu tarayıcıda açık'), findsOneWidget);
      await t.tap(toggle);
      await t.pumpAndSettle();
      expect(h.pushBody, isNull);
      expect(t.takeException(), isNull);
    });
  }

  tearDownAll(() => Timer.run(() {}));
}
