// Per-peer job policies (F-UI-16): Operator manages per-peer/tool inbound job
// rules (`deny` / `approve`) in a table; adding and editing open a dialog.
// Refreshed live by `link.status` and partner SSE events.
import 'dart:async';

import 'package:agent_tale_core/agent_tale_core.dart';
import 'package:flutter/material.dart';

import '../../../model/embassy_logic.dart';
import '../../../model/embassy_models.dart';
import '../../../model/node/node_fed_models.dart';
import '../../../model/node/node_links_jobs_models.dart';
import '../../../model/node/node_models.dart';
import '../../../service/node/node_api_fed.dart';
import '../../../service/node/node_api_links_jobs.dart';
import '../../../service/node/node_api_ops.dart';
import '../../../service/node/node_event_stream.dart';
import '../../widget/node/embassy_error_note.dart';
import '../../widget/node/node_policy_dialogs.dart';
import '../../widget/node/node_policy_widgets.dart';
import '../../widget/node/node_scope.dart';

class NodePoliciesScreen extends StatefulWidget {
  const NodePoliciesScreen({super.key});

  @override
  State<NodePoliciesScreen> createState() => _NodePoliciesScreenState();
}

class _NodePoliciesScreenState extends State<NodePoliciesScreen> {
  List<EmbassyPolicy>? _policies;
  NodeError? _loadError;
  NodeError? _writeError;
  String _success = '';
  String _mode = '';
  bool _busy = false;
  int _request = 0;

  // Names and choices for the dialog; null when the node did not answer.
  List<NodePeer>? _peers;
  List<String>? _tools;
  Map<String, NodeDirectoryEntry> _directory = const {};
  Future<void>? _names;

  NodeLiveRefresher? _live;

  bool get _operator =>
      NodeScope.of(context).session.roles.contains(NodeRole.operator);

  @override
  void didChangeDependencies() {
    super.didChangeDependencies();
    if (_live == null) {
      _live = NodeLiveRefresher(
        stream: NodeScope.of(context).events,
        matches: (e) => isLinkEvent(e) || e.type.startsWith('peer'),
        onRefresh: _refresh,
      );
      _refresh();
    }
  }

  @override
  void dispose() {
    _live?.cancel();
    super.dispose();
  }

  void _refresh() {
    if (!mounted || !_operator) return;
    _names = _loadNames();
    unawaited(_loadPolicies());
  }

  Future<void> _loadPolicies() async {
    final request = ++_request;
    final result = await NodeScope.of(context).session.api.policies();
    if (!mounted || request != _request) return;
    setState(() {
      _loadError = result.error;
      if (result.ok) _policies = result.data;
    });
  }

  Future<void> _loadNames() async {
    final api = NodeScope.of(context).session.api;
    final (peers, directory, tools) =
        await (api.peers(), api.directory(), api.tools()).wait;
    if (!mounted) return;
    setState(() {
      _peers = peers.data ?? _peers;
      _tools = tools.data == null
          ? _tools
          : ({
              for (final t in tools.data!.tools)
                if (isPolicyTool('${t.service}/${t.name}'))
                  '${t.service}/${t.name}',
            }.toList()
            ..sort());
      final nodes = directory.data?.nodes;
      if (nodes != null) {
        _directory = {for (final n in nodes) n.node.toLowerCase(): n};
      }
    });
  }

  Map<String, NodePeer> get _peersByWallet => {
        for (final p in _peers ?? const <NodePeer>[]) p.wallet.toLowerCase(): p,
      };

  void _clearNotes() {
    _success = '';
    _writeError = null;
  }

  Future<void> _openDialog([EmbassyPolicy? rule]) async {
    if (_busy) return;
    setState(() {
      _busy = true;
      _clearNotes();
    });
    // The dialog offers what the node knows; wait for the first answer.
    await _names;
    if (!mounted) return;
    await showAppDialog<void>(
      context: context,
      builder: (_) => NodePolicyDialog(
        rule: rule,
        peers: _peers
            ?.where((p) => p.trust == PeerTrust.trusted)
            .toList(growable: false),
        tools: _tools,
        existing: _policies ?? const [],
        directoryByWallet: _directory,
        onSave: _save,
      ),
    );
    if (mounted) setState(() => _busy = false);
  }

  Future<NodeError?> _save(String peer, String tool, String mode) async {
    final result =
        await NodeScope.of(context).session.api.putPolicy(peer, tool, mode);
    if (mounted && result.ok) {
      setState(() => _success = context.l10n.embassyPolicySaved);
      unawaited(_loadPolicies());
    }
    return result.error;
  }

  Future<void> _delete(EmbassyPolicy rule) async {
    if (_busy) return;
    final l = context.l10n;
    setState(_clearNotes);
    final confirmed = await ConfirmDialog.show(
      context,
      title: l.embassyPolicyDeleteTitle,
      message: l.embassyPolicyDeleteBody(
        nodePolicyPeerLabel(
          context,
          rule.peer,
          peers: _peersByWallet,
          directory: _directory,
        ),
        nodePolicyToolLabel(context, rule.tool),
      ),
      confirmLabel: l.commonDelete,
      cancelLabel: l.commonCancel,
      isDestructive: true,
    );
    if (!confirmed || !mounted || _busy) return;
    setState(() => _busy = true);
    final result =
        await NodeScope.of(context).session.api.deletePolicy(rule.id);
    if (!mounted) return;
    setState(() {
      _busy = false;
      _writeError = result.error;
      if (result.ok) _success = l.embassyPolicyDeleted;
    });
    if (result.ok) await _loadPolicies();
  }

  @override
  Widget build(BuildContext context) {
    final l = context.l10n;
    return ModulePage(
      maxWidth: AppSizing.pageMaxWide,
      child: Column(
        crossAxisAlignment: CrossAxisAlignment.stretch,
        children: [
          ModulePageHeader(
            eyebrow: l.embassyNodeAppTitle,
            title: l.embassyTabPolicies,
            subtitle: l.embassyPoliciesBlurb,
            ctaLabel: _operator ? l.embassyPolicyNew : null,
            onCta: _operator ? _openDialog : null,
          ),
          if (_writeError != null) ...[
            const Gap(AppSpacing.x12),
            EmbassyErrorNote(_writeError!),
          ],
          if (_success.isNotEmpty) ...[
            const Gap(AppSpacing.x12),
            Semantics(
              liveRegion: true,
              child: InlineNote(_success, tone: NoteTone.ok),
            ),
          ],
          if (_operator) ...[
            const Gap(AppSpacing.x16),
            NodePolicyTable(
              policies: _policies,
              modeFilter: _mode,
              onModeChanged: (mode) => setState(() => _mode = mode),
              onEdit: _openDialog,
              onDelete: _delete,
              peersByWallet: _peersByWallet,
              directoryByWallet: _directory,
              enabled: !_busy,
              error: _loadError,
              onRetry: _loadPolicies,
            ),
          ],
        ],
      ),
    );
  }
}
