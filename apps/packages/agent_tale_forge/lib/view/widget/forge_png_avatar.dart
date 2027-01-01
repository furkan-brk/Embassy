// PNG katmanlı (flat-ink) karakterler için hızlı çizici. ForgeAvatar PNG
// kataloglarında bunu kullanır; doğrudan da kullanılabilir.
//
// ForgeAvatar SVG'yi flutter_svg ile ayrıştırır; PNG paketlerinde bütün görselleri
// data URI olarak SVG'ye gömmek gerekir (karakter başına yüzlerce KB metin). Vitrin
// ızgarasında yüzlerce karakter için bu yavaş. Burada forgeRender çıktısındaki
// `<image href>` + `rotate(...)` zinciri okunur, görseller asset'ten bir kez çözülüp
// önbelleğe alınır ve doğrudan Canvas'a çizilir. Çıktı forgeRender ile aynı
// (aynı katman sırası, aynı kemik dönüşleri).

import 'dart:async';
import 'dart:math' as math;
import 'dart:ui' as ui;

import 'package:agent_tale_forge/model/forge_engine.dart';
import 'package:agent_tale_forge/model/forge_model.dart';
import 'package:flutter/services.dart';
import 'package:flutter/widgets.dart';

const _assetPrefix = 'packages/agent_tale_forge/';

/// Bir görsel katmanı: dosya yolu + sırayla uygulanacak dönüşler (derece, pivot).
class PngLayer {
  final String href;
  final List<(double, double, double)> rotations;
  const PngLayer(this.href, this.rotations);
}

final _token = RegExp(r'<g\b[^>]*>|</g>|<image\b[^>]*>');
final _rotate = RegExp(r'rotate\(\s*(-?[\d.]+)\s+(-?[\d.]+)\s+(-?[\d.]+)\s*\)');
final _href = RegExp(r"href='([^']+)'");

/// forgeRender SVG'sini katman listesine çevirir.
List<PngLayer> parsePngLayers(String svg) {
  final stack = <List<(double, double, double)>>[];
  final out = <PngLayer>[];
  for (final m in _token.allMatches(svg)) {
    final t = m.group(0)!;
    if (t == '</g>') {
      if (stack.isNotEmpty) stack.removeLast();
    } else if (t.startsWith('<g')) {
      final tr = RegExp(r'transform="([^"]*)"').firstMatch(t)?.group(1) ?? '';
      stack.add([
        for (final r in _rotate.allMatches(tr))
          (
            double.parse(r.group(1)!),
            double.parse(r.group(2)!),
            double.parse(r.group(3)!)
          ),
      ]);
    } else {
      final h = _href.firstMatch(t)?.group(1);
      if (h != null && !h.startsWith('data:')) {
        out.add(PngLayer(h, [for (final s in stack) ...s]));
      }
    }
  }
  return out;
}

/// Çözülmüş görsel önbelleği; iki çözünürlük (küçük karolar 256, büyük çizim 512).
class PngCache {
  PngCache._();
  static final instance = PngCache._();
  final _ready = <String, ui.Image>{};
  final _pending = <String, Future<ui.Image?>>{};

  static String key(String href, int px) => '$px|$href';
  ui.Image? get(String href, int px) => _ready[key(href, px)];
  int get count => _ready.length;

  Future<ui.Image?> load(String href, int px) {
    final k = key(href, px);
    final r = _ready[k];
    if (r != null) return Future.value(r);
    return _pending[k] ??= () async {
      try {
        final data = await rootBundle.load('$_assetPrefix$href');
        final codec = await ui.instantiateImageCodec(
          data.buffer.asUint8List(),
          targetWidth: px,
          targetHeight: px,
        );
        final img = (await codec.getNextFrame()).image;
        _ready[k] = img;
        return img;
      } catch (_) {
        return null; // eksik dosya: katman atlanır
      } finally {
        _pending.remove(k);
      }
    }();
  }
}

/// [spec]'i PNG katmanlarıyla çizer. [focus] tuval bölgesine yakınlaştırır (512 koordinat);
/// [skipBackdrop] arka plan katmanını atlar (parça önizlemeleri için).
class PngAvatar extends StatefulWidget {
  const PngAvatar({
    super.key,
    required this.spec,
    required this.catalog,
    this.size,
    this.focus,
    this.skipBackdrop = false,
    this.skipAura = false,
    this.skip = const [],
    this.background,
  });

  final ForgeSpec spec;
  final ForgeCatalog catalog;
  final double? size;
  final Rect? focus;
  final bool skipBackdrop;
  final bool skipAura;

  /// Atlanacak slot klasörleri (ör. ['outfit'] çıplak beden önizlemesi için).
  final List<String> skip;
  final Color? background;

  @override
  State<PngAvatar> createState() => _PngAvatarState();
}

class _PngAvatarState extends State<PngAvatar> {
  List<PngLayer> layers = const [];
  String _key = '';
  int _px = 256;

  void _resolve(int px) {
    final k =
        '${forgeSpecHash(widget.spec, widget.catalog)}|${widget.skipBackdrop}|${widget.skipAura}|${widget.skip.join(',')}|$px';
    if (k == _key) return;
    _key = k;
    _px = px;
    var ls = parsePngLayers(forgeRender(widget.spec, widget.catalog));
    if (widget.skipBackdrop) {
      ls = [
        for (final l in ls)
          if (!l.href.contains('/backdrop/')) l,
      ];
    }
    if (widget.skipAura) {
      ls = [
        for (final l in ls)
          if (!l.href.contains('/aura/')) l,
      ];
    }
    for (final x in widget.skip) {
      ls = [
        for (final l in ls)
          if (!l.href.contains('/$x/')) l,
      ];
    }
    layers = ls;
    final missing = [
      for (final l in ls)
        if (PngCache.instance.get(l.href, px) == null) l.href,
    ];
    if (missing.isNotEmpty) {
      Future.wait(missing.map((h) => PngCache.instance.load(h, px))).then((_) {
        if (mounted && _key == k) setState(() {});
      });
    }
  }

  @override
  Widget build(BuildContext context) => LayoutBuilder(
        builder: (context, c) {
          final side = widget.size ??
              (c.biggest.shortestSide.isFinite
                  ? c.biggest.shortestSide
                  : 256.0);
          final dpr = MediaQuery.maybeDevicePixelRatioOf(context) ?? 1;
          final f = widget.focus ?? const Rect.fromLTWH(0, 0, 512, 512);
          final need = side * dpr * 512 / f.width;
          _resolve(need <= 300 ? 256 : 512);
          return SizedBox.square(
            dimension: side,
            child: CustomPaint(
              painter: _PngPainter(layers, _px, f, widget.background),
            ),
          );
        },
      );
}

class _PngPainter extends CustomPainter {
  _PngPainter(this.layers, this.px, this.focus, this.background);
  final List<PngLayer> layers;
  final int px;
  final Rect focus;
  final Color? background;

  @override
  void paint(Canvas canvas, Size size) {
    canvas.clipRect(Offset.zero & size);
    if (background != null) {
      canvas.drawRect(Offset.zero & size, Paint()..color = background!);
    }
    final s = math.min(size.width / focus.width, size.height / focus.height);
    canvas.translate(
      (size.width - focus.width * s) / 2,
      (size.height - focus.height * s) / 2,
    );
    canvas.scale(s);
    canvas.translate(-focus.left, -focus.top);
    final paint = Paint()..filterQuality = FilterQuality.medium;
    const dst = Rect.fromLTWH(0, 0, 512, 512);
    for (final l in layers) {
      final img = PngCache.instance.get(l.href, px);
      if (img == null) continue;
      canvas.save();
      for (final (a, cx, cy) in l.rotations) {
        canvas.translate(cx, cy);
        canvas.rotate(a * math.pi / 180);
        canvas.translate(-cx, -cy);
      }
      canvas.drawImageRect(
        img,
        Rect.fromLTWH(0, 0, img.width.toDouble(), img.height.toDouble()),
        dst,
        paint,
      );
      canvas.restore();
    }
  }

  @override
  bool shouldRepaint(_PngPainter old) => true;
}
