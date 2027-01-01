import 'dart:convert';
import 'dart:io';

import 'package:agent_tale_forge/agent_tale_forge.dart';
import 'package:flutter_test/flutter_test.dart';

void main() {
  final flat = ForgeCatalog.fromJson(
    jsonDecode(
      File('assets/packs/flat-ink/flat-ink.json').readAsStringSync(),
    ) as Map<String, dynamic>,
  );
  final fantasy = ForgeCatalog.fromJson(
    jsonDecode(File('assets/catalog/fantasy-v2.json').readAsStringSync())
        as Map<String, dynamic>,
  );

  List<ForgeAgent> agents(int n) => [
        for (var i = 0; i < n; i++)
          ForgeAgent(
            id: 'a$i',
            name: 'Agent $i',
            category: const ['qa', 'dev', 'design', 'utility'][i % 4],
          ),
      ];

  test('every generated flat-ink character is valid', () {
    for (final a in agents(400)) {
      final spec = forgePackCharacterForAgent(a, flat).spec;
      expect(forgeValidate(spec, flat), isEmpty, reason: a.id);
      expect(spec.catalog, '${flat.id}@${flat.version}');
    }
  });

  test('deterministic per agent, varied across agents', () {
    final specs = [
      for (final a in agents(300))
        forgeCanonicalJson(forgePackCharacterForAgent(a, flat).spec.toJson()),
    ];
    expect(specs.toSet().length, greaterThan(290));
    final again = forgePackCharacterForAgent(agents(1).first, flat).spec;
    expect(forgeCanonicalJson(again.toJson()), specs.first);
  });

  test('both bodies appear and never wear a face of the other body', () {
    final bodies = <String>{};
    for (final a in agents(200)) {
      final spec = forgePackCharacterForAgent(a, flat).spec;
      bodies.add(spec.slots['body']!);
      expect(forgeConflictsWith(spec, flat, spec.slots['face']!), isEmpty);
    }
    expect(bodies, hasLength(2));
  });

  test('held item follows the agent domain', () {
    var security = 0, held = 0;
    for (var i = 0; i < 200; i++) {
      final a = ForgeAgent(
        id: 's$i',
        name: 'Firewall Auditor $i',
        description: 'security pentest and vulnerability review',
        category: 'qa',
      );
      final part =
          flat.part(forgePackCharacterForAgent(a, flat).spec.slots['held']);
      if (part == null) continue;
      held++;
      if (part.tags.contains('security')) security++;
    }
    expect(security / held, greaterThan(0.7));
  });

  test('domains come from text first, category as fallback', () {
    final d = forgePackAgentDomains(
      const ForgeAgent(
        id: '1',
        name: 'SQL Dashboard Builder',
        category: 'dev',
      ),
    );
    expect(d['data'], greaterThan(d['code']!));
    expect(
      forgePackAgentDomains(const ForgeAgent(id: '2', name: 'Helper')),
      containsPair('integration', 1.0),
    );
  });

  test('forgeAutoCharacter keeps the JS-locked generator for fantasy-v2', () {
    final a = agents(1).first;
    expect(
      forgeCanonicalJson(forgeAutoCharacter(a, fantasy).spec.toJson()),
      forgeCanonicalJson(forgeCharacterForAgent(a, fantasy).spec.toJson()),
    );
    expect(forgeAutoCharacter(a, flat).spec.catalog, startsWith(flat.id));
  });

  test('ForgeAvatar detects PNG style packs', () {
    expect(ForgeAvatar.isRasterCatalog(flat), isTrue);
    expect(ForgeAvatar.isRasterCatalog(fantasy), isFalse);
  });

  group('AI (packs)', () {
    final male = forgePackCharacterForAgent(
      const ForgeAgent(id: 'm', name: 'Guard', category: 'qa'),
      flat,
    )
        .spec
        .withPart('body', 'flat_body_base_01')
        .withPart('face', 'flat_face_veteran_01')
        .withPart('beard', 'flat_beard_full_01');

    test('digest lists constraints and option ids; fantasy keeps JS digest',
        () {
      final d = forgeCatalogDigestFor(flat);
      expect(d, contains('CONSTRAINTS'));
      expect(d, contains('flat_body_base_f_01 never with:'));
      expect(d, contains('palette.primary'));
      expect(forgeCatalogDigestFor(fantasy), forgeCatalogDigest(fantasy));
    });

    test('"make her a woman" keeps the female body and swaps face and beard',
        () {
      final reply = forgeRepairLlmReply(
        '{"slots":{"body":"flat_body_base_f_01"}}',
        flat,
        male,
      );
      final r = forgeParseLlmResponse(reply, flat, male);
      expect(r.ok, isTrue);
      expect(r.spec.slots['body'], 'flat_body_base_f_01');
      expect(flat.part(r.spec.slots['face'])!.tags, contains('female'));
      expect(r.spec.slots['beard'], isNull);
    });

    test('part in the wrong slot moves to its own slot; "null" means null', () {
      final reply = forgeRepairLlmReply(
        '{"slots":{"held":"flat_offhand_round_01","beard":"null"}}',
        flat,
        male,
      );
      final r = forgeParseLlmResponse(reply, flat, male);
      expect(r.spec.slots['offhand'], 'flat_offhand_round_01');
      expect(r.spec.slots['held'], male.slots['held']);
      expect(r.spec.slots['beard'], isNull);
      expect(r.dropped, isEmpty);
    });

    test('fantasy replies and non-JSON pass through untouched', () {
      const reply = '{"slots":{"held":"held_quill"}}';
      expect(forgeRepairLlmReply(reply, fantasy, male), reply);
      expect(forgeRepairLlmReply('sorry', flat, male), 'sorry');
    });
  });
}
