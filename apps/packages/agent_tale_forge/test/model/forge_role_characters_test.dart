// Every agent type Dungeon Master can put on a team has one fixed character.
import 'dart:convert';
import 'dart:io';

import 'package:agent_tale_forge/agent_tale_forge.dart';
import 'package:flutter_test/flutter_test.dart';

void main() {
  final catalog = ForgeCatalog.fromJson(
    jsonDecode(
      File('assets/packs/flat-ink/flat-ink.json').readAsStringSync(),
    ) as Map<String, dynamic>,
  );

  test('eight types, each valid, fixed and different', () {
    expect(forgeRoleTypes, {
      'wizard',
      'strategist',
      'oracle',
      'guardian',
      'artisan',
      'bard',
      'scholar',
      'merchant',
    });
    final looks = <String>{};
    for (final type in forgeRoleTypes) {
      final spec = forgeRoleCharacter(type, catalog)!;
      expect(forgeValidate(spec, catalog), isEmpty, reason: type);
      final again = forgeRoleCharacter(' ${type.toUpperCase()}', catalog)!;
      expect(again.slots, spec.slots);
      expect(again.palette, spec.palette);
      looks.add('${spec.slots}${spec.palette}');
    }
    expect(looks, hasLength(8));
  });

  test('an unknown type has none', () {
    expect(forgeRoleCharacter('dragon', catalog), isNull);
    expect(forgeRoleCharacter('', catalog), isNull);
  });
}
