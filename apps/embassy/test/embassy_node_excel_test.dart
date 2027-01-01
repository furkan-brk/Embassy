// The Excel form of a report: which buttons show, what they ask the node for
// and what happens when it refuses.
import 'dart:convert';
import 'dart:typed_data';

import 'package:agent_tale_core/agent_tale_core.dart';
import 'package:agent_tale_embassy_ui/agent_tale_embassy_ui.dart';
import 'package:agent_tale_embassy_ui/view/widget/node/delivery/node_report_excel.dart';
import 'package:flutter/material.dart';
import 'package:flutter_test/flutter_test.dart';
import 'package:http/http.dart' as http;
import 'package:http/testing.dart';

Future<List<http.Request>> _pump(
  WidgetTester t,
  Widget child, {
  http.Response Function(http.Request)? reply,
  Size size = const Size(1440, 1400),
}) async {
  t.view.physicalSize = size;
  t.view.devicePixelRatio = 1;
  addTearDown(t.view.reset);
  final requests = <http.Request>[];
  final api = NodeApi(
    baseUrl: 'https://node.test',
    client: MockClient((r) async {
      requests.add(r);
      return reply?.call(r) ?? http.Response('{}', 200);
    }),
  )..token = 'tok';
  final events = NodeEventStream(
    api: api,
    opener: (_, __) => const Stream.empty(),
  );
  addTearDown(events.stop);
  await t.pumpWidget(
    MaterialApp(
      locale: const Locale('tr'),
      theme: AppTheme.midnightTheme,
      localizationsDelegates: AppLocalizations.localizationsDelegates,
      supportedLocales: AppLocalizations.supportedLocales,
      home: Scaffold(
        body: NodeScope(
          session: NodeSession(api: api)
            ..roles = {NodeRole.officer}
            ..address = '0x9999999999999999999999999999999999999999',
          events: events,
          child: child,
        ),
      ),
    ),
  );
  await _frames(t);
  return requests;
}

Future<void> _frames(WidgetTester t) async {
  for (var i = 0; i < 10; i++) {
    await t.pump(const Duration(milliseconds: 60));
  }
}

void main() {
  testWidgets('Saves the workbook the node made', (t) async {
    String? name;
    Uint8List? saved;
    final requests = await _pump(
      t,
      NodeReportExcel(
        reportId: '0xab',
        viewer: false,
        onSaveFile: (n, b, _) => (name, saved) = (n, b),
      ),
      reply: (_) => http.Response(
        jsonEncode({
          'filename': 'embassy-report-ab.xlsx',
          'content': base64Encode([80, 75]),
        }),
        200,
      ),
    );
    expect(find.text("Excel'de aç"), findsNothing);
    await t.tap(find.text('Excel indir'));
    await _frames(t);
    expect(requests.single.url.path, '/api/v1/approvals/0xab/xlsx');
    expect(name, 'embassy-report-ab.xlsx');
    expect(saved, [80, 75]);
  });

  testWidgets('Opens the viewer page of a received report', (t) async {
    Uri? opened;
    final requests = await _pump(
      t,
      NodeReportExcel(
        reportId: '0xab',
        viewer: true,
        inbound: true,
        onOpen: (u) async {
          opened = u;
          return true;
        },
      ),
      reply: (_) => http.Response('{"url":"/office/T"}', 200),
    );
    await t.tap(find.text("Excel'de aç"));
    await _frames(t);
    expect(requests.single.method, 'POST');
    expect(requests.single.url.path, '/api/v1/inbound/0xab/xlsx/view');
    expect('$opened', 'https://node.test/office/T');
  });

  testWidgets('A refusal opens nothing and the button works again', (t) async {
    var opened = false;
    final requests = await _pump(
      t,
      NodeReportExcel(
        reportId: '0xab',
        viewer: true,
        onOpen: (_) async => opened = true,
      ),
      reply: (_) => http.Response('{"error":{"code":"TAMPER_DETECTED"}}', 409),
    );
    await t.tap(find.text("Excel'de aç"));
    await _frames(t);
    expect(opened, isFalse);
    await t.tap(find.text("Excel'de aç"), warnIfMissed: false);
    await _frames(t);
    expect(requests, hasLength(2));
  });

  for (final (format, body, shown) in [
    ('json', '{"a":1}', true),
    ('csv', 'a,b\n1,2', true),
    ('text', 'hello', false),
  ]) {
    testWidgets('Approval page of a $format report on a phone', (t) async {
      await _pump(
        t,
        const NodeApprovalDetailScreen(id: 'r1'),
        size: const Size(360, 3000),
        reply: (r) => r.url.path == '/api/v1/approvals/r1'
            ? http.Response(
                jsonEncode({
                  'reportId': 'r1',
                  'state': 'pending_approval',
                  'format': format,
                  'summary': body,
                  'officeViewer': true,
                }),
                200,
              )
            : http.Response('{}', 404),
      );
      expect(t.takeException(), isNull);
      final n = shown ? findsOneWidget : findsNothing;
      expect(find.text("Excel'de aç"), n);
      expect(find.text('Excel indir'), n);
    });
  }
}
