// Parses a Claude-Code-style `.mcp.json` (`{"mcpServers": {...}}`, or the
// inner `mcpServers` object pasted directly) into entries the MCP Server
// import form (toolset_import_bar.dart) can prefill from. Pure Dart — no
// Flutter imports — so it stays unit-testable on the VM.

import 'dart:convert';

/// Executables that can name a catalog package: only commands that run a
/// *published package*. `node`, `python` and `python3` were dropped — they run
/// arbitrary scripts (`-e`, `-c`) and can never map to an approved package.
/// The server is authoritative (catalog + sandbox allow-list); this list exists
/// so the UI can refuse a bad entry with a specific message instead of a
/// generic 400. Shared by the manual import form and the `.mcp.json` paste
/// parser — do not duplicate it.
const mcpAllowedCommands = <String>[
  'npx',
  'uvx',
  'deno',
];

/// True when [command] is a bare, allow-listed executable name. Rejects paths
/// and anything carrying shell metacharacters even if the basename matches.
bool isAllowedMcpCommand(String command) {
  final c = command.trim();
  if (c.isEmpty) return false;
  return mcpAllowedCommands.contains(c);
}

/// Why an entry can't be prefilled into the MCP Server form.
enum McpConfigUnsupportedReason {
  /// Has a `command`, but not one the sandboxed runner will launch.
  commandNotAllowed,

  /// Neither `command` nor `url` — not a recognisable server entry.
  noUrl,
}

/// One top-level key of `mcpServers`, classified for the paste-to-prefill
/// flow. A [supported] entry is importable and is either *remote* ([url] set)
/// or *stdio* ([command] set, with [args]/[env]); unsupported ones carry only
/// enough to explain why. [detectedCommandUrl] is a secondary hint only — a
/// stdio wrapper such as `npx mcp-remote <url>` names a real remote endpoint
/// in its args, which is worth showing but is no longer the import path.
class McpConfigEntry {
  final String key;
  final bool supported;
  final String? url;

  /// Stdio shape. [command] is set (and allow-listed) exactly when this entry
  /// should be imported as a local process rather than a remote endpoint;
  /// it is also set on a `commandNotAllowed` rejection so the UI can name it.
  final String? command;
  final List<String> args;

  /// Literal env values only. Keys whose value was a `${VAR}`-style placeholder
  /// are listed in [envPlaceholders] instead and are never sent as-is — a
  /// literal "${TOKEN}" would be stored and then fail at the first call.
  final Map<String, String> env;
  final List<String> envPlaceholders;

  final String? authHeaderName;

  /// Null when there was no header, or when the header's value was a
  /// `${VAR}`-style placeholder rather than a literal secret — never filled
  /// in automatically, since that would silently save a broken credential.
  final String? authHeaderValue;
  final bool valueIsPlaceholder;
  final bool extraHeadersIgnored;
  final String? detectedCommandUrl;
  final McpConfigUnsupportedReason? reason;

  const McpConfigEntry({
    required this.key,
    required this.supported,
    this.url,
    this.command,
    this.args = const [],
    this.env = const {},
    this.envPlaceholders = const [],
    this.authHeaderName,
    this.authHeaderValue,
    this.valueIsPlaceholder = false,
    this.extraHeadersIgnored = false,
    this.detectedCommandUrl,
    this.reason,
  });

  /// True for a supported entry that must be imported as a local process.
  bool get isStdio => supported && command != null;
}

class McpConfigParseResult {
  final List<McpConfigEntry> entries;

  /// Set only when [raw] itself wasn't parseable JSON — a per-entry problem
  /// (e.g. an unsupported stdio server) is not an error, it's just a row
  /// with `supported: false`.
  final String? error;

  const McpConfigParseResult({this.entries = const [], this.error});
}

final _placeholderPattern = RegExp(r'^\$\{.+\}$');
final _urlPattern = RegExp(r'^https?://\S+$');

McpConfigParseResult parseMcpConfig(String raw) {
  final trimmed = raw.trim();
  if (trimmed.isEmpty) {
    return const McpConfigParseResult(error: 'empty');
  }
  Map<String, dynamic> root;
  try {
    final decoded = jsonDecode(trimmed);
    if (decoded is! Map<String, dynamic>) {
      return const McpConfigParseResult(error: 'not_object');
    }
    root = decoded;
  } catch (_) {
    return const McpConfigParseResult(error: 'invalid_json');
  }

  // Accept either the full `.mcp.json` shape or a bare `mcpServers` map.
  final serversRaw = root['mcpServers'];
  final servers = serversRaw is Map<String, dynamic> ? serversRaw : root;

  final entries = <McpConfigEntry>[];
  for (final e in servers.entries) {
    final key = e.key;
    final value = e.value;
    if (value is! Map<String, dynamic>) continue;
    entries.add(_parseEntry(key, value));
  }
  return McpConfigParseResult(entries: entries);
}

McpConfigEntry _parseEntry(String key, Map<String, dynamic> value) {
  final command = value['command'] as String?;
  final url = value['url'] as String?;
  // `type` is how Claude Code / Cursor label a server: "stdio", "http",
  // "streamable-http" or "sse". When it says the server is remote and a URL is
  // present, the URL wins over a stray `command` — the author meant a remote.
  final type = (value['type'] as String?)?.trim().toLowerCase();
  final declaredRemote =
      type == 'http' || type == 'streamable-http' || type == 'sse';

  if (command != null &&
      command.trim().isNotEmpty &&
      !(declaredRemote && url != null && url.isNotEmpty)) {
    final cmd = command.trim();
    final args = ((value['args'] as List<dynamic>?) ?? const [])
        .whereType<String>()
        .toList(growable: false);
    String? detected;
    for (final a in args) {
      if (_urlPattern.hasMatch(a)) {
        detected = a;
        break;
      }
    }
    if (!isAllowedMcpCommand(cmd)) {
      return McpConfigEntry(
        key: key,
        supported: false,
        command: cmd,
        args: args,
        reason: McpConfigUnsupportedReason.commandNotAllowed,
        detectedCommandUrl: detected,
      );
    }
    final rawEnv = value['env'];
    final env = <String, String>{};
    final placeholders = <String>[];
    if (rawEnv is Map<String, dynamic>) {
      for (final e in rawEnv.entries) {
        final v = e.value;
        if (v is! String) continue;
        if (_placeholderPattern.hasMatch(v)) {
          placeholders.add(e.key);
        } else {
          env[e.key] = v;
        }
      }
    }
    return McpConfigEntry(
      key: key,
      supported: true,
      command: cmd,
      args: args,
      env: env,
      envPlaceholders: placeholders,
      detectedCommandUrl: detected,
    );
  }

  if (url == null || url.isEmpty) {
    return McpConfigEntry(
      key: key,
      supported: false,
      reason: McpConfigUnsupportedReason.noUrl,
    );
  }

  final headers = value['headers'];
  String? headerName;
  String? headerValue;
  var placeholder = false;
  var extraIgnored = false;
  if (headers is Map<String, dynamic> && headers.isNotEmpty) {
    final sorted = headers.entries.toList();
    final first = sorted.first;
    headerName = first.key;
    final rawValue = first.value;
    if (rawValue is String && _placeholderPattern.hasMatch(rawValue)) {
      placeholder = true;
    } else if (rawValue is String) {
      headerValue = rawValue;
    }
    extraIgnored = sorted.length > 1;
  }

  return McpConfigEntry(
    key: key,
    supported: true,
    url: url,
    authHeaderName: headerName,
    authHeaderValue: headerValue,
    valueIsPlaceholder: placeholder,
    extraHeadersIgnored: extraIgnored,
  );
}
