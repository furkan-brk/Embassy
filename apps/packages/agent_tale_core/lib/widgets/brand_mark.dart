// Brand marks. Agent Tale — the TT Book logo: two mirrored T halves (two
// agents), each with one eye, their lower edges curved like the pages of an
// open book. Geometry comes from the brand set in
// apps/showcase/public/brand/agent-tale/l5-tt-book (see brand_mark_paths.dart).
// Embassy — the TT Bridge logo: two T's (two organisations) whose arms
// meet in one bridge deck.

import 'package:agent_tale_core/tokens/ui.dart';
import 'package:agent_tale_core/widgets/brand_mark_paths.dart';
import 'package:flutter/material.dart';
import 'package:path_drawing/path_drawing.dart';

/// The three products whose names are drawn as a wordmark.
enum BrandProduct {
  agentTale('Agent', 'Tale'),
  finterTail('Finter', 'Tail'),
  embassy('Embassy');

  // Brand names are proper nouns and are never translated, so they live here
  // rather than in the ARB files.
  final String first;

  /// The boxed second word; null for Embassy, whose logo is the name alone.
  final String? family;
  const BrandProduct(this.first, [this.family]);

  /// The official name, read by screen readers as one word group.
  String get label => family == null ? first : '$first $family';

  /// Tale products get the filled box, Tail products the outlined one.
  bool get filled => this == BrandProduct.agentTale;

  /// Products whose mark [BrandMark] can draw; Finter Tail's is not in the app.
  bool get hasMark => this != BrandProduct.finterTail;
}

class BrandMark extends StatelessWidget {
  final double size;
  final BrandProduct product;

  /// Force the dark-surface colours, like [BrandWordmark.onDark].
  final bool onDark;

  const BrandMark({
    super.key,
    this.size = 30,
    this.product = BrandProduct.agentTale,
    this.onDark = false,
  }) : assert(
          product != BrandProduct.finterTail,
          'Finter Tail has no mark in the app',
        );

  @override
  Widget build(BuildContext context) {
    final c = onDark ? AppColors.dark : context.colors;
    // At 24 px and below the regular eyes shrink to under a pixel.
    final small = size <= 24;
    final embassy = product == BrandProduct.embassy;
    return SizedBox.square(
      dimension: size,
      child: CustomPaint(
        painter: _BrandMarkPainter(
          ink: c.brandInk,
          sky: c.brandSky,
          inkPath: embassy
              ? (small ? _embassyInkSmall : _embassyInk)
              : (small ? _inkSmall : _ink),
          skyPath: embassy
              ? (small ? _embassySkySmall : _embassySky)
              : (small ? _skySmall : _sky),
        ),
      ),
    );
  }
}

/// The Dungeon Master's mark. The default colours are for a filled
/// [AppColors.primary] ground: the chat button, the chat avatars.
class DungeonMasterMark extends StatelessWidget {
  const DungeonMasterMark({super.key, this.size = 32}) : _plain = false;

  /// For the page or panel itself, next to a title.
  const DungeonMasterMark.plain({super.key, this.size = 24}) : _plain = true;

  final double size;
  final bool _plain;

  @override
  Widget build(BuildContext context) {
    final c = context.colors;
    // The dark theme's primary is the brand's light blue itself.
    final lightGround = c.primary.computeLuminance() > 0.18;
    final small = size <= 24;
    return SizedBox.square(
      dimension: size,
      child: CustomPaint(
        painter: _BrandMarkPainter(
          ink: _plain ? c.brandInk : c.onPrimary,
          sky: _plain
              ? c.brandSky
              : lightGround
                  ? AppAccents.brandSkyDeep
                  : AppColors.dark.brandSky,
          inkPath: small ? _masterInkSmall : _masterInk,
          skyPath: small ? _masterSkySmall : _masterSky,
        ),
      ),
    );
  }
}

// Parsed once; the paths are on a 64-unit viewBox.
final Path _ink = _parse(kBrandMarkInk);
final Path _sky = _parse(kBrandMarkSky);
final Path _inkSmall = _parse(kBrandMarkInkSmall);
final Path _skySmall = _parse(kBrandMarkSkySmall);
final Path _embassyInk = _parse(kEmbassyMarkInk);
final Path _embassySky = _parse(kEmbassyMarkSky);
final Path _embassyInkSmall = _parse(kEmbassyMarkInkSmall);
final Path _embassySkySmall = _parse(kEmbassyMarkSkySmall);
final Path _masterInk = _parse(kDungeonMasterMarkInk);
final Path _masterSky = _parse(kDungeonMasterMarkSky);
final Path _masterInkSmall = _parse(kDungeonMasterMarkInkSmall);
final Path _masterSkySmall = _parse(kDungeonMasterMarkSkySmall);

Path _parse(String d) => parseSvgPathData(d)..fillType = PathFillType.evenOdd;

class _BrandMarkPainter extends CustomPainter {
  final Color ink;
  final Color sky;
  final Path inkPath;
  final Path skyPath;
  const _BrandMarkPainter({
    required this.ink,
    required this.sky,
    required this.inkPath,
    required this.skyPath,
  });

  @override
  void paint(Canvas canvas, Size size) {
    canvas.save();
    canvas.scale(size.width / 64, size.height / 64);
    canvas.drawPath(inkPath, Paint()..color = ink);
    canvas.drawPath(skyPath, Paint()..color = sky);
    canvas.restore();
  }

  @override
  bool shouldRepaint(_BrandMarkPainter old) =>
      old.ink != ink ||
      old.sky != sky ||
      old.inkPath != inkPath ||
      old.skyPath != skyPath;
}
