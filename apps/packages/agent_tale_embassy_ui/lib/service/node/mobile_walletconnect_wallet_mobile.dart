import 'dart:async';
import 'dart:io';

import 'package:flutter/foundation.dart';
import 'package:reown_core/reown_core.dart';
import 'package:reown_sign/reown_sign.dart';
import 'package:url_launcher/url_launcher.dart';

import 'mobile_walletconnect_wallet.dart';
import 'node_wallet.dart';

const _kMonadRpcUrl = String.fromEnvironment(
  'MONAD_RPC_URL',
  defaultValue: 'https://testnet-rpc.monad.xyz',
);
const _kMonadExplorerUrl = String.fromEnvironment(
  'MONAD_EXPLORER_URL',
  defaultValue: 'https://testnet.monadexplorer.com',
);

MobileSigningWallet createPlatformMobileWallet({
  String projectId = kDefaultReownProjectId,
}) =>
    _ReownMobileWallet(projectId: projectId);

/// WalletConnect v2 (`reown_sign`) implementation of [NodeWallet] for Android
/// and iOS (EPIC 9, F-MOB-03). Uses `eth_signTypedData_v4` over the Reown v2
/// encrypted relay and launches the Officer's mobile wallet via `wc:` / native
/// redirect deep links.
class _ReownMobileWallet implements MobileSigningWallet {
  _ReownMobileWallet({required String projectId})
      : _projectId = projectId.trim();

  final String _projectId;
  ReownSignClient? _client;
  SessionData? _session;
  String? _address;
  int? _chainId;

  bool get _isMobileOs => !kIsWeb && (Platform.isAndroid || Platform.isIOS);

  @override
  bool get isConfigured => _isMobileOs && _projectId.isNotEmpty;

  @override
  String? get connectedAddress => _address;

  Future<ReownSignClient?> _ensureClient() async {
    if (!isConfigured) return null;
    if (_client != null) return _client;
    try {
      final client = await ReownSignClient.createInstance(
        projectId: _projectId,
        metadata: const PairingMetadata(
          name: 'Embassy Approver',
          description: 'Agent Tale Embassy Mobile Officer Approver',
          url: 'https://agenttale.io',
          icons: ['https://agenttale.io/favicon.png'],
          redirect: Redirect(
            native: 'embassy://wc',
            universal: 'https://agenttale.io/embassy',
          ),
        ),
      );
      _client = client;
      _restoreExistingSession(client);
      return client;
    } catch (_) {
      return null;
    }
  }

  void _restoreExistingSession(ReownSignClient client) {
    final active = client.sessions.getAll();
    if (active.isEmpty) return;
    _bindSession(active.last);
  }

  void _bindSession(SessionData session) {
    _session = session;
    final accounts = session.namespaces['eip155']?.accounts ?? const [];
    for (final raw in accounts) {
      final parsed = parseWalletConnectCaip10(raw);
      if (parsed != null) {
        _address = parsed.address;
        _chainId = parsed.chainId;
        if (parsed.chainId == kMonadTestnetChainId) break;
      }
    }
  }

  Future<SessionData?> _ensureSession() async {
    final client = await _ensureClient();
    if (client == null) return null;
    if (_session != null) return _session;
    _restoreExistingSession(client);
    if (_session != null) return _session;

    try {
      final connectRes = await client.connect(
        optionalNamespaces: {
          'eip155': const RequiredNamespace(
            chains: [kMonadCaip2ChainId],
            methods: [
              'eth_signTypedData_v4',
              'personal_sign',
              'wallet_switchEthereumChain',
              'wallet_addEthereumChain',
            ],
            events: ['chainChanged', 'accountsChanged'],
          ),
        },
      );
      final uri = connectRes.uri;
      if (uri != null) {
        await launchUrl(uri, mode: LaunchMode.externalApplication);
      }
      final approved =
          await connectRes.session.future.timeout(const Duration(minutes: 2));
      _bindSession(approved);
      return approved;
    } catch (_) {
      return null;
    }
  }

  Future<void> _openWalletApp(
    ReownSignClient client,
    SessionData session,
  ) async {
    final redirect = session.peer.metadata.redirect;
    if (redirect != null) {
      try {
        await client.redirectToWallet(topic: session.topic, redirect: redirect);
        return;
      } catch (_) {
        // Fall through to generic scheme launch if redirect helper declines.
      }
    }
    final native = redirect?.native?.trim() ?? '';
    if (native.isNotEmpty) {
      final uri = Uri.tryParse(native);
      if (uri != null) {
        await launchUrl(uri, mode: LaunchMode.externalApplication);
      }
    }
  }

  @override
  Future<String?> connect() async {
    final session = await _ensureSession();
    if (session == null) return null;
    return _address;
  }

  @override
  Future<String?> personalSign(String message) async {
    final client = await _ensureClient();
    final session = await _ensureSession();
    final addr = _address;
    if (client == null || session == null || addr == null) return null;
    try {
      final reqFuture = client.request(
        topic: session.topic,
        chainId: kMonadCaip2ChainId,
        request: SessionRequestParams(
          method: 'personal_sign',
          params: [message, addr],
        ),
      );
      await _openWalletApp(client, session);
      final res = await reqFuture.timeout(const Duration(minutes: 2));
      return res is String && res.startsWith('0x') ? res : null;
    } catch (_) {
      return null;
    }
  }

  @override
  Future<String?> signTypedData(String json, {String? signer}) async {
    final client = await _ensureClient();
    final session = await _ensureSession();
    if (client == null || session == null) return null;
    final from = (signer != null && signer.trim().isNotEmpty)
        ? signer.trim().toLowerCase()
        : (_address ?? '');
    if (from.isEmpty) return null;
    try {
      final reqFuture = client.request(
        topic: session.topic,
        chainId: kMonadCaip2ChainId,
        request: SessionRequestParams(
          method: 'eth_signTypedData_v4',
          params: [from, json],
        ),
      );
      await _openWalletApp(client, session);
      final res = await reqFuture.timeout(const Duration(minutes: 2));
      return res is String && res.startsWith('0x') ? res : null;
    } catch (_) {
      return null;
    }
  }

  @override
  Future<int?> chainId() async {
    if (_chainId != null) return _chainId;
    final client = await _ensureClient();
    if (client != null) _restoreExistingSession(client);
    return _chainId;
  }

  @override
  Future<void> switchToMonad() async {
    final client = await _ensureClient();
    final session = _session;
    if (client == null || session == null) return;
    final hexChain = '0x${kMonadTestnetChainId.toRadixString(16)}';
    try {
      await client
          .request(
            topic: session.topic,
            chainId: 'eip155:${_chainId ?? kMonadTestnetChainId}',
            request: SessionRequestParams(
              method: 'wallet_switchEthereumChain',
              params: [
                {'chainId': hexChain},
              ],
            ),
          )
          .timeout(const Duration(seconds: 45));
      _chainId = kMonadTestnetChainId;
    } catch (_) {
      try {
        await client
            .request(
              topic: session.topic,
              chainId: 'eip155:${_chainId ?? kMonadTestnetChainId}',
              request: SessionRequestParams(
                method: 'wallet_addEthereumChain',
                params: [
                  {
                    'chainId': hexChain,
                    'chainName': 'Monad Testnet',
                    'rpcUrls': [_kMonadRpcUrl],
                    'blockExplorerUrls': [_kMonadExplorerUrl],
                    'nativeCurrency': {
                      'name': 'MON',
                      'symbol': 'MON',
                      'decimals': 18,
                    },
                  },
                ],
              ),
            )
            .timeout(const Duration(seconds: 45));
        _chainId = kMonadTestnetChainId;
      } catch (_) {
        // Best-effort; wallet enforces domain chainId on signTypedData.
      }
    }
  }

  @override
  Future<void> disconnect() async {
    final client = _client;
    final session = _session;
    _session = null;
    _address = null;
    _chainId = null;
    if (client != null && session != null) {
      try {
        await client.disconnect(
          topic: session.topic,
          reason: Errors.getSdkError(Errors.USER_DISCONNECTED).toSignError(),
        );
      } catch (_) {
        // Ignore relay disconnect errors during local unpair.
      }
    }
  }
}
