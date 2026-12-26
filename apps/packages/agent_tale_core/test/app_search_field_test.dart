import 'package:agent_tale_core/tokens/ui.dart';
import 'package:agent_tale_core/widgets/widgets.dart';
import 'package:flutter/material.dart';
import 'package:flutter_test/flutter_test.dart';
import 'package:get/get.dart';

Widget _host(RxString query, ValueChanged<String> onChanged) => MaterialApp(
      theme: ThemeData(extensions: const [AppColors.light]),
      home: Scaffold(
        body: SizedBox(
          width: 320,
          child: AppSearchField(
            placeholder: 'Search agents',
            value: query,
            onChanged: onChanged,
          ),
        ),
      ),
    );

void main() {
  testWidgets('Agent Tale search keeps its frame and one editable input',
      (t) async {
    await t.pumpWidget(_host(''.obs, (_) {}));
    final frame = find.byType(AppSearchFrame);
    final icon = find.byType(LineIcon);
    final field = find.byType(AppTextField);
    expect(t.getSize(frame), const Size(320, 48));
    expect(t.getSize(icon), const Size.square(18));
    expect(t.getTopLeft(icon).dx - t.getTopLeft(frame).dx, 15);
    expect(t.getTopLeft(field).dx - t.getTopRight(icon).dx, 10);
    expect(t.widget<LineIcon>(icon).glyph, LineIconGlyph.search);
    expect(t.widget<AppTextField>(field).fieldStyle, AppFieldStyle.bare);
    expect(find.byType(EditableText), findsOneWidget);
    expect(find.text('Search agents'), findsOneWidget);
  });

  testWidgets('typing preserves the caret and external resets do not echo',
      (t) async {
    final query = 'orcle'.obs;
    final edits = <String>[];
    final search = _host(query, (value) {
      edits.add(value);
      query.value = value;
    });
    await t.pumpWidget(search);
    final input = find.byType(EditableText);
    final controller = t.widget<EditableText>(input).controller;
    expect(controller.text, 'orcle');
    await t.showKeyboard(input);
    const edit = TextEditingValue(
      text: 'oracle',
      selection: TextSelection.collapsed(offset: 3),
    );
    t.testTextInput.updateEditingValue(edit);
    await t.pump();
    expect(controller.value, edit);
    expect(query.value, 'oracle');
    query.value = '';
    await t.pump();
    expect(controller.text, isEmpty);
    expect(edits, ['oracle']);
    await t.pumpWidget(const SizedBox.shrink());
    query.value = 'later';
    await t.pump();
    expect(t.takeException(), isNull);
  });
}
