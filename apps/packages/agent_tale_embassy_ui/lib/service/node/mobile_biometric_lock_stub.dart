import 'mobile_biometric_lock.dart';

MobileBiometricAuthenticator createPlatformBiometricAuthenticator() =>
    const _StubBiometricAuthenticator();

class _StubBiometricAuthenticator implements MobileBiometricAuthenticator {
  const _StubBiometricAuthenticator();

  @override
  bool get requiresLockOnThisPlatform => false;

  @override
  Future<BiometricAvailability> checkAvailability() async =>
      BiometricAvailability.unavailable;

  @override
  Future<BiometricAuthResult> authenticate({
    required String localizedReason,
  }) async =>
      BiometricAuthResult.unavailable;
}
