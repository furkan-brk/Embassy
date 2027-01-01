// Forms of the model and network settings.
import 'package:agent_tale_core/agent_tale_core.dart';
import 'package:flutter/material.dart';

import '../../../../controller/node_settings_draft.dart';
import '../../../../model/node/node_models.dart';
import '../../../../model/node/node_settings_models.dart';
import '../shell/node_scope.dart';
import 'node_health_list.dart';
import 'node_settings_rows.dart';
import 'node_settings_widgets.dart';

class ModelSettingsForm extends StatelessWidget {
  const ModelSettingsForm({
    super.key,
    required this.draft,
    required this.enabled,
    required this.onTest,
    this.health,
  });
  final NodeSettingsDraft draft;
  final bool enabled;
  final VoidCallback onTest;

  /// Health of the model that is running now, not of the draft.
  final NodeHealthState? health;

  Future<void> _toggle(BuildContext context, bool value) async {
    if (value && !await showCloudLlmDoubleConfirmDialog(context)) return;
    if (!context.mounted) return;
    draft.cloud = value;
    draft.changed();
  }

  @override
  Widget build(BuildContext context) {
    final l = context.l10n;
    final c = context.colors;
    final d = draft;
    final editable = enabled && !d.busy;
    final live = d.snapshot.llm, saved = d.snapshot.effectiveLlm;
    final hasUrl = d.provider != 'stub';
    final probe = [
      if (d.probe case final result?) ...[
        const Gap(AppSpacing.x8),
        NodeSettingsLlmTestBanner(result: result.data, error: result.error),
      ],
      if (enabled) ...[
        const Gap(AppSpacing.x8),
        NodeSettingAction(
          label: l.embassySettingsTestLlm,
          busy: d.testing,
          onPressed: editable && !d.blocked ? onTest : null,
        ),
      ],
    ];
    return Column(
      crossAxisAlignment: CrossAxisAlignment.stretch,
      children: [
        if (d.locked) ...[
          NodeSettingNote(l.embassySettingsCredentialLockedNote),
          const Gap(AppSpacing.x16),
        ],
        // With a restart pending each changed row names its live value.
        if (!d.snapshot.pending(SettingsSection.model) && live.model.isNotEmpty)
          NodeSettingLead(
            label: l.embassySettingsCurrent,
            value: live.model,
            detail: nodeLlmProviderLabel(
              context,
              live.provider.isEmpty ? 'ollama' : live.provider,
            ),
            status: health == null || health == NodeHealthState.unknown
                ? null
                : nodeHealthLabel(l, health),
            statusColor: switch (health) {
              NodeHealthState.ok => c.success,
              NodeHealthState.degraded => c.warning,
              NodeHealthState.down => c.error,
              _ => c.textM,
            },
          ),
        NodeSettingGroup(
          children: [
            NodeSettingRow(
              label: l.embassySettingsProviderLabel,
              alignTop: true,
              control: Column(
                crossAxisAlignment: CrossAxisAlignment.stretch,
                children: [
                  Semantics(
                    label: l.embassySettingsProviderLabel,
                    child: AppDropdown<String>(
                      dense: false,
                      value: d.provider,
                      items: [
                        for (final p in {...kNodeLlmProviders, d.provider})
                          AppDropdownItem(p, nodeLlmProviderLabel(context, p)),
                      ],
                      onChanged:
                          editable && !d.locked ? d.selectProvider : null,
                    ),
                  ),
                  NodeSettingLive(
                    nodeLlmProviderLabel(
                      context,
                      live.provider.isEmpty ? 'ollama' : live.provider,
                    ),
                    saved: nodeLlmProviderLabel(context, saved.provider),
                  ),
                ],
              ),
            ),
            NodeSettingRow(
              label: l.embassySettingsModelLabel,
              alignTop: true,
              control: Column(
                crossAxisAlignment: CrossAxisAlignment.start,
                children: [
                  AppTextField(
                    key: const ValueKey('settings-field-model'),
                    controller: d.model,
                    semanticLabel: l.embassySettingsModelLabel,
                    hint: nodeLlmDefaultModel(d.provider),
                    errorText: d.modelError,
                    enabled: editable,
                    autocorrect: false,
                    enableSuggestions: false,
                    style: context.type.mono.copyWith(color: c.textH),
                    onChanged: (_) => d.changed(),
                  ),
                  NodeSettingLive(live.model, saved: saved.model),
                  if (!hasUrl) ...probe,
                ],
              ),
            ),
            if (hasUrl)
              NodeSettingRow(
                label: l.embassySettingsBaseUrlLabel,
                alignTop: true,
                control: Column(
                  crossAxisAlignment: CrossAxisAlignment.start,
                  children: [
                    AppTextField(
                      key: const ValueKey('settings-field-url'),
                      controller: d.url,
                      semanticLabel: l.embassySettingsBaseUrlLabel,
                      hint: nodeLlmDefaultBaseUrl(d.provider),
                      errorText: d.urlError,
                      enabled: editable && !d.locked,
                      keyboardType: TextInputType.url,
                      autocorrect: false,
                      enableSuggestions: false,
                      style: context.type.mono.copyWith(color: c.textH),
                      onChanged: (_) => d.changed(),
                    ),
                    NodeSettingLive(live.baseUrl, saved: saved.baseUrl),
                    ...probe,
                  ],
                ),
              ),
            NodeSettingRow(
              label: l.embassySettingsCloudFlagLabel,
              description: [
                l.embassySettingsCloudFlagDesc,
                if (live.cloudEnabled != saved.cloudEnabled)
                  nodeInUse(context, nodeOnOff(context, live.cloudEnabled)),
              ].join('\n'),
              inline: true,
              control: ToggleSwitch(
                value: d.cloud,
                semanticLabel: l.embassySettingsCloudFlagLabel,
                onChanged: editable ? (v) => _toggle(context, v) : null,
              ),
            ),
          ],
        ),
        if (d.cloud || d.blocked) ...[
          const Gap(AppSpacing.x16),
          NodeSettingNote(
            d.blocked
                ? l.embassySettingsCloudRequiredWarning
                : l.embassySettingsCloudActiveWarning,
            color: d.blocked ? c.error : c.warning,
          ),
        ],
      ],
    );
  }
}

class NetworkSettingsForm extends StatelessWidget {
  const NetworkSettingsForm({
    super.key,
    required this.draft,
    required this.enabled,
  });
  final NodeSettingsDraft draft;
  final bool enabled;
  @override
  Widget build(BuildContext context) {
    final l = context.l10n;
    final d = draft;
    final s = d.snapshot;
    final editable = enabled && !d.busy;
    return NodeSettingGroup(
      children: [
        NodeSettingRow(
          label: l.embassySettingsDefaultClassLabel,
          description: '${l.embassySettingsDataClassDesc} '
              '${l.embassySettingsDefaultClassHint}',
          alignTop: true,
          control: Column(
            crossAxisAlignment: CrossAxisAlignment.stretch,
            children: [
              Semantics(
                label: l.embassySettingsDefaultClassLabel,
                child: AppDropdown<String>(
                  dense: false,
                  value: d.classification,
                  items: [
                    for (final value in kNodeDefaultDataClasses)
                      AppDropdownItem(
                        value,
                        nodeDefaultDataClassLabel(context, value),
                      ),
                  ],
                  onChanged: editable
                      ? (v) {
                          if (v != null) {
                            d.classification = v;
                            d.changed();
                          }
                        }
                      : null,
                ),
              ),
              NodeSettingLive(
                nodeDefaultDataClassLabel(context, s.defaultDataClass),
                saved: nodeDefaultDataClassLabel(
                  context,
                  s.effectiveDefaultDataClass,
                ),
              ),
            ],
          ),
        ),
        NodeSettingRow(
          label: l.embassySettingsCidrsLabel,
          description: l.embassySettingsCidrsHelper,
          alignTop: true,
          control: Column(
            crossAxisAlignment: CrossAxisAlignment.start,
            children: [
              for (final (index, c) in d.ranges.indexed)
                Padding(
                  key: ObjectKey(c),
                  padding: const EdgeInsets.only(bottom: AppSpacing.x8),
                  child: AppTextField(
                    key: ValueKey('settings-field-cidr-${index + 1}'),
                    controller: c,
                    enabled: editable,
                    semanticLabel: context.l10n.embassyUiCidrIndex(index + 1),
                    hint: context.l10n.embassyUiNetworkExample,
                    autocorrect: false,
                    enableSuggestions: false,
                    style: context.type.mono.copyWith(
                      color: context.colors.textH,
                    ),
                    onChanged: (_) => d.changed(),
                    errorText: d.validateNetworks &&
                            c.text.trim().isNotEmpty &&
                            !isValidCidrPrefix(c.text.trim())
                        ? l.embassySettingsCidrsInvalid(c.text.trim())
                        : null,
                    suffixIcon: enabled
                        ? AppIconButton(
                            tooltip:
                                '${l.embassySettingsRemoveRange} ${index + 1}',
                            onPressed: editable ? () => d.removeRange(c) : null,
                            icon: LineIconGlyph.trash,
                            size: AppIconButtonSize.lg,
                          )
                        : null,
                  ),
                ),
              if (!sameNetworks(s.cidrs, s.effectiveCidrs)) ...[
                NodeSettingLive(
                  s.cidrs.join(', '),
                  saved: s.effectiveCidrs.join(', '),
                ),
                const Gap(AppSpacing.x8),
              ],
              if (enabled)
                NodeSettingAction(
                  label: l.embassySettingsAddRange,
                  onPressed: editable ? d.addRange : null,
                ),
            ],
          ),
        ),
      ],
    );
  }
}

class NotificationSettingsForm extends StatelessWidget {
  const NotificationSettingsForm({
    super.key,
    required this.draft,
    required this.enabled,
  });
  final NodeSettingsDraft draft;
  final bool enabled;

  @override
  Widget build(BuildContext context) {
    final l = context.l10n;
    final d = draft;
    final editable = enabled && !d.busy;
    final n = d.notifications;
    void set(NodeNotificationSettings next) {
      d.notifications = next;
      d.changed();
    }

    return Column(
      crossAxisAlignment: CrossAxisAlignment.stretch,
      children: [
        NodeSettingGroup(
          children: [
            NodeSettingRow(
              label: l.embassySettingsNotifPanelLabel,
              description: l.embassySettingsNotifPanelDesc,
              inline: true,
              control: ToggleSwitch(
                key: const ValueKey('settings-notif-panel'),
                value: n.panelEnabled,
                semanticLabel: l.embassySettingsNotifPanelLabel,
                onChanged:
                    editable ? (v) => set(n.copyWith(panelEnabled: v)) : null,
              ),
            ),
            NodeSettingRow(
              label: l.embassySettingsNotifApprovalsLabel,
              description: l.embassySettingsNotifApprovalsDesc,
              inline: true,
              control: ToggleSwitch(
                key: const ValueKey('settings-notif-approvals'),
                value: n.approvals,
                semanticLabel: l.embassySettingsNotifApprovalsLabel,
                onChanged: editable && n.panelEnabled
                    ? (v) => set(n.copyWith(approvals: v))
                    : null,
              ),
            ),
            NodeSettingRow(
              label: l.embassySettingsNotifRemindersLabel,
              description: l.embassySettingsNotifRemindersDesc,
              inline: true,
              control: ToggleSwitch(
                key: const ValueKey('settings-notif-reminders'),
                value: n.approvalReminders,
                semanticLabel: l.embassySettingsNotifRemindersLabel,
                onChanged: editable && n.panelEnabled && n.approvals
                    ? (v) => set(n.copyWith(approvalReminders: v))
                    : null,
              ),
            ),
            NodeSettingRow(
              label: l.embassySettingsNotifDeliveriesLabel,
              description: l.embassySettingsNotifDeliveriesDesc,
              inline: true,
              control: ToggleSwitch(
                key: const ValueKey('settings-notif-deliveries'),
                value: n.deliveries,
                semanticLabel: l.embassySettingsNotifDeliveriesLabel,
                onChanged: editable && n.panelEnabled
                    ? (v) => set(n.copyWith(deliveries: v))
                    : null,
              ),
            ),
            NodeSettingRow(
              label: l.embassySettingsNotifAgreementsLabel,
              description: l.embassySettingsNotifAgreementsDesc,
              inline: true,
              control: ToggleSwitch(
                key: const ValueKey('settings-notif-agreements'),
                value: n.agreements,
                semanticLabel: l.embassySettingsNotifAgreementsLabel,
                onChanged: editable && n.panelEnabled
                    ? (v) => set(n.copyWith(agreements: v))
                    : null,
              ),
            ),
            NodeSettingRow(
              label: l.embassySettingsNotifHealthLabel,
              description: l.embassySettingsNotifHealthDesc,
              inline: true,
              control: ToggleSwitch(
                key: const ValueKey('settings-notif-health'),
                value: n.health,
                semanticLabel: l.embassySettingsNotifHealthLabel,
                onChanged: editable && n.panelEnabled
                    ? (v) => set(n.copyWith(health: v))
                    : null,
              ),
            ),
          ],
        ),
        const NodePushSetting(),
        const Gap(AppSpacing.x16),
        NodeSettingNote(l.embassySettingsNotifScopeNote),
      ],
    );
  }
}

/// System notifications on this browser. Everyone decides this for their own
/// device, so it is not part of the owner's draft.
class NodePushSetting extends StatefulWidget {
  const NodePushSetting({super.key});

  @override
  State<NodePushSetting> createState() => _NodePushSettingState();
}

class _NodePushSettingState extends State<NodePushSetting> {
  PushDevice? _device;

  @override
  void didChangeDependencies() {
    super.didChangeDependencies();
    final device = NodeScope.of(context).session.push;
    if (identical(device, _device)) return;
    _device = device..load();
  }

  @override
  Widget build(BuildContext context) {
    final l = context.l10n;
    final device = _device!;
    return ListenableBuilder(
      listenable: device,
      builder: (context, _) {
        final state = device.state;
        if (state == PushDeviceState.serverOff) return const SizedBox.shrink();
        final on = state == PushDeviceState.on;
        final can = (on || state == PushDeviceState.off) && !device.busy;
        return Padding(
          padding: const EdgeInsets.only(top: AppSpacing.x24),
          child: NodeSettingGroup(
            children: [
              NodeSettingRow(
                label: l.settingsPushTitle,
                description: device.failed
                    ? l.settingsPushFailed
                    : switch (state) {
                        PushDeviceState.loading => l.settingsPushDescLoading,
                        PushDeviceState.unsupported =>
                          l.settingsPushDescUnsupported,
                        PushDeviceState.blocked => l.settingsPushDescBlocked,
                        PushDeviceState.on => l.settingsPushDescOn,
                        _ => l.settingsPushDescOff,
                      },
                inline: true,
                control: ToggleSwitch(
                  key: const ValueKey('settings-notif-push'),
                  value: on,
                  semanticLabel: l.settingsPushTitle,
                  onChanged: can
                      ? (v) =>
                          v ? device.enable(l.localeName) : device.disable()
                      : null,
                ),
              ),
            ],
          ),
        );
      },
    );
  }
}

String nodeOnOff(BuildContext context, bool on) => on
    ? context.l10n.embassySettingsEmailEnabled
    : context.l10n.embassySettingsEmailDisabled;

/// "In use now: value", for a saved change that waits for a restart.
String nodeInUse(BuildContext context, String live) =>
    '${context.l10n.embassySettingsCurrent}: ${live.isEmpty ? '—' : live}';

/// Under a field whose saved value waits for a restart: the value still in
/// use. Never shown for an unsaved edit.
class NodeSettingLive extends StatelessWidget {
  const NodeSettingLive(this.live, {super.key, required this.saved});
  final String live, saved;

  @override
  Widget build(BuildContext context) => live == saved
      ? const SizedBox.shrink()
      : Padding(
          padding: const EdgeInsets.only(top: AppSpacing.x6),
          child: Text(
            nodeInUse(context, live),
            style: context.type.small,
          ),
        );
}

/// Says that a saved value waits for a restart, above the open section's rows.
class NodeSettingsStatus extends StatelessWidget {
  const NodeSettingsStatus({super.key, required this.draft});
  final NodeSettingsDraft draft;

  @override
  Widget build(BuildContext context) {
    final l = context.l10n;
    final c = context.colors;
    final pending = draft.snapshot.pending(draft.section);
    final notes = [
      if (pending)
        NodeSettingNote(l.embassySettingsRestartNotice, color: c.warning),
    ];
    return Column(
      crossAxisAlignment: CrossAxisAlignment.stretch,
      children: [
        for (final note in notes) ...[note, const Gap(AppSpacing.x16)],
      ],
    );
  }
}
