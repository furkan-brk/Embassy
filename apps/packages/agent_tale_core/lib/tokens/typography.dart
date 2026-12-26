// Typography tokens (Inter + Fira Code) — `context.text.<scale>` plus mono +
// shell-chrome helpers.
// Inline `TextStyle(fontSize: …)` is banned in views (ratchet `inline-fontSize`);
// derive from the scale with `.copyWith(...)` or the helpers below.

import 'package:flutter/material.dart';
import 'package:google_fonts/google_fonts.dart';

import 'colors.dart';

/// `context.text.<scale>` — ergonomic access to the shared type scale
/// (symmetric with `context.colors`). Prefer this over inline `TextStyle`
/// so typography stays consistent; use `.copyWith(...)` for per-use tweaks.
extension TextX on BuildContext {
  TextTheme get text => Theme.of(this).textTheme;

  /// Fira Code — the single home for monospace typography (numbers, wallet
  /// addresses, tx hashes, token names, JSON/prompt/code blocks). Prefer this
  /// (or [AppFonts.mono] for TextStyle literals) so mono stays consistent
  /// app-wide. Seeded from [TextTheme.bodySmall]; override per-use with
  /// [monoWith].
  ///
  /// A module that bundles its own monospace font ([AppMonoFont]) gets that
  /// one: the standalone Embassy panel may not fetch Fira Code (CSP), and a
  /// missing font renders as blank text.
  TextStyle get mono => _monoFont(this, Theme.of(this).textTheme.bodySmall!);

  /// Convenience wrapper for a mono style with common per-use tweaks.
  TextStyle monoWith({double? size, FontWeight? weight, Color? color}) =>
      _monoFont(
        this,
        Theme.of(this)
            .textTheme
            .bodySmall!
            .copyWith(fontSize: size, fontWeight: weight, color: color),
      );

  /// Design's recurring 9.5px micro label (shell chrome): nav group
  /// overlines (w700 / ls 1.6) and bottom-nav item labels (w600 / ls 0.2).
  TextStyle microLabel({
    Color? color,
    FontWeight weight = FontWeight.w700,
    double letterSpacing = 1.6,
  }) =>
      text.labelSmall!.copyWith(
        fontSize: 9.5,
        fontWeight: weight,
        letterSpacing: letterSpacing,
        color: color,
      );

  /// Design's 14px emphasized menu/wordmark label (shell chrome): More-drawer
  /// rows (w600) and the compact "TALE" brand (w800).
  TextStyle menuLabel({Color? color, FontWeight weight = FontWeight.w600}) =>
      text.bodyMedium!.copyWith(fontSize: 14, fontWeight: weight, color: color);
}

/// `context.type.<role>` — the editorial module-page roles, on the Tail & Tale
/// type scale (Inter + Fira Code): eyebrow / h1 / h2 / h3 / lede / label /
/// micro / small / body / mono. Built on [TextX.text] so they follow the
/// theme's colours; use `.copyWith(color: …)` for per-use tweaks. Prefer these
/// over raw `fontSize`.
extension TypeRolesX on BuildContext {
  AppTypeRoles get type => AppTypeRoles._(this);
}

/// Optional local typeface for modules that bundle a monospace font.
class AppMonoFont extends ThemeExtension<AppMonoFont> {
  const AppMonoFont(this.family);
  final String family;

  @override
  AppMonoFont copyWith({String? family}) => AppMonoFont(family ?? this.family);

  @override
  AppMonoFont lerp(AppMonoFont? other, double t) =>
      other == null || t < 0.5 ? this : other;
}

TextStyle _monoFont(BuildContext context, TextStyle textStyle) {
  final font = Theme.of(context).extension<AppMonoFont>();
  return font == null
      ? GoogleFonts.firaCode(textStyle: textStyle)
      : textStyle.copyWith(fontFamily: font.family);
}

class AppTypeRoles {
  const AppTypeRoles._(this._ctx);
  final BuildContext _ctx;

  TextTheme get _t => Theme.of(_ctx).textTheme;
  AppColors get _c =>
      Theme.of(_ctx).extension<AppColors>() ?? AppColors.midnight;

  TextStyle _mono({required TextStyle textStyle}) => _monoFont(_ctx, textStyle);

  /// Overline above a page title — mono 12 / w500 / ls 0.72, muted;
  /// uppercase by caller.
  TextStyle get eyebrow => _mono(
        textStyle: _t.labelSmall!.copyWith(
          fontSize: 12,
          fontWeight: FontWeight.w500,
          height: 1.4,
          letterSpacing: 0.72,
          color: _c.textM,
        ),
      );

  /// Page title — h1 40 / w700 / ls -1 / 1.1.
  TextStyle get h1 => _t.displayLarge!.copyWith(color: _c.textH);

  /// Section title — h2 28 / w600 / ls -0.7 / 1.2.
  TextStyle get h2 => _t.headlineLarge!.copyWith(color: _c.textH);

  /// Card / sub-section title — h3 20 / w600 / ls -0.5 / 1.3.
  TextStyle get h3 => _t.headlineSmall!.copyWith(color: _c.textH);

  /// Page lede under the title — lead 18 / w400 / 1.6.
  TextStyle get lede => _t.bodyLarge!.copyWith(
        fontSize: 18,
        fontWeight: FontWeight.w400,
        height: 1.6,
        color: _c.textB,
      );

  /// Uppercase section / field label (10.5 / w700 / ls 1.4) — dense UI role
  /// with no Tail & Tale counterpart, size kept.
  TextStyle get label => _t.labelSmall!.copyWith(
        fontSize: 10.5,
        fontWeight: FontWeight.w700,
        letterSpacing: 1.4,
        color: _c.textM,
      );

  /// Badge text on card art (8.5 / w800 / ls 0.6), uppercase by caller —
  /// size kept.
  TextStyle get micro => _t.labelSmall!.copyWith(
        fontSize: 8.5,
        fontWeight: FontWeight.w800,
        letterSpacing: 0.6,
        color: _c.textM,
      );

  /// Secondary copy (12 / textM) — size kept.
  TextStyle get small =>
      _t.bodySmall!.copyWith(fontSize: 12, height: 1.5, color: _c.textM);

  /// Running body copy — body-sm 14 / w400 / 1.6.
  TextStyle get body =>
      _t.bodyMedium!.copyWith(fontSize: 14, height: 1.6, color: _c.textB);

  /// Inline mono — code 13 / Fira Code / textB.
  TextStyle get mono => _mono(
        textStyle: _t.bodySmall!.copyWith(fontSize: 13, color: _c.textB),
      );

  /// Shell overline — mono 11 / w500 / ls 0.72 (sidebar group labels, the
  /// brand byline, the PLANNED tag, the nav count badge); uppercase by caller.
  TextStyle get monoCaps => _mono(
        textStyle: _t.labelSmall!.copyWith(
          fontSize: 11,
          fontWeight: FontWeight.w500,
          height: 1.2,
          letterSpacing: 0.72,
          color: _c.textM,
        ),
      );

  /// Shell meta — mono 12 / w400 (shortcut hint, credit balance, wallet).
  TextStyle get monoSmall => _mono(
        textStyle: _t.bodySmall!.copyWith(
          fontSize: 12,
          fontWeight: FontWeight.w400,
          height: 1.2,
          color: _c.textM,
        ),
      );

  /// Shell counter — mono 10 / w500 (the bell's unread pill).
  TextStyle get monoMicro => _mono(
        textStyle: _t.labelSmall!.copyWith(
          fontSize: 10,
          fontWeight: FontWeight.w500,
          height: 1.6,
          letterSpacing: 0,
          color: _c.textM,
        ),
      );

  /// Page tab label (13.5) — AppTabs.
  TextStyle get tabLabel => _t.bodyMedium!.copyWith(fontSize: 13.5);

  /// Page tab count — mono 10.5 (AppTabs).
  TextStyle get tabCount => mono.copyWith(fontSize: 10.5);
}

/// Font family tokens. [sans] / [mono] resolve (and lazily register) Inter
/// and Fira Code via google_fonts — use them where a full [TextX.mono] /
/// [TextX.monoWith] style isn't convenient (e.g. adding a family to an
/// existing TextStyle literal).
class AppFonts {
  static final String sans = GoogleFonts.inter().fontFamily!;
  static final String mono = GoogleFonts.firaCode().fontFamily!;

  /// Display serif for the tome card's engraved title (Cormorant Garamond —
  /// covers Turkish glyphs).
  static final String serif = GoogleFonts.cormorantGaramond().fontFamily!;

  /// Tome card title: bold, widely tracked serif caps. [size] scales with the
  /// card width, so it is a parameter rather than a fixed scale step.
  static TextStyle tomeTitle(double size, Color color) =>
      GoogleFonts.cormorantGaramond(
        fontSize: size,
        fontWeight: FontWeight.w700,
        letterSpacing: size * 0.14,
        height: 1.1,
        color: color,
      );
}
