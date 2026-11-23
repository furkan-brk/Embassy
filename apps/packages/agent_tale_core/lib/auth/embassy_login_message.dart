/// Formats the node-bound EIP-191 `personal_sign` login message defined in
/// Plan §7 and §8 (F-GW-02 / F-UI-02):
///
/// ```
/// Agent Tale Embassy login
/// Node: {nodeAddr}
/// Wallet: {addr}
/// Nonce: {nonce}
/// Issued: {iso8601}
/// ```
///
/// Must stay byte-for-byte identical to `walletauth.FormatEmbassyLoginMessage`
/// in `services/shared/pkg/walletauth/walletauth.go`.
String formatEmbassyLoginMessage({
  required String nodeAddr,
  required String walletAddr,
  required String nonce,
  required String issuedIso8601,
}) {
  final cleanNode = nodeAddr.trim();
  final cleanWallet = walletAddr.trim().toLowerCase();
  final cleanNonce = nonce.trim();
  final cleanIssued = issuedIso8601.trim();
  return 'Agent Tale Embassy login\n'
      'Node: $cleanNode\n'
      'Wallet: $cleanWallet\n'
      'Nonce: $cleanNonce\n'
      'Issued: $cleanIssued';
}
