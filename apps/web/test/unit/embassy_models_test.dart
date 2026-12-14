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

  group('EmbassyNode', () {
    test('parses the documented NodeView', () {
      final n = EmbassyNode.fromJson({
        'address': '0xnode',
        'registered': true,
        'displayName': 'Acme',
        'blobEndpoint': 'https://node.example.org',
        'keyVersion': 2,
        'chainKeyVersion': 1,
        'keyMismatch': true,
        'keyMismatchReason': 'rotation_incomplete',
        'compromised': false,
        'chainReadable': true,
        'gas': {
          'balanceWei': '1000',
          'level': 'low',
          'estimatedActions': 12,
          'message': 'top up',
        },
        'lastOp': {'op': 'rotate', 'status': 'pending', 'tx_hash': '0xt'},
        'warnings': ['w1'],
        'privacyNotice': 'public',
      });
      expect(n.registered, isTrue);
      expect(n.keyMismatch, isTrue);
      expect(n.keyMismatchReason, 'rotation_incomplete');
      expect(n.gas.level, 'low');
      expect(n.gas.estimatedActions, 12);
      expect(n.lastOpPending, isTrue);
      expect(n.warnings, ['w1']);
    });

    test('missing gas/lastOp/chainReadable fall back safely', () {
      final n = EmbassyNode.fromJson(const {'address': '0x1'});
      expect(n.gas.level, 'unknown');
      expect(n.lastOp, isNull);
      expect(n.chainReadable, isTrue);
      expect(n.warnings, isEmpty);
    });

    test('write result carries the fresh node and pending status', () {
      final w = EmbassyNodeWrite.fromJson({
        'op': 'register',
        'status': 'pending',
        'txHash': '0xt',
        'node': {'address': '0x1', 'registered': false},
      });
      expect(w.pending, isTrue);
      expect(w.node!.address, '0x1');
    });
  });

  group('policies and audit', () {
    test('policy defaults', () {
      final p = EmbassyPolicy.fromJson({'id': 4, 'mode': 'auto'});
      expect(p.peer, '*');
      expect(p.tool, '*');
      expect(p.mode, 'auto');
    });

    test('audit page: next_before absent means last page', () {
      final last = EmbassyAuditPage.fromJson({
        'entries': [
          {'id': 9, 'action': 'job.reject', 'result': 'sent reject(1)'},
        ],
      });
      expect(last.entries.single.action, 'job.reject');
      expect(last.nextBefore, isNull);
      final more = EmbassyAuditPage.fromJson({'entries': [], 'next_before': 8});
      expect(more.nextBefore, 8);
    });
  });

  test('EmbassyResult status helpers', () {
    expect(const EmbassyResult<void>(statusCode: 202).accepted, isTrue);
    expect(const EmbassyResult<void>(statusCode: 202).ok, isTrue);
    expect(const EmbassyResult<void>(statusCode: 403).forbidden, isTrue);
    expect(const EmbassyResult<void>.transport().ok, isFalse);
  });
}
