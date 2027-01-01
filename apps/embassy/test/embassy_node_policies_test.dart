// Policies page: the rule table (names, filter, stacked rows), the add/edit
// dialog and deleting a rule.
import 'dart:convert';

import 'package:agent_tale_core/agent_tale_core.dart';
import 'package:agent_tale_embassy_ui/agent_tale_embassy_ui.dart';
import 'package:flutter/material.dart';
import 'package:flutter_test/flutter_test.dart';
import 'package:http/http.dart' as http;
import 'package:http/testing.dart';

final _acme = '0x${'aa' * 20}';
final _pending = '0x${'bb' * 20}';
final _stranger = '0x${'cc' * 20}';

final _rules = [
  // The node answers with checksummed addresses, peers are lower case.
  {
    'id': 1,
    'peer': '0x${'AA' * 20}',
    'tool': 'erp/stock',
    'mode': 'deny',
    'updated_at': '2026-12-20T10:00:00Z',
  },
  {'id': 2, 'peer': '*', 'tool': '*', 'mode': 'approve'},
];

typedef _Fails = bool Function(http.Request);

Future<List<http.Request>> _pump(
  WidgetTester t, {
  List<Map<String, Object?>>? rules,
  Set<NodeRole> roles = const {NodeRole.operator},
  Size size = const Size(1440, 1200),
  Locale locale = const Locale('en'),
  double textScale = 1,
  _Fails? fails,
}) async {
  t.view.physicalSize = size;
  t.view.devicePixelRatio = 1;
  addTearDown(t.view.reset);
  final requests = <http.Request>[];
  final api = NodeApi(
    baseUrl: 'https://node.test',
    client: MockClient((r) async {
      requests.add(r);
      if (fails?.call(r) ?? false) {
        return http.Response('{"code":"UNAVAILABLE"}', 503);
      }
      final body = switch ((r.method, r.url.path)) {
        ('GET', '/api/v1/policies') => {'policies': rules ?? _rules},
        ('PUT', '/api/v1/policies') => {'policy': jsonDecode(r.body)},
        ('DELETE', _) => {'deleted': true},
        (_, '/api/v1/peers') => {
            'peers': [
              {
                'wallet': _acme,
                'display_name': 'Acme',
                'trust_state': 'trusted',
              },
              {
                'wallet': _pending,
                'display_name': 'Pending Co',
                'trust_state': 'pending',
              },
            ],
          },
        (_, '/api/v1/mcp/tools') => {
            'tools': [
              {'id': 'a', 'name': 'stock', 'service': 'erp'},
              {'id': 'b', 'name': 'lookup', 'service': 'crm'},
            ],
          },
        _ => <String, Object?>{},
      };
      return http.Response(jsonEncode(body), 200);
    }),
  )..token = 'tok';
  final session = NodeSession(api: api)
    ..roles = roles
    ..address = '0x${'11' * 20}';
  final events = NodeEventStream(
    api: api,
    opener: (_, __) => const Stream.empty(),
  );
  addTearDown(() {
    events.dispose();
    session.dispose();
    api.close();
  });
  await t.pumpWidget(
    MaterialApp(
      key: UniqueKey(),
      locale: locale,
      theme: AppTheme.midnightTheme,
      localizationsDelegates: AppLocalizations.localizationsDelegates,
      supportedLocales: AppLocalizations.supportedLocales,
      builder: (context, child) => MediaQuery(
        data: MediaQuery.of(
          context,
        ).copyWith(textScaler: TextScaler.linear(textScale)),
        child: child!,
      ),
      home: Scaffold(
        body: NodeScope(
          session: session,
          events: events,
          child: const NodePoliciesScreen(),
        ),
      ),
    ),
  );
  await t.pumpAndSettle();
  return requests;
}

Finder _inRow(int id, String text) =>
    find.descendant(of: find.byKey(ValueKey(id)), matching: find.text(text));

Future<void> _tap(WidgetTester t, Finder f) async {
  await t.ensureVisible(f);
  await t.pumpAndSettle();
  await t.tap(f);
  await t.pumpAndSettle();
}

/// An entry of the open dropdown; the page below may show the same text.
Finder _option(String text) => find.descendant(
      of: find.byType(MenuItemButton),
      matching: find.textContaining(text),
    );

/// Picks [option] in the dialog dropdown labelled [label].
Future<void> _choose(WidgetTester t, String label, String option) async {
  await _tap(
    t,
    find.descendant(
      of: find.byType(NodePolicyDialog),
      matching: find.byWidgetPredicate(
        (w) => w is AppDropdown<String> && w.label == label,
      ),
    ),
  );
  await _tap(t, _option(option));
}

Finder _field(String label) => find.descendant(
      of: find.byWidgetPredicate((w) => w is AppTextField && w.label == label),
      matching: find.byType(EditableText),
    );

DialogAction _primary(WidgetTester t) =>
    t.widget<AppDialog>(find.byType(AppDialog)).actions.last;

List<http.Request> _writes(List<http.Request> all) =>
    all.where((r) => r.method != 'GET').toList();

void main() {
  testWidgets('rules read as names and the action filter narrows them', (
    t,
  ) async {
    await _pump(t);
    expect(find.text('2 rules'), findsNothing);
    expect(find.text('POLICIES'), findsOneWidget);
    expect(_inRow(1, 'Acme'), findsOneWidget);
    expect(_inRow(1, 'erp/stock'), findsOneWidget);
    expect(_inRow(1, 'Deny'), findsOneWidget);
    expect(_inRow(1, '2026-12-20'), findsOneWidget);
    expect(_inRow(2, 'All nodes'), findsOneWidget);
    expect(_inRow(2, 'All tools'), findsOneWidget);
    expect(find.text('Run automatically'), findsNothing);
    // No form on the page, and no refresh button.
    expect(find.byType(EditableText), findsNothing);
    expect(find.text('Refresh'), findsNothing);

    await _tap(t, find.byType(AppDropdown<String>));
    await _tap(t, _option('Deny'));
    expect(find.text('1 rule'), findsNothing);
    expect(find.byKey(const ValueKey(1)), findsOneWidget);
    expect(find.byKey(const ValueKey(2)), findsNothing);
  });

  testWidgets('a rule is added from the partner and tool lists', (t) async {
    final requests = await _pump(t, rules: []);
    expect(find.text('0 rules'), findsNothing);
    expect(find.text('POLICIES'), findsOneWidget);
    final emptyMsg = find.text(
      'No rules yet — every inbound job waits for approval.',
    );
    expect(emptyMsg, findsOneWidget);
    expect(
      (t.getCenter(emptyMsg).dy -
              t.getCenter(find.byType(AppDropdown<String>)).dy)
          .abs(),
      lessThan(30),
    );
    await _tap(t, find.text('Add rule'));
    expect(_primary(t).onPressed, isNull);

    await _tap(
      t,
      find.byWidgetPredicate(
        (w) => w is AppDropdown<String> && w.label == 'Node',
      ),
    );
    // Only paired partners are offered.
    expect(find.textContaining('Pending Co'), findsNothing);
    await _tap(t, _option('Acme'));
    await _choose(t, 'Tool', 'crm/lookup');
    await _choose(t, 'Action', 'Deny');
    await _tap(t, find.text('Save rule'));

    expect(find.byType(NodePolicyDialog), findsNothing);
    expect(find.text('Rule saved.'), findsOneWidget);
    expect(jsonDecode(_writes(requests).single.body), {
      'peer': _acme,
      'tool': 'crm/lookup',
      'mode': 'deny',
    });
    expect(
      requests.where((r) => r.method == 'GET' && r.url.path.endsWith('ies')),
      hasLength(2),
    );
  });

  testWidgets('another address and tool can be typed', (t) async {
    final requests = await _pump(t);
    await _tap(t, find.text('Add rule'));
    await _choose(t, 'Node', 'Other address…');
    await _choose(t, 'Tool', 'Other tool…');
    await t.enterText(_field('Node address'), '0x12');
    await t.enterText(_field('Tool name'), 'nope');
    await t.pumpAndSettle();
    expect(find.text('Use a 0x address or * for any node.'), findsOneWidget);
    expect(find.text('Use toolset/tool or * for any tool.'), findsOneWidget);
    expect(_primary(t).onPressed, isNull);

    await t.enterText(_field('Node address'), _stranger);
    await t.enterText(_field('Tool name'), 'wms/move');
    await t.pumpAndSettle();
    await _tap(t, find.text('Save rule'));
    expect(jsonDecode(_writes(requests).single.body), {
      'peer': _stranger,
      'tool': 'wms/move',
      'mode': 'approve',
    });
  });

  testWidgets('an existing node and tool pair warns before it is replaced', (
    t,
  ) async {
    await _pump(t);
    await _tap(t, find.text('Add rule'));
    await _tap(
      t,
      find.byWidgetPredicate(
        (w) => w is AppDropdown<String> && w.label == 'Node',
      ),
    );
    await _tap(t, _option('Acme'));
    await _choose(t, 'Tool', 'crm/lookup');
    expect(find.textContaining('Saving replaces it'), findsNothing);
    await _choose(t, 'Tool', 'erp/stock');
    expect(find.textContaining('Saving replaces it'), findsOneWidget);
  });

  testWidgets('editing changes only the action', (t) async {
    final requests = await _pump(t);
    await _tap(t, _inRow(1, 'Edit'));
    expect(find.text('Edit rule'), findsOneWidget);
    expect(find.byType(AppTextField), findsNothing);
    await _choose(t, 'Action', 'Request Officer approval');
    await _tap(t, find.text('Save rule'));
    expect(jsonDecode(_writes(requests).single.body), {
      'peer': '0x${'AA' * 20}',
      'tool': 'erp/stock',
      'mode': 'approve',
    });
  });

  testWidgets('a failed save keeps the dialog and what was typed', (t) async {
    var down = true;
    final requests = await _pump(t, fails: (r) => down && r.method == 'PUT');
    await _tap(t, find.text('Add rule'));
    await _choose(t, 'Node', 'Other address…');
    await t.enterText(_field('Node address'), _stranger);
    await _choose(t, 'Tool', 'All tools');
    await _tap(t, find.text('Save rule'));
    expect(find.byType(NodePolicyDialog), findsOneWidget);
    expect(find.byType(EmbassyErrorNote), findsNothing);
    expect(find.byType(SnackBar), findsOneWidget);
    expect(find.text(_stranger), findsOneWidget);
    down = false;
    await _tap(t, find.text('Save rule'));
    expect(find.byType(NodePolicyDialog), findsNothing);
    expect(_writes(requests), hasLength(2));
  });

  testWidgets('without partner and tool lists the dialog takes typed values', (
    t,
  ) async {
    await _pump(
      t,
      fails: (r) => r.url.path.endsWith('/peers') || r.url.path.endsWith('ols'),
    );
    await _tap(t, find.text('Add rule'));
    expect(_field('Node address'), findsOneWidget);
    expect(_field('Tool name'), findsOneWidget);
    expect(
      find.text('Partners could not be read. Type the address.'),
      findsOneWidget,
    );
  });

  testWidgets('deleting names the partner and asks first', (t) async {
    final requests = await _pump(t);
    await _tap(t, _inRow(1, 'Delete'));
    expect(find.text('Rule for Acme · erp/stock is removed.'), findsOneWidget);
    await _tap(t, find.text('Cancel'));
    expect(_writes(requests), isEmpty);
    await _tap(t, _inRow(1, 'Delete'));
    await _tap(t, find.text('Delete').last);
    expect(_writes(requests).single.url.path, '/api/v1/policies/1');
    expect(find.text('Rule deleted.'), findsOneWidget);
  });

  testWidgets('without the Operator role nothing is read or offered', (
    t,
  ) async {
    final requests = await _pump(t, roles: const {NodeRole.officer});
    expect(find.text('Add rule'), findsNothing);
    expect(find.byType(NodePolicyTable), findsNothing);
    expect(requests, isEmpty);
  });

  for (final locale in const [Locale('en'), Locale('tr')]) {
    for (final width in [375.0, 768.0, 1440.0]) {
      for (final scale in [1.0, 2.0]) {
        testWidgets('fits $width px, ${locale.languageCode}, text x$scale', (
          t,
        ) async {
          await _pump(
            t,
            size: Size(width, 1200),
            locale: locale,
            textScale: scale,
          );
          expect(t.takeException(), isNull);
          final l = await AppLocalizations.delegate.load(locale);
          await _tap(t, find.text(l.embassyPolicyNew));
          expect(find.byType(NodePolicyDialog), findsOneWidget);
          expect(t.takeException(), isNull);
        });
      }
    }
  }
}
