import 'mobile_walletconnect_wallet.dart';

MobileSigningWallet createPlatformMobileWallet({
  String projectId = kDefaultReownProjectId,
}) =>
    const _StubMobileWallet();

class _StubMobileWallet implements MobileSigningWallet {
  const _StubMobileWallet();

  @override
  bool get isConfigured => false;

  @override
  String? get connectedAddress => null;

  @override
  Future<String?> connect() async => null;

  @override
  Future<String?> personalSign(String message) async => null;

  @override
  Future<String?> signTypedData(String json, {String? signer}) async => null;

  @override
  Future<int?> chainId() async => null;

  @override
  Future<void> switchToMonad() async {}

  @override
  Future<void> disconnect() async {}
}
