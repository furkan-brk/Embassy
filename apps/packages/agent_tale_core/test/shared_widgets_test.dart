import 'package:agent_tale_core/l10n/gen/app_localizations.dart';
import 'package:agent_tale_core/tokens/app_theme.dart';
import 'package:agent_tale_core/tokens/colors.dart';
import 'package:agent_tale_core/widgets/app_buttons.dart';
import 'package:agent_tale_core/widgets/app_dialogs.dart';
import 'package:agent_tale_core/widgets/app_form_fields.dart';
import 'package:agent_tale_core/widgets/module_page.dart';
import 'package:agent_tale_core/widgets/module_state_view.dart';
import 'package:agent_tale_core/widgets/phase_tag.dart';
import 'package:agent_tale_core/widgets/status_pill.dart';
import 'package:flutter/material.dart';
import 'package:flutter/services.dart';
import 'package:flutter_test/flutter_test.dart';

void main() {
  group('Shared Widgets', () {
    testWidgets('a checkbox row shares one label, focus and disabled state',
        (t) async {
      final semantics = t.ensureSemantics();
      try {
        var checked = false;
        var changes = 0;
        Widget row({required bool enabled}) => MaterialApp(
              theme: AppTheme.darkTheme,
              home: Scaffold(
                body: StatefulBuilder(
                  builder: (_, update) => AppCheckboxRow(
                    title: const Text('Include tool'),
                    subtitle: const Text('Read orders'),
                    value: checked,
                    onChanged: enabled
                        ? (v) => update(() {
                              changes++;
                              checked = v;
                            })
                        : null,
                  ),
                ),
              ),
            );
        await t.pumpWidget(row(enabled: true));
        await t.tap(find.text('Read orders'));
        await t.pumpAndSettle();
        expect(checked, isTrue);
        expect(
          t.getSemantics(find.byType(CheckboxListTile)),
          containsSemantics(isChecked: true, isEnabled: true),
        );
        await t.sendKeyEvent(LogicalKeyboardKey.tab);
        await t.pump();
        await t.sendKeyEvent(LogicalKeyboardKey.space);
        await t.pumpAndSettle();
        expect(checked, isFalse);
        await t.pumpWidget(row(enabled: false));
        await t.tap(find.text('Include tool'));
        await t.pumpAndSettle();
        expect(changes, 2);
        expect(
          t.getSemantics(find.byType(CheckboxListTile)),
          containsSemantics(isEnabled: false),
        );
      } finally {
        semantics.dispose();
      }
    });

    testWidgets('inline status announces a failure and exposes a single retry',
        (t) async {
      final semantics = t.ensureSemantics();
      try {
        var retries = 0;
        await t.pumpWidget(
          MaterialApp(
            theme: AppTheme.darkTheme,
            home: Scaffold(
              body: SizedBox(
                width: 280,
                child: ModuleStateView.inline(
                  kind: ModuleStateKind.error,
                  message: 'This service could not be reached',
                  actionLabel: 'Retry',
                  onAction: () => retries++,
                ),
              ),
            ),
          ),
        );
        expect(
          t.getSemantics(find.byType(ModuleStateView)),
          containsSemantics(isLiveRegion: true),
        );
        expect(find.byType(StateMark), findsNothing);
        await t.tap(find.text('Retry'));
        expect(retries, 1);
      } finally {
        semantics.dispose();
      }
    });

    testWidgets('PrimaryButton renders and responds to tap', (tester) async {
      var tapped = false;

      await tester.pumpWidget(
        MaterialApp(
          theme: AppTheme.darkTheme,
          home: Scaffold(
            body: PrimaryButton(
              label: 'Click Me',
              onPressed: () {
                tapped = true;
              },
            ),
          ),
        ),
      );

      expect(find.text('Click Me'), findsOneWidget);

      await tester.tap(find.text('Click Me'));
      await tester.pumpAndSettle();

      expect(tapped, isTrue);
    });

    testWidgets('StatusPill renders label and icon dot', (tester) async {
      await tester.pumpWidget(
        MaterialApp(
          theme: AppTheme.darkTheme,
          home: const Scaffold(
            body: StatusPill(
              label: 'ONLINE',
              color: Colors.green,
            ),
          ),
        ),
      );

      expect(find.text('ONLINE'), findsOneWidget);
    });

    testWidgets('PhaseTag is one muted word with a hint', (tester) async {
      await tester.pumpWidget(
        MaterialApp(
          localizationsDelegates: AppLocalizations.localizationsDelegates,
          supportedLocales: AppLocalizations.supportedLocales,
          theme: AppTheme.darkTheme,
          home: const Scaffold(body: PhaseTag()),
        ),
      );

      final text = tester.widget<Text>(find.text('Planned'));
      expect(text.style?.color, AppColors.dark.textM);
      expect(
        find.byWidgetPredicate(
          (w) =>
              w is Tooltip &&
              w.message == 'Shows sample data. Not connected yet.',
        ),
        findsOneWidget,
      );
    });

    testWidgets('ModulePageHeader puts the tag on the title row',
        (tester) async {
      await tester.pumpWidget(
        MaterialApp(
          localizationsDelegates: AppLocalizations.localizationsDelegates,
          supportedLocales: AppLocalizations.supportedLocales,
          theme: AppTheme.darkTheme,
          home: const Scaffold(
            body: ModulePageHeader(
              eyebrow: 'AUTOMATIONS',
              title: 'Reflexes',
              tag: PhaseTag(),
            ),
          ),
        ),
      );

      final title = tester.getRect(find.text('Reflexes'));
      final tag = tester.getRect(find.text('Planned'));
      expect(tag.left, greaterThan(title.right));
      expect(tag.bottom, lessThanOrEqualTo(title.bottom));
      expect(tag.top, greaterThan(title.top));
    });

    testWidgets(
        'DestructiveButton and destructive TextLinkButton use red fill and white text',
        (tester) async {
      for (final (theme, colors) in [
        (AppTheme.midnightTheme, AppColors.midnight),
        (AppTheme.lightTheme, AppColors.light),
        (AppTheme.darkTheme, AppColors.dark),
      ]) {
        await tester.pumpWidget(
          MaterialApp(
            theme: theme,
            themeAnimationDuration: Duration.zero,
            home: Scaffold(
              body: Column(
                children: [
                  DestructiveButton(label: 'Cancel job', onPressed: () {}),
                  TextLinkButton(
                    label: 'Remove item',
                    destructive: true,
                    onPressed: () {},
                  ),
                ],
              ),
            ),
          ),
        );

        final filled = tester.widget<FilledButton>(find.byType(FilledButton));
        expect(
          filled.style?.backgroundColor?.resolve({}),
          colors.buttonDanger,
        );
        expect(
          tester.widget<Text>(find.text('Cancel job')).style?.color,
          colors.onButtonDanger,
        );

        final textBtn = tester.widget<TextButton>(find.byType(TextButton));
        expect(
          textBtn.style?.backgroundColor?.resolve({}),
          colors.buttonDanger,
        );
        expect(
          tester.widget<Text>(find.text('Remove item')).style?.color,
          colors.onButtonDanger,
        );
      }
    });

    testWidgets('AppDialog forwards isDestructive for non-primary actions',
        (tester) async {
      await tester.pumpWidget(
        MaterialApp(
          theme: AppTheme.midnightTheme,
          home: Scaffold(
            body: AppDialog(
              title: 'Leave?',
              content: const Text('Unsaved'),
              actions: [
                DialogAction(label: 'Stay', onPressed: () {}),
                DialogAction(
                  label: 'Discard',
                  isDestructive: true,
                  onPressed: () {},
                ),
              ],
            ),
          ),
        ),
      );

      final alert = tester.widget<AlertDialog>(find.byType(AlertDialog));
      expect(alert.actionsOverflowButtonSpacing, 8);
      final discard = tester.widget<TextLinkButton>(
        find.widgetWithText(TextLinkButton, 'Discard'),
      );
      expect(discard.destructive, isTrue);
      final stay = tester.widget<TextLinkButton>(
        find.widgetWithText(TextLinkButton, 'Stay'),
      );
      expect(stay.destructive, isFalse);
    });
  });
}
