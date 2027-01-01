// Motor — katmanlı karakter rig modeli ve gruplama motoru.
//
// Flutter ve dart:ui bağımlılığı YOKTUR (saf Dart).

import 'forge_engine.dart';
import 'forge_model.dart';

/// Tuval koordinatlarında bir kemiğin pivot noktası (saf Dart).
class ForgePivot {
  final num x;
  final num y;

  const ForgePivot(this.x, this.y);

  double get dx => x.toDouble();
  double get dy => y.toDouble();

  static const zero = ForgePivot(0, 0);

  @override
  bool operator ==(Object other) =>
      identical(this, other) ||
      other is ForgePivot &&
          runtimeType == other.runtimeType &&
          x == other.x &&
          y == other.y;

  @override
  int get hashCode => Object.hash(x, y);

  @override
  String toString() => 'ForgePivot($x, $y)';

  Map<String, dynamic> toJson() => {'x': x, 'y': y};

  factory ForgePivot.fromJson(Map<String, dynamic> j) =>
      ForgePivot(j['x'] as num, j['y'] as num);
}

/// Prosedürel jeneratör katmanlarının parametre bloğu (stars, embers, runes, wisp).
class ForgeRigGenerator {
  /// Jeneratör türü ('stars', 'embers', 'runes', 'wisp').
  final String type;

  /// [type] ile eşanlamlı getter.
  String get name => type;

  /// Deterministik RNG tohum metni ('${spec.seed}:${part.id}:${index}').
  final String seed;

  /// Hesaplanmış gölgeli hex renk.
  final String color;

  /// Parçacık adedi.
  final int count;

  /// Yarıçap (runes, wisp gibi dairesel jeneratörlerde).
  final double radius;

  /// Katalogdaki ham jeneratör parametreleri.
  final Map<String, dynamic> params;

  /// Kaynak slot ('backdrop', 'aura', 'familiar').
  final String slot;

  /// Katman z-indeksi.
  final num z;

  /// Katman rolü ('fx').
  final String role;

  const ForgeRigGenerator({
    required this.type,
    required this.seed,
    required this.color,
    required this.count,
    required this.radius,
    required this.params,
    required this.slot,
    required this.z,
    this.role = 'fx',
  });

  Map<String, dynamic> toJson() => {
        'type': type,
        'seed': seed,
        'color': color,
        'count': count,
        'radius': radius,
        'params': params,
        'slot': slot,
        'z': z,
        'role': role,
      };

  @override
  String toString() =>
      'ForgeRigGenerator(type: $type, seed: $seed, color: $color, count: $count, radius: $radius)';
}

/// Ardışık ve aynı (bone, role) anahtarına sahip katmanların birleşimi.
class ForgeRigGroup {
  /// Hedef kemik adı ('head', 'armL', 'armR', 'itemL', 'itemR') veya statik için null.
  final String? bone;

  /// Rol: 'backdrop' | 'aura' | 'figure' | 'familiar' | 'fx'.
  final String role;

  /// POZSUZ (kemik rotasyonu uygulanmamış) bağımsız geçerli SVG belgesi.
  final String svg;

  /// Kemik pivot noktası. bone null ise ForgePivot.zero.
  final ForgePivot pivot;

  /// Bu gruptaki prosedürel jeneratörler (varsa).
  final List<ForgeRigGenerator> generators;

  /// Bu gruba katkı sağlayan slot kimlikleri.
  final List<String> slots;

  /// Birleştirilen katman sayısı.
  final int layerCount;

  const ForgeRigGroup({
    required this.bone,
    required this.role,
    required this.svg,
    required this.pivot,
    this.generators = const [],
    this.slots = const [],
    this.layerCount = 1,
  });

  /// SVG içeriğinin SHA-256 hash'i (raster önbellek anahtarı için).
  String get svgHash => forgeSha256Hex(svg);

  Map<String, dynamic> toJson() => {
        'bone': bone,
        'role': role,
        'pivot': pivot.toJson(),
        'slots': slots,
        'layerCount': layerCount,
        'generators': [for (final g in generators) g.toJson()],
        'svgHash': svgHash,
      };

  @override
  String toString() =>
      'ForgeRigGroup(bone: $bone, role: $role, layers: $layerCount, slots: $slots, pivot: $pivot)';
}

/// forgeRenderRig çıktısı olan eksiksiz karakter rig yapısı.
class ForgeRig {
  /// Çizim sırasına göre sıralı grup listesi.
  final List<ForgeRigGroup> groups;

  /// Kemik poz açıları haritası (ör. {'armL': 70, 'armR': -48, 'head': -5}).
  final Map<String, num> pose;

  /// Katalogdaki kemik tanımları (pivot, ebeveyn, takip katsayısı).
  final Map<String, ForgeBoneDef> bones;

  /// Karakter nadirlik kademesi ('common'..'legendary').
  final String rarity;

  /// Karakter görsel durumunu belirleyen deterministik hash.
  final String specHash;

  /// Tuval genişliği (ör. 512).
  final int width;

  /// Tuval yüksekliği (ör. 512).
  final int height;

  /// Karakter genelindeki tüm prosedürel jeneratörler.
  final List<ForgeRigGenerator> generators;

  const ForgeRig({
    required this.groups,
    required this.pose,
    required this.bones,
    required this.rarity,
    required this.specHash,
    required this.width,
    required this.height,
    required this.generators,
  });

  /// Belirli bir kemiğe ait grupları filtreler.
  List<ForgeRigGroup> groupsForBone(String bone) =>
      groups.where((g) => g.bone == bone).toList();

  /// Belirli bir role ait grupları filtreler.
  List<ForgeRigGroup> groupsForRole(String role) =>
      groups.where((g) => g.role == role).toList();

  Map<String, dynamic> toJson() => {
        'rarity': rarity,
        'specHash': specHash,
        'width': width,
        'height': height,
        'pose': pose,
        'groups': [for (final g in groups) g.toJson()],
        'generators': [for (final g in generators) g.toJson()],
      };
}

/// Katmanın çizim arketip rolünü (gövde/kemik/fx) belirler.
String forgeLayerRole(ForgeResolvedLayer l) {
  if (l.layer.gen != null) return 'fx';
  return switch (l.part.slot) {
    'backdrop' => 'backdrop',
    'aura' => 'aura',
    'familiar' => 'familiar',
    _ => 'figure',
  };
}

/// spec + catalog → POZSUZ, kemik ve rol bazında gruplanmış [ForgeRig].
ForgeRig forgeRenderRig(ForgeSpec spec, ForgeCatalog catalog) {
  final (:normalized, :layers) = resolveLayers(spec, catalog);
  final pose = forgePoseOf(normalized, catalog);

  final groups = <ForgeRigGroup>[];
  final allGenerators = <ForgeRigGenerator>[];

  List<ForgeResolvedLayer>? currentGroupLayers;
  List<ForgeRigGenerator>? currentGroupGenerators;
  String? currentBone;
  String? currentRole;

  void flushGroup() {
    if (currentGroupLayers == null || currentGroupLayers!.isEmpty) return;

    final groupBody = StringBuffer();
    final groupSlots = <String>[];
    final seenSlots = <String>{};

    for (final l in currentGroupLayers!) {
      if (seenSlots.add(l.part.slot)) {
        groupSlots.add(l.part.slot);
      }
      final uid = '${l.part.id}-${l.index}';
      String inner;
      final gen = l.layer.gen;
      if (gen != null) {
        final rng = ForgeRng('${normalized.seed}:${l.part.id}:${l.index}');
        final color =
            forgeShade(normalized.palette[gen.channel] ?? '#ffffff', gen.mod);
        inner = forgeRenderGenerator(gen.name, rng, gen, color) ?? '';
      } else {
        inner = forgeFillTokens(l.layer.svg ?? '', normalized.palette, uid);
      }
      // POZSUZ: forgeBoneTransform burada kesinlikle UYGULANMAZ.
      // Çizici, pozu kemik pivotu etrafında kendisi uygular.
      groupBody.write(
        '<g data-slot="${l.part.slot}" data-part="${l.part.id}" data-layer="${l.name}">$inner</g>',
      );
    }

    final groupSvg =
        '<svg xmlns="http://www.w3.org/2000/svg" viewBox="0 0 ${catalog.width} ${catalog.height}">$groupBody</svg>';

    final ForgePivot pivot;
    if (currentBone != null && catalog.bones.containsKey(currentBone)) {
      final bDef = catalog.bones[currentBone]!;
      pivot = ForgePivot(bDef.x, bDef.y);
    } else {
      pivot = ForgePivot.zero;
    }

    groups.add(
      ForgeRigGroup(
        bone: currentBone,
        role: currentRole!,
        svg: groupSvg,
        pivot: pivot,
        generators: List.unmodifiable(currentGroupGenerators ?? const []),
        slots: List.unmodifiable(groupSlots),
        layerCount: currentGroupLayers!.length,
      ),
    );

    currentGroupLayers = null;
    currentGroupGenerators = null;
  }

  for (final l in layers) {
    final bone = l.layer.bone;
    final role = forgeLayerRole(l);

    ForgeRigGenerator? rigGen;
    final gen = l.layer.gen;
    if (gen != null) {
      final rngSeed = '${normalized.seed}:${l.part.id}:${l.index}';
      final color =
          forgeShade(normalized.palette[gen.channel] ?? '#ffffff', gen.mod);
      rigGen = ForgeRigGenerator(
        type: gen.name,
        seed: rngSeed,
        color: color,
        count: _resolveGenCount(gen),
        radius: _resolveGenRadius(gen),
        params: Map<String, dynamic>.unmodifiable(gen.params),
        slot: l.part.slot,
        z: l.layer.z,
        role: role,
      );
      allGenerators.add(rigGen);
    }

    if (currentGroupLayers != null &&
        currentBone == bone &&
        currentRole == role) {
      currentGroupLayers!.add(l);
      if (rigGen != null) currentGroupGenerators!.add(rigGen);
    } else {
      flushGroup();
      currentBone = bone;
      currentRole = role;
      currentGroupLayers = [l];
      currentGroupGenerators = rigGen != null ? [rigGen] : [];
    }
  }

  flushGroup();

  return ForgeRig(
    groups: List.unmodifiable(groups),
    pose: Map.unmodifiable(pose),
    bones: Map.unmodifiable(catalog.bones),
    rarity: forgeRarity(normalized, catalog),
    specHash: forgeSpecHash(normalized, catalog),
    width: catalog.width,
    height: catalog.height,
    generators: List.unmodifiable(allGenerators),
  );
}

int _resolveGenCount(ForgeGenDef gen) {
  final explicit = gen.param('count');
  if (explicit != null) return explicit.toInt();
  return switch (gen.name) {
    'stars' => 30,
    'embers' => 20,
    'runes' => 8,
    'wisp' => 1,
    _ => 0,
  };
}

double _resolveGenRadius(ForgeGenDef gen) {
  final explicit = gen.param('radius');
  if (explicit != null) return explicit.toDouble();
  return switch (gen.name) {
    'runes' => 210.0,
    'wisp' => 30.0,
    _ => 0.0,
  };
}

// ── Kemik açıları ve poz geçişi ──────────────────────────────────────────────

/// Katalogdaki HER kemiğin yerel açısı (derece), [forgeBoneTransform] ile aynı
/// mantık: alt kemiğin pozda açısı yoksa `round1(üst açı × (follow − 1))`.
/// Sahnede dünya açısı = üst kemiğin dünya açısı + yerel açı.
/// Anahtarlar sıralı (bkz. engine/forge.js `boneAngles`).
Map<String, num> forgeBoneAngles(
  Map<String, num> pose,
  Map<String, ForgeBoneDef> bones,
) {
  final out = <String, num>{};
  for (final name in bones.keys.toList()..sort()) {
    final b = bones[name]!;
    if (b.parent != null) {
      final pa = pose[b.parent] ?? 0;
      out[name] = pose.containsKey(name)
          ? pose[name]!
          : forgeRound1(pa * (b.follow - 1));
    } else {
      out[name] = pose[name] ?? 0;
    }
  }
  return out;
}

/// İki poz arasında doğrusal geçiş; [t] [0,1]'e kırpılır, eksik kemik 0.
/// t=0'da [a]'nın, t=1'de [b]'nin değerleri aynen döner. Ease çağıranın işi.
Map<String, num> forgeLerpPose(
  Map<String, num> a,
  Map<String, num> b,
  double t,
) {
  final k = t.clamp(0.0, 1.0);
  final names = {...a.keys, ...b.keys}.toList()..sort();
  return {
    for (final name in names)
      name: k == 0
          ? (a[name] ?? 0)
          : k == 1
              ? (b[name] ?? 0)
              : (a[name] ?? 0) + ((b[name] ?? 0) - (a[name] ?? 0)) * k,
  };
}

/// JS `rigDigest` ile byte byte aynı özet (golden parite testi).
String forgeRigDigest(ForgeRig rig) {
  const n = forgeNumText;
  final poseKeys = rig.pose.keys.toList()..sort();
  final lines = <String>[
    'rarity=${rig.rarity} hash=${rig.specHash} size=${rig.width}x${rig.height}',
    'pose=${poseKeys.map((k) => '$k:${n(rig.pose[k]!)}').join(',')}',
    for (final g in rig.groups)
      'g ${g.bone ?? '-'} ${g.role} ${n(g.pivot.x)},${n(g.pivot.y)} '
          '[${g.slots.join(',')}] ${g.layerCount} ${g.svgHash}',
    for (final x in rig.generators)
      'x ${x.type} ${x.seed} ${x.color} ${x.count} ${n(x.radius)} ${x.slot} '
          '${n(x.z)} ${x.role}',
  ];
  return lines.join('\n');
}
