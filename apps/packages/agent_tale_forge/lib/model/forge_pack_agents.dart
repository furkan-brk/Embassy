// AI agent → karakter, stil paketleri (flat-ink vb.) için.
//
// `forgeCharacterForAgent` fantasy-v2'ye özgü id'lere bağlı (body_human,
// pose_cast, trim kanalı) ve JS motoruyla fikstür paritesine kilitli; onu
// değiştirmek yerine paketler için bu üretici var. Paket parçalarının
// etiketleri arketip + alan + ruh hali taşır (bkz. tools/forge/style/vocab.json);
// agent metninden bir alan profili çıkarılır ve her slotta profile uyan
// parçalar ağırlıklı seçilir. Saf ve deterministik: aynı agent her zaman aynı
// karakteri alır (seed = agent id). Çakışmalar (ör. kadın yüzü + erkek manken)
// katalogdaki `conflicts` kurallarıyla elenir.

import 'dart:convert';

import 'forge_agents.dart';
import 'forge_ai.dart';
import 'forge_engine.dart';
import 'forge_model.dart';

/// Agent Tale `domain` alanının (category) paket alanlarına karşılığı;
/// metinde hiçbir anahtar kelime yoksa profil bunlardan kurulur.
const _categoryDomains = {
  'qa': ['security', 'testing', 'audit'],
  'dev': ['code', 'devops', 'automation'],
  'design': ['creative', 'writing'],
  'utility': ['integration', 'research', 'data', 'writing'],
};

/// tools/forge/style/vocab.json `domain_keywords` (katlanmış: ş→s, ı→i ...).
const _domainKeywords = {
  'research': [
    'research',
    'literature',
    'survey',
    'citation',
    'sources',
    'findings',
    'hypothesis',
    'study',
    'arastirma',
    'literatur',
    'kaynak',
    'bulgu',
    'hipotez',
    'akademik',
  ],
  'writing': [
    'writing',
    'writer',
    'draft',
    'editor',
    'copywriting',
    'article',
    'blog',
    'proofread',
    'yazim',
    'yazar',
    'taslak',
    'makale',
    'duzenleme',
    'metin',
    'content',
    'email',
  ],
  'education': [
    'teach',
    'tutor',
    'lesson',
    'curriculum',
    'student',
    'quiz',
    'learning',
    'explain',
    'egitim',
    'ogretmen',
    'ders',
    'ogrenci',
    'mufredat',
  ],
  'legal': [
    'legal',
    'contract',
    'clause',
    'compliance',
    'lawyer',
    'statute',
    'litigation',
    'gdpr',
    'hukuk',
    'sozlesme',
    'mevzuat',
    'avukat',
    'kvkk',
    'dava',
  ],
  'security': [
    'security',
    'vulnerability',
    'threat',
    'pentest',
    'exploit',
    'malware',
    'incident',
    'hardening',
    'firewall',
    'guvenlik',
    'zafiyet',
    'tehdit',
    'sizma testi',
    'siber',
    'saldiri',
  ],
  'audit': [
    'audit',
    'auditor',
    'inspect',
    'controls',
    'evidence',
    'sox',
    'risk assessment',
    'findings report',
    'review',
    'denetim',
    'denetci',
    'kanit',
    'uygunluk',
    'bulgu raporu',
  ],
  'devops': [
    'devops',
    'deploy',
    'kubernetes',
    'docker',
    'pipeline',
    'infrastructure',
    'terraform',
    'monitoring',
    'cloud',
    'dagitim',
    'altyapi',
    'konteyner',
    'izleme',
    'sunucu',
  ],
  'testing': [
    'test',
    'qa',
    'regression',
    'unit test',
    'test case',
    'bug',
    'coverage',
    'fuzz',
    'testler',
    'hata',
    'regresyon',
    'kalite guvence',
    'test senaryosu',
    'sinama',
  ],
  'code': [
    'code',
    'refactor',
    'function',
    'compiler',
    'programming',
    'pull request',
    'debug',
    'typescript',
    'python',
    'backend',
    'frontend',
    'developer',
    'kod',
    'yazilim',
    'fonksiyon',
    'programlama',
    'hata ayiklama',
    'gelistirici',
  ],
  'data': [
    'data',
    'dataset',
    'sql',
    'analytics',
    'dashboard',
    'etl',
    'statistics',
    'visualization',
    'veri',
    'veri seti',
    'analiz',
    'istatistik',
    'sorgu',
    'raporlama',
    'tablo',
  ],
  'automation': [
    'automation',
    'workflow',
    'scheduler',
    'cron',
    'trigger',
    'orchestrate',
    'rpa',
    'batch',
    'otomasyon',
    'is akisi',
    'zamanlayici',
    'tetikleyici',
    'toplu islem',
  ],
  'ai': [
    'llm',
    'machine learning',
    'prompt',
    'embedding',
    'neural',
    'fine-tune',
    'inference',
    'language model',
    'gpt',
    'yapay zeka',
    'makine ogrenmesi',
    'dil modeli',
    'sinir agi',
    'cikarim',
  ],
  'integration': [
    'integration',
    'api',
    'webhook',
    'connector',
    'mcp',
    'sync',
    'endpoint',
    'oauth',
    'entegrasyon',
    'baglayici',
    'senkronizasyon',
    'uc nokta',
    'baglanti',
  ],
  'creative': [
    'creative',
    'story',
    'design',
    'designer',
    'poem',
    'brainstorm',
    'character',
    'worldbuilding',
    'music',
    'brand',
    'logo',
    'art',
    'yaratici',
    'hikaye',
    'tasarim',
    'siir',
  ],
};

/// Rolü taşıyan slotlar profile güçlü uyar; görünüş slotları (yüz, saç) daha
/// serbest kalır ki aynı alandaki agent'lar birbirine benzemesin.
const _roleSlots = {
  'outfit',
  'held',
  'offhand',
  'headwear',
  'backdrop',
  'aura',
  'familiar',
  'accessory',
  'cape',
};

/// İsteğe bağlı slotların dolu olma olasılığı.
const _presence = {
  'hair': 0.92,
  'beard': 0.35,
  'headwear': 0.55,
  'held': 0.95,
  'offhand': 0.5,
  'cape': 0.25,
  'accessory': 0.25,
  'familiar': 0.3,
  'aura': 0.3,
};

/// Elde tutulan eşyanın arketipine göre sevilen pozlar.
const _archetypePoses = {
  'warden': ['pose_ready', 'pose_stand'],
  'sentinel': ['pose_ready', 'pose_stand'],
  'inquisitor': ['pose_ready', 'pose_think'],
  'scout': ['pose_ready', 'pose_relaxed'],
  'oracle': ['pose_cast', 'pose_raise'],
  'alchemist': ['pose_cast', 'pose_present'],
  'sage': ['pose_think', 'pose_relaxed'],
  'scholar': ['pose_think', 'pose_present'],
  'bard': ['pose_welcome', 'pose_relaxed'],
  'herald': ['pose_welcome', 'pose_present'],
  'merchant': ['pose_present', 'pose_relaxed'],
  'artificer': ['pose_raise', 'pose_present'],
};

const _femaleShare = 0.45;

/// Agent metnindeki alanlar ve ağırlıkları (anahtar kelime başına 1; metin
/// boşsa kategorinin alanları 1'er).
Map<String, double> forgePackAgentDomains(ForgeAgent agent) {
  final text =
      ' ${forgeFold(forgeAgentText(agent)).replaceAll(RegExp(r'[^a-z0-9]+'), ' ')} ';
  final words = text.trim().split(' ').where((w) => w.isNotEmpty).toList();
  final out = <String, double>{};
  _domainKeywords.forEach((domain, kws) {
    var hits = 0;
    for (final kw in kws) {
      if (kw.contains(' ')) {
        if (text.contains(' $kw ')) hits++;
      } else if (words
          .any((w) => w == kw || (kw.length >= 4 && w.startsWith(kw)))) {
        hits++;
      }
    }
    if (hits > 0) out[domain] = hits.toDouble();
  });
  for (final d in _categoryDomains[agent.category] ?? const <String>[]) {
    out[d] = (out[d] ?? 0) + (out.isEmpty ? 1 : 0.5);
  }
  if (out.isEmpty) {
    for (final d in _categoryDomains['utility']!) {
      out[d] = 1;
    }
  }
  return out;
}

/// Paket kataloğu için agent karakteri (bkz. dosya başı).
ForgeAgentCharacter forgePackCharacterForAgent(
  ForgeAgent agent,
  ForgeCatalog catalog,
) {
  final seed = forgeAgentSeed(agent);
  final r = ForgeRng(seed);
  double rng() => r.next();
  final domains = forgePackAgentDomains(agent);

  // Profilin arketipleri: alanlarına uyan parçaların arketip etiketlerinden.
  final archetypeNames = _archetypePoses.keys.toSet();
  final archetypes = <String, double>{};
  for (final p in catalog.parts) {
    final w = p.tags.fold<double>(0, (s, t) => s + (domains[t] ?? 0));
    if (w == 0) continue;
    for (final t in p.tags) {
      if (archetypeNames.contains(t)) archetypes[t] = (archetypes[t] ?? 0) + w;
    }
  }

  // Yalnız en güçlü iki arketip bonus alır; hepsi alırsa bonus her parçaya
  // yayılır ve alan eşleşmesi kaybolur (kod agent'ına kılıç düşer).
  final topArchetypes = (archetypes.entries.toList()
        ..sort((x, y) => y.value.compareTo(x.value)))
      .take(2)
      .map((e) => e.key)
      .toSet();

  double fit(ForgePartDef p) {
    var s = 0.0;
    for (final t in p.tags) {
      s += (domains[t] ?? 0) * 2;
      if (topArchetypes.contains(t)) s += 0.5;
    }
    return s;
  }

  T? weighted<T>(List<(T, double)> items) {
    final total = items.fold<double>(0, (s, e) => s + e.$2);
    if (total <= 0) return null;
    var x = rng() * total;
    for (final (v, w) in items) {
      if ((x -= w) <= 0) return v;
    }
    return items.last.$1;
  }

  var spec = forgeEmptySpec(catalog, seed);
  final female = rng() < _femaleShare;
  final bodies = catalog.partsForSlot('body');
  final body = bodies.firstWhere(
    (p) => p.tags.contains(female ? 'female' : 'male'),
    orElse: () => bodies.first,
  );
  spec = spec.withPart('body', body.id);

  for (final slot in catalog.slots) {
    if (slot.id == 'body' || slot.id == 'pose') continue;
    final roll = rng();
    if (!slot.required && roll >= (_presence[slot.id] ?? 0.5)) {
      spec = spec.withPart(slot.id, null);
      continue;
    }
    final role = _roleSlots.contains(slot.id);
    final options = [
      for (final p in catalog.partsForSlot(slot.id))
        if (forgeConflictsWith(spec, catalog, p.id).isEmpty)
          (p.id, role ? 0.2 + fit(p) * fit(p) : 1 + fit(p)),
    ];
    final pick = weighted(options);
    spec = spec.withPart(
      slot.id,
      pick ?? (slot.required ? slot.defaultPart : null),
    );
  }

  final palette = <String, String>{};
  for (final ch in catalog.channels.keys) {
    final sw = swatchesFor(catalog, ch);
    if (sw.isNotEmpty) palette[ch] = sw[(rng() * sw.length).floor()].value;
  }
  spec = spec.copyWith(palette: {...spec.palette, ...palette});

  // Poz: elde tutulan eşyanın arketipine yakın.
  final poses = [for (final p in catalog.partsForSlot('pose')) p.id];
  if (poses.isNotEmpty) {
    final held = catalog.part(spec.slots['held']);
    final fav = <String>[
      for (final t in held?.tags ?? const <String>[])
        for (final id in _archetypePoses[t] ?? const <String>[])
          if (poses.contains(id)) id,
    ];
    final pose = fav.isNotEmpty && rng() < 0.7
        ? fav[(rng() * fav.length).floor()]
        : poses[(rng() * poses.length).floor()];
    spec = spec.withPart('pose', pose);
  }

  spec = forgeNormalize(forgeRepairConflicts(spec, catalog), catalog);

  // Etiket: en yakın preset (yalnız ad için; parçaları belirlemez).
  ForgePresetDef? best;
  num bestScore = 0;
  for (final p in catalog.presets) {
    final s = p.tags.fold<double>(
      0,
      (s, t) => s + (domains[t] ?? 0) + (archetypes[t] ?? 0) / 100,
    );
    if (s > bestScore) {
      best = p;
      bestScore = s;
    }
  }
  return (
    spec: spec,
    role: best?.id ?? '',
    roleLabel: best?.label ?? '',
    confidence: bestScore,
  );
}

/// Kataloğa uygun otomatik karakter: fantasy-v2 için eski (JS paritelı)
/// üretici, stil paketleri için [forgePackCharacterForAgent].
ForgeAgentCharacter forgeAutoCharacter(
  ForgeAgent agent,
  ForgeCatalog catalog,
) =>
    catalog.id == 'fantasy-v2'
        ? forgeCharacterForAgent(agent, catalog)
        : forgePackCharacterForAgent(agent, catalog);

// ── Yapay zekâ (stil paketleri) ─────────────────────────────────────────────

/// Modele giden katalog özeti. fantasy-v2 için JS paritelı
/// [forgeCatalogDigest]; paketler için parça başına 6 etiket + birlikte
/// kullanılamayan parçalar (CONSTRAINTS), ki model kadın gövdeye erkek yüzü
/// gibi çakışan bir seçim yapmasın.
String forgeCatalogDigestFor(ForgeCatalog catalog) {
  if (catalog.id == 'fantasy-v2') return forgeCatalogDigest(catalog);
  final lines = <String>[];
  for (final slot in catalog.slots) {
    final parts = catalog
        .partsForSlot(slot.id)
        .map((p) => '${p.id} (${p.tags.take(6).join(', ')})')
        .join('; ');
    lines.add('${slot.id}${slot.required ? '' : ' [optional: null]'}: $parts');
  }
  for (final e in catalog.channels.entries) {
    lines.add(
      e.value.isVariant
          ? 'palette.${e.key} (${e.value.label}): one of ${e.value.options.map((o) => o.id).join(', ')}'
          : 'palette.${e.key}: #rrggbb',
    );
  }
  final constraints = [
    for (final p in catalog.parts)
      if (p.conflicts.isNotEmpty)
        '${p.id} never with: ${p.conflicts.join(', ')}',
  ];
  if (constraints.isNotEmpty) {
    lines
      ..add('')
      ..add('CONSTRAINTS (parts that cannot be combined)')
      ..addAll(constraints);
  }
  return lines.join('\n');
}

double _tagSimilarity(ForgePartDef a, ForgePartDef b) {
  final x = a.tags.toSet(), y = b.tags.toSet();
  final union = x.union(y).length;
  return union == 0 ? 0 : x.intersection(y).length / union;
}

/// Model yanıtını paket kurallarına göre onarır ve yeniden JSON'a çevirir;
/// sonra her zamanki [forgeParseLlmResponse] doğrular. fantasy-v2'de ya da
/// yanıt JSON değilse [reply] aynen döner.
///
/// - Yanlış slota yazılmış parça kendi slotuna taşınır (ör. kalkan `held`'de).
/// - Çakışmada katalog sırasında önce gelen seçim kazanır (gövde yüzden
///   önce): sonraki parça düşürülmek yerine, uyumlu parçalar içinde
///   etiketçe en benzeriyle değiştirilir — "kadın olsun" isteğinde erkek
///   yüzü kadın yüzüne döner, gövde geri erkeğe çevrilmez.
String forgeRepairLlmReply(
  String reply,
  ForgeCatalog catalog,
  ForgeSpec current,
) {
  if (catalog.id == 'fantasy-v2') return reply;
  Map<String, dynamic> diff;
  try {
    diff = Map<String, dynamic>.from(
      jsonDecode(
        reply.substring(reply.indexOf('{'), reply.lastIndexOf('}') + 1),
      ) as Map,
    );
  } catch (_) {
    return reply;
  }
  final raw = diff['slots'];
  if (raw is! Map) return reply;
  final asked = <String, String?>{};
  raw.forEach((k, v) {
    if (k is! String) return;
    if (v is String && (v.isEmpty || v.toLowerCase() == 'null')) v = null;
    final part = v is String ? catalog.part(v) : null;
    if (part != null && part.slot != k && !raw.containsKey(part.slot)) {
      asked[part.slot] = part.id; // yanlış slot → doğru slot
    } else if (v == null || v is String) {
      asked[k] = v as String?;
    }
  });

  var spec = forgeNormalize(current, catalog);
  for (final slot in catalog.slots) {
    if (!asked.containsKey(slot.id)) continue;
    final id = asked[slot.id];
    final part = catalog.part(id);
    spec = spec.withPart(
      slot.id,
      part != null && part.slot == slot.id ? id : spec.slots[slot.id],
    );
    if (id == null && !slot.required) spec = spec.withPart(slot.id, null);
  }
  // Katalog sırasıyla: çakışan parçayı en benzer uyumlu parçayla değiştir.
  for (final slot in catalog.slots) {
    final id = spec.slots[slot.id];
    if (id == null || forgeConflictsWith(spec, catalog, id).isEmpty) continue;
    final was = catalog.part(id)!;
    final earlier = {
      for (final s in catalog.slots.takeWhile((s) => s.id != slot.id)) s.id,
    };
    final blockers = forgeConflictsWith(spec, catalog, id)
        .where((b) => earlier.contains(catalog.part(b)?.slot));
    if (blockers.isEmpty) continue; // sonraki slot düzeltilecek
    ForgePartDef? best;
    var bestScore = -1.0;
    for (final p in catalog.partsForSlot(slot.id)) {
      if (forgeConflictsWith(spec.withPart(slot.id, p.id), catalog, p.id)
          .any((b) => earlier.contains(catalog.part(b)?.slot))) {
        continue;
      }
      final s = _tagSimilarity(was, p);
      if (s > bestScore) {
        best = p;
        bestScore = s;
      }
    }
    spec = spec.withPart(
      slot.id,
      best?.id ?? (slot.required ? slot.defaultPart : null),
    );
  }
  diff['slots'] = {
    for (final s in catalog.slots)
      if (asked.containsKey(s.id) || spec.slots[s.id] != current.slots[s.id])
        s.id: spec.slots[s.id],
  };
  return jsonEncode(diff);
}
