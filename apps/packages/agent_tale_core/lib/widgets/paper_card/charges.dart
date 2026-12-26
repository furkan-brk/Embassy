// Heraldic charges in a 100 × 100 box: one per agent archetype (tower,
// sun, tree, moon, quill, compass, key, swords). Each takes the ink colour
// and the ground colour it is cut out of.

import 'dart:math' as math;

import 'package:agent_tale_core/models/character_types.dart';
import 'package:agent_tale_core/widgets/paper_card/ink.dart';
import 'package:agent_tale_core/widgets/paper_card/ornaments.dart';
import 'package:flutter/painting.dart';

typedef Charge = List<Op> Function(Color col, Color bg);

/// Places a 100-box [charge] centred on (x, y) at scale [s].
Op placeCharge(
  Charge charge,
  Color col,
  Color bg,
  double x,
  double y,
  double s,
) =>
    g(charge(col, bg), t: tr(x - 50 * s, y - 50 * s) * sc(s));

/// The charge of each archetype.
Charge chargeFor(CharacterType type) => switch (type) {
      CharacterType.strategist => chargeTower,
      CharacterType.oracle => chargeSun,
      CharacterType.guardian => chargeTree,
      CharacterType.wizard => chargeMoon,
      CharacterType.bard => chargeQuill,
      CharacterType.artisan => chargeCompass,
      CharacterType.scholar => chargeKey,
      CharacterType.merchant => chargeSwords,
    };

List<Op> chargeTower(Color col, Color bg) {
  final c = Solid(col), b = Solid(bg);
  return [
    rect(15, 8, 70, 14, stroke: c, sw: .8),
    for (var i = 0; i < 7; i++)
      for (var j = 0; j < 2; j++)
        if ((i + j).isOdd)
          rect(15.0 + i * 10, 8.0 + j * 7, 10, 7, fill: c, fillOpacity: .85),
    path('M50 22V30', stroke: c, sw: 1.2),
    path(
      'M33 90V44L28 39V27H35V32H41V27H47V32H53V27H59V32H65V27H72V39L67 44V90Z',
      fill: c,
    ),
    for (var y = 50; y < 88; y += 6) ...[
      path('M35 ${y}H65', stroke: b, sw: .7),
      for (var k = 0; k < 3; k++)
        path('M${38 + k * 10 + ((y / 6) % 2) * 5} ${y}v6', stroke: b, sw: .6),
    ],
    path('M44 90V72Q50 63 56 72V90Z', fill: b),
    path('M47.5 46h5v9a2.5 2.5 0 0 1-5 0Z', fill: b),
    path('M38 60h3v6h-3zM59 60h3v6h-3z', fill: b),
    path('M22 92H78M26 95H74', stroke: c, sw: 1.4),
  ];
}

List<Op> chargeSun(Color col, Color bg) {
  final c = Solid(col);
  return [
    for (var i = 0; i < 12; i++)
      g(
        [
          path(
            'M46.5 30C45 24 51 20 49 12C53 15 55 20 53.5 24'
            'C52.6 26.5 54 28.5 53.5 30Z',
            fill: c,
          ),
        ],
        t: rot(i * 30.0, 50, 50),
      ),
    circle(50, 50, 15.5, stroke: c, sw: 5),
    circle(50, 50, 10, stroke: c, sw: .8),
    for (var i = 0; i < 24; i++)
      circle(
        50 + 21.5 * math.cos(i / 24 * math.pi * 2),
        50 + 21.5 * math.sin(i / 24 * math.pi * 2),
        .7,
        fill: c,
      ),
  ];
}

List<Op> chargeTree(Color col, Color bg, {String seed = 't', int stars = 6}) {
  final r = rng(seed), c = Solid(col);
  final out = <Op>[];
  void br(double x, double y, double ang, double len, double w, int d) {
    if (d == 0 || len < 2) return;
    final x2 = x + len * math.cos(ang), y2 = y + len * math.sin(ang);
    out.add(path('M$x ${y}L$x2 $y2', stroke: c, sw: w, cap: StrokeCap.round));
    final sp = .42 + r() * .12;
    br(x2, y2, ang - sp, len * .72, w * .66, d - 1);
    br(x2, y2, ang + sp * .8, len * .66, w * .62, d - 1);
    if (d > 3) br(x2, y2, ang + (r() - .5) * .2, len * .5, w * .5, d - 2);
  }

  List<Op> take() {
    final l = List<Op>.of(out);
    out.clear();
    return l;
  }

  br(50, 52, -math.pi / 2 - .52, 15, 2.6, 6);
  final half = take();
  br(50, 44, -math.pi / 2 - .34, 13, 2.2, 5);
  half.addAll(take());
  br(50, 80, math.pi / 2 + .55, 9, 2, 4);
  final roots = take();
  br(50, 80, math.pi / 2 + .2, 8, 1.8, 3);
  roots.addAll(take());
  List<Op> mirrored(List<Op> x) => [g(x), g(x, t: tr(100, 0) * sc(-1, 1))];
  return [
    path('M48 82C48.6 64 48.4 46 49.2 24H50.8C51.6 46 51.4 64 52 82Z', fill: c),
    ...mirrored(half),
    ...mirrored(roots),
    path('M50 24L50 16', stroke: c, sw: 1.6, cap: StrokeCap.round),
    for (var i = 0; i < stars; i++)
      star6(
        50 +
            40 *
                math.cos(
                  ((stars > 1 ? -62 + 124 * i / (stars - 1) : 0) - 90) *
                      math.pi /
                      180,
                ),
        52 +
            40 *
                math.sin(
                  ((stars > 1 ? -62 + 124 * i / (stars - 1) : 0) - 90) *
                      math.pi /
                      180,
                ),
        3.4,
        c,
      ),
    path('M42 92H58', stroke: c),
  ];
}

List<Op> chargeMoon(Color col, Color bg) {
  const cr = 'M62 16A36 36 0 1 0 62 84A40 40 0 0 1 62 16Z';
  final c = Solid(col), b = Solid(bg);
  return [
    path(cr, fill: c),
    g(
      [
        for (var i = 0; i < 16; i++)
          path(
            'M${30 + i * 1.6} 10V90',
            stroke: b,
            sw: .55,
            strokeOpacity: .15 + i * .04,
          ),
        path('M58 21A31 31 0 1 0 58 79', stroke: b, sw: .8),
      ],
      clip: pd(cr),
    ),
    for (final (x, y, r) in const [
      (70.0, 34.0, 4.6),
      (80.0, 50.0, 2.8),
      (68.0, 64.0, 3.4),
      (82.0, 70.0, 2.2),
      (62.0, 48.0, 1.8),
    ])
      star6(x, y, r, c),
    circle(50, 50, 47, stroke: c, sw: .7, dash: const [1, 3]),
  ];
}

List<Op> chargeQuill(Color col, Color bg) {
  final c = Solid(col);
  final barbs = <Op>[];
  for (var i = 0; i < 34; i++) {
    final t = i / 33;
    final x = 34 + t * 34, y = 86 - t * 72 + math.sin(t * 3) * 3;
    final len = (1 - (t - .55).abs() * 1.6) * 14 + 2;
    if (t < .1) continue;
    barbs
      ..add(
        path(
          'M$x ${y}q${-len * .9} ${-len * .2} ${-len * 1.1} ${-len * .9}',
          stroke: c,
          sw: .8,
        ),
      )
      ..add(
        path(
          'M$x ${y}q${len * .5} ${-len * .5} ${len * .5} ${-len * 1.2}',
          stroke: c,
          sw: .8,
        ),
      );
  }
  return [
    path('M30 92C40 70 52 46 70 12', stroke: c, sw: 1.8, cap: StrokeCap.round),
    ...barbs,
    path('M28 95L33 85L36 88Z', fill: c),
    path('M18 96H44M22 92H40', stroke: c),
    rect(58, 78, 16, 12, rx: 2, stroke: c, sw: 1.4),
    path('M60 78V74H72V78', stroke: c, sw: 1.2),
  ];
}

List<Op> chargeCompass(Color col, Color bg) {
  final c = Solid(col);
  return [
    circle(50, 50, 46, stroke: c, sw: 1.4),
    circle(50, 50, 44, stroke: c, sw: .6),
    for (var i = 0; i < 64; i++)
      path(
        'M${50 + 44 * math.cos(i / 64 * math.pi * 2)} '
        '${50 + 44 * math.sin(i / 64 * math.pi * 2)}'
        'L${50 + (i % 8 != 0 ? 42 : 39.5) * math.cos(i / 64 * math.pi * 2)} '
        '${50 + (i % 8 != 0 ? 42 : 39.5) * math.sin(i / 64 * math.pi * 2)}',
        stroke: c,
        sw: .7,
      ),
    circle(50, 50, 22, stroke: c, sw: .7, dash: const [1, 2]),
    for (var i = 0; i < 8; i++)
      g(
        [
          path(
            'M50 ${50 - (i.isOdd ? 26 : 40)}L${50 + (i.isOdd ? 5 : 7)} 50L50 50Z',
            fill: c,
          ),
          path(
            'M50 ${50 - (i.isOdd ? 26 : 40)}L${50 - (i.isOdd ? 5 : 7)} 50L50 50Z',
            stroke: c,
            sw: .9,
          ),
        ],
        t: rot(i * 45.0, 50, 50),
      ),
    circle(50, 50, 4, fill: Solid(bg), stroke: c, sw: 1.2),
    circle(50, 50, 1.4, fill: c),
  ];
}

List<Op> chargeKey(Color col, Color bg) {
  final c = Solid(col);
  return [
    circle(50, 28, 16, stroke: c, sw: 3),
    path('M50 12V44M34 28H66', stroke: c),
    circle(50, 28, 5, fill: c),
    path('M47.5 44H52.5V88H47.5Z', fill: c),
    path('M52 70H62V76H58V80H52ZM52 82H60V88H52Z', fill: c),
    for (var i = 0; i < 8; i++)
      circle(
        50 + 21 * math.cos(i / 8 * math.pi * 2),
        28 + 21 * math.sin(i / 8 * math.pi * 2),
        1.2,
        fill: c,
      ),
  ];
}

List<Op> chargeSwords(Color col, Color bg) {
  final c = Solid(col), b = Solid(bg);
  final sword = <Op>[
    path('M47.4 15L50 7L52.6 15L53.2 70H46.8Z', fill: c),
    path('M50 14V66', stroke: b, sw: .5),
    path('M38 70H62Q63 73 60 74H40Q37 73 38 70Z', fill: c),
    rect(48.4, 74, 3.2, 12, fill: c),
    for (var i = 0; i < 4; i++)
      path('M48.4 ${76.5 + i * 2.6}h3.2', stroke: b, sw: .6),
    circle(50, 89, 3, fill: c),
  ];
  return [
    g(sword, t: rot(-38, 50, 52)),
    g(sword, t: rot(38, 50, 52)),
    path(
      'M50 26C58 34 60 46 56 58L50 70L44 58C40 46 42 34 50 26Z',
      fill: b,
      stroke: c,
      sw: 1.8,
    ),
    path('M50 44V66', stroke: c),
    circle(50, 42, 2.6, fill: c),
  ];
}
