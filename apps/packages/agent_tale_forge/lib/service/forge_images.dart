// Cache of the character part images.
import 'dart:convert';

import 'package:agent_tale_forge/model/forge_model.dart';
import 'package:flutter/services.dart';

/// PNG parçalı kataloglar (ör. Kenney) için görsel önbelleği.
///
/// flutter_svg, SVG içindeki `<image href="dosya.png">` referanslarını kendisi
/// yükleyemez; yalnızca `data:` URI'leri çizer. Bu sınıf katalogdaki bütün
/// görsel yollarını (variant kanalların her seçeneğiyle) bir kez yükler ve
/// render edilen SVG'deki yolları data URI'lerle değiştirir.
class ForgeImages {
  ForgeImages._(this._uris);

  final Map<String, String> _uris;

  static final _href = RegExp(r"href='([^']+)'");
  static final _token = RegExp(r'\{\{(\w+)\}\}');

  /// Katalogun başvurduğu bütün görsel yolları; `{{kanal}}` her seçenekle açılır.
  static Set<String> pathsFor(ForgeCatalog catalog) {
    final out = <String>{};
    for (final part in catalog.parts) {
      for (final layer in part.layers) {
        for (final m in _href.allMatches(layer.svg ?? '')) {
          var paths = [m.group(1)!];
          for (final t in _token.allMatches(m.group(1)!)) {
            final def = catalog.channels[t.group(1)];
            if (def == null || !def.isVariant) continue;
            paths = [
              for (final p in paths)
                for (final o in def.options) p.replaceAll(t.group(0)!, o.id),
            ];
          }
          out.addAll(paths.where((p) => !p.startsWith('data:')));
        }
      }
    }
    return out;
  }

  /// [load] her yol için PNG baytlarını döner (asset bundle, ağ, dosya...).
  static Future<ForgeImages> load(
    ForgeCatalog catalog,
    Future<Uint8List> Function(String path) load,
  ) async {
    final paths = pathsFor(catalog).toList();
    final bytes = await Future.wait(paths.map(load));
    return ForgeImages._({
      for (var i = 0; i < paths.length; i++)
        paths[i]: 'data:image/png;base64,${base64Encode(bytes[i])}',
    });
  }

  /// Flutter asset'lerinden yükler: katalogdaki `assets/<paket>/...` yolu
  /// `[prefix]assets/<paket>/...` asset'ine karşılık gelir.
  static Future<ForgeImages> fromBundle(
    ForgeCatalog catalog, {
    AssetBundle? bundle,
    String prefix = '',
  }) {
    final b = bundle ?? rootBundle;
    return load(
      catalog,
      (p) async => (await b.load('$prefix$p')).buffer.asUint8List(),
    );
  }

  int get length => _uris.length;

  /// SVG'deki görsel yollarını data URI'lerle değiştirir. Bilinmeyen yollar olduğu gibi kalır.
  String inline(String svg) => svg.replaceAllMapped(_href, (m) {
        final uri = _uris[m.group(1)];
        return uri == null ? m.group(0)! : "href='$uri'";
      });
}
