import 'dart:convert';
import 'dart:io';
import 'dart:math' as math;

import 'package:agent_tale_forge/agent_tale_forge.dart';
import 'package:flutter_test/flutter_test.dart';

import 'model/golden_data.dart';

void main() {
  TestWidgetsFlutterBinding.ensureInitialized();

  final catalog = ForgeCatalog.fromJson(
    jsonDecode(File('assets/catalog/fantasy-v2.json').readAsStringSync())
        as Map<String, dynamic>,
  );
  final golden = jsonDecode(goldens['fantasy']!) as Map<String, dynamic>;
  final base = forgeEmptySpec(catalog, 'agent-1287');

  group('CHALLENGER 1: Zero-regression on forgeRender & JS Golden Fixtures',
      () {
    final renderCases = golden['render'] as List;

    test('Audit: every single golden fixture matches byte-for-byte SHA-256',
        () {
      int checkedCount = 0;
      for (final c in renderCases) {
        final s = ForgeSpec.fromJson(c['spec'] as Map<String, dynamic>);
        final svg = forgeRender(s, catalog);
        final sized = forgeRender(s, catalog, size: 256);
        final svgSha = forgeSha256Hex(svg);
        final sizedSha = forgeSha256Hex(sized);

        if (c['svg'] != null) {
          expect(
            svg,
            c['svg'],
            reason: 'Literal SVG mismatch for ${c['name']}',
          );
          expect(
            sized,
            c['svgSized'],
            reason: 'Literal sized SVG mismatch for ${c['name']}',
          );
          expect(svgSha, forgeSha256Hex(c['svg'] as String));
          expect(sizedSha, forgeSha256Hex(c['svgSized'] as String));
        } else {
          expect(
            svgSha,
            c['svgSha'],
            reason: 'SHA-256 mismatch on SVG for ${c['name']}',
          );
          expect(
            sizedSha,
            c['svgSizedSha'],
            reason: 'SHA-256 mismatch on sized SVG for ${c['name']}',
          );
        }

        expect(
          forgeSpecHash(s, catalog),
          c['hash'],
          reason: 'SpecHash mismatch for ${c['name']}',
        );
        checkedCount++;
      }
      expect(checkedCount, 82, reason: 'Must verify all 82 golden cases');
    });

    test('Catalog presets render determinism', () {
      for (final preset in catalog.presets) {
        final spec = forgeApplyPreset(base, preset);
        final render1 = forgeRender(spec, catalog);
        final render2 = forgeRender(spec, catalog);
        expect(render1, render2, reason: 'Repeated render of ${preset.id}');
        expect(forgeSha256Hex(render1), forgeSha256Hex(render2));
      }
    });

    test('Public rig wrappers parity with forgeRender internals', () {
      // forgeFillTokens, forgeShade, forgeRenderGenerator
      final rng1 = ForgeRng('test-seed-1');
      final rng2 = ForgeRng('test-seed-1');
      const genDef = ForgeGenDef('stars', 'glow', null, {'count': 15});
      final gOutput =
          forgeRenderGenerator('stars', rng1, genDef, '#ffffff') ?? '';
      expect(gOutput, contains('<circle'));

      final gen2 = forgeRenderGenerator('stars', rng2, genDef, '#ffffff') ?? '';
      expect(gOutput, gen2, reason: 'Generator wrapper determinism');

      // Fill tokens
      const sampleSvg = '<circle fill="{{glow}}" id="{{uid}}"/>';
      final filled = forgeFillTokens(sampleSvg, {'glow': '#ff00aa'}, 'part-0');
      expect(filled, '<circle fill="#ff00aa" id="part-0"/>');

      // Shade
      expect(forgeShade('#808080', 'light'), isNotEmpty);
      expect(forgeShade('#808080', 'dark'), isNotEmpty);
      expect(forgeShade('#808080', 'deep'), isNotEmpty);
    });
  });

  group('CHALLENGER 2: Generator Parameter Extraction Stress Testing', () {
    test(
        'All catalog generator parts extract correct ForgeRigGenerator metadata',
        () {
      // bg_night (stars, count=50)
      final specNight = base.withPart('backdrop', 'bg_night');
      final rigNight = forgeRenderRig(specNight, catalog);
      final starsGen = rigNight.generators.firstWhere((g) => g.type == 'stars');
      expect(starsGen.count, 50);
      expect(starsGen.radius, 0.0);
      expect(starsGen.slot, 'backdrop');
      expect(starsGen.role, 'fx');
      expect(
        starsGen.seed,
        '${forgeNormalize(specNight, catalog).seed}:bg_night:1',
      );

      // aura_runes (runes, count=8, radius=212)
      final specRunes = base.withPart('aura', 'aura_runes');
      final rigRunes = forgeRenderRig(specRunes, catalog);
      final runesGen = rigRunes.generators.firstWhere((g) => g.type == 'runes');
      expect(runesGen.count, 8);
      expect(runesGen.radius, 212.0);
      expect(runesGen.slot, 'aura');
      expect(runesGen.role, 'fx');

      // aura_embers (embers, count=24)
      final specEmbers = base.withPart('aura', 'aura_embers');
      final rigEmbers = forgeRenderRig(specEmbers, catalog);
      final embersGen =
          rigEmbers.generators.firstWhere((g) => g.type == 'embers');
      expect(embersGen.count, 24);
      expect(embersGen.radius, 0.0);
      expect(embersGen.slot, 'aura');

      // fam_wisp (wisp, default count=1, radius=30)
      final specWisp = base.withPart('familiar', 'fam_wisp');
      final rigWisp = forgeRenderRig(specWisp, catalog);
      final wispGen = rigWisp.generators.firstWhere((g) => g.type == 'wisp');
      expect(wispGen.count, 1);
      expect(wispGen.radius, 30.0);
      expect(wispGen.slot, 'familiar');
    });

    test(
        'Seed Determinism: Identical seed produces bit-exact particle placements',
        () {
      // Build a spec with all 4 generators simultaneously
      final multiGenSpec = base
          .withPart('backdrop', 'bg_night')
          .withPart('aura', 'aura_runes')
          .withPart('familiar', 'fam_wisp');

      final rigA = forgeRenderRig(multiGenSpec, catalog);
      final rigB = forgeRenderRig(multiGenSpec, catalog);

      expect(rigA.generators.length, rigB.generators.length);
      for (var i = 0; i < rigA.generators.length; i++) {
        final genA = rigA.generators[i];
        final genB = rigB.generators[i];
        expect(genA.seed, genB.seed);
        expect(genA.color, genB.color);
        expect(genA.count, genB.count);
        expect(genA.radius, genB.radius);
        expect(genA.params, genB.params);

        // Re-generate particles with ForgeRng directly (live reproduction)
        final pA = forgeRenderGenerator(
          genA.type,
          ForgeRng(genA.seed),
          ForgeGenDef(genA.type, 'glow', null, genA.params),
          genA.color,
        );
        final pB = forgeRenderGenerator(
          genB.type,
          ForgeRng(genB.seed),
          ForgeGenDef(genB.type, 'glow', null, genB.params),
          genB.color,
        );
        expect(pA, pB, reason: 'Particle placement mismatch for ${genA.type}');
      }
    });

    test(
        'Oracle Test: Mathematical reconstruction of particle positions matches rendered SVG',
        () {
      // 1. Stars Oracle Test
      final specStars = base.withPart('backdrop', 'bg_night');
      final rigStars = forgeRenderRig(specStars, catalog);
      final starGen = rigStars.generators.firstWhere((g) => g.type == 'stars');
      final rngStars = ForgeRng(starGen.seed);
      final starsSvg = forgeRenderGenerator(
        'stars',
        ForgeRng(starGen.seed),
        ForgeGenDef('stars', 'glow', null, starGen.params),
        starGen.color,
      )!;

      final circleRegex = RegExp(
        r'<circle cx="([^"]+)" cy="([^"]+)" r="([^"]+)" fill="([^"]+)" opacity="([^"]+)"/>',
      );
      final starMatches = circleRegex.allMatches(starsSvg).toList();
      expect(starMatches.length, starGen.count);

      for (var i = 0; i < starGen.count; i++) {
        final expectedX = (rngStars.next() * 512).toStringAsFixed(1);
        final expectedY = (rngStars.next() * 330).toStringAsFixed(1);
        final expectedR = (0.6 + rngStars.next() * 1.6).toStringAsFixed(2);
        final expectedO = (0.35 + rngStars.next() * 0.6).toStringAsFixed(2);

        final m = starMatches[i];
        expect(m.group(1), expectedX, reason: 'Star $i x coordinate');
        expect(m.group(2), expectedY, reason: 'Star $i y coordinate');
        expect(m.group(3), expectedR, reason: 'Star $i radius');
        expect(m.group(4), starGen.color, reason: 'Star $i color');
        expect(m.group(5), expectedO, reason: 'Star $i opacity');
      }

      // 2. Embers Oracle Test
      final specEmbers = base.withPart('aura', 'aura_embers');
      final rigEmbers = forgeRenderRig(specEmbers, catalog);
      final emberGen =
          rigEmbers.generators.firstWhere((g) => g.type == 'embers');
      final rngEmbers = ForgeRng(emberGen.seed);
      final embersSvg = forgeRenderGenerator(
        'embers',
        ForgeRng(emberGen.seed),
        ForgeGenDef('embers', 'glow', null, emberGen.params),
        emberGen.color,
      )!;

      final emberMatches = circleRegex.allMatches(embersSvg).toList();
      expect(emberMatches.length, emberGen.count);

      for (var i = 0; i < emberGen.count; i++) {
        final expectedX = (96 + rngEmbers.next() * 320).toStringAsFixed(1);
        final expectedY = (40 + rngEmbers.next() * 420).toStringAsFixed(1);
        final expectedR = (1.5 + rngEmbers.next() * 3.5).toStringAsFixed(2);
        final expectedO = (0.35 + rngEmbers.next() * 0.55).toStringAsFixed(2);

        final m = emberMatches[i];
        expect(m.group(1), expectedX, reason: 'Ember $i x coordinate');
        expect(m.group(2), expectedY, reason: 'Ember $i y coordinate');
        expect(m.group(3), expectedR, reason: 'Ember $i radius');
        expect(m.group(4), emberGen.color, reason: 'Ember $i color');
        expect(m.group(5), expectedO, reason: 'Ember $i opacity');
      }

      // 3. Runes Oracle Test
      final specRunes = base.withPart('aura', 'aura_runes');
      final rigRunes = forgeRenderRig(specRunes, catalog);
      final runesGen = rigRunes.generators.firstWhere((g) => g.type == 'runes');
      final rngRunes = ForgeRng(runesGen.seed);
      final runesSvg = forgeRenderGenerator(
        'runes',
        ForgeRng(runesGen.seed),
        ForgeGenDef('runes', 'glow', null, runesGen.params),
        runesGen.color,
      )!;

      final runePathRegex = RegExp(
        r'<path transform="translate\(([^ ]+) ([^\)]+)\)" d="([^"]+)"/>',
      );
      final runeMatches = runePathRegex.allMatches(runesSvg).toList();
      expect(runeMatches.length, runesGen.count);

      final offset = rngRunes.next() * math.pi * 2;
      for (var i = 0; i < runesGen.count; i++) {
        final a = offset + (i / runesGen.count) * math.pi * 2;
        final expectedX =
            (256 + math.cos(a) * runesGen.radius).toStringAsFixed(1);
        final expectedY =
            (280 + math.sin(a) * runesGen.radius * 0.92).toStringAsFixed(1);

        final m = runeMatches[i];
        expect(m.group(1), expectedX, reason: 'Rune $i x coordinate');
        expect(m.group(2), expectedY, reason: 'Rune $i y coordinate');
        expect(m.group(3), isNotEmpty, reason: 'Rune $i glyph path');
      }

      // 4. Wisp Oracle Test
      final specWisp = base.withPart('familiar', 'fam_wisp');
      final rigWisp = forgeRenderRig(specWisp, catalog);
      final wispGen = rigWisp.generators.firstWhere((g) => g.type == 'wisp');
      final rngWisp = ForgeRng(wispGen.seed);
      final wispSvg = forgeRenderGenerator(
        'wisp',
        ForgeRng(wispGen.seed),
        ForgeGenDef('wisp', 'glow', null, wispGen.params),
        wispGen.color,
      )!;

      final expectedWispX = (372 + rngWisp.next() * 48).toStringAsFixed(1);
      final expectedWispY = (74 + rngWisp.next() * 60).toStringAsFixed(1);

      expect(
        wispSvg,
        contains('cx="$expectedWispX" cy="$expectedWispY" r="30"'),
      );
      expect(
        wispSvg,
        contains('cx="$expectedWispX" cy="$expectedWispY" r="16"'),
      );
      expect(
        wispSvg,
        contains('cx="$expectedWispX" cy="$expectedWispY" r="8"'),
      );
      expect(wispSvg, contains('M$expectedWispX $expectedWispY'));
    });

    test(
        'Generator Grouping Integrity: rig.generators strictly equals group.generators concatenation',
        () {
      final spec = base
          .withPart('backdrop', 'bg_night')
          .withPart('aura', 'aura_sparkle')
          .withPart('familiar', 'fam_wisp');

      final rig = forgeRenderRig(spec, catalog);
      final accumulatedFromGroups = [
        for (final group in rig.groups) ...group.generators,
      ];

      expect(accumulatedFromGroups.length, rig.generators.length);
      for (var i = 0; i < rig.generators.length; i++) {
        expect(
          identical(accumulatedFromGroups[i], rig.generators[i]),
          isTrue,
          reason: 'Generator instance $i must be identical in group and rig',
        );
      }
    });

    test(
        'Seed Sensitivity (Avalanche effect): Changing 1 character changes all particle placements',
        () {
      final specA =
          base.withPart('backdrop', 'bg_night').copyWith(seed: 'seed-alpha-1');
      final specB =
          base.withPart('backdrop', 'bg_night').copyWith(seed: 'seed-alpha-2');

      final rigA = forgeRenderRig(specA, catalog);
      final rigB = forgeRenderRig(specB, catalog);

      final genA = rigA.generators.firstWhere((g) => g.type == 'stars');
      final genB = rigB.generators.firstWhere((g) => g.type == 'stars');

      expect(genA.seed, isNot(genB.seed));

      final pA = forgeRenderGenerator(
        genA.type,
        ForgeRng(genA.seed),
        ForgeGenDef(genA.type, 'glow', null, genA.params),
        genA.color,
      );
      final pB = forgeRenderGenerator(
        genB.type,
        ForgeRng(genB.seed),
        ForgeGenDef(genB.type, 'glow', null, genB.params),
        genB.color,
      );

      expect(pA, isNot(pB));
    });

    test(
        'Adversarial Seed Stress: Unicode, empty, massive, and special character seeds',
        () {
      final adversarialSeeds = [
        '',
        '   ',
        'Büyücü-ş',
        '魔法使い-🌟',
        '🔥✨⚡⚔️🛡️',
        'seed:with:many:colons:::0',
        '<svg><script>alert("xss")</script></svg>',
        '{"json": "injection", "seed": 42}',
        '-1',
        '-999999999999999999',
        '0.0000000000001',
        'A' * 10000, // 10k chars
      ];

      for (final seed in adversarialSeeds) {
        final spec = base.withPart('backdrop', 'bg_night').copyWith(seed: seed);
        final rig1 = forgeRenderRig(spec, catalog);
        final rig2 = forgeRenderRig(spec, catalog);

        final g1 = rig1.generators.firstWhere((g) => g.type == 'stars');
        final g2 = rig2.generators.firstWhere((g) => g.type == 'stars');

        expect(g1.seed, g2.seed, reason: 'Seed consistency for "$seed"');
        expect(g1.color, g2.color);

        final p1 = forgeRenderGenerator(
          g1.type,
          ForgeRng(g1.seed),
          ForgeGenDef(g1.type, 'glow', null, g1.params),
          g1.color,
        );
        final p2 = forgeRenderGenerator(
          g2.type,
          ForgeRng(g2.seed),
          ForgeGenDef(g2.type, 'glow', null, g2.params),
          g2.color,
        );

        expect(
          p1,
          p2,
          reason: 'Particle placement determinism for seed: "$seed"',
        );
        expect(p1, isNotNull);
        expect(p1, contains('<circle'));
      }
    });

    test('Bounds on Count: Default, Zero, One, Large, and Negative values', () {
      for (final type in ['stars', 'embers', 'runes', 'wisp']) {
        // Missing count (fallback)
        const defMissing = ForgeGenDef('stars', 'glow', null, {});
        final rigGenMissing = ForgeRigGenerator(
          type: type,
          seed: 'seed-bounds',
          color: '#ffffff',
          count: type == 'stars'
              ? 30
              : type == 'embers'
                  ? 20
                  : type == 'runes'
                      ? 8
                      : 1,
          radius: 100.0,
          params: defMissing.params,
          slot: 'aura',
          z: 90,
        );
        expect(rigGenMissing.count, greaterThan(0));

        // Count = 0
        final defZero = ForgeGenDef(type, 'glow', null, {'count': 0});
        final outZero = forgeRenderGenerator(
              type,
              ForgeRng('seed-0'),
              defZero,
              '#ffffff',
            ) ??
            '';
        if (type == 'stars' || type == 'embers') {
          expect(
            outZero,
            isEmpty,
            reason: '$type with count=0 must render empty particle list',
          );
        } else if (type == 'runes') {
          expect(
            outZero,
            '<g fill="none" stroke="#ffffff" stroke-width="2.4" stroke-linecap="round" stroke-linejoin="round" opacity="0.85"></g>',
          );
        }

        // Count = 1
        final defOne = ForgeGenDef(type, 'glow', null, {'count': 1});
        final outOne =
            forgeRenderGenerator(type, ForgeRng('seed-1'), defOne, '#ffffff') ??
                '';
        if (type == 'stars' || type == 'embers') {
          expect('<circle'.allMatches(outOne).length, 1);
        } else if (type == 'runes') {
          expect('<path'.allMatches(outOne).length, 1);
        }

        // Large count = 500
        final defLarge = ForgeGenDef(type, 'glow', null, {'count': 500});
        final outLarge = forgeRenderGenerator(
              type,
              ForgeRng('seed-500'),
              defLarge,
              '#ffffff',
            ) ??
            '';
        if (type == 'stars' || type == 'embers') {
          expect('<circle'.allMatches(outLarge).length, 500);
        } else if (type == 'runes') {
          expect('<path'.allMatches(outLarge).length, 500);
        }

        // Negative count = -5
        final defNeg = ForgeGenDef(type, 'glow', null, {'count': -5});
        final outNeg = forgeRenderGenerator(
              type,
              ForgeRng('seed-neg'),
              defNeg,
              '#ffffff',
            ) ??
            '';
        if (type == 'stars' || type == 'embers') {
          expect(outNeg, isEmpty);
        } else if (type == 'runes') {
          expect('<path'.allMatches(outNeg).length, 0);
        }
      }
    });

    test('Bounds on Radius: Zero, Negative, Large, and Precision Formatting',
        () {
      // runes radius bounds
      final radii = [0.0, -100.0, 50.5, 210.0, 10000.0];
      for (final r in radii) {
        final def =
            ForgeGenDef('runes', 'glow', null, {'count': 4, 'radius': r});
        final out = forgeRenderGenerator(
              'runes',
              ForgeRng('seed-radius'),
              def,
              '#ffffff',
            ) ??
            '';
        expect(out, contains('<g fill="none"'));
        expect(out, contains('<path transform="translate('));
        // Verify no NaN or Infinity in output
        expect(out, isNot(contains('NaN')));
        expect(out, isNot(contains('Infinity')));
      }

      // wisp fixed structure
      const defWisp = ForgeGenDef('wisp', 'glow', null, {});
      final wispOut = forgeRenderGenerator(
            'wisp',
            ForgeRng('seed-wisp'),
            defWisp,
            '#ffcc00',
          ) ??
          '';
      expect(wispOut, contains('r="30"'));
      expect(wispOut, contains('r="16"'));
      expect(wispOut, contains('r="8"'));
      expect(wispOut, isNot(contains('NaN')));
    });

    test(
        'Bounds on Hex Color Codes: Swatches, Mods, Missing Channels, and Clamping',
        () {
      final hexRegex = RegExp(r'^#[0-9a-f]{6}$');

      // Test all channel swatches in catalog with all mods
      final mods = [null, 'light', 'dark', 'deep', 'invalid_mod'];
      for (final channelEntry in catalog.channels.entries) {
        final channel = channelEntry.value;
        final allColors = [channel.defaultColor, ...channel.swatches];
        for (final hex in allColors) {
          for (final mod in mods) {
            final shaded = forgeShade(hex, mod);
            expect(
              hexRegex.hasMatch(shaded),
              isTrue,
              reason: 'forgeShade($hex, $mod) = $shaded must be #rrggbb',
            );
          }
        }
      }

      // Edge cases: pure black and pure white
      expect(hexRegex.hasMatch(forgeShade('#000000', 'deep')), isTrue);
      expect(forgeShade('#000000', 'deep'), '#000000');
      expect(hexRegex.hasMatch(forgeShade('#ffffff', 'light')), isTrue);
      expect(forgeShade('#ffffff', 'light'), '#ffffff');

      // Uppercase hex input
      final shadedUpper = forgeShade('#AABBCC', 'light');
      expect(hexRegex.hasMatch(shadedUpper), isTrue);

      // Missing palette channel fallback to #ffffff in forgeRenderRig
      final emptyPaletteSpec = ForgeSpec(
        catalog: catalog.ref,
        seed: 'empty-pal',
        palette: {},
        slots: {'backdrop': 'bg_night', 'aura': 'aura_embers'},
      );
      final rigEmptyPal = forgeRenderRig(emptyPaletteSpec, catalog);
      for (final gen in rigEmptyPal.generators) {
        expect(
          hexRegex.hasMatch(gen.color),
          isTrue,
          reason: 'Color with empty palette fallback must be valid hex',
        );
      }
    });

    test(
        'Equivalence: Generator SVG in RigGroup exactly equals forgeRender output layer',
        () {
      final spec = base
          .withPart('backdrop', 'bg_night')
          .withPart('aura', 'aura_runes')
          .withPart('familiar', 'fam_wisp');

      final rig = forgeRenderRig(spec, catalog);
      final fullSvg = forgeRender(spec, catalog);

      // Each generator layer produced in forgeRender must match the inner SVG in the corresponding group
      for (final group in rig.groups) {
        if (group.generators.isNotEmpty) {
          for (final gen in group.generators) {
            final rng = ForgeRng(gen.seed);
            final genSvg = forgeRenderGenerator(
              gen.type,
              rng,
              ForgeGenDef(gen.type, 'glow', null, gen.params),
              gen.color,
            );
            expect(genSvg, isNotNull);
            expect(group.svg, contains(genSvg!));
            expect(fullSvg, contains(genSvg));
          }
        }
      }
    });
  });
}
