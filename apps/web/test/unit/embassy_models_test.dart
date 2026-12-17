// Embassy wire models: the documented payloads (docs/mimari/genel/EMBASSY_API.md)
// parse field-for-field, and missing/mistyped fields fall back to safe
// defaults instead of throwing.

import 'package:agent_tale_embassy_ui/agent_tale_embassy_ui.dart';
import 'package:flutter_test/flutter_test.dart';

void main() {
  group('EmbassyJob', () {
    test('parses the documented JobView', () {
      final j = EmbassyJob.fromJson({
        'id': 12,
        'direction': 'in',
        'job_id': '4711',
        'peer': '0xabc',
        'state': 'waiting_approval',
        'chain_state': 'open',
        'tool': 'crm/lookup',
        'reason_code': 0,
        'payload_size': 4096,
        'result_ok': true,
        'create_tx_hash': '0xtx',
        'created_at': '2026-10-20T10:00:00Z',
        'shredded_at': null,
        'result': {
          'v': 1,
          'ok': true,
          'output': {'n': 1},
          'error': '',
        },
        'call': {
          'tool': 'crm/lookup',
          'args': {'q': 'acme'},
        },
      });
      expect(j.id, 12);
      expect(j.direction, 'in');
      expect(j.isWaitingApproval, isTrue);
      expect(j.isTerminal, isFalse);
      expect(
        j.canCancel,
        isFalse,
        reason: 'inbound jobs are never cancellable',
      );
      expect(j.result!.ok, isTrue);
      expect(j.result!.output, {'n': 1});
      expect(j.call!.args, {'q': 'acme'});
      expect(j.createdAt, DateTime.utc(2026, 10, 20, 10));
      expect(j.shreddedAt, isNull);
    });

    test('tolerates an empty map', () {
      final j = EmbassyJob.fromJson(const {});
      expect(j.id, 0);
      expect(j.direction, 'out');
      expect(j.result, isNull);
      expect(j.call, isNull);
    });

    test('cancel is offered only for submitted|creating|open outbound jobs',
        () {
      for (final s in ['submitted', 'creating', 'open']) {
        expect(EmbassyJob(id: 1, state: s).canCancel, isTrue, reason: s);
      }
      for (final s in ['accepted', 'running', 'completed', 'failed']) {
        expect(EmbassyJob(id: 1, state: s).canCancel, isFalse, reason: s);
      }
    });

    test('numbers sent as strings still parse', () {
      final j = EmbassyJob.fromJson({'id': '7', 'reason_code': 5.0});
      expect(j.id, 7);
      expect(j.reasonCode, 5);
    });
  });

  group('EmbassyLinks', () {
    test('keeps null tool lists distinct from empty ones', () {
      final v = EmbassyLinks.fromJson({
        'self': '0xself',
        'links': [
          {
            'id': 3,
            'from': '0xA',
            'to': '0xself',
            'direction': 'in',
            'peer': '0xA',
            'state': 'active',
            'pending': 'none',
            'version': 2,
            'agreed_scope_hash': 'h1',
            'agreed_tools': ['crm/get'],
            'grant_tools': null,
            'effective_tools': ['crm/get'],
          },
          'garbage',
        ],
      });
      expect(v.self, '0xself');
      expect(v.links, hasLength(1));
      final l = v.links.single;
      expect(l.isOut, isFalse);
      expect(l.isActive, isTrue);
      expect(l.agreedTools, ['crm/get']);
      expect(l.grantTools, isNull);
      expect(l.pendingTools, isNull);
    });

    test('defaults for a bare link', () {
      final l = EmbassyLink.fromJson(const {});
      expect(l.direction, 'out');
      expect(l.state, 'none');
      expect(l.pending, 'none');
      expect(l.hasPending, isFalse);
    });
  });

  test('legacy auto never enables execution on a node', () {
    expect(EmbassyPolicy.fromJson({'mode': 'auto'}).mode, 'approve');
    expect(EmbassyPolicy.modes, ['approve', 'deny']);
    expect(EmbassyJobsPage.fromJson({'next_before': 0}).nextBefore, isNull);
  });
}
