// Pure-Dart chain-id helpers (no js_interop) so widgets and tests can share
// the Monad network check without pulling in the MetaMask bridge.

/// Monad Testnet chain id in both encodings MetaMask may report.
const kMonadChainHex = '0x279f';
const kMonadChainDec = '10143';

/// True when [rawChainId] is Monad Testnet. An empty/unknown id counts as
/// Monad so UI never flashes a wrong-network warning before the first read.
bool isMonadChain(String rawChainId) {
  final id = rawChainId.trim().toLowerCase();
  if (id.isEmpty) return true;
  return id == kMonadChainHex || id == kMonadChainDec;
}
