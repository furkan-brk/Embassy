import 'package:agent_tale_core/agent_tale_core.dart';
import 'package:flutter/material.dart';
import 'package:flutter_test/flutter_test.dart';

void main() {
  group('Empirical Challenge R2 - Subclass Round-Trip Exhaustive (All 24)', () {
    test('All 24 subclasses survive toJson -> fromJson round-trip perfectly',
        () {
      for (final sub in CharacterSubclass.values) {
        final agent = AgentModel(
          id: 1,
          title: 'Agent with ${sub.name}',
          description: 'Desc',
          prompt: 'Prompt',
          category: 'dev',
          creatorWallet: '0x123',
          characterType: CharacterType.wizard,
          subclass: sub,
          rarity: CharacterRarity.rare,
          stats: const {},
          traits: const [],
          tags: const [],
          useCount: 0,
          saveCount: 0,
          price: 0.0,
          createdAt: DateTime(2026),
        );

        final json = agent.toJson();
        final restored = AgentModel.fromJson(json);

        expect(
          restored.subclass,
          sub,
          reason:
              'Subclass ${sub.name} (key: ${sub.key}) failed round-trip! Expected $sub, got ${restored.subclass}',
        );
      }
    });

    test(
        'subclassFromString handles snake_case, camelCase, kebab-case, spaces, and UPPERCASE',
        () {
      final variations = {
        'hex_master': CharacterSubclass.hexMaster,
        'hexMaster': CharacterSubclass.hexMaster,
        'HexMaster': CharacterSubclass.hexMaster,
        'HEX_MASTER': CharacterSubclass.hexMaster,
        'hex master': CharacterSubclass.hexMaster,
        'hex-master': CharacterSubclass.hexMaster,
        'war_commander': CharacterSubclass.warCommander,
        'warCommander': CharacterSubclass.warCommander,
        'WarCommander': CharacterSubclass.warCommander,
        'WAR_COMMANDER': CharacterSubclass.warCommander,
        'war commander': CharacterSubclass.warCommander,
        'war-commander': CharacterSubclass.warCommander,
      };

      for (final entry in variations.entries) {
        expect(
          subclassFromString(entry.key),
          entry.value,
          reason: 'Failed to parse "${entry.key}" to ${entry.value}',
        );
      }
    });
  });

  group('Empirical Challenge R2 - Extreme Deserialization Stress', () {
    test('AgentModel.fromJson handles pathological character_data', () {
      final json = <String, dynamic>{
        'id': 999, // int
        'title': null,
        'price': 49, // int instead of double
        'tags': 12345, // int instead of list/string
        'character_data': '{invalid json syntax...',
      };

      final agent = AgentModel.fromJson(json);
      expect(agent.id, 999);
      expect(agent.title, '');
      expect(agent.price, 49.0);
      expect(agent.tags, ['12345']);
      expect(agent.stats, isEmpty);
      expect(agent.traits, isEmpty);
    });

    test('AgentModel.fromJson handles mixed and null stats values', () {
      final json = <String, dynamic>{
        'id': 1,
        'character_data': {
          'stats': {
            'mana': 100,
            'speed': '50',
            'agility': null,
            'invalid': 'not-a-number',
            'float': 42.7,
          },
        },
      };

      final agent = AgentModel.fromJson(json);
      expect(agent.stats['mana'], 100);
      expect(agent.stats['speed'], 50);
      expect(agent.stats['agility'], 0);
      expect(agent.stats['invalid'], 0);
      expect(agent.stats['float'], 42);
    });
  });

  group('Empirical Challenge R2 - DeferredWidget Error Eviction & Caching', () {
    testWidgets(
        'DeferredWidget caches successful load and does not re-invoke loader',
        (tester) async {
      var callCount = 0;
      Future<void> successfulLoader() async {
        callCount++;
      }

      // First mount
      await tester.pumpWidget(
        MaterialApp(
          home: Scaffold(
            body: DeferredWidget(
              loader: successfulLoader,
              builder: () => const Text('Success 1'),
            ),
          ),
        ),
      );
      await tester.pumpAndSettle();
      expect(find.text('Success 1'), findsOneWidget);
      expect(callCount, 1);

      // Unmount
      await tester
          .pumpWidget(const MaterialApp(home: Scaffold(body: Text('Idle'))));
      await tester.pumpAndSettle();

      // Second mount with same loader
      await tester.pumpWidget(
        MaterialApp(
          home: Scaffold(
            body: DeferredWidget(
              loader: successfulLoader,
              builder: () => const Text('Success 2'),
            ),
          ),
        ),
      );
      await tester.pumpAndSettle();
      expect(find.text('Success 2'), findsOneWidget);
      // Loader should NOT be called again because the prior load succeeded
      expect(
        callCount,
        1,
        reason: 'Successful load must remain cached in memory',
      );
    });

    testWidgets(
        'DeferredWidget evicts on failure and retries on subsequent remount',
        (tester) async {
      var callCount = 0;
      Future<void> flakyLoader() async {
        callCount++;
        if (callCount < 3) {
          throw Exception('Attempt $callCount failed');
        }
      }

      // Attempt 1: Fails
      await tester.pumpWidget(
        MaterialApp(
          home: Scaffold(
            body: DeferredWidget(
              loader: flakyLoader,
              builder: () => const Text('Success'),
            ),
          ),
        ),
      );
      await tester.pumpAndSettle();
      expect(find.text('Retry'), findsOneWidget);
      expect(callCount, 1);

      // Navigate away
      await tester
          .pumpWidget(const MaterialApp(home: Scaffold(body: Text('Other'))));
      await tester.pumpAndSettle();

      // Attempt 2: Remount - Fails again
      await tester.pumpWidget(
        MaterialApp(
          home: Scaffold(
            body: DeferredWidget(
              loader: flakyLoader,
              builder: () => const Text('Success'),
            ),
          ),
        ),
      );
      await tester.pumpAndSettle();
      expect(find.text('Retry'), findsOneWidget);
      expect(callCount, 2);

      // Navigate away
      await tester
          .pumpWidget(const MaterialApp(home: Scaffold(body: Text('Other'))));
      await tester.pumpAndSettle();

      // Attempt 3: Remount - Succeeds!
      await tester.pumpWidget(
        MaterialApp(
          home: Scaffold(
            body: DeferredWidget(
              loader: flakyLoader,
              builder: () => const Text('Success!'),
            ),
          ),
        ),
      );
      await tester.pumpAndSettle();
      expect(find.text('Success!'), findsOneWidget);
      expect(callCount, 3);
    });
  });

  group('Empirical Challenge R2 - Public Contract & Token Completeness', () {
    test('Public barrel export exposes all essential tokens and contracts', () {
      expect(AppColors.dark.bg, isNotNull);
      expect(AppColors.light.bg, isNotNull);
      expect(AppBreakpoints.mobile, 600);
      expect(AppBreakpoints.narrow, 768);
      expect(AppBreakpoints.medium, 900);
      expect(AppBreakpoints.tablet, 1024);
      expect(AppSpacing.screenH(375), isPositive);
      expect(AppSpacing.screenH(1200), isPositive);
      expect(ApiService.instance, isNotNull);
      expect(LocalKvStore.instance, isNotNull);
    });
  });
}
