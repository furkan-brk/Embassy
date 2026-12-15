import 'dart:io';

import 'package:flutter/foundation.dart';
import 'package:flutter/services.dart';
import 'package:local_auth/error_codes.dart' as auth_error;
import 'package:local_auth/local_auth.dart';

import 'mobile_biometric_lock.dart';

MobileBiometricAuthenticator createPlatformBiometricAuthenticator() =>
    _LocalAuthBiometricAuthenticator();

class _LocalAuthBiometricAuthenticator implements MobileBiometricAuthenticator {
  _LocalAuthBiometricAuthenticator({LocalAuthentication? localAuth})
      : _localAuth = localAuth ?? LocalAuthentication();

  final LocalAuthentication _localAuth;

  @override
  bool get requiresLockOnThisPlatform =>
      !kIsWeb && (Platform.isAndroid || Platform.isIOS);

  @override
  Future<BiometricAvailability> checkAvailability() async {
    if (!requiresLockOnThisPlatform) return BiometricAvailability.unavailable;
    try {
      final supported = await _localAuth.isDeviceSupported();
      if (!supported) return BiometricAvailability.unavailable;
      final biometrics = await _localAuth.getAvailableBiometrics();
      if (biometrics.isNotEmpty) {
        return BiometricAvailability.biometricAndDeviceCredential;
      }
      return BiometricAvailability.deviceCredentialOnly;
    } catch (_) {
      return BiometricAvailability.unavailable;
    }
  }

  @override
  Future<BiometricAuthResult> authenticate({
    required String localizedReason,
  }) async {
    if (!requiresLockOnThisPlatform) return BiometricAuthResult.unavailable;
    try {
      // `biometricOnly: false` prompts biometrics first and falls back to the
      // Android/iOS device PIN, pattern, or password if biometrics fail
      // (EPIC 9 F-MOB-02 §3).
      final ok = await _localAuth.authenticate(
        localizedReason: localizedReason,
        options: const AuthenticationOptions(
          stickyAuth: true,
        ),
      );
      return ok
          ? BiometricAuthResult.authenticated
          : BiometricAuthResult.failed;
    } on PlatformException catch (e) {
      switch (e.code) {
        case auth_error.notAvailable:
        case auth_error.notEnrolled:
        case auth_error.passcodeNotSet:
          return BiometricAuthResult.unavailable;
        case auth_error.lockedOut:
        case auth_error.permanentlyLockedOut:
          return BiometricAuthResult.lockedOut;
        case 'UserCanceled':
        case 'SystemCanceled':
        case 'user_canceled':
          return BiometricAuthResult.cancelled;
        default:
          return BiometricAuthResult.failed;
      }
    } catch (_) {
      return BiometricAuthResult.failed;
    }
  }
}
