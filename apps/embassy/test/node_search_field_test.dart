import 'package:agent_tale_core/agent_tale_core.dart';
import 'package:agent_tale_embassy_ui/agent_tale_embassy_ui.dart';
import 'package:flutter/material.dart';
import 'package:flutter_test/flutter_test.dart';

void main() {
  // The default test platform is Android, whose standard density hides the
  // offset that desktop browsers (compact density) add.
  for (final (name, density) in [
    ('compact', VisualDensity.compact),
    ('standard', VisualDensity.standard),
  ]) {
    testWidgets('hint and typed text line up with the icon ($name density)',
        (t) async {
      final controller = TextEditingController();
      addTearDown(controller.dispose);
      await t.pumpWidget(
        MaterialApp(
          theme: NodeDesign.themeFor(AppColors.light)
              .copyWith(visualDensity: density),
          builder: (_, child) => NodeDesign(child: Scaffold(body: child)),
          home: Center(
            child: NodeSearchField(
              controller: controller,
              semanticLabel: 'Search tools',
              hint: 'Name or service',
              width: 400,
            ),
          ),
        ),
      );
      double centre(Finder f) => t.getCenter(f).dy;
      final icon = centre(find.byType(LineIcon));
      expect(centre(find.byType(NodeFieldFrame)), moreOrLessEquals(icon));
      expect(
        centre(find.text('Name or service')),
        moreOrLessEquals(icon, epsilon: 1),
      );

      await t.enterText(find.byType(TextField), 'crm');
      await t.pumpAndSettle();
      expect(
        centre(find.byType(EditableText)),
        moreOrLessEquals(icon, epsilon: 1),
      );

      // The label names the field for screen readers; it is not drawn.
      expect(find.text('Search tools'), findsNothing);
      expect(find.bySemanticsLabel(RegExp('Search tools')), findsOneWidget);
    });
  }
}
