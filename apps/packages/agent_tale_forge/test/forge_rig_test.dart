// Test suite for Milestone 1: Rig Output Engine (forgeRenderRig)
// Target package: apps/packages/agent_tale_forge/test/forge_rig_test.dart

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

int _countDataLayers(String svg) =>
    RegExp(r'<g data-slot="').allMatches(svg).length;

void main() {
  TestWidgetsFlutterBinding.ensureInitialized();
  final catalog = _loadCatalog();
  final base = forgeEmptySpec(catalog, 'rig-test-seed');

  group('ForgePivot & Pure Dart Model Contract', () {
    test('ForgePivot contract: pure coordinates, dx/dy getters, value equality',
        () {
      const p1 = ForgePivot(212, 177.2);
      expect(p1.x, equals(212));
      expect(p1.y, equals(177.2));
      expect(p1.dx, equals(212.0));
      expect(p1.dy, equals(177.2));

      expect(ForgePivot.zero.x, equals(0));
      expect(ForgePivot.zero.y, equals(0));
      expect(ForgePivot.zero.dx, equals(0.0));
      expect(ForgePivot.zero.dy, equals(0.0));

      const p2 = ForgePivot(212, 177.2);
      expect(p1, equals(p2));
      expect(p1.hashCode, equals(p2.hashCode));
      expect(p1.toString(), contains('ForgePivot(212, 177.2)'));

      expect(p1.toJson(), {'x': 212, 'y': 177.2});
      expect(
        ForgePivot.fromJson({'x': 100, 'y': 200}),
        const ForgePivot(100, 200),
      );
    });

    test('ForgeRigGenerator properties, aliases, and serialization', () {
      const gen = ForgeRigGenerator(
        type: 'stars',
        seed: 'forge:bg_night:0',
        color: '#e0b04a',
        count: 50,
        radius: 0.0,
        params: {'count': 50},
        slot: 'backdrop',
        z: 1,
      );

      expect(gen.type, equals('stars'));
      expect(gen.name, equals('stars'));
      expect(gen.seed, equals('forge:bg_night:0'));
      expect(gen.color, equals('#e0b04a'));
      expect(gen.count, equals(50));
      expect(gen.radius, equals(0.0));
      expect(gen.role, equals('fx'));
      expect(gen.z, equals(1));
      expect(gen.params, equals({'count': 50}));
      expect(gen.toJson()['type'], equals('stars'));
      expect(gen.toString(), contains('ForgeRigGenerator'));
    });

    test(
        'ForgeRig metadata: canvas size, specHash, rarity, bones, pose, filtering',
        () {
      final rig = forgeRenderRig(base, catalog);
      expect(rig.width, equals(catalog.width));
      expect(rig.height, equals(catalog.height));
      expect(rig.specHash, equals(forgeSpecHash(base, catalog)));
      expect(rig.rarity, equals(forgeRarity(base, catalog)));
      expect(rig.bones, equals(catalog.bones));
      expect(rig.pose, equals(forgePoseOf(base, catalog)));

      final figureGroups = rig.groupsForRole('figure');
      expect(figureGroups, isNotEmpty);
      final json = rig.toJson();
      expect(json['rarity'], equals(rig.rarity));
      expect(json['specHash'], equals(rig.specHash));
      expect(json['groups'], isA<List>());
    });

    test('ForgeRigGroup svgHash and serialization', () {
      final rig = forgeRenderRig(base, catalog);
      final firstGroup = rig.groups.first;
      expect(firstGroup.svgHash, equals(forgeSha256Hex(firstGroup.svg)));
      final json = firstGroup.toJson();
      expect(json['svgHash'], equals(firstGroup.svgHash));
      expect(json['layerCount'], equals(firstGroup.layerCount));
      expect(firstGroup.toString(), contains('ForgeRigGroup'));
    });
  });

  group('Grouping Bounds & Consecutive Layer Merging', () {
    test(
        'Grouping bounds: each of the 18 presets produces between 7 and 17 groups',
        () {
      for (final preset in catalog.presets) {
        final spec = forgeApplyPreset(base, preset);
        final rig = forgeRenderRig(spec, catalog);
        expect(
          rig.groups.length,
          inInclusiveRange(7, 17),
          reason:
              'Preset ${preset.id} group count ${rig.groups.length} out of bounds (7-17)',
        );
      }
    });

    test(
        'Empty base spec produces bounded groups (11 groups for default slots)',
        () {
      final rig = forgeRenderRig(base, catalog);
      expect(rig.groups.length, inInclusiveRange(7, 17));
      expect(rig.groups.length, equals(11));
    });

    test(
        'Batch of 30 randomized characters all respect reasonable grouping bounds (7-20 groups)',
        () {
      for (var i = 0; i < 30; i++) {
        final spec = forgeRandomize(base, catalog, 'rand-rig-$i');
        final rig = forgeRenderRig(spec, catalog);
        expect(
          rig.groups.length,
          inInclusiveRange(7, 20),
          reason:
              'Random seed rand-rig-$i produced ${rig.groups.length} groups',
        );
      }
    });

    test(
        'Consecutive layer grouping rule: adjacent groups never share identical (bone, role)',
        () {
      final testSpecs = [
        base,
        for (final p in catalog.presets) forgeApplyPreset(base, p),
        for (var i = 0; i < 10; i++) forgeRandomize(base, catalog, 'adj-$i'),
      ];

      for (final spec in testSpecs) {
        final rig = forgeRenderRig(spec, catalog);
        for (var i = 0; i < rig.groups.length - 1; i++) {
          final a = rig.groups[i];
          final b = rig.groups[i + 1];
          final sameKey = (a.bone == b.bone) && (a.role == b.role);
          expect(
            sameKey,
            isFalse,
            reason:
                'Adjacent groups $i and ${i + 1} both have bone="${a.bone}" and role="${a.role}"',
          );
        }
      }
    });

    test(
        'Layer conservation: sum of group layerCounts equals total resolved layers',
        () {
      for (final preset in catalog.presets) {
        final spec = forgeApplyPreset(base, preset);
        final (:normalized, :layers) = resolveLayers(spec, catalog);
        final rig = forgeRenderRig(spec, catalog);

        final totalGroupLayers =
            rig.groups.fold<int>(0, (sum, g) => sum + g.layerCount);
        expect(
          totalGroupLayers,
          equals(layers.length),
          reason: 'Layer count mismatch for preset ${preset.id}',
        );

        for (final g in rig.groups) {
          expect(
            _countDataLayers(g.svg),
            equals(g.layerCount),
            reason: 'Layer count tag mismatch in group SVG for role ${g.role}',
          );
        }
      }
    });

    test(
        'Interleaving preservation: items held between sleeve and hand form separate groups',
        () {
      // In wizard preset, sleeveL (z:31, armL), held staff (z:33, itemR), handL (z:35, armL)
      final wizardSpec = forgeApplyPreset(
        base,
        catalog.presets.firstWhere((p) => p.id == 'wizard'),
      );
      final rig = forgeRenderRig(wizardSpec, catalog);

      final armLGroups = rig.groups.where((g) => g.bone == 'armL').toList();
      expect(
        armLGroups.length,
        greaterThanOrEqualTo(2),
        reason:
            'armL layers must be split by intervening held item to preserve Z-order',
      );

      final itemRGroups = rig.groups.where((g) => g.bone == 'itemR').toList();
      expect(
        itemRGroups,
        isNotEmpty,
        reason: 'held staff must form an itemR group',
      );
    });

    test(
        'Role categorization: backdrop, aura, figure, familiar, fx are assigned correctly',
        () {
      final wizardSpec = forgeApplyPreset(
        base,
        catalog.presets.firstWhere((p) => p.id == 'wizard'),
      );
      final rig = forgeRenderRig(wizardSpec, catalog);

      final roles = rig.groups.map((g) => g.role).toSet();
      expect(
        roles,
        containsAll(['backdrop', 'aura', 'figure', 'familiar', 'fx']),
      );
    });
  });

  group('Pivot Alignment & Bone Catalog Synchronization', () {
    test('Pivots match catalog.bones exactly for every bone-bound group', () {
      for (final preset in catalog.presets) {
        final spec = forgeApplyPreset(base, preset);
        final rig = forgeRenderRig(spec, catalog);

        for (final group in rig.groups) {
          if (group.bone == null) {
            expect(
              group.pivot,
              equals(ForgePivot.zero),
              reason: 'Static group (bone==null) must have ForgePivot.zero',
            );
          } else {
            expect(
              catalog.bones.containsKey(group.bone),
              isTrue,
              reason: 'Unknown bone "${group.bone}" not in catalog.bones',
            );
            final bDef = catalog.bones[group.bone]!;
            expect(group.pivot.x, equals(bDef.x));
            expect(group.pivot.y, equals(bDef.y));
            expect(group.pivot.dx, equals(bDef.x.toDouble()));
            expect(group.pivot.dy, equals(bDef.y.toDouble()));
          }
        }
      }
    });

    test('Exact pivot coordinates for standard fantasy-v2 bones', () {
      // Build spec with all bone slots active
      final fullSpec = base
          .withPart('body', 'body_human')
          .withPart('held', 'held_staff')
          .withPart('offhand', 'off_shield');
      final rig = forgeRenderRig(fullSpec, catalog);

      final headGroup = rig.groups.firstWhere((g) => g.bone == 'head');
      expect(headGroup.pivot, equals(const ForgePivot(256, 138)));

      final armLGroup = rig.groups.firstWhere((g) => g.bone == 'armL');
      expect(armLGroup.pivot, equals(const ForgePivot(212, 177.2)));

      final armRGroup = rig.groups.firstWhere((g) => g.bone == 'armR');
      expect(armRGroup.pivot, equals(const ForgePivot(300, 177.2)));

      final itemRGroup = rig.groups.firstWhere((g) => g.bone == 'itemR');
      expect(itemRGroup.pivot, equals(const ForgePivot(330, 328.4)));

      final itemLGroup = rig.groups.firstWhere((g) => g.bone == 'itemL');
      expect(itemLGroup.pivot, equals(const ForgePivot(182, 328.4)));
    });
  });

  group('POZSUZ SVG Structure (No Baked Bone Rotations)', () {
    test(
        'POZSUZ: group SVGs never contain transform="rotate(" even under non-zero poses',
        () {
      // pose_cast applies armL: 70, armR: -48, head: -5
      final castSpec = base.withPart('pose', 'pose_cast');
      final rig = forgeRenderRig(castSpec, catalog);
      final staticSvg = forgeRender(castSpec, catalog);

      // Verify static rendering baked rotations
      expect(
        staticSvg.contains('rotate('),
        isTrue,
        reason: 'forgeRender must bake bone rotations in static SVG',
      );

      // Verify rig output groups are strictly POZSUZ (zero baked rotations)
      for (final group in rig.groups) {
        expect(
          group.svg.contains('rotate('),
          isFalse,
          reason:
              'Group for bone "${group.bone}" contains baked rotation transform!',
        );
        expect(
          group.svg.contains('transform="rotate'),
          isFalse,
          reason:
              'Group for bone "${group.bone}" contains transform="rotate" attribute!',
        );
      }

      // Verify rig.pose preserved the rotation angles for Flame animation
      expect(rig.pose['armL'], equals(70));
      expect(rig.pose['armR'], equals(-48));
      expect(rig.pose['head'], equals(-5));
    });

    test('Every group SVG is a valid standalone SVG document with viewBox', () {
      final rig = forgeRenderRig(base, catalog);
      for (final group in rig.groups) {
        expect(
          group.svg.startsWith(
            '<svg xmlns="http://www.w3.org/2000/svg" viewBox="0 0 512 512">',
          ),
          isTrue,
          reason: 'Group SVG must start with standard root svg tag',
        );
        expect(
          group.svg.endsWith('</svg>'),
          isTrue,
          reason: 'Group SVG must end with closing </svg>',
        );
      }
    });

    test(
        'Rasterizability: all group SVGs load cleanly via SvgStringLoader into 512x512 Pictures',
        () async {
      final specsToTest = [
        base,
        forgeApplyPreset(
          base,
          catalog.presets.firstWhere((p) => p.id == 'wizard'),
        ),
        forgeApplyPreset(
          base,
          catalog.presets.firstWhere((p) => p.id == 'rogue'),
        ),
        forgeRandomize(base, catalog, 'raster-test-1'),
      ];

      for (final spec in specsToTest) {
        final rig = forgeRenderRig(spec, catalog);
        for (final group in rig.groups) {
          final pictureInfo =
              await vg.loadPicture(SvgStringLoader(group.svg), null);
          expect(pictureInfo.size, const Size(512, 512));
          pictureInfo.picture.dispose();
        }
      }
    });
  });

  group('Generator Parameter Extraction (ForgeRigGenerator)', () {
    test('Stars generator extraction from bg_night', () {
      final spec = base.withPart('backdrop', 'bg_night');
      final rig = forgeRenderRig(spec, catalog);

      expect(rig.generators, isNotEmpty);
      final starGen = rig.generators.firstWhere(
        (g) => g.type == 'stars' || g.name == 'stars',
      );
      expect(starGen.count, equals(50));
      expect(starGen.slot, equals('backdrop'));
      expect(starGen.role, equals('fx'));
      expect(
        starGen.seed,
        startsWith('${forgeNormalize(spec, catalog).seed}:bg_night:'),
      );
      expect(starGen.color, matches(RegExp(r'^#[0-9a-f]{6}$')));
    });

    test('Runes generator extraction from aura_runes', () {
      final spec = base.withPart('aura', 'aura_runes');
      final rig = forgeRenderRig(spec, catalog);

      final runeGen = rig.generators.firstWhere(
        (g) => g.type == 'runes' || g.name == 'runes',
      );
      expect(runeGen.count, equals(8));
      expect(runeGen.radius, equals(212.0));
      expect(runeGen.slot, equals('aura'));
      expect(runeGen.role, equals('fx'));
    });

    test('Embers generator extraction from aura_embers', () {
      final spec = base.withPart('aura', 'aura_embers');
      final rig = forgeRenderRig(spec, catalog);

      final emberGen = rig.generators.firstWhere(
        (g) => g.type == 'embers' || g.name == 'embers',
      );
      expect(emberGen.count, equals(24));
      expect(emberGen.slot, equals('aura'));
    });

    test('Wisp generator extraction from fam_wisp', () {
      final spec = base.withPart('familiar', 'fam_wisp');
      final rig = forgeRenderRig(spec, catalog);

      final wispGen = rig.generators.firstWhere(
        (g) => g.type == 'wisp' || g.name == 'wisp',
      );
      expect(wispGen.slot, equals('familiar'));
      expect(wispGen.role, equals('fx'));
    });

    test(
        'Empty base spec without generator parts exports empty generators list',
        () {
      final rig = forgeRenderRig(base, catalog);
      expect(rig.generators, isEmpty);
    });
  });

  group('Equivalence Check: Recombined Groups vs Unposed forgeRender', () {
    test(
        'Equivalence: recombining group SVGs equals unposed forgeRender for base spec',
        () {
      final unposedSpec = base.withPart('pose', 'pose_stand');
      final rig = forgeRenderRig(unposedSpec, catalog);
      final recombined = _recombineRigSvg(rig);
      final direct = forgeRender(unposedSpec, catalog);

      expect(recombined, equals(direct));
    });

    test(
        'Equivalence: recombining group SVGs equals unposed forgeRender across all 18 presets',
        () {
      for (final preset in catalog.presets) {
        final presetSpec = forgeApplyPreset(base, preset);
        final unposedSpec = presetSpec.withPart('pose', 'pose_stand');
        final rig = forgeRenderRig(unposedSpec, catalog);
        final recombined = _recombineRigSvg(rig);
        final direct = forgeRender(unposedSpec, catalog);

        expect(
          recombined,
          equals(direct),
          reason: 'Equivalence failed for preset ${preset.id}',
        );
      }
    });

    test(
        'Equivalence under active pose: recombined rig equals unposed forgeRender',
        () {
      // Even when input spec has pose_cast, the rig groups are POZSUZ, so recombining
      // them produces the exact unposed render!
      final posedSpec = base.withPart('pose', 'pose_cast');
      final rig = forgeRenderRig(posedSpec, catalog);
      final recombined = _recombineRigSvg(rig);
      final unposedDirect =
          forgeRender(posedSpec.withPart('pose', 'pose_stand'), catalog);

      expect(recombined, equals(unposedDirect));
    });

    test('Equivalence across 15 randomized characters', () {
      for (var i = 0; i < 15; i++) {
        final spec = forgeRandomize(base, catalog, 'rand-eq-$i')
            .withPart('pose', 'pose_stand');
        final rig = forgeRenderRig(spec, catalog);
        final recombined = _recombineRigSvg(rig);
        final direct = forgeRender(spec, catalog);

        expect(
          recombined,
          equals(direct),
          reason: 'Equivalence failed for randomized seed rand-eq-$i',
        );
      }
    });
  });

  group('Zero-Regression & Invariant Protection', () {
    test('Calling forgeRenderRig does not mutate spec or catalog', () {
      final specBeforeJson = jsonEncode(base.toJson());
      final catalogBeforeBones = Map<String, dynamic>.from(catalog.bones);

      final _ = forgeRenderRig(base, catalog);

      final specAfterJson = jsonEncode(base.toJson());
      expect(specAfterJson, equals(specBeforeJson));
      expect(catalog.bones, equals(catalogBeforeBones));
    });

    test(
        'Static forgeRender output before vs after forgeRenderRig is byte-for-byte identical',
        () {
      final staticBefore = forgeRender(base, catalog);
      final _ = forgeRenderRig(base, catalog);
      final staticAfter = forgeRender(base, catalog);

      expect(staticAfter, equals(staticBefore));
    });
  });
}
