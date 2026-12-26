// Engraved ornaments of the paper cards: fleurons, rope and bead borders,
// the four rarity frames, the medallion rims, wax seals and the bookplate
// laurel. A port of the approved card design source; coordinates are in the
// card's 300 × 420 viewBox.

import 'dart:math' as math;

import 'package:agent_tale_core/tokens/paper.dart';
import 'package:agent_tale_core/widgets/paper_card/ink.dart';
import 'package:flutter/painting.dart';

const _ink = PaperTokens.ink;

/// Fleur-de-lis bud, pointing up before rotation.
Op fleur(double x, double y, double a, double s, Tint col) => g(
      [
        path('M0 2C-2 -4 -1 -9 0 -12C1 -9 2 -4 0 2Z', fill: col),
        path('M0 1C-4 -1 -8 -1 -10 -5C-6 -6 -2 -4 0 1Z', fill: col),
        path('M0 1C4 -1 8 -1 10 -5C6 -6 2 -4 0 1Z', fill: col),
        circle(0, 4, 1.4, fill: col),
      ],
      t: tr(x, y) * rot(a) * sc(s),
    );

Op leaf(double x, double y, double a, double s, Tint col) => g(
      [
        path('M0 0C3 -3 8 -3 11 0C8 3 3 3 0 0Z', fill: col),
      ],
      t: tr(x, y) * rot(a) * sc(s),
    );

/// Six-pointed star.
Op star6(double x, double y, double r, Tint col) {
  final b = StringBuffer();
  for (var i = 0; i < 12; i++) {
    final a = i / 12 * math.pi * 2 - math.pi / 2, rr = i.isOdd ? r * .45 : r;
    b.write(
      '${i == 0 ? 'M' : 'L'}${x + rr * math.cos(a)} ${y + rr * math.sin(a)}',
    );
  }
  b.write('Z');
  return path(b.toString(), fill: col);
}

/// Twisted rope along [d].
List<Op> rope(String d, Tint col, [double w = 4.4]) => [
      path(
        d,
        stroke: const Solid(PaperTokens.black),
        strokeOpacity: .5,
        sw: w + 1.6,
      ),
      for (final (x, y, a) in along(d, w * .72))
        g([ellipse(x, y, w * .62, w * .27, fill: col)], t: rot(a + 58, x, y)),
    ];

List<Op> beads(String d, Tint col, [double step = 5, double r = 1.1]) => [
      for (final (x, y, _) in along(d, step)) circle(x, y, r, fill: col),
    ];

/// Scalloped inner border with little drops between the arcs.
List<Op> scallop(String d, Tint col, [double r = 4.2, double side = 1]) => [
      for (final (x, y, a) in along(d, r * 2))
        g(
          [
            path(
              'M${-r} 0A$r $r 0 0 ${side > 0 ? 0 : 1} $r 0',
              stroke: col,
              sw: 1.1,
            ),
            path(
              'M$r ${side * 1}v${side * 3.2}'
              'M${r - 1.4} ${side * 2.4}h2.8',
              stroke: col,
              sw: .9,
            ),
          ],
          t: tr(x, y) * rot(a),
        ),
    ];

Op gem(double x, double y, double r, Color c) => g([
      circle(
        x,
        y,
        r + 1.6,
        fill: const Solid(PaperTokens.black),
        fillOpacity: .5,
      ),
      circle(
        x,
        y,
        r,
        fill: Radial(.35, .3, .8, [
          PaperTokens.white.withValues(alpha: .95),
          mix(c, PaperTokens.white, .35),
          c,
          mix(c, PaperTokens.black, .6),
        ], const [
          0,
          .25,
          .7,
          1,
        ]),
      ),
    ]);

Op filigree(double cx, double cy, double s, Tint col) {
  List<Op> half() => [
        path(
          'M0 0C10 -2 18 -10 18 -18C18 -26 10 -28 6 -24C3 -21 6 -16 9 -18'
          'M0 0C12 2 22 10 34 8C44 6 46 -4 40 -7C36 -9 33 -5 36 -3'
          'M18 -18C24 -24 34 -24 38 -18',
          stroke: col,
          sw: 1.2,
          cap: StrokeCap.round,
        ),
        leaf(24, 5, 20, .9, col),
        leaf(14, -8, -60, .8, col),
        circle(9, -18, 1.3, fill: col),
        circle(36, -3, 1.3, fill: col),
      ];
  return g(
    [
      ...half(),
      g(half(), t: sc(-1, 1)),
      path('M0 -4L3 0L0 4L-3 0Z', fill: col),
    ],
    t: tr(cx, cy) * sc(s),
  );
}

/// Two-tone strand: the line in [col] with a paper core.
List<Op> _rib(
  String d,
  Tint col,
  Color bg,
  double w, {
  StrokeCap cap = StrokeCap.butt,
}) =>
    [
      path(d, stroke: col, sw: w, cap: cap),
      path(d, stroke: Solid(bg), sw: w * .36, cap: cap),
    ];

Op knotRing(
  double cx,
  double cy,
  double r,
  Tint col,
  Color bg, [
  double w = 3.2,
]) {
  List<Op> arc(double a, double b) => _rib(
        'M${cx + r * math.cos(a)} ${cy + r * math.sin(a)}'
        'A$r $r 0 0 1 ${cx + r * math.cos(b)} ${cy + r * math.sin(b)}',
        col,
        bg,
        w,
      );
  final sq = Path()
    ..addRect(Rect.fromLTWH(cx - r * .72, cy - r * .72, r * 1.44, r * 1.44));
  return g([
    ...arc(0, math.pi * 1.999),
    g(
      [
        Shape(sq, stroke: col, strokeWidth: w),
        Shape(sq, stroke: Solid(bg), strokeWidth: w * .36),
      ],
      t: rot(45, cx, cy),
    ),
    ...arc(-math.pi / 4, math.pi / 4),
    ...arc(math.pi * 3 / 4, math.pi * 5 / 4),
    circle(cx, cy, r * .22, fill: col),
  ]);
}

Op knotLine(
  double x1,
  double y1,
  double x2,
  double y2,
  Tint col,
  Color bg, {
  double amp = 5,
  double per = 14,
  double w = 3.2,
}) {
  final len = math.sqrt(math.pow(x2 - x1, 2) + math.pow(y2 - y1, 2));
  final an = math.atan2(y2 - y1, x2 - x1) * 180 / math.pi;
  final n = math.max(2, (len / per).round());
  final p = len / n;
  String strand(double sg, double from, double to) {
    final b = StringBuffer();
    for (var i = 0; i <= 24; i++) {
      final t = from + (to - from) * i / 24;
      b.write(
        '${i == 0 ? 'M' : 'L'}$t ${sg * amp * math.sin(math.pi * t / p)}',
      );
    }
    return b.toString();
  }

  final ops = <Op>[
    ..._rib(strand(1, 0, len), col, bg, w, cap: StrokeCap.round),
    ..._rib(strand(-1, 0, len), col, bg, w, cap: StrokeCap.round),
    for (var k = 1; k < n; k += 2)
      ..._rib(
        strand(1, k * p + .01, (k + 1) * p - .01),
        col,
        bg,
        w,
        cap: StrokeCap.round,
      ),
  ];
  return g(ops, t: tr(x1, y1) * rot(an));
}

List<Op> knotFrame(
  double x,
  double y,
  double w,
  double h,
  Tint col,
  Color bg,
) =>
    [
      knotLine(x + 10, y, x + w - 10, y, col, bg),
      knotLine(x + 10, y + h, x + w - 10, y + h, col, bg),
      knotLine(x, y + 10, x, y + h - 10, col, bg),
      knotLine(x + w, y + 10, x + w, y + h - 10, col, bg),
      for (final (a, b) in [(x, y), (x + w, y), (x, y + h), (x + w, y + h)])
        knotRing(a, b, 9, col, bg),
    ];

const _curl = 'M0 0C14 2 26 6 34 16C40 24 38 34 30 35C23 36 21 28 26 25'
    'C29 23 32 26 30 29M14 3C22 10 24 18 20 24M34 16C44 14 52 10 58 4';

Op curlCorner(Tint col, [double s = 1]) {
  List<Op> half() => [
        path(_curl, stroke: col, sw: 1.3, cap: StrokeCap.round),
        leaf(20, 24, 70, 1, col),
        leaf(58, 4, -30, .9, col),
        circle(30, 29, 1.6, fill: col),
        circle(46, 10, 1.2, fill: col),
      ];
  return g(
    [
      ...half(),
      g(half(), t: const Affine(0, 1, 1, 0, 0, 0)),
      path('M0 0L9 9', stroke: col, sw: 1.4),
      circle(11, 11, 2.4, fill: col),
    ],
    t: sc(s),
  );
}

List<Op> corners(double x, double y, double w, double h, Tint col, double s) =>
    [
      for (final (a, b, sx, sy) in [
        (x, y, 1.0, 1.0),
        (x + w, y, -1.0, 1.0),
        (x, y + h, 1.0, -1.0),
        (x + w, y + h, -1.0, -1.0),
      ])
        g([curlCorner(col, s)], t: tr(a, b) * sc(sx, sy)),
    ];

/// The four rarity frames: 0 a single rule, 1 a double rule with fleurons,
/// 2 rope with a scalloped inner border and curled corners, 3 a knotwork
/// frame with filigree crests and corner gems.
List<Op> tierFrame(
  int t,
  double x,
  double y,
  double w,
  double h,
  Tint col,
  Color bg,
  Color gemColor,
) {
  switch (t) {
    case 0:
      return [rect(x, y, w, h, stroke: col, sw: 1.3)];
    case 1:
      return [
        rect(x, y, w, h, stroke: col, sw: 1.8),
        rect(x + 6, y + 6, w - 12, h - 12, stroke: col, sw: .8),
        for (final (a, b, r) in [
          (x + 6, y + 6, 135.0),
          (x + w - 6, y + 6, -135.0),
          (x + 6, y + h - 6, 45.0),
          (x + w - 6, y + h - 6, -45.0),
        ])
          fleur(a, b, r, .95, col),
        fleur(x + w / 2, y + 6, 180, .8, col),
        fleur(x + w / 2, y + h - 6, 0, .8, col),
      ];
    case 2:
      return [
        ...rope(rrect(x, y, w, h, 4), col, 4.6),
        ...scallop(rrect(x + 9, y + 9, w - 18, h - 18, 2), col, 4),
        ...corners(x + 16, y + 16, w - 32, h - 32, col, .62),
      ];
    default:
      return [
        rect(x - 9, y - 9, w + 18, h + 18, stroke: col, sw: .8),
        ...knotFrame(x, y, w, h, col, bg),
        rect(x + 9, y + 9, w - 18, h - 18, stroke: col, sw: 1.4),
        rect(x + 13, y + 13, w - 26, h - 26, stroke: col, sw: .6),
        ...corners(x + 15, y + 15, w - 30, h - 30, col, .72),
        filigree(x + w / 2, y + 20, .62, col),
        for (final (a, b) in [(x, y), (x + w, y), (x, y + h), (x + w, y + h)])
          gem(a, b, 3.6, gemColor),
      ];
  }
}

/// Medallion rim; tiers above 2 share the rope rim.
List<Op> medal(int t, double cx, double cy, double r, Tint col, Color bg) => [
      circle(cx, cy, r, fill: Solid(bg), fillOpacity: .55),
      if (t == 0) circle(cx, cy, r, stroke: col, sw: 1.2),
      if (t == 1) ...[
        circle(cx, cy, r, stroke: col, sw: 1.6),
        circle(cx, cy, r - 5, stroke: col, sw: .7),
        ...beads(circ(cx, cy, r + 5), col, 6, 1),
      ],
      if (t >= 2) ...[
        ...rope(circ(cx, cy, r), col, 4.2),
        circle(cx, cy, r - 7, stroke: col, sw: .7),
        ...beads(circ(cx, cy, r - 10), col, 5.5, .9),
      ],
    ];

/// Wax seal shapes, one per seal style.
enum SealShape { round, scallop, octagon }

/// A wax seal with a [charge] pressed into it: shape and colour by [style],
/// rim by rarity tier [t] (plain, beads, rope, rope with gold flecks).
List<Op> wax2(
  double cx,
  double cy,
  double r,
  int style,
  int t,
  String seed,
  List<Op> Function(Color col, Color bg) charge,
) {
  final shape = SealShape.values[style % 3];
  final col = PaperTokens.wax[style % 3];
  final rr = rng(seed);
  final d = StringBuffer();
  const n = 48;
  for (var i = 0; i <= n; i++) {
    final a = i / n * math.pi * 2;
    var rad = r;
    if (shape == SealShape.scallop) rad = r * (1 + .075 * math.cos(a * 12));
    if (shape == SealShape.octagon) {
      const k = math.pi / 8;
      final m = ((a + k) % (2 * k)) - k;
      rad = r * math.cos(k) / math.cos(m);
    }
    rad *= 1 + (rr() - .5) * .06;
    d.write(
      '${i == 0 ? 'M' : 'L'}${cx + rad * math.cos(a)} ${cy + rad * math.sin(a)}',
    );
  }
  d.write('Z');
  final outline = d.toString();
  final lo = mix(col, PaperTokens.white, .3),
      hi = mix(col, PaperTokens.black, .5);
  final ri = r * .74;
  Op pressed(Color c2, double dx) => g(
        charge(c2, col),
        t: tr(cx - 50 * r * .0112 + dx, cy - 50 * r * .0112 + dx) *
            sc(r * .0112),
      );
  final rim = <Op>[
    if (t == 0) circle(cx, cy, ri, stroke: Solid(hi), sw: 1.6),
    if (t == 1) ...[
      circle(cx, cy, ri, stroke: Solid(hi), sw: 1.4),
      ...beads(circ(cx, cy, ri + 5), Solid(hi), 5, 1.3),
      ...beads(circ(cx - .5, cy - .5, ri + 5), Solid(lo), 5, .6),
    ],
    if (t >= 2) ...[
      g(rope(circ(cx, cy, ri + 4), Solid(hi), 4), opacity: .9),
      circle(cx, cy, ri - 2, stroke: Solid(hi)),
    ],
  ];
  final gold = <Op>[];
  if (t == 3) {
    gold.add(circle(cx, cy, ri - 2, stroke: const Gold(), sw: 1.4));
    for (var i = 0; i < 22; i++) {
      final a = rr() * math.pi * 2, q = ri + 2 + rr() * (r - ri);
      gold.add(
        circle(
          cx + q * math.cos(a),
          cy + q * math.sin(a),
          .5 + rr() * 1.1,
          fill: const Gold(),
        ),
      );
    }
  }
  return [
    g(
      [path(outline, fill: const Solid(PaperTokens.black), fillOpacity: .4)],
      t: tr(1.5, 2.5),
    ),
    path(outline, fill: Radial(.38, .32, .8, [lo, col, hi], const [0, .55, 1])),
    ...rim,
    ...gold,
    g([pressed(lo, -.6)], opacity: .5),
    pressed(hi, 0),
  ];
}

/// Heraldic hatching (tincture) inside a box: vertical, horizontal or
/// diagonal lines.
List<Op> hatch(int kind, double x, double y, double w, double h) {
  const ink = Solid(_ink);
  switch (kind % 3) {
    case 0:
      return [
        for (var i = x; i <= x + w; i += 2.6)
          path('M$i ${y}V${y + h}', stroke: ink, sw: .7),
      ];
    case 1:
      return [
        for (var i = -h; i <= w; i += 3.2)
          path('M${x + i} ${y}L${x + i + h} ${y + h}', stroke: ink, sw: .7),
      ];
    default:
      return [
        for (var i = y; i <= y + h; i += 2.6)
          path('M$x ${i}H${x + w}', stroke: ink, sw: .7),
      ];
  }
}

/// One branch of the bookplate laurel, [side] -1 left, 1 right.
List<Op> laurel(int side) {
  final d = side < 0
      ? 'M146 276C96 270 66 228 66 178C66 146 78 120 96 102'
      : 'M154 276C204 270 234 228 234 178C234 146 222 120 204 102';
  const ink = Solid(_ink);
  final pts = along(d, 9);
  return [
    path(d, stroke: ink, sw: 1.4),
    for (var i = 1; i < pts.length; i++) ...[
      leaf(
        pts[i].$1,
        pts[i].$2,
        pts[i].$3 + (side < 0 ? -150 : 150) + (i.isOdd ? 0 : -40) * side,
        1.25,
        ink,
      ),
      leaf(
        pts[i].$1,
        pts[i].$2,
        pts[i].$3 + (side < 0 ? 150 : -150) + (i.isOdd ? 40 : 0) * side,
        1.1,
        ink,
      ),
    ],
  ];
}
