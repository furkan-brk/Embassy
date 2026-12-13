// Shared pieces of the Embassy node Settings screen (F-UI-17):
// LLM provider labels, Risk #6 double-confirmation Cloud LLM dialog,
// LLM probe banner, Officer role rows, and F-UI-20 Officer handoff view.
import 'package:agent_tale_core/agent_tale_core.dart';
import 'package:flutter/material.dart';
import 'package:go_router/go_router.dart';

import '../../../model/node/node_models.dart';
import '../../../model/node/node_settings_models.dart';
import '../../../service/node/node_api_settings.dart';
import 'embassy_error_note.dart';
import 'node_scope.dart';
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
  const NodeSettingsLlmTestBanner({
    super.key,
    this.result,
    this.error,
  });

  final NodeLlmTestResult? result;
  final NodeError? error;

  @override
  Widget build(BuildContext context) {
    if (error != null) return EmbassyErrorNote(error!);
    final r = result;
    if (r == null) return const SizedBox.shrink();
    final l = context.l10n;
    if (!r.ok) {
      final msg = r.code == 'AUTH_FAILED'
          ? l.embassySettingsLlmTestAuthFailed(r.httpStatus)
          : l.embassySettingsLlmTestFailed(r.status);
      return InlineNote(msg, tone: NoteTone.error);
    }
    if (r.model.isNotEmpty && r.models.isNotEmpty && !r.modelFound) {
      return InlineNote(
        l.embassySettingsLlmTestModelMissing(
          r.model,
          r.models.length,
          r.latencyMs,
        ),
        tone: NoteTone.warn,
      );
    }
    return InlineNote(
      l.embassySettingsLlmTestOk(r.latencyMs, r.models.length),
      tone: NoteTone.ok,
    );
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
      leading: LineIcon(
        LineIconGlyph.shield,
        size: 16,
        color: officer.active ? c.success : c.textM,
      ),
      trailing: StatusPill(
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
    return FormSection(
      label: l.embassySettingsSectionOfficers,
      description: l.embassySettingsOfficersDesc,
      child: Column(
        crossAxisAlignment: CrossAxisAlignment.stretch,
        children: [
          if (ownerAddr.isNotEmpty) ...[
            KeyValueList(
              rows: [
                (
                  l.embassySetupOwner,
                  SelectableText(ownerAddr, style: context.type.monoSmall),
                ),
              ],
            ),
            const Gap(AppSpacing.x12),
          ],
          _officersBody(context),
          const Gap(AppSpacing.x12),
          Align(
            alignment: Alignment.centerLeft,
            child: SecondaryButton(
              label: l.embassySettingsManageOfficers,
              icon: LineIconGlyph.arrowRight,
              size: AppButtonSize.compact,
              onPressed: onManageOfficers,
            ),
          ),
        ],
      ),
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
      );
    }
    return Column(
      crossAxisAlignment: CrossAxisAlignment.stretch,
      children: [
        for (final entry in list) NodeOfficerRow(officer: entry),
      ],
    );
  }
}

/// Target route for the Settings → F-UI-20 link (`/officers`). Surfaces the
/// finalized Owner/Officer projection cleanly until F-UI-20 mounts the full
/// Owner EIP-712 SetOfficer/FreezeNode workflow here.
class NodeOfficersHandoffScreen extends StatefulWidget {
  const NodeOfficersHandoffScreen({super.key});

  @override
  State<NodeOfficersHandoffScreen> createState() =>
      _NodeOfficersHandoffScreenState();
}

class _NodeOfficersHandoffScreenState extends State<NodeOfficersHandoffScreen> {
  NodeResult<List<NodeOfficerEntry>>? _officers;
  NodeResult<NodeIdentitySummary>? _identity;
  bool _loaded = false;

  @override
  void didChangeDependencies() {
    super.didChangeDependencies();
    if (_loaded) return;
    _loaded = true;
    _load();
  }

  Future<void> _load() async {
    final api = NodeScope.of(context).session.api;
    final results = await Future.wait([api.officers(), api.nodeIdentity()]);
    if (!mounted) return;
    setState(() {
      _officers = results[0] as NodeResult<List<NodeOfficerEntry>>;
      _identity = results[1] as NodeResult<NodeIdentitySummary>;
    });
  }

  @override
  Widget build(BuildContext context) {
    final l = context.l10n;
    final id = _identity?.data;
    final list = _officers?.data ?? const <NodeOfficerEntry>[];
    return ModulePage(
      child: Column(
        crossAxisAlignment: CrossAxisAlignment.start,
        children: [
          ModulePageHeader(
            eyebrow: l.embassyNodeNavSettings,
            title: l.embassySettingsOfficersPageTitle,
            subtitle: l.embassySettingsOfficersPageLede,
            actions: [
              SecondaryButton(
                label: l.embassySettingsBackToSettings,
                icon: LineIconGlyph.arrowL,
                size: AppButtonSize.compact,
                onPressed: () => context.go('/settings'),
              ),
            ],
          ),
          InlineNote(
            l.embassySettingsOfficersFui20Note,
            tone: NoteTone.info,
          ),
          if (id != null &&
              (id.ownerAddr.isNotEmpty || id.operatorAddr.isNotEmpty))
            ModuleSection(
              label: l.embassyDashIdentity,
              child: KeyValueList(
                rows: [
                  if (id.ownerAddr.isNotEmpty)
                    (
                      l.embassySetupOwner,
                      SelectableText(
                        id.ownerAddr,
                        style: context.type.monoSmall,
                      ),
                    ),
                  if (id.operatorAddr.isNotEmpty)
                    (
                      l.embassySetupOperator,
                      SelectableText(
                        id.operatorAddr,
                        style: context.type.monoSmall,
                      ),
                    ),
                ],
              ),
            ),
          ModuleSection(
            label: l.embassySettingsSectionOfficers,
            child: _officers == null
                ? const ModuleStateView(
                    kind: ModuleStateKind.loading,
                    eyebrow: '',
                    skeletonRows: 2,
                  )
                : !_officers!.ok
                    ? (_officers!.statusCode == 503
                        ? InlineNote(
                            l.embassySettingsOfficersUnavailable,
                            tone: NoteTone.info,
                          )
                        : EmbassyErrorNote(_officers!.error!))
                    : list.isEmpty
                        ? ModuleStateView(
                            kind: ModuleStateKind.empty,
                            eyebrow: l.embassySettingsSectionOfficers,
                            message: l.embassySettingsOfficersEmpty,
                          )
                        : Column(
                            crossAxisAlignment: CrossAxisAlignment.stretch,
                            children: [
                              for (final o in list) NodeOfficerRow(officer: o),
                            ],
                          ),
          ),
        ],
      ),
    );
  }
}
