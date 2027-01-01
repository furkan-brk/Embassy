import 'dart:convert';
import 'dart:io';

import 'package:agent_tale_forge/agent_tale_forge.dart';
import 'package:flutter/material.dart';
import 'package:flutter_svg/flutter_svg.dart';
import 'package:flutter_test/flutter_test.dart';

void main() {
  TestWidgetsFlutterBinding.ensureInitialized();
  final catalog = ForgeCatalog.fromJson(
    jsonDecode(File('assets/catalog/fantasy-v2.json').readAsStringSync())
        as Map<String, dynamic>,
  );
  final base = forgeEmptySpec(catalog, 'agent-1287');

  test('her parça ve her poz flutter_svg ile hatasız çiziliyor', () async {
    final specs = [
      base,
      for (final p in catalog.presets) forgeApplyPreset(base, p),
      for (var i = 0; i < 30; i++) forgeRandomize(base, catalog, 'svg-$i'),
      for (final p in catalog.parts) base.withPart(p.slot, p.id),
    ];
    for (final s in specs) {
      final info =
          await vg.loadPicture(SvgStringLoader(forgeRender(s, catalog)), null);
      expect(info.size, const Size(512, 512));
      info.picture.dispose();
    }
  });

  testWidgets('ForgeAvatar odak kutusuyla çiziliyor', (tester) async {
    await tester.pumpWidget(
      MaterialApp(
        home: Center(
          child: ForgeAvatar(
            spec: base,
            catalog: catalog,
            size: 96,
            focus: ForgeAvatar.parseFocus(catalog.slot('face')!.focus),
          ),
        ),
      ),
    );
    expect(find.byType(SvgPicture), findsOneWidget);
    expect(tester.getSize(find.byType(ForgeAvatar)), const Size(96, 96));
  });

  test('controller: parça, renk, geri al / yinele, kilit, öneri', () {
    final c = ForgeController(catalog, initial: base);
    final commits = <ForgeSpec>[];
    c.onCommit = commits.add;
    c.setPart('held', 'held_sword');
    expect(c.spec.slots['held'], 'held_sword');
    c.setColor('primary', '#123456');
    expect(c.spec.palette['primary'], '#123456');
    c.undo();
    expect(c.spec.palette['primary'], isNot('#123456'));
    c.redo();
    expect(c.spec.palette['primary'], '#123456');
    expect(commits, hasLength(2));

    c.toggleLock('held');
    for (var i = 0; i < 10; i++) {
      c.randomizeUnlocked('r$i');
      expect(c.spec.slots['held'], 'held_sword');
    }

    c.describe('asası olan sakallı bir büyücü');
    expect(c.hasGhost, isTrue);
    c.applyGhost();
    expect(c.hasGhost, isFalse);
    expect(forgeValidate(c.spec, catalog), isEmpty);
  });

  test('characterForAgent → geçerli karakter, controller.load kabul eder', () {
    const agent = ForgeAgent(
      id: '42',
      name: 'Firewall Auditor',
      description: 'security review',
      category: 'qa',
    );
    final r = forgeCharacterForAgent(agent, catalog);
    expect(r.role, 'guardian');
    final c = ForgeController(catalog);
    expect(c.load(r.spec), isEmpty);
    expect(
      c.load(r.spec.withPart('held', 'held_laser')).map((e) => e.code),
      contains('unknown_part'),
    );
  });

  group('ForgeController.describeWithLlmReply', () {
    String otherPart(ForgeSpec spec, String slot) => catalog
        .partsForSlot(slot)
        .firstWhere((p) => p.id != forgeNormalize(spec, catalog).slots[slot])
        .id;

    test('geçerli yanıt önizleme kurar, farkları çip olarak listeler', () {
      final c = ForgeController(catalog, initial: base);
      final outfit = otherPart(c.spec, 'outfit');
      final r = c.describeWithLlmReply(
        'Sure! {"slots":{"outfit":"$outfit","nope":"x"}} done',
      );
      expect(r.applied, isTrue);
      expect(r.dropped, contains('bilinmeyen slot nope'));
      expect(c.hasGhost, isTrue);
      expect(c.shown.slots['outfit'], outfit);
      expect(c.shown.seed, c.spec.seed);
      expect(c.ghostMatches.single.kind, 'part');
      expect(c.ghostMatches.single.slot, 'outfit');
      expect(
        c.spec.slots['outfit'],
        isNot(outfit),
        reason: 'henüz uygulanmadı',
      );
      c.applyGhost();
      expect(c.spec.slots['outfit'], outfit);
    });

    test('JSON olmayan ya da hiçbir şey değiştirmeyen yanıt önizleme kurmaz',
        () {
      final c = ForgeController(catalog, initial: base);
      expect(c.describeWithLlmReply('üzgünüm').applied, isFalse);
      expect(c.describeWithLlmReply('{"slots":{}}').applied, isFalse);
      expect(c.hasGhost, isFalse);
    });
  });
}
