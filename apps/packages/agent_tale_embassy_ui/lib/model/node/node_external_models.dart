// Apps connected over External MCP, and the setup text for each of them.
import 'dart:convert';

enum NodeExternalApp {
  claudeCode('claude-code', 'Claude Code', 'claude'),
  codex('codex', 'Codex', 'codex'),
  claudeDesktop('claude-desktop', 'Claude Desktop', '');

  const NodeExternalApp(this.id, this.label, this.cli);
  final String id, label, cli;

  static String labelOf(String id) =>
      values.where((a) => a.id == id).firstOrNull?.label ?? id;

  /// What the user pastes: a PowerShell command, or the settings of an app
  /// without one. `'--'` is quoted because PowerShell drops a bare `--` when
  /// the command is a script, as in an npm install.
  String setup({
    required String node,
    required String panel,
    required String user,
  }) {
    if (cli.isEmpty) {
      return '''
{ "mcpServers": { "embassy": {
  "command": "C:\\\\Users\\\\<$user>\\\\AppData\\\\Local\\\\Embassy\\\\MCP\\\\embassy-mcp.exe",
  "args": ["--client", "$id",
           "--node", "$node",
           "--panel", "$panel"]
} } }''';
    }
    final scope = this == claudeCode ? ' --scope user' : '';
    return '''
$cli mcp add$scope embassy '--' `
  "\$env:LOCALAPPDATA\\Embassy\\MCP\\embassy-mcp.exe" `
  --client $id --node $node `
  --panel $panel''';
  }
}

class NodeExternalDevice {
  const NodeExternalDevice({
    required this.id,
    required this.client,
    required this.grants,
    this.lastUsed = 0,
    this.accessUntil = 0,
    this.codeUntil = 0,
  });

  factory NodeExternalDevice.fromJson(Map<String, dynamic> j) =>
      NodeExternalDevice(
        id: j['ID'] as String? ?? '',
        client: j['Client'] as String? ?? '',
        grants: switch (j['Grants']) {
          final String raw when raw.isNotEmpty =>
            (jsonDecode(raw) as List).cast<String>(),
          _ => const [],
        },
        lastUsed: j['LastUsed'] as int? ?? 0,
        accessUntil: j['AccessUntil'] as int? ?? 0,
        codeUntil: j['ChallengeUntil'] as int? ?? 0,
      );

  final String id, client;
  final List<String> grants;

  /// Unix seconds.
  final int lastUsed, accessUntil, codeUntil;

  String get name => NodeExternalApp.labelOf(client);
  int get toolCount => grants.where((g) => g.startsWith('tool:')).length;
}
