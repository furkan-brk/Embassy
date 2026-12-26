// Procedural figureless Sigil — port of makeRng() + sigil() from the design
// spec (Agent Tale.dc.html lines 1950-1975): concentric rings + radial ticks
// + a rotated 3..6-sided polygon + inner polygon + center dot, all seeded
// deterministically from the agent id so every card gets a stable, unique
// emblem in its archetype's accent color.

import 'dart:math' as math;
import 'package:flutter/material.dart';

/// FNV-1a seeded mulberry32-style RNG matching the JS makeRng(). All
/// arithmetic is kept exact mod 2^32 (split multiplies) so results are
/// identical on the web where Dart ints are JS doubles.
class _Rng {
  int _x;
  _Rng(String seed) : _x = 2166136261 {
    for (final unit in seed.codeUnits) {
      _x = (_x ^ unit) & 0xFFFFFFFF;
      _x = _imul(_x, 16777619);
    }
  }

  static int _imul(int a, int b) {
    a &= 0xFFFFFFFF;
    b &= 0xFFFFFFFF;
    final ah = a >>> 16, al = a & 0xFFFF;
    final bh = b >>> 16, bl = b & 0xFFFF;
    return (al * bl + (((ah * bl + al * bh) & 0xFFFF) << 16)) & 0xFFFFFFFF;
  }

  double next() {
    _x = (_x + 0x6D2B79F5) & 0xFFFFFFFF;
    var t = _x;
    t = _imul(t ^ (t >>> 15), t | 1);
    t = (t ^ (t + _imul(t ^ (t >>> 7), t | 61))) & 0xFFFFFFFF;
    return ((t ^ (t >>> 14)) & 0xFFFFFFFF) / 4294967296;
  }
}

class SigilMark extends StatelessWidget {
  final String seed;
  final Color accent;
  final double size;
  const SigilMark({
    super.key,
    required this.seed,
    required this.accent,
    required this.size,
  });

  @override
  Widget build(BuildContext context) {
    // No Container/BoxShadow halo here — see _SigilPainter for why: CSS
    // `filter:drop-shadow` blurs the rendered linework's own silhouette, not
    // a big uniform circular disc.
    return SizedBox(
      width: size,
      height: size,
      child: CustomPaint(painter: _SigilPainter(seed: seed, accent: accent)),
    );
  }
}

class _SigilPainter extends CustomPainter {
  final String seed;
  final Color accent;
  const _SigilPainter({required this.seed, required this.accent});

  Paint _stroke(double width, double opacity, {double blurSigma = 0}) {
    final p = Paint()
      ..style = PaintingStyle.stroke
      ..strokeWidth = width
      ..strokeJoin = StrokeJoin.round
      ..color = accent.withValues(alpha: opacity);
    if (blurSigma > 0) {
      p.maskFilter = MaskFilter.blur(BlurStyle.normal, blurSigma);
    }
    return p;
  }

  @override
  void paint(Canvas canvas, Size size) {
    // Prototype: `filter:drop-shadow(0 0 8px accent66)` on the whole SVG —
    // this blurs the ALPHA SILHOUETTE OF THE RENDERED LINEWORK ITSELF (each
    // thin ring/tick/polygon gets its own soft halo hugging its shape), not
    // a uniform circular glow disc. A Container `boxShadow` on a
    // shape:BoxShape.circle box (the previous approach) draws a shadow
    // following the full 118px circle's silhouette regardless of how sparse
    // the linework inside it is — producing one big hazy blob that
    // overpowers the crisp emblem instead of a glow that traces it. Fix:
    // paint the exact same marks twice — once heavier/blurred underneath
    // (the "glow" pass, alpha scaled ~0.4 to match the 66-hex/0.4 shadow
    // alpha), once crisp on top (the real pass) — so the glow hugs the
    // actual strokes.
    _paintMarks(canvas, size, glow: true);
    _paintMarks(canvas, size, glow: false);
  }

  void _paintMarks(Canvas canvas, Size size, {required bool glow}) {
    final r = _Rng(seed);
    final s = size.width;
    final c = Offset(s / 2, s / 2);
    // Glow pass: same shapes, thicker strokes, blurred, dimmed to ~0.4 —
    // matching the prototype's drop-shadow blur radius (8px) and alpha
    // (0x66 ≈ 0.4).
    final sigma = glow ? 4.0 : 0.0;
    final dim = glow ? 0.4 : 1.0;
    final extraWidth = glow ? 2.5 : 0.0;

    final sides = 3 + (r.next() * 4).floor(); // 3..6
    final rot = r.next() * math.pi * 2;
    final polyR = s * 0.255;
    final poly = Path();
    for (var i = 0; i < sides; i++) {
      final a = rot + i * 2 * math.pi / sides;
      final pt = c + Offset(polyR * math.cos(a), polyR * math.sin(a));
      i == 0 ? poly.moveTo(pt.dx, pt.dy) : poly.lineTo(pt.dx, pt.dy);
    }
    poly.close();

    // Outer rings
    canvas.drawCircle(
      c,
      s * 0.43,
      _stroke(1 + extraWidth, 0.35 * dim, blurSigma: sigma),
    );
    canvas.drawCircle(
      c,
      s * 0.40,
      _stroke(1.4 + extraWidth, 0.55 * dim, blurSigma: sigma),
    );

    // Radial ticks (every 3rd is longer/heavier)
    final ticks = [8, 10, 12, 14][(r.next() * 4).floor()];
    for (var i = 0; i < ticks; i++) {
      final a = i * 2 * math.pi / ticks;
      final r1 = s * 0.40;
      final r2 = s * (0.40 - (i % 3 == 0 ? 0.05 : 0.025));
      canvas.drawLine(
        c + Offset(r1 * math.cos(a), r1 * math.sin(a)),
        c + Offset(r2 * math.cos(a), r2 * math.sin(a)),
        _stroke(
          (i % 3 == 0 ? 1.6 : 1) + extraWidth,
          0.7 * dim,
          blurSigma: sigma,
        ),
      );
    }

    // Optional faint cross
    if (r.next() > 0.5) {
      canvas.drawLine(
        Offset(c.dx, s * 0.1),
        Offset(c.dx, s * 0.9),
        _stroke(0.8 + extraWidth, 0.18 * dim, blurSigma: sigma),
      );
      canvas.drawLine(
        Offset(s * 0.1, c.dy),
        Offset(s * 0.9, c.dy),
        _stroke(0.8 + extraWidth, 0.18 * dim, blurSigma: sigma),
      );
    }

    // Main polygon (filled + stroked)
    if (!glow) {
      canvas.drawPath(poly, Paint()..color = accent.withValues(alpha: 0.08));
    }
    canvas.drawPath(
      poly,
      _stroke(1.6 + extraWidth, 0.92 * dim, blurSigma: sigma),
    );

    // Inner polygon (counter-rotated)
    final innerSides = sides == 3 ? 6 : sides;
    final inner = Path();
    for (var i = 0; i < innerSides; i++) {
      final a = -rot + i * 2 * math.pi / innerSides;
      final pt = c + Offset(s * 0.13 * math.cos(a), s * 0.13 * math.sin(a));
      i == 0 ? inner.moveTo(pt.dx, pt.dy) : inner.lineTo(pt.dx, pt.dy);
    }
    inner.close();
    canvas.drawPath(
      inner,
      _stroke(1 + extraWidth, 0.6 * dim, blurSigma: sigma),
    );

    // Center dot + ring
    canvas.drawCircle(
      c,
      s * 0.055,
      Paint()..color = accent.withValues(alpha: 0.95 * dim),
    );
    canvas.drawCircle(
      c,
      s * 0.10,
      _stroke(0.8 + extraWidth, 0.5 * dim, blurSigma: sigma),
    );
  }

  @override
  bool shouldRepaint(_SigilPainter old) =>
      old.seed != seed || old.accent != accent;
}
