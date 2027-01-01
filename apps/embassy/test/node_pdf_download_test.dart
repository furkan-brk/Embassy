// A page opened before an update cannot load the PDF writer any more.
import 'dart:async';

import 'package:agent_tale_core/agent_tale_core.dart';
import 'package:agent_tale_embassy_ui/agent_tale_embassy_ui.dart';
import 'package:agent_tale_embassy_ui/view/widget/node/common/node_pdf_download.dart';
import 'package:flutter/material.dart';
import 'package:flutter_test/flutter_test.dart';

const _sheet = NodeReportContentSheet(
  title: 'Stok',
  kicker: 'RAPOR',
  version: 'JSON',
  facts: [],
  note: '',
  fileName: 'stok.pdf',
);

Future<void> _press(WidgetTester t, Object error) async {
  await t.pumpWidget(
    MaterialApp(
      locale: const Locale('tr'),
      theme: NodeDesign.themeFor(AppColors.light),
      localizationsDelegates: AppLocalizations.localizationsDelegates,
      supportedLocales: AppLocalizations.supportedLocales,
      home: Scaffold(
        body: Builder(
          builder: (context) => TextButton(
            onPressed: () => saveNodePdf(
              context,
              _sheet,
              loadWriter: () async => throw error,
            ),
            child: const Text('indir'),
          ),
        ),
      ),
    ),
  );
  await t.tap(find.text('indir'));
  await t.pump();
  await t.pump(const Duration(seconds: 1));
}

void main() {
  testWidgets('an outdated page is asked to refresh', (t) async {
    await _press(t, DeferredLoadException('404'));
    expect(find.textContaining('Sayfayı yenileyip'), findsOneWidget);
    expect(find.text('Yenile'), findsOneWidget);
  });

  testWidgets('another failure only offers a new try', (t) async {
    await _press(t, StateError('font'));
    expect(find.textContaining('PDF hazırlanamadı'), findsOneWidget);
    expect(find.text('Yenile'), findsNothing);
  });
}
