// Editör durumu: geçerli spec, geçmiş (geri al/yinele), kilitler ve AI önerisi
// için "hayalet" önizleme. Bütün karakter kuralları lib/model'de; burası
// sadece kullanıcı eylemlerini spec değişikliğine çevirir.
//
// Agent Tale GetX kullanıyor: bu sınıf ChangeNotifier olduğu için bir
// GetxController içinde tutulup `addListener(update)` ile bağlanabilir.

import 'dart:math';

import 'package:agent_tale_forge/model/forge_ai.dart';
import 'package:agent_tale_forge/model/forge_engine.dart';
import 'package:agent_tale_forge/model/forge_model.dart';
import 'package:agent_tale_forge/service/forge_images.dart';
import 'package:flutter/foundation.dart';

class ForgeController extends ChangeNotifier {
  ForgeController(
    this.catalog, {
    ForgeSpec? initial,
    String? selectedSlot,
    this.images,
  }) : selectedSlot = selectedSlot ?? catalog.slots.first.id {
    _history.add(
      forgeNormalize(
        initial ?? forgeEmptySpec(catalog, randomSeed()),
        catalog,
      ),
    );
  }

  final ForgeCatalog catalog;

  /// PNG parçalı kataloglar için yüklenmiş görseller (medieval gibi saf SVG'de null).
  final ForgeImages? images;
  final List<ForgeSpec> _history = [];
  int _cursor = 0;
  final Set<String> locks = {};
  String selectedSlot;

  ForgeSpec? _ghost;
  List<ForgeSuggestMatch> ghostMatches = const [];

  static const _maxHistory = 200;

  /// Kaydedilmiş (onaylı) spec.
  ForgeSpec get spec => _history[_cursor];

  /// Ekranda gösterilen: varsa önizleme, yoksa geçerli spec.
  ForgeSpec get shown => _ghost ?? spec;

  bool get hasGhost => _ghost != null;
  bool get canUndo => _cursor > 0;
  bool get canRedo => _cursor < _history.length - 1;

  String get rarityName => forgeRarity(shown, catalog);
  String get hash => forgeSpecHash(shown, catalog);
  List<String> get activeChannels => forgeChannelsInUse(spec, catalog);

  /// Her onaylı değişiklikte çağrılır (ör. otomatik kaydetme için).
  void Function(ForgeSpec spec)? onCommit;

  void _commit(ForgeSpec next) {
    _history.removeRange(_cursor + 1, _history.length);
    _history.add(forgeNormalize(next, catalog));
    if (_history.length > _maxHistory) _history.removeAt(0);
    _cursor = _history.length - 1;
    _ghost = null;
    ghostMatches = const [];
    onCommit?.call(spec);
    notifyListeners();
  }

  void selectSlot(String slotId) {
    selectedSlot = slotId;
    notifyListeners();
  }

  void setPart(String slotId, String? partId) =>
      _commit(spec.withPart(slotId, partId));

  /// [value]: boya kanalında #rrggbb, variant kanalda seçenek id'si (bkz. swatchesFor).
  void setColor(String channel, String value) =>
      _commit(spec.withColor(channel, value));

  /// Renk seçici sürüklenirken geçmişe yazmadan önizler; bırakınca [setColor].
  void previewColor(String channel, String hex) {
    _ghost = spec.withColor(channel, hex);
    ghostMatches = const [];
    notifyListeners();
  }

  void toggleLock(String key) {
    locks.contains(key) ? locks.remove(key) : locks.add(key);
    notifyListeners();
  }

  void randomizeUnlocked([String? seed]) =>
      _commit(forgeRandomize(spec, catalog, seed ?? randomSeed(), locks));

  void undo() {
    if (!canUndo) return;
    _cursor--;
    _ghost = null;
    notifyListeners();
  }

  void redo() {
    if (!canRedo) return;
    _cursor++;
    _ghost = null;
    notifyListeners();
  }

  /// Yazıyla tarif → önizleme. Uygulamak için [applyGhost].
  void describe(String text) {
    if (text.trim().isEmpty) return;
    final r = forgeSuggestFromText(text, catalog, spec);
    _ghost = r.spec.copyWith(seed: spec.seed);
    ghostMatches = r.matched;
    notifyListeners();
  }

  /// LLM'den gelen yanıtı önizleme olarak uygular (geçersiz alanlar atılır).
  /// Yanıt JSON değilse ya da hiçbir şey değiştirmiyorsa önizleme kurulmaz ve
  /// false döner; çağıran kural tabanlı öneride kalır.
  ({bool applied, List<String> dropped}) describeWithLlmReply(String reply) {
    final r = forgeParseLlmResponse(reply, catalog, spec);
    final next = r.spec.copyWith(seed: spec.seed);
    final matches = _diff(spec, next);
    if (matches.isEmpty) return (applied: false, dropped: r.dropped);
    _ghost = next;
    ghostMatches = matches;
    notifyListeners();
    return (applied: true, dropped: r.dropped);
  }

  /// İki spec arasındaki farkı öneri çiplerine çevirir.
  List<ForgeSuggestMatch> _diff(ForgeSpec from, ForgeSpec to) {
    final a = forgeNormalize(from, catalog), b = forgeNormalize(to, catalog);
    final out = <ForgeSuggestMatch>[];
    for (final slot in catalog.slots) {
      final id = b.slots[slot.id];
      if (a.slots[slot.id] == id) continue;
      out.add(
        id == null
            ? ForgeSuggestMatch('clear', slot: slot.id, label: slot.label)
            : ForgeSuggestMatch(
                'part',
                slot: slot.id,
                id: id,
                label: catalog.part(id)?.label ?? id,
              ),
      );
    }
    for (final e in b.palette.entries) {
      if (a.palette[e.key] == e.value) continue;
      final def = catalog.channels[e.key];
      if (def == null) continue;
      final hex = def.isVariant
          ? def.options
              .where((o) => o.id == e.value)
              .map((o) => o.color)
              .firstOrNull
          : e.value;
      out.add(ForgeSuggestMatch('color', channel: e.key, hex: hex));
    }
    return out;
  }

  void applyGhost() {
    final g = _ghost;
    if (g != null) _commit(g);
  }

  void cancelGhost() {
    _ghost = null;
    ghostMatches = const [];
    notifyListeners();
  }

  /// Dışarıdan (sunucu, dosya) gelen spec. Geçersizse hataları döner ve hiçbir şey değişmez.
  List<ForgeValidationError> load(ForgeSpec incoming) {
    final errors = forgeValidate(incoming, catalog);
    if (errors.isEmpty) _commit(incoming);
    return errors;
  }

  static String randomSeed() {
    final r = Random.secure();
    const chars = 'abcdefghijklmnopqrstuvwxyz0123456789';
    return 'forge-${List.generate(8, (_) => chars[r.nextInt(chars.length)]).join()}';
  }
}
