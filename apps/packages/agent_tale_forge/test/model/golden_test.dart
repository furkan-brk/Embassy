// Dart portunu JS motorunun ürettiği fikstürlere karşı doğrular. dart:io kullanmaz,
// böylece aynı test hem VM'de hem web'de (flutter test --platform chrome) koşar.
// Fikstürleri yenilemek için: cd tools/forge && npm run fixtures

import 'dart:convert';

import 'package:agent_tale_forge/agent_tale_forge.dart';
import 'package:flutter_test/flutter_test.dart';

import 'golden_data.dart';

void main() {
  final shared = jsonDecode(sharedJson) as Map<String, dynamic>;
  ForgeSpec spec(Object? j) => ForgeSpec.fromJson(j as Map<String, dynamic>);
  String canon(ForgeSpec s) => forgeCanonicalJson(s.toJson());

  test('RNG: JS ile aynı dizi', () {
    for (final c in shared['rng'] as List) {
      final rng = ForgeRng(c['seed'] as String);
      final values = [for (var i = 0; i < 6; i++) rng.next()];
      expect(
        values,
        (c['values'] as List).map((v) => (v as num).toDouble()).toList(),
        reason: c['seed'] as String,
      );
    }
  });

  test('anahtarlı RNG: JS ile aynı dizi', () {
    for (final c in shared['keyed'] as List) {
      final rng = ForgeRng.keyed(c['seed'] as String, c['key'] as String);
      final values = [for (var i = 0; i < 4; i++) rng.next()];
      expect(
        values,
        (c['values'] as List).map((v) => (v as num).toDouble()).toList(),
        reason: '${c['seed']}:${c['key']}',
      );
    }
  });

  test('kanonik JSON: JS ile aynı string', () {
    for (final c in shared['canonical'] as List) {
      expect(forgeCanonicalJson(c['value']), c['json']);
    }
  });

  for (final name in catalogs.keys) {
    final catalog = ForgeCatalog.fromJson(
      jsonDecode(catalogs[name]!) as Map<String, dynamic>,
    );
    final golden = jsonDecode(goldens[name]!) as Map<String, dynamic>;
    final probe = golden['probePart'] as String;

    group(name, () {
      test('fikstürler bu katalogdan üretilmiş', () {
        expect(golden['catalog'], catalog.ref);
      });

      test('swatchesFor', () {
        for (final c in golden['swatches'] as List) {
          final got = [
            for (final s in swatchesFor(catalog, c['channel'] as String))
              {'value': s.value, 'color': s.color},
          ];
          expect(got, c['swatches'], reason: c['channel'] as String);
        }
      });

      group('render', () {
        for (final c in golden['render'] as List) {
          test(c['name'] as String, () {
            final s = spec(c['spec']);
            expect(
              forgeValidate(s, catalog).map((e) => e.code).toList(),
              c['errors'],
              reason: 'validate',
            );
            expect(
              canon(forgeNormalize(s, catalog)),
              forgeCanonicalJson(c['normalized']),
              reason: 'normalize',
            );
            // Tam fikstürde SVG'nin kendisi, kompakt fikstürde SHA-256 özeti.
            final svg = forgeRender(s, catalog);
            final sized = forgeRender(s, catalog, size: 256);
            if (c['svg'] != null) {
              expect(svg, c['svg'], reason: 'svg');
              expect(sized, c['svgSized'], reason: 'svg (size)');
            } else {
              expect(forgeSha256Hex(svg), c['svgSha'], reason: 'svg sha256');
              expect(
                forgeSha256Hex(sized),
                c['svgSizedSha'],
                reason: 'svg (size) sha256',
              );
            }
            expect(forgeSpecHash(s, catalog), c['hash'], reason: 'spec_hash');
            expect(forgeRarity(s, catalog), c['rarity'], reason: 'rarity');
            expect(
              forgeChannelsInUse(s, catalog),
              c['channels'],
              reason: 'channels',
            );
            expect(
              forgeConflictsWith(s, catalog, probe),
              c['conflictsProbe'],
              reason: 'conflicts',
            );
            final rig = forgeRigDigest(forgeRenderRig(s, catalog));
            if (c['rig'] != null) {
              expect(rig, c['rig'], reason: 'rig');
            } else {
              expect(forgeSha256Hex(rig), c['rigSha'], reason: 'rig sha256');
            }
          });
        }
      });

      test('randomize: aynı seed + kilitler → aynı spec', () {
        for (final c in golden['randomize'] as List) {
          final out = forgeRandomize(
            spec(c['input']),
            catalog,
            c['seed'] as String,
            Set<String>.from(c['locks'] as List),
          );
          expect(
            canon(out),
            forgeCanonicalJson(c['output']),
            reason: c['seed'] as String,
          );
        }
      });

      test('suggestFromText: aynı spec ve aynı eşleşmeler', () {
        for (final c in golden['suggest'] as List) {
          final r = forgeSuggestFromText(
            c['text'] as String,
            catalog,
            spec(c['base']),
          );
          expect(
            canon(forgeNormalize(r.spec, catalog)),
            forgeCanonicalJson(c['spec']),
            reason: c['text'] as String,
          );
          expect(
            forgeCanonicalJson(r.matched.map((m) => m.toJson()).toList()),
            forgeCanonicalJson(c['matched']),
            reason: c['text'] as String,
          );
        }
      });

      test('parseLlmResponse: aynı onarım', () {
        final base = forgeEmptySpec(catalog, 'agent-1287');
        for (final c in golden['llm'] as List) {
          final r = forgeParseLlmResponse(c['reply'] as String, catalog, base);
          expect(
            canon(forgeNormalize(r.spec, catalog)),
            forgeCanonicalJson(c['spec']),
            reason: c['reply'] as String,
          );
          expect(r.dropped, c['dropped'], reason: c['reply'] as String);
          expect(r.ok, c['ok'], reason: c['reply'] as String);
        }
      });

      test('characterForAgent: aynı karakter, rol ve puan', () {
        final cases = (golden['agents'] ?? const []) as List;
        for (final c in cases) {
          final r = forgeCharacterForAgent(
            ForgeAgent.fromJson(c['agent'] as Map<String, dynamic>),
            catalog,
          );
          final why = '${c['agent']['id']}';
          expect(r.role, c['role'], reason: why);
          expect(r.roleLabel, c['roleLabel'], reason: why);
          expect(r.confidence, c['confidence'], reason: why);
          expect(canon(r.spec), forgeCanonicalJson(c['spec']), reason: why);
          expect(
            forgeSha256Hex(forgeRigDigest(forgeRenderRig(r.spec, catalog))),
            c['rigSha'],
            reason: '$why rig',
          );
        }
      });

      Map<String, num> nums(Object? m) =>
          (m as Map).map((k, v) => MapEntry(k as String, v as num));

      test('boneAngles: pozlu her parçada JS ile aynı açılar', () {
        final poses = golden['poses'] as List;
        expect(poses, isNotEmpty);
        for (final c in poses) {
          expect(
            forgeBoneAngles(nums(c['pose']), catalog.bones),
            nums(c['angles']),
            reason: c['id'] as String,
          );
        }
      });

      test('lerpPose: JS ile aynı ara açılar, uçlarda tam değer', () {
        for (final c in golden['lerp'] as List) {
          final a = nums(c['a']), b = nums(c['b']);
          final t = (c['t'] as num).toDouble();
          final got = forgeLerpPose(a, b, t);
          final want = nums(c['out']);
          expect(got.keys, want.keys, reason: 't=$t');
          for (final k in want.keys) {
            expect(got[k]!, closeTo(want[k]!, 1e-9), reason: '$k t=$t');
          }
          if (t <= 0) expect(got, a);
          if (t >= 1) expect(got, b);
        }
      });

      test('buildLlmPrompt: aynı prompt', () {
        final p = forgeBuildLlmPrompt(
          catalog,
          forgeNormalize(forgeEmptySpec(catalog, 'agent-1287'), catalog),
          'daha karanlık olsun, eline kitap ver',
        );
        expect(p.system, golden['prompt']['system']);
        expect(p.user, golden['prompt']['user']);
      });
    });
  }
}
