// WalletConnect v2 / Reown mobile signer abstraction & helpers (EPIC 9,
// F-MOB-03, SCN-10): implements the shared [NodeWallet] interface so mobile
// uses the exact same EIP-712 builder, verification, and SignSummarySheet as
// the Embassy web dashboard.
import 'mobile_walletconnect_wallet_stub.dart'
    if (dart.library.io) 'mobile_walletconnect_wallet_mobile.dart' as impl;
import 'node_wallet.dart';

/// Default Reown / WalletConnect project ID supplied at build time via
/// `--dart-define=REOWN_PROJECT_ID=...` (Risk #6 K-08).
const kDefaultReownProjectId = String.fromEnvironment('REOWN_PROJECT_ID');

/// CAIP-2 chain identifier for Monad testnet (10143).
const kMonadCaip2ChainId = 'eip155:$kMonadTestnetChainId';

/// Parses a CAIP-10 account string (`eip155:<chainId>:<0xAddress>`) returned
/// by a WalletConnect v2 session namespace into `(chainId, normalizedAddress)`.
({int chainId, String address})? parseWalletConnectCaip10(String raw) {
  final parts = raw.trim().split(':');
  if (parts.length != 3 || parts[0].toLowerCase() != 'eip155') return null;
  final chain = int.tryParse(parts[1]);
  final addr = parts[2].trim().toLowerCase();
  if (chain == null ||
      chain <= 0 ||
      !RegExp(r'^0x[0-9a-f]{40}$').hasMatch(addr)) {
    return null;
  }
  return (chainId: chain, address: addr);
}

/// Extended [NodeWallet] capability surface for mobile WalletConnect v2.
abstract class MobileSigningWallet implements NodeWallet {
  /// False when `REOWN_PROJECT_ID` has not been configured for this build
  /// (Risk #6 K-08: mobile falls back gracefully to informing the Officer to
  /// sign on the Embassy web dashboard).
  bool get isConfigured;

  /// Connected Officer wallet address when a WalletConnect session is active.
  String? get connectedAddress;

  Future<void> disconnect();
}

/// Returns the platform-appropriate [MobileSigningWallet] (`ReownSignClient` on
/// Android/iOS; safe unconfigured stub on Web/desktop).
MobileSigningWallet createDefaultMobileWallet({
  String projectId = kDefaultReownProjectId,
}) =>
    impl.createPlatformMobileWallet(projectId: projectId);
