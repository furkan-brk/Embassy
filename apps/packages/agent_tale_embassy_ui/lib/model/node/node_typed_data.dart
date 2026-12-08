// An EIP-712 request from the node (`{domain, primaryType, types, message,
// digest}`), re-hashed on this device before the wallet is asked to sign
// (F-UI-03): a node that shows one thing and asks for another cannot get a
// signature.
import 'dart:convert';

import 'package:agent_tale_core/embassy/embassy_eip712.dart';

String _hex(List<int> b) =>
    '0x${b.map((x) => x.toRadixString(16).padLeft(2, '0')).join()}';

class NodeTypedData {
  const NodeTypedData({
    required this.domain,
    required this.primaryType,
    required this.fields,
    required this.message,
    this.serverDigest = '',
  });

  final EmbassyEip712Domain domain;
  final String primaryType;
  final List<EmbassyTypedField> fields;
  final Map<String, Object?> message;

  /// The digest the node says this is; empty when it sent none.
  final String serverDigest;

  /// Parses the node's typed-data object; null when it is malformed.
  static NodeTypedData? fromJson(Object? raw, {String? digest}) {
    if (raw is! Map) return null;
    final d = raw['domain'];
    final primary = raw['primaryType'];
    final types = raw['types'];
    final msg = raw['message'];
    if (d is! Map || primary is! String || types is! Map || msg is! Map) {
      return null;
    }
    final list = types[primary];
    if (list is! List) return null;
    final chain = d['chainId'];
    final chainId =
        chain is num ? chain.toInt() : int.tryParse('${chain ?? ''}') ?? -1;
    if (chainId < 0) return null;
    return NodeTypedData(
      domain: EmbassyEip712Domain(
        name: '${d['name'] ?? ''}',
        version: '${d['version'] ?? ''}',
        chainId: chainId,
        verifyingContract: '${d['verifyingContract'] ?? ''}',
      ),
      primaryType: primary,
      fields: [
        for (final f in list)
          if (f is Map) EmbassyTypedField('${f['name']}', '${f['type']}'),
      ],
      message: {for (final e in msg.entries) '${e.key}': e.value},
      serverDigest:
          digest ?? (raw['digest'] is String ? raw['digest'] as String : ''),
    );
  }

  /// The digest computed here; null when a field cannot be encoded.
  String? localDigest() {
    try {
      return _hex(embassyEip712Digest(domain, primaryType, fields, message));
    } catch (_) {
      return null;
    }
  }

  /// Local digest equals the node's (when it sent one).
  bool get digestMatches {
    final local = localDigest();
    if (local == null) return false;
    if (serverDigest.isEmpty) return true;
    return local.toLowerCase() == serverDigest.toLowerCase();
  }

  /// eth_signTypedData_v4 payload.
  String toWalletJson() =>
      jsonEncode(embassyTypedData(domain, primaryType, fields, message));
}
