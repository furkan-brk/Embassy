// AI agent → karakter — engine/agents.js'in birebir Dart portu.
//
// Saf ve deterministik: aynı agent her zaman aynı karakteri alır (seed = agent
// id). RNG çağrılarının sırası ve sayısı JS ile aynı olmalı; değişiklikler
// test/golden_test.dart'taki agent fikstürleriyle doğrulanır.

import 'forge_ai.dart';
import 'forge_engine.dart';
import 'forge_model.dart';

/// Karakter üretmek için gereken agent alanları (Agent Tale'deki Agent kaydının alt kümesi).
class ForgeAgent {
  final String id;
  final String name;
  final String? description;
  final String? category;
  final List<String> tags;
  final List<String> capabilities;
  final String? accentColor;

  const ForgeAgent({
    required this.id,
    required this.name,
    this.description,
    this.category,
    this.tags = const [],
    this.capabilities = const [],
    this.accentColor,
  });

  factory ForgeAgent.fromJson(Map<String, dynamic> j) => ForgeAgent(
        id: '${j['id'] ?? j['name']}',
        name: (j['name'] ?? '') as String,
        description: j['description'] as String?,
        category: j['category'] as String?,
        tags: [for (final t in (j['tags'] ?? const []) as List) '$t'],
        capabilities: [
          for (final t in (j['capabilities'] ?? const []) as List) '$t',
        ],
        accentColor: j['accentColor'] as String?,
      );
}

/// characterForAgent sonucu: karakter, seçilen rol ve rol eşleşme puanı.
typedef ForgeAgentCharacter = ({
  ForgeSpec spec,
  String role,
  String roleLabel,
  num confidence
});

const _categoryRoles = {
  'design': ['artist', 'bard', 'artist'],
  'dev': ['artificer', 'automaton', 'artificer'],
  'qa': ['rogue', 'guardian', 'scholar'],
  'utility': ['herald', 'scholar', 'sage', 'merchant', 'wizard'],
};

// Sıra önemli (JS'teki Object.entries sırası).
const _optional = [
  ('beard', 0.28),
  ('accessory', 0.22),
  ('familiar', 0.3),
  ('aura', 0.25),
  ('cape', 0.25),
  ('offhand', 0.4),
];

const _skinOrc = ['#8fae6a', '#6e8f5a', '#7d9c5e'];
const _skinDefault = [
  '#f6d8bf',
  '#eab792',
  '#d39a6c',
  '#a86c45',
  '#7a4a2e',
  '#5a3622',
];
const _hairNatural = [
  '#2b1d14',
  '#5a3a22',
  '#a0612e',
  '#d9b26a',
  '#e8e4da',
  '#7a2e2e',
  '#8a8f98',
];
const _trim = ['#c9a227', '#b8b8c0', '#b06a3a', '#e8e0c8'];
const _bodies = [('body_human', 0.62), ('body_elf', 0.24), ('body_orc', 0.14)];

const _rolePoses = {
  'wizard': ['pose_cast', 'pose_raise'],
  'guardian': ['pose_ready', 'pose_stand'],
  'scholar': ['pose_think', 'pose_present'],
  'bard': ['pose_welcome', 'pose_relaxed'],
  'merchant': ['pose_present', 'pose_relaxed'],
  'ranger': ['pose_ready', 'pose_raise'],
  'artificer': ['pose_raise', 'pose_present'],
  'automaton': ['pose_present', 'pose_stand'],
  'healer': ['pose_welcome', 'pose_cast'],
  'artist': ['pose_present', 'pose_relaxed'],
  'sage': ['pose_think', 'pose_relaxed'],
  'rogue': ['pose_ready', 'pose_relaxed'],
  'noble': ['pose_welcome', 'pose_raise'],
  'alchemist': ['pose_raise', 'pose_think'],
  'herald': ['pose_welcome', 'pose_present'],
  'druid': ['pose_cast', 'pose_welcome'],
  'ninja': ['pose_ready', 'pose_raise'],
  'pirate': ['pose_raise', 'pose_ready'],
};

final _hex = RegExp(r'^#[0-9a-f]{6}$', caseSensitive: false);
final _split = RegExp(r'[^a-z0-9]+');

String forgeAgentText(ForgeAgent a) => [
      a.name,
      if (a.description != null && a.description!.isNotEmpty) a.description!,
      ...a.tags,
      ...a.capabilities,
      if (a.category != null && a.category!.isNotEmpty) a.category!,
    ].where((s) => s.isNotEmpty).join(' ');

/// Seed sınırı 64 karakter; uzun id'ler kısaltılıp FNV-1a hash'i eklenir.
String forgeAgentSeed(ForgeAgent a) {
  final id = a.id;
  if (id.length <= 58) return 'agent:$id';
  var h = 2166136261;
  for (final u in id.codeUnits) {
    h = (h ^ u) & 0xFFFFFFFF;
    h = _imul(h, 16777619);
  }
  return 'agent:${id.substring(0, 40)}:${h.toRadixString(16).padLeft(8, '0')}';
}

int _imul(int a, int b) {
  a &= 0xFFFFFFFF;
  b &= 0xFFFFFFFF;
  final ah = a >>> 16, al = a & 0xFFFF;
  final bh = b >>> 16, bl = b & 0xFFFF;
  return (al * bl + (((ah * bl + al * bh) & 0xFFFF) << 16)) & 0xFFFFFFFF;
}

({ForgePresetDef preset, num score}) _pickRole(
  ForgeAgent a,
  ForgeCatalog catalog,
  double Function() rng,
) {
  final tokens = [
    for (final t in forgeFold(forgeAgentText(a)).split(_split))
      if (t.isNotEmpty) t,
  ];
  final favored = (_categoryRoles[a.category] ?? const <String>[]).toSet();
  ForgePresetDef? best;
  num bestScore = 0;
  for (final p in catalog.presets) {
    num s = 0;
    for (final tag in p.tags) {
      if (tokens
          .any((t) => t == tag || (tag.length >= 3 && t.startsWith(tag)))) {
        s++;
      }
    }
    if (s > 0 && favored.contains(p.id)) s += 0.5;
    if (s > bestScore) {
      best = p;
      bestScore = s;
    }
  }
  if (best != null) return (preset: best, score: bestScore);
  final pool = _categoryRoles[a.category] ?? _categoryRoles['utility']!;
  final id = pool[(rng() * pool.length).floor()];
  final preset = catalog.presets
      .firstWhere((p) => p.id == id, orElse: () => catalog.presets.first);
  return (preset: preset, score: 0);
}

ForgeAgentCharacter forgeCharacterForAgent(
  ForgeAgent agent,
  ForgeCatalog catalog,
) {
  final seed = forgeAgentSeed(agent);
  final r = ForgeRng(seed);
  double rng() => r.next();
  T pick<T>(List<T> arr) => arr[(rng() * arr.length).floor()];
  final (:preset, :score) = _pickRole(agent, catalog, rng);
  List<String> idsFor(String slot) =>
      [for (final p in catalog.partsForSlot(slot)) p.id];

  // 1) Kozmetik temel.
  var spec = forgeEmptySpec(catalog, seed);
  final slots = Map<String, String?>.of(spec.slots);
  slots['body'] = () {
    var x = rng();
    for (final (v, w) in _bodies) {
      if ((x -= w) <= 0) return v;
    }
    return _bodies.last.$1;
  }();
  for (final slot in ['face', 'hair', 'outfit', 'headwear', 'held']) {
    slots[slot] = pick(idsFor(slot));
  }
  for (final (slot, prob) in _optional) {
    final options = idsFor(slot);
    slots[slot] = rng() < prob ? pick(options) : null;
  }
  slots['backdrop'] = pick(idsFor('backdrop'));
  if (rng() < 0.12) slots['hair'] = null;

  final palette = <String, String>{};
  for (final ch in catalog.channels.keys) {
    palette[ch] = pick(swatchesFor(catalog, ch)).value;
  }
  palette['skin'] = pick(slots['body'] == 'body_orc' ? _skinOrc : _skinDefault);
  if (rng() < 0.85) palette['hair'] = pick(_hairNatural);
  palette['trim'] = pick(_trim);
  spec = spec.copyWith(slots: slots, palette: palette);

  // 2) Rol.
  final keepRandom = {'hair', 'face', 'beard'};
  if (preset.slots['body'] != 'body_automaton') keepRandom.add('body');
  final roleSlots = <String, String?>{};
  for (final e in preset.slots.entries) {
    if (keepRandom.contains(e.key) && rng() < 0.6) continue;
    roleSlots[e.key] = e.value;
  }
  final swap =
      pick(['offhand', 'headwear', 'familiar', 'backdrop', 'accessory']);
  if (rng() < 0.45) roleSlots.remove(swap);
  final rolePalette = <String, String>{};
  for (final e in preset.palette.entries) {
    if (e.key != 'hair' && rng() < 0.5) rolePalette[e.key] = e.value;
  }
  spec = spec.copyWith(
    slots: {...spec.slots, ...roleSlots},
    palette: {...spec.palette, ...rolePalette},
  );

  // 3) Metindeki doğrudan eşleşmeler.
  final direct =
      forgeSuggestFromText(forgeAgentText(agent), catalog, spec, false, 2).spec;
  spec = direct.copyWith(seed: seed);

  // Poz.
  final poses = idsFor('pose');
  if (poses.isNotEmpty) {
    final fav = [
      for (final id in _rolePoses[preset.id] ?? const <String>[])
        if (poses.contains(id)) id,
    ];
    final pose = fav.isNotEmpty && rng() < 0.6 ? pick(fav) : pick(poses);
    spec = spec.withPart('pose', pose);
  }

  // 4) Kart rengi parıltıya.
  final accent = agent.accentColor;
  if (accent != null && _hex.hasMatch(accent)) {
    spec =
        spec.copyWith(palette: {...spec.palette, 'glow': accent.toLowerCase()});
  }
  if (spec.slots['body'] == 'body_orc' &&
      !_skinOrc.contains(spec.palette['skin'])) {
    spec = spec.copyWith(palette: {...spec.palette, 'skin': pick(_skinOrc)});
  }

  spec = forgeRepairConflicts(spec, catalog);
  for (final slot in catalog.slots) {
    final id = spec.slots[slot.id];
    if (id != null && forgeConflictsWith(spec, catalog, id).isNotEmpty) {
      spec = spec.withPart(slot.id, slot.required ? slot.defaultPart : null);
    }
  }
  return (
    spec: forgeNormalize(spec, catalog),
    role: preset.id,
    roleLabel: preset.label,
    confidence: score
  );
}
