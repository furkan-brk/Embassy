import 'dart:math' as math;

import 'package:agent_tale_core/tokens/tokens.dart';
import 'package:agent_tale_core/utils/wallet_format.dart';
import 'package:flutter/material.dart';
import 'package:flutter_test/flutter_test.dart';

// ── WCAG 2.x contrast helpers ───────────────────────────────────────────────

/// [fg] composited over the opaque [bg] (alpha blending).
Color _over(Color fg, Color bg) {
  final a = fg.a;
  double ch(double f, double b) => f * a + b * (1 - a);
  return Color.from(
    alpha: 1,
    red: ch(fg.r, bg.r),
    green: ch(fg.g, bg.g),
    blue: ch(fg.b, bg.b),
  );
}

double _luminance(Color c) {
  double lin(double v) =>
      v <= 0.03928 ? v / 12.92 : math.pow((v + 0.055) / 1.055, 2.4).toDouble();
  return 0.2126 * lin(c.r) + 0.7152 * lin(c.g) + 0.0722 * lin(c.b);
}

/// Contrast ratio of [fg] drawn on [bg]; translucent colours are composited
/// first ([bg] over the page when it is itself translucent).
double contrast(Color fg, Color bg, {Color? page}) {
  final base = bg.a < 1 ? _over(bg, page ?? const Color(0xFFFFFFFF)) : bg;
  final top = fg.a < 1 ? _over(fg, base) : fg;
  final l1 = _luminance(top), l2 = _luminance(base);
  return (math.max(l1, l2) + 0.05) / (math.min(l1, l2) + 0.05);
}

const _palettes = {
  'midnight': AppColors.midnight,
  'light': AppColors.light,
  'dark': AppColors.dark,
};

void main() {
  group('Design Tokens & Theme', () {
    test('AppBreakpoints correctly classifies widths', () {
      expect(AppBreakpoints.isMobile(375), isTrue);
      expect(AppBreakpoints.isMobile(600), isFalse);

      expect(AppBreakpoints.isNarrow(700), isTrue);
      expect(AppBreakpoints.isNarrow(768), isFalse);

      expect(AppBreakpoints.isMedium(850), isTrue);
      expect(AppBreakpoints.isMedium(900), isFalse);

      expect(AppBreakpoints.isTablet(950), isTrue);
      expect(AppBreakpoints.isDesktop(1200), isTrue);
    });

    test('AppSpacing scales are monotonically non-decreasing', () {
      expect(AppSpacing.xs < AppSpacing.sm, isTrue);
      expect(AppSpacing.sm < AppSpacing.md, isTrue);
      expect(AppSpacing.md < AppSpacing.lg, isTrue);
      expect(AppSpacing.lg < AppSpacing.xl, isTrue);
      expect(AppSpacing.xl < AppSpacing.xxl, isTrue);
    });

    test('Tail & Tale palette anchors', () {
      const midnight = Color(0xFF0B1D36);
      const bone = Color(0xFFF5F2EB);
      const steel = Color(0xFF8FB3D9);

      // Midnight + light share the Bone content; they differ in the shell.
      for (final c in [AppColors.midnight, AppColors.light]) {
        expect(c.bg, bone);
        expect(c.primary, midnight);
        expect(c.onPrimary, bone);
        expect(c.textH, midnight);
        expect(c.brightness, Brightness.light);
      }
      expect(AppColors.midnight.shellBg, midnight);
      expect(AppColors.midnight.shellAccent, steel);
      expect(AppColors.light.shellBg, const Color(0xFFE8E3D8));

      expect(AppColors.dark.bg, midnight);
      expect(AppColors.dark.shellBg, const Color(0xFF06111F));
      expect(AppColors.dark.primary, steel);
      expect(AppColors.dark.onPrimary, midnight);
      expect(AppColors.dark.brightness, Brightness.dark);
    });

    test('shape and sizing tokens', () {
      expect(AppRadius.sm < AppRadius.md, isTrue);
      expect(AppRadius.md < AppRadius.lg, isTrue);
      expect(AppRadius.lg, 16);
      expect(AppRadius.xl, 24);
      expect(AppSizing.navSidebar, 256);
      expect(AppSizing.navRail, 72);
      expect(AppSizing.shellBar, 72);
      expect(AppSizing.assistantPanel, 320);
      expect(AppSizing.assistantRail, 64);
      expect(AppSizing.shellPageGap, 8);
    });

    test('copyWith and lerp carry the shell tokens', () {
      final c = AppColors.midnight.copyWith(shellBg: const Color(0xFF000000));
      expect(c.shellBg, const Color(0xFF000000));
      expect(c.shellAccent, AppColors.midnight.shellAccent);
      final mid = AppColors.midnight.lerp(AppColors.dark, 1);
      expect(mid.shellBg, AppColors.dark.shellBg);
      expect(mid.focusRing, AppColors.dark.focusRing);
      expect(mid.primaryHover, AppColors.dark.primaryHover);
    });

    test('Wallet formatting helper', () {
      expect(
        shortWalletLabel('0x1234567890abcdef1234567890abcdef12345678'),
        '0x1234…5678',
      );
      expect(shortWalletLabel(''), '');
      expect(shortWalletLabel(null), '');
    });
  });

  group('Contrast (WCAG AA)', () {
    for (final MapEntry(key: name, value: c) in _palettes.entries) {
      final surfaces = {
        'bg': c.bg,
        'surface': c.surface,
        'card': c.card,
        'card2': c.card2,
        'elevated': c.elevated,
      };

      test('$name: text tokens ≥ 4.5:1 on every content surface', () {
        final texts = {
          'textH': c.textH,
          'textB': c.textB,
          'textM': c.textM,
          'primaryText': c.primaryText,
          'gold': c.gold,
          'olive': c.olive,
          'success': c.success,
          'warning': c.warning,
          'error': c.error,
          'info': c.info,
          'peerNode': c.peerNode,
        };
        for (final t in texts.entries) {
          for (final s in surfaces.entries) {
            expect(
              contrast(t.value, s.value),
              greaterThanOrEqualTo(4.5),
              reason: '$name ${t.key} on ${s.key}: '
                  '${contrast(t.value, s.value).toStringAsFixed(2)}',
            );
          }
        }
      });

      test('$name: control edges and focus ring ≥ 3:1 on every surface', () {
        for (final edge in {
          'borderStrong': c.borderStrong,
          'focusRing': c.focusRing,
        }.entries) {
          for (final s in surfaces.entries) {
            expect(
              contrast(edge.value, s.value),
              greaterThanOrEqualTo(3),
              reason: '$name ${edge.key} on ${s.key}: '
                  '${contrast(edge.value, s.value).toStringAsFixed(2)}',
            );
          }
        }
      });

      test('$name: on-fill text ≥ 4.5:1', () {
        for (final pair in {
          'onPrimary/primary': (c.onPrimary, c.primary),
          'onPrimary/primaryHover': (c.onPrimary, c.primaryHover),
          'onPrimary/error (onError)': (c.onPrimary, c.error),
          'onPrimary/gold (onSecondary)': (c.onPrimary, c.gold),
          'onPrimary/olive (onTertiary)': (c.onPrimary, c.olive),
          'textH/buttonSoft': (c.textH, c.buttonSoft),
          'textH/buttonSoftHover': (c.textH, c.buttonSoftHover),
          'onButtonDanger/buttonDanger': (c.onButtonDanger, c.buttonDanger),
          'onButtonDanger/buttonDangerHover': (
            c.onButtonDanger,
            c.buttonDangerHover,
          ),
        }.entries) {
          final (fg, bg) = pair.value;
          expect(
            contrast(fg, bg),
            greaterThanOrEqualTo(4.5),
            reason: '$name ${pair.key}: '
                '${contrast(fg, bg).toStringAsFixed(2)}',
          );
        }
      });

      test('$name: shell text, accent and danger ≥ 4.5:1 on the shell', () {
        for (final s in {
          'shellBg': c.shellBg,
          'shellRaised': c.shellRaised,
          // Hovered nav rows / menu items sit on this fill.
          'shellHover': c.shellHover,
        }.entries) {
          for (final t in {
            'onShell': c.onShell,
            'onShellMuted': c.onShellMuted,
            'shellAccent': c.shellAccent,
            'shellDanger': c.shellDanger,
          }.entries) {
            expect(
              contrast(t.value, s.value),
              greaterThanOrEqualTo(4.5),
              reason: '$name ${t.key} on ${s.key}: '
                  '${contrast(t.value, s.value).toStringAsFixed(2)}',
            );
          }
        }
        // Shell lines are decorative but must stay visible.
        expect(contrast(c.shellHairline, c.shellBg), greaterThan(1.1));
        // The hover fill must be distinguishable from the shell itself (it may
        // equal the raised fill on the dark shells). `shellPageEdge` is decorative
        // (transparent on the dark shells), so it carries no contrast bar.
        expect(c.shellHover, isNot(c.shellBg));
      });
    }

    test('helper composites translucent colours', () {
      // Midnight @ 50 % over Bone is a mid grey, well under pure Midnight.
      final half = const Color(0xFF0B1D36).withValues(alpha: 0.5);
      expect(
        contrast(half, const Color(0xFFF5F2EB)),
        lessThan(contrast(const Color(0xFF0B1D36), const Color(0xFFF5F2EB))),
      );
      expect(
        contrast(const Color(0xFFFFFFFF), const Color(0xFF000000)),
        closeTo(21, 0.01),
      );
    });
  });
}
