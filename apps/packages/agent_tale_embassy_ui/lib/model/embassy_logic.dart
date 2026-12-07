// lib/model/embassy_logic.dart — pure-Dart rules behind the Embassy screens
// (validation, error-code classification, link action availability, wei
// formatting). Kept free of Flutter/GetX so it unit-tests on the VM; the view
// maps the enums here to localized strings.

import 'dart:convert';

import 'package:agent_tale_embassy_ui/model/embassy_models.dart';

/// Every backend error code the Embassy screens explain (EMBASSY_API.md),
/// plus status-only fallbacks for the jobs/policies errors that carry no code.
enum EmbassyErrorKind {
  // node (#20)
  invalidBody,
  invalidDisplayName,
  invalidBlobEndpoint,
  nothingToUpdate,
  confirmationRequired,
  notRegistered,
  alreadyRegistered,
  keyMismatch,
  rotationIncomplete,
  keyAheadOfChain,
  insufficientGas,
  signerMismatch,
  registryPaused,
  chainNotConfigured,
  chainWritesUnavailable,
  chainReadsUnavailable,
  chainReadFailed,
  chainTimeout,
  chainWriteFailed,
  keyringError,
  // links (#18)
  badScope,
  directionRequired,
  notAuthorized,
  scopeMismatch,
  linkState,
  linkNotActive,
  nodeInactive,
  chainFailed,
  paused,
  // shared / status fallbacks
  forbidden,
  notFound,
  badRequest,
  conflict,
  unavailable,
  network,
  unknown,
}

const _codeKinds = <String, EmbassyErrorKind>{
  'invalid_body': EmbassyErrorKind.invalidBody,
  'invalid_display_name': EmbassyErrorKind.invalidDisplayName,
  'invalid_blob_endpoint': EmbassyErrorKind.invalidBlobEndpoint,
  'nothing_to_update': EmbassyErrorKind.nothingToUpdate,
  'confirmation_required': EmbassyErrorKind.confirmationRequired,
  'not_registered': EmbassyErrorKind.notRegistered,
  'already_registered': EmbassyErrorKind.alreadyRegistered,
  'key_mismatch': EmbassyErrorKind.keyMismatch,
  'rotation_incomplete': EmbassyErrorKind.rotationIncomplete,
  'key_ahead_of_chain': EmbassyErrorKind.keyAheadOfChain,
  'insufficient_gas': EmbassyErrorKind.insufficientGas,
  'signer_mismatch': EmbassyErrorKind.signerMismatch,
  'registry_paused': EmbassyErrorKind.registryPaused,
  'chain_not_configured': EmbassyErrorKind.chainNotConfigured,
  'chain_writes_unavailable': EmbassyErrorKind.chainWritesUnavailable,
  'chain_reads_unavailable': EmbassyErrorKind.chainReadsUnavailable,
  'chain_read_failed': EmbassyErrorKind.chainReadFailed,
  'chain_timeout': EmbassyErrorKind.chainTimeout,
  'chain_write_failed': EmbassyErrorKind.chainWriteFailed,
  'keyring_error': EmbassyErrorKind.keyringError,
  'bad_scope': EmbassyErrorKind.badScope,
  'direction_required': EmbassyErrorKind.directionRequired,
  'not_authorized': EmbassyErrorKind.notAuthorized,
  'scope_mismatch': EmbassyErrorKind.scopeMismatch,
  'link_state': EmbassyErrorKind.linkState,
  'link_not_active': EmbassyErrorKind.linkNotActive,
  'node_inactive': EmbassyErrorKind.nodeInactive,
  'chain_failed': EmbassyErrorKind.chainFailed,
  'paused': EmbassyErrorKind.paused,
  'unavailable': EmbassyErrorKind.unavailable,
  'forbidden': EmbassyErrorKind.forbidden,
  'not_found': EmbassyErrorKind.notFound,
  'bad_request': EmbassyErrorKind.badRequest,
};

/// Classifies a failed call: a known `code` wins, otherwise the HTTP status.
EmbassyErrorKind embassyErrorKind(EmbassyResult<dynamic> r) {
  final byCode = _codeKinds[r.code ?? ''];
  if (byCode != null) return byCode;
  return switch (r.statusCode) {
    0 => EmbassyErrorKind.network,
    400 => EmbassyErrorKind.badRequest,
    403 => EmbassyErrorKind.forbidden,
    404 => EmbassyErrorKind.notFound,
    409 => EmbassyErrorKind.conflict,
    503 => EmbassyErrorKind.unavailable,
    504 => EmbassyErrorKind.chainTimeout,
    _ => EmbassyErrorKind.unknown,
  };
}

// ── Job arguments ───────────────────────────────────────────────────────────

enum ArgsIssue { notJson, notObject }

/// Empty input → `{}`; otherwise it must be a JSON object.
({Map<String, dynamic>? args, ArgsIssue? issue}) parseJobArgs(String raw) {
  final text = raw.trim();
  if (text.isEmpty) return (args: const <String, dynamic>{}, issue: null);
  try {
    final v = jsonDecode(text);
    if (v is Map<String, dynamic>) return (args: v, issue: null);
    return (args: null, issue: ArgsIssue.notObject);
  } on FormatException {
    return (args: null, issue: ArgsIssue.notJson);
  }
}

String prettyJson(Object? v) => const JsonEncoder.withIndent('  ').convert(v);

// ── Tool references / scope lists ───────────────────────────────────────────

final _toolRef = RegExp(r'^[^/\s]+/[^/\s]+$');
final _address = RegExp(r'^0x[0-9a-fA-F]{40}$');

/// `"<toolset>/<tool>"`.
bool isToolRef(String s) => _toolRef.hasMatch(s);
bool isPeerAddress(String s) => _address.hasMatch(s.trim());

const maxScopeTools = 500;

enum ScopeIssue { empty, badEntry, tooMany }

/// Splits a scope list typed one per line or comma-separated. Dedupes and
/// sorts like the backend does. [allowEmpty] is for `grant` (`[]` = clear).
({List<String> tools, ScopeIssue? issue, String bad}) parseScopeList(
  String raw, {
  bool allowEmpty = false,
}) {
  final items = raw
      .split(RegExp(r'[\n,]'))
      .map((s) => s.trim())
      .where((s) => s.isNotEmpty)
      .toSet()
      .toList()
    ..sort();
  for (final t in items) {
    if (!isToolRef(t)) {
      return (tools: const [], issue: ScopeIssue.badEntry, bad: t);
    }
  }
  if (items.isEmpty && !allowEmpty) {
    return (tools: const [], issue: ScopeIssue.empty, bad: '');
  }
  if (items.length > maxScopeTools) {
    return (tools: const [], issue: ScopeIssue.tooMany, bad: '');
  }
  return (tools: items, issue: null, bad: '');
}

/// Policy `peer`: an address or `*`.
bool isPolicyPeer(String s) => s.trim() == '*' || isPeerAddress(s);

/// Policy `tool`: `<toolset>/<tool>` or `*`.
bool isPolicyTool(String s) => s.trim() == '*' || isToolRef(s.trim());

// ── Node registration fields ────────────────────────────────────────────────

/// 1..64 UTF-8 bytes, no control characters (mirrors `invalid_display_name`).
bool isValidDisplayName(String s) {
  final bytes = utf8.encode(s);
  if (bytes.isEmpty || bytes.length > 64) return false;
  return !s.runes.any((r) => r < 0x20 || r == 0x7f);
}

/// Client-side pre-check of `invalid_blob_endpoint`: https, bare origin
/// (`https://host[:port]`), no credentials/path/query/fragment, ≤256 bytes.
/// Public-address resolution is only checked by the server.
bool isValidBlobEndpoint(String s) {
  if (s.isEmpty || utf8.encode(s).length > 256) return false;
  final uri = Uri.tryParse(s);
  if (uri == null || uri.scheme != 'https' || uri.host.isEmpty) return false;
  if (uri.userInfo.isNotEmpty || uri.hasQuery || uri.hasFragment) return false;
  return uri.path.isEmpty || uri.path == '/';
}

// ── Display helpers ─────────────────────────────────────────────────────────

/// `0x1234…abcd`.
String shortAddress(String a) =>
    a.length > 12 ? '${a.substring(0, 6)}…${a.substring(a.length - 4)}' : a;

/// A peer as a person recognises it: `Acme · 0x1234…abcd`, or just the short
/// address when the registry name is unknown. [full] keeps the whole address.
String peerLabel(String name, String address, {bool full = false}) {
  final a = full ? address : shortAddress(address);
  return name.isEmpty ? a : '$name · $a';
}

/// Wei (decimal string) → native units with [decimals] fraction digits,
/// truncated. Empty/unparseable → empty string.
String formatWei(String wei, {int decimals = 4}) {
  final v = BigInt.tryParse(wei.trim());
  if (v == null) return '';
  final unit = BigInt.from(10).pow(18);
  final whole = v ~/ unit;
  final frac = (v % unit).toString().padLeft(18, '0').substring(0, decimals);
  return decimals == 0 ? '$whole' : '$whole.$frac';
}

/// Reason codes the operator may pick on reject (ADR §3.3); 5 is the default.
const rejectReasonCodes = [1, 2, 3, 4, 5, 6, 7, 8];
const defaultRejectReason = 5;

// ── Links ───────────────────────────────────────────────────────────────────

/// Remote nodes a job can be sent to: our outbound links that are Active.
List<EmbassyLink> sendableLinks(Iterable<EmbassyLink> links) =>
    links.where((l) => l.isOut && l.isActive).toList(growable: false);

enum LinkAction {
  accept,
  counter,
  acceptCounter,
  reject,
  revoke,
  grant,
  attachScope
}

bool _same(String a, String b) => a.toLowerCase() == b.toLowerCase();

/// Which operator actions a link row offers, from this node's ([self]) view.
Set<LinkAction> linkActions(EmbassyLink l, String self) {
  final out = <LinkAction>{};
  final offeredByPeer = l.offeredBy.isNotEmpty && !_same(l.offeredBy, self);
  if (l.hasPending) {
    // The peer proposed an inbound link (peer → self): accept or counter it.
    if (!l.isOut && l.pending == 'proposed' && offeredByPeer) {
      out.addAll({LinkAction.accept, LinkAction.counter});
    }
    // The peer countered the link we proposed (self → peer).
    if (l.isOut && l.pending == 'countered' && offeredByPeer) {
      out.add(LinkAction.acceptCounter);
    }
    out.add(LinkAction.reject);
  }
  if (l.isActive) {
    out.add(LinkAction.revoke);
    // A grant is set by the callee — us, on an inbound link.
    if (!l.isOut) out.add(LinkAction.grant);
  }
  if (missingScopeKinds(l).isNotEmpty) out.add(LinkAction.attachScope);
  return out;
}

/// Scope kinds (`pending|agreed|grant`) whose hash the mirror shows but whose
/// list this node does not know — candidates for `POST /links/:peer/scope`.
List<String> missingScopeKinds(EmbassyLink l) => [
      if (_hasHash(l.pendingScopeHash) && l.pendingTools == null) 'pending',
      if (_hasHash(l.agreedScopeHash) && l.agreedTools == null) 'agreed',
      if (_hasHash(l.grantScopeHash) && l.grantTools == null) 'grant',
    ];

/// A cleared grant may come back as `0x0…0`; that is "no hash", not unknown.
bool _hasHash(String h) =>
    h.replaceFirst('0x', '').replaceAll('0', '').isNotEmpty;
