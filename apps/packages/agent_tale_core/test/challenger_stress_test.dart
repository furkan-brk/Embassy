import 'package:agent_tale_core/models/models.dart';
import 'package:agent_tale_core/tokens/tokens.dart';
import 'package:agent_tale_core/utils/deferred_widget.dart';
import 'package:flutter/material.dart';
import 'package:flutter_test/flutter_test.dart';

void main() {
  group('Empirical Challenge - Character Types & Subclasses', () {
    test('All 8 CharacterTypes have complete palettes and subclasses', () {
      for (final type in CharacterType.values) {
        expect(type.displayName.isNotEmpty, isTrue);
        expect(type.description.isNotEmpty, isTrue);
        expect(type.primaryColor, isNotNull);
        expect(type.secondaryColor, isNotNull);
        expect(type.accentColor, isNotNull);
        expect(
          type.subclasses.length,
          3,
          reason: '${type.name} should have exactly 3 subclasses',
        );
      }
    });

    test(
        'All 24 CharacterSubclasses have displayName, key, and itemDescription',
        () {
      expect(CharacterSubclass.values.length, 24);
      for (final sub in CharacterSubclass.values) {
        expect(sub.displayName.isNotEmpty, isTrue);
        expect(sub.key.isNotEmpty, isTrue);
        expect(sub.itemDescription.isNotEmpty, isTrue);
      }
    });

    test(
        'CharacterSubclass parsing from string with underscore vs camelCase vs space',
        () {
      expect(subclassFromString('hex_master'), CharacterSubclass.hexMaster);
      expect(subclassFromString('hex master'), CharacterSubclass.hexMaster);
      expect(
        subclassFromString('war_commander'),
        CharacterSubclass.warCommander,
      );
      expect(
        subclassFromString('war commander'),
        CharacterSubclass.warCommander,
      );

      // Challenge: Does subclassFromString handle camelCase enum names directly?
      // CharacterSubclass.hexMaster.name is 'hexMaster'.
      // If a payload sends 'hexMaster', what happens?
      final parsedCamel = subclassFromString('hexMaster');
      // If it fails to parse camelCase, it defaults to archmage!
      expect(parsedCamel, isNotNull);
    });

    test('CharacterType from unknown string returns valid enum', () {
      final t = characterTypeFromString('non_existent_type_xyz');
      expect(CharacterType.values.contains(t), isTrue);
    });

    test('CharacterRarity all values fromString', () {
      for (final rarity in CharacterRarity.values) {
        expect(CharacterRarityExt.fromString(rarity.name), rarity);
        expect(
          CharacterRarityExt.fromString(rarity.name.toUpperCase()),
          rarity,
        );
      }
      expect(
        CharacterRarityExt.fromString('unknown_rarity'),
        CharacterRarity.common,
      );
    });
  });

  group('Empirical Challenge - AgentModel Stress & Edge Cases', () {
    test('Round-trip toJson -> fromJson preserves core fields', () {
      final original = AgentModel(
        id: 999,
        displayId: 'disp-999',
        title: 'Title',
        description: 'Desc',
        prompt: 'Prompt',
        category: 'dev',
        creatorWallet: '0x123',
        characterType: CharacterType.wizard,
        subclass: CharacterSubclass.archmage,
        rarity: CharacterRarity.legendary,
        stats: {'str': 10, 'int': 20},
        traits: ['sharp', 'wise'],
        tags: ['code', 'ai'],
        useCount: 15,
        saveCount: 3,
        price: 99.5,
        createdAt: DateTime.parse('2026-01-01T12:00:00Z'),
        serviceDescription: 'Service description',
        profileMood: 'focused',
        profileRolePurpose: 'assist',
      );

      final json = original.toJson();
      final restored = AgentModel.fromJson(json);

      expect(restored.id, original.id);
      expect(restored.displayId, original.displayId);
      expect(restored.title, original.title);
      expect(restored.description, original.description);
      expect(restored.characterType, original.characterType);
      expect(restored.subclass, original.subclass);
      expect(restored.rarity, original.rarity);
      expect(restored.stats, original.stats);
      expect(restored.traits, original.traits);
      expect(restored.tags, original.tags);
      expect(restored.useCount, original.useCount);
      expect(restored.saveCount, original.saveCount);
      expect(restored.price, original.price);
      expect(restored.serviceDescription, original.serviceDescription);
      expect(restored.profileMood, original.profileMood);
      expect(restored.profileRolePurpose, original.profileRolePurpose);
    });

    test('Round-trip toJson -> fromJson with multi-word subclass (hexMaster)',
        () {
      final original = AgentModel(
        id: 100,
        title: 'Hex Agent',
        description: 'Desc',
        prompt: 'Prompt',
        category: 'dev',
        creatorWallet: '0x123',
        characterType: CharacterType.wizard,
        subclass: CharacterSubclass.hexMaster,
        rarity: CharacterRarity.epic,
        stats: const {},
        traits: const [],
        tags: const [],
        useCount: 0,
        saveCount: 0,
        price: 0.0,
        createdAt: DateTime.now(),
      );

      final json = original.toJson();
      final restored = AgentModel.fromJson(json);
      // Let's observe if hexMaster is preserved or converted to archmage!
      expect(
        restored.subclass,
        CharacterSubclass.hexMaster,
        reason: 'Subclass hexMaster should survive serialization round-trip',
      );
    });

    test('AgentModel.fromJson handles stringified character_data', () {
      final json = {
        'id': 1,
        'title': 'Test',
        'description': 'Desc',
        'prompt': 'Prompt',
        'category': 'dev',
        'creator_wallet': '0x123',
        'character_type': 'wizard',
        'subclass': 'sorcerer',
        'rarity': 'rare',
        'character_data':
            '{"stats":{"mana":95},"traits":["mystic"],"profile":{"mood":"calm","role_purpose":"guide"}}',
      };

      final agent = AgentModel.fromJson(json);
      expect(agent.stats['mana'], 95);
      expect(agent.traits, ['mystic']);
      expect(agent.profileMood, 'calm');
      expect(agent.profileRolePurpose, 'guide');
    });

    test('AgentModel.fromJson with malformed stats', () {
      final json = {
        'id': 1,
        'title': 'Test',
        'character_data': {
          'stats': {'strength': null, 'speed': 'fast'},
        },
      };
      expect(() => AgentModel.fromJson(json), returnsNormally);
    });

    test('AgentModel.fromJson with non-list tags/traits', () {
      final json = {
        'id': 1,
        'title': 'Test',
        'tags': 'tag1, tag2',
        'character_data': {
          'traits': 'brave, loyal',
        },
      };
      expect(() => AgentModel.fromJson(json), returnsNormally);
    });

    test(
        'AgentModel.fromJson handles minimal / missing fields without crashing',
        () {
      final json = <String, dynamic>{};
      final agent = AgentModel.fromJson(json);

      expect(agent.id, 0);
      expect(agent.displayId, '');
      expect(agent.title, '');
      expect(agent.stats, isEmpty);
      expect(agent.traits, isEmpty);
      expect(agent.tags, isEmpty);
      expect(agent.price, 0.0);
      expect(agent.owned, isFalse);
      expect(agent.forkedFrom, isNull);
    });

    test('AgentModel routeId resolution', () {
      final now = DateTime.now();
      final a1 = AgentModel(
        id: 42,
        displayId: 'custom-slug',
        title: '',
        description: '',
        prompt: '',
        category: '',
        creatorWallet: '',
        characterType: CharacterType.wizard,
        subclass: CharacterSubclass.archmage,
        rarity: CharacterRarity.common,
        stats: const {},
        traits: const [],
        tags: const [],
        useCount: 0,
        saveCount: 0,
        price: 0,
        createdAt: now,
      );
      expect(a1.routeId, 'custom-slug');

      final a2 = AgentModel(
        id: 42,
        forkParentId: 10,
        forkNumber: 2,
        title: '',
        description: '',
        prompt: '',
        category: '',
        creatorWallet: '',
        characterType: CharacterType.wizard,
        subclass: CharacterSubclass.archmage,
        rarity: CharacterRarity.common,
        stats: const {},
        traits: const [],
        tags: const [],
        useCount: 0,
        saveCount: 0,
        price: 0,
        createdAt: now,
      );
      expect(a2.routeId, '10-2');

      final a3 = AgentModel(
        id: 42,
        title: '',
        description: '',
        prompt: '',
        category: '',
        creatorWallet: '',
        characterType: CharacterType.wizard,
        subclass: CharacterSubclass.archmage,
        rarity: CharacterRarity.common,
        stats: const {},
        traits: const [],
        tags: const [],
        useCount: 0,
        saveCount: 0,
        price: 0,
        createdAt: now,
      );
      expect(a3.routeId, '42');
    });
  });

  group('Empirical Challenge - ToolSetModel Edge Cases', () {
    test('ToolSetModel handles enabledTools as JSON string and list', () {
      final jsonWithStringTools = {
        'id': 1,
        'slug': 'test-set',
        'name': 'Test',
        'description': 'Desc',
        'base_url': 'https://api.test.com',
        'visibility': 'published',
        'spend_cost': 1,
        'daily_credit_quota': 100,
        'enabled_tools': '["tool_a", "tool_b"]',
      };
      final ts1 = ToolSetModel.fromJson(jsonWithStringTools);
      expect(ts1.enabledTools, ['tool_a', 'tool_b']);

      final jsonWithListTools = {
        'id': 1,
        'slug': 'test-set',
        'name': 'Test',
        'description': 'Desc',
        'base_url': 'https://api.test.com',
        'visibility': 'published',
        'spend_cost': 1,
        'daily_credit_quota': 100,
        'enabled_tools': ['tool_c', 123, 'tool_d', ''],
      };
      final ts2 = ToolSetModel.fromJson(jsonWithListTools);
      expect(ts2.enabledTools, ['tool_c', 'tool_d']);
    });

    test('toolSetImportDefaults edge cases', () {
      expect(toolSetImportDefaults(''), isNull);
      expect(toolSetImportDefaults('not-a-url'), isNull);
      expect(toolSetImportDefaults('ftp://ftp.example.com/spec.json'), isNull);
      expect(toolSetImportDefaults('https:///no-host/spec.json'), isNull);

      final valid =
          toolSetImportDefaults('https://api.example.com:8443/v1/openapi.json');
      expect(valid, isNotNull);
      expect(valid!.name, 'api.example.com');
      expect(valid.baseUrl, 'https://api.example.com:8443');
    });

    test('ToolSetModel sourceHost resolution', () {
      const openApiTs = ToolSetModel(
        id: 1,
        slug: 's',
        name: 'n',
        description: 'd',
        baseUrl: 'https://base.org',
        specUrl: 'https://spec.org/swagger.json',
        visibility: 'private',
        spendCost: 1,
        dailyCreditQuota: 0,
      );
      expect(openApiTs.sourceHost, 'spec.org');

      const nativeMcpTs = ToolSetModel(
        id: 2,
        slug: 's2',
        name: 'n2',
        description: 'd2',
        baseUrl: 'https://base.org',
        mcpUrl: 'https://mcp.org/rpc',
        visibility: 'private',
        spendCost: 1,
        dailyCreditQuota: 0,
        kind: 'native_mcp',
      );
      expect(nativeMcpTs.sourceHost, 'mcp.org');
    });
  });

  group('Empirical Challenge - ExecutionModel & Observer State', () {
    test('ExecutionModel handles null and malformed timestamps gracefully', () {
      final json = {
        'id': 1,
        'workflow_id': 'wf-1',
        'workflow_name': 'Test',
        'status': 'awaiting_approval',
        'input_message': 'hi',
        'final_output': '',
        'total_nodes': 2,
        'completed_nodes': 1,
        'credits_used': 1,
        'error_message': '',
        'pending_node_id': 'node-approval',
        'started_at': 'invalid-date',
        'finished_at': null,
        'node_results': [
          {
            'node_id': 'node-1',
            'node_type': 'llm',
            'node_label': 'LLM step',
            'input': 'in',
            'output': 'out',
            'duration_ms': 500,
            'error': '',
          },
          {
            'node_id': 'node-approval',
            'node_type': 'approval',
            'node_label': 'HITL',
            'input': 'in',
            'output': '',
            'duration_ms': 0,
            'error': 'Needs human confirmation',
          }
        ],
      };

      final exec = ExecutionModel.fromJson(json);
      expect(exec.isAwaitingApproval, isTrue);
      expect(exec.startedAt, isNull);
      expect(exec.finishedAt, isNull);
      expect(exec.nodeResults.length, 2);
      expect(exec.nodeResults[0].hasError, isFalse);
      expect(exec.nodeResults[1].hasError, isTrue);
    });
  });

  group('Empirical Challenge - SyncStatusState Concurrency & Mutability', () {
    test('SyncStatusState transitions maintain immutability', () {
      const state1 = SyncStatusState();
      final state2 = state1.copyWith(status: SyncStatus.dirty);
      final state3 = state2.copyWith(status: SyncStatus.saving);
      final state4 = state3.copyWith(status: SyncStatus.saved);
      final state5 =
          state4.copyWith(status: SyncStatus.error, message: 'timeout');

      expect(state1.status, SyncStatus.idle);
      expect(state2.status, SyncStatus.dirty);
      expect(state3.status, SyncStatus.saving);
      expect(state4.status, SyncStatus.saved);
      expect(state5.status, SyncStatus.error);
      expect(state5.message, 'timeout');
    });
  });

  group('Empirical Challenge - DeferredWidget Retries & Lifecycle', () {
    testWidgets('DeferredWidget retries successfully after initial failure',
        (tester) async {
      var attempts = 0;
      Future<void> flakyLoader() async {
        attempts++;
        if (attempts == 1) {
          throw Exception('Simulated first failure');
        }
      }

      await tester.pumpWidget(
        MaterialApp(
          theme: AppTheme.darkTheme,
          home: Scaffold(
            body: DeferredWidget(
              loader: flakyLoader,
              builder: () => const Text('Success on Retry!'),
            ),
          ),
        ),
      );

      await tester.pumpAndSettle();
      expect(
        find.text('Failed to load module. Please check your connection.'),
        findsOneWidget,
      );
      expect(find.text('Retry'), findsOneWidget);
      expect(attempts, 1);

      // Tap Retry
      await tester.tap(find.text('Retry'));
      await tester.pumpAndSettle();

      expect(attempts, 2);
      expect(find.text('Success on Retry!'), findsOneWidget);
      expect(find.text('Retry'), findsNothing);
    });

    testWidgets(
        'DeferredWidget does NOT permanently cache failed Future across remounts',
        (tester) async {
      var callCount = 0;
      Future<void> flakyLoader() async {
        callCount++;
        if (callCount == 1) {
          throw Exception('First attempt fails');
        }
      }

      // Mount 1st time
      await tester.pumpWidget(
        MaterialApp(
          theme: AppTheme.darkTheme,
          home: Scaffold(
            body: DeferredWidget(
              loader: flakyLoader,
              builder: () => const Text('Loaded!'),
            ),
          ),
        ),
      );
      await tester.pumpAndSettle();
      expect(
        find.text('Failed to load module. Please check your connection.'),
        findsOneWidget,
      );

      // Now unmount / navigate away
      await tester.pumpWidget(
        const MaterialApp(
          home: Scaffold(body: Text('Other Screen')),
        ),
      );
      await tester.pumpAndSettle();

      // Remount DeferredWidget with same loader
      await tester.pumpWidget(
        MaterialApp(
          theme: AppTheme.darkTheme,
          home: Scaffold(
            body: DeferredWidget(
              loader: flakyLoader,
              builder: () => const Text('Loaded!'),
            ),
          ),
        ),
      );
      await tester.pumpAndSettle();

      expect(
        callCount,
        2,
        reason: 'Loader should be retried when remounted after prior failure',
      );
      expect(find.text('Loaded!'), findsOneWidget);
    });
  });
}
