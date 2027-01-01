// The browser wallet as the node dashboard uses it: connect, personal_sign
// for login, eth_signTypedData_v4 for every Officer/Owner signature, and the
// Monad network check (MetaMask refuses typed data whose domain chainId is
// not the active chain).
import 'package:agent_tale_core/agent_tale_core.dart';

/// Monad testnet chain id; typed-data domains on the node carry it.
const kMonadTestnetChainId = 10143;
const kEmbassyLocalChain = bool.fromEnvironment('EMBASSY_LOCAL_CHAIN');
const kHardhatChainId = 31337;

abstract class NodeWallet {
  Future<String?> connect();
  Future<String?> personalSign(String message);
  Future<String?> signTypedData(String json, {String? signer});

  /// Active chain id, null when unknown / no wallet.
  Future<int?> chainId();

  /// Adds Monad testnet to the wallet if needed and switches to it.
  Future<void> switchToMonad();
}

/// Puts [wallet] on the chain a signature for [chainId] needs, adding Monad
/// testnet when it is missing. False when the wallet is still on another chain.
Future<bool> ensureWalletChain(NodeWallet wallet, int chainId) async {
  if (chainId != kMonadTestnetChainId) return true;
  if (await wallet.chainId() == chainId) return true;
  await wallet.switchToMonad();
  final now = await wallet.chainId();
  // Unknown is not a refusal: let the wallet itself answer the signature.
  return now == null || now == chainId;
}

class BrowserNodeWallet implements NodeWallet {
  const BrowserNodeWallet() : _session = null;
  BrowserNodeWallet.isolated() : _session = WalletService.session();

  final WalletService? _session;
  WalletService get _w => _session ?? WalletService.instance;

  @override
  Future<String?> connect() => _w.connectWallet();

  @override
  Future<String?> personalSign(String message) => _w.signMessage(message);

  @override
  Future<String?> signTypedData(String json, {String? signer}) => _w.signTypedData(json, signer: signer);

  @override
  Future<int?> chainId() async {
    final raw = (await _w.readChainId()).trim().toLowerCase();
    if (raw.isEmpty) return null;
    return raw.startsWith('0x') ? int.tryParse(raw.substring(2), radix: 16) : int.tryParse(raw);
  }

  @override
  Future<void> switchToMonad() => _w.switchToMonad();
}
