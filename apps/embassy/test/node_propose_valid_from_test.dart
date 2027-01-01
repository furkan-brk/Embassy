import 'package:agent_tale_embassy_ui/agent_tale_embassy_ui.dart';
import 'package:flutter_test/flutter_test.dart';

class _RecordingApi extends NodeApi {
  _RecordingApi() : super(baseUrl: 'https://node.test');
  Object? body;

  @override
  Future<NodeResult<T>> send<T>(
    String method,
    String path, {
    Object? body,
    Map<String, String>? query,
    T Function(Object? json)? parse,
    Duration? timeout,
    Future<void>? abort,
    void Function(Map<String, dynamic> event)? onEvent,
  }) async {
    this.body = body;
    return NodeResult<T>.ok(null);
  }
}

/// `validFrom` is inside the terms hash the Officer signs. Without it the node
/// rebuilds the terms with its current time and answers NOT_OFFICER.
void main() {
  test('a signed proposal carries the draft start time', () async {
    final api = _RecordingApi();
    await api.proposeAgreement(
      const NodeDraftRequest(
        provider: '0x4798d5cffa5e11dfc97fba85e030424e6c0fe024',
        templateHash: '0x01',
        validUntil: 1800265485,
        maxRuns: 10,
        schedule: '',
        conditions: NodeConditions(),
      ),
      const NodeDraft(
        agreementId: '0x02',
        terms: {'validFrom': 1797673485},
        termsHash: '0x03',
        deadline: 1797675285,
        digest: '0x04',
      ),
      '0x05',
    );
    expect((api.body! as Map)['valid_from'], 1797673485);
  });
}
