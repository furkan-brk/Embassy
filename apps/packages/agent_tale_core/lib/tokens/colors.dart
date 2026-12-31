// Color tokens — the SINGLE source of truth for every color in the app.
// Hardcoded `Color(0x…)` / `Colors.*` literals are banned outside lib/ui/
// (see FRONTEND_RULES.md + tool/check_conventions.sh `hardcoded-color` gate).

import 'package:flutter/material.dart';

/// Tail & Tale palette — Midnight ink (#0B1D36), Bone paper (#F5F2EB) and
/// Steel (#8FB3D9) as the single secondary accent. Three palettes:
///
///  - [midnight] (default): Midnight shell (sidebar / assistant column) around
///    Bone content — the design's main look.
///  - [light]: parchment shell (#E8E3D8) around the same Bone content.
///  - [dark]: derived dark content — deep-midnight shell, Midnight page,
///    Steel accents, the `*-on-dark` status colours.
///
/// Content tokens (bg … textM) describe the page; `shell*` tokens describe the
/// app chrome that frames it. In [midnight] the two differ in brightness, so
/// shell widgets must read `shell*` / `onShell*`, never the content tokens.
///
/// Lines (hairline/border/border2/borderStrong) are OPAQUE: the design's ink
/// alphas (12 / 24 / 36 / 55 %) composited over the page, so
/// `.withValues(alpha: …)` on them behaves predictably and stacked borders
/// don't darken.
///
/// Every text/surface pair is pinned ≥4.5:1 and every control edge ≥3:1 by
/// `test/tokens_and_theme_test.dart` (contrast group).
///
/// Read tokens via `context.colors.<token>` (see [ColorsX]).
class AppColors extends ThemeExtension<AppColors> {
  const AppColors({
    required this.bg,
    required this.surface,
    required this.card,
    required this.card2,
    required this.elevated,
    required this.plate,
    required this.border,
    required this.border2,
    required this.borderStrong,
    required this.hairline,
    required this.primary,
    required this.primaryHover,
    required this.primaryText,
    required this.onPrimary,
    required this.buttonSoft,
    required this.buttonSoftHover,
    required this.buttonDanger,
    required this.buttonDangerHover,
    required this.onButtonDanger,
    required this.focusRing,
    required this.gold,
    required this.olive,
    required this.success,
    required this.error,
    required this.warning,
    required this.info,
    required this.peerNode,
    required this.textH,
    required this.textB,
    required this.textM,
    required this.shadow,
    required this.shellBg,
    required this.shellRaised,
    required this.shellHairline,
    required this.onShell,
    required this.onShellMuted,
    required this.shellAccent,
    required this.shellDanger,
    required this.shellHover,
    required this.shellPageEdge,
    required this.brandInk,
    required this.brandSky,
    required this.brightness,
  });

  // Surfaces (low → high elevation)
  final Color bg; // page canvas
  final Color surface; // app bar, inputs, sheets
  final Color card; // raised card
  final Color card2; // sunken band, tab track, icon box, disabled fill
  final Color elevated; // popovers, menus, dialogs
  final Color plate; // sigil emblem backdrop (always dark)

  // Lines
  final Color border; // card edge on hover, table header rule
  final Color border2; // stronger decorative line (outlined button)
  final Color hairline; // default divider / card edge

  /// Outline of a control (input, toggle, checkbox) — 3:1 against every
  /// surface (WCAG 1.4.11). `border` / `border2` stay for decorative lines.
  final Color borderStrong;

  // Accents
  final Color primary; // primary CTA fill, active indicator
  final Color primaryHover; // primary CTA fill on hover

  /// Primary used as TEXT (links, selected labels, counts): 4.5:1 on every
  /// surface.
  final Color primaryText;
  final Color onPrimary;

  // Fill of every non-primary, non-destructive action (TextLinkButton: back,
  // row actions, neutral cancel). Labels on it are `textH`.
  final Color buttonSoft;
  final Color buttonSoftHover;

  // Fill and label of destructive / cancel actions (DestructiveButton and
  // TextLinkButton with `destructive: true`): red fill, white text.
  final Color buttonDanger;
  final Color buttonDangerHover;
  final Color onButtonDanger;

  /// Keyboard focus ring on CONTENT surfaces — 3:1 against every content
  /// surface. On shell surfaces use [shellAccent].
  final Color focusRing;

  /// Secondary accent (links, active filter edge, accent icons). Historic
  /// name: ink in the light-content palettes, Steel in [dark].
  final Color gold;

  /// Tertiary neutral accent (cool slate) — categorical / icon accent.
  final Color olive;

  // Semantic
  final Color success;
  final Color error;
  final Color warning;
  final Color info;

  /// Identity of a partner (peer) node on the Embassy node map — says whose
  /// node it is, never how it is doing. Managed nodes use [info].
  final Color peerNode;

  // Text ramp
  final Color textH; // headings, emphasised values
  final Color textB; // body copy
  final Color textM; // secondary copy, meta, placeholder

  // Depth
  final Color shadow; // shadow-float colour

  // Shell (sidebar, assistant column — the desk around the page)
  final Color shellBg;
  final Color shellRaised; // active nav item / input fill on the shell
  final Color shellHairline; // lines on the shell
  final Color onShell; // primary text / icon on the shell
  final Color onShellMuted; // secondary text / idle icon on the shell
  final Color shellAccent; // active icon, link and focus ring on the shell
  final Color shellDanger; // badge / warning dot on the shell
  final Color shellHover; // idle shell control under the pointer

  /// 1px frame of the rounded page against the shell — transparent where the
  /// page and shell already differ in value (Midnight, dark), a hairline on
  /// the parchment shell (`YMNot` `pageBd`).
  final Color shellPageEdge;

  // Brand mark (TT): the two halves of the Agent Tale logo. Navy + sky on
  // light surfaces, bone + light sky on dark ones.
  final Color brandInk;
  final Color brandSky;

  final Brightness brightness;

  bool get isDark => brightness == Brightness.dark;

  /// Fully transparent — use instead of `Colors.transparent` in views so the
  /// hardcoded-color gate stays clean and "no color" remains a token too.
  static const transparent = Color(0x00000000);

  /// Scrim behind modals/overlays (design: rgba(0,0,0,.45–.5)).
  static const scrim = Color(0x73000000);

  // ── Midnight (default): Midnight shell + Bone content ──────────────────────
  static const midnight = AppColors(
    bg: Color(0xFFF5F2EB), // bone
    surface: Color(0xFFFAF8F5), // bone-raised
    card: Color(0xFFFAF8F5),
    card2: Color(0xFFE8E3D8), // bone-deep
    elevated: Color(0xFFFAF8F5),
    plate: Color(0xFF0B1D36),
    border: Color(0xFFBDBFC0), // ink 24 % over bone
    border2: Color(0xFFA1A5AA), // ink 36 %
    borderStrong: Color(0xFF747D87), // ink 55 % (3.27:1 on bone-deep)
    hairline: Color(0xFFD9D8D5), // ink 12 %
    primary: Color(0xFF0B1D36),
    primaryHover: Color(0xFF1A3358),
    primaryText: Color(0xFF0B1D36),
    onPrimary: Color(0xFFF5F2EB),
    buttonSoft: Color(0xFFCFDDEB),
    buttonSoftHover: Color(0xFFBCCEE1),
    buttonDanger: Color(0xFF8C2D2D),
    buttonDangerHover: Color(0xFF752424),
    onButtonDanger: Color(0xFFFFFFFF),
    focusRing: Color(0xFF0B1D36),
    gold: Color(0xFF0B1D36),
    olive: Color(0xFF4A5868),
    success: Color(0xFF1E5631),
    error: Color(0xFF8C2D2D),
    warning: Color(0xFF8A5A19),
    info: Color(0xFF2C5B87),
    peerNode: Color(0xFF6B4A8A),
    textH: Color(0xFF0B1D36),
    textB: Color(0xFF383E42),
    textM: Color(0xFF5C6368), // cathedral-muted darkened for bone-deep
    shadow: Color(0x0F0B1D36), // shadow-float: midnight @ 6 %
    shellBg: Color(0xFF0B1D36),
    shellRaised: Color(0xFF12284A),
    shellHairline: Color(0xFF253B57), // steel 20 % over midnight
    onShell: Color(0xFFF5F2EB),
    onShellMuted: Color(0xFFA9BCD0),
    shellAccent: Color(0xFF8FB3D9),
    shellDanger: Color(0xFFEC8A7C),
    shellHover: Color(0xFF12284A),
    shellPageEdge: AppColors.transparent,
    brandInk: Color(0xFF0D2340),
    brandSky: Color(0xFF5282AC),
    brightness: Brightness.light,
  );

  // ── Light: parchment shell + Bone content ──────────────────────────────────
  static const light = AppColors(
    bg: Color(0xFFF5F2EB),
    surface: Color(0xFFFAF8F5),
    card: Color(0xFFFAF8F5),
    card2: Color(0xFFE8E3D8),
    elevated: Color(0xFFFAF8F5),
    plate: Color(0xFF0B1D36),
    border: Color(0xFFBDBFC0),
    border2: Color(0xFFA1A5AA),
    borderStrong: Color(0xFF747D87),
    hairline: Color(0xFFD9D8D5),
    primary: Color(0xFF0B1D36),
    primaryHover: Color(0xFF1A3358),
    primaryText: Color(0xFF0B1D36),
    onPrimary: Color(0xFFF5F2EB),
    buttonSoft: Color(0xFFCFDDEB),
    buttonSoftHover: Color(0xFFBCCEE1),
    buttonDanger: Color(0xFF8C2D2D),
    buttonDangerHover: Color(0xFF752424),
    onButtonDanger: Color(0xFFFFFFFF),
    focusRing: Color(0xFF0B1D36),
    gold: Color(0xFF0B1D36),
    olive: Color(0xFF4A5868),
    success: Color(0xFF1E5631),
    error: Color(0xFF8C2D2D),
    warning: Color(0xFF8A5A19),
    info: Color(0xFF2C5B87),
    peerNode: Color(0xFF6B4A8A),
    textH: Color(0xFF0B1D36),
    textB: Color(0xFF383E42),
    textM: Color(0xFF5C6368),
    shadow: Color(0x0F0B1D36),
    shellBg: Color(0xFFE8E3D8), // parchment desk
    shellRaised: Color(0xFFFAF8F5),
    shellHairline: Color(0xFFCDCBC5), // ink 12 % over parchment
    onShell: Color(0xFF0B1D36),
    onShellMuted: Color(0xFF383E42),
    shellAccent: Color(0xFF0B1D36),
    shellDanger: Color(0xFF8C2D2D),
    shellHover: Color(0xFFDDD6C8),
    shellPageEdge: Color(0xFFCDCBC5),
    brandInk: Color(0xFF0D2340),
    brandSky: Color(0xFF5282AC),
    brightness: Brightness.light,
  );

  // ── Dark: derived dark content ─────────────────────────────────────────────
  static const dark = AppColors(
    bg: Color(0xFF0B1D36), // midnight page
    surface: Color(0xFF12284A),
    card: Color(0xFF12284A),
    card2: Color(0xFF1A3358),
    elevated: Color(0xFF1F3B62),
    plate: Color(0xFF06111F),
    border: Color(0xFF354D6A), // steel 32 % over midnight
    border2: Color(0xFF46607F), // steel 45 %
    borderStrong: Color(0xFF6E8EB0), // steel 75 % (3.31:1 on elevated)
    hairline: Color(0xFF253B57), // steel 20 %
    primary: Color(0xFF8FB3D9), // steel
    primaryHover: Color(0xFFA3C1E1),
    primaryText: Color(0xFF8FB3D9),
    onPrimary: Color(0xFF0B1D36),
    buttonSoft: Color(0xFF345889),
    buttonSoftHover: Color(0xFF3A6094),
    buttonDanger: Color(0xFFB03A3A),
    buttonDangerHover: Color(0xFFC24242),
    onButtonDanger: Color(0xFFFFFFFF),
    focusRing: Color(0xFF8FB3D9),
    gold: Color(0xFF8FB3D9),
    olive: Color(0xFFB3C2D1),
    success: Color(0xFF8CC7A1),
    error: Color(0xFFEC8A7C),
    warning: Color(0xFFE2B457),
    info: Color(0xFFA3C1E1),
    peerNode: Color(0xFFC9B2E0),
    textH: Color(0xFFF5F2EB),
    textB: Color(0xFFCCD7E3),
    textM: Color(0xFFA9BCD0),
    shadow: Color(0x52000000),
    shellBg: Color(0xFF06111F),
    shellRaised: Color(0xFF12284A),
    shellHairline: Color(0xFF213144), // steel 20 % over the deep shell
    onShell: Color(0xFFF5F2EB),
    onShellMuted: Color(0xFFA9BCD0),
    shellAccent: Color(0xFF8FB3D9),
    shellDanger: Color(0xFFEC8A7C),
    shellHover: Color(0xFF12284A),
    shellPageEdge: AppColors.transparent,
    brandInk: Color(0xFFF5F2EB),
    brandSky: Color(0xFF8FB3D9),
    brightness: Brightness.dark,
  );

  /// This palette with its CONTENT tokens re-pointed at the shell tokens, for
  /// a subtree that sits on the shell (sidebar, assistant column, narrow top
  /// bar). Shared widgets inside it — chat bubbles, inputs, chips, the credit
  /// chip, tooltips — then read shell colours without knowing about the shell.
  /// No new values: every colour comes from this palette.
  AppColors get shellScoped {
    final darkShell = shellBg.computeLuminance() < 0.5;
    // Fill drawn ON the accent (send button, badge): the shell itself when the
    // accent is light (Steel), the content's on-primary when it is ink.
    final onAccent = shellAccent.computeLuminance() > 0.5 ? shellBg : onPrimary;
    return copyWith(
      bg: shellBg,
      surface: shellRaised,
      card: shellRaised,
      card2: shellHover,
      elevated: shellRaised,
      border: shellHairline,
      border2: onShellMuted,
      borderStrong: onShellMuted,
      hairline: shellHairline,
      primary: shellAccent,
      primaryHover: shellAccent,
      primaryText: shellAccent,
      onPrimary: onAccent,
      buttonSoft: darkShell ? dark.buttonSoft : buttonSoft,
      buttonSoftHover: darkShell ? dark.buttonSoftHover : buttonSoftHover,
      buttonDanger: darkShell ? dark.buttonDanger : buttonDanger,
      buttonDangerHover: darkShell ? dark.buttonDangerHover : buttonDangerHover,
      onButtonDanger: darkShell ? dark.onButtonDanger : onButtonDanger,
      focusRing: shellAccent,
      gold: shellAccent,
      error: shellDanger,
      textH: onShell,
      textB: onShell,
      textM: onShellMuted,
      // The marks' navy would vanish on a dark shell.
      brandInk: darkShell ? dark.brandInk : brandInk,
      brandSky: darkShell ? dark.brandSky : brandSky,
      brightness: darkShell ? Brightness.dark : Brightness.light,
    );
  }

  @override
  AppColors copyWith({
    Color? bg,
    Color? surface,
    Color? card,
    Color? card2,
    Color? elevated,
    Color? plate,
    Color? border,
    Color? border2,
    Color? borderStrong,
    Color? hairline,
    Color? primary,
    Color? primaryHover,
    Color? primaryText,
    Color? onPrimary,
    Color? buttonSoft,
    Color? buttonSoftHover,
    Color? buttonDanger,
    Color? buttonDangerHover,
    Color? onButtonDanger,
    Color? focusRing,
    Color? gold,
    Color? olive,
    Color? success,
    Color? error,
    Color? warning,
    Color? info,
    Color? peerNode,
    Color? textH,
    Color? textB,
    Color? textM,
    Color? shadow,
    Color? shellBg,
    Color? shellRaised,
    Color? shellHairline,
    Color? onShell,
    Color? onShellMuted,
    Color? shellAccent,
    Color? shellDanger,
    Color? shellHover,
    Color? shellPageEdge,
    Color? brandInk,
    Color? brandSky,
    Brightness? brightness,
  }) {
    return AppColors(
      bg: bg ?? this.bg,
      surface: surface ?? this.surface,
      card: card ?? this.card,
      card2: card2 ?? this.card2,
      elevated: elevated ?? this.elevated,
      plate: plate ?? this.plate,
      border: border ?? this.border,
      border2: border2 ?? this.border2,
      borderStrong: borderStrong ?? this.borderStrong,
      hairline: hairline ?? this.hairline,
      primary: primary ?? this.primary,
      primaryHover: primaryHover ?? this.primaryHover,
      primaryText: primaryText ?? this.primaryText,
      onPrimary: onPrimary ?? this.onPrimary,
      buttonSoft: buttonSoft ?? this.buttonSoft,
      buttonSoftHover: buttonSoftHover ?? this.buttonSoftHover,
      buttonDanger: buttonDanger ?? this.buttonDanger,
      buttonDangerHover: buttonDangerHover ?? this.buttonDangerHover,
      onButtonDanger: onButtonDanger ?? this.onButtonDanger,
      focusRing: focusRing ?? this.focusRing,
      gold: gold ?? this.gold,
      olive: olive ?? this.olive,
      success: success ?? this.success,
      error: error ?? this.error,
      warning: warning ?? this.warning,
      info: info ?? this.info,
      peerNode: peerNode ?? this.peerNode,
      textH: textH ?? this.textH,
      textB: textB ?? this.textB,
      textM: textM ?? this.textM,
      shadow: shadow ?? this.shadow,
      shellBg: shellBg ?? this.shellBg,
      shellRaised: shellRaised ?? this.shellRaised,
      shellHairline: shellHairline ?? this.shellHairline,
      onShell: onShell ?? this.onShell,
      onShellMuted: onShellMuted ?? this.onShellMuted,
      shellAccent: shellAccent ?? this.shellAccent,
      shellDanger: shellDanger ?? this.shellDanger,
      shellHover: shellHover ?? this.shellHover,
      shellPageEdge: shellPageEdge ?? this.shellPageEdge,
      brandInk: brandInk ?? this.brandInk,
      brandSky: brandSky ?? this.brandSky,
      brightness: brightness ?? this.brightness,
    );
  }

  @override
  AppColors lerp(ThemeExtension<AppColors>? other, double t) {
    if (other is! AppColors) return this;
    Color l(Color a, Color b) => Color.lerp(a, b, t)!;
    return AppColors(
      bg: l(bg, other.bg),
      surface: l(surface, other.surface),
      card: l(card, other.card),
      card2: l(card2, other.card2),
      elevated: l(elevated, other.elevated),
      plate: l(plate, other.plate),
      border: l(border, other.border),
      border2: l(border2, other.border2),
      borderStrong: l(borderStrong, other.borderStrong),
      hairline: l(hairline, other.hairline),
      primary: l(primary, other.primary),
      primaryHover: l(primaryHover, other.primaryHover),
      primaryText: l(primaryText, other.primaryText),
      onPrimary: l(onPrimary, other.onPrimary),
      buttonSoft: l(buttonSoft, other.buttonSoft),
      buttonSoftHover: l(buttonSoftHover, other.buttonSoftHover),
      buttonDanger: l(buttonDanger, other.buttonDanger),
      buttonDangerHover: l(buttonDangerHover, other.buttonDangerHover),
      onButtonDanger: l(onButtonDanger, other.onButtonDanger),
      focusRing: l(focusRing, other.focusRing),
      gold: l(gold, other.gold),
      olive: l(olive, other.olive),
      success: l(success, other.success),
      error: l(error, other.error),
      warning: l(warning, other.warning),
      info: l(info, other.info),
      peerNode: l(peerNode, other.peerNode),
      textH: l(textH, other.textH),
      textB: l(textB, other.textB),
      textM: l(textM, other.textM),
      shadow: l(shadow, other.shadow),
      shellBg: l(shellBg, other.shellBg),
      shellRaised: l(shellRaised, other.shellRaised),
      shellHairline: l(shellHairline, other.shellHairline),
      onShell: l(onShell, other.onShell),
      onShellMuted: l(onShellMuted, other.onShellMuted),
      shellAccent: l(shellAccent, other.shellAccent),
      shellDanger: l(shellDanger, other.shellDanger),
      shellHover: l(shellHover, other.shellHover),
      shellPageEdge: l(shellPageEdge, other.shellPageEdge),
      brandInk: l(brandInk, other.brandInk),
      brandSky: l(brandSky, other.brandSky),
      brightness: t < 0.5 ? brightness : other.brightness,
    );
  }
}

/// `context.colors.<token>` — ergonomic, brightness-aware token access.
/// Falls back to the default [AppColors.midnight] palette outside a theme.
extension ColorsX on BuildContext {
  AppColors get colors =>
      Theme.of(this).extension<AppColors>() ?? AppColors.midnight;
}

/// Domain accent colors (identity colors that are the SAME in both themes):
/// rarity tiers and character archetypes. Single canonical map — rarity chips,
/// agent cards, create-agent previews and mock data must all read from here.
class AppAccents {
  // Create Agent preview and prompt completeness palette.
  static const generalist = Color(0xFFB5A579);
  static const promptEmpty = Color(0xFF8B8070);
  static const promptTooShort = Color(0xFFCF4332);
  static const promptBasic = Color(0xFFE0B24A);
  static const promptGood = Color(0xFF97A653);
  static const promptDetailed = Color(0xFF6FA257);
  static const promptStructure = Color(0xFF5A78A0);

  // Rarity tiers (Common → Legendary) — the design's rarity chip palette
  // (previously inline in rarity_chip.dart `designRarityColor`).
  static const rarityCommon = Color(0xFF8B8070);
  static const rarityUncommon = Color(0xFF7C8A66);
  static const rarityRare = Color(0xFF5A78A0);
  static const rarityEpic = Color(0xFF8B5AA0);
  static const rarityLegendary = Color(0xFFC79A2E);

  // Ledger (credits history) mock accents — semantic identity colors used in
  // const mock rows (green earn / violet spend / gold on-chain).
  static const ledgerGreen = Color(0xFF6FA257);
  static const ledgerViolet = Color(0xFFB09AC0);
  static const ledgerGold = Color(0xFFE0B24A);

  // Tome card (Discover agent card) — parchment page, ink and gilt frame.
  // Identity colors: the card reads as a printed page in both themes.
  static const tomeParchment = Color(0xFFF1EADB);
  static const tomeParchmentEdge = Color(0xFFD9CDB4);
  static const tomeInk = Color(0xFF2B241C);
  static const tomeInkSoft = Color(0xFF6B5E4B);
  static const tomeGold = Color(0xFFC9A24E);
  static const tomeGoldDeep = Color(0xFF9C7A2E);
  static const tomeGoldLight = Color(0xFFEBD49A);
  static const tomeGem = Color(0xFF5E8A5A);
  // Card back: dark tooled leather shared by every card.
  static const tomeBack = Color(0xFF221C17);
  static const tomeBackEdge = Color(0xFF14100D);

  static Color rarity(String key) => switch (key.toLowerCase()) {
        'uncommon' => rarityUncommon,
        'rare' => rarityRare,
        'epic' => rarityEpic,
        'legendary' => rarityLegendary,
        _ => rarityCommon,
      };

  // Character archetypes (design's ARCH accent set)
  static const wizard = Color(0xFF8A7FC0);
  static const strategist = Color(0xFF5A78A0);
  static const oracle = Color(0xFFD4B870);
  static const guardian = Color(0xFF8AB0C0);
  static const artisan = Color(0xFFC08AA0);
  static const bard = Color(0xFF97A653);
  static const scholar = Color(0xFFB0A088);
  static const merchant = Color(0xFFC09A60);

  static Color archetype(String key) => switch (key.toLowerCase()) {
        'wizard' => wizard,
        'strategist' => strategist,
        'oracle' => oracle,
        'guardian' => guardian,
        'artisan' => artisan,
        'bard' => bard,
        'scholar' => scholar,
        'merchant' => merchant,
        _ => scholar,
      };

  // ── Legend canvas / observability node accents ─────────────────────────────
  // Node-kind accent colors for the Legend canvas mock data and import mapping.
  // These live in const mock data (no BuildContext), so they are theme-agnostic
  // identity colors rather than `context.colors` tokens. Values are exact
  // carry-overs from the previous inline literals — do not tune here.
  static const nodeTrigger = Color(0xFF97A653); // olive — trigger/start
  static const nodeAgent = Color(0xFFE0B24A); // gold — agent/prompt
  static const nodeHttp = Color(0xFF5A7596); // steel blue — http
  static const nodeCondition =
      Color(0xFFB09AC0); // muted violet — condition/guild
  static const nodeCheck = Color(0xFF6FA257); // green — check/success/tool
  static const nodeMission = Color(0xFFD4B870); // amber — mission
  static const nodeNeutral = Color(0xFF8A94A6); // slate — end/code
  static const nodePending = Color(0xFF5C4B30); // dim brown — pending step
  static const nodeHttpImport = Color(0xFF5A78A0); // import-map http accent

  // ── Fixed demo/preview swatches ────────────────────────────────────────────
  // The Settings → Appearance theme picker shows fixed dark/light previews that
  // must NOT follow the active theme, so they stay literal (not context.colors).
  static const swatchDarkBg = Color(0xFF161412);
  static const swatchDarkCard = Color(0xFF1E1C1A);
  static const swatchLightBg = Color(0xFFF3F1EE);
  static const swatchLightCard = Color(0xFFFFFFFF);
  static const swatchBorder = Color(0xFF322D28);

  // Accent used by the Toolset Detail demo (prototype's Stripe example).
  static const toolsetStripeDemo = Color(0xFF5A78A0);

  /// Reflex builder canvas dot-grid texture (drawn at ~70% alpha). Const mock
  /// backdrop color, theme-agnostic — exact carry-over from the inline literal.
  static const canvasDotGrid = Color(0xFF4A3D28);

  // Image Engines: the design's fixed Legendary badge/frame golds (distinct
  // from the theme `gold` token) and the badge's black scrim backdrop.
  static const legendaryGold = Color(0xFFC79A2E);
  static const legendaryCream = Color(0xFFFFF3D6);
  static const legendaryBadgeScrim = Color(0x6B000000); // black @ 42% alpha

  /// Opaque black — used as a blend base for over-black swatch mixes (Card
  /// Editor accent swatches). Replaces raw `Colors.black` in views.
  static const pureBlack = Color(0xFF000000);

  /// Opaque white — Create Agent's LangChain-mode toggle knob (design uses a
  /// literal white, not the near-white onPrimary token). Replaces `Colors.white`.
  static const pureWhite = Color(0xFFFFFFFF);

  /// Create Agent credit-warning "Top up" button label — fixed near-black ink
  /// on the warning fill (design literal).
  static const onWarningDark = Color(0xFF1A1408);

  /// Create Agent system-prompt textarea ink — fixed light parchment on the
  /// always-dark `plate` background, theme-agnostic (design literal #CDBB92).
  static const promptOnPlate = Color(0xFFCDBB92);

  /// Guild list mock-avatar gradient pairs (design literals, theme-agnostic).
  static const guildAvatar1a = Color(0xFFE0B24A);
  static const guildAvatar1b = Color(0xFFCF4332);
  static const guildAvatar2a = Color(0xFF2A4A5A);
  static const guildAvatar2b = Color(0xFF8AB0C0);
  static const guildAvatar3a = Color(0xFF6B3A8C);
  static const guildAvatar3b = Color(0xFFB09AC0);
  static const guildAvatar4a = Color(0xFF4A6A28);
  static const guildAvatar4b = Color(0xFF8AB068);

  /// Wallet screen warning-panel ink — fixed near-black on warning fill.
  static const walletWarningInk = Color(0xFF1A1408);

  // ── OAuth / wallet provider brand marks (auth screen) ──────────────────────
  // Fixed brand-guideline colors, theme-agnostic — used to tint the fallback
  // Material provider glyphs on the auth screen (googleBlue / metaMaskOrange).
  // Brand marks render in their official colors, so these are intentionally
  // not tied to the light/dark theme tokens. The remaining tokens are kept for
  // when real brand SVG/PNG artwork is added under assets/.
  static const googleBlue = Color(0xFF4285F4);
  static const googleRed = Color(0xFFEA4335);
  static const googleYellow = Color(0xFFFBBC05);
  static const googleGreen = Color(0xFF34A853);

  static const metaMaskOrange = Color(0xFFE2761B);
  static const metaMaskOrangeDark = Color(0xFF763D16);
  static const metaMaskCream = Color(0xFFF6851B);
  static const metaMaskWhite = Color(0xFFE4E4E4);

  // ── Brand mark tokens ──────────────────────────────────────────────────────
  static const brandInk = Color(0xFF0F172A);
  static const brandSky = Color(0xFF38BDF8);

  /// Second tone of a brand mark on the dark theme's light blue primary.
  static const brandSkyDeep = Color(0xFF365C84);
}
