import 'package:agent_tale_core/models/models.dart';
import 'package:flutter_test/flutter_test.dart';

void main() {
  group('AgentModel.forgeSpec (character_data.forge)', () {
    const spec = {
      'schema': 'forge-spec/v1',
      'catalog': 'fantasy-v2@1',
      'slots': {'body': 'body_human'},
      'palette': {'primary': '#5b2a86'},
      'seed': 'agent:7',
    };

    test('parsed from character_data and kept through toJson', () {
      final a = AgentModel.fromJson({
        'id': 7,
        'title': 'Forge test',
        'character_data': {
          'stats': {'int': 3},
          'forge': spec,
        },
      });
      expect(a.forgeSpec?['catalog'], 'fantasy-v2@1');
      final back = AgentModel.fromJson(a.toJson());
      expect(back.forgeSpec, spec);
      expect(back.stats['int'], 3);
    });

    test('absent or malformed forge → null', () {
      expect(
        AgentModel.fromJson({'id': 1, 'character_data': '{}'}).forgeSpec,
        isNull,
      );
      expect(
        AgentModel.fromJson({
          'id': 1,
          'character_data': {'forge': 'x'},
        }).forgeSpec,
        isNull,
      );
    });

    test('copyWith keeps, replaces or clears the spec', () {
      final a = AgentModel.fromJson({
        'id': 7,
        'character_data': {'forge': spec},
      });
      expect(a.copyWith(title: 'x').forgeSpec, spec);
      final other = {...spec, 'seed': 'agent:8'};
      expect(a.copyWith(forgeSpec: other).forgeSpec, other);
      expect(a.copyWith(clearForgeSpec: true).forgeSpec, isNull);
    });
  });

  group('Core Models', () {
    test('CharacterType and CharacterRarity properties', () {
      expect(CharacterType.values.length, 8);
      expect(CharacterRarity.values.length, 5);

      expect(CharacterType.guardian.displayName, 'Guardian');
      expect(CharacterRarity.legendary.displayName, 'Legendary');
    });

    test('AgentModel fromJson and toJson', () {
      final json = {
        'id': 42,
        'title': 'Test Agent',
        'description': 'A tested agent',
        'prompt': 'Prompt text',
        'creator_wallet': '0x1234567890123456789012345678901234567890',
        'character_type': 'guardian',
        'rarity': 'epic',
        'price': 100,
        'save_count': 5,
        'image_url': '/api/v1/images/42.png',
        'status': 'active',
        'image_status': 'ready',
        'is_public': true,
      };

      final agent = AgentModel.fromJson(json);
      expect(agent.id, 42);
      expect(agent.title, 'Test Agent');
      expect(agent.characterType, CharacterType.guardian);
      expect(agent.rarity, CharacterRarity.epic);
      expect(agent.price, 100.0);
      expect(agent.saveCount, 5);
      expect(agent.imageStatus, 'ready');
    });

    test('SyncStatusState behavior', () {
      const initial = SyncStatusState();
      expect(initial.isIdle, isTrue);
      expect(initial.isDirty, isFalse);

      final dirty = initial.copyWith(status: SyncStatus.dirty);
      expect(dirty.isDirty, isTrue);

      final saving = dirty.copyWith(status: SyncStatus.saving);
      expect(saving.isSaving, isTrue);

      final now = DateTime.now();
      final saved =
          saving.copyWith(status: SyncStatus.saved, lastSyncedAt: now);
      expect(saved.isSaved, isTrue);
      expect(saved.lastSyncedAt, now);

      final error = saved.copyWith(status: SyncStatus.error, message: 'Failed');
      expect(error.isError, isTrue);
      expect(error.message, 'Failed');
    });

    test('ToolSetModel fromJson', () {
      final json = {
        'id': 1,
        'slug': 'web-search',
        'name': 'Web Search',
        'description': 'Search the web',
        'base_url': 'https://api.search.com',
        'visibility': 'published',
        'spend_cost': 2,
        'daily_credit_quota': 50,
      };

      final toolset = ToolSetModel.fromJson(json);
      expect(toolset.id, 1);
      expect(toolset.slug, 'web-search');
      expect(toolset.name, 'Web Search');
      expect(toolset.isPublished, isTrue);
      expect(toolset.spendCost, 2);
    });

    test('ExecutionModel fromJson', () {
      final json = {
        'id': 10,
        'workflow_id': 'wf-123',
        'workflow_name': 'My Workflow',
        'status': 'completed',
        'input_message': 'hello',
        'final_output': 'world',
        'total_nodes': 3,
        'completed_nodes': 3,
        'credits_used': 5,
        'error_message': '',
        'pending_node_id': '',
        'node_results': [
          {
            'node_id': 'n1',
            'node_type': 'prompt',
            'node_label': 'Prompt 1',
            'input': 'in',
            'output': 'out',
            'duration_ms': 120,
            'error': '',
          }
        ],
      };

      final exec = ExecutionModel.fromJson(json);
      expect(exec.id, 10);
      expect(exec.workflowId, 'wf-123');
      expect(exec.nodeResults.length, 1);
      expect(exec.nodeResults.first.nodeId, 'n1');
      expect(exec.nodeResults.first.hasError, isFalse);
      expect(exec.isAwaitingApproval, isFalse);
    });
  });
}
