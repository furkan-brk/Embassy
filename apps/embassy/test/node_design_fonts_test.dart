import 'package:agent_tale_core/agent_tale_core.dart';
import 'package:agent_tale_embassy_ui/agent_tale_embassy_ui.dart';
import 'package:flutter/material.dart';
import 'package:flutter_test/flutter_test.dart';
import 'package:google_fonts/google_fonts.dart';

/// The node serves the panel under a CSP that blocks Google Fonts, so any text
/// that asks for a font the panel does not bundle renders blank.
void main() {
  setUpAll(() => GoogleFonts.config.allowRuntimeFetching = false);

  testWidgets('every text under NodeDesign uses a bundled font', (
    tester,
  ) async {
    await tester.pumpWidget(
      MaterialApp(
        theme: NodeDesign.themeFor(AppColors.dark),
        builder: (_, child) => NodeDesign(child: Scaffold(body: child)),
        home: Builder(
          builder: (context) => ListView(
            children: [
              Text('mono', style: context.mono),
              Text('monoWith', style: context.monoWith(size: 12)),
              AppTextField(
                initialValue: '0xabc',
                label: 'Node address',
                hint: 'hint',
                style: context.monoWith(size: 12),
              ),
              ActionChip(label: const Text('get_stock'), onPressed: () {}),
              ElevatedButton(onPressed: () {}, child: const Text('elevated')),
              OutlinedButton(onPressed: () {}, child: const Text('outlined')),
              TextButton(
                onPressed: () => showDialog<void>(
                  context: context,
                  builder: (_) => const AlertDialog(
                    title: Text('dialog title'),
                    content: Text('dialog content'),
                  ),
                ),
                child: const Text('open'),
              ),
            ],
          ),
        ),
      ),
    );
    await tester.tap(find.text('open'));
    await tester.pumpAndSettle();

    expect(find.text('dialog title'), findsOneWidget);
    expect(find.text('0xabc'), findsOneWidget);
    final wrong = <String>[];
    void check(InlineSpan span) => span.visitChildren((s) {
          if (s is TextSpan && (s.text ?? '').isNotEmpty) {
            final family = s.style?.fontFamily ?? span.style?.fontFamily;
            if (family == null ||
                !family.startsWith('packages/agent_tale_embassy_ui/')) {
              wrong.add('"${s.text}" -> $family');
            }
          }
          return true;
        });
    for (final w in tester.widgetList<RichText>(
      find.byType(RichText, skipOffstage: false),
    )) {
      check(w.text);
    }
    for (final w in tester.widgetList<EditableText>(
      find.byType(EditableText),
    )) {
      check(TextSpan(text: w.controller.text, style: w.style));
    }
    expect(wrong, isEmpty);
  });
}
