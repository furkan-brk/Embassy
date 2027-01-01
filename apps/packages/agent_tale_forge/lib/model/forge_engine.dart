// Forge motoru — engine/forge.js'in birebir Dart portu.
//
// Her fonksiyon saftır. Aynı spec + katalog, JS motoruyla byte byte aynı SVG'yi
// ve aynı spec_hash'i üretir; bu test/golden_test.dart ile JS'ten üretilen
// fikstürlere karşı doğrulanır. Bir tarafta değişiklik yapılırsa diğer taraf
// da güncellenmeli ve fikstürler yeniden üretilmeli (cd tools/forge && npm run fixtures).

import 'dart:convert';
import 'dart:math' as math;

import 'package:crypto/crypto.dart';

import 'forge_model.dart';

final _hex = RegExp(r'^#[0-9a-f]{6}$', caseSensitive: false);
final _token = RegExp(r'\{\{(\w+)(?::(dark|deep|light))?\}\}');

// ── Deterministik RNG ─────────────────────────────────────────────────────────
// agent_tale_core/lib/widgets/sigil_mark.dart'taki _Rng ile aynı: FNV-1a seed +
// mulberry32. Çarpmalar 16 bitlik parçalara bölünür ki web'de (Dart int = JS
// double) de sonuç aynı olsun.
class ForgeRng {
  int _x;

  ForgeRng(String seed) : _x = 2166136261 {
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

  /// Anahtarlı dizi: `ForgeRng('$seed:$key')`. Sahne rastgeleliği (göz kırpma,
  /// idle fazı, parçacık) her anahtar için bağımsız; yeni bir anahtar eklemek
  /// eskilerin değerlerini kaydırmaz (bkz. engine/forge.js `keyedRng`).
  factory ForgeRng.keyed(String seed, String key) => ForgeRng('$seed:$key');

  double next() {
    _x = (_x + 0x6D2B79F5) & 0xFFFFFFFF;
    var t = _x;
    t = _imul(t ^ (t >>> 15), t | 1);
    t = (t ^ (t + _imul(t ^ (t >>> 7), t | 61))) & 0xFFFFFFFF;
    return ((t ^ (t >>> 14)) & 0xFFFFFFFF) / 4294967296;
  }
}

// ── Kanonik JSON ve hash ─────────────────────────────────────────────────────
String forgeCanonicalJson(Object? v) {
  if (v is Map) {
    final keys = [for (final k in v.keys) k as String]..sort();
    return '{${keys.map((k) => '${jsonEncode(k)}:${forgeCanonicalJson(v[k])}').join(',')}}';
  }
  if (v is List) return '[${v.map(forgeCanonicalJson).join(',')}]';
  return jsonEncode(v);
}

String forgeSha256Hex(String text) =>
    sha256.convert(utf8.encode(text)).toString();

/// Görseli belirleyen alanların (normalize edilmiş) hash'i.
String forgeSpecHash(ForgeSpec spec, ForgeCatalog catalog) =>
    forgeSha256Hex(forgeCanonicalJson(forgeNormalize(spec, catalog).toJson()));

// ── Doğrulama ────────────────────────────────────────────────────────────────
List<ForgeValidationError> forgeValidate(ForgeSpec spec, ForgeCatalog catalog) {
  final errors = <ForgeValidationError>[];
  void err(String code, String path, String msg) =>
      errors.add(ForgeValidationError(code, path, msg));

  if (spec.schema != forgeSpecSchema) {
    err('schema', 'schema', 'beklenen $forgeSpecSchema');
  }
  if (spec.catalog != catalog.ref) {
    err('catalog', 'catalog', 'beklenen ${catalog.ref}, gelen ${spec.catalog}');
  }
  if (spec.seed.isEmpty || spec.seed.length > 64) {
    err('seed', 'seed', 'seed 1-64 karakterlik bir string olmalı');
  }

  for (final key in spec.slots.keys) {
    if (catalog.slot(key) == null) {
      err('unknown_slot', 'slots.$key', 'bilinmeyen slot: $key');
    }
  }
  for (final s in catalog.slots) {
    final id = spec.slots[s.id];
    if (id == null) {
      if (s.required) {
        err('required', 'slots.${s.id}', '${s.label} slotu zorunlu');
      }
      continue;
    }
    final part = catalog.part(id);
    if (part == null) {
      err('unknown_part', 'slots.${s.id}', 'bilinmeyen parça: $id');
    } else if (part.slot != s.id) {
      err(
        'wrong_slot',
        'slots.${s.id}',
        '$id parçası ${part.slot} slotuna ait',
      );
    }
  }

  for (final pair in _conflictPairs(spec, catalog)) {
    err(
      'conflict',
      'slots.${catalog.part(pair.$1)!.slot}',
      '${pair.$1} ile ${pair.$2} birlikte kullanılamaz',
    );
  }

  for (final e in spec.palette.entries) {
    final def = catalog.channels[e.key];
    if (def == null) {
      err(
        'unknown_channel',
        'palette.${e.key}',
        'bilinmeyen renk kanalı: ${e.key}',
      );
    } else if (def.isVariant) {
      if (!def.options.any((o) => o.id == e.value)) {
        err(
          'variant',
          'palette.${e.key}',
          '${def.label} için geçersiz seçenek: ${e.value}',
        );
      }
    } else if (!_hex.hasMatch(e.value)) {
      err(
        'color',
        'palette.${e.key}',
        'renk #rrggbb biçiminde olmalı: ${e.value}',
      );
    }
  }
  return errors;
}

// ── Renk kanalları ───────────────────────────────────────────────────────────
/// Kanalın seçilebilir değerleri (value) ve gösterilecek renkleri (color).
List<({String value, String color})> swatchesFor(
  ForgeCatalog catalog,
  String channel,
) {
  final def = catalog.channels[channel];
  if (def == null) return const [];
  return def.isVariant
      ? [for (final o in def.options) (value: o.id, color: o.color)]
      : [for (final h in def.swatches) (value: h, color: h)];
}

int _hexDistance(String a, String b) {
  final n = int.parse(a.substring(1), radix: 16);
  final m = int.parse(b.substring(1), radix: 16);
  var d = 0;
  for (final s in [16, 8, 0]) {
    final x = ((n >> s) & 255) - ((m >> s) & 255);
    d += x * x;
  }
  return d;
}

/// #rrggbb → kanal değeri: boya kanalında aynen, variant kanalda en yakın seçenek.
String forgeColorToChannelValue(
  ForgeCatalog catalog,
  String channel,
  String hex,
) {
  final def = catalog.channels[channel];
  if (def == null || !def.isVariant) return hex.toLowerCase();
  var best = def.options.first;
  for (final o in def.options) {
    if (_hexDistance(o.color, hex) < _hexDistance(best.color, hex)) best = o;
  }
  return best.id;
}

List<ForgePartDef> _selectedParts(ForgeSpec spec, ForgeCatalog catalog) => [
      for (final s in catalog.slots)
        if (catalog.part(spec.slots[s.id]) case final p? when p.slot == s.id) p,
    ];

List<(String, String)> _conflictPairs(ForgeSpec spec, ForgeCatalog catalog) {
  final parts = _selectedParts(spec, catalog);
  final ids = {for (final p in parts) p.id};
  final pairs = <String, (String, String)>{};
  for (final p in parts) {
    for (final c in p.conflicts) {
      if (!ids.contains(c)) continue;
      final pair = p.id.compareTo(c) < 0 ? (p.id, c) : (c, p.id);
      pairs['${pair.$1}|${pair.$2}'] = pair;
    }
  }
  return pairs.values.toList();
}

/// `partId` seçilirse mevcut spec'teki hangi parçalarla çakışır?
List<String> forgeConflictsWith(
  ForgeSpec spec,
  ForgeCatalog catalog,
  String partId,
) {
  final part = catalog.part(partId);
  if (part == null) return const [];
  return [
    for (final other in _selectedParts(spec, catalog))
      if (other.slot != part.slot &&
          (part.conflicts.contains(other.id) ||
              other.conflicts.contains(part.id)))
        other.id,
  ];
}

// ── Normalize ────────────────────────────────────────────────────────────────
ForgeSpec forgeNormalize(ForgeSpec spec, ForgeCatalog catalog) {
  final slots = <String, String?>{
    for (final s in catalog.slots)
      s.id: switch (catalog.part(spec.slots[s.id])) {
        final p? when p.slot == s.id => p.id,
        _ => null,
      },
  };
  final palette = <String, String>{
    for (final e in catalog.channels.entries)
      e.key: switch (spec.palette[e.key]) {
        final v?
            when e.value.isVariant && e.value.options.any((o) => o.id == v) =>
          v,
        final v? when !e.value.isVariant && _hex.hasMatch(v) => v.toLowerCase(),
        _ => e.value.defaultColor,
      },
  };
  return ForgeSpec(
    catalog: catalog.ref,
    slots: slots,
    palette: palette,
    seed: spec.seed.isNotEmpty ? spec.seed : 'forge',
  );
}

// ── Renk ─────────────────────────────────────────────────────────────────────
String _mix(String hex, String target, double amount) {
  final n = int.parse(hex.substring(1), radix: 16);
  final t = int.parse(target.substring(1), radix: 16);
  String ch(int shift) {
    final a = (n >> shift) & 255;
    final b = (t >> shift) & 255;
    return (a + (b - a) * amount).round().toRadixString(16).padLeft(2, '0');
  }

  return '#${ch(16)}${ch(8)}${ch(0)}';
}

String _shade(String hex, String? mod) => switch (mod) {
      'dark' => _mix(hex, '#000000', 0.28),
      'deep' => _mix(hex, '#000000', 0.5),
      'light' => _mix(hex, '#ffffff', 0.35),
      _ => hex,
    };

// ── Generator'lar ────────────────────────────────────────────────────────────
// JS'teki GENERATORS ile aynı sırada aynı sayıda rng() çağrısı yapmalı.
const _runes = [
  'M0 -9 L0 9 M0 -9 L6 -3',
  'M-5 -9 L-5 9 M-5 -2 L5 -9 M-5 -2 L5 5',
  'M0 -9 L0 9 M-6 -4 L6 4 M6 -4 L-6 4',
  'M-5 9 L-5 -9 L5 -3 L-5 3',
  'M0 -9 L-6 0 L0 9 L6 0 Z',
  'M-6 -9 L6 9 M6 -9 L-6 9 M-6 0 L6 0',
];

String _fx(double v, int digits) => v.toStringAsFixed(digits);

typedef _Generator = String Function(ForgeRng rng, ForgeGenDef p, String color);

final Map<String, _Generator> _generators = {
  'stars': (rng, p, color) {
    final b = StringBuffer();
    final count = (p.param('count') ?? 30).toInt();
    for (var i = 0; i < count; i++) {
      final x = _fx(rng.next() * 512, 1);
      final y = _fx(rng.next() * 330, 1);
      final r = _fx(0.6 + rng.next() * 1.6, 2);
      final o = _fx(0.35 + rng.next() * 0.6, 2);
      b.write('<circle cx="$x" cy="$y" r="$r" fill="$color" opacity="$o"/>');
    }
    return b.toString();
  },
  'embers': (rng, p, color) {
    final b = StringBuffer();
    final count = (p.param('count') ?? 20).toInt();
    for (var i = 0; i < count; i++) {
      final x = _fx(96 + rng.next() * 320, 1);
      final y = _fx(40 + rng.next() * 420, 1);
      final r = _fx(1.5 + rng.next() * 3.5, 2);
      final o = _fx(0.35 + rng.next() * 0.55, 2);
      b.write('<circle cx="$x" cy="$y" r="$r" fill="$color" opacity="$o"/>');
    }
    return b.toString();
  },
  'runes': (rng, p, color) {
    final n = (p.param('count') ?? 8).toInt();
    final radius = (p.param('radius') ?? 210).toDouble();
    final offset = rng.next() * math.pi * 2;
    final b = StringBuffer(
      '<g fill="none" stroke="$color" stroke-width="2.4" stroke-linecap="round" stroke-linejoin="round" opacity="0.85">',
    );
    for (var i = 0; i < n; i++) {
      final a = offset + (i / n) * math.pi * 2;
      final x = _fx(256 + math.cos(a) * radius, 1);
      final y = _fx(280 + math.sin(a) * radius * 0.92, 1);
      final glyph = _runes[(rng.next() * _runes.length).floor()];
      b.write('<path transform="translate($x $y)" d="$glyph"/>');
    }
    b.write('</g>');
    return b.toString();
  },
  'wisp': (rng, p, color) {
    final x = _fx(372 + rng.next() * 48, 1);
    final y = _fx(74 + rng.next() * 60, 1);
    return '<circle cx="$x" cy="$y" r="30" fill="$color" opacity="0.18"/>'
        '<circle cx="$x" cy="$y" r="16" fill="$color" opacity="0.45"/>'
        '<circle cx="$x" cy="$y" r="8" fill="#ffffff" opacity="0.9"/>'
        '<path d="M$x $y q-14 22 -4 44" fill="none" stroke="$color" stroke-width="3" stroke-linecap="round" opacity="0.4"/>';
  },
};

List<String> get generatorNames => _generators.keys.toList();

// ── Render ───────────────────────────────────────────────────────────────────
class ForgeResolvedLayer {
  final ForgePartDef part;
  final ForgeLayerDef layer;
  final int index;
  final String name;
  final int slotIndex;

  const ForgeResolvedLayer(
    this.part,
    this.layer,
    this.index,
    this.name,
    this.slotIndex,
  );
}

/// Çizilecek katmanlar, çizim sırasıyla: önce z, sonra slot sırası, sonra katman sırası.
({ForgeSpec normalized, List<ForgeResolvedLayer> layers}) resolveLayers(
  ForgeSpec spec,
  ForgeCatalog catalog,
) {
  final n = forgeNormalize(spec, catalog);
  final parts = _selectedParts(n, catalog);
  final hidden = {for (final p in parts) ...p.hides};
  final slotIndex = {
    for (var i = 0; i < catalog.slots.length; i++) catalog.slots[i].id: i,
  };
  final layers = <ForgeResolvedLayer>[];
  for (final part in parts) {
    if (hidden.contains(part.slot)) continue;
    for (var li = 0; li < part.layers.length; li++) {
      final layer = part.layers[li];
      final name = layer.name ?? '$li';
      if (hidden.contains('${part.slot}.$name')) continue;
      layers.add(
        ForgeResolvedLayer(part, layer, li, name, slotIndex[part.slot]!),
      );
    }
  }
  // (z, slot, katman) her katman için benzersiz, yani sıralama kararlı olmasa da sonuç tek.
  layers.sort((a, b) {
    final dz = a.layer.z.compareTo(b.layer.z);
    if (dz != 0) return dz;
    final ds = a.slotIndex - b.slotIndex;
    return ds != 0 ? ds : a.index - b.index;
  });
  return (normalized: n, layers: layers);
}

String _fillTokens(String svg, Map<String, String> palette, String uid) =>
    svg.replaceAllMapped(_token, (m) {
      final name = m.group(1)!;
      if (name == 'uid') return uid;
      final c = palette[name];
      if (c == null) return m.group(0)!;
      // Variant değerleri (klasör adı) gölgelenmez, olduğu gibi yazılır.
      return _hex.hasMatch(c) ? _shade(c, m.group(2)) : c;
    });

/// Seçili parçaların `pose` alanları birleşir (bkz. engine/forge.js `poseOf`).
Map<String, num> forgePoseOf(ForgeSpec spec, ForgeCatalog catalog) {
  final pose = <String, num>{};
  for (final p in _selectedParts(forgeNormalize(spec, catalog), catalog)) {
    pose.addAll(p.pose);
  }
  return pose;
}

// JS Math.round ile aynı yuvarlama (yarımları +∞ yönüne) ve aynı sayı yazımı
// (tam sayılarda ".0" yok) — SVG string'leri byte byte aynı kalsın.
num _round1(num v) => (v * 10 + 0.5).floor() / 10;

/// [_round1]'in dışa açık hâli (forge_rig.dart kemik açıları için).
num forgeRound1(num v) => _round1(v);

/// JS sayı yazımı: tam sayılarda ".0" yok (parite özetleri için).
String forgeNumText(num v) => _num(v);

String _num(num v) =>
    v == v.truncate() ? v.truncate().toString() : v.toString();

/// Bir kemiğin SVG dönüşümü (bkz. engine/forge.js `boneTransform`).
String forgeBoneTransform(
  String name,
  Map<String, num> pose,
  Map<String, ForgeBoneDef> bones,
) {
  final b = bones[name];
  if (b == null) return '';
  if (b.parent != null) {
    final pa = pose[b.parent] ?? 0;
    final own =
        pose.containsKey(name) ? pose[name]! : _round1(pa * (b.follow - 1));
    final parts = [
      forgeBoneTransform(b.parent!, pose, bones),
      if (own != 0) 'rotate(${_num(own)} ${_num(b.x)} ${_num(b.y)})',
    ].where((p) => p.isNotEmpty);
    return parts.join(' ');
  }
  final a = pose[name] ?? 0;
  return a != 0 ? 'rotate(${_num(a)} ${_num(b.x)} ${_num(b.y)})' : '';
}

/// spec + katalog → SVG string. [size] verilirse width/height eklenir.
String forgeRender(ForgeSpec spec, ForgeCatalog catalog, {int? size}) {
  final (:normalized, :layers) = resolveLayers(spec, catalog);
  final pose = forgePoseOf(normalized, catalog);
  final body = StringBuffer();
  for (final l in layers) {
    final uid = '${l.part.id}-${l.index}';
    String inner;
    final gen = l.layer.gen;
    if (gen != null) {
      final g = _generators[gen.name];
      final rng = ForgeRng('${normalized.seed}:${l.part.id}:${l.index}');
      final color =
          _shade(normalized.palette[gen.channel] ?? '#ffffff', gen.mod);
      inner = g == null ? '' : g(rng, gen, color);
    } else {
      inner = _fillTokens(l.layer.svg ?? '', normalized.palette, uid);
    }
    final t = l.layer.bone == null
        ? ''
        : forgeBoneTransform(l.layer.bone!, pose, catalog.bones);
    if (t.isNotEmpty) inner = '<g transform="$t">$inner</g>';
    body.write(
      '<g data-slot="${l.part.slot}" data-part="${l.part.id}" data-layer="${l.name}">$inner</g>',
    );
  }
  final sizeAttr = size == null ? '' : ' width="$size" height="$size"';
  return '<svg xmlns="http://www.w3.org/2000/svg" viewBox="0 0 ${catalog.width} ${catalog.height}"$sizeAttr>$body</svg>';
}

// ── Rig Yardımcıları (lib/model/forge_rig.dart için) ──────────────────────────

/// Fills palette and uid tokens in [svg] (exposed for [forgeRenderRig]).
String forgeFillTokens(String svg, Map<String, String> palette, String uid) =>
    _fillTokens(svg, palette, uid);

/// Computes shade modification on a hex color (exposed for [forgeRenderRig]).
String forgeShade(String hex, String? mod) => _shade(hex, mod);

/// Renders a procedural generator layer by name (exposed for [forgeRenderRig]).
String? forgeRenderGenerator(
  String name,
  ForgeRng rng,
  ForgeGenDef p,
  String color,
) =>
    _generators[name]?.call(rng, p, color);

// ── Bilgi fonksiyonları ──────────────────────────────────────────────────────
List<String> forgeChannelsInUse(ForgeSpec spec, ForgeCatalog catalog) {
  final used = <String>{};
  for (final l in resolveLayers(spec, catalog).layers) {
    if (l.layer.gen != null) used.add(l.layer.gen!.channel);
    final svg = l.layer.svg;
    if (svg != null) {
      for (final m in _token.allMatches(svg)) {
        if (m.group(1) != 'uid') used.add(m.group(1)!);
      }
    }
  }
  return [
    for (final c in catalog.channels.keys)
      if (used.contains(c)) c,
  ];
}

/// Kartın nadirliği: parça puanlarının toplamı + en nadir parçanın bir alt kademesi
/// (bkz. engine/forge.js `rarity`).
const _rarityPoints = {
  'common': 0,
  'uncommon': 1,
  'rare': 2,
  'epic': 4,
  'legendary': 8,
};
const _rarityThresholds = [0, 5, 7, 11, 15];

String forgeRarity(ForgeSpec spec, ForgeCatalog catalog) {
  var points = 0;
  var rarest = 0;
  for (final p in _selectedParts(forgeNormalize(spec, catalog), catalog)) {
    points += _rarityPoints[p.rarity] ?? 0;
    rarest = math.max(rarest, forgeRarityOrder.indexOf(p.rarity));
  }
  var tier = 0;
  for (var i = 0; i < _rarityThresholds.length; i++) {
    if (points >= _rarityThresholds[i]) tier = i;
  }
  return forgeRarityOrder[math.max(tier, rarest - 1)];
}

// ── Spec üretimi ─────────────────────────────────────────────────────────────
ForgeSpec forgeEmptySpec(ForgeCatalog catalog, [String seed = 'forge']) =>
    ForgeSpec(
      catalog: catalog.ref,
      slots: {for (final s in catalog.slots) s.id: s.defaultPart},
      palette: {
        for (final e in catalog.channels.entries) e.key: e.value.defaultColor,
      },
      seed: seed,
    );

ForgeSpec forgeApplyPreset(ForgeSpec spec, ForgePresetDef preset) =>
    spec.copyWith(
      slots: {...spec.slots, ...preset.slots},
      palette: {...spec.palette, ...preset.palette},
    );

/// Kilitli olmayan slotları ve paleti seed'e göre doldurur.
/// [locks]: slot id'leri, 'palette' ve/veya 'seed'.
ForgeSpec forgeRandomize(
  ForgeSpec spec,
  ForgeCatalog catalog,
  String seed, [
  Set<String> locks = const {},
]) {
  final rng = ForgeRng(seed);
  T pick<T>(List<T> arr) => arr[(rng.next() * arr.length).floor()];
  final base = forgeNormalize(spec, catalog);
  final slots = <String, String?>{
    for (final s in catalog.slots)
      if (locks.contains(s.id)) s.id: spec.slots[s.id],
  };
  for (final s in catalog.slots) {
    if (locks.contains(s.id)) continue;
    final partial = base.copyWith(slots: slots);
    final options = [
      for (final p in catalog.partsForSlot(s.id))
        if (forgeConflictsWith(partial, catalog, p.id).isEmpty) p.id,
    ];
    // Opsiyonel slotlar ~%30 ihtimalle boş kalır. (JS ile aynı kısa devre: zorunlu
    // slotta ya da seçenek yokken rng çağrılmaz.)
    slots[s.id] = !s.required && (options.isEmpty || rng.next() < 0.3)
        ? null
        : pick(options);
  }
  var palette = base.palette;
  if (!locks.contains('palette')) {
    palette = {
      for (final ch in catalog.channels.keys)
        ch: pick(swatchesFor(catalog, ch)).value,
    };
  }
  return base.copyWith(
    slots: slots,
    palette: palette,
    seed: locks.contains('seed') ? base.seed : seed,
  );
}
