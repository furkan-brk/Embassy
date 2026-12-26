import 'package:agent_tale_core/tokens/colors.dart';
import 'package:agent_tale_core/widgets/brand_mark.dart';
import 'package:flutter/material.dart';
import 'package:flutter_test/flutter_test.dart';

void main() {
  group('BrandMark and Color Tokens', () {
    test('AppAccents contains additive brand tokens with exact values', () {
      expect(AppAccents.brandInk, const Color(0xFF0F172A));
      expect(AppAccents.brandSky, const Color(0xFF38BDF8));
    });

    test('AppColors dark and light themes contain theme-aware brand tokens',
        () {
      expect(AppColors.dark.brandInk, const Color(0xFFF5F2EB));
      expect(AppColors.dark.brandSky, const Color(0xFF8FB3D9));

      expect(AppColors.light.brandInk, const Color(0xFF0D2340));
      expect(AppColors.light.brandSky, const Color(0xFF5282AC));
    });

    test('WCAG AA tokens and Tome tokens are preserved', () {
      // Midnight/Bone palette values (v3.193).
      expect(AppColors.dark.borderStrong, const Color(0xFF6E8EB0));
      expect(AppColors.dark.primaryText, const Color(0xFF8FB3D9));
      expect(AppColors.light.borderStrong, const Color(0xFF747D87));
      expect(AppColors.light.primaryText, const Color(0xFF0B1D36));

      expect(AppAccents.tomeParchment, const Color(0xFFF1EADB));
      expect(AppAccents.tomeGold, const Color(0xFFC9A24E));
      expect(AppAccents.tomeBack, const Color(0xFF221C17));
    });

    testWidgets('BrandMark renders at default size (30x30)', (tester) async {
      await tester.pumpWidget(
        MaterialApp(
          theme: ThemeData.dark().copyWith(
            extensions: const [AppColors.dark],
          ),
          home: const Scaffold(
            body: Center(
              child: BrandMark(),
            ),
          ),
        ),
      );

      final finder = find.byType(BrandMark);
      expect(finder, findsOneWidget);
      final size = tester.getSize(finder);
      expect(size.width, 30.0);
      expect(size.height, 30.0);
    });

    testWidgets(
        'BrandMark renders at small size (<= 24px) for small geometry variant',
        (tester) async {
      await tester.pumpWidget(
        MaterialApp(
          theme: ThemeData.light().copyWith(
            extensions: const [AppColors.light],
          ),
          home: const Scaffold(
            body: Center(
              child: BrandMark(size: 20),
            ),
          ),
        ),
      );

      final finder = find.byType(BrandMark);
      expect(finder, findsOneWidget);
      final size = tester.getSize(finder);
      expect(size.width, 20.0);
      expect(size.height, 20.0);
    });

    for (final (size, eye) in [(64.0, 2.77), (24.0, 4.71)]) {
      testWidgets('Embassy Tail mark at $size px: bridge, open arch and eyes',
          (tester) async {
        await tester.pumpWidget(
          MaterialApp(
            theme: ThemeData.light().copyWith(
              extensions: const [AppColors.light],
            ),
            home: Center(
              child: BrandMark(size: size, product: BrandProduct.embassyTail),
            ),
          ),
        );
        // Points on the 64-unit grid, from the kit's logo-anatomisi.md.
        const inDeck = Offset(16, 10.8);
        const inArch = Offset(32, 52);
        final inEye = Offset(12.8 + eye - 0.4, 33.5);
        expect(
          find.descendant(
            of: find.byType(BrandMark),
            matching: find.byType(CustomPaint),
          ),
          paints
            ..path(
              color: AppColors.light.brandInk,
              includes: [inDeck, const Offset(12, 50)],
              excludes: [inArch, inEye],
            )
            ..path(
              color: AppColors.light.brandSky,
              includes: [const Offset(48, 10.8), const Offset(52, 50)],
              excludes: [inArch, const Offset(51.2, 33.5)],
            ),
        );
      });
    }

    for (final (name, colors) in [
      ('light', AppColors.light),
      ('midnight', AppColors.midnight),
      ('dark', AppColors.dark),
    ]) {
      for (final (size, eye) in [(32.0, 2.77), (24.0, 4.71)]) {
        testWidgets('Dungeon Master mark at $size px on $name primary',
            (tester) async {
          await tester.pumpWidget(
            MaterialApp(
              theme: ThemeData.light().copyWith(extensions: [colors]),
              home: Center(child: DungeonMasterMark(size: size)),
            ),
          );
          final sky = colors == AppColors.dark
              ? AppAccents.brandSkyDeep
              : AppColors.dark.brandSky;
          const inSeam = Offset(32, 45);
          const underHood = Offset(22, 32);
          const inFold = Offset(20.4, 56);
          expect(
            find.descendant(
              of: find.byType(DungeonMasterMark),
              matching: find.byType(CustomPaint),
            ),
            paints
              ..path(
                color: colors.onPrimary,
                includes: [
                  const Offset(28, 10),
                  const Offset(10, 50),
                  const Offset(28, 55),
                ],
                excludes: [
                  inSeam,
                  underHood,
                  inFold,
                  Offset(24 + eye - 0.4, 21.5),
                ],
              )
              ..path(
                color: sky,
                includes: [
                  const Offset(36, 10),
                  const Offset(54, 50),
                  const Offset(36, 55),
                ],
                excludes: [inSeam, const Offset(40, 21.5)],
              ),
          );
          // WCAG 1.4.11: both halves stand out from the button.
          for (final tone in [colors.onPrimary, sky]) {
            final a = tone.computeLuminance() + 0.05;
            final b = colors.primary.computeLuminance() + 0.05;
            expect(a > b ? a / b : b / a, greaterThanOrEqualTo(3));
          }
        });
      }
    }

    for (final (name, colors) in [
      ('light', AppColors.light),
      ('midnight', AppColors.midnight),
      ('dark', AppColors.dark),
    ]) {
      testWidgets('Dungeon Master mark on the page and shell, $name',
          (tester) async {
        for (final c in [colors, colors.shellScoped]) {
          await tester.pumpWidget(
            MaterialApp(
              key: UniqueKey(),
              theme: ThemeData.light().copyWith(extensions: [c]),
              home: const Center(child: DungeonMasterMark.plain()),
            ),
          );
          expect(
            find.descendant(
              of: find.byType(DungeonMasterMark),
              matching: find.byType(CustomPaint),
            ),
            paints
              ..path(color: c.brandInk)
              ..path(color: c.brandSky),
          );
          for (final tone in [c.brandInk, c.brandSky]) {
            final a = tone.computeLuminance() + 0.05;
            final b = c.bg.computeLuminance() + 0.05;
            expect(a > b ? a / b : b / a, greaterThanOrEqualTo(3));
          }
        }
      });
    }
  });
}
