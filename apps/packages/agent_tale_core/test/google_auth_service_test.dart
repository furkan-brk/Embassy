import 'dart:async';

import 'package:agent_tale_core/auth/google_auth_service.dart';
import 'package:flutter_test/flutter_test.dart';
import 'package:google_sign_in/google_sign_in.dart';
import 'package:mocktail/mocktail.dart';

class _MockGoogleSignIn extends Mock implements GoogleSignIn {}

void main() {
  test('startup prepares the button without requesting authentication',
      () async {
    final signIn = _MockGoogleSignIn();
    when(() => signIn.initialize(clientId: 'web-client'))
        .thenAnswer((_) async {});
    final service = GoogleAuthService.forTesting(signIn);

    await service.initialize('web-client');

    verify(() => signIn.initialize(clientId: 'web-client')).called(1);
    verifyNever(() => signIn.attemptLightweightAuthentication());
    verifyNever(() => signIn.authenticate());
  });

  test('concurrent and repeated initialization only initializes the SDK once',
      () async {
    final signIn = _MockGoogleSignIn();
    final ready = Completer<void>();
    when(() => signIn.initialize(clientId: 'web-client'))
        .thenAnswer((_) => ready.future);
    final service = GoogleAuthService.forTesting(signIn);

    final first = service.initialize('web-client');
    final second = service.initialize('web-client');
    expect(identical(first, second), isTrue);
    ready.complete();
    await Future.wait([first, second]);
    await service.initialize('web-client');

    verify(() => signIn.initialize(clientId: 'web-client')).called(1);
    verifyNever(() => signIn.attemptLightweightAuthentication());
  });
}
