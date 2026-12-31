// Pieces of the node tools page (F-UI-06): a catalogue row, the import
// preview with per-operation choice and data class, and the test-call sheet.
import 'package:agent_tale_core/agent_tale_core.dart';
import 'package:flutter/material.dart';

import '../../../../model/node/node_ops_models.dart';
import '../../../../service/node/node_api_ops.dart';
import '../common/node_feedback.dart';
import '../common/node_table.dart';
import '../shell/node_scope.dart';

String nodeDataClassLabel(BuildContext context, String c) => switch (c) {
      'public' => context.l10n.embassyToolClassPublic,
      'confidential' => context.l10n.embassyToolClassConfidential,
      _ => context.l10n.embassyToolClassInternal,
    };

class NodeDataClassDropdown extends StatelessWidget {
  const NodeDataClassDropdown({
    super.key,
    required this.value,
    required this.onChanged,
  });
  final String value;
  final ValueChanged<String>? onChanged;

  @override
  Widget build(BuildContext context) => SizedBox(
        width: 170,
        child: NodeSelect(
          compact: true,
          value: value,
          items: [
            for (final c in kNodeDataClasses)
              AppDropdownItem(c, nodeDataClassLabel(context, c)),
          ],
          onChanged: onChanged == null
              ? null
              : (v) {
                  if (v.isNotEmpty) onChanged!(v);
                },
        ),
      );
}

/// One catalogue tool: method/path, class, agent access, test.
class NodeToolRow extends StatelessWidget {
  const NodeToolRow({
    super.key,
    required this.tool,
    required this.onClass,
    required this.onAgent,
    required this.onTest,
  });
  final NodeTool tool;
  final ValueChanged<String> onClass;
  final ValueChanged<bool> onAgent;
  final VoidCallback onTest;

  @override
  Widget build(BuildContext context) {
    final l = context.l10n;
    final sub = [
      if (tool.method.isNotEmpty) '${tool.method} ${tool.path}',
      if (tool.service.isNotEmpty) tool.service,
      if (tool.description.isNotEmpty) tool.description,
    ].join(' · ');
    return ListRow(
      adaptiveTrailing: true,
      title: tool.name,
      subtitle: sub,
      trailing: Wrap(
        spacing: AppSpacing.x12,
        runSpacing: AppSpacing.x8,
        crossAxisAlignment: WrapCrossAlignment.center,
        children: [
          NodeDataClassDropdown(value: tool.dataClass, onChanged: onClass),
          Semantics(
            label: l.embassyToolAgentAccess,
            child: ToggleSwitch(
              value: tool.agentEnabled,
              // Confidential tools are never offered to agents.
              onChanged: tool.confidential ? null : onAgent,
              semanticLabel: l.embassyToolAgentAccess,
            ),
          ),
          TextLinkButton(label: l.embassyToolTest, onPressed: onTest),
        ],
      ),
    );
  }
}

/// New-service import preview: pick operations, set their class, confirm.
class NodeImportPreview extends StatefulWidget {
  const NodeImportPreview({
    super.key,
    required this.result,
    required this.onDone,
  });
  final NodeImportResult result;

  /// Called with the confirm answer's applied count after success.
  final ValueChanged<int> onDone;

  @override
  State<NodeImportPreview> createState() => _NodeImportPreviewState();
}

class _NodeImportPreviewState extends State<NodeImportPreview> {
  late final Map<String, bool> _pick = {
    for (final o in widget.result.operations) o.name: true,
  };
  late final Map<String, String> _class = {
    for (final o in widget.result.operations) o.name: o.suggestedClass,
  };
  bool _busy = false;

  Future<void> _confirm() async {
    setState(() => _busy = true);
    final ops = [
      for (final e in _pick.entries)
        if (e.value) e.key,
    ];
    final r = await NodeScope.of(context).session.api.confirmImport(
      previewId: widget.result.previewId,
      operations: ops,
      classes: {for (final o in ops) o: _class[o]!},
    );
    if (!mounted) return;
    if (!r.ok) {
      setState(() => _busy = false);
      showEmbassyError(context, r.error!);
      return;
    }
    final applied = r.data!['applied'];
    widget.onDone(applied is List ? applied.length : ops.length);
  }

  @override
  Widget build(BuildContext context) {
    final l = context.l10n;
    final res = widget.result;
    final picked = _pick.values.where((v) => v).length;
    return Column(
      crossAxisAlignment: CrossAxisAlignment.start,
      children: [
        KeyValueList(
          adaptive: true,
          rows: [
            (l.embassyToolService, SelectableText(res.serviceId)),
            (l.embassyToolBaseUri, SelectableText(res.baseUri)),
          ],
        ),
        for (final w in res.warnings) InlineNote(w, tone: NoteTone.warn),
        if (res.skipped.isNotEmpty)
          InlineNote(
            l.embassyToolSkipped(res.skipped.length, res.skipped.join('\n')),
          ),
        for (final o in res.operations)
          ListRow(
            adaptiveTrailing: true,
            title: o.name,
            subtitle: '${o.method} ${o.path}'
                '${o.description.isEmpty ? '' : ' · ${o.description}'}',
            leading: ToggleSwitch(
              value: _pick[o.name]!,
              onChanged: (v) => setState(() => _pick[o.name] = v),
              semanticLabel: o.name,
            ),
            trailing: NodeDataClassDropdown(
              value: _class[o.name]!,
              onChanged: (v) => setState(() => _class[o.name] = v),
            ),
          ),
        InlineNote(l.embassyToolConfidentialNote),
        const Gap(AppSpacing.x12),
        PrimaryButton(
          label: l.embassyToolConfirm(picked),
          isLoading: _busy,
          onPressed: picked == 0 || _busy ? null : _confirm,
        ),
      ],
    );
  }
}

/// Columns of the design's tool catalogue table.
List<NodeColumn> nodeToolColumns(BuildContext context) => [
      NodeColumn(context.l10n.embassyToolLabel, flex: 4),
      NodeColumn(
        context.l10n.embassyToolEndpoint,
        flex: 3,
      ),
      NodeColumn(context.l10n.embassyToolClass),
      NodeColumn(context.l10n.embassyToolAgentAccess),
    ];

/// One catalogue tool as a table row: name and description, upstream,
/// editable data class, agent access switch and Test.
NodeTableRow nodeToolTableRow(
  BuildContext context, {
  required NodeTool tool,
  required ValueChanged<String>? onClass,
  required ValueChanged<bool>? onAgent,
  required VoidCallback? onTest,
  bool selected = false,
}) {
  final l = context.l10n;
  final c = context.colors;
  final allowed = tool.agentEnabled && !tool.confidential;
  return NodeTableRow(
    key: ValueKey(tool.id),
    selected: selected,
    cells: [
      NodeCellText(tool.name, sub: tool.description),
      Column(
        crossAxisAlignment: CrossAxisAlignment.start,
        mainAxisSize: MainAxisSize.min,
        children: [
          Text(
            [
              if (tool.method.isNotEmpty) tool.method,
              tool.path,
            ].join(' '),
            style: context.type.monoSmall,
          ),
          if (tool.service.isNotEmpty) ...[
            const Gap(AppSpacing.x2),
            Text(tool.service, style: context.type.small),
          ],
        ],
      ),
      Align(
        alignment: Alignment.centerLeft,
        child: NodeDataClassDropdown(value: tool.dataClass, onChanged: onClass),
      ),
      Row(
        mainAxisSize: MainAxisSize.min,
        children: [
          ToggleSwitch(
            value: tool.agentEnabled,
            // Confidential tools are never offered to agents.
            onChanged: tool.confidential ? null : onAgent,
            semanticLabel: '${l.embassyToolAgentAccess} · ${tool.name}',
          ),
          const Gap(AppSpacing.x8),
          Flexible(
            child: Text(
              allowed
                  ? context.l10n.embassyToolAllowed
                  : context.l10n.embassyToolBlocked,
              style: context.type.small
                  .copyWith(color: allowed ? c.success : c.textM),
            ),
          ),
        ],
      ),
    ],
    trailing: onTest == null
        ? null
        : TextLinkButton(label: l.embassyToolTest, onPressed: onTest),
  );
}
