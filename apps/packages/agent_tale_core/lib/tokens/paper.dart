// Paper card palette: the ink, paper and wax colours of the Discover cards
// (widgets/paper_card/). The cards are printed objects — a paper title page
// on a dark mount — so they keep the same colours in both themes; they never
// read the theme's surface tokens.

import 'package:flutter/painting.dart';
import 'package:google_fonts/google_fonts.dart';

abstract final class PaperTokens {
  /// Dark mount behind the sheet.
  static const Color mount = Color(0xFF0C0A08);

  /// The sheet underneath, showing as a thin edge.
  static const Color backSheet = Color(0xFFC9B994);
  static const Color paper = Color(0xFFECE2CB);
  static const Color ink = Color(0xFF2A1F14);

  /// Vignette and drop-shadow brown.
  static const Color umber = Color(0xFF5A3B18);
  static const Color black = Color(0xFF000000);
  static const Color white = Color(0xFFFFFFFF);

  /// Gold leaf gradient (diagonal across each shape's bounds).
  static const List<Color> gold = [
    Color(0xFFFBE9AD),
    Color(0xFFD6A64A),
    Color(0xFF8A6222),
    Color(0xFFF0CF7A),
    Color(0xFFA67A2E),
  ];

  /// The red of a Tale's first star.
  static const Color startStar = Color(0xFF8E2A1C);

  /// Medallion tint of a Tale.
  static const Color taleTint = Color(0xFF9FB0C8);

  /// Wax colours of the three seal styles (red round, teal scalloped, blue
  /// octagonal) and the matching guild ribbon colours.
  static const List<Color> wax = [
    Color(0xFF8E1D16),
    Color(0xFF1E4B47),
    Color(0xFF243A6B),
  ];
  static const List<Color> guild = [
    Color(0xFF9E2F22),
    Color(0xFF1F4F52),
    Color(0xFF203259),
  ];

  /// Medallion tint per archetype, in [CharacterType] order: wizard,
  /// strategist, oracle, guardian, artisan, bard, scholar, merchant.
  static const List<Color> archetype = [
    Color(0xFF8A7FB8),
    Color(0xFFA08FD0),
    Color(0xFFE0B24A),
    Color(0xFF8FB861),
    Color(0xFFC490A0),
    Color(0xFF7FAE6A),
    Color(0xFFD8C090),
    Color(0xFFCAB891),
  ];

  /// A card's name in its details sheet: the same face, mixed case.
  static TextStyle title(Color color) => GoogleFonts.cormorantGaramond(
        fontSize: 26,
        fontWeight: FontWeight.w700,
        height: 1.1,
        color: color,
      );

  /// The engraved capitals of a card's name.
  static TextStyle name(double size, Color color) =>
      GoogleFonts.cormorantGaramond(
        fontSize: size,
        fontWeight: FontWeight.w700,
        letterSpacing: size * 0.09,
        height: 1,
        color: color,
      );
}
