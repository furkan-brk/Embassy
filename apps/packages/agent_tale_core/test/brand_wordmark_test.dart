import 'package:agent_tale_core/tokens/app_theme.dart';
import 'package:agent_tale_core/tokens/colors.dart';
import 'package:agent_tale_core/widgets/brand_mark.dart';
import 'package:agent_tale_core/widgets/brand_wordmark.dart';
import 'package:flutter/material.dart';
import 'package:flutter_test/flutter_test.dart';

Future<void> _pump(
  WidgetTester t,
  Widget child, {
  AppColors colors = AppColors.midnight,
}) async {
  await t.pumpWidget(
    MaterialApp(
      theme: AppTheme.forColors(colors),
      home: Scaffold(body: Center(child: child)),
    ),
  );
}

/// The box around the family name: the Container whose child is the
/// family-name Text.
Container _box(WidgetTester t, BrandProduct p) => t.widget<Container>(
      find
          .ancestor(of: find.text(p.family!), matching: find.byType(Container))
          .first,
    );

void main() {
  group('BrandWordmark', () {
    for (final p in BrandProduct.values.where((p) => p.family != null)) {
      for (final colors in [AppColors.midnight, AppColors.dark]) {
        testWidgets('${p.label} on ${colors.brightness.name}', (t) async {
          await _pump(t, BrandWordmark(product: p), colors: colors);
          final box = _box(t, p);
          final family = t.widget<Text>(find.text(p.family!));
          if (p.filled) {
            // Tale: filled with the text colour, letters hollow (ground).
            final d = box.decoration! as BoxDecoration;
            expect(d.color, colors.textH);
            expect(family.style!.color, colors.bg);
            expect(box.foregroundDecoration, isNull);
          } else {
            // Tail: outlined, muted text, no fill.
            expect(box.decoration, isNull);
            final d = box.foregroundDecoration! as BoxDecoration;
            expect((d.border! as Border).top.color, colors.borderStrong);
            expect(family.style!.color, colors.textM);
          }
        });
      }
    }

    testWidgets('Embassy is its name alone, without a box', (t) async {
      final handle = t.ensureSemantics();
      await _pump(
        t,
        const BrandWordmark(product: BrandProduct.embassy, showMark: true),
      );
      expect(find.text('Embassy'), findsOneWidget);
      expect(find.textContaining('Tail'), findsNothing);
      expect(find.bySemanticsLabel('Embassy'), findsOneWidget);
      handle.dispose();
    });

    testWidgets('onDark forces the dark palette on a light theme', (t) async {
      await _pump(
        t,
        const BrandWordmark(product: BrandProduct.agentTale, onDark: true),
        colors: AppColors.light,
      );
      final d = _box(t, BrandProduct.agentTale).decoration! as BoxDecoration;
      expect(d.color, AppColors.dark.textH);
      expect(t.widget<Text>(find.text('Tale')).style!.color, AppColors.dark.bg);
    });

    testWidgets('ratios follow the name size (40 px)', (t) async {
      await _pump(
        t,
        const BrandWordmark(product: BrandProduct.finterTail, size: 40),
      );
      final box = _box(t, BrandProduct.finterTail);
      final pad = box.padding! as EdgeInsets;
      expect(pad.left, closeTo(0.22 * 40, 1e-9));
      expect(pad.top, closeTo(0.02 * 40, 1e-9));
      expect(pad.bottom, closeTo(0.06 * 40, 1e-9));
      final d = box.foregroundDecoration! as BoxDecoration;
      expect(
        (d.borderRadius! as BorderRadius).topLeft.x,
        closeTo(0.14 * 40, 1e-9),
      );
      expect((d.border! as Border).top.width, closeTo(0.06 * 40, 1e-9));
      final gap = t.widget<Padding>(
        find
            .ancestor(of: find.byWidget(box), matching: find.byType(Padding))
            .first,
      );
      expect((gap.padding as EdgeInsets).left, closeTo(0.12 * 40, 1e-9));
    });

    testWidgets('small sizes keep the minimums', (t) async {
      await _pump(
        t,
        const BrandWordmark(product: BrandProduct.finterTail, size: 10),
      );
      final box = _box(t, BrandProduct.finterTail);
      expect((box.padding! as EdgeInsets).left, 4);
      final d = box.foregroundDecoration! as BoxDecoration;
      expect((d.borderRadius! as BorderRadius).topLeft.x, 3);
      expect((d.border! as Border).top.width, 1);
      final gap = t.widget<Padding>(
        find
            .ancestor(of: find.byWidget(box), matching: find.byType(Padding))
            .first,
      );
      expect((gap.padding as EdgeInsets).left, 3);
      expect(t.takeException(), isNull);
    });

    testWidgets('reads as one label; the box is not read apart', (t) async {
      final handle = t.ensureSemantics();
      await _pump(t, const BrandWordmark(product: BrandProduct.agentTale));
      expect(find.bySemanticsLabel('Agent Tale'), findsOneWidget);
      expect(find.bySemanticsLabel('Tale'), findsNothing);
      expect(find.bySemanticsLabel(RegExp(r'^Agent\s*$')), findsNothing);
      handle.dispose();
    });

    testWidgets('showMark draws the mark of products that have one', (t) async {
      await _pump(
        t,
        const BrandWordmark(product: BrandProduct.agentTale, showMark: true),
      );
      expect(find.byType(BrandMark), findsOneWidget);
      await _pump(
        t,
        const BrandWordmark(product: BrandProduct.embassy, showMark: true),
      );
      expect(
        t.widget<BrandMark>(find.byType(BrandMark)).product,
        BrandProduct.embassy,
      );
      await _pump(
        t,
        const BrandWordmark(
          product: BrandProduct.finterTail,
          showMark: true,
        ),
      );
      expect(find.byType(BrandMark), findsNothing);
    });

    testWidgets('keeps its size under text zoom', (t) async {
      await t.pumpWidget(
        MaterialApp(
          theme: AppTheme.midnightTheme,
          home: const MediaQuery(
            data: MediaQueryData(textScaler: TextScaler.linear(2)),
            child: Scaffold(
              body: Center(
                child: BrandWordmark(product: BrandProduct.agentTale),
              ),
            ),
          ),
        ),
      );
      final zoomed = t.getSize(find.byType(BrandWordmark));
      await _pump(t, const BrandWordmark(product: BrandProduct.agentTale));
      expect(t.getSize(find.byType(BrandWordmark)), zoomed);
    });
  });
}
