// Pure-Dart wallet address formatting, extracted from AuthController so it
// stays unit-testable on the VM (AuthController pulls wallet_service →
// dart:js_interop).

/// `0x1234abcd…` → `0x1234…abcd`. Null → empty string; addresses shorter than
/// 10 chars are returned as-is.
String shortWalletLabel(String? w) {
  if (w == null || w.length < 10) return w ?? '';
  return '${w.substring(0, 6)}…${w.substring(w.length - 4)}';
}
