// Katalog ve spec modelleri. JSON alan adları JS motoru ve katalog dosyasıyla
// birebir aynı; katalog dosyası iki taraf için tek kaynak.

const forgeSpecSchema = 'forge-spec/v1';

final _hexValue = RegExp(r'^#[0-9a-f]{6}$', caseSensitive: false);

const forgeRarityOrder = ['common', 'uncommon', 'rare', 'epic', 'legendary'];

/// Variant kanalın bir seçeneği: [id] dosya yolundaki klasör adı, [color] UI'da
/// gösterilen ton, [words] tariflerde bu seçeneği seçtiren kelimeler.
class ForgeChannelOption {
  final String id;
  final String color;
  final List<String> words;

  const ForgeChannelOption(this.id, this.color, this.words);

  factory ForgeChannelOption.fromJson(Map<String, dynamic> j) =>
      ForgeChannelOption(
        j['id'] as String,
        j['color'] as String,
        List<String>.from((j['words'] ?? const []) as List),
      );
}

/// Renk kanalı. Boya kanalı: değer #rrggbb, SVG'yi boyar. Variant kanal
/// (`kind: "variant"`): değer [options] içinden bir id, dosya seçer.
class ForgeChannelDef {
  final String id;
  final String label;
  final String defaultColor;
  final List<String> swatches;
  final bool isVariant;
  final List<ForgeChannelOption> options;

  const ForgeChannelDef(
    this.id,
    this.label,
    this.defaultColor,
    this.swatches, {
    this.isVariant = false,
    this.options = const [],
  });

  factory ForgeChannelDef.fromJson(String id, Map<String, dynamic> j) =>
      ForgeChannelDef(
        id,
        j['label'] as String,
        j['default'] as String,
        List<String>.from((j['swatches'] ?? const []) as List),
        isVariant: j['kind'] == 'variant',
        options: [
          for (final o in (j['options'] ?? const []) as List)
            ForgeChannelOption.fromJson(o as Map<String, dynamic>),
        ],
      );
}

class ForgeSlotDef {
  final String id;
  final String label;
  final bool required;
  final String? defaultPart;
  final List<String> tags;

  /// Editördeki küçük önizlemelerin yakınlaşacağı bölge (SVG viewBox, "x y w h").
  final String? focus;

  const ForgeSlotDef(
    this.id,
    this.label,
    this.required,
    this.defaultPart,
    this.tags, [
    this.focus,
  ]);

  factory ForgeSlotDef.fromJson(Map<String, dynamic> j) => ForgeSlotDef(
        j['id'] as String,
        j['label'] as String,
        j['required'] == true,
        j['default'] as String?,
        List<String>.from((j['tags'] ?? const []) as List),
        j['focus'] as String?,
      );
}

class ForgeGenDef {
  final String name;
  final String channel;
  final String? mod;
  final Map<String, dynamic> params;

  const ForgeGenDef(this.name, this.channel, this.mod, this.params);

  factory ForgeGenDef.fromJson(Map<String, dynamic> j) => ForgeGenDef(
        j['name'] as String,
        j['channel'] as String,
        j['mod'] as String?,
        j,
      );

  num? param(String key) => params[key] as num?;
}

class ForgeLayerDef {
  final num z;
  final String? name;
  final String? svg;
  final ForgeGenDef? gen;

  /// Pozda dönen kemik (armL, armR, head...); null ise katman sabit.
  final String? bone;

  const ForgeLayerDef(this.z, this.name, this.svg, this.gen, [this.bone]);

  factory ForgeLayerDef.fromJson(Map<String, dynamic> j) => ForgeLayerDef(
        j['z'] as num,
        j['name'] as String?,
        j['svg'] as String?,
        j['gen'] == null
            ? null
            : ForgeGenDef.fromJson(j['gen'] as Map<String, dynamic>),
        j['bone'] as String?,
      );
}

class ForgePartDef {
  final String id;
  final String slot;
  final String label;
  final String rarity;
  final List<String> tags;
  final List<String> hides;
  final List<String> conflicts;
  final List<ForgeLayerDef> layers;

  /// Poz parçalarında: kemik → derece (ör. {'armR': -40, 'head': 4}).
  final Map<String, num> pose;

  const ForgePartDef(
    this.id,
    this.slot,
    this.label,
    this.rarity,
    this.tags,
    this.hides,
    this.conflicts,
    this.layers, [
    this.pose = const {},
  ]);

  factory ForgePartDef.fromJson(Map<String, dynamic> j) => ForgePartDef(
        j['id'] as String,
        j['slot'] as String,
        j['label'] as String,
        (j['rarity'] ?? 'common') as String,
        List<String>.from((j['tags'] ?? const []) as List),
        List<String>.from((j['hides'] ?? const []) as List),
        List<String>.from((j['conflicts'] ?? const []) as List),
        [
          for (final l in j['layers'] as List)
            ForgeLayerDef.fromJson(l as Map<String, dynamic>),
        ],
        Map<String, num>.from((j['pose'] ?? const {}) as Map),
      );
}

/// Pozda dönen bir kemiğin pivot noktası (katalog tuvalinde).
class ForgeBoneDef {
  final num x;
  final num y;

  /// Alt kemikse üst kemik (ör. eldeki eşya → kol) ve onu ne kadar takip ettiği.
  final String? parent;
  final num follow;

  const ForgeBoneDef(this.x, this.y, {this.parent, this.follow = 1});
}

class ForgePresetDef {
  final String id;
  final String label;
  final List<String> tags;
  final Map<String, String?> slots;
  final Map<String, String> palette;

  const ForgePresetDef(
    this.id,
    this.label,
    this.tags,
    this.slots,
    this.palette,
  );

  factory ForgePresetDef.fromJson(Map<String, dynamic> j) => ForgePresetDef(
        j['id'] as String,
        j['label'] as String,
        List<String>.from((j['tags'] ?? const []) as List),
        Map<String, String?>.from((j['slots'] ?? const {}) as Map),
        Map<String, String>.from((j['palette'] ?? const {}) as Map),
      );
}

class ForgeCatalog {
  final String id;
  final int version;
  final String label;
  final int width;
  final int height;
  // Sıra önemli: katalog dosyasındaki sıra korunur (LinkedHashMap).
  final Map<String, ForgeChannelDef> channels;
  final List<ForgeSlotDef> slots;
  final List<ForgePartDef> parts;
  final List<ForgePresetDef> presets;
  final Map<String, String> colorWords;
  final Map<String, List<String>> channelWords;

  /// Tarifte kanalı belirtilmemiş renklerin gideceği iki kanal, sırayla.
  final List<String> colorDefaults;

  /// Poz kemikleri ve pivotları (yoksa boş: katalog pozsuz).
  final Map<String, ForgeBoneDef> bones;
  final Map<String, ForgePartDef> _byId;

  ForgeCatalog._(
    this.id,
    this.version,
    this.label,
    this.width,
    this.height,
    this.channels,
    this.slots,
    this.parts,
    this.presets,
    this.colorWords,
    this.channelWords,
    this.colorDefaults,
    this.bones,
  ) : _byId = {for (final p in parts) p.id: p};

  factory ForgeCatalog.fromJson(Map<String, dynamic> j) {
    final canvas = j['canvas'] as Map<String, dynamic>;
    final channels = <String, ForgeChannelDef>{
      for (final e in (j['channels'] as Map<String, dynamic>).entries)
        e.key: ForgeChannelDef.fromJson(e.key, e.value as Map<String, dynamic>),
    };
    return ForgeCatalog._(
      j['id'] as String,
      j['version'] as int,
      (j['label'] ?? j['id']) as String,
      canvas['w'] as int,
      canvas['h'] as int,
      channels,
      [
        for (final s in j['slots'] as List)
          ForgeSlotDef.fromJson(s as Map<String, dynamic>),
      ],
      [
        for (final p in j['parts'] as List)
          ForgePartDef.fromJson(p as Map<String, dynamic>),
      ],
      [
        for (final p in (j['presets'] ?? const []) as List)
          ForgePresetDef.fromJson(p as Map<String, dynamic>),
      ],
      Map<String, String>.from((j['colorWords'] ?? const {}) as Map),
      {
        for (final e
            in ((j['channelWords'] ?? const {}) as Map<String, dynamic>)
                .entries)
          e.key: List<String>.from(e.value as List),
      },
      List<String>.from(
        (j['colorDefaults'] ?? const ['primary', 'secondary']) as List,
      ),
      {
        for (final e in ((j['bones'] ?? const <String, dynamic>{})
                as Map<String, dynamic>)
            .entries)
          e.key: ForgeBoneDef(
            (e.value as Map)['x'] as num,
            (e.value as Map)['y'] as num,
            parent: (e.value as Map)['parent'] as String?,
            follow: ((e.value as Map)['follow'] ?? 1) as num,
          ),
      },
    );
  }

  String get ref => '$id@$version';

  ForgePartDef? part(String? id) => id == null ? null : _byId[id];

  ForgeSlotDef? slot(String id) {
    for (final s in slots) {
      if (s.id == id) return s;
    }
    return null;
  }

  List<ForgePartDef> partsForSlot(String slotId) => [
        for (final p in parts)
          if (p.slot == slotId) p,
      ];
}

/// Bir karakter. Değişmez; her düzenleme yeni bir spec döner.
class ForgeSpec {
  final String schema;
  final String catalog;
  final Map<String, String?> slots;
  final Map<String, String> palette;
  final String seed;

  const ForgeSpec({
    this.schema = forgeSpecSchema,
    required this.catalog,
    required this.slots,
    required this.palette,
    required this.seed,
  });

  /// Dış dünyadan gelen JSON. Tip hatalı alanlar atlanır; kurallar `forgeValidate` ile denetlenir.
  factory ForgeSpec.fromJson(Map<String, dynamic> j) {
    final slots = <String, String?>{};
    final rawSlots = j['slots'];
    if (rawSlots is Map) {
      rawSlots.forEach((k, v) {
        if (k is String && (v == null || v is String)) slots[k] = v as String?;
      });
    }
    final palette = <String, String>{};
    final rawPalette = j['palette'];
    if (rawPalette is Map) {
      // String olmayan değerler de tutulur ki forgeValidate onları `color` hatası olarak raporlasın.
      rawPalette.forEach((k, v) {
        if (k is String) palette[k] = v is String ? v : '$v';
      });
    }
    return ForgeSpec(
      schema: j['schema'] is String ? j['schema'] as String : '',
      catalog: j['catalog'] is String ? j['catalog'] as String : '',
      slots: slots,
      palette: palette,
      seed: j['seed'] is String ? j['seed'] as String : '',
    );
  }

  Map<String, dynamic> toJson() => {
        'schema': schema,
        'catalog': catalog,
        'slots': Map<String, String?>.of(slots),
        'palette': Map<String, String>.of(palette),
        'seed': seed,
      };

  ForgeSpec copyWith({
    Map<String, String?>? slots,
    Map<String, String>? palette,
    String? seed,
  }) =>
      ForgeSpec(
        schema: schema,
        catalog: catalog,
        slots: slots ?? this.slots,
        palette: palette ?? this.palette,
        seed: seed ?? this.seed,
      );

  ForgeSpec withPart(String slotId, String? partId) =>
      copyWith(slots: {...slots, slotId: partId});

  /// [value]: boya kanalında #rrggbb, variant kanalda seçenek id'si.
  ForgeSpec withColor(String channel, String value) => copyWith(
        palette: {
          ...palette,
          channel: _hexValue.hasMatch(value) ? value.toLowerCase() : value,
        },
      );
}

class ForgeValidationError {
  final String code;
  final String path;
  final String msg;

  const ForgeValidationError(this.code, this.path, this.msg);

  @override
  String toString() => '$code@$path: $msg';
}
