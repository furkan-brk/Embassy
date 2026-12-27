// Dialog of the Jobs page: calls a peer's tool. It closes once the node has
// taken the job; on an error it stays open with everything typed so far.
import 'package:agent_tale_core/agent_tale_core.dart';
import 'package:flutter/material.dart';

import '../../../../model/embassy_logic.dart';
import '../../../../model/embassy_models.dart';
import '../../../../model/node/node_models.dart';
import '../../../../service/node/node_api.dart';
import '../../../../service/node/node_api_links_jobs.dart';
import '../../embassy/embassy_shared.dart';
import '../common/embassy_error_note.dart';

class NodeSendJobDialog extends StatefulWidget {
  const NodeSendJobDialog({super.key, required this.api});

  /// Passed in: the dialog opens outside the page's NodeScope.
  final NodeApi api;

  /// True when a job was sent.
  static Future<bool> show(BuildContext context, NodeApi api) async =>
      await showAppDialog<bool>(
        context: context,
        builder: (_) => NodeSendJobDialog(api: api),
      ) ??
      false;

  @override
  State<NodeSendJobDialog> createState() => _NodeSendJobDialogState();
}

class _NodeSendJobDialogState extends State<NodeSendJobDialog> {
  final _manualTool = TextEditingController();
  final _args = TextEditingController();

  /// Peers that accept jobs from this node; null while loading.
  List<EmbassyLink>? _links;
  NodeError? _linksError;
  String? _peer;
  String? _tool;
  String? _toolError;
  String? _argsError;
  NodeError? _error;
  bool _sending = false;

  @override
  void initState() {
    super.initState();
    _load();
  }

  @override
  void dispose() {
    _manualTool.dispose();
    _args.dispose();
    super.dispose();
  }

  Future<void> _load() async {
    final res = await widget.api.links();
    if (!mounted) return;
    setState(() {
      _linksError = res.error;
      if (res.ok) _links = sendableLinks(res.data?.links ?? const []);
    });
  }

  EmbassyLink? get _link =>
      _links?.where((l) => l.peer == _peer).firstOrNull ?? _links?.firstOrNull;
  List<String> get _scoped => _link?.effectiveTools ?? const [];
  String get _chosenTool => _scoped.isEmpty
      ? _manualTool.text.trim()
      : _scoped.contains(_tool)
          ? _tool!
          : _scoped.first;

  Future<void> _send() async {
    final l = context.l10n;
    final link = _link;
    if (link == null) return;
    final tool = _chosenTool;
    final parsed = parseJobArgs(_args.text);
    setState(() {
      _error = null;
      _toolError = isToolRef(tool) ? null : l.embassyToolInvalid;
      _argsError = switch (parsed.issue) {
        null => null,
        ArgsIssue.notJson => l.embassyArgsNotJson,
        ArgsIssue.notObject => l.embassyArgsNotObject,
      };
    });
    if (_toolError != null || parsed.args == null) return;
    setState(() => _sending = true);
    final res = await widget.api.createJob(
      peer: link.peer,
      tool: tool,
      args: parsed.args!,
    );
    if (!mounted) return;
    if (res.ok) return Navigator.pop(context, true);
    setState(() {
      _sending = false;
      _error = res.error;
    });
  }

  List<Widget> _fields(BuildContext context, List<EmbassyLink> links) {
    final l = context.l10n;
    return [
      EmbassyDropdown<String>(
        label: l.embassyPeerLabel,
        value: _link!.peer,
        items: [for (final link in links) link.peer],
        itemLabel: (peer) =>
            peerLabel(links.firstWhere((x) => x.peer == peer).peerName, peer),
        onChanged: _sending
            ? null
            : (v) => setState(() {
                  _peer = v;
                  _tool = null;
                }),
      ),
      const Gap(AppSpacing.x16),
      if (_scoped.isNotEmpty)
        EmbassyDropdown<String>(
          label: l.embassyToolLabel,
          value: _chosenTool,
          items: _scoped,
          itemLabel: (t) => t,
          mono: true,
          onChanged: _sending ? null : (v) => setState(() => _tool = v),
        )
      else
        EmbassyField(
          controller: _manualTool,
          label: l.embassyToolLabel,
          errorText: _toolError,
          enabled: !_sending,
        ),
      const Gap(AppSpacing.x16),
      EmbassyField(
        controller: _args,
        label: l.embassyArgsLabel,
        errorText: _argsError,
        maxLines: 3,
        enabled: !_sending,
      ),
    ];
  }

  @override
  Widget build(BuildContext context) {
    final l = context.l10n;
    final links = _links;
    return AppDialog(
      title: l.embassySendJobTitle,
      maxWidth: 540,
      content: SizedBox(
        width: AppBreakpoints.dialogWidth(context, max: 540),
        child: Column(
          mainAxisSize: MainAxisSize.min,
          crossAxisAlignment: CrossAxisAlignment.stretch,
          children: [
            Text(l.embassySendJobHint, style: context.type.small),
            const Gap(AppSpacing.x16),
            if (_linksError case final e?)
              EmbassyErrorNote(e, onRetry: _load)
            else if (links == null)
              const Center(child: AppSpinner())
            else if (links.isEmpty)
              InlineNote(l.embassyNoSendablePeers, tone: NoteTone.info)
            else
              ..._fields(context, links),
            if (_error case final e?) ...[
              const Gap(AppSpacing.x12),
              EmbassyErrorNote(e),
            ],
          ],
        ),
      ),
      actions: [
        DialogAction(
          label: l.commonCancel,
          onPressed: _sending ? null : () => Navigator.pop(context, false),
        ),
        DialogAction(
          label: l.embassySendAction,
          isPrimary: true,
          isLoading: _sending,
          onPressed: _sending || _link == null ? null : _send,
        ),
      ],
    );
  }
}
