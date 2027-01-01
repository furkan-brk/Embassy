// Adversarial Rig Challenger stress test suite.
// Target: apps/packages/agent_tale_forge/test/forge_rig_adversarial_test.dart

import 'dart:convert';
import 'dart:io';

import 'package:agent_tale_forge/agent_tale_forge.dart';
import 'package:flutter/widgets.dart';
import 'package:flutter_svg/flutter_svg.dart';
import 'package:flutter_test/flutter_test.dart';

ForgeCatalog _loadCatalog() {
  final file = File('assets/catalog/fantasy-v2.json');
  final path = file.existsSync()
      ? file.path
      : 'apps/packages/agent_tale_forge/assets/catalog/fantasy-v2.json';
  final raw = File(path).readAsStringSync();
  return ForgeCatalog.fromJson(jsonDecode(raw) as Map<String, dynamic>);
}

String _extractInnerSvg(String svg) {
  final start = svg.indexOf('>') + 1;
  final end = svg.lastIndexOf('</svg>');
  if (start <= 0 || end < start) return '';
  return svg.substring(start, end);
}

String _recombineRigSvg(ForgeRig rig) {
  final body = rig.groups.map((g) => _extractInnerSvg(g.svg)).join();
  return '<svg xmlns="http://www.w3.org/2000/svg" viewBox="0 0 ${rig.width} ${rig.height}">$body</svg>';
}

void main() {
  TestWidgetsFlutterBinding.ensureInitialized();
  final catalog = _loadCatalog();
  final base = forgeEmptySpec(catalog, 'adversarial-base-seed');

  group('Adversarial 1: Empty Specs, Null Parts, and Missing Slots', () {
    test('Completely empty spec (empty slots, empty palette, empty seed)',
        () async {
      const emptySpec = ForgeSpec(
        catalog: 'fantasy-v2',
        slots: {},
        palette: {},
        seed: '',
      );

      final rig = forgeRenderRig(emptySpec, catalog);

      expect(rig.groups, isEmpty, reason: 'Empty spec must have no groups');
      expect(
        rig.generators,
        isEmpty,
        reason: 'Empty spec must have no generators',
      );
      expect(rig.pose, isEmpty);
      expect(rig.rarity, equals('common'));
      expect(rig.width, equals(512));
      expect(rig.height, equals(512));
      expect(rig.specHash, isNotEmpty);

      // Recombined SVG of empty rig is a valid empty SVG canvas
      final recombined = _recombineRigSvg(rig);
      final direct = forgeRender(emptySpec, catalog);
      expect(recombined, equals(direct));
      expect(
        recombined,
        equals(
          '<svg xmlns="http://www.w3.org/2000/svg" viewBox="0 0 512 512"></svg>',
        ),
      );

      // flutter_svg compilation of empty SVG
      final pictureInfo =
          await vg.loadPicture(SvgStringLoader(recombined), null);
      expect(pictureInfo.size, const Size(512, 512));
      pictureInfo.picture.dispose();
    });

    test('Spec with explicit null slots', () {
      const nullSlotSpec = ForgeSpec(
        catalog: 'fantasy-v2',
        slots: {
          'body': null,
          'head': null,
          'hair': null,
          'held': null,
          'offhand': null,
        },
        palette: {},
        seed: 'null-slots',
      );

      final rig = forgeRenderRig(nullSlotSpec, catalog);
      expect(rig.groups, isEmpty);
      expect(rig.generators, isEmpty);
    });

    test('Spec with unknown/spurious slot keys and invalid part IDs', () {
      const spuriousSpec = ForgeSpec(
        catalog: 'fantasy-v2',
        slots: {
          '__proto__': 'exploit',
          'unknown_slot_xyz': 'face_calm',
          'body': 'totally_fake_body_id_404',
          'face': 'face_calm', // valid slot & part
        },
        palette: {'invalid_channel': '#123456'},
        seed: 'spurious-slots',
      );

      final rig = forgeRenderRig(spuriousSpec, catalog);
      // Only face_calm should be resolved
      expect(rig.groups, isNotEmpty);
      final allSlots = rig.groups.expand((g) => g.slots).toSet();
      expect(allSlots, contains('face'));
      expect(allSlots, isNot(contains('__proto__')));
      expect(allSlots, isNot(contains('unknown_slot_xyz')));
      expect(allSlots, isNot(contains('body')));

      final recombined = _recombineRigSvg(rig);
      final direct =
          forgeRender(spuriousSpec.withPart('pose', 'pose_stand'), catalog);
      expect(recombined, equals(direct));
    });

    test('Spec with part assigned to incorrect slot', () {
      // 'body_human' assigned to 'head' slot
      const swappedSpec = ForgeSpec(
        catalog: 'fantasy-v2',
        slots: {'head': 'body_human'},
        palette: {},
        seed: 'swapped-slots',
      );

      final rig = forgeRenderRig(swappedSpec, catalog);
      expect(
        rig.groups,
        isEmpty,
        reason: 'Part with mismatched slot must not resolve',
      );
    });

    test('Slot visibility: slot hidden by another part hides from rig groups',
        () {
      // In fantasy catalog, certain helms hide hair or beard
      final helmetPart = catalog.parts.firstWhere(
        (p) => p.hides.contains('hair') || p.hides.contains('beard'),
        orElse: () => catalog.parts.first,
      );

      final withHelmetSpec = base
          .withPart(helmetPart.slot, helmetPart.id)
          .withPart('hair', 'hair_spiky');

      final rig = forgeRenderRig(withHelmetSpec, catalog);
      final allSlots = rig.groups.expand((g) => g.slots).toSet();

      for (final hiddenSlot in helmetPart.hides) {
        if (!hiddenSlot.contains('.')) {
          expect(
            allSlots,
            isNot(contains(hiddenSlot)),
            reason: 'Slot $hiddenSlot should be hidden by ${helmetPart.id}',
          );
        }
      }

      final recombined = _recombineRigSvg(rig);
      final direct =
          forgeRender(withHelmetSpec.withPart('pose', 'pose_stand'), catalog);
      expect(recombined, equals(direct));
    });
  });

  group('Adversarial 2: Extreme Seeds & Special Characters', () {
    final extremeSeeds = <String, String>{
      'empty': '',
      'single_char': 'x',
      'exact_64_chars': 'A' * 64,
      'oversized_512_chars': 'Z' * 512,
      'massive_4096_chars': 'Seed' * 1024,
      'unicode_emojis': '🧙‍♂️⚔️🔥🐉✨👑💀🛡️',
      'turkish_chars': 'ğüşiöçĞÜŞİÖÇ',
      'cjk_and_arabic': 'こんにちは世界 مرحبا بالعالم',
      'control_chars': '\x00\x01\x1f\t\n\r',
      'xml_injection_seed': '<svg onload="alert(1)" attr="foo&bar\'baz">',
      'sql_injection_seed':
          "'; DROP TABLE specs; SELECT * FROM users WHERE '1'='1",
      'int_boundary_zero': '0',
      'int_boundary_neg_one': '-1',
      'int_boundary_max_32bit': '4294967295',
      'int_boundary_overflow_32bit': '4294967296',
      'int_boundary_max_64bit': '9223372036854775807',
      'int_boundary_min_64bit': '-9223372036854775808',
    };

    for (final entry in extremeSeeds.entries) {
      test('Extreme seed robustness: ${entry.key}', () async {
        final spec = base
            .withPart('backdrop', 'bg_night')
            .withPart('aura', 'aura_runes')
            .withPart('familiar', 'fam_wisp')
            .copyWith(seed: entry.value);

        // 1. forgeRenderRig must not throw on any seed
        final rig = forgeRenderRig(spec, catalog);
        expect(rig.groups, isNotEmpty);
        expect(rig.generators, isNotEmpty);

        // 2. Unposed equivalence must remain exact
        final recombined = _recombineRigSvg(rig);
        final direct =
            forgeRender(spec.withPart('pose', 'pose_stand'), catalog);
        expect(recombined, equals(direct));

        // 3. Every generated group SVG must be valid SVG and compile in flutter_svg
        for (final group in rig.groups) {
          final pictureInfo =
              await vg.loadPicture(SvgStringLoader(group.svg), null);
          expect(pictureInfo.size, const Size(512, 512));
          pictureInfo.picture.dispose();
        }
      });
    }

    test('Special characters in palette channels do not corrupt SVG', () async {
      final badPaletteSpec = ForgeSpec(
        catalog: 'fantasy-v2',
        slots: base.slots,
        palette: {
          'skin': '"><script>alert(1)</script><g foo="',
          'cloth': '#invalid_hex',
          'metal': 'rgba(255, 0, 0, 1)',
        },
        seed: 'palette-test',
      );

      final rig = forgeRenderRig(badPaletteSpec, catalog);
      for (final group in rig.groups) {
        // flutter_svg compilation must not break into syntax errors
        final pictureInfo =
            await vg.loadPicture(SvgStringLoader(group.svg), null);
        expect(pictureInfo.size, const Size(512, 512));
        pictureInfo.picture.dispose();
      }
    });
  });

  group(
      'Adversarial 3: Zero, Negative, and Extreme Coordinates in Bones & Pivots',
      () {
    test(
        'Synthetic catalog with (0,0), negative, fractional, and extreme pivots',
        () {
      final rawCatalogMap = jsonDecode(
        File(
          File('assets/catalog/fantasy-v2.json').existsSync()
              ? 'assets/catalog/fantasy-v2.json'
              : 'apps/packages/agent_tale_forge/assets/catalog/fantasy-v2.json',
        ).readAsStringSync(),
      ) as Map<String, dynamic>;

      rawCatalogMap['bones'] = {
        'head': {'x': 0, 'y': 0, 'follow': 1.0},
        'armL': {'x': -128.5, 'y': -256.75, 'follow': 0.8},
        'armR': {'x': 1024, 'y': 2048, 'follow': 1.2},
        'itemR': {'x': 0.0001, 'y': -0.9999, 'follow': 1.0},
        'itemL': {'x': 99999, 'y': -99999, 'follow': 1.0},
      };

      final customCatalog = ForgeCatalog.fromJson(rawCatalogMap);

      final fullSpec = base
          .withPart('body', 'body_human')
          .withPart('held', 'held_staff')
          .withPart('offhand', 'off_shield');

      final rig = forgeRenderRig(fullSpec, customCatalog);

      // Verify zero pivot
      final headGroup = rig.groups.firstWhere((g) => g.bone == 'head');
      expect(headGroup.pivot, equals(const ForgePivot(0, 0)));
      expect(headGroup.pivot.dx, equals(0.0));
      expect(headGroup.pivot.dy, equals(0.0));

      // Verify negative coordinates
      final armLGroup = rig.groups.firstWhere((g) => g.bone == 'armL');
      expect(armLGroup.pivot, equals(const ForgePivot(-128.5, -256.75)));
      expect(armLGroup.pivot.dx, equals(-128.5));
      expect(armLGroup.pivot.dy, equals(-256.75));

      // Verify extreme coordinates
      final armRGroup = rig.groups.firstWhere((g) => g.bone == 'armR');
      expect(armRGroup.pivot, equals(const ForgePivot(1024, 2048)));

      final itemLGroup = rig.groups.firstWhere((g) => g.bone == 'itemL');
      expect(itemLGroup.pivot, equals(const ForgePivot(99999, -99999)));

      // Serialization roundtrip for negative & extreme pivots
      final json = armLGroup.pivot.toJson();
      expect(ForgePivot.fromJson(json), equals(armLGroup.pivot));
    });

    test('Missing bone in catalog defaults pivot to ForgePivot.zero', () {
      final rawCatalogMap = jsonDecode(
        File(
          File('assets/catalog/fantasy-v2.json').existsSync()
              ? 'assets/catalog/fantasy-v2.json'
              : 'apps/packages/agent_tale_forge/assets/catalog/fantasy-v2.json',
        ).readAsStringSync(),
      ) as Map<String, dynamic>;

      rawCatalogMap['bones'] = <String, dynamic>{};

      final noBonesCatalog = ForgeCatalog.fromJson(rawCatalogMap);

      final rig = forgeRenderRig(base, noBonesCatalog);
      for (final group in rig.groups) {
        expect(
          group.pivot,
          equals(ForgePivot.zero),
          reason: 'Unknown bone in catalog must fall back to ForgePivot.zero',
        );
      }
    });
    test(
        'ForgePivot numerical edge cases: -0.0, subnormal, double-precision, int vs double',
        () {
      const pZero = ForgePivot(-0.0, 0);
      expect(pZero.dx, equals(0.0));
      expect(pZero.dy, equals(0.0));
      expect(pZero, equals(ForgePivot.zero));

      const pSub = ForgePivot(1e-12, -1e-12);
      expect(pSub.dx, equals(1e-12));
      expect(pSub.dy, equals(-1e-12));

      // Int vs double types in json parsing
      final fromInts = ForgePivot.fromJson({'x': 100, 'y': 200});
      final fromDoubles = ForgePivot.fromJson({'x': 100.0, 'y': 200.0});
      expect(fromInts, equals(fromDoubles));
    });

    test('Special characters in part IDs inside synthetic catalog', () async {
      final rawCatalogMap = jsonDecode(
        File(
          File('assets/catalog/fantasy-v2.json').existsSync()
              ? 'assets/catalog/fantasy-v2.json'
              : 'apps/packages/agent_tale_forge/assets/catalog/fantasy-v2.json',
        ).readAsStringSync(),
      ) as Map<String, dynamic>;

      // Add a custom part with hyphen, underscore, numbers, and turkish characters in part ID
      final customPartJson = {
        'id': 'acc_special-123_şçö',
        'slot': 'accessory',
        'label': 'Özel Aksesuar',
        'rarity': 'epic',
        'tags': ['ozel'],
        'hides': [],
        'conflicts': [],
        'layers': [
          {
            'z': 45,
            'name': 'gem-layer',
            'svg': '<circle cx="256" cy="220" r="10" fill="#e0b04a"/>',
          }
        ],
      };
      (rawCatalogMap['parts'] as List).add(customPartJson);

      final customCatalog = ForgeCatalog.fromJson(rawCatalogMap);
      final spec = base.withPart('accessory', 'acc_special-123_şçö');

      final rig = forgeRenderRig(spec, customCatalog);
      final groupWithSpecial =
          rig.groups.firstWhere((g) => g.slots.contains('accessory'));
      expect(groupWithSpecial.svg, contains('data-part="acc_special-123_şçö"'));

      // Ensure flutter_svg parses the group SVG with this special character in attribute
      final pictureInfo =
          await vg.loadPicture(SvgStringLoader(groupWithSpecial.svg), null);
      expect(pictureInfo.size, const Size(512, 512));
      pictureInfo.picture.dispose();
    });
  });

  group('Adversarial 4: Complete Preset Exhaustion (All 18 Catalog Presets)',
      () {
    test('Catalog contains exactly 18 official presets', () {
      expect(catalog.presets.length, equals(18));
      final presetIds = catalog.presets.map((p) => p.id).toSet();
      expect(presetIds.length, equals(18), reason: 'Preset IDs must be unique');
    });

    test(
        'Every preset satisfies unposed equivalence, POZSUZ constraint, and valid groups',
        () {
      for (final preset in catalog.presets) {
        final presetSpec = forgeApplyPreset(base, preset);
        final rig = forgeRenderRig(presetSpec, catalog);

        // 1. Group bounds
        expect(
          rig.groups.length,
          inInclusiveRange(7, 17),
          reason:
              'Preset ${preset.id} group count ${rig.groups.length} out of bounds (7-17)',
        );

        // 2. Unposed equivalence
        final unposedDirect =
            forgeRender(presetSpec.withPart('pose', 'pose_stand'), catalog);
        final recombined = _recombineRigSvg(rig);
        expect(
          recombined,
          equals(unposedDirect),
          reason:
              'Recombined rig SVG must equal unposed direct forgeRender for preset ${preset.id}',
        );

        // 3. POZSUZ constraint: no baked bone rotations from pose
        // The group SVGs must be strictly invariant under different pose angles.
        final posedRig =
            forgeRenderRig(presetSpec.withPart('pose', 'pose_cast'), catalog);
        final unposedRig =
            forgeRenderRig(presetSpec.withPart('pose', 'pose_stand'), catalog);
        expect(posedRig.groups.length, equals(unposedRig.groups.length));
        for (var i = 0; i < posedRig.groups.length; i++) {
          expect(
            posedRig.groups[i].svg,
            equals(unposedRig.groups[i].svg),
            reason:
                'Group SVG must be strictly POZSUZ (invariant to pose angles in preset ${preset.id})',
          );
        }

        // 4. Slots metadata accuracy
        for (final group in rig.groups) {
          expect(group.slots, isNotEmpty);
          expect(
            group.slots.toSet().length,
            equals(group.slots.length),
            reason: 'Slots list in group must have unique slot IDs',
          );
        }
      }
    });
  });

  group('Adversarial 5: Exhaustive Flutter SVG Compilation (vg.loadPicture)',
      () {
    test(
        'EVERY group SVG across ALL 18 presets compiles cleanly via SvgStringLoader',
        () async {
      var totalGroupsTested = 0;

      for (final preset in catalog.presets) {
        final presetSpec = forgeApplyPreset(base, preset);
        final rig = forgeRenderRig(presetSpec, catalog);

        for (final group in rig.groups) {
          totalGroupsTested++;
          try {
            final pictureInfo =
                await vg.loadPicture(SvgStringLoader(group.svg), null);
            expect(pictureInfo.size, const Size(512, 512));
            pictureInfo.picture.dispose();
          } catch (e, st) {
            fail(
              'SvgStringLoader failed on preset ${preset.id}, role=${group.role}, bone=${group.bone}: $e\n$st\nSVG:\n${group.svg}',
            );
          }
        }
      }

      expect(
        totalGroupsTested,
        greaterThan(180),
        reason:
            'At least 180 group SVGs must have been parsed across all 18 presets',
      );
    });

    test(
        'Complex combo with all procedural generators (stars, embers, runes, wisp) compiles cleanly',
        () async {
      // Build an ultimate composite character that activates ALL generator types at once
      final ultimateSpec = base
          .withPart('backdrop', 'bg_night')
          .withPart('aura', 'aura_runes')
          .withPart('familiar', 'fam_wisp')
          .withPart('pose', 'pose_cast');

      final rig = forgeRenderRig(ultimateSpec, catalog);

      // Verify all 3 active generators were registered
      final generatorTypes = rig.generators.map((g) => g.type).toSet();
      expect(generatorTypes, containsAll(['stars', 'runes', 'wisp']));

      for (final group in rig.groups) {
        final pictureInfo =
            await vg.loadPicture(SvgStringLoader(group.svg), null);
        expect(pictureInfo.size, const Size(512, 512));
        pictureInfo.picture.dispose();
      }
    });

    test(
        'Random stress: 25 randomized characters compile all group SVGs cleanly',
        () async {
      var randomGroupCount = 0;
      for (var i = 0; i < 25; i++) {
        final spec = forgeRandomize(base, catalog, 'vg-stress-$i');
        final rig = forgeRenderRig(spec, catalog);

        for (final group in rig.groups) {
          randomGroupCount++;
          final pictureInfo =
              await vg.loadPicture(SvgStringLoader(group.svg), null);
          expect(pictureInfo.size, const Size(512, 512));
          pictureInfo.picture.dispose();
        }
      }
      expect(randomGroupCount, greaterThan(250));
    });
    test('Exhaustive equivalence across 100 randomized characters', () {
      for (var i = 0; i < 100; i++) {
        final spec = forgeRandomize(base, catalog, 'adversarial-rand-$i');
        final unposedSpec = spec.withPart('pose', 'pose_stand');
        final rig = forgeRenderRig(unposedSpec, catalog);
        final recombined = _recombineRigSvg(rig);
        final direct = forgeRender(unposedSpec, catalog);

        expect(
          recombined,
          equals(direct),
          reason:
              'Recombined rig SVG mismatch on randomized seed adversarial-rand-$i',
        );
      }
    });

    test('Backdrop with generator splits into backdrop and fx groups cleanly',
        () {
      final nightSpec = base.withPart('backdrop', 'bg_night');
      final rig = forgeRenderRig(nightSpec, catalog);

      final bgGroup = rig.groups.firstWhere((g) => g.role == 'backdrop');
      expect(bgGroup.bone, isNull);
      expect(bgGroup.layerCount, equals(1));
      expect(bgGroup.generators, isEmpty);

      final fxGroup = rig.groups
          .firstWhere((g) => g.role == 'fx' && g.slots.contains('backdrop'));
      expect(fxGroup.bone, isNull);
      expect(fxGroup.layerCount, equals(1));
      expect(fxGroup.generators, isNotEmpty);
      expect(fxGroup.generators.first.type, equals('stars'));
    });
  });

  group('Adversarial 6: Generator Parameters & Immutability', () {
    test('ForgeRig and ForgeRigGroup collections are unmodifiable', () {
      final spec =
          base.withPart('backdrop', 'bg_night').withPart('aura', 'aura_runes');
      final rig = forgeRenderRig(spec, catalog);

      expect(
        () => (rig.groups as dynamic).add(rig.groups.first),
        throwsUnsupportedError,
      );
      expect(
        () => (rig.generators as dynamic).add(rig.generators.first),
        throwsUnsupportedError,
      );
      expect(
        () => (rig.pose as dynamic)['armL'] = 999,
        throwsUnsupportedError,
      );
      expect(
        () => (rig.bones as dynamic)['head'] = const ForgeBoneDef(0, 0),
        throwsUnsupportedError,
      );

      for (final group in rig.groups) {
        expect(
          () => (group.slots as dynamic).add('fake'),
          throwsUnsupportedError,
        );
        expect(
          () => (group.generators as dynamic).clear(),
          throwsUnsupportedError,
        );
      }
    });

    test(
        'Live reproduction reproducibility: ForgeRng produces identical sequence for each generator',
        () {
      final spec = base
          .withPart('backdrop', 'bg_night')
          .withPart('aura', 'aura_runes')
          .withPart('familiar', 'fam_wisp');
      final rig = forgeRenderRig(spec, catalog);

      for (final gen in rig.generators) {
        final rng1 = ForgeRng(gen.seed);
        final rng2 = ForgeRng(gen.seed);

        final sample1 = [for (var i = 0; i < 10; i++) rng1.next()];
        final sample2 = [for (var i = 0; i < 10; i++) rng2.next()];
        expect(
          sample1,
          equals(sample2),
          reason: 'ForgeRng must be deterministic for live fx reproduction',
        );
      }
    });
  });
}
