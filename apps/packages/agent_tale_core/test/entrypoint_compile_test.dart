import 'package:agent_tale_core/agent_tale_core.dart';
import 'package:flutter_test/flutter_test.dart';

void main() {
  test('Root barrel import compiles and runs on VM', () {
    expect(AgentModel, isNotNull);
    expect(LocalKvStore.instance, isNotNull);
    expect(pickTextFile, isNotNull);
    expect(pickBinaryFile, isNotNull);
  });
}
