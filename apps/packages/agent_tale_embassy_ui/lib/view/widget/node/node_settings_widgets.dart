// Shared pieces of the Embassy node Settings screen (F-UI-17):
// LLM provider labels, Risk #6 double-confirmation Cloud LLM dialog,
// LLM probe banner and Officer role preview.
import 'package:agent_tale_core/agent_tale_core.dart';
import 'package:flutter/material.dart';

import '../../../model/node/node_models.dart';
import '../../../model/node/node_settings_models.dart';
import 'embassy_error_note.dart';
import 'node_design.dart';
import 'node_settings_rows.dart';
import 'node_tool_widgets.dart';

/// Canonical route for F-UI-20 (Owner & Officer management).
const kNodeOfficersRoute = '/officers';

String nodeLlmProviderLabel(BuildContext context, String provider) {
  final l = context.l10n;
  return switch (provider) {
    'ollama' => l.embassySettingsProviderOllama,
    'foundry' || 'foundry-local' => l.embassySettingsProviderFoundry,
    'openai-compat' => l.embassySettingsProviderOpenAiCompat,
    'openai' => l.embassySettingsProviderOpenAi,
    'anthropic' => l.embassySettingsProviderAnthropic,
    'stub' => l.embassySettingsProviderStub,
    _ => provider,
  };
}

String nodeDefaultDataClassLabel(BuildContext context, String value) =>
    value == 'auto'
        ? context.l10n.embassySettingsDataClassAuto
        : nodeDataClassLabel(context, value);

/// Risk #6 double-confirmation dialog before enabling Cloud LLM (ADR-K09):
/// requires both an explicit privacy acknowledgement toggle AND typing
/// [kNodeCloudConfirmKeyword] (`CLOUD`).
Future<bool> showCloudLlmDoubleConfirmDialog(BuildContext context) async {
  final ok = await showAppDialog<bool>(
    context: context,
    builder: (_) => const NodeCloudLlmConfirmDialog(),
  );
  return ok == true;
}

class NodeCloudLlmConfirmDialog extends StatefulWidget {
  const NodeCloudLlmConfirmDialog({super.key});

  @override
  State<NodeCloudLlmConfirmDialog> createState() =>
      _NodeCloudLlmConfirmDialogState();
}

class _NodeCloudLlmConfirmDialogState extends State<NodeCloudLlmConfirmDialog> {
  final _phrase = TextEditingController();
  bool _acknowledged = false;

  bool get _canConfirm =>
      _acknowledged &&
      _phrase.text.trim().toUpperCase() == kNodeCloudConfirmKeyword;

  @override
  void dispose() {
    _phrase.dispose();
    super.dispose();
  }

  @override
  Widget build(BuildContext context) {
    final l = context.l10n;
    final c = context.colors;
    return AppDialog(
      title: l.embassySettingsCloudDialogTitle,
      icon: LineIconGlyph.shieldAlert,
      iconColor: c.warning,
      content: Column(
        mainAxisSize: MainAxisSize.min,
        crossAxisAlignment: CrossAxisAlignment.stretch,
        children: [
          InlineNote(l.embassySettingsCloudDialogWarning, tone: NoteTone.warn),
          const Gap(AppSpacing.x12),
          SettingsRow(
            icon: LineIcon(
              LineIconGlyph.shieldAlert,
              size: 16,
              color: _acknowledged ? c.warning : c.textM,
            ),
            label: l.embassySettingsCloudStep1Title,
            description: l.embassySettingsCloudStep1Desc,
            control: ToggleSwitch(
              value: _acknowledged,
              semanticLabel: l.embassySettingsCloudStep1Title,
              onChanged: (v) => setState(() => _acknowledged = v),
            ),
          ),
          const Gap(AppSpacing.x12),
          AppTextField(
            controller: _phrase,
            label: l.embassySettingsCloudStep2Label(kNodeCloudConfirmKeyword),
            hint: kNodeCloudConfirmKeyword,
            autocorrect: false,
            enableSuggestions: false,
            onChanged: (_) => setState(() {}),
          ),
        ],
      ),
      actions: [
        DialogAction(
          label: l.commonCancel,
          onPressed: () => Navigator.of(context).pop(false),
        ),
        DialogAction(
          label: l.embassySettingsCloudConfirmButton,
          isPrimary: true,
          isDestructive: true,
          onPressed: _canConfirm ? () => Navigator.of(context).pop(true) : null,
        ),
      ],
    );
  }
}

/// Inline status banner for the LLM connection test (`POST /settings/llm/test`).
class NodeSettingsLlmTestBanner extends StatelessWidget {
  const NodeSettingsLlmTestBanner({super.key, this.result, this.error});

  final NodeLlmTestResult? result;
  final NodeError? error;

  @override
  Widget build(BuildContext context) {
    if (error != null) return EmbassyErrorNote(error!);
    final r = result;
    if (r == null) return const SizedBox.shrink();
    final l = context.l10n;
    final c = context.colors;
    final (text, color) = switch (r) {
      _ when r.healthOnly => (l.embassySettingsHealthOnly, c.warning),
      _ when !r.ok && r.code == 'AUTH_FAILED' => (
          l.embassySettingsLlmTestAuthFailed(r.httpStatus),
          c.error,
        ),
      _ when !r.ok => (l.embassySettingsLlmTestFailed(r.status), c.error),
      _ when r.model.isNotEmpty && r.models.isNotEmpty && !r.modelFound => (
          l.embassySettingsLlmTestModelMissing(
            r.model,
            r.models.length,
            r.latencyMs,
          ),
          c.warning,
        ),
      _ => (
          l.embassySettingsLlmTestOk(r.latencyMs, r.models.length),
          c.success,
        ),
    };
    return NodeSettingNote(text, color: color);
  }
}

/// Single finalized Officer row displayed inside Settings and `/officers`.
class NodeOfficerRow extends StatelessWidget {
  const NodeOfficerRow({super.key, required this.officer});

  final NodeOfficerEntry officer;

  @override
  Widget build(BuildContext context) {
    final l = context.l10n;
    final c = context.colors;
    return ListRow(
      adaptiveTrailing: true,
      trailing: NodeStatusLabel(
        label: officer.active
            ? l.embassySettingsOfficerActive
            : l.embassySettingsOfficerRevoked,
        color: officer.active ? c.success : c.textM,
      ),
      child: Column(
        crossAxisAlignment: CrossAxisAlignment.start,
        mainAxisSize: MainAxisSize.min,
        children: [
          SelectableText(
            officer.wallet,
            style: context.type.monoSmall.copyWith(color: c.textH),
          ),
          if (officer.blockNumber > 0) ...[
            const Gap(AppSpacing.x2),
            Text(
              l.embassySettingsOfficerBlock(officer.blockNumber),
              style: context.type.small,
            ),
          ],
        ],
      ),
    );
  }
}

/// Officer roles section in Settings with a direct link to F-UI-20 (`/officers`).
class NodeOfficersPreviewSection extends StatelessWidget {
  const NodeOfficersPreviewSection({
    super.key,
    required this.officers,
    required this.identity,
    required this.onManageOfficers,
  });

  final NodeResult<List<NodeOfficerEntry>>? officers;
  final NodeResult<NodeIdentitySummary>? identity;
  final VoidCallback onManageOfficers;

  @override
  Widget build(BuildContext context) {
    final l = context.l10n;
    final ownerAddr = identity?.data?.ownerAddr ?? '';
    return Column(
      crossAxisAlignment: CrossAxisAlignment.stretch,
      children: [
        Text(l.embassySettingsOfficersDesc, style: context.type.body),
        const Gap(AppSpacing.x16),
        NodeSettingGroup(
          children: [
            if (ownerAddr.isNotEmpty)
              NodeSettingRow(
                label: l.embassySetupOwner,
                control: SelectableText(
                  ownerAddr,
                  style: context.type.monoSmall.copyWith(
                    color: context.colors.textH,
                  ),
                ),
              ),
            _officersBody(context),
          ],
        ),
        const Gap(AppSpacing.x8),
        Align(
          alignment: Alignment.centerLeft,
          child: NodeSettingAction(
            label: l.embassySettingsManageOfficers,
            onPressed: onManageOfficers,
          ),
        ),
      ],
    );
  }

  Widget _officersBody(BuildContext context) {
    final l = context.l10n;
    final res = officers;
    if (res == null) {
      return const ModuleStateView(
        kind: ModuleStateKind.loading,
        eyebrow: '',
        skeletonRows: 2,
      );
    }
    if (!res.ok) {
      if (res.statusCode == 503 || res.error?.code == 'SERVICE_UNAVAILABLE') {
        return InlineNote(
          l.embassySettingsOfficersUnavailable,
          tone: NoteTone.info,
        );
      }
      return EmbassyErrorNote(res.error!);
    }
    final list = res.data ?? const <NodeOfficerEntry>[];
    if (list.isEmpty) {
      return ModuleStateView(
        kind: ModuleStateKind.empty,
        eyebrow: l.embassySettingsSectionOfficers,
        message: l.embassySettingsOfficersEmpty,
        showMark: false,
      );
    }
    return Column(
      crossAxisAlignment: CrossAxisAlignment.stretch,
      children: [for (final entry in list) NodeOfficerRow(officer: entry)],
    );
  }
}
