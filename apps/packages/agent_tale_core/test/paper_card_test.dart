import 'package:agent_tale_core/agent_tale_core.dart';
import 'package:agent_tale_core/widgets/paper_card/ink.dart';
import 'package:agent_tale_core/widgets/paper_card/sheets.dart';
import 'package:flutter/material.dart';
import 'package:flutter_test/flutter_test.dart';

Widget _host(Widget child) => MaterialApp(
      theme: ThemeData(extensions: const [AppColors.dark]),
      home: Scaffold(body: child),
    );

void main() {
  group('PaperCard', () {
    testWidgets('paints every face and frame without errors', (tester) async {
      final specs = [
        for (final r in CharacterRarity.values)
          for (final a in CharacterType.values)
            PaperCardSpec.agent(
              name: 'Senior Backend Engineer',
              seed: '${a.index}',
              rarity: r,
              archetype: a,
            ),
        for (var t = 0; t < 4; t++)
          PaperCardSpec.tale(
            name: 'Sprint',
            seed: 'w$t',
            tier: t,
            steps: t * 3,
          ),
        for (var t = 0; t < 4; t++)
          for (var s = 0; s < 3; s++)
            PaperCardSpec.mission(
              name: 'Gece Nöbeti',
              seed: 'm$t',
              tier: t,
              style: s,
            ),
        for (var s = 0; s < 3; s++)
          PaperCardSpec.guild(name: 'Demir Kalem', seed: 'g', style: s),
      ];
      tester.view.physicalSize = const Size(2400, 4000);
      tester.view.devicePixelRatio = 1;
      addTearDown(tester.view.reset);
      await tester.pumpWidget(
        _host(
          SingleChildScrollView(
            child: Wrap(
              children: [
                for (final s in specs)
                  SizedBox(width: 120, child: PaperCard(spec: s, onTap: () {})),
              ],
            ),
          ),
        ),
      );
      await tester.pump();
      expect(tester.takeException(), isNull);
      expect(find.byType(PaperCard), findsNWidgets(specs.length));
    });

    testWidgets('is one button labelled with the name', (tester) async {
      final handle = tester.ensureSemantics();
      var taps = 0;
      await tester.pumpWidget(
        _host(
          Center(
            child: SizedBox(
              width: 200,
              child: PaperCard(
                spec: PaperCardSpec.guild(name: 'Altın Pusula', seed: '3'),
                onTap: () => taps++,
              ),
            ),
          ),
        ),
      );
      expect(
        tester.getSemantics(find.byType(PaperCard)),
        containsSemantics(label: 'Altın Pusula', isButton: true),
      );
      await tester.tap(find.byType(PaperCard));
      expect(taps, 1);
      handle.dispose();
    });
  });

  group('paper card layout', () {
    test('rarity maps onto the four frames', () {
      expect(
        [for (final r in CharacterRarity.values) paperTier(r)],
        [0, 1, 1, 2, 3],
      );
    });

    test('a Tale constellation runs from the first star to the last', () {
      for (final steps in [0, 2, 3, 5, 9, 30]) {
        final l = taleLayout('tale', steps);
        final n = l.pts.length;
        expect(n, steps.clamp(2, 9));
        // Every star but the first has an incoming edge, every star but the
        // last an outgoing one: one connected path from start to end.
        for (var i = 1; i < n; i++) {
          expect(l.edges.any((e) => e.$2 == i), isTrue, reason: 'in $i/$n');
        }
        for (var i = 0; i < n - 1; i++) {
          expect(l.edges.any((e) => e.$1 == i), isTrue, reason: 'out $i/$n');
        }
      }
    });

    test('the seeded generator is deterministic', () {
      final a = rng('seed'), b = rng('seed');
      for (var i = 0; i < 20; i++) {
        final v = a();
        expect(v, b());
        expect(v, inInclusiveRange(0, 1));
      }
    });

    test('long names split into two balanced lines', () {
      expect(
        paperNameLines('SENIOR BACKEND ENGINEER', split: true),
        ['SENIOR BACKEND', 'ENGINEER'],
      );
      expect(paperNameLines('ORACLE', split: true), ['ORACLE']);
      expect(paperNameLines('A B', split: false), ['A B']);
    });

    test('Turkish capitals keep the dotted İ', () {
      expect(paperUpper('Bilge', turkish: true), 'BİLGE');
      expect(paperUpper('Bilge'), 'BILGE');
    });
  });
}
