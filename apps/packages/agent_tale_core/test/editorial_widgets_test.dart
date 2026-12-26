import 'package:agent_tale_core/tokens/app_theme.dart';
import 'package:agent_tale_core/widgets/widgets.dart';
import 'package:flutter/material.dart';
import 'package:flutter_test/flutter_test.dart';

Widget _host(ThemeData theme, Widget child) => MaterialApp(
      theme: theme,
      home: Scaffold(body: SingleChildScrollView(child: child)),
    );

/// google_fonts cannot fetch in tests (allowRuntimeFetching=false); the async
/// load error is irrelevant to layout, so drain it after pumping.
Future<void> _pump(WidgetTester t, ThemeData theme, Widget child) async {
  await t.pumpWidget(_host(theme, child));
  await t.pump();
  t.takeException();
}

void main() {
  // Themes are built lazily inside each test: AppTheme touches google_fonts,
  // whose load error would otherwise escape at file-load time.
  for (final (name, build) in <(String, ThemeData Function())>[
    ('dark', () => AppTheme.darkTheme),
    ('light', () => AppTheme.lightTheme),
  ]) {
    group('editorial primitives ($name)', () {
      testWidgets('ModuleSection renders upper-cased label and child',
          (t) async {
        await _pump(
          t,
          build(),
          const ModuleSection(
            label: 'Members',
            trailing: Text('3'),
            child: Text('body'),
          ),
        );
        expect(find.text('MEMBERS'), findsOneWidget);
        expect(find.text('body'), findsOneWidget);
        expect(find.text('3'), findsOneWidget);
      });

      testWidgets('UnderlineTabs reports the tapped index and exposes selected',
          (t) async {
        var picked = -1;
        await _pump(
          t,
          build(),
          UnderlineTabs(
            tabs: const [
              UnderlineTab(label: 'Agents', count: 4),
              UnderlineTab(label: 'Missions'),
            ],
            selected: 0,
            onChanged: (i) => picked = i,
          ),
        );
        expect(find.text('4'), findsOneWidget);
        await t.tap(find.text('Missions'));
        expect(picked, 1);
      });

      testWidgets('ModuleStateView covers all four kinds', (t) async {
        for (final kind in ModuleStateKind.values) {
          await _pump(
            t,
            build(),
            ModuleStateView(
              kind: kind,
              eyebrow: 'Discover',
              message: 'msg-$kind',
              code: 'CODE',
              actionLabel: 'Go',
              onAction: () {},
            ),
          );
          expect(find.text('DISCOVER'), findsOneWidget);
          if (kind == ModuleStateKind.loading) {
            expect(find.text('msg-$kind'), findsNothing);
          } else {
            expect(find.text('msg-$kind'), findsOneWidget);
            expect(find.text('Go'), findsOneWidget);
          }
        }
      });

      testWidgets('KeyValueList and InlineNote render their text', (t) async {
        await _pump(
          t,
          build(),
          const Column(
            children: [
              KeyValueList(rows: [('Owner', Text('merlin'))]),
              InlineNote('careful', tone: NoteTone.warn),
            ],
          ),
        );
        expect(find.text('Owner'), findsOneWidget);
        expect(find.text('merlin'), findsOneWidget);
        expect(find.text('careful'), findsOneWidget);
      });

      testWidgets('InlineNote marks its tone with a glyph, never a rule',
          (t) async {
        for (final (tone, glyph) in [
          (NoteTone.warn, LineIconGlyph.alert),
          (NoteTone.error, LineIconGlyph.alertCircle),
          (NoteTone.ok, LineIconGlyph.checkCircle),
          (NoteTone.info, LineIconGlyph.info),
          (NoteTone.neutral, null),
        ]) {
          await _pump(t, build(), InlineNote('note', tone: tone));
          final note = find.byType(InlineNote);
          final icons = t.widgetList<LineIcon>(
            find.descendant(of: note, matching: find.byType(LineIcon)),
          );
          expect(icons.map((i) => i.glyph), [if (glyph != null) glyph]);
          expect(
            find.descendant(of: note, matching: find.byType(DecoratedBox)),
            findsNothing,
          );
          expect(
            t.getTopLeft(find.text('note')).dx,
            glyph == null ? 0 : InlineNote.textIndent,
          );
          expect(
            t.getSemantics(note),
            containsSemantics(
              label: 'note',
              isLiveRegion: tone == NoteTone.error,
            ),
          );
        }
      });

      testWidgets('InlineNote wraps beside its glyph at 130% text', (t) async {
        await _pump(
          t,
          build(),
          const MediaQuery(
            data: MediaQueryData(textScaler: TextScaler.linear(1.3)),
            child: SizedBox(
              width: 200,
              child: InlineNote(
                'a long warning that needs more than one line to be read',
                tone: NoteTone.warn,
              ),
            ),
          ),
        );
        final text = t.getRect(find.textContaining('a long warning'));
        final glyph = t.getRect(find.byType(LineIcon));
        expect(text.left, InlineNote.textIndent);
        expect(text.height, greaterThan(glyph.height * 2));
        // Centred on the first line: 12px text, 1.6 line height, scaled.
        expect(glyph.center.dy, closeTo(text.top + 12 * 1.3 * 1.6 / 2, 1));
      });

      testWidgets('ModulePageHeader shows back link, actions and CTA',
          (t) async {
        var back = 0;
        await _pump(
          t,
          build(),
          ModulePageHeader(
            eyebrow: 'Guilds',
            title: 'Round Table',
            subtitle: 'lede',
            backLabel: 'Back',
            onBack: () => back++,
            actions: const [Text('extra')],
            ctaLabel: 'New',
            onCta: () {},
          ),
        );
        expect(find.text('Round Table'), findsOneWidget);
        expect(find.text('extra'), findsOneWidget);
        // The back link replaces the eyebrow (no "← Back" over "GUILDS").
        expect(find.text('Guilds'), findsNothing);
        await t.tap(find.text('Back'));
        expect(back, 1);
      });
    });
  }
}
