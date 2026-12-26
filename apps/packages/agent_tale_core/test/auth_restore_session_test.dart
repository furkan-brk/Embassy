// AuthController._restoreSession — a page reload must bring back a session
// whose JWT is still in ApiService. Google and email sign-ins have no wallet,
// so the stored provider marker is what tells the controller the JWT alone is
// the session; without it the user keeps a valid token while isConnected,
// username and credits stay empty.
import 'package:agent_tale_core/auth/auth_controller.dart';
import 'package:agent_tale_core/network/api_service.dart';
import 'package:agent_tale_core/storage/local_kv_store.dart';
import 'package:flutter_test/flutter_test.dart';
import 'package:get/get.dart';
import 'package:mocktail/mocktail.dart';

class _MockApiService extends Mock implements ApiService {}

void main() {
  late _MockApiService api;

  setUp(() async {
    api = _MockApiService();
    ApiService.instance = api;
    when(() => api.isAuthenticated).thenReturn(true);
    when(() => api.getCredits()).thenAnswer((_) async => 42);
    when(() => api.getUserProfile())
        .thenAnswer((_) async => {'username': 'ada_l'});
    await LocalKvStore.instance.clear();
  });

  tearDown(Get.reset);

  Future<AuthController> restore() async {
    final auth = Get.put(AuthController());
    // onInit fires _restoreSession without awaiting it; let it settle.
    await pumpEventQueue();
    return auth;
  }

  for (final provider in ['email', 'google']) {
    test('$provider session with a stored JWT is restored on reload', () async {
      await LocalKvStore.instance.setString('auth_provider', provider);

      final auth = await restore();

      expect(auth.isConnected.value, isTrue);
      expect(auth.username.value, 'ada_l');
      expect(auth.needsUsername.value, isFalse);
      expect(auth.credits.value, 42);
    });
  }

  test('a JWT with no provider and no wallet still needs a reconnect',
      () async {
    final auth = await restore();

    expect(auth.isConnected.value, isFalse);
    verifyNever(() => api.getUserProfile());
  });
}
