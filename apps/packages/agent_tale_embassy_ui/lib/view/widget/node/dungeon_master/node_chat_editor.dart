// Form that completes an action before it is sent.
import 'dart:convert';

import 'package:agent_tale_core/agent_tale_core.dart';
import 'package:flutter/material.dart';

import '../common/node_design.dart';
import 'node_chat_actions.dart';

final _queries = <String, String Function(AppLocalizations)>{
  'health': (l) => l.embassyChatEditorHealth,
  'identity': (l) => l.embassyChatEditorIdentity,
  'overview': (l) => l.embassyChatEditorOverview,
  'settings': (l) => l.embassyNodeNavSettings,
  'officers': (l) => l.embassyChatEditorOfficers,
  'tools': (l) => l.embassyScopeLabel,
  'peers': (l) => l.embassyChatEditorPeers,
  'directory': (l) => l.embassyChatEditorDirectory,
  'links': (l) => l.embassyToolsLinks,
  'capabilities': (l) => l.embassyChatEditorCapabilities,
  'jobs': (l) => l.embassyNodeNavRuns,
  'pendingJobs': (l) => l.embassyChatEditorPendingJobs,
  'job': (l) => l.embassyChatEditorJob,
  'policies': (l) => l.embassyTabPolicies,
  'templates': (l) => l.embassyAgrTabTemplates,
  'versions': (l) => l.embassyChatEditorVersions,
  'workspace': (l) => l.embassyChatEditorWorkspace,
  'agreements': (l) => l.embassyNodeNavAgreements,
  'agreement': (l) => l.embassyChatEditorAgreement,
  'assignments': (l) => l.embassyChatEditorAssignments,
  'runs': (l) => l.embassyAgrRunsLabel,
  'run': (l) => l.embassyChatEditorRun,
  'approvals': (l) => l.embassyApprovalsApprovals,
  'approval': (l) => l.embassyChatEditorApproval,
  'outbox': (l) => l.embassyChatEditorOutbox,
  'inbound': (l) => l.embassyChatEditorInbound,
  'report': (l) => l.embassyChatEditorReport,
  'previewReport': (l) => l.embassyChatEditorReportPreview,
  'searchLore': (l) => l.embassyChatEditorSearchLore,
  'audit': (l) => l.embassyChatEditorAudit,
  'devices': (l) => l.embassyChatEditorDevices,
  'verifyAudit': (l) => l.embassyChatEditorVerifyAudit,
};

String chatLabel(BuildContext context, String name) {
  final labels = nodeActionLabels[name] ?? _queries[name];
  return labels == null ? name : labels(context.l10n);
}

// Both manual edits and model proposals return to the same gateway validator.
Future<NodeChatAction?> editChatStep(
  BuildContext context,
  Map<String, dynamic> catalog, {
  NodeChatAction? step,
  bool onlyChanges = false,
}) async {
  final name = step?.name ??
      await showNodeModalDialog<String>(
        context,
        title: context.l10n.embassyChatEditorChooseAnAction,
        builder: (inner) => Column(
          crossAxisAlignment: CrossAxisAlignment.stretch,
          children: [
            for (final changes in [false, true])
              if (changes || !onlyChanges) ...[
                if (changes && !onlyChanges) const Gap(AppSpacing.x16),
                Text(
                  changes
                      ? context.l10n.embassyChatEditorRequiresReview
                      : context.l10n.embassyChatEditorQueries,
                  style: inner.type.label,
                ),
                const Gap(AppSpacing.x8),
                for (final key in (catalog.keys.toList()..sort()))
                  if ((changes ? nodeActionLabels : _queries)
                          .containsKey(key) &&
                      catalog[key]['preview'] == changes)
                    Padding(
                      padding: const EdgeInsets.only(bottom: AppSpacing.x8),
                      child: Align(
                        alignment: Alignment.centerLeft,
                        child: TextLinkButton(
                          label: chatLabel(inner, key),
                          onPressed: () => Navigator.pop(inner, key),
                        ),
                      ),
                    ),
              ],
          ],
        ),
      );
  if (!context.mounted || name == null || !catalog.containsKey(name)) {
    return null;
  }
  final fields = (catalog[name]['fields'] as String)
      .split(' ')
      .where((e) => e.isNotEmpty)
      .toList();
  if (fields.isEmpty) return NodeChatAction(name, {});
  return showNodeModalDialog<NodeChatAction>(
    context,
    title: chatLabel(context, name),
    builder: (_) => _Fields(name, fields, step?.args ?? {}),
  );
}

class _Fields extends StatefulWidget {
  const _Fields(this.name, this.fields, this.args);
  final String name;
  final List<String> fields;
  final Map<String, dynamic> args;
  @override
  State<_Fields> createState() => _FieldsState();
}

class _FieldsState extends State<_Fields> {
  late final values = {
    for (final e in widget.args.entries)
      e.key: e.value is String ? e.value as String : jsonEncode(e.value),
  };
  String? invalid;

  String keyOf(String spec) => spec.split(':').first.replaceAll('?', '');
  String kindOf(String spec) =>
      spec.contains(':') ? spec.split(':').last.replaceAll('?', '') : '';
  String hint(String spec) => switch (kindOf(spec)) {
        'b' => context.l10n.embassyUiBooleanHint,
        'i' => keyOf(spec) == 'validUntil'
            ? context.l10n.embassyUiUnix
            : context.l10n.embassyChatEditorInteger,
        'l' => context.l10n.embassyChatEditorCommaSeparated,
        'm' => context.l10n.embassyUiJsonObject,
        'any' => context.l10n.embassyUiJson,
        final kind => kind.replaceAll(',', ' / '),
      };
  void submit() {
    final args = <String, dynamic>{};
    for (final spec in widget.fields) {
      final key = keyOf(spec);
      final raw = values[key]?.trim() ?? '';
      if (raw.isEmpty && spec.endsWith('?')) continue;
      try {
        final kind = kindOf(spec);
        if (raw.isEmpty) throw const FormatException();
        args[key] = switch (kind) {
          'b' => bool.parse(raw),
          'i' => int.parse(raw),
          'l' => raw.startsWith('[')
              ? jsonDecode(raw)
              : raw.split(',').map((s) => s.trim()).toList(),
          'm' || 'any' => jsonDecode(raw),
          '' => raw,
          _ =>
            kind.split(',').contains(raw) ? raw : throw const FormatException(),
        };
      } catch (_) {
        setState(() => invalid = key);
        return;
      }
    }
    Navigator.pop(context, NodeChatAction(widget.name, args));
  }

  @override
  Widget build(BuildContext context) => Column(
        crossAxisAlignment: CrossAxisAlignment.stretch,
        children: [
          Text(
            context.l10n.embassyChatEditorRequiredHint,
            style: context.type.small,
          ),
          for (final spec in widget.fields) ...[
            const Gap(AppSpacing.x12),
            AppTextField(
              label: '${keyOf(spec)}${spec.endsWith('?') ? '' : ' *'}',
              hint: hint(spec),
              initialValue: values[keyOf(spec)],
              onChanged: (v) => values[keyOf(spec)] = v,
              maxLines: kindOf(spec) == 'm' ? 4 : 1,
              errorText: invalid == keyOf(spec)
                  ? context.l10n.embassyChatEditorCheckThisValue
                  : null,
            ),
          ],
          const Gap(AppSpacing.x16),
          PrimaryButton(
            label: nodeActionLabels.containsKey(widget.name)
                ? context.l10n.embassyChatEditorReview
                : context.l10n.embassyChatEditorQuery,
            onPressed: submit,
          ),
        ],
      );
}
