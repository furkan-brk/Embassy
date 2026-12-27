// MetaMask in the browser: connect, sign and switch network.
import 'dart:js_interop';

import 'package:agent_tale_core/auth/wallet_errors.dart';
import 'package:agent_tale_core/storage/local_kv_store.dart';
import 'package:agent_tale_core/utils/snack_bar_service.dart';
import 'package:flutter/foundation.dart';

// ── Top-level JS interop declarations ────────────────────────────────────────
// These map directly to window.agentTaleWallet.* functions defined in
// web/index.html.  They are only ever called when kIsWeb is true.

@JS('agentTaleWallet.isAvailable')
external JSBoolean _nativeIsAvailable();

@JS('agentTaleWallet.openUrl')
external void _nativeOpenUrl(JSString url);

@JS('agentTaleWallet.requestAccounts')
external JSPromise<JSString> _nativeRequestAccounts();

@JS('agentTaleWallet.getAccounts')
external JSPromise<JSString> _nativeGetAccounts();

@JS('agentTaleWallet.personalSign')
external JSPromise<JSString> _nativePersonalSign(
  JSString message,
  JSString address,
);

@JS('agentTaleWallet.signTypedData')
external JSPromise<JSString> _nativeSignTypedData(
  JSString data,
  JSString address,
);

@JS('agentTaleWallet.switchToMonad')
external JSPromise<JSAny?> _nativeSwitchToMonad();

@JS('agentTaleWallet.sendTransaction')
external JSPromise<JSString> _nativeSendTransaction(
  JSString toAddress,
  JSString amountWei,
);

@JS('agentTaleWallet.getChainId')
external JSPromise<JSString> _nativeGetChainId();

@JS('agentTaleWallet.onChainChanged')
external void _nativeOnChainChanged(JSFunction callback);

// ─────────────────────────────────────────────────────────────────────────────

const _kWalletKey = 'wallet_address';

/// Web3 wallet service — MetaMask integration via JS interop (web only).
/// The actual JS functions live in web/index.html as window.agentTaleWallet.
/// Ported from apps/web (git history), imports rebased to agent_tale_core.
class WalletService {
  static WalletService? _instance;
  static WalletService get instance => _instance ??= WalletService._();
  WalletService._() : _persist = true;

  /// Isolated signer for an embedded application. Never restores, replaces
  /// or removes the platform's connected wallet.
  WalletService.session() : _persist = false;
  final bool _persist;

  String? _wallet;
  String? get connectedWallet => _wallet;
  bool get isConnected => _wallet != null;

  /// Returns true if a Web3 provider (MetaMask or compatible) is injected
  /// into the page. Synchronous — safe to call in widget build().
  /// Always false on non-web platforms.
  bool get isMetaMaskAvailable {
    if (!kIsWeb) return false;
    return _nativeIsAvailable().toDart;
  }

  /// Opens [url] in a new browser tab using `window.open` (noopener).
  /// Used to redirect users to MetaMask install page or mobile deep link.
  void openUrl(String url) {
    if (!kIsWeb) return;
    _nativeOpenUrl(url.toJS);
  }

  /// Call once at app startup to restore a previously saved wallet address.
  /// After restoring from LocalKvStore, silently verifies that MetaMask
  /// still has the account connected via `eth_accounts` (no popup).
  /// If MetaMask no longer exposes the saved account, clears the stored value.
  Future<void> init() async {
    if (!_persist) return;
    final savedWallet = await LocalKvStore.instance.getString(_kWalletKey);
    if (savedWallet == null || savedWallet.isEmpty) return;

    if (kIsWeb) {
      // Silently check if MetaMask still has this account connected
      final currentAccount = await _jsGetAccounts();
      if (currentAccount != null &&
          currentAccount.isNotEmpty &&
          currentAccount.toLowerCase() == savedWallet.toLowerCase()) {
        _wallet = savedWallet;
        debugPrint('WalletService.init: restored wallet $savedWallet');
      } else {
        // MetaMask no longer has this account connected — clear stored data
        debugPrint(
          'WalletService.init: MetaMask account mismatch or disconnected, clearing stored wallet',
        );
        await LocalKvStore.instance.remove(_kWalletKey);
      }
    } else {
      // Non-web: just restore from prefs (no MetaMask to check)
      _wallet = savedWallet;
    }
  }

  /// Requests accounts, preserving the current network for local nodes.
  /// Returns the connected wallet address, or null on failure.
  Future<String?> connectWallet({bool switchToMonad = true}) async {
    if (!kIsWeb) return null;
    try {
      // Switch chain first so MetaMask settles on the correct account for that chain.
      // Non-throwing in JS side — failures are logged as warnings only.
      if (switchToMonad) await _jsSwitchToMonad();
      // Request accounts AFTER the chain switch so MetaMask returns the
      // account that is currently active on Monad (not on a different chain).
      final addr = await _jsRequestAccounts();
      if (addr == null) return null;
      _wallet = addr.toLowerCase();
      if (_persist) {
        await LocalKvStore.instance.setString(_kWalletKey, _wallet!);
      }
      return _wallet;
    } catch (e) {
      // friendlyError translates MetaMask/Monad RPC error codes into
      // user-facing copy. Logged here for devtools; the snackbar that
      // surfaces the failure is owned by the auth flow caller.
      SnackBarService.log('connectWallet: ${friendlyError(e)} (raw: $e)');
      _wallet = null;
      return null;
    }
  }

  /// Signs [message] with the connected wallet via MetaMask personal_sign.
  /// Returns the hex signature string, or null on failure / user rejection.
  Future<String?> signMessage(String message) async {
    if (_wallet == null || !kIsWeb) return null;
    try {
      return await _jsPersonalSign(message, _wallet!);
    } catch (e) {
      SnackBarService.log('signMessage: ${friendlyError(e)} (raw: $e)');
      return null;
    }
  }

  Future<String?> signTypedData(String data, {String? signer}) async {
    final wallet = signer ?? _wallet;
    if (wallet == null || !kIsWeb) return null;
    try {
      final result = await _nativeSignTypedData(data.toJS, wallet.toJS).toDart;
      return result.toDart;
    } catch (_) {
      return null;
    }
  }

  /// Sends [amountMon] MON tokens to [toAddress] via MetaMask.
  /// Returns the transaction hash, or null on failure/rejection.
  Future<String?> sendTransaction(String toAddress, double amountMon) async {
    if (_wallet == null || !kIsWeb) return null;
    try {
      // Convert MON to wei: 1 MON = 10^18 wei
      // Avoid floating-point precision loss by splitting into integer + fraction parts
      final monStr = amountMon.toStringAsFixed(18);
      final parts = monStr.split('.');
      final intPart = BigInt.parse(parts[0]);
      final fracStr = parts.length > 1
          ? parts[1].padRight(18, '0').substring(0, 18)
          : '0' * 18;
      final fracPart = BigInt.parse(fracStr);
      final amountWei = intPart * BigInt.from(10).pow(18) + fracPart;
      final hexWei = '0x${amountWei.toRadixString(16)}';
      final result =
          await _nativeSendTransaction(toAddress.toJS, hexWei.toJS).toDart;
      return result.toDart;
    } catch (e) {
      SnackBarService.log('sendTransaction: ${friendlyError(e)} (raw: $e)');
      return null;
    }
  }

  Future<void> disconnect() async {
    _wallet = null;
    if (_persist) await LocalKvStore.instance.remove(_kWalletKey);
  }

  // ── JS bridge implementations ─────────────────────────────────────────────

  Future<String?> _jsRequestAccounts() async {
    final result = await _nativeRequestAccounts().toDart;
    return result.toDart;
  }

  /// Silently checks which account MetaMask currently exposes (no popup).
  /// Returns the account address or null/empty if none.
  Future<String?> _jsGetAccounts() async {
    try {
      final result = await _nativeGetAccounts().toDart;
      return result.toDart;
    } catch (e) {
      SnackBarService.log('_jsGetAccounts: $e');
      return null;
    }
  }

  Future<String?> _jsPersonalSign(String msg, String addr) async {
    final result = await _nativePersonalSign(msg.toJS, addr.toJS).toDart;
    return result.toDart;
  }

  Future<void> _jsSwitchToMonad() async {
    await _nativeSwitchToMonad().toDart;
  }

  /// Prompts MetaMask to switch to (or add) Monad Testnet. Safe no-op when
  /// the provider is unavailable — failures are logged JS-side only.
  Future<void> switchToMonad() async {
    if (!kIsWeb) return;
    try {
      await _jsSwitchToMonad();
    } catch (e) {
      SnackBarService.log('switchToMonad: $e');
    }
  }

  /// Reads MetaMask's current chain ID payload (hex like '0x279F' or
  /// decimal like '10143'). Empty string when MetaMask is unavailable.
  Future<String> readChainId() async {
    if (!kIsWeb) return '';
    try {
      final result = await _nativeGetChainId().toDart;
      return result.toDart;
    } catch (e) {
      SnackBarService.log('readChainId: $e');
      return '';
    }
  }

  /// Subscribes [onChange] to MetaMask's chainChanged event. Idempotent —
  /// repeated calls replace any previous handler. Used to maintain a live
  /// wrong-network banner state.
  void subscribeChainChanged(void Function(String rawChainId) onChange) {
    if (!kIsWeb) return;
    final cb = ((JSString id) {
      onChange(id.toDart);
    }).toJS;
    _nativeOnChainChanged(cb);
  }
}
