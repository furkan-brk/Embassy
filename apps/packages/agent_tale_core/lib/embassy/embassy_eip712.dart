/// EIP-712 typed-data hashing for the Embassy messages the Officer signs
/// (ADR-K02, F-DLV-02). Byte-identical with Go `shared/pkg/eip712` and ethers
/// through `contracts/test/vectors/eip712.json`.
///
/// The app hands the typed data to the wallet (eth_signTypedData_v4) and
/// uses [embassyEip712Digest] to show and check what is being signed.
library;

import 'dart:convert';
import 'dart:typed_data';

import 'embassy_keccak.dart';

/// Monad testnet chain id used across EmbassyRegistry v2 and EmbassyAgreements.
const kEmbassyMonadTestnetChainId = 10143;

final _walletHexRe = RegExp(r'^0x[0-9a-fA-F]{40}$');
const _zeroAddress = '0x0000000000000000000000000000000000000000';

/// True when [raw] is a 20-byte `0x`-prefixed Ethereum/Monad address.
/// Rejects the zero address unless [allowZero] is true.
bool isValidEmbassyWalletAddress(String raw, {bool allowZero = false}) {
  final trimmed = raw.trim();
  if (!_walletHexRe.hasMatch(trimmed)) return false;
  if (!allowZero && trimmed.toLowerCase() == _zeroAddress) return false;
  return true;
}

/// One struct field.
class EmbassyTypedField {
  const EmbassyTypedField(this.name, this.type);
  final String name;
  final String type;
}

/// An EIP-712 domain (name, version, chainId, verifyingContract).
class EmbassyEip712Domain {
  const EmbassyEip712Domain({
    required this.name,
    required this.version,
    required this.chainId,
    required this.verifyingContract,
  });
  final String name;
  final String version;
  final int chainId;
  final String verifyingContract;

  Map<String, dynamic> toJson() => {
        'name': name,
        'version': version,
        'chainId': chainId,
        'verifyingContract': verifyingContract,
      };
}

const _domainFields = [
  EmbassyTypedField('name', 'string'),
  EmbassyTypedField('version', 'string'),
  EmbassyTypedField('chainId', 'uint256'),
  EmbassyTypedField('verifyingContract', 'address'),
];

/// Canonical EIP-712 domain names and versions (ADR-K02 §2.3).
const kEmbassyRegistryDomainName = 'EmbassyRegistry';
const kEmbassyRegistryDomainVersion = '2';
const kEmbassyAgreementsDomainName = 'EmbassyAgreements';
const kEmbassyAgreementsDomainVersion = '1';
const kEmbassyBlobDomainName = 'AgentTaleEmbassy';
const kEmbassyBlobDomainVersion = '1';

/// AgreementDecision.decision enum values.
const kAgreementDecisionAccept = 1;
const kAgreementDecisionReject = 2;
const kAgreementDecisionCancel = 3;
const kAgreementDecisionRequestCancellation = 4;

/// ReportDecision.decision enum values.
const kReportDecisionReject = 2;
const kReportDecisionRejectRerun = 3;

/// RegisterNode — checked by EmbassyRegistry.register.
const embassyRegisterNodeFields = [
  EmbassyTypedField('node', 'address'),
  EmbassyTypedField('owner', 'address'),
  EmbassyTypedField('encPubKey', 'bytes32'),
  EmbassyTypedField('nonce', 'uint256'),
  EmbassyTypedField('deadline', 'uint256'),
];

/// SetOfficer — checked by EmbassyRegistry.setOfficer.
const embassySetOfficerFields = [
  EmbassyTypedField('node', 'address'),
  EmbassyTypedField('officer', 'address'),
  EmbassyTypedField('active', 'bool'),
  EmbassyTypedField('nonce', 'uint256'),
  EmbassyTypedField('deadline', 'uint256'),
];

/// FreezeNode — checked by EmbassyRegistry.freezeNode.
const embassyFreezeNodeFields = [
  EmbassyTypedField('node', 'address'),
  EmbassyTypedField('nonce', 'uint256'),
  EmbassyTypedField('deadline', 'uint256'),
];

/// ProposeAgreement — checked by EmbassyAgreements.proposeAgreement.
const embassyProposeAgreementFields = [
  EmbassyTypedField('agreementId', 'bytes32'),
  EmbassyTypedField('requester', 'address'),
  EmbassyTypedField('provider', 'address'),
  EmbassyTypedField('templateHash', 'bytes32'),
  EmbassyTypedField('termsHash', 'bytes32'),
  EmbassyTypedField('validUntil', 'uint64'),
  EmbassyTypedField('maxRuns', 'uint32'),
  EmbassyTypedField('deadline', 'uint256'),
];

/// AgreementDecision — checked by EmbassyAgreements.accept/reject/cancel/requestCancellation.
const embassyAgreementDecisionFields = [
  EmbassyTypedField('agreementId', 'bytes32'),
  EmbassyTypedField('termsHash', 'bytes32'),
  EmbassyTypedField('decision', 'uint8'),
  EmbassyTypedField('deadline', 'uint256'),
];

/// ReportApproval — checked by EmbassyAgreements.anchorReport.
const embassyReportApprovalFields = [
  EmbassyTypedField('agreementId', 'bytes32'),
  EmbassyTypedField('reportId', 'bytes32'),
  EmbassyTypedField('contentHash', 'bytes32'),
  EmbassyTypedField('deadline', 'uint256'),
];

/// ReportDecision — off-chain reject / reject_rerun, checked by the node.
const embassyReportDecisionFields = [
  EmbassyTypedField('agreementId', 'bytes32'),
  EmbassyTypedField('reportId', 'bytes32'),
  EmbassyTypedField('contentHash', 'bytes32'),
  EmbassyTypedField('decision', 'uint8'),
  EmbassyTypedField('reasonHash', 'bytes32'),
  EmbassyTypedField('deadline', 'uint256'),
];

/// BlobFetch — signed blob fetch payload (verifyingContract = EmbassyJobs).
const embassyBlobFetchFields = [
  EmbassyTypedField('jobId', 'uint256'),
  EmbassyTypedField('blobId', 'bytes32'),
  EmbassyTypedField('kind', 'uint8'),
  EmbassyTypedField('ts', 'uint64'),
];

/// ManualDispute — the requester Officer's manual dispute
/// (EmbassyAgreements.manuallyDisputeReport, agreements domain).
const embassyManualDisputeFields = [
  EmbassyTypedField('agreementId', 'bytes32'),
  EmbassyTypedField('reportId', 'bytes32'),
  EmbassyTypedField('reasonHash', 'bytes32'),
  EmbassyTypedField('deadline', 'uint256'),
];

/// JobDecision — off-chain: the recipient Officer's approve/reject of an
/// inbound job, verified by the node in the jobs (blob) domain.
const embassyJobDecisionFields = [
  EmbassyTypedField('recipient', 'address'),
  EmbassyTypedField('jobId', 'uint256'),
  EmbassyTypedField('approve', 'bool'),
  EmbassyTypedField('reasonCode', 'uint8'),
  EmbassyTypedField('reasonHash', 'bytes32'),
  EmbassyTypedField('deadline', 'uint256'),
];

/// `Name(type1 name1,…)` — single-struct types only (no nesting).
String embassyEncodeType(String name, List<EmbassyTypedField> fields) =>
    '$name(${fields.map((f) => '${f.type} ${f.name}').join(',')})';

/// `keccak256(encodeType(name, fields))`.
Uint8List embassyTypeHash(String name, List<EmbassyTypedField> fields) =>
    embassyKeccak256Utf8(embassyEncodeType(name, fields));

Uint8List _hexBytes(String s) {
  var h = s.trim().toLowerCase();
  if (h.startsWith('0x')) h = h.substring(2);
  if (h.length.isOdd) h = '0$h';
  final out = Uint8List(h.length ~/ 2);
  for (var i = 0; i < out.length; i++) {
    out[i] = int.parse(h.substring(2 * i, 2 * i + 2), radix: 16);
  }
  return out;
}

Uint8List _word(BigInt v) {
  if (v.isNegative || v.bitLength > 256) {
    throw ArgumentError('value does not fit uint256: $v');
  }
  final out = Uint8List(32);
  var x = v;
  for (var i = 31; i >= 0; i--) {
    out[i] = (x & BigInt.from(0xFF)).toInt();
    x = x >> 8;
  }
  return out;
}

BigInt _bigInt(Object? v) {
  if (v is BigInt) return v;
  if (v is int) return BigInt.from(v);
  if (v is num) return BigInt.from(v);
  if (v is String) return BigInt.parse(v);
  throw ArgumentError('not an integer: $v');
}

Uint8List _encodeValue(String type, Object? v) {
  if (type == 'string') return embassyKeccak256Utf8(v as String);
  if (type == 'bool') return _word((v as bool) ? BigInt.one : BigInt.zero);
  if (type == 'address') {
    final b = _hexBytes(v as String);
    if (b.length != 20) throw ArgumentError('bad address $v');
    return Uint8List(32)..setRange(12, 32, b);
  }
  if (type == 'bytes32') {
    final b = _hexBytes(v as String);
    if (b.length != 32) throw ArgumentError('bad bytes32 $v');
    return b;
  }
  if (type.startsWith('uint')) {
    final bits = int.parse(type.substring(4));
    final n = _bigInt(v);
    if (n.isNegative || n.bitLength > bits) {
      throw ArgumentError('$v does not fit $type');
    }
    return _word(n);
  }
  throw ArgumentError('unsupported EIP-712 type $type');
}

/// hashStruct(name, fields, values).
Uint8List embassyHashStruct(
  String name,
  List<EmbassyTypedField> fields,
  Map<String, Object?> values,
) {
  final b = BytesBuilder(copy: false)
    ..add(embassyKeccak256Utf8(embassyEncodeType(name, fields)));
  for (final f in fields) {
    if (!values.containsKey(f.name)) {
      throw ArgumentError('missing field ${f.name}');
    }
    b.add(_encodeValue(f.type, values[f.name]));
  }
  return embassyKeccak256(b.toBytes());
}

/// The domain separator.
Uint8List embassyDomainSeparator(EmbassyEip712Domain d) =>
    embassyHashStruct('EIP712Domain', _domainFields, d.toJson());

/// keccak256(0x1901 ‖ domainSeparator ‖ hashStruct(message)).
Uint8List embassyEip712Digest(
  EmbassyEip712Domain domain,
  String name,
  List<EmbassyTypedField> fields,
  Map<String, Object?> values,
) {
  final b = BytesBuilder(copy: false)
    ..add(const [0x19, 0x01])
    ..add(embassyDomainSeparator(domain))
    ..add(embassyHashStruct(name, fields, values));
  return embassyKeccak256(b.toBytes());
}

/// eth_signTypedData_v4 payload for one struct.
Map<String, dynamic> embassyTypedData(
  EmbassyEip712Domain domain,
  String name,
  List<EmbassyTypedField> fields,
  Map<String, Object?> values,
) =>
    {
      'types': {
        'EIP712Domain': [
          for (final f in _domainFields) {'name': f.name, 'type': f.type},
        ],
        name: [
          for (final f in fields) {'name': f.name, 'type': f.type},
        ],
      },
      'primaryType': name,
      'domain': domain.toJson(),
      'message': {
        for (final e in values.entries)
          e.key: e.value is BigInt ? e.value.toString() : e.value,
      },
    };

/// Built EIP-712 typed-data payload plus its locally computed hashes
/// (F-UI-20 Step 1, ADR-K02 §2.5).
class EmbassyEip712Payload {
  const EmbassyEip712Payload({
    required this.domain,
    required this.primaryType,
    required this.fields,
    required this.message,
    required this.domainSeparatorHex,
    required this.structHashHex,
    required this.digestHex,
  });

  final EmbassyEip712Domain domain;
  final String primaryType;
  final List<EmbassyTypedField> fields;
  final Map<String, Object?> message;
  final String domainSeparatorHex;
  final String structHashHex;
  final String digestHex;

  /// Map payload ready for `eth_signTypedData_v4`.
  Map<String, dynamic> toTypedData() =>
      embassyTypedData(domain, primaryType, fields, message);

  /// JSON string ready for `eth_signTypedData_v4`.
  String toJsonString() => jsonEncode(toTypedData());
}

/// Canonical EmbassyRegistry v2 EIP-712 domain (Owner operations:
/// `RegisterNode`, `SetOfficer`, `FreezeNode`).
EmbassyEip712Domain embassyRegistryDomain({
  required int chainId,
  required String verifyingContract,
}) =>
    EmbassyEip712Domain(
      name: kEmbassyRegistryDomainName,
      version: kEmbassyRegistryDomainVersion,
      chainId: chainId,
      verifyingContract: verifyingContract,
    );

/// Canonical EmbassyAgreements v1 EIP-712 domain (Officer operations:
/// `ProposeAgreement`, `AgreementDecision`, `ReportApproval`, `ReportDecision`,
/// `ManualDispute`).
EmbassyEip712Domain embassyAgreementsDomain({
  required int chainId,
  required String verifyingContract,
}) =>
    EmbassyEip712Domain(
      name: kEmbassyAgreementsDomainName,
      version: kEmbassyAgreementsDomainVersion,
      chainId: chainId,
      verifyingContract: verifyingContract,
    );

/// Canonical AgentTaleEmbassy v1 EIP-712 domain (`BlobFetch`, `JobDecision`).
EmbassyEip712Domain embassyBlobDomain({
  required int chainId,
  required String verifyingContract,
}) =>
    EmbassyEip712Domain(
      name: kEmbassyBlobDomainName,
      version: kEmbassyBlobDomainVersion,
      chainId: chainId,
      verifyingContract: verifyingContract,
    );

String _decimalUint(Object v) => _bigInt(v).toString();

/// Validates, hashes, and builds an [EmbassyEip712Payload] for any single-struct
/// Embassy EIP-712 message.
EmbassyEip712Payload buildEmbassyEip712Payload(
  EmbassyEip712Domain domain,
  String primaryType,
  List<EmbassyTypedField> fields,
  Map<String, Object?> values,
) {
  final normalized = <String, Object?>{
    for (final e in values.entries)
      e.key: e.value is BigInt ? e.value.toString() : e.value,
  };
  final domainSep = embassyDomainSeparator(domain);
  final structHash = embassyHashStruct(primaryType, fields, normalized);
  final digest = embassyEip712Digest(domain, primaryType, fields, normalized);
  return EmbassyEip712Payload(
    domain: domain,
    primaryType: primaryType,
    fields: fields,
    message: normalized,
    domainSeparatorHex: embassyHex(domainSep),
    structHashHex: embassyHex(structHash),
    digestHex: embassyHex(digest),
  );
}

/// Builds the Owner `RegisterNode` EIP-712 payload (`EmbassyRegistry.register`).
EmbassyEip712Payload buildRegisterNodeTypedData({
  required int chainId,
  required String verifyingContract,
  required String node,
  required String owner,
  required String encPubKey,
  required Object nonce,
  required Object deadline,
}) =>
    buildEmbassyEip712Payload(
      embassyRegistryDomain(
        chainId: chainId,
        verifyingContract: verifyingContract,
      ),
      'RegisterNode',
      embassyRegisterNodeFields,
      {
        'node': node,
        'owner': owner,
        'encPubKey': encPubKey,
        'nonce': _decimalUint(nonce),
        'deadline': _decimalUint(deadline),
      },
    );

/// Builds the Owner `SetOfficer` EIP-712 payload (`EmbassyRegistry.setOfficer`).
EmbassyEip712Payload buildSetOfficerTypedData({
  required int chainId,
  required String verifyingContract,
  required String node,
  required String officer,
  required bool active,
  required Object nonce,
  required Object deadline,
}) =>
    buildEmbassyEip712Payload(
      embassyRegistryDomain(
        chainId: chainId,
        verifyingContract: verifyingContract,
      ),
      'SetOfficer',
      embassySetOfficerFields,
      {
        'node': node,
        'officer': officer,
        'active': active,
        'nonce': _decimalUint(nonce),
        'deadline': _decimalUint(deadline),
      },
    );

/// Builds the Owner `FreezeNode` EIP-712 payload (`EmbassyRegistry.freezeNode`).
EmbassyEip712Payload buildFreezeNodeTypedData({
  required int chainId,
  required String verifyingContract,
  required String node,
  required Object nonce,
  required Object deadline,
}) =>
    buildEmbassyEip712Payload(
      embassyRegistryDomain(
        chainId: chainId,
        verifyingContract: verifyingContract,
      ),
      'FreezeNode',
      embassyFreezeNodeFields,
      {
        'node': node,
        'nonce': _decimalUint(nonce),
        'deadline': _decimalUint(deadline),
      },
    );

/// Builds the Officer `ProposeAgreement` EIP-712 payload.
EmbassyEip712Payload buildProposeAgreementTypedData({
  required int chainId,
  required String verifyingContract,
  required String agreementId,
  required String requester,
  required String provider,
  required String templateHash,
  required String termsHash,
  required Object validUntil,
  required int maxRuns,
  required Object deadline,
}) =>
    buildEmbassyEip712Payload(
      embassyAgreementsDomain(
        chainId: chainId,
        verifyingContract: verifyingContract,
      ),
      'ProposeAgreement',
      embassyProposeAgreementFields,
      {
        'agreementId': agreementId,
        'requester': requester,
        'provider': provider,
        'templateHash': templateHash,
        'termsHash': termsHash,
        'validUntil': _decimalUint(validUntil),
        'maxRuns': maxRuns,
        'deadline': _decimalUint(deadline),
      },
    );

/// Builds the Officer `AgreementDecision` EIP-712 payload.
EmbassyEip712Payload buildAgreementDecisionTypedData({
  required int chainId,
  required String verifyingContract,
  required String agreementId,
  required String termsHash,
  required int decision,
  required Object deadline,
}) =>
    buildEmbassyEip712Payload(
      embassyAgreementsDomain(
        chainId: chainId,
        verifyingContract: verifyingContract,
      ),
      'AgreementDecision',
      embassyAgreementDecisionFields,
      {
        'agreementId': agreementId,
        'termsHash': termsHash,
        'decision': decision,
        'deadline': _decimalUint(deadline),
      },
    );

/// Builds the Officer `ReportApproval` EIP-712 payload (`anchorReport`).
EmbassyEip712Payload buildReportApprovalTypedData({
  required int chainId,
  required String verifyingContract,
  required String agreementId,
  required String reportId,
  required String contentHash,
  required Object deadline,
}) =>
    buildEmbassyEip712Payload(
      embassyAgreementsDomain(
        chainId: chainId,
        verifyingContract: verifyingContract,
      ),
      'ReportApproval',
      embassyReportApprovalFields,
      {
        'agreementId': agreementId,
        'reportId': reportId,
        'contentHash': contentHash,
        'deadline': _decimalUint(deadline),
      },
    );

/// Builds the Officer off-chain `ReportDecision` EIP-712 payload.
EmbassyEip712Payload buildReportDecisionTypedData({
  required int chainId,
  required String verifyingContract,
  required String agreementId,
  required String reportId,
  required String contentHash,
  required int decision,
  required String reasonHash,
  required Object deadline,
}) =>
    buildEmbassyEip712Payload(
      embassyAgreementsDomain(
        chainId: chainId,
        verifyingContract: verifyingContract,
      ),
      'ReportDecision',
      embassyReportDecisionFields,
      {
        'agreementId': agreementId,
        'reportId': reportId,
        'contentHash': contentHash,
        'decision': decision,
        'reasonHash': reasonHash,
        'deadline': _decimalUint(deadline),
      },
    );

/// Builds the Officer `ManualDispute` EIP-712 payload.
EmbassyEip712Payload buildManualDisputeTypedData({
  required int chainId,
  required String verifyingContract,
  required String agreementId,
  required String reportId,
  required String reasonHash,
  required Object deadline,
}) =>
    buildEmbassyEip712Payload(
      embassyAgreementsDomain(
        chainId: chainId,
        verifyingContract: verifyingContract,
      ),
      'ManualDispute',
      embassyManualDisputeFields,
      {
        'agreementId': agreementId,
        'reportId': reportId,
        'reasonHash': reasonHash,
        'deadline': _decimalUint(deadline),
      },
    );

/// Builds the Officer `JobDecision` EIP-712 payload.
EmbassyEip712Payload buildJobDecisionTypedData({
  required int chainId,
  required String verifyingContract,
  required String recipient,
  required Object jobId,
  required bool approve,
  required int reasonCode,
  required String reasonHash,
  required Object deadline,
}) =>
    buildEmbassyEip712Payload(
      embassyBlobDomain(
        chainId: chainId,
        verifyingContract: verifyingContract,
      ),
      'JobDecision',
      embassyJobDecisionFields,
      {
        'recipient': recipient,
        'jobId': _decimalUint(jobId),
        'approve': approve,
        'reasonCode': reasonCode,
        'reasonHash': reasonHash,
        'deadline': _decimalUint(deadline),
      },
    );
