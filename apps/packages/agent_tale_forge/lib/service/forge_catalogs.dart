// Loads the character part catalogues once.
import 'dart:convert';

import 'package:agent_tale_forge/model/forge_model.dart';
import 'package:flutter/services.dart';

/// Paketle gelen kataloglar. Katalog (~300 KB) ilk ihtiyaçta bir kez yüklenir
/// ve önbellekte tutulur; özellik kapalıyken hiç yüklenmez.
class ForgeCatalogs {
  ForgeCatalogs._();

  static const fantasyAsset =
      'packages/agent_tale_forge/assets/catalog/fantasy-v2.json';

  static const flatInkAsset =
      'packages/agent_tale_forge/assets/packs/flat-ink/flat-ink.json';

  static Future<ForgeCatalog>? _fantasy;
  static Future<ForgeCatalog>? _flatInk;

  /// Varsayılan katalog (fantasy-v2).
  static Future<ForgeCatalog> fantasy({AssetBundle? bundle}) =>
      _fantasy ??= (bundle ?? rootBundle).loadString(fantasyAsset).then(
            (s) => ForgeCatalog.fromJson(jsonDecode(s) as Map<String, dynamic>),
          );

  /// flat-ink stil paketi (PNG katmanlı, `flat-ink-v1`).
  static Future<ForgeCatalog> flatInk({AssetBundle? bundle}) =>
      _flatInk ??= (bundle ?? rootBundle).loadString(flatInkAsset).then(
            (s) => ForgeCatalog.fromJson(jsonDecode(s) as Map<String, dynamic>),
          );

  /// Uygulamanın kullandığı katalog (flat-ink).
  static Future<ForgeCatalog> main({AssetBundle? bundle}) =>
      flatInk(bundle: bundle);

  /// Testler için: önbelleği bırak.
  static void reset() {
    _fantasy = null;
    _flatInk = null;
  }
}
