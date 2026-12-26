import 'package:agent_tale_core/widgets/line_icon.dart';
import 'package:flutter/material.dart';
import 'package:flutter_test/flutter_test.dart';

void main() {
  test('every glyph has drawing data', () {
    final empty = [
      for (final g in LineIconGlyph.values)
        if (!lineIconHasGlyph(g)) g,
    ];
    expect(empty, isEmpty);
  });

  testWidgets('decorative by default, labelled when asked', (tester) async {
    final handle = tester.ensureSemantics();
    await tester.pumpWidget(
      const Directionality(
        textDirection: TextDirection.ltr,
        child: Column(
          children: [
            LineIcon(LineIconGlyph.copy, color: Color(0xFF000000)),
            LineIcon(
              LineIconGlyph.trash,
              color: Color(0xFF000000),
              semanticLabel: 'Delete',
            ),
          ],
        ),
      ),
    );
    expect(find.bySemanticsLabel('Delete'), findsOneWidget);
    expect(tester.getSize(find.byType(LineIcon).first), const Size(20, 20));
    handle.dispose();
  });

  testWidgets('keeps its size inside a tight, larger box', (tester) async {
    // Toolbar/palette tiles hand the icon tight 34x34 constraints; the glyph
    // must stay at its declared size instead of stretching to the box.
    await tester.pumpWidget(
      const Directionality(
        textDirection: TextDirection.ltr,
        child: Center(
          child: SizedBox.square(
            dimension: 34,
            child: LineIcon(
              LineIconGlyph.undo,
              size: 16,
              color: Color(0xFF000000),
            ),
          ),
        ),
      ),
    );
    expect(
      tester.getSize(
        find.descendant(
          of: find.byType(LineIcon),
          matching: find.byType(CustomPaint),
        ),
      ),
      const Size(16, 16),
    );
  });

  testWidgets('takes the IconTheme colour when none is given', (tester) async {
    await tester.pumpWidget(
      const Directionality(
        textDirection: TextDirection.ltr,
        child: IconTheme(
          data: IconThemeData(color: Color(0xFF123456)),
          child: LineIcon(LineIconGlyph.check),
        ),
      ),
    );
    final paint = tester.widget<CustomPaint>(
      find.descendant(
        of: find.byType(LineIcon),
        matching: find.byType(CustomPaint),
      ),
    );
    expect((paint.painter as dynamic).color, const Color(0xFF123456));
  });
}
