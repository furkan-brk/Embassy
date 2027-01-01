// Forge ↔ AI köprüsü — engine/ai.js'in birebir Dart portu.
//
// suggestFromText: AI'sız, kural tabanlı eşleştirici (LLM yokken fallback).
// buildLlmPrompt / parseLlmResponse: gerçek bir LLM'e gidecek prompt ve dönen
// JSON'un doğrulanıp onarılması. AI görsel üretmez; sadece id ve renk seçer.

import 'dart:convert';

import 'forge_engine.dart';
import 'forge_model.dart';

/// Türkçe karakterleri sadeleştirip küçük harfe çevirir: "Büyücü" → "buyucu".
/// JS'teki toLocaleLowerCase('tr') + aynı harf tablosuyla eşdeğer.
String forgeFold(String text) => text
    .replaceAll('İ', 'i')
    .replaceAll('I', 'ı')
    .toLowerCase()
    .replaceAll('ı', 'i')
    .replaceAll('ş', 's')
    .replaceAll('ğ', 'g')
    .replaceAll('ü', 'u')
    .replaceAll('ö', 'o')
    .replaceAll('ç', 'c')
    .replaceAll('â', 'a')
    .replaceAll('î', 'i')
    .replaceAll('û', 'u');

final _split = RegExp(r'[^a-z0-9]+');

List<String> _tokenize(String text) => [
      for (final t in forgeFold(text).split(_split))
        if (t.isNotEmpty) t,
    ];

bool _matches(String token, String tag) {
  final t = forgeFold(tag);
  if (token == t) return true;
  return t.length >= 3 && token.length > t.length && token.startsWith(t);
}

int _score(List<String> tokens, List<String> tags) {
  var s = 0;
  for (final tag in tags) {
    if (tokens.any((tok) => _matches(tok, tag))) s++;
  }
  return s;
}

/// Öneride neyin neden seçildiği (UI'da çip olarak gösterilir).
class ForgeSuggestMatch {
  final String kind; // preset | part | clear | color
  final String? id;
  final String? slot;
  final String? label;
  final String? channel;
  final String? hex;
  final String? word;

  const ForgeSuggestMatch(
    this.kind, {
    this.id,
    this.slot,
    this.label,
    this.channel,
    this.hex,
    this.word,
  });

  Map<String, dynamic> toJson() => {
        'kind': kind,
        if (id != null) 'id': id,
        if (slot != null) 'slot': slot,
        if (label != null) 'label': label,
        if (channel != null) 'channel': channel,
        if (hex != null) 'hex': hex,
        if (word != null) 'word': word,
      };
}

/// [usePresets]: false ise rol preseti uygulanmaz (agent eşlemesi rolü kendisi seçer).
/// [minPartScore]: bir parçanın seçilmesi için gereken en az etiket eşleşmesi.
({ForgeSpec spec, List<ForgeSuggestMatch> matched}) forgeSuggestFromText(
  String text,
  ForgeCatalog catalog, [
  ForgeSpec? baseSpec,
  bool usePresets = true,
  int minPartScore = 1,
]) {
  final tokens = _tokenize(text);
  final matched = <ForgeSuggestMatch>[];
  var spec = baseSpec != null
      ? forgeNormalize(baseSpec, catalog)
      : forgeEmptySpec(catalog);

  // 1) En iyi eşleşen preset (rol ailesi).
  ForgePresetDef? bestPreset;
  var bestScore = 0;
  for (final preset
      in usePresets ? catalog.presets : const <ForgePresetDef>[]) {
    final s = _score(tokens, preset.tags);
    if (s > bestScore) {
      bestPreset = preset;
      bestScore = s;
    }
  }
  if (bestPreset != null) {
    spec = forgeApplyPreset(spec, bestPreset);
    matched.add(
      ForgeSuggestMatch('preset', id: bestPreset.id, label: bestPreset.label),
    );
  }

  // 2) Olumsuzlar: "pelerin yok", "şapka olmasın", "pelerinsiz".
  final negated = <String>{};
  final negSuffix = RegExp(r'(siz|suz)$');
  for (var i = 0; i < tokens.length; i++) {
    final tok = tokens[i];
    if (const ['yok', 'olmasin', 'istemiyorum', 'without'].contains(tok) &&
        i > 0) {
      negated.add(tokens[i - 1]);
    }
    if (tok.length > 5 && negSuffix.hasMatch(tok)) negated.add(tok);
  }

  // 3) Slot slot doğrudan parça eşleşmesi.
  for (final slot in catalog.slots) {
    ForgePartDef? best;
    var bestS = 0;
    for (final part in catalog.partsForSlot(slot.id)) {
      final s = _score(tokens, part.tags);
      if (s > bestS) {
        best = part;
        bestS = s;
      }
    }
    if (best != null &&
        bestS >= minPartScore &&
        !tokens.any(
          (t) =>
              negated.contains(t) && best!.tags.any((tag) => _matches(t, tag)),
        )) {
      spec = spec.withPart(slot.id, best.id);
      matched.add(
        ForgeSuggestMatch(
          'part',
          slot: slot.id,
          id: best.id,
          label: best.label,
        ),
      );
    }
    final current = catalog.part(spec.slots[slot.id]);
    final clearTags = [...slot.tags, ...?current?.tags];
    if (!slot.required &&
        tokens.any(
          (t) =>
              negated.contains(t) && clearTags.any((tag) => _matches(t, tag)),
        )) {
      spec = spec.withPart(slot.id, null);
      matched.add(ForgeSuggestMatch('clear', slot: slot.id, label: slot.label));
    }
  }

  // 4) Renk kelimeleri; yanındaki kelimeye göre kanal ("kızıl saç" → hair).
  // Variant kanallarda önce seçeneğin kendi adları ("mavi" → blue), yoksa en yakın ton.
  ForgeChannelOption? optionFor(ForgeChannelDef def, String tok) {
    for (final o in def.options) {
      if (o.words.any((w) => _matches(tok, w))) return o;
    }
    return null;
  }

  final variantDefs = [
    for (final d in catalog.channels.values)
      if (d.isVariant) d,
  ];
  final assigned = <String>{};
  for (var i = 0; i < tokens.length; i++) {
    final tok = tokens[i];
    String? hex;
    for (final e in catalog.colorWords.entries) {
      if (_matches(tok, e.key)) {
        hex = e.value;
        break;
      }
    }
    if (hex == null && !variantDefs.any((d) => optionFor(d, tok) != null)) {
      continue;
    }
    String? channel;
    for (final j in [i + 1, i - 1, i + 2, i - 2]) {
      if (j < 0 || j >= tokens.length) continue;
      final near = tokens[j];
      for (final e in catalog.channelWords.entries) {
        if (e.value.any((w) => _matches(near, w))) {
          channel = e.key;
          break;
        }
      }
      if (channel != null) break;
    }
    // Kanal belirtilmemişse katalogun varsayılan sırası (medieval: ana renk, sonra pelerin).
    final first = catalog.colorDefaults[0], second = catalog.colorDefaults[1];
    channel ??= assigned.contains(first) ? second : first;
    final def = catalog.channels[channel];
    if (def == null || assigned.contains(channel)) continue;
    final option = def.isVariant ? optionFor(def, tok) : null;
    final value = option?.id ??
        (hex != null ? forgeColorToChannelValue(catalog, channel, hex) : null);
    if (value == null) continue;
    assigned.add(channel);
    spec = spec.copyWith(palette: {...spec.palette, channel: value});
    matched.add(
      ForgeSuggestMatch(
        'color',
        channel: channel,
        hex: option?.color ?? hex,
        word: tok,
      ),
    );
  }

  return (spec: forgeRepairConflicts(spec, catalog), matched: matched);
}

/// Çakışan çift kalırsa katalog sırasında daha geride olan parçayı düşürür.
ForgeSpec forgeRepairConflicts(ForgeSpec spec, ForgeCatalog catalog) {
  var out = spec;
  for (final slot in catalog.slots.reversed) {
    final id = out.slots[slot.id];
    if (id != null && forgeConflictsWith(out, catalog, id).isNotEmpty) {
      out = out.withPart(slot.id, slot.required ? slot.defaultPart : null);
    }
  }
  return out;
}

// ── LLM entegrasyonu ─────────────────────────────────────────────────────────
String forgeCatalogDigest(ForgeCatalog catalog) {
  final lines = <String>[];
  for (final slot in catalog.slots) {
    final parts = catalog
        .partsForSlot(slot.id)
        .map((p) => '${p.id} (${p.tags.take(4).join(', ')})')
        .join('; ');
    lines.add(
      '${slot.id}${slot.required ? '' : ' [boş bırakılabilir: null]'}: $parts',
    );
  }
  for (final e in catalog.channels.entries) {
    lines.add(
      e.value.isVariant
          ? 'palette.${e.key}: şunlardan biri: ${e.value.options.map((o) => o.id).join(', ')}'
          : 'palette.${e.key}: #rrggbb',
    );
  }
  return lines.join('\n');
}

({String system, String user}) forgeBuildLlmPrompt(
  ForgeCatalog catalog,
  ForgeSpec currentSpec,
  String request,
) {
  final system =
      'You are the character director for an RPG-style character creator. '
      'You never draw images. You only choose part ids from the catalog below and colors. '
      'Return ONLY compact JSON of the form {"slots":{...},"palette":{...}} containing just the fields you change. '
      'Use only ids listed in the catalog; use null to empty an optional slot; palette values follow the catalog.\n\n'
      'CATALOG\n${forgeCatalogDigest(catalog)}';
  final user = 'Current character:\n'
      '${jsonEncode({
        'slots': currentSpec.slots,
        'palette': currentSpec.palette,
      })}'
      '\n\nRequest: $request';
  return (system: system, user: user);
}

final _hexColor = RegExp(r'^#[0-9a-f]{6}$', caseSensitive: false);

/// LLM çıktısını (diff) mevcut spec'e uygular; geçersiz alanlar atılır.
({ForgeSpec spec, List<String> dropped, bool ok}) forgeParseLlmResponse(
  String text,
  ForgeCatalog catalog,
  ForgeSpec currentSpec,
) {
  final dropped = <String>[];
  Map<String, dynamic> diff;
  try {
    final start = text.indexOf('{');
    final end = text.lastIndexOf('}');
    diff = jsonDecode(text.substring(start, end + 1)) as Map<String, dynamic>;
  } catch (_) {
    return (spec: currentSpec, dropped: ['yanıt JSON değil'], ok: false);
  }
  final n = forgeNormalize(currentSpec, catalog);
  final slots = Map<String, String?>.of(n.slots);
  final palette = Map<String, String>.of(n.palette);

  final diffSlots = diff['slots'];
  if (diffSlots is Map) {
    for (final e in diffSlots.entries) {
      final slotId = e.key as String;
      final partId = e.value;
      final slot = catalog.slot(slotId);
      if (slot == null) {
        dropped.add('bilinmeyen slot $slotId');
        continue;
      }
      if (partId == null && !slot.required) {
        slots[slotId] = null;
        continue;
      }
      final part = partId is String ? catalog.part(partId) : null;
      if (part == null || part.slot != slotId) {
        dropped.add('geçersiz parça $slotId=$partId');
        continue;
      }
      slots[slotId] = part.id;
    }
  }
  final diffPalette = diff['palette'];
  if (diffPalette is Map) {
    for (final e in diffPalette.entries) {
      final ch = e.key as String;
      final value = e.value;
      final def = catalog.channels[ch];
      if (def != null &&
          def.isVariant &&
          def.options.any((o) => o.id == value)) {
        palette[ch] = value as String;
      } else if (def != null && value is String && _hexColor.hasMatch(value)) {
        palette[ch] = forgeColorToChannelValue(catalog, ch, value);
      } else {
        dropped.add('geçersiz renk $ch=$value');
      }
    }
  }
  final spec =
      forgeRepairConflicts(n.copyWith(slots: slots, palette: palette), catalog);
  return (
    spec: spec,
    dropped: dropped,
    ok: forgeValidate(spec, catalog).isEmpty
  );
}
