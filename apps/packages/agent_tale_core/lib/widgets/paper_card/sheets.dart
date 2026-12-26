// The four paper card faces, built as ink scenes in the 300 × 420 viewBox:
//
//   agent   — K2 title page: rarity frame, medallion with the archetype charge
//   tale    — the same page; the medallion holds the Tale's steps as stars
//   mission — the same page; a wax seal fills the medallion, a ribbon hangs
//             from the top edge
//   guild   — ex libris bookplate: laurel, crown and the guild's arms
//
// The name is not part of the scene: PaperCard draws it live so the cached
// scene can be shared by every card with the same look.

import 'dart:math' as math;
import 'dart:ui' as ui;

import 'package:agent_tale_core/models/character_types.dart';
import 'package:agent_tale_core/tokens/paper.dart';
import 'package:agent_tale_core/widgets/paper_card/charges.dart';
import 'package:agent_tale_core/widgets/paper_card/ink.dart';
import 'package:agent_tale_core/widgets/paper_card/ornaments.dart';
import 'package:flutter/foundation.dart';
import 'package:flutter/painting.dart';

/// viewBox of every card.
const double kPaperCardWidth = 300;
const double kPaperCardHeight = 420;

enum PaperKind { agent, tale, mission, guild }

/// Rarity → frame tier: common, uncommon/rare, epic, legendary.
int paperTier(CharacterRarity r) => const [0, 1, 1, 2, 3][r.index];

/// Stable small hash, used to pick a seal style from an id.
int paperHash(String s) {
  var h = 0;
  for (final c in s.codeUnits) {
    h = (h * 31 + c) & 0x7FFFFFFF;
  }
  return h;
}

/// What a card face shows. Two specs with the same [key] share one cached
/// scene; the [name] is drawn on top.
@immutable
class PaperCardSpec {
  final PaperKind kind;
  final String name;

  /// Seeds the hand-made irregularities (star layout, wax edge).
  final String seed;

  /// Frame tier 0–3 (see [paperTier]).
  final int tier;

  /// Agent only: the medallion charge and tint.
  final CharacterType archetype;

  /// Tale only: number of steps (stars).
  final int steps;

  /// Mission and guild: seal / arms style 0–2.
  final int style;

  const PaperCardSpec._(
    this.kind,
    this.name,
    this.seed,
    this.tier,
    this.archetype,
    this.steps,
    this.style,
  );

  factory PaperCardSpec.agent({
    required String name,
    required String seed,
    required CharacterRarity rarity,
    required CharacterType archetype,
  }) =>
      PaperCardSpec._(
        PaperKind.agent,
        name,
        seed,
        paperTier(rarity),
        archetype,
        0,
        0,
      );

  factory PaperCardSpec.tale({
    required String name,
    required String seed,
    required int tier,
    required int steps,
  }) =>
      PaperCardSpec._(
        PaperKind.tale,
        name,
        seed,
        tier.clamp(0, 3),
        CharacterType.wizard,
        steps,
        0,
      );

  factory PaperCardSpec.mission({
    required String name,
    required String seed,
    required int tier,
    int? style,
  }) =>
      PaperCardSpec._(
        PaperKind.mission,
        name,
        seed,
        tier.clamp(0, 3),
        CharacterType.wizard,
        0,
        (style ?? paperHash(seed)) % 3,
      );

  factory PaperCardSpec.guild({
    required String name,
    required String seed,
    int? style,
  }) =>
      PaperCardSpec._(
        PaperKind.guild,
        name,
        seed,
        0,
        CharacterType.wizard,
        0,
        (style ?? paperHash(seed)) % 3,
      );

  /// Scene cache key (everything but the name).
  String get key => switch (kind) {
        PaperKind.agent => 'a$tier.${archetype.index}',
        PaperKind.tale => 't$tier.$steps.$seed',
        PaperKind.mission => 'm$tier.$style.$seed',
        PaperKind.guild => 'g$style',
      };

  /// Tint of the medallion (and of the tier-3 corner gems).
  Color get tint => switch (kind) {
        PaperKind.agent => PaperTokens.archetype[archetype.index],
        PaperKind.tale => PaperTokens.taleTint,
        PaperKind.mission => PaperTokens.wax[style],
        PaperKind.guild => PaperTokens.guild[style],
      };

  @override
  bool operator ==(Object other) =>
      other is PaperCardSpec && other.key == key && other.name == name;

  @override
  int get hashCode => Object.hash(key, name);
}

/// The guild charge of each seal / arms style.
const List<Charge> _guildCharges = [chargeSwords, chargeMoon, chargeCompass];

// ── Paper grain ─────────────────────────────────────────────────────────────

/// Lit paper fibre texture (SVG feTurbulence + feDiffuseLighting in the
/// design), generated once. Null until ready; cards repaint when it lands.
final ValueNotifier<ui.Image?> paperGrain = ValueNotifier(null);
bool _grainStarted = false;

/// Brightness of a flat sheet under the design's light (elevation 58°:
/// sin 58° = .848). SVG filters light in linear RGB, so on the sRGB paper
/// it reads as .848^(1/2.2).
const double _flatLight = .928;

void ensurePaperGrain() {
  if (_grainStarted) return;
  _grainStarted = true;
  const n = 256;
  final r = rng('paper-grain');
  final raw = Float64List(n * n);
  for (var i = 0; i < raw.length; i++) {
    raw[i] = r();
  }
  double at(Float64List f, int x, int y) => f[(y % n) * n + (x % n)];
  // Fibres: a soft layer plus the raw speckle.
  final h = Float64List(n * n);
  for (var y = 0; y < n; y++) {
    for (var x = 0; x < n; x++) {
      var s = 0.0;
      for (var dy = -1; dy <= 1; dy++) {
        for (var dx = -1; dx <= 1; dx++) {
          s += at(raw, x + n + dx, y + n + dy);
        }
      }
      h[y * n + x] = (.6 * s / 9 + .4 * at(raw, x, y)) * .32;
    }
  }
  const ss = .6;
  const az = 135 * math.pi / 180, el = 58 * math.pi / 180;
  final lx = math.cos(az) * math.cos(el),
      ly = math.sin(az) * math.cos(el),
      lz = math.sin(el);
  final px = Uint8List(n * n * 4);
  for (var y = 0; y < n; y++) {
    for (var x = 0; x < n; x++) {
      double v(int dx, int dy) => at(h, x + n + dx, y + n + dy);
      final sx = (v(1, -1) + 2 * v(1, 0) + v(1, 1)) -
          (v(-1, -1) + 2 * v(-1, 0) + v(-1, 1));
      final sy = (v(-1, 1) + 2 * v(0, 1) + v(1, 1)) -
          (v(-1, -1) + 2 * v(0, -1) + v(1, -1));
      final nx = -ss * sx / 4, ny = -ss * sy / 4;
      final len = math.sqrt(nx * nx + ny * ny + 1);
      final l = ((nx * lx + ny * ly + lz) / len).clamp(0.0, 1.0);
      final o = (y * n + x) * 4;
      final c = (math.pow(l, 1 / 2.2) * 255).round();
      px[o] = c;
      px[o + 1] = c;
      px[o + 2] = c;
      px[o + 3] = 255;
    }
  }
  ui.decodeImageFromPixels(
    px,
    n,
    n,
    ui.PixelFormat.rgba8888,
    (img) => paperGrain.value = img,
  );
}

// ── Scenes ──────────────────────────────────────────────────────────────────

const _ink = PaperTokens.ink;
const _paper = PaperTokens.paper;

List<Op> _paperBody(ui.Image? grain) => [
      rect(0, 0, 300, 420, rx: 10, fill: const Solid(PaperTokens.mount)),
      rect(10, 6, 284, 410, rx: 3, fill: const Solid(PaperTokens.backSheet)),
      if (grain == null)
        rect(
          6,
          4,
          284,
          410,
          rx: 3,
          fill: Solid(mix(PaperTokens.black, _paper, _flatLight)),
        )
      else ...[
        rect(6, 4, 284, 410, rx: 3, fill: const Solid(_paper)),
        Texture(
          grain,
          const Rect.fromLTWH(6, 4, 284, 410),
          3,
          1,
          BlendMode.multiply,
        ),
      ],
      rect(
        6,
        4,
        284,
        410,
        rx: 3,
        fill: Radial(.5, .45, .72, [
          PaperTokens.black.withValues(alpha: 0),
          PaperTokens.umber.withValues(alpha: .38),
        ], const [
          .55,
          1,
        ]),
      ),
    ];

/// The title page shared by agent, tale and mission cards.
List<Op> _titlePage(
  PaperCardSpec s,
  ui.Image? grain,
  List<Op> centre, {
  List<Op> extra = const [],
  bool spine = false,
  double tintMix = .62,
  double tintOpacity = .45,
}) {
  final t = s.tier;
  final Tint rule = t >= 2 ? const Gold() : const Solid(_ink);
  return [
    ..._paperBody(grain),
    if (spine)
      path(
        'M6 7V411',
        stroke: const Solid(PaperTokens.black),
        strokeOpacity: .18,
        sw: 5,
      ),
    g(
      [
        ...tierFrame(t, 30, 26, 236, 366, rule, _paper, s.tint),
        ...medal(math.min(t, 2), 148, 176, 64, rule, _paper),
        circle(
          148,
          176,
          t >= 2 ? 50 : 54,
          fill: Solid(mix(s.tint, _paper, tintMix)),
          fillOpacity: tintOpacity,
        ),
        ...centre,
        path('M78 300H218', stroke: rule, sw: .8),
        fleur(148, 300, 0, .7, rule),
      ],
      effect: Effect.dropShadow,
    ),
    ...extra,
  ];
}

List<Op> _agent(PaperCardSpec s, ui.Image? grain) => _titlePage(
      s,
      grain,
      [placeCharge(chargeFor(s.archetype), _ink, _paper, 148, 176, 1)],
      spine: true,
      tintMix: .55,
      tintOpacity: .5,
    );

/// A seeded constellation for a Tale with [steps] steps: start at the top,
/// end at the bottom, the steps between on up to three lanes.
({List<(double, double)> pts, List<(int, int)> edges}) taleLayout(
  String seed,
  int steps,
) {
  final n = steps.clamp(2, 9);
  final r = rng('${seed}st');
  final md = math.max(2, math.min(n - 1, 4));
  final depth = <int>[0], lane = <int>[1];
  final used = <String>{'0:1'};
  for (var i = 1; i < n - 1; i++) {
    final d = 1 + ((i - 1) * (md - 1) / math.max(1, n - 2)).floor();
    var c = (r() * 3).floor();
    for (var k = 0; k < 3 && used.contains('$d:$c'); k++) {
      c = (c + 1) % 3;
    }
    used.add('$d:$c');
    depth.add(d);
    lane.add(c);
  }
  depth.add(md);
  lane.add(1);
  final edges = <(int, int)>[];
  final hasOut = List<bool>.filled(n, false);
  for (var i = 1; i < n - 1; i++) {
    final from = [
      for (var j = 0; j < i; j++)
        if (depth[j] == depth[i] - 1) j,
    ];
    final src = from.isEmpty ? 0 : from[(r() * from.length).floor()];
    edges.add((src, i));
    hasOut[src] = true;
  }
  for (var i = 0; i < n - 1; i++) {
    if (!hasOut[i]) edges.add((i, n - 1));
  }
  const cx = 148.0, cy = 176.0;
  final pts = [
    for (var i = 0; i < n; i++)
      (
        cx + (lane[i] - 1) * 24 + (r() - .5) * 8,
        cy - 36 + depth[i] * 72 / md + (r() - .5) * 5,
      ),
  ];
  return (pts: pts, edges: edges);
}

List<Op> _tale(PaperCardSpec s, ui.Image? grain) {
  final r = rng('${s.seed}sky');
  const cx = 148.0, cy = 176.0, rad = 46.0;
  final dust = <Op>[
    for (var i = 0; i < 26; i++)
      () {
        final a = r() * math.pi * 2, d = math.sqrt(r()) * rad;
        return circle(
          cx + d * math.cos(a),
          cy + d * math.sin(a),
          .4 + r() * .6,
          fill: const Solid(_ink),
          fillOpacity: .5,
        );
      }(),
  ];
  final l = taleLayout(s.seed, s.steps);
  final last = l.pts.length - 1;
  return _titlePage(s, grain, [
    ...dust,
    for (final (a, b) in l.edges)
      path(
        'M${l.pts[a].$1} ${l.pts[a].$2}L${l.pts[b].$1} ${l.pts[b].$2}',
        stroke: const Solid(_ink),
        sw: .9,
      ),
    for (var i = 0; i <= last; i++) ...[
      circle(l.pts[i].$1, l.pts[i].$2, 5, fill: const Solid(_paper)),
      star6(
        l.pts[i].$1,
        l.pts[i].$2,
        i == 0 || i == last ? 5.6 : 4,
        Solid(i == 0 ? PaperTokens.startStar : _ink),
      ),
    ],
  ]);
}

List<Op> _mission(PaperCardSpec s, ui.Image? grain) {
  final ribbon = mix(PaperTokens.guild[s.style], PaperTokens.black, .05);
  return _titlePage(
    s,
    grain,
    const [],
    extra: [
      path('M138 4V40L148 33L158 40V4Z', fill: Solid(ribbon)),
      path(
        'M141 4V36',
        stroke: const Solid(PaperTokens.white),
        strokeOpacity: .15,
      ),
      ...wax2(148, 176, 43, s.style, s.tier, s.seed, _guildCharges[s.style]),
    ],
  );
}

const _shield = 'M10 8H90V45Q90 78 50 94Q10 78 10 45Z';

List<Op> _guild(PaperCardSpec s, ui.Image? grain) {
  const ink = Solid(_ink);
  const sx = 82.0, sy = 110.0, ss = 1.36;
  final shield = tr(sx, sy) * sc(ss);
  final charge = _guildCharges[s.style];
  return [
    ..._paperBody(grain),
    rect(30, 26, 236, 366, stroke: ink, sw: 1.6),
    rect(36, 32, 224, 354, stroke: ink, sw: .6),
    ...laurel(-1),
    ...laurel(1),
    path(
      'M136 272Q150 284 164 272M141 279L133 296M159 279L167 296',
      stroke: Solid(PaperTokens.guild[s.style]),
      sw: 2.6,
      cap: StrokeCap.round,
    ),
    g(
      [
        path(
          'M118 56L124 40L136 50L148 34L160 50L172 40L178 56Z',
          fill: const Solid(_paper),
          stroke: ink,
          sw: 1.3,
          join: StrokeJoin.round,
        ),
        path('M118 56H178V62H118Z', fill: ink),
        circle(124, 40, 2.2, fill: ink),
        circle(148, 34, 2.2, fill: ink),
        circle(172, 40, 2.2, fill: ink),
      ],
      t: tr(2, 46),
    ),
    g(
      [
        rect(80, 108, 140, 140, fill: const Solid(_paper)),
        ...hatch(s.style, 84, 112, 134, 134),
      ],
      clip: pd(_shield).transform(shield.storage),
    ),
    g([path(_shield, stroke: ink, sw: 2)], t: shield),
    g(
      [path(_shield, stroke: ink, sw: .7)],
      t: tr(sx + 5.6, sy + 5.6) * sc(1.2),
    ),
    // Argent charge: an ink outline (dilated), the charge in paper on top.
    g(
      [placeCharge(charge, _ink, _paper, 150, sy + ss * 46, 1)],
      effect: Effect.dilateInk,
    ),
    placeCharge(charge, _paper, _ink, 150, sy + ss * 46, 1),
  ];
}

List<Op> paperScene(PaperCardSpec s, ui.Image? grain) => switch (s.kind) {
      PaperKind.agent => _agent(s, grain),
      PaperKind.tale => _tale(s, grain),
      PaperKind.mission => _mission(s, grain),
      PaperKind.guild => _guild(s, grain),
    };

// ── Picture cache ───────────────────────────────────────────────────────────

final Map<String, ui.Picture> _pictures = {};
const int _maxPictures = 160;

/// The recorded scene for [s], in viewBox units.
ui.Picture paperPicture(PaperCardSpec s) {
  final grain = paperGrain.value;
  final k = '${s.key}|${grain == null ? 0 : 1}';
  final hit = _pictures.remove(k);
  if (hit != null) return _pictures[k] = hit;
  final rec = ui.PictureRecorder();
  paintOps(Canvas(rec), paperScene(s, grain));
  final pic = rec.endRecording();
  if (_pictures.length >= _maxPictures) _pictures.remove(_pictures.keys.first);
  return _pictures[k] = pic;
}

// ── Name ────────────────────────────────────────────────────────────────────

/// Upper-cases [s]; with [turkish] the dotted/dotless i pair maps correctly.
String paperUpper(String s, {bool turkish = false}) => turkish
    ? s.replaceAll('i', 'İ').replaceAll('ı', 'I').toUpperCase()
    : s.toUpperCase();

/// Splits [name] into one or two balanced lines.
List<String> paperNameLines(String name, {required bool split}) {
  final words = name.trim().split(RegExp(r'\s+'));
  if (!split || words.length < 2) return [name.trim()];
  var best = 1, bestLen = 1 << 30;
  for (var i = 1; i < words.length; i++) {
    final a = words.take(i).join(' ').length,
        b = words.skip(i).join(' ').length;
    final m = math.max(a, b);
    if (m < bestLen) {
      bestLen = m;
      best = i;
    }
  }
  return [words.take(best).join(' '), words.skip(best).join(' ')];
}

/// Engraved name layout of a card: lines with their baselines and size.
class PaperNameLayout {
  final List<String> lines;
  final List<double> baselines;
  final List<double> sizes;
  final double maxWidth;
  final double centreX;

  /// Agent cards: y of the rule under the name, or null.
  final double? ruleY;

  const PaperNameLayout(
    this.lines,
    this.baselines,
    this.sizes,
    this.maxWidth,
    this.centreX,
    this.ruleY,
  );
}

/// Smallest engraved size before a line is shortened with an ellipsis.
const double _minName = 13;

double _fit(String line, double size, double maxW) =>
    math.min(size, maxW / (math.max(1, line.length) * .74));

String _clip(String line, double maxW) {
  final max = (maxW / (_minName * .74)).floor();
  return line.length <= max
      ? line
      : '${line.substring(0, max - 1).trimRight()}…';
}

PaperNameLayout paperNameLayout(PaperCardSpec s, String upper) {
  switch (s.kind) {
    case PaperKind.agent:
      const size = 30.0, maxW = 160.0;
      final two = _fit(upper, size, maxW) < 20;
      final lines = paperNameLines(upper, split: two);
      if (lines.length == 1) {
        final l = _clip(lines[0], maxW);
        return PaperNameLayout(
          [l],
          const [336],
          [math.max(_minName, _fit(l, size, maxW))],
          maxW,
          148,
          352,
        );
      }
      // Two lines sit below the fleuron at y 300, the rules move down.
      final ls = [for (final l in lines) _clip(l, maxW)];
      return PaperNameLayout(
        ls,
        const [333, 356],
        [for (final l in ls) math.max(_minName, _fit(l, 23, maxW))],
        maxW,
        148,
        367,
      );
    case PaperKind.tale:
    case PaperKind.mission:
      const size = 28.0, maxW = 170.0;
      final lines = paperNameLines(upper, split: upper.length > 10);
      final ls = [for (final l in lines) _clip(l, maxW)];
      return PaperNameLayout(
        ls,
        ls.length == 1 ? const [336] : const [326, 350],
        [for (final l in ls) math.max(_minName, _fit(l, size, maxW))],
        maxW,
        148,
        null,
      );
    case PaperKind.guild:
      const size = 24.0, maxW = 190.0;
      final lines = paperNameLines(upper, split: _fit(upper, size, maxW) < 16);
      final ls = [for (final l in lines) _clip(l, maxW)];
      return PaperNameLayout(
        ls,
        ls.length == 1 ? const [346] : const [334, 358],
        [for (final l in ls) math.max(_minName, _fit(l, size, maxW))],
        maxW,
        150,
        null,
      );
  }
}

/// Paints the name (and, on agent cards, the rules under it) in viewBox
/// units.
void paintPaperName(Canvas canvas, PaperCardSpec s, PaperNameLayout l) {
  for (var i = 0; i < l.lines.length; i++) {
    final tp = TextPainter(
      text:
          TextSpan(text: l.lines[i], style: PaperTokens.name(l.sizes[i], _ink)),
      textDirection: TextDirection.ltr,
      maxLines: 1,
    )..layout();
    final base = tp.computeDistanceToActualBaseline(TextBaseline.alphabetic);
    tp.paint(canvas, Offset(l.centreX - tp.width / 2, l.baselines[i] - base));
    tp.dispose();
  }
  final ruleY = l.ruleY;
  // Gold rules have zero height, so (as in the design) only ink ones show.
  if (ruleY != null && s.tier < 2) {
    final p = Paint()
      ..color = _ink
      ..style = PaintingStyle.stroke;
    canvas.drawLine(Offset(98, ruleY), Offset(198, ruleY), p..strokeWidth = .8);
    if (s.tier >= 1) {
      canvas.drawLine(
        Offset(112, ruleY + 5),
        Offset(184, ruleY + 5),
        p..strokeWidth = .5,
      );
    }
  }
}
