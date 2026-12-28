// Audit Trail tests (F-UI-15, SDD Fig 23, F-STO-06..09, UC-16, UC-17):
// - Pure-Dart date filter, hash-chain entry, verify result & signed JSONL export
// - Adım 1: date/type/actor/object filters, cursor paging, entry detail sheet
//   with prev_hash -> entry_hash
// - Adım 2: Verify integrity (intact + tamper broken idx #5 highlight) and
//   Ed25519-signed JSONL export download + RBAC boundary
// - Responsive zero-overflow checks at 360px TR, 768px TR, and 1440px EN.
import 'dart:convert';

import 'package:agent_tale_core/agent_tale_core.dart';
import 'package:agent_tale_core/widgets/app_pressable.dart';
import 'package:agent_tale_embassy_ui/agent_tale_embassy_ui.dart';
import 'package:agent_tale_embassy_ui/view/widget/node/common/node_expandable_section.dart';
import 'package:flutter/material.dart';
import 'package:flutter/rendering.dart';
import 'package:flutter_test/flutter_test.dart';
import 'package:http/http.dart' as http;
import 'package:http/testing.dart';

const _auditorWallet = '0x7777777777777777777777777777777777777777';
const _officerWallet = '0x9999999999999999999999999999999999999999';
const _hashZero =
    '0000000000000000000000000000000000000000000000000000000000000000';
const _hash1 =
    '1111111111111111111111111111111111111111111111111111111111111111';
const _hash5 =
    '5555555555555555555555555555555555555555555555555555555555555555';

Map<String, dynamic> _entryJson(
  int idx, {
  String type = 'REPORT_APPROVED',
  String actor = _officerWallet,
  String prevHash = _hash1,
  String entryHash = _hash5,
  Map<String, String> refs = const {'agreement': '0xag1', 'report_id': 'rep-5'},
}) =>
    {
      'idx': idx,
      'ts': 1796000000000 + idx * 1000,
      'event_type': type,
      'actor': actor,
      'payload_refs': refs,
      'prev_hash': prevHash,
      'entry_hash': entryHash,
    };

class _FakeWallet implements NodeWallet {
  @override
  Future<String?> connect() async => _auditorWallet;
  @override
  Future<String?> personalSign(String message) async => null;
  @override
  Future<String?> signTypedData(String json, {String? signer}) async => null;
  @override
  Future<int?> chainId() async => kMonadTestnetChainId;
  @override
  Future<void> switchToMonad() async {}
}

http.Response _j(Object o, [int status = 200]) =>
    http.Response(jsonEncode(o), status);

Future<void> _frames(WidgetTester t) async {
  for (var i = 0; i < 10; i++) {
    await t.pump(const Duration(milliseconds: 60));
  }
}

Future<({List<http.Request> requests, NodeSession session})> _pumpAudit(
  WidgetTester t,
  Future<http.Response> Function(http.Request) handler, {
  Set<NodeRole> roles = const {NodeRole.auditor},
  Size size = const Size(1440, 1400),
  Locale locale = const Locale('en'),
  double scale = 1,
  ThemeData? theme,
  bool dashboard = false,
  int pageSize = 50,
  NodeFileSaver? onSaveFile,
}) async {
  t.view.physicalSize = size;
  t.view.devicePixelRatio = 1;
  addTearDown(t.view.reset);

  final requests = <http.Request>[];
  final api = NodeApi(
    baseUrl: 'https://node.test',
    client: MockClient((r) {
      requests.add(r);
      return handler(r);
    }),
  )..token = 'tok';
  final session = NodeSession(api: api, wallet: _FakeWallet())
    ..roles = roles
    ..address = _auditorWallet;
  final events = NodeEventStream(
    api: api,
    opener: (_, __) => const Stream.empty(),
  );
  addTearDown(events.stop);

  await t.pumpWidget(
    MaterialApp(
      locale: locale,
      theme: theme ?? AppTheme.midnightTheme,
      localizationsDelegates: AppLocalizations.localizationsDelegates,
      supportedLocales: AppLocalizations.supportedLocales,
      builder: (context, child) => MediaQuery(
        data: MediaQuery.of(context)
            .copyWith(textScaler: TextScaler.linear(scale)),
        child: child!,
      ),
      home: Scaffold(
        body: NodeScope(
          session: session,
          events: events,
          child: dashboard
              ? const NodeDashboardScreen()
              : NodeAuditScreen(
                  pageSize: pageSize,
                  onSaveFile: onSaveFile,
                ),
        ),
      ),
    ),
  );
  await _frames(t);
  return (requests: requests, session: session);
}

/// The folded audit tools' row on narrow screens.
final _toolsToggle = find.descendant(
  of: find.byType(NodeExpandableSection),
  matching: find.byType(AppPressable),
);

void main() {
  // ── 1. Pure-Dart Unit Tests ───────────────────────────────────────────────

  group('Pure-Dart audit models, date filter & signed JSONL export', () {
    test('normalizeAuditDateFilter handles YYYY-MM-DD, RFC3339, ms & invalid',
        () {
      expect(normalizeAuditDateFilter('', endOfDay: false), '');
      expect(
        normalizeAuditDateFilter('2026-12-13', endOfDay: false),
        '2026-12-13T00:00:00Z',
      );
      expect(
        normalizeAuditDateFilter('2026-12-13', endOfDay: true),
        '2026-12-13T23:59:59.999Z',
      );
      expect(
        normalizeAuditDateFilter('1796000000000', endOfDay: false),
        '1796000000000',
      );
      expect(normalizeAuditDateFilter('2026-02-30', endOfDay: false), isNull);
      expect(normalizeAuditDateFilter('yesterday', endOfDay: false), isNull);
    });

    test('NodeAuditEntry parses prev_hash, entry_hash and genesis state', () {
      final genesis = NodeAuditEntry.fromJson(
        _entryJson(1, prevHash: _hashZero, entryHash: _hash1),
      );
      expect(genesis.isGenesis, isTrue);
      expect(genesis.entryHash, _hash1);

      final linked = NodeAuditEntry.fromJson(_entryJson(5));
      expect(linked.isGenesis, isFalse);
      expect(linked.prevHash, _hash1);
      expect(linked.entryHash, _hash5);
    });

    test('NodeAuditVerifyResult parses broken idx & chain head check', () {
      final broken = NodeAuditVerifyResult.fromJson({
        'valid': false,
        'checkedCount': 4,
        'firstBrokenIdx': 5,
        'verificationScope': 'partial',
        'verificationStatus': 'failed',
        'partial': false,
        'chain': {
          'chain_head': '0x$_hash1',
          'anchor_idx': 4,
          'anchor_head': '0x$_hash5',
          'match': false,
        },
        'events': {
          'status': 'mismatch',
          'scope': 'finalized_projection',
          'checked_count': 3,
          'matched_count': 2,
          'mismatch_count': 1,
          'match': false,
          'first_mismatch': {
            'kind': 'missing_local_entry',
            'chain_event': 'ReceiptConfirmed',
            'block_number': 123,
            'log_index': 0,
            'tx_hash': '0xabc',
            'detail': 'missing receipt confirmation',
          },
        },
      });
      expect(broken.valid, isFalse);
      expect(broken.checkedCount, 4);
      expect(broken.firstBrokenIdx, 5);
      expect(broken.chain?.match, isFalse);
      expect(broken.chain?.anchorIdx, 4);
      expect(broken.verificationScope, 'partial');
      expect(broken.verificationStatus, 'failed');
      expect(broken.events?.mismatchCount, 1);
      expect(broken.firstMismatch?.chainEvent, 'ReceiptConfirmed');
    });

    test('NodeAuditExport produces valid signed JSONL lines', () {
      final line1 = jsonEncode(_entryJson(1, prevHash: _hashZero));
      final line2 = jsonEncode(_entryJson(5));
      final exp = NodeAuditExport.fromJson({
        'format': 'jsonl',
        'bundle': {
          'manifest': {
            'format': 'jsonl',
            'count': 2,
            'first_idx': 1,
            'last_idx': 5,
            'head_hash': _hash5,
            'content_sha256': 'abcd1234',
            'exported_at': 1796000005000,
            'format_version': 1,
          },
          'content': '$line1\n$line2',
          'public_key': 'cHVia2V5',
          'signature': 'c2lnbmF0dXJl',
        },
      });
      expect(exp.suggestedFilename, 'embassy-audit-signed-1-5.jsonl');
      expect(exp.mimeType, 'application/x-ndjson;charset=utf-8');

      final lines = exp.downloadText.trim().split('\n');
      expect(lines, hasLength(3));
      final header = jsonDecode(lines[0]) as Map<String, dynamic>;
      expect(header['type'], 'embassy_audit_signed_manifest');
      expect(header['signature'], 'c2lnbmF0dXJl');
      expect((jsonDecode(lines[1]) as Map)['idx'], 1);
      expect((jsonDecode(lines[2]) as Map)['idx'], 5);
    });
  });

  // ── 2. Widget & E2E Flow Tests ────────────────────────────────────────────

  group('NodeAuditScreen (F-UI-15, SDD Fig 23)', () {
    testWidgets('new events have labels and keep the code in the detail',
        (t) async {
      await _pumpAudit(
        t,
        (_) async => _j({
          'entries': [_entryJson(1, type: 'DELIVERY_RETRY_SCHEDULED')],
          'total': 1,
        }),
      );
      await t.tap(find.text('Delivery retry scheduled'));
      await _frames(t);
      expect(find.text('DELIVERY_RETRY_SCHEDULED'), findsOneWidget);
    });

    testWidgets(
        'compact audit keeps draft filters and exposes the first record',
        (t) async {
      final result = await _pumpAudit(
        t,
        (_) async => _j({
          'integrity': 'hash_chained',
          'entries': [_entryJson(1, type: 'AUDIT_VIEWED')],
          'total': 1,
        }),
        size: const Size(375, 812),
      );
      expect(find.byType(AppTextField), findsNothing);
      expect(t.getBottomLeft(find.text('#1')).dy, lessThan(812));
      final filters = find.byKey(NodeAuditFilterDropdown.triggerKey);
      await t.tap(filters);
      await _frames(t);
      await t.enterText(find.byType(TextField).first, 'login');
      await _frames(t);
      await t.tap(filters);
      await _frames(t);
      expect(find.byType(TextField), findsNothing);
      await t.tap(filters);
      await _frames(t);
      expect(find.text('login'), findsOneWidget);
      // One GET /api/v1/audit plus one explicit POST /api/v1/audit/view (FR-U1).
      expect(
        result.requests.where((r) => r.url.path == '/api/v1/audit'),
        hasLength(1),
      );
      expect(
        result.requests.where((r) => r.url.path == '/api/v1/audit/view'),
        hasLength(1),
      );
    });

    testWidgets(
        'filters popover opens without shifting audit records, auto-closes on apply, and closes on outside tap',
        (t) async {
      final result = await _pumpAudit(
        t,
        (_) async => _j({
          'integrity': 'hash_chained',
          'entries': [_entryJson(1, type: 'LOGIN')],
          'total': 1,
        }),
        locale: const Locale('tr'),
        size: const Size(1440, 960),
      );
      expect(find.byType(AppTextField), findsNothing);
      expect(find.text('Filtreler'), findsOneWidget);

      final recordsYBefore = t.getTopLeft(find.text('DENETİM KAYITLARI')).dy;
      final trigger = find.byKey(NodeAuditFilterDropdown.triggerKey);
      await t.tap(trigger);
      await _frames(t);
      expect(find.byKey(NodeAuditFilterDropdown.popoverKey), findsOneWidget);
      expect(find.byType(AppTextField), findsNWidgets(5));
      // Floating popover must never push the audit list down.
      expect(
        t.getTopLeft(find.text('DENETİM KAYITLARI')).dy,
        recordsYBefore,
      );

      // Tapping outside closes the popover cleanly.
      await t.tap(find.text('Denetim'));
      await _frames(t);
      expect(find.byType(AppTextField), findsNothing);

      // Reopen, apply filter -> popover closes automatically and shows summary.
      await t.tap(trigger);
      await _frames(t);
      await t.enterText(find.byType(TextField).first, 'login');
      await t.tap(find.widgetWithText(SecondaryButton, 'Filtrele'));
      await _frames(t);
      expect(result.requests.last.url.queryParameters['type'], 'LOGIN');
      expect(find.byType(AppTextField), findsNothing);
      expect(find.text('1'), findsOneWidget);
      expect(find.textContaining('1 etkin filtre'), findsOneWidget);
      expect(find.text('Temizle'), findsOneWidget);
      expect(
        t.getTopLeft(find.text('DENETİM KAYITLARI')).dy,
        recordsYBefore,
      );

      await t.tap(find.text('Temizle'));
      await _frames(t);
      expect(
        result.requests.last.url.queryParameters.keys,
        unorderedEquals(['limit', 'order']),
      );
      expect(result.requests.last.url.queryParameters['order'], 'desc');
      expect(find.textContaining('etkin filtre'), findsNothing);
    });

    for (final width in [375.0, 768.0, 1024.0, 1440.0, 1920.0]) {
      for (final scale in [1.0, 1.3, 2.0]) {
        testWidgets(
            'audit layouts across themes and locales at $width × $scale',
            (t) async {
          for (final locale in const [Locale('tr'), Locale('en')]) {
            for (final theme in [
              AppTheme.midnightTheme,
              AppTheme.lightTheme,
              AppTheme.darkTheme,
            ]) {
              await _pumpAudit(
                t,
                (_) async => _j({
                  'integrity': 'hash_chained',
                  'entries': [_entryJson(1)],
                  'total': 1,
                }),
                size: Size(width, 1800),
                scale: scale,
                theme: theme,
                locale: locale,
              );
              expect(find.text('#1'), findsOneWidget);
              if (width == 375 && scale == 2) {
                await t.tap(find.byKey(NodeAuditFilterDropdown.triggerKey));
                await _frames(t);
                expect(find.byType(AppTextField), findsNWidgets(5));
                await t.tap(_toolsToggle);
                await _frames(t);
                expect(find.byType(PrimaryButton), findsOneWidget);
              }
              await t.pumpWidget(const SizedBox.shrink());
            }
          }
        });
      }
    }

    for (final width in [375.0, 768.0, 1024.0, 1600.0]) {
      for (final scale in [1.0, 1.3]) {
        testWidgets('TR filters stay grouped at $width × $scale', (t) async {
          await _pumpAudit(
            t,
            (_) async => _j({
              'integrity': 'hash_chained',
              'entries': [_entryJson(1, type: 'AUDIT_VIEWED')],
              'total': 1,
            }),
            locale: const Locale('tr'),
            scale: scale,
            size: Size(width, 1800),
          );
          if (find.byType(PrimaryButton).evaluate().isEmpty) {
            await t.tap(_toolsToggle);
            await t.pumpAndSettle();
          }
          expect(find.byType(AppTextField), findsNothing);
          await t.tap(find.byKey(NodeAuditFilterDropdown.triggerKey));
          await t.pumpAndSettle();
          expect(find.text('Olay türü'), findsOneWidget);
          expect(find.text('Cüzdan adresi'), findsOneWidget);
          expect(find.text('Denetim günlüğü görüntülendi'), findsOneWidget);
          final fields = find.byType(AppTextField);
          final first = t.getRect(fields.first);
          final verify = t.getRect(find.byType(PrimaryButton));
          final export = t.getRect(
            find.widgetWithText(SecondaryButton, 'İmzalı dışa aktar'),
          );
          expect(
            first.top - export.bottom,
            greaterThanOrEqualTo(AppSpacing.x28),
          );
          expect(
            t.getCenter(find.text('Filtrele')).dy,
            closeTo(t.getCenter(find.text('Temizle')).dy, 1),
          );
          if (width == 375) {
            expect(first.width, closeTo(t.getRect(fields.at(1)).width, 1));
            expect(first.width, lessThanOrEqualTo(verify.width));
            expect(first.bottom, lessThan(t.getTopLeft(fields.at(1)).dy));
          }
          if (width >= 1024 && scale == 1) {
            final format = t.getRect(find.byType(NodeSelect));
            expect(format.height, kNodeFieldHeightCompact);
            expect(format.center.dy, closeTo(verify.center.dy, 1));
            expect(verify.center.dy, closeTo(export.center.dy, 1));
            expect(first.top, t.getTopLeft(fields.at(2)).dy);
            expect(t.getTopLeft(fields.at(3)).dy, t.getTopLeft(fields.last).dy);
          }
          for (final index in [3, 4]) {
            final field = t.widget<AppTextField>(fields.at(index));
            expect(field.hint, 'YYYY-AA-GG');
            expect(field.label, isNot(contains('YYYY')));
            final label =
                t.renderObject<RenderParagraph>(find.text(field.label!));
            expect(label.didExceedMaxLines, isFalse, reason: field.label);
          }
          expect(t.takeException(), isNull);
        });
      }
    }

    for (final width in [375.0, 1024.0, 1600.0]) {
      testWidgets('TR dashboard identity and activity at $width', (t) async {
        final dashboard = await _pumpAudit(
          t,
          (r) async => _j(
            switch (r.url.path) {
              '/api/v1/health' => {'db': 'disabled', 'llm': 'ok'},
              '/api/v1/setup/status' => {
                  'state': 'registered',
                  'displayName': 'Örnek Kurum',
                  'operatorAddr': _officerWallet,
                  'ownerAddr': _auditorWallet,
                  'blobEndpoint': 'https://node.example.test:8098',
                  'keyVersion': 2,
                },
              _ => {
                  'entries': [_entryJson(1, type: 'LOGIN')],
                  'total': 1,
                },
            },
          ),
          dashboard: true,
          roles: const {NodeRole.owner},
          locale: const Locale('tr'),
          scale: 1.3,
          size: Size(width, 1900),
        );
        expect(
          dashboard.requests
              .singleWhere((r) => r.url.path.endsWith('/audit'))
              .url
              .queryParameters,
          containsPair('order', 'desc'),
        );
        // Node identity is permanently visible beside health (above it when
        // there is no room for two columns), with sensitive
        // wallets masked by default and toggled via eye buttons.
        final identityToggle = find.byWidgetPredicate(
          (w) => w is Tooltip && (w.message ?? '').contains('Düğüm kimliği'),
        );
        expect(identityToggle, findsNothing);
        expect(find.text('Kayıtlı'), findsOneWidget);
        final identity = t.getRect(find.byType(NodeIdentityList));
        final health = t.getRect(find.byType(NodeHealthList));
        if (identity.left == health.left) {
          expect(identity.bottom, lessThan(health.top));
        } else {
          expect(identity.right, lessThan(health.left));
        }
        if (width != 375) {
          expect(
            t.getCenter(find.text('Kurulum durumu')).dy,
            closeTo(t.getCenter(find.text('Kayıtlı')).dy, 1),
          );
        }
        expect(find.text(_officerWallet), findsNothing);
        expect(find.text(_auditorWallet), findsNothing);
        expect(find.text(maskNodeAddress(_auditorWallet)), findsNWidgets(2));

        final ownerEye = find.byKey(NodeIdentityList.revealToggleKey('owner'));
        await t.ensureVisible(ownerEye);
        await t.tap(ownerEye);
        await _frames(t);
        expect(find.text(_auditorWallet), findsOneWidget);
        expect(find.text(_officerWallet), findsNothing);

        final operatorEye =
            find.byKey(NodeIdentityList.revealToggleKey('operator'));
        await t.ensureVisible(operatorEye);
        await t.tap(operatorEye);
        await _frames(t);
        expect(find.text(_officerWallet), findsOneWidget);

        await t.tap(ownerEye);
        await _frames(t);
        expect(find.text(_auditorWallet), findsNothing);

        expect(find.text('Veritabanı'), findsOneWidget);
        expect(find.text('Çalışıyor'), findsOneWidget);
        expect(find.text('Devre dışı'), findsOneWidget);
        await t.ensureVisible(find.text('Oturum açıldı'));
        await t.tap(find.text('Oturum açıldı'));
        await _frames(t);
        expect(find.text('LOGIN'), findsOneWidget);
        expect(find.text('rep-5'), findsOneWidget);
        expect(t.takeException(), isNull);
      });
    }

    testWidgets(
        'dashboard hides duplicate activity heading, compacts health into 2 columns, and toggles sort order',
        (t) async {
      final auditCalls = <String>[];
      var emptyMode = true;
      await _pumpAudit(
        t,
        (r) async {
          if (r.url.path == '/health') {
            return _j({
              'status': 'ok',
              'db': 'ok',
              'rpc': 'ok',
              'llm': 'ok',
              'peers': 'ok',
              'chain_worker': 'ok',
              'listener_lag': 'ok',
              'checked_at': 1796000010000,
            });
          }
          if (r.url.path == '/setup/status') {
            return _j({
              'state': 'registered',
              'displayName': 'NovaRetail Inc.',
              'operatorAddr': _auditorWallet,
              'keyVersion': 1,
            });
          }
          if (r.url.path == '/api/v1/node/overview') {
            return _j({
              'agreements': 3,
              'tools': 6,
              'delivered': 4,
              'received': 2,
              'disputes': 1,
              'latency_ms': {'db': 4, 'rpc': 42},
            });
          }
          if (r.url.path == '/api/v1/audit') {
            final order = r.url.queryParameters['order'] ?? 'asc';
            auditCalls.add(order);
            if (emptyMode) {
              return _j({
                'integrity': 'hash_chained',
                'entries': const <Object>[],
                'total': 0,
              });
            }
            final e1 = _entryJson(
              1,
              type: 'LOGIN',
            );
            final e2 = _entryJson(
              2,
              type: 'REPORT_DISPUTED',
            );
            return _j({
              'integrity': 'hash_chained',
              'entries': order == 'desc' ? [e2, e1] : [e1, e2],
              'total': 2,
            });
          }
          return _j({});
        },
        dashboard: true,
        roles: const {NodeRole.owner, NodeRole.operator},
        locale: const Locale('tr'),
        size: const Size(1440, 1000),
      );

      // 1) Empty activity renders SON HAREKETLER heading only once (no duplicate).
      expect(find.text('SON HAREKETLER'), findsOneWidget);
      expect(find.text('Henüz kayıt yok.'), findsOneWidget);

      // 2) Health components sit in a compact 2-column grid on desktop.
      final dbCenter = t.getCenter(find.text('Veritabanı'));
      final rpcCenter = t.getCenter(find.text('RPC'));
      expect(dbCenter.dy, closeTo(rpcCenter.dy, 12));
      expect(rpcCenter.dx, greaterThan(dbCenter.dx));

      // 3) Overview KPI strip spans full width as one unified bar and omits Approvals button.
      expect(find.text('Aktif anlaşmalar'), findsOneWidget);
      expect(find.text('İtirazlı'), findsOneWidget);
      expect(find.widgetWithText(SecondaryButton, 'Onaylar'), findsNothing);
      final metricsWidth = t.getSize(find.byType(NodeMetrics)).width;
      expect(metricsWidth, greaterThan(1000));

      // 4) Icon-only sort toggle defaults to newest-first without text clutter and switches to oldest-first.
      emptyMode = false;
      await t.tap(find.text('Yenile'));
      await _frames(t);
      expect(find.byKey(NodeSortOrderToggle.toggleKey), findsOneWidget);
      expect(find.text('En yeni üstte'), findsNothing);
      expect(
        t.getTopLeft(find.text('Rapora itiraz edildi')).dy,
        lessThan(t.getTopLeft(find.text('Oturum açıldı')).dy),
      );

      await t.tap(find.byKey(NodeSortOrderToggle.toggleKey));
      await _frames(t);
      expect(auditCalls.last, 'asc');
      expect(
        t.getTopLeft(find.text('Oturum açıldı')).dy,
        lessThan(t.getTopLeft(find.text('Rapora itiraz edildi')).dy),
      );
    });

    testWidgets(
        'audit screen defaults to newest-first and toggles sort order with icon-only toggle',
        (t) async {
      final orders = <String>[];
      await _pumpAudit(
        t,
        (r) async {
          if (r.url.path == '/api/v1/audit') {
            final order = r.url.queryParameters['order'] ?? 'asc';
            orders.add(order);
            final e1 = _entryJson(1, type: 'LOGIN');
            final e2 = _entryJson(2);
            return _j({
              'integrity': 'hash_chained',
              'entries': order == 'desc' ? [e2, e1] : [e1, e2],
              'total': 2,
            });
          }
          return _j({});
        },
        locale: const Locale('tr'),
        size: const Size(1440, 960),
      );

      expect(orders.first, 'desc');
      final toggle = find.byKey(NodeSortOrderToggle.toggleKey);
      expect(toggle, findsOneWidget);
      expect(
        t.getTopLeft(find.text('Rapor onaylandı')).dy,
        lessThan(t.getTopLeft(find.text('Oturum açıldı')).dy),
      );

      await t.tap(toggle);
      await _frames(t);
      expect(orders.last, 'asc');
      expect(
        t.getTopLeft(find.text('Oturum açıldı')).dy,
        lessThan(t.getTopLeft(find.text('Rapor onaylandı')).dy),
      );
    });

    testWidgets('in-memory audit explains why signing is unavailable',
        (t) async {
      await _pumpAudit(
        t,
        (_) async => _j({'entries': [], 'integrity': 'unverified'}),
      );
      expect(find.textContaining('persistent audit log'), findsOneWidget);
      expect(find.text('Verify integrity'), findsNothing);
      expect(find.text('Export signed'), findsNothing);
    });

    testWidgets('pending dates block export and reversed ranges stay local',
        (t) async {
      final res = await _pumpAudit(
        t,
        (_) async => _j({
          'entries': [_entryJson(1)],
          'integrity': 'hash_chained',
          'next_after': 1,
        }),
      );
      await t.tap(find.byKey(NodeAuditFilterDropdown.triggerKey));
      await _frames(t);
      final fields = find.byType(AppTextField);
      await t.enterText(fields.at(3), '2026-12-17');
      await t.enterText(fields.at(4), '2026-12-16');
      await _frames(t);
      expect(
        t
            .widget<SecondaryButton>(
              find.widgetWithText(SecondaryButton, 'Export signed'),
            )
            .onPressed,
        isNull,
      );
      await t.tap(find.widgetWithText(SecondaryButton, 'Filter'));
      await _frames(t);
      expect(
        find.text('The end must be on or after the start.'),
        findsOneWidget,
      );
      expect(
        res.requests.where((r) => r.url.path == '/api/v1/audit'),
        hasLength(1),
      );
      expect(
        res.requests.where((r) => r.url.path == '/api/v1/audit/view'),
        hasLength(1),
      );
      await t.tap(find.byTooltip('Start date · Choose date (UTC)'));
      await _frames(t);
      expect(find.byType(DatePickerDialog), findsOneWidget);
    });

    testWidgets('paging retains the cursor and only mounts nearby audit rows',
        (t) async {
      final res = await _pumpAudit(
        t,
        (r) async {
          final after = int.parse(r.url.queryParameters['after'] ?? '0');
          return _j({
            'entries': [
              for (var i = 1; i <= 50; i++) _entryJson(after + i),
            ],
            'total': 100,
            'integrity': 'hash_chained',
            if (after == 0) 'next_after': 50,
          });
        },
        size: const Size(768, 900),
      );
      final scroll = find
          .descendant(
            of: find.byType(CustomScrollView),
            matching: find.byType(Scrollable),
          )
          .first;
      expect(find.text('#1'), findsOneWidget);
      expect(find.text('#50'), findsNothing);
      await t.scrollUntilVisible(find.text('#50'), 500, scrollable: scroll);
      await t.scrollUntilVisible(
        find.text('Load more'),
        200,
        scrollable: scroll,
      );
      await t.ensureVisible(find.text('Load more'));
      await _frames(t);
      await t.tap(find.text('Load more'));
      await _frames(t);
      expect(
        res.requests.where((r) => r.url.path == '/api/v1/audit'),
        hasLength(2),
      );
      expect(
        res.requests.where((r) => r.url.path == '/api/v1/audit/view'),
        hasLength(1),
      );
      expect(res.requests.last.url.queryParameters['after'], '50');
      expect(find.text('#50'), findsOneWidget);
      expect(find.text('#1'), findsNothing);
      expect(find.text('#100'), findsNothing);
      await t.scrollUntilVisible(find.text('#100'), 500, scrollable: scroll);
      await _frames(t);
      expect(find.text('#100'), findsOneWidget);
      expect(find.text('Load more'), findsNothing);
      expect(find.byType(ListRow).evaluate().length, lessThan(50));
      expect(ModulePage.scrollToTop(), isTrue);
      await _frames(t);
      expect(find.text('#1'), findsOneWidget);
      expect(find.text('Showing 100 entries'), findsOneWidget);
    });

    testWidgets(
        'Adım 1: filters (type, actor, object, date), cursor paging & detail hash chain',
        (t) async {
      final res = await _pumpAudit(
        t,
        (r) async {
          if (r.url.path == '/api/v1/audit') {
            final after = r.url.queryParameters['after'];
            if (after == '2') {
              return _j({
                'entries': [_entryJson(5)],
                'total': 1,
                'integrity': 'hash_chained',
              });
            }
            return _j({
              'entries': [
                _entryJson(
                  1,
                  type: 'LOGIN',
                  prevHash: _hashZero,
                  entryHash: _hash1,
                ),
                _entryJson(2),
              ],
              'total': 2,
              'integrity': 'hash_chained',
              'next_after': 2,
            });
          }
          return _j({'code': 'NOT_FOUND'}, 404);
        },
        pageSize: 2,
      );

      expect(find.text('Showing 2 entries'), findsOneWidget);
      expect(find.text('Signed in'), findsOneWidget);
      expect(find.textContaining('report_id='), findsNothing);

      // Tap row #2 → detail sheet displays payload refs + prev_hash -> entry_hash
      await t.tap(find.text('Report approved'));
      await _frames(t);
      expect(find.text('Audit entry #2'), findsOneWidget);
      expect(find.text('REPORT_APPROVED'), findsOneWidget);
      expect(find.text(_hash1), findsOneWidget);
      expect(find.text(_hash5), findsOneWidget);
      expect(find.text('rep-5'), findsOneWidget);

      // Close sheet
      Navigator.of(t.element(find.text('Audit entry #2'))).pop();
      await _frames(t);

      // Load more uses cursor `after=2`
      await t.ensureVisible(find.text('Load more'));
      await t.tap(find.text('Load more'));
      await _frames(t);
      expect(find.text('Showing 3 entries'), findsOneWidget);
      expect(res.requests.last.url.queryParameters['after'], '2');

      // Apply all 4 filters (type, actor, object, from/to date)
      await t.ensureVisible(find.byKey(NodeAuditFilterDropdown.triggerKey));
      await t.tap(find.byKey(NodeAuditFilterDropdown.triggerKey));
      await _frames(t);
      final fields = find.byType(TextField);
      await t.enterText(fields.at(0), 'report_approved');
      await t.enterText(fields.at(1), _officerWallet);
      await t.enterText(fields.at(2), 'rep-5');
      await t.enterText(fields.at(3), '2026-12-01');
      await t.enterText(fields.at(4), '2026-12-13');
      await t.tap(find.widgetWithText(SecondaryButton, 'Filter'));
      await _frames(t);

      final q = res.requests.last.url.queryParameters;
      expect(q['type'], 'REPORT_APPROVED');
      expect(q['actor'], _officerWallet);
      expect(q['agreement'], 'rep-5');
      expect(q['from'], '2026-12-01T00:00:00Z');
      expect(q['to'], '2026-12-13T23:59:59.999Z');
      await t.tap(find.text('Clear'));
      await _frames(t);
      expect(
        res.requests.last.url.queryParameters.keys,
        unorderedEquals(['limit', 'order']),
      );
      expect(res.requests.last.url.queryParameters['order'], 'desc');
      await t.tap(find.byKey(NodeAuditFilterDropdown.triggerKey));
      await _frames(t);
      for (final field in t.widgetList<TextField>(fields)) {
        expect(field.controller!.text, isEmpty);
      }
    });

    testWidgets(
        'Adım 2: Verify integrity flags tampered idx #5 and Export downloads signed JSONL',
        (t) async {
      String? savedName;
      String? savedText;
      String? savedMime;

      final res = await _pumpAudit(
        t,
        (r) async {
          if (r.url.path == '/api/v1/audit') {
            return _j({
              'entries': [
                _entryJson(4, entryHash: _hash1),
                _entryJson(5, prevHash: 'ee' * 32),
              ],
              'total': 2,
              'integrity': 'hash_chained',
            });
          }
          if (r.url.path == '/api/v1/audit/verify' && r.method == 'POST') {
            return _j({
              'valid': false,
              'checkedCount': 4,
              'firstBrokenIdx': 5,
              'chain': {
                'chain_head': '0x$_hash1',
                'anchor_idx': 4,
                'anchor_head': '0x$_hash5',
                'match': false,
              },
            });
          }
          if (r.url.path == '/api/v1/audit/export' && r.method == 'POST') {
            return _j({
              'format': 'jsonl',
              'bundle': {
                'manifest': {
                  'format': 'jsonl',
                  'count': 2,
                  'first_idx': 4,
                  'last_idx': 5,
                  'head_hash': _hash5,
                  'content_sha256': 'deadbeef',
                  'exported_at': 1796000010000,
                  'format_version': 1,
                },
                'content':
                    '${jsonEncode(_entryJson(4))}\n${jsonEncode(_entryJson(5))}',
                'public_key': 'cHVia2V5',
                'signature': 'ZWQyNTUxOXNpZw==',
              },
            });
          }
          return _j({'code': 'NOT_FOUND'}, 404);
        },
        onSaveFile: (name, content, mime) {
          savedName = name;
          savedText = content;
          savedMime = mime;
        },
      );

      // Verify integrity → shows broken idx #5 in banner AND Tampered pill on row #5
      await t.tap(find.widgetWithText(PrimaryButton, 'Verify integrity'));
      await _frames(t);
      expect(
        find.text(
          'Tamper detected at entry #5 (4 entries checked before failure).',
        ),
        findsOneWidget,
      );
      expect(find.text('Tampered'), findsOneWidget);
      expect(
        find.textContaining('does not match the on-chain record'),
        findsOneWidget,
      );

      // The broken entry opens with the one before it, wherever it is.
      await t.tap(find.text('Go to the broken entry'));
      await _frames(t);
      final read = res.requests.last.url;
      expect(read.path, '/api/v1/audit');
      expect(read.queryParameters, containsPair('after', '3'));
      expect(read.queryParameters, containsPair('limit', '2'));
      expect(find.text('Hash of entry #4'), findsOneWidget);
      expect(
        find.text('Previous hash written in entry #5'),
        findsOneWidget,
      );
      expect(find.textContaining('The chain breaks here'), findsOneWidget);
      await t.tap(find.text('Close'));
      await _frames(t);

      // Export signed JSONL (default format)
      await t.tap(find.widgetWithText(SecondaryButton, 'Export signed'));
      await _frames(t);
      expect(savedName, 'embassy-audit-signed-4-5.jsonl');
      expect(savedMime, 'application/x-ndjson;charset=utf-8');
      expect(savedText, contains('ZWQyNTUxOXNpZw=='));
      expect(
        find.text(
          'Exported embassy-audit-signed-4-5.jsonl (2 entries, Ed25519 signed).',
        ),
        findsOneWidget,
      );
      final exportReq = res.requests.firstWhere(
        (r) => r.url.path == '/api/v1/audit/export',
      );
      expect((jsonDecode(exportReq.body) as Map)['format'], 'jsonl');
    });

    testWidgets('FR-U4: partial verify and event mismatch banners render clearly',
        (t) async {
      await _pumpAudit(
        t,
        (r) async {
          if (r.url.path == '/api/v1/audit') {
            return _j({
              'entries': [_entryJson(1, prevHash: _hashZero)],
              'total': 1,
              'integrity': 'hash_chained',
            });
          }
          if (r.url.path == '/api/v1/audit/verify') {
            return _j({
              'valid': true,
              'checkedCount': 1,
              'verificationScope': 'partial',
              'verificationStatus': 'partial',
              'partial': true,
              'partialReasons': ['rpc_unreachable'],
              'chain': {'error': 'chain head could not be read'},
              'events': {
                'status': 'matched',
                'scope': 'finalized_projection',
                'checked_count': 2,
                'matched_count': 2,
                'mismatch_count': 0,
                'match': true,
              },
            });
          }
          return _j({});
        },
      );
      await t.tap(find.widgetWithText(PrimaryButton, 'Verify integrity'));
      await _frames(t);
      expect(find.textContaining('2/2 finalized events match'), findsOneWidget);
      expect(find.textContaining('Partial verification (partial)'), findsOneWidget);
    });

    testWidgets('Officer-only session cannot trigger Verify or Export',
        (t) async {
      await _pumpAudit(
        t,
        (r) async => _j({
          'entries': [_entryJson(1, prevHash: _hashZero)],
          'total': 1,
          'integrity': 'hash_chained',
        }),
        roles: const {NodeRole.officer},
      );

      expect(
        find.textContaining('Owner, Operator, and Auditor roles'),
        findsOneWidget,
      );
      expect(
        find.widgetWithText(PrimaryButton, 'Verify integrity'),
        findsNothing,
      );
      expect(
        find.widgetWithText(SecondaryButton, 'Export signed'),
        findsNothing,
      );
    });

    for (final cfg in [
      (
        label: '360px TR',
        size: const Size(360, 820),
        locale: const Locale('tr'),
      ),
      (
        label: '768px TR',
        size: const Size(768, 900),
        locale: const Locale('tr'),
      ),
      (
        label: '1440px EN',
        size: const Size(1440, 960),
        locale: const Locale('en'),
      ),
    ]) {
      testWidgets('Zero RenderFlex overflow on ${cfg.label} (Audit Trail)',
          (t) async {
        final errors = <FlutterErrorDetails>[];
        final prev = FlutterError.onError;
        FlutterError.onError = errors.add;
        addTearDown(() => FlutterError.onError = prev);

        await _pumpAudit(
          t,
          (r) async {
            if (r.url.path == '/api/v1/audit') {
              return _j({
                'entries': [
                  _entryJson(1, prevHash: _hashZero, entryHash: _hash1),
                  _entryJson(5),
                ],
                'total': 2,
                'integrity': 'hash_chained',
              });
            }
            if (r.url.path == '/api/v1/audit/verify') {
              return _j({
                'valid': false,
                'checkedCount': 4,
                'firstBrokenIdx': 5,
              });
            }
            return _j({'code': 'NOT_FOUND'}, 404);
          },
          size: cfg.size,
          locale: cfg.locale,
        );

        if (find.byType(PrimaryButton).evaluate().isEmpty) {
          await t.tap(_toolsToggle);
          await _frames(t);
        }
        await t.tap(find.byType(PrimaryButton));
        await _frames(t);

        expect(errors, isEmpty, reason: 'Errors on ${cfg.label}: $errors');
      });
    }
  });
}
