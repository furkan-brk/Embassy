// Models for the "local command" (stdio) package catalog: what the backend says
// about a `.mcp.json`-style (command, args) entry, and the admin-curated rows
// behind it. Pure Dart — no Flutter imports.

import 'dart:convert';

/// What the backend decided for one (command, args) entry. Only an [approved]
/// entry can be previewed or imported; [args] is then the argv that will
/// actually run (catalog-pinned version), which may differ from what the user
/// typed ([rewritten]).
enum StdioResolveStatus { approved, pending, rejected, unsupported }

class StdioResolution {
  final StdioResolveStatus status;
  final String? reason;
  final String? command;
  final String? package;
  final String? version;
  final List<String> args;
  final List<String> requiredEnv;
  final bool rewritten;
  final bool unpinned;
  final String? hint;

  const StdioResolution({
    required this.status,
    this.reason,
    this.command,
    this.package,
    this.version,
    this.args = const [],
    this.requiredEnv = const [],
    this.rewritten = false,
    this.unpinned = false,
    this.hint,
  });

  bool get isApproved => status == StdioResolveStatus.approved;

  /// A pinned, exact version is known, so an approval can be requested.
  bool get canRequest =>
      status == StdioResolveStatus.pending &&
      (version ?? '').isNotEmpty &&
      !unpinned;

  factory StdioResolution.fromJson(Map<String, dynamic> j) {
    List<String> strings(Object? v) => ((v as List<dynamic>?) ?? const [])
        .whereType<String>()
        .toList(growable: false);
    return StdioResolution(
      status: switch (j['status']) {
        'approved' => StdioResolveStatus.approved,
        'pending' => StdioResolveStatus.pending,
        'rejected' => StdioResolveStatus.rejected,
        _ => StdioResolveStatus.unsupported,
      },
      reason: j['reason'] as String?,
      command: j['command'] as String?,
      package: j['package'] as String?,
      version: j['version'] as String?,
      args: strings(j['args']),
      requiredEnv: strings(j['required_env']),
      rewritten: j['rewritten'] == true,
      unpinned: j['unpinned'] == true,
      hint: j['hint'] as String?,
    );
  }

  /// Used when the resolve call itself failed: nothing is importable.
  const StdioResolution.unavailable()
      : status = StdioResolveStatus.unsupported,
        reason = null,
        command = null,
        package = null,
        version = null,
        args = const [],
        requiredEnv = const [],
        rewritten = false,
        unpinned = false,
        hint = null;
}

/// GET /toolsets/capabilities.
class ToolsetCapabilities {
  /// False on deployments without the sandbox runner (prod today): the UI must
  /// not offer "Local command" at all.
  final bool stdioEnabled;
  final List<String> commands;

  const ToolsetCapabilities({
    this.stdioEnabled = false,
    this.commands = const [],
  });

  factory ToolsetCapabilities.fromJson(Map<String, dynamic> j) =>
      ToolsetCapabilities(
        stdioEnabled: j['stdio_enabled'] == true,
        commands: ((j['commands'] as List<dynamic>?) ?? const [])
            .whereType<String>()
            .toList(growable: false),
      );
}

/// One row of the admin catalog (GET /toolsets/stdio/catalog).
class StdioPackageModel {
  final int id;
  final String command;
  final String package;
  final String version;
  final List<String> canonicalArgs;
  final bool allowUserArgs;
  final String argPattern;
  final List<String> requiredEnv;
  final String status; // pending | approved | rejected
  final String requestedBy;
  final String note;

  const StdioPackageModel({
    required this.id,
    required this.command,
    required this.package,
    required this.version,
    this.canonicalArgs = const [],
    this.allowUserArgs = false,
    this.argPattern = '',
    this.requiredEnv = const [],
    this.status = 'pending',
    this.requestedBy = '',
    this.note = '',
  });

  bool get isPending => status == 'pending';
  bool get isApproved => status == 'approved';

  factory StdioPackageModel.fromJson(Map<String, dynamic> j) {
    // canonical_args / required_env are JSON-encoded strings server-side.
    List<String> decode(Object? v) {
      Object? value = v;
      if (value is String && value.isNotEmpty) {
        try {
          value = jsonDecode(value);
        } catch (_) {
          return const [];
        }
      }
      if (value is List) {
        return value.whereType<String>().toList(growable: false);
      }
      return const [];
    }

    return StdioPackageModel(
      id: (j['id'] as num?)?.toInt() ?? 0,
      command: j['command'] as String? ?? '',
      package: j['package'] as String? ?? '',
      version: j['version'] as String? ?? '',
      canonicalArgs: decode(j['canonical_args']),
      allowUserArgs: j['allow_user_args'] == true,
      argPattern: j['arg_pattern'] as String? ?? '',
      requiredEnv: decode(j['required_env']),
      status: j['status'] as String? ?? 'pending',
      requestedBy: j['requested_by'] as String? ?? '',
      note: j['note'] as String? ?? '',
    );
  }
}
