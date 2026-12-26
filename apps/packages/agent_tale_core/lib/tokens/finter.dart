// Finter Tail design tokens — the "Finter Tail · Sıfırdan" artboards
// (FSidebar, Main, FMusteriler, … FDurumlar). Finter has its own two-palette
// look (Midnight / Bone) and its own type scale, so it does not borrow the
// Agent Tale content tokens; everything a Finter screen paints comes from
// here:
//
//   final p = FinterPalette.of(context);   // page, card, line, h, b, m, acc…
//   final t = context.finterType;          // h1, kpi, kicker, body…
//   FinterSidebarPalette.bg                 // the always-dark sidebar
//   FinterRadius.card / FinterSizing.navRow
//
// Theme mapping (product decision): the app's `dark` theme shows the design's
// Midnight palette; `midnight` and `light` (both light brightness) show Bone.
// [FinterPalette.appColors] re-points the shared AppColors tokens at the
// active palette so core widgets (AppTextField, AppDropdown, ListRow…) inside
// the Finter frame take Finter colours without knowing about Finter.

import 'package:flutter/material.dart';
import 'package:google_fonts/google_fonts.dart';

import 'colors.dart';

/// The 18 content tokens of the Finter design, plus the two chart tones the
/// sales artboard adds. Plain class (not a ThemeExtension): read it with
/// [FinterPalette.of].
@immutable
class FinterPalette {
  const FinterPalette({
    required this.isMidnight,
    required this.page,
    required this.card,
    required this.card2,
    required this.line,
    required this.line2,
    required this.h,
    required this.b,
    required this.m,
    required this.acc,
    required this.accBg,
    required this.pri,
    required this.onPri,
    required this.ok,
    required this.okBg,
    required this.warn,
    required this.warnBg,
    required this.bad,
    required this.badBg,
    required this.chartDim,
    required this.chartWarn,
  });

  /// True for the Midnight palette, false for Bone.
  final bool isMidnight;

  /// Page canvas inside the rounded content frame.
  final Color page;

  /// Raised surface: cards, KPI cells, the selected list row.
  final Color card;

  /// Secondary fill: secondary pill buttons, chips, code spans, notes.
  final Color card2;

  /// Hairline: card edges, row dividers, KPI grid gaps.
  final Color line;

  /// Stronger line: control outlines, table-header rule, hover fill of a
  /// secondary button, dashed boxes.
  final Color line2;

  /// Headings and emphasised values.
  final Color h;

  /// Body copy.
  final Color b;

  /// Muted copy: labels, meta, kickers.
  final Color m;

  /// Accent: links, chart bars, the regular segment.
  final Color acc;
  final Color accBg;

  /// Primary pill fill and its text.
  final Color pri;
  final Color onPri;

  final Color ok;
  final Color okBg;
  final Color warn;
  final Color warnBg;
  final Color bad;
  final Color badBg;

  /// Sales artboard: an idle bar (the day that is not the selected range).
  final Color chartDim;

  /// Sales artboard: the "quiet hour" bar. Bone uses a brighter amber here
  /// than [warn] so a 10px swatch still reads.
  final Color chartWarn;

  static const midnight = FinterPalette(
    isMidnight: true,
    page: Color(0xFF11284A),
    card: Color(0xFF163258),
    card2: Color(0xFF1E3D6B),
    line: Color(0x2E8FB3D9), // rgba(143,179,217,.18)
    line2: Color(0x578FB3D9), // rgba(143,179,217,.34)
    h: Color(0xFFF5F2EB),
    b: Color(0xFFC9D4E0),
    m: Color(0xFFA9BCD0),
    acc: Color(0xFF8FB3D9),
    accBg: Color(0x248FB3D9), // rgba(143,179,217,.14)
    pri: Color(0xFFF5F2EB),
    onPri: Color(0xFF0B1D36),
    ok: Color(0xFF8CC7A1),
    okBg: Color(0x248CC7A1), // rgba(140,199,161,.14)
    warn: Color(0xFFE2B457),
    warnBg: Color(0x24E2B457), // rgba(226,180,87,.14)
    bad: Color(0xFFEC8A7C),
    badBg: Color(0x24EC8A7C), // rgba(236,138,124,.14)
    chartDim: Color(0xFF3A5A86),
    chartWarn: Color(0xFFE2B457),
  );

  static const bone = FinterPalette(
    isMidnight: false,
    page: Color(0xFFF5F2EB),
    card: Color(0xFFFAF8F5),
    card2: Color(0xFFE8E3D8),
    line: Color(0x1F0B1D36), // rgba(11,29,54,.12)
    line2: Color(0x420B1D36), // rgba(11,29,54,.26)
    h: Color(0xFF0B1D36),
    b: Color(0xFF383E42),
    m: Color(0xFF5C6368),
    acc: Color(0xFF2F5E8F),
    accBg: Color(0xFFE1EAF3),
    pri: Color(0xFF0B1D36),
    onPri: Color(0xFFF5F2EB),
    ok: Color(0xFF2E6B47),
    okBg: Color(0xFFE3EFE6),
    warn: Color(0xFF8A5A00),
    warnBg: Color(0xFFF6ECD6),
    bad: Color(0xFFA33A2C),
    badBg: Color(0xFFF7E4E0),
    chartDim: Color(0xFFA9BCD0),
    chartWarn: Color(0xFFB8860B),
  );

  /// Midnight when the ambient theme is dark (the app's `dark` variant),
  /// Bone otherwise (`midnight` and `light` are both light brightness).
  static FinterPalette of(BuildContext context) =>
      forBrightness(Theme.of(context).brightness);

  static FinterPalette forBrightness(Brightness brightness) =>
      brightness == Brightness.dark ? midnight : bone;

  /// The shared AppColors tokens re-pointed at this palette, for the theme
  /// the Finter frame installs around its pages. Brightness is kept, so
  /// [FinterPalette.of] still resolves to this palette inside.
  AppColors get appColors {
    final base = isMidnight ? AppColors.dark : AppColors.midnight;
    return base.copyWith(
      bg: page,
      surface: card,
      card: card,
      card2: card2,
      elevated: isMidnight ? card2 : card,
      border: line2,
      border2: line2,
      borderStrong: line2,
      hairline: line,
      primary: pri,
      primaryHover: pri,
      primaryText: acc,
      onPrimary: onPri,
      focusRing: FinterSidebarPalette.accent,
      gold: acc,
      olive: m,
      success: ok,
      error: bad,
      warning: warn,
      info: acc,
      textH: h,
      textB: b,
      textM: m,
    );
  }
}

/// The Finter sidebar is always Midnight ink, whatever the theme (FSidebar).
abstract final class FinterSidebarPalette {
  /// Sidebar canvas, and the desk behind the rounded content frame.
  static const bg = Color(0xFF0B1D36);

  /// Active / hovered nav row, monogram and device boxes.
  static const raised = Color(0xFF12284A);

  /// Active icon, byline, badge fill, the keyboard focus ring everywhere.
  static const accent = Color(0xFF8FB3D9);

  /// Group labels, idle icons, secondary lines.
  static const muted = Color(0xFFA9BCD0);

  /// Primary text on the sidebar.
  static const on = Color(0xFFF5F2EB);

  /// "Connected" dot on the till card.
  static const ok = Color(0xFF8CC7A1);

  /// rgba(143,179,217,.2) — edges and the divider above the footer.
  static const hairline = Color(0x338FB3D9);

  /// AppColors for widgets that sit ON the sidebar (the narrow top bar's
  /// navigation), so they read sidebar colours.
  static AppColors get appColors => AppColors.dark.copyWith(
        bg: bg,
        surface: raised,
        card: raised,
        card2: raised,
        elevated: raised,
        border: hairline,
        border2: hairline,
        borderStrong: muted,
        hairline: hairline,
        primary: accent,
        primaryHover: accent,
        primaryText: accent,
        onPrimary: bg,
        focusRing: accent,
        gold: accent,
        textH: on,
        textB: on,
        textM: muted,
      );
}

/// Fixed colours of the till-screen preview (FKasa): a physical Android ÖKC
/// device, so it does not follow the theme.
abstract final class FinterDevicePalette {
  static const bezelTop = Color(0xFF22282F);
  static const bezelBottom = Color(0xFF181C21);
  static const bezelEdge = Color(0xFF2E353E);

  /// rgba(0,0,0,.28) — the device's drop shadow.
  static const bezelShadow = Color(0x47000000);
  static const screen = Color(0xFFF6F4EF);
  static const surface = Color(0xFFFFFFFF);
  static const ink = Color(0xFF1A2026);
  static const muted = Color(0xFF5C6368);
  static const rule = Color(0xFFE4DFD4);
  static const ruleSoft = Color(0xFFEEEAE1);
  static const qtyBox = Color(0xFFF0ECE3);
  static const footer = Color(0xFFFAF8F4);
  static const cashEdge = Color(0xFFCFC8B8);
  static const side = Color(0xFFECE8DF);
  static const customerChip = Color(0xFFE1EAF3);

  /// The Finter card on the till: Midnight ink and its parts.
  static const card = Color(0xFF0B1D36);
  static const cardRaised = Color(0xFF12284A);
  static const cardIconBox = Color(0xFF1B3A66);
  static const cardIcon = Color(0xFFE2B457);
  static const cardOn = Color(0xFFF5F2EB);
  static const cardAccent = Color(0xFF8FB3D9);
  static const cardMuted = Color(0xFFA9BCD0);
  static const cardOk = Color(0xFF8CC7A1);

  /// rgba(11,29,54,.28) — the Finter card's shadow.
  static const cardShadow = Color(0x470B1D36);

  /// rgba(143,179,217,.35) — ghost button edge on the card.
  static const ghostEdge = Color(0x598FB3D9);

  /// rgba(143,179,217,.14) — ghost button hover.
  static const ghostHover = Color(0x248FB3D9);

  /// rgba(143,179,217,.2) — countdown track.
  static const track = Color(0x338FB3D9);
}

/// Corner radii of the Finter artboards (px → logical px, no snapping).
abstract final class FinterRadius {
  /// Bars in the customer hour strip.
  static const bar = 3.0;

  /// Hour-chart bar tops.
  static const barTop = 4.0;

  /// Code spans, product chip tops, till qty box, day-chart bar tops.
  static const tag = 6.0;

  /// Monogram box, product chips.
  static const chip = 8.0;

  /// Nav rows, business card, inputs, notices, small icon buttons.
  static const control = 10.0;

  /// Info notice, dashed developer box, branch card, device icon box.
  static const notice = 12.0;

  /// Cards, KPI grid, asides, state icon boxes.
  static const card = 14.0;

  /// Content frame, business section card, chat bubbles.
  static const frame = 16.0;

  /// Sign-in card, till Finter card.
  static const sheet = 18.0;

  /// Till device bezel.
  static const bezel = 30.0;

  /// Pills, dots, badges.
  static const pill = 9999.0;
}

/// Fixed component sizes of the Finter artboards.
abstract final class FinterSizing {
  static const sidebar = 256.0;
  static const brandBlock = 72.0;
  static const businessCard = 52.0;
  static const monogram = 32.0;
  static const navRow = 40.0;
  static const navIcon = 18.0;
  static const badge = 20.0;
  static const footerCard = 52.0;
  static const footerButton = 44.0;
  static const statusDot = 9.0;
  static const smallIcon = 16.0;

  /// Content frame inset from the window (right / top / bottom).
  static const frameInset = 8.0;

  /// Focus ring width (outline: 3px solid #8FB3D9).
  static const focusRing = 3.0;

  /// Pill button heights.
  static const pillSm = 34.0;
  static const pillMd = 40.0;
  static const pill = 44.0;
  static const pillLg = 48.0;

  /// Segment chip (FMusteriler) and tab strip heights.
  static const segChip = 40.0;
  static const tab = 52.0;

  /// Form control heights (FDurumlar 48, FAyarlar 44).
  static const field = 48.0;
  static const fieldSm = 44.0;

  /// State icon box (FDurumlar) and its glyph.
  static const stateIcon = 52.0;
  static const stateGlyph = 24.0;

  /// Numbered step bubble (no-business state).
  static const step = 28.0;

  /// Row heights.
  static const tableRow = 52.0;
  static const listRow = 64.0;

  /// Segment pill (rows 24, detail 26) and its dot.
  static const segPill = 24.0;
  static const segPillLg = 26.0;
  static const segDot = 6.0;

  /// Dot before a list row / status line.
  static const dot = 8.0;

  /// Thin proportional bar (KPI card share, product revenue, progress).
  static const bar = 6.0;

  /// Page max widths per artboard.
  static const pageToday = 1120.0;
  static const pageWide = 1180.0;
  static const pageMedium = 1080.0;
  static const pageForm = 920.0;

  /// State blocks (FDurumlar).
  static const stateDown = 520.0;
  static const stateSignIn = 440.0;
  static const stateNoBusiness = 820.0;
  static const stateEmpty = 560.0;

  /// Detail asides' max widths (FMusteriler 360, FKampanyalar 400,
  /// FKasa 340).
  static const asideCustomer = 360.0;
  static const asideCampaign = 400.0;
  static const asideTill = 340.0;

  /// Lede max width under a page title.
  static const lede = 640.0;

  /// 1px rule (KPI grid gaps, dividers drawn as boxes).
  static const hairline = 1.0;

  /// Width of the title block before the header action wraps under it
  /// (`flex: 1 1 420px`).
  static const headerTitleMin = 420.0;

  /// Sidebar back row (web host only; not in the design).
  static const backRow = 36.0;

  /// Minimum height of the mobile top bar.
  static const topBar = 64.0;
}

/// `context.finterType` — the Finter type scale (Inter + Fira Code). Roles
/// for the recurring pieces, plus a full size scale (`s11`…`s36`, `mono11`…)
/// for one-off copy; tweak weight and colour with `.copyWith`. Colours
/// default to the active [FinterPalette] (headings `h`, copy `b`, meta `m`).
extension FinterTypeX on BuildContext {
  FinterType get finterType => FinterType._(
        Theme.of(this).textTheme,
        FinterPalette.of(this),
      );
}

class FinterType {
  const FinterType._(this._t, this._p);
  final TextTheme _t;
  final FinterPalette _p;

  /// Body line height of the content frame (`line-height: 1.55`).
  static const double bodyHeight = 1.55;

  TextStyle _sans(
    double size, {
    FontWeight weight = FontWeight.w400,
    Color? color,
    double height = bodyHeight,
    double? letterSpacing,
  }) =>
      _t.bodyMedium!.copyWith(
        fontSize: size,
        fontWeight: weight,
        height: height,
        letterSpacing: letterSpacing ?? 0,
        color: color ?? _p.b,
      );

  TextStyle _mono(
    double size, {
    FontWeight weight = FontWeight.w400,
    Color? color,
    double height = bodyHeight,
    double letterSpacing = 0,
  }) =>
      GoogleFonts.firaCode(
        textStyle: _t.bodySmall!.copyWith(
          fontSize: size,
          fontWeight: weight,
          height: height,
          letterSpacing: letterSpacing,
          color: color ?? _p.m,
        ),
      );

  static const _tabular = [FontFeature.tabularFigures()];

  // ── Roles ────────────────────────────────────────────────────────────────

  /// Page title — 36 / 700 / -0.8 / 1.1.
  TextStyle get h1 => _sans(
        36,
        weight: FontWeight.w700,
        height: 1.1,
        letterSpacing: -0.8,
        color: _p.h,
      );

  /// Page title on a phone-width frame (extrapolated; the artboards are
  /// 1440 only) — 28 / 700 / -0.6 / 1.15.
  TextStyle get h1Compact => _sans(
        28,
        weight: FontWeight.w700,
        height: 1.15,
        letterSpacing: -0.6,
        color: _p.h,
      );

  /// Section title ("Dün", "Bugünün kararları") — 22 / 700 / -0.4.
  TextStyle get h2 => _sans(
        22,
        weight: FontWeight.w700,
        height: 1.2,
        letterSpacing: -0.4,
        color: _p.h,
      );

  /// Detail aside title (FKampanyalar) — 22 / 700 / -0.3 / 1.25.
  TextStyle get detailTitle => _sans(
        22,
        weight: FontWeight.w700,
        height: 1.25,
        letterSpacing: -0.3,
        color: _p.h,
      );

  /// Decision card title — 17 / 600 / 1.35.
  TextStyle get cardTitle =>
      _sans(17, weight: FontWeight.w600, height: 1.35, color: _p.h);

  /// Panel title ("Kasada çalışanlar", "Günlere göre ciro") — 16 / 600.
  TextStyle get panelTitle =>
      _sans(16, weight: FontWeight.w600, height: 1.3, color: _p.h);

  /// KPI value — 28 / 700 / -0.6, tabular figures.
  TextStyle get kpi => _sans(
        28,
        weight: FontWeight.w700,
        height: 1.2,
        letterSpacing: -0.6,
        color: _p.h,
      ).copyWith(fontFeatures: _tabular);

  /// Big value in a detail list (`dd`) — 18 / 700.
  TextStyle get value =>
      _sans(18, weight: FontWeight.w700, height: 1.3, color: _p.h)
          .copyWith(fontFeatures: _tabular);

  /// Lede under the page title — 16 / 1.55.
  TextStyle get lede => _sans(16);

  /// Running copy — 14 / 1.55.
  TextStyle get body => _sans(14);

  /// Emphasised line in a row — 14 / 600, heading colour.
  TextStyle get bodyStrong => _sans(14, weight: FontWeight.w600, color: _p.h);

  /// Note / notice copy — 13.5.
  TextStyle get note => _sans(13.5);

  /// Secondary line — 13.
  TextStyle get small => _sans(13);

  /// Caption, KPI sub line, field help — 12.5.
  TextStyle get caption => _sans(12.5);

  /// Mono kicker (KANIT, SON 7 GÜN, table headers) — Fira 11 / 500 / 0.72,
  /// muted; uppercase by caller.
  TextStyle get kicker =>
      _mono(11, weight: FontWeight.w500, height: 1.4, letterSpacing: 0.72);

  /// Pill button label — 14 / 600 (primary) — use `.copyWith(w500)` for
  /// secondary.
  TextStyle get button =>
      _sans(14, weight: FontWeight.w600, height: 1.2, color: _p.h);

  /// Pill/chip label at 12.5 / 600 (segment pill, role pill).
  TextStyle get pill =>
      _sans(12.5, weight: FontWeight.w600, height: 1.2, color: _p.h);

  // ── State blocks (FDurumlar) ─────────────────────────────────────────────

  /// Service-down / no-sales title — 28 / 700 / -0.6 / 1.15.
  TextStyle get stateTitle => _sans(
        28,
        weight: FontWeight.w700,
        height: 1.15,
        letterSpacing: -0.6,
        color: _p.h,
      );

  /// Sign-in card title — 26 / 700 / -0.5 / 1.15.
  TextStyle get signInTitle => _sans(
        26,
        weight: FontWeight.w700,
        height: 1.15,
        letterSpacing: -0.5,
        color: _p.h,
      );

  /// No-business title — 30 / 700 / -0.6 / 1.15.
  TextStyle get formTitle => _sans(
        30,
        weight: FontWeight.w700,
        height: 1.15,
        letterSpacing: -0.6,
        color: _p.h,
      );

  // ── Sidebar (line-height 1.2, always on Midnight ink) ────────────────────

  /// "Finter Tail" — 20 / 700 / -0.5.
  TextStyle get brand => _sans(
        20,
        weight: FontWeight.w700,
        height: 1.2,
        letterSpacing: -0.5,
        color: FinterSidebarPalette.on,
      );

  /// Sidebar nav label — 14 / 500.
  TextStyle get navLabel => _sans(
        14,
        weight: FontWeight.w500,
        height: 1.2,
        color: FinterSidebarPalette.on,
      );

  /// Sidebar card title (business, till) — 14 / 600.
  TextStyle get navStrong => _sans(
        14,
        weight: FontWeight.w600,
        height: 1.2,
        color: FinterSidebarPalette.on,
      );

  /// Sidebar sub line (branch) — 12.
  TextStyle get navSub =>
      _sans(12, height: 1.2, color: FinterSidebarPalette.muted);

  /// Sidebar kicker (byline, group label, badge) — Fira 11 / 500 / 0.72.
  TextStyle get navKicker => _mono(
        11,
        weight: FontWeight.w500,
        height: 1.2,
        letterSpacing: 0.72,
        color: FinterSidebarPalette.muted,
      );

  // ── Size scale (Inter, w400, body colour, line-height 1.55) ──────────────

  TextStyle get s10_5 => _sans(10.5);
  TextStyle get s11 => _sans(11);
  TextStyle get s12 => _sans(12);
  TextStyle get s12_5 => _sans(12.5);
  TextStyle get s13 => _sans(13);
  TextStyle get s13_5 => _sans(13.5);
  TextStyle get s14 => _sans(14);
  TextStyle get s14_5 => _sans(14.5);
  TextStyle get s15 => _sans(15);
  TextStyle get s15_5 => _sans(15.5);
  TextStyle get s16 => _sans(16);
  TextStyle get s17 => _sans(17);
  TextStyle get s18 => _sans(18);
  TextStyle get s20 => _sans(20);
  TextStyle get s22 => _sans(22);
  TextStyle get s26 => _sans(26);
  TextStyle get s28 => _sans(28);
  TextStyle get s30 => _sans(30);
  TextStyle get s36 => _sans(36);

  // ── Mono scale (Fira Code, w400, muted, line-height 1.55) ────────────────

  TextStyle get mono10_5 => _mono(10.5);
  TextStyle get mono11 => _mono(11);
  TextStyle get mono12 => _mono(12);
  TextStyle get mono12_5 => _mono(12.5);
  TextStyle get mono13 => _mono(13);
  TextStyle get mono14 => _mono(14);
  TextStyle get mono30 => _mono(30);

  /// Tabular figures for numbers in tables and KPIs.
  static TextStyle tabular(TextStyle s) => s.copyWith(fontFeatures: _tabular);
}
