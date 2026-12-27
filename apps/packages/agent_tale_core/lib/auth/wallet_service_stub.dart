// Wallet service for platforms without a browser wallet.
import 'package:agent_tale_core/storage/local_kv_store.dart';

const _kWalletKey = 'wallet_address';

/// Web3 wallet service — non-web fallback stub.
/// Keeps VM test runners and native platforms free of dart:js_interop.
class WalletService {
  static WalletService? _instance;
  static WalletService get instance => _instance ??= WalletService._();
  WalletService._() : _persist = true;
  WalletService.session() : _persist = false;
  final bool _persist;

  String? _wallet;
  String? get connectedWallet => _wallet;
  bool get isConnected => _wallet != null;

  bool get isMetaMaskAvailable => false;

  void openUrl(String url) {}

  Future<void> init() async {
    if (!_persist) return;
    final savedWallet = await LocalKvStore.instance.getString(_kWalletKey);
    if (savedWallet != null && savedWallet.isNotEmpty) {
      _wallet = savedWallet;
    }
  }

  Future<String?> connectWallet({bool switchToMonad = true}) async => null;

  Future<String?> signMessage(String message) async => null;

  Future<String?> signTypedData(String data, {String? signer}) async => null;

  Future<String?> sendTransaction(String toAddress, double amountMon) async =>
      null;

  Future<void> disconnect() async {
    _wallet = null;
    if (_persist) await LocalKvStore.instance.remove(_kWalletKey);
  }

  Future<void> switchToMonad() async {}

  Future<String> readChainId() async => '';

  void subscribeChainChanged(void Function(String rawChainId) onChange) {}
}
