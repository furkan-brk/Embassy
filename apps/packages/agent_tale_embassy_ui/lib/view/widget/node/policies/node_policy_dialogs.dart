// Dialog of the Policies page: adds a rule or changes the action of one.
import 'package:agent_tale_core/agent_tale_core.dart';
import 'package:flutter/material.dart';

import '../../../../model/embassy_logic.dart';
import '../../../../model/embassy_models.dart';
import '../../../../model/node/node_fed_models.dart';
import '../../../../model/node/node_models.dart';
import '../common/embassy_error_note.dart';
import 'node_policy_widgets.dart';

/// Writes the rule; returns the node's error, or null once it is stored.
typedef NodePolicySave = Future<NodeError?> Function(
  String peer,
  String tool,
  String mode,
);

class NodePolicyDialog extends StatefulWidget {
  const NodePolicyDialog({
    super.key,
    required this.onSave,
    required this.peers,
    required this.tools,
    this.rule,
    this.existing = const [],
    this.directoryByWallet = const {},
  });

  final NodePolicySave onSave;

  /// Paired partners; null when they could not be read.
  final List<NodePeer>? peers;

  /// `<service>/<tool>` names; null when they could not be read.
  final List<String>? tools;

  /// The rule being edited. Its node and tool stay fixed: the node keys rules
  /// by that pair, so changing one would store a second rule.
  final EmbassyPolicy? rule;
  final List<EmbassyPolicy> existing;
  final Map<String, NodeDirectoryEntry> directoryByWallet;

  @override
  State<NodePolicyDialog> createState() => _NodePolicyDialogState();
}

class _NodePolicyDialogState extends State<NodePolicyDialog> {
  /// Dropdown value that opens the text field.
  static const _other = '';

  final _peerCtrl = TextEditingController();
  final _toolCtrl = TextEditingController();
  // Null until something is chosen.
  late String? _peerChoice = widget.peers == null ? _other : null;
  late String? _toolChoice = widget.tools == null ? _other : null;
  late String _mode = widget.rule?.mode ?? 'approve';
  bool _saving = false;
  NodeError? _error;

  String get _peer =>
      widget.rule?.peer ??
      (_peerChoice == _other ? _peerCtrl.text.trim() : _peerChoice ?? '');
  String get _tool =>
      widget.rule?.tool ??
      (_toolChoice == _other ? _toolCtrl.text.trim() : _toolChoice ?? '');

  @override
  void dispose() {
    _peerCtrl.dispose();
    _toolCtrl.dispose();
    super.dispose();
  }

  Future<void> _save() async {
    setState(() {
      _saving = true;
      _error = null;
    });
    final error = await widget.onSave(_peer, _tool, _mode);
    if (!mounted) return;
    if (error == null) return Navigator.pop(context);
    setState(() {
      _saving = false;
      _error = error;
    });
  }

  Map<String, NodePeer> get _peersByWallet => {
        for (final p in widget.peers ?? const <NodePeer>[])
          p.wallet.toLowerCase(): p,
      };

  List<Widget> _fixed(BuildContext context, EmbassyPolicy rule) => [
        Text(
          nodePolicyPeerLabel(
            context,
            rule.peer,
            peers: _peersByWallet,
            directory: widget.directoryByWallet,
          ),
          style: context.type.h3,
        ),
        if (rule.peer != '*')
          SelectableText(rule.peer, style: context.type.monoSmall),
        const Gap(AppSpacing.x8),
        Text(
          nodePolicyToolLabel(context, rule.tool),
          style: context.type.body,
        ),
      ];

  List<Widget> _choices(BuildContext context) {
    final l = context.l10n;
    final peers = widget.peers;
    final tools = widget.tools;
    final peerText = _peerCtrl.text.trim();
    final toolText = _toolCtrl.text.trim();
    return [
      if (peers != null)
        AppDropdown<String>(
          label: l.embassyPolicyPeerLabel,
          hint: l.embassyPolicyChoose,
          value: _peerChoice,
          items: [
            AppDropdownItem('*', l.embassyPolicyAnyNode),
            for (final p in peers)
              AppDropdownItem(
                p.wallet,
                p.displayName.isEmpty
                    ? shortAddress(p.wallet)
                    : '${p.displayName} · ${shortAddress(p.wallet)}',
              ),
            AppDropdownItem(_other, l.embassyPolicyOtherNode),
          ],
          onChanged: _saving ? null : (v) => setState(() => _peerChoice = v),
        ),
      if (_peerChoice == _other) ...[
        if (peers != null) const Gap(AppSpacing.x12),
        AppTextField(
          controller: _peerCtrl,
          label: l.embassyPolicyNodeAddress,
          hint: l.embassyPolicyPeerHint,
          helper: peers == null ? l.embassyPolicyNodesUnavailable : null,
          errorText: peerText.isEmpty || isPolicyPeer(peerText)
              ? null
              : l.embassyPolicyPeerInvalid,
          enabled: !_saving,
          dense: true,
          autocorrect: false,
          onChanged: (_) => setState(() {}),
        ),
      ],
      const Gap(AppSpacing.x16),
      if (tools != null)
        AppDropdown<String>(
          label: l.embassyPolicyToolLabel,
          hint: l.embassyPolicyChoose,
          value: _toolChoice,
          items: [
            AppDropdownItem('*', l.embassyPolicyAnyTool),
            for (final t in tools) AppDropdownItem(t, t),
            AppDropdownItem(_other, l.embassyPolicyOtherTool),
          ],
          onChanged: _saving ? null : (v) => setState(() => _toolChoice = v),
        ),
      if (_toolChoice == _other) ...[
        if (tools != null) const Gap(AppSpacing.x12),
        AppTextField(
          controller: _toolCtrl,
          label: l.embassyPolicyToolName,
          hint: l.embassyPolicyToolHint,
          helper: tools == null ? l.embassyPolicyToolsUnavailable : null,
          errorText: toolText.isEmpty || isPolicyTool(toolText)
              ? null
              : l.embassyPolicyToolInvalid,
          enabled: !_saving,
          dense: true,
          autocorrect: false,
          onChanged: (_) => setState(() {}),
        ),
      ],
    ];
  }

  @override
  Widget build(BuildContext context) {
    final l = context.l10n;
    final rule = widget.rule;
    final ready = isPolicyPeer(_peer) && isPolicyTool(_tool);
    final replaces = rule == null &&
        ready &&
        widget.existing.any(
          (r) => r.tool == _tool && r.peer.toLowerCase() == _peer.toLowerCase(),
        );
    return AppDialog(
      title: rule == null ? l.embassyPolicyNew : l.embassyPolicyEditTitle,
      maxWidth: 540,
      content: SizedBox(
        width: AppBreakpoints.dialogWidth(context, max: 540),
        child: Column(
          mainAxisSize: MainAxisSize.min,
          crossAxisAlignment: CrossAxisAlignment.stretch,
          children: [
            // Room for the floating label of the first field.
            const Gap(AppSpacing.x8),
            ...rule == null ? _choices(context) : _fixed(context, rule),
            const Gap(AppSpacing.x16),
            AppDropdown<String>(
              label: l.embassyPolicyModeLabel,
              value: _mode,
              items: [
                for (final mode in const ['deny', 'approve'])
                  AppDropdownItem(mode, nodePolicyModeLabel(context, mode)),
              ],
              onChanged:
                  _saving ? null : (v) => setState(() => _mode = v ?? _mode),
            ),
            if (replaces) ...[
              const Gap(AppSpacing.x12),
              InlineNote(l.embassyPolicyReplaces, tone: NoteTone.warn),
            ],
            if (_error != null) ...[
              const Gap(AppSpacing.x12),
              EmbassyErrorNote(_error!),
            ],
          ],
        ),
      ),
      actions: [
        DialogAction(
          label: l.commonCancel,
          onPressed: _saving ? null : () => Navigator.pop(context),
        ),
        DialogAction(
          label: l.embassyPolicySave,
          isPrimary: true,
          isLoading: _saving,
          onPressed: ready && !_saving ? _save : null,
        ),
      ],
    );
  }
}
