// Biometric + device PIN app-launch lock controller (EPIC 9, F-MOB-02):
//
// Enforces local_auth authentication on every app launch and whenever returning
// from background. On Android/iOS, `biometricOnly: false` falls back
// automatically to the system device PIN / pattern / password when biometrics
// fail or are unavailable, and the lock gate cannot be bypassed.
import 'package:flutter/foundation.dart';

import 'mobile_biometric_lock_stub.dart'
    if (dart.library.io) 'mobile_biometric_lock_mobile.dart' as impl;

enum BiometricAvailability {
  biometricAndDeviceCredential,
  deviceCredentialOnly,
  unavailable,
}

enum BiometricAuthResult {
  authenticated,
  failed,
  cancelled,
  unavailable,
  lockedOut,
}

abstract class MobileBiometricAuthenticator {
  /// True on Android/iOS where every app launch requires biometric / PIN lock.
  bool get requiresLockOnThisPlatform;

  Future<BiometricAvailability> checkAvailability();

  Future<BiometricAuthResult> authenticate({required String localizedReason});
}

/// Returns the platform-appropriate [MobileBiometricAuthenticator]
/// (`local_auth` on Android/iOS; non-blocking stub on Web/desktop).
MobileBiometricAuthenticator createDefaultBiometricAuthenticator() =>
    impl.createPlatformBiometricAuthenticator();

/// Unbypassable lock state machine guarding the Embassy Mobile Approver UI.
class MobileLockController extends ChangeNotifier {
  MobileLockController({
    MobileBiometricAuthenticator? authenticator,
    bool? enforceLock,
  })  : _auth = authenticator ?? createDefaultBiometricAuthenticator(),
        _enforceLock = enforceLock ??
            (authenticator ?? createDefaultBiometricAuthenticator())
                .requiresLockOnThisPlatform {
    _locked = _enforceLock;
  }

  final MobileBiometricAuthenticator _auth;
  final bool _enforceLock;

  bool _locked = false;
  bool _authenticating = false;
  bool _disposed = false;
  BiometricAvailability? _availability;
  BiometricAuthResult? _lastResult;
  int _failedAttempts = 0;

  bool get enforceLock => _enforceLock;
  bool get isLocked => _enforceLock && _locked;
  bool get authenticating => _authenticating;
  BiometricAvailability? get availability => _availability;
  BiometricAuthResult? get lastResult => _lastResult;
  int get failedAttempts => _failedAttempts;

  /// Locks the app immediately (called when backgrounded or explicitly by user).
  /// Ignored while an OS biometric/PIN prompt is actively on screen so the
  /// Android system credential sheet does not cause an infinite re-lock loop.
  void lockNow({bool force = false}) {
    if (!_enforceLock || _disposed) return;
    if (_authenticating && !force) return;
    if (_locked) return;
    _locked = true;
    notifyListeners();
  }

  /// Prompts biometrics (with automatic fallback to device PIN/pattern/passcode
  /// via `biometricOnly: false`). Returns `true` ONLY upon verified auth.
  Future<bool> unlock({required String localizedReason}) async {
    if (!_enforceLock || !_locked) return true;
    if (_authenticating || _disposed) return false;

    _authenticating = true;
    notifyListeners();

    try {
      final avail = await _auth.checkAvailability();
      if (_disposed) return false;
      _availability = avail;

      if (avail == BiometricAvailability.unavailable) {
        _lastResult = BiometricAuthResult.unavailable;
        _locked = true;
        return false;
      }

      final result = await _auth.authenticate(localizedReason: localizedReason);
      if (_disposed) return false;
      _lastResult = result;

      if (result == BiometricAuthResult.authenticated) {
        _locked = false;
        _failedAttempts = 0;
        return true;
      }

      _failedAttempts++;
      _locked = true;
      return false;
    } finally {
      _authenticating = false;
      if (!_disposed) notifyListeners();
    }
  }

  @override
  void dispose() {
    _disposed = true;
    super.dispose();
  }
}
