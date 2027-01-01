// Draws a character.
import 'package:agent_tale_forge/model/forge_engine.dart';
import 'package:agent_tale_forge/model/forge_model.dart';
import 'package:agent_tale_forge/service/forge_images.dart';
import 'package:agent_tale_forge/view/widget/forge_png_avatar.dart';
import 'package:flutter/widgets.dart';
import 'package:flutter_svg/flutter_svg.dart';

/// Bir karakteri çizer. Kart, liste satırı, profil gibi her yerde kullanılabilir:
///
/// ```dart
/// ForgeAvatar(spec: ForgeSpec.fromJson(agent.characterData['forge']), catalog: catalog, size: 96)
/// ```
///
/// [focus], çizimi katalog tuvalinin bir bölgesine yakınlaştırır (SVG viewBox,
/// ör. yüz için `Rect.fromLTWH(156, 90, 200, 200)`). PNG katmanlı stil
/// paketleri (flat-ink) [images] verilmezse otomatik olarak [PngAvatar] ile
/// Canvas'a çizilir; [images] verilirse eskisi gibi SVG'ye gömülür.
class ForgeAvatar extends StatelessWidget {
  const ForgeAvatar({
    super.key,
    required this.spec,
    required this.catalog,
    this.size,
    this.focus,
    this.images,
  });

  final ForgeSpec spec;
  final ForgeCatalog catalog;
  final double? size;
  final Rect? focus;
  final ForgeImages? images;

  /// Katalogdaki "x y w h" biçimindeki odak kutusunu Rect'e çevirir.
  static Rect? parseFocus(String? box) {
    if (box == null) return null;
    final v = box.trim().split(RegExp(r'\s+')).map(double.parse).toList();
    return v.length == 4 ? Rect.fromLTWH(v[0], v[1], v[2], v[3]) : null;
  }

  static final _raster = Expando<bool>();

  /// Katalog asset dosyası olan PNG katmanları kullanıyor mu (stil paketi).
  static bool isRasterCatalog(ForgeCatalog c) => _raster[c] ??= c.parts.any(
        (p) =>
            p.layers.any((l) => (l.svg ?? '').contains("<image href='assets/")),
      );

  @override
  Widget build(BuildContext context) {
    if (images == null && isRasterCatalog(catalog)) {
      return PngAvatar(spec: spec, catalog: catalog, size: size, focus: focus);
    }
    var svg = forgeRender(spec, catalog);
    if (images != null) svg = images!.inline(svg);
    final f = focus;
    if (f != null) {
      svg = svg.replaceFirst(
        'viewBox="0 0 ${catalog.width} ${catalog.height}"',
        'viewBox="${f.left} ${f.top} ${f.width} ${f.height}"',
      );
    }
    return SizedBox.square(
      dimension: size,
      child: SvgPicture.string(
        svg,
        excludeFromSemantics: true,
      ),
    );
  }
}
