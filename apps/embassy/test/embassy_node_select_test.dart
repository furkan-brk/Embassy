import 'package:agent_tale_core/tokens/ui.dart';
import 'package:agent_tale_core/widgets/app_form_fields.dart';
import 'package:agent_tale_embassy_ui/view/widget/node/common/node_table.dart';
import 'package:flutter/material.dart';
import 'package:flutter/services.dart';
import 'package:flutter_test/flutter_test.dart';

final _panel = find
    .ancestor(of: find.byType(MenuItemButton), matching: find.byType(Material))
    .first;

void main() {
  Future<void> pump(WidgetTester t, {required bool compact}) => t.pumpWidget(
        MaterialApp(
          theme: AppTheme.lightTheme
              .copyWith(visualDensity: VisualDensity.compact),
          home: Scaffold(
            body: Center(
              child: SizedBox(
                width: 170,
                child: NodeSelect(
                  compact: compact,
                  value: 'internal',
                  items: const [
                    AppDropdownItem('public', 'Herkese açık'),
                    AppDropdownItem('internal', 'Kurum içi'),
                    AppDropdownItem('secret', 'Gizli'),
                  ],
                  onChanged: (_) {},
                ),
              ),
            ),
          ),
        ),
      );

  for (final compact in [false, true]) {
    testWidgets('the menu is as wide as the frame (compact: $compact)',
        (t) async {
      await pump(t, compact: compact);
      final field = t.getRect(find.byType(NodeFieldFrame));
      expect(field.width, 170);
      await t.tapAt(field.centerLeft + const Offset(4, 0));
      await t.pumpAndSettle();
      final panel = t.getRect(_panel);
      expect(panel.left, field.left);
      expect(panel.right, field.right);
      expect(panel.top, field.bottom + 4);
    });
  }

  testWidgets('opens from the keyboard', (t) async {
    await pump(t, compact: true);
    await t.sendKeyEvent(LogicalKeyboardKey.tab);
    await t.pump();
    await t.sendKeyEvent(LogicalKeyboardKey.enter);
    await t.pumpAndSettle();
    expect(find.text('Gizli'), findsOneWidget);
  });
}
