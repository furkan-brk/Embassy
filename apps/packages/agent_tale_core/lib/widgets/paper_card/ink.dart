// A tiny retained vector scene for the paper cards: shapes (SVG path data,
// fill / stroke), groups (affine transform, opacity, clip, effect) and the
// three paint sources the engravings use (flat ink, gold leaf, radial wax).
//
// The card art was designed as parametric SVG; this keeps the port close to
// that source (same path strings, same group transforms) without pulling in
// an SVG renderer. Gradients follow SVG's objectBoundingBox rule: they span
// each shape's own bounds, and a shape with no width or height gets no
// gradient paint at all (as in the browser, a gold hairline is not drawn).

import 'dart:math' as math;
import 'dart:typed_data';
import 'dart:ui' as ui;

import 'package:agent_tale_core/tokens/paper.dart';
import 'package:flutter/painting.dart';
import 'package:path_drawing/path_drawing.dart';

// ── Paint sources ───────────────────────────────────────────────────────────

sealed class Tint {
  const Tint();
}

class Solid extends Tint {
  final Color color;
  const Solid(this.color);
}

/// Gold leaf, diagonal across the shape's bounds.
class Gold extends Tint {
  const Gold();
}

/// Radial gradient in bounding-box units (as SVG `radialGradient`).
class Radial extends Tint {
  final double cx, cy, r;
  final List<Color> colors;
  final List<double> stops;
  const Radial(this.cx, this.cy, this.r, this.colors, this.stops);
}

/// Shorthand for a flat colour.
Tint solid(Color c) => Solid(c);

// ── Transforms ──────────────────────────────────────────────────────────────

/// 2D affine transform in SVG order: x' = a·x + c·y + e, y' = b·x + d·y + f.
class Affine {
  final double a, b, c, d, e, f;
  const Affine(this.a, this.b, this.c, this.d, this.e, this.f);

  static const identity = Affine(1, 0, 0, 1, 0, 0);

  factory Affine.translate(double x, double y) => Affine(1, 0, 0, 1, x, y);
  factory Affine.scale(double sx, [double? sy]) =>
      Affine(sx, 0, 0, sy ?? sx, 0, 0);
  factory Affine.rotate(double deg, [double cx = 0, double cy = 0]) {
    final r = deg * math.pi / 180, cs = math.cos(r), sn = math.sin(r);
    return Affine.translate(cx, cy) *
        Affine(cs, sn, -sn, cs, 0, 0) *
        Affine.translate(-cx, -cy);
  }

  Affine operator *(Affine o) => Affine(
        a * o.a + c * o.b,
        b * o.a + d * o.b,
        a * o.c + c * o.d,
        b * o.c + d * o.d,
        a * o.e + c * o.f + e,
        b * o.e + d * o.f + f,
      );

  Float64List get storage =>
      Float64List.fromList([a, b, 0, 0, c, d, 0, 0, 0, 0, 1, 0, e, f, 0, 1]);
}

/// translate(x y)
Affine tr(double x, double y) => Affine.translate(x, y);

/// rotate(deg [cx cy])
Affine rot(double deg, [double cx = 0, double cy = 0]) =>
    Affine.rotate(deg, cx, cy);

/// scale(sx [sy])
Affine sc(double sx, [double? sy]) => Affine.scale(sx, sy);

// ── Scene ───────────────────────────────────────────────────────────────────

sealed class Op {
  const Op();
}

enum Effect {
  none,

  /// SVG `feDropShadow dy=.4 stdDeviation=.25` in umber at 45 %.
  dropShadow,

  /// SVG `feMorphology dilate 1.6` flooded with ink: an ink outline behind
  /// an argent (paper) charge.
  dilateInk,
}

class Shape extends Op {
  final Path path;
  final Tint? fill;
  final double fillOpacity;
  final Tint? stroke;
  final double strokeWidth;
  final double strokeOpacity;
  final StrokeCap cap;
  final StrokeJoin join;
  final List<double>? dash;

  const Shape(
    this.path, {
    this.fill,
    this.fillOpacity = 1,
    this.stroke,
    this.strokeWidth = 1,
    this.strokeOpacity = 1,
    this.cap = StrokeCap.butt,
    this.join = StrokeJoin.miter,
    this.dash,
  });
}

class Group extends Op {
  final List<Op> children;
  final Affine? transform;
  final double opacity;
  final Path? clip;
  final Effect effect;

  const Group(
    this.children, {
    this.transform,
    this.opacity = 1,
    this.clip,
    this.effect = Effect.none,
  });
}

/// Draws [image] tiled over [rect] (rounded by [radius]) with [blend].
class Texture extends Op {
  final ui.Image image;
  final Rect rect;
  final double radius;
  final double scale;
  final BlendMode blend;
  const Texture(this.image, this.rect, this.radius, this.scale, this.blend);
}

// ── Builders (named after their SVG elements) ───────────────────────────────

Path pd(String d) => parseSvgPathData(d);

Shape path(
  String d, {
  Tint? fill,
  double fillOpacity = 1,
  Tint? stroke,
  double sw = 1,
  double strokeOpacity = 1,
  StrokeCap cap = StrokeCap.butt,
  StrokeJoin join = StrokeJoin.miter,
}) =>
    Shape(
      pd(d),
      fill: fill,
      fillOpacity: fillOpacity,
      stroke: stroke,
      strokeWidth: sw,
      strokeOpacity: strokeOpacity,
      cap: cap,
      join: join,
    );

Shape circle(
  double cx,
  double cy,
  double r, {
  Tint? fill,
  double fillOpacity = 1,
  Tint? stroke,
  double sw = 1,
  List<double>? dash,
}) =>
    Shape(
      Path()..addOval(Rect.fromCircle(center: Offset(cx, cy), radius: r)),
      fill: fill,
      fillOpacity: fillOpacity,
      stroke: stroke,
      strokeWidth: sw,
      dash: dash,
    );

Shape ellipse(double cx, double cy, double rx, double ry, {Tint? fill}) =>
    Shape(
      Path()
        ..addOval(
          Rect.fromCenter(
            center: Offset(cx, cy),
            width: rx * 2,
            height: ry * 2,
          ),
        ),
      fill: fill,
    );

Shape rect(
  double x,
  double y,
  double w,
  double h, {
  double rx = 0,
  Tint? fill,
  double fillOpacity = 1,
  Tint? stroke,
  double sw = 1,
}) =>
    Shape(
      Path()
        ..addRRect(
          RRect.fromRectAndRadius(
            Rect.fromLTWH(x, y, w, h),
            Radius.circular(rx),
          ),
        ),
      fill: fill,
      fillOpacity: fillOpacity,
      stroke: stroke,
      strokeWidth: sw,
    );

Group g(
  List<Op> children, {
  Affine? t,
  double opacity = 1,
  Path? clip,
  Effect effect = Effect.none,
}) =>
    Group(children, transform: t, opacity: opacity, clip: clip, effect: effect);

/// SVG `circ()` helper: a full circle as two arcs, starting at the left.
String circ(double cx, double cy, double r) =>
    'M${cx - r} ${cy}A$r $r 0 1 1 ${cx + r} ${cy}A$r $r 0 1 1 ${cx - r} ${cy}Z';

/// Rounded rectangle path, starting at the top edge.
String rrect(double x, double y, double w, double h, double r) =>
    'M${x + r} ${y}H${x + w - r}A$r $r 0 0 1 ${x + w} ${y + r}'
    'V${y + h - r}A$r $r 0 0 1 ${x + w - r} ${y + h}H${x + r}'
    'A$r $r 0 0 1 $x ${y + h - r}V${y + r}A$r $r 0 0 1 ${x + r} ${y}Z';

/// Evenly spaced points along [d] with their tangent angle in degrees
/// (SVG `along()`): `n = round(length / step)` points, centred in their
/// slots, or spanning both ends when [edge].
List<(double, double, double)> along(
  String d,
  double step, {
  bool edge = false,
}) {
  final metrics = pd(d).computeMetrics().toList();
  final total = metrics.fold<double>(0, (s, m) => s + m.length);
  Offset at(double l) {
    for (final m in metrics) {
      if (l <= m.length) return m.getTangentForOffset(l)!.position;
      l -= m.length;
    }
    final last = metrics.last;
    return last.getTangentForOffset(last.length)!.position;
  }

  final n = math.max(1, (total / step).round());
  final out = <(double, double, double)>[];
  for (var i = 0; i < n; i++) {
    final l =
        edge ? i * total / (n - 1 == 0 ? 1 : n - 1) : (i + .5) * total / n;
    final a = at(math.min(l, total));
    final b = at(math.min(total, l + .6));
    final c = at(math.max(0, l - .6));
    out.add((a.dx, a.dy, math.atan2(b.dy - c.dy, b.dx - c.dx) * 180 / math.pi));
  }
  return out;
}

// ── Seeded randomness (same generator as the design source) ─────────────────

int _imul(int a, int b) {
  a &= 0xFFFFFFFF;
  b &= 0xFFFFFFFF;
  final ah = (a >>> 16) & 0xFFFF, al = a & 0xFFFF;
  final bh = (b >>> 16) & 0xFFFF, bl = b & 0xFFFF;
  return (al * bl + ((((ah * bl + al * bh) & 0xFFFF) << 16) & 0xFFFFFFFF)) &
      0xFFFFFFFF;
}

/// mulberry32 seeded by a string hash: deterministic on every platform.
double Function() rng(String seed) {
  var s = 0;
  for (final ch in seed.runes) {
    s = (s * 31 + (ch > 0xFFFF ? 0xD800 + ((ch - 0x10000) >> 10) : ch)) &
        0xFFFFFFFF;
  }
  return () {
    s = (s + 0x6D2B79F5) & 0xFFFFFFFF;
    var t = s;
    t = _imul(t ^ (t >>> 15), t | 1);
    t ^= (t + _imul(t ^ (t >>> 7), t | 61)) & 0xFFFFFFFF;
    return ((t ^ (t >>> 14)) & 0xFFFFFFFF) / 4294967296;
  };
}

Color mix(Color a, Color b, double t) => Color.lerp(a, b, t)!;

// ── Painting ────────────────────────────────────────────────────────────────

Shader? _shader(Tint t, Rect box) {
  switch (t) {
    case Solid():
      return null;
    case Gold():
      final n = PaperTokens.gold.length;
      return ui.Gradient.linear(
        box.topLeft,
        box.bottomRight,
        PaperTokens.gold,
        [for (var i = 0; i < n; i++) i / (n - 1)],
      );
    case Radial(:final cx, :final cy, :final r, :final colors, :final stops):
      final m = Affine.translate(box.left, box.top) *
          Affine.scale(box.width, box.height);
      return ui.Gradient.radial(
        Offset(cx, cy),
        r,
        colors,
        stops,
        TileMode.clamp,
        m.storage,
      );
  }
}

/// Builds the paint for [t]; null when a gradient has nothing to span.
Paint? _paint(Tint t, double opacity, Rect box) {
  final p = Paint()..isAntiAlias = true;
  if (t is Solid) {
    p.color = t.color.withValues(alpha: t.color.a * opacity);
    return p;
  }
  if (box.width <= 0 || box.height <= 0) return null;
  p.shader = _shader(t, box);
  if (opacity < 1) p.color = Color.fromRGBO(0, 0, 0, opacity);
  return p;
}

void paintOps(Canvas canvas, List<Op> ops) {
  for (final op in ops) {
    switch (op) {
      case Shape():
        _paintShape(canvas, op);
      case Group():
        _paintGroup(canvas, op);
      case Texture():
        _paintTexture(canvas, op);
    }
  }
}

void _paintShape(Canvas canvas, Shape s) {
  final box = s.path.getBounds();
  final fill = s.fill;
  if (fill != null) {
    final p = _paint(fill, s.fillOpacity, box);
    if (p != null) canvas.drawPath(s.path, p..style = PaintingStyle.fill);
  }
  final stroke = s.stroke;
  if (stroke != null) {
    final p = _paint(stroke, s.strokeOpacity, box);
    if (p == null) return;
    p
      ..style = PaintingStyle.stroke
      ..strokeWidth = s.strokeWidth
      ..strokeCap = s.cap
      ..strokeJoin = s.join;
    final dash = s.dash;
    canvas.drawPath(
      dash == null
          ? s.path
          : dashPath(s.path, dashArray: CircularIntervalList<double>(dash)),
      p,
    );
  }
}

void _paintGroup(Canvas canvas, Group grp) {
  canvas.save();
  final t = grp.transform;
  if (t != null) canvas.transform(t.storage);
  final clip = grp.clip;
  if (clip != null) canvas.clipPath(clip);
  final faded = grp.opacity < 1;
  if (faded) {
    canvas.saveLayer(
      null,
      Paint()..color = Color.fromRGBO(0, 0, 0, grp.opacity),
    );
  }
  switch (grp.effect) {
    case Effect.none:
      paintOps(canvas, grp.children);
    case Effect.dropShadow:
      canvas.saveLayer(
        null,
        Paint()
          ..colorFilter = ColorFilter.mode(
            PaperTokens.umber.withValues(alpha: .45),
            BlendMode.srcIn,
          )
          ..imageFilter = ui.ImageFilter.blur(sigmaX: .25, sigmaY: .25),
      );
      canvas.translate(0, .4);
      paintOps(canvas, grp.children);
      canvas.restore();
      paintOps(canvas, grp.children);
    case Effect.dilateInk:
      canvas.saveLayer(
        null,
        Paint()
          ..colorFilter =
              const ColorFilter.mode(PaperTokens.ink, BlendMode.srcIn)
          ..imageFilter = ui.ImageFilter.dilate(radiusX: 1.6, radiusY: 1.6),
      );
      paintOps(canvas, grp.children);
      canvas.restore();
  }
  if (faded) canvas.restore();
  canvas.restore();
}

void _paintTexture(Canvas canvas, Texture t) {
  final m = Affine.translate(t.rect.left, t.rect.top) * Affine.scale(t.scale);
  canvas.drawRRect(
    RRect.fromRectAndRadius(t.rect, Radius.circular(t.radius)),
    Paint()
      ..blendMode = t.blend
      ..shader = ImageShader(
        t.image,
        TileMode.repeated,
        TileMode.repeated,
        m.storage,
        filterQuality: FilterQuality.medium,
      ),
  );
}
