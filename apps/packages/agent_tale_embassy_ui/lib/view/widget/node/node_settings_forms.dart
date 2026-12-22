import 'package:agent_tale_core/agent_tale_core.dart';
import 'package:flutter/material.dart';

import '../../../controller/node_settings_draft.dart';
import '../../../model/node/node_settings_models.dart';
import 'embassy_error_note.dart';
import 'node_settings_widgets.dart';

class ModelSettingsForm extends StatelessWidget {
  const ModelSettingsForm({
    super.key,
    required this.draft,
    required this.enabled,
    required this.onTest,
  });
  final NodeSettingsDraft draft;
  final bool enabled;
  final VoidCallback onTest;

  Future<void> _toggle(BuildContext context, bool value) async {
    if (value && !await showCloudLlmDoubleConfirmDialog(context)) return;
    if (!context.mounted) return;
    draft.cloud = value;
    draft.changed();
  }

  @override
  Widget build(BuildContext context) {
    final l = context.l10n;
    final d = draft;
    final editable = enabled && !d.busy;
    return FormSection(
      topGap: 0,
      label: l.embassySettingsSectionLlm,
      description: d.locked
          ? l.embassySettingsCredentialLockedNote
          : l.embassySettingsLlmDesc,
      child: Column(
        crossAxisAlignment: CrossAxisAlignment.stretch,
        children: [
          SettingsRow(
            label: l.embassySettingsProviderLabel,
            controlBelow: true,
            control: AppDropdown<String>(
              value: d.provider,
              items: [
                for (final p in {...kNodeLlmProviders, d.provider})
                  AppDropdownItem(p, nodeLlmProviderLabel(context, p)),
              ],
              onChanged: editable && !d.locked ? d.selectProvider : null,
            ),
          ),
          const Gap(AppSpacing.x16),
          AppTextField(
            controller: d.model,
            label: l.embassySettingsModelLabel,
            hint: nodeLlmDefaultModel(d.provider),
            errorText: d.modelError,
            enabled: editable,
            autocorrect: false,
            enableSuggestions: false,
            style: context.type.monoSmall,
            onChanged: (_) => d.changed(),
          ),
          if (d.provider != 'stub') ...[
            const Gap(AppSpacing.x16),
            AppTextField(
              controller: d.url,
              label: l.embassySettingsBaseUrlLabel,
              hint: nodeLlmDefaultBaseUrl(d.provider),
              errorText: d.urlError,
              enabled: editable && !d.locked,
              keyboardType: TextInputType.url,
              autocorrect: false,
              enableSuggestions: false,
              style: context.type.monoSmall,
              onChanged: (_) => d.changed(),
            ),
          ],
          if (enabled) ...[
            const Gap(AppSpacing.x16),
            Align(
              alignment: Alignment.centerLeft,
              child: SecondaryButton(
                label: l.embassySettingsTestLlm,
                icon: LineIconGlyph.plug,
                size: AppButtonSize.compact,
                isLoading: d.testing,
                onPressed: editable && !d.blocked ? onTest : null,
              ),
            ),
            if (d.probe case final result?)
              Semantics(
                liveRegion: true,
                child: NodeSettingsLlmTestBanner(
                  result: result.data,
                  error: result.error,
                ),
              ),
          ],
          const Gap(AppSpacing.x16),
          SettingsRow(
            label: l.embassySettingsCloudFlagLabel,
            description: l.embassySettingsCloudFlagDesc,
            control: ToggleSwitch(
              value: d.cloud,
              semanticLabel: l.embassySettingsCloudFlagLabel,
              onChanged: editable ? (v) => _toggle(context, v) : null,
            ),
          ),
          if (d.cloud)
            InlineNote(
              l.embassySettingsCloudActiveWarning,
              tone: NoteTone.warn,
            ),
          if (d.blocked)
            InlineNote(
              l.embassySettingsCloudRequiredWarning,
              tone: NoteTone.error,
            ),
        ],
      ),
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
    final editable = enabled && !d.busy;
    return FormSection(
      topGap: 0,
      label: l.embassySettingsSectionDataClass,
      description: l.embassySettingsDataClassDesc,
      child: Column(
        crossAxisAlignment: CrossAxisAlignment.stretch,
        children: [
          SettingsRow(
            label: l.embassySettingsDefaultClassLabel,
            description: l.embassySettingsDefaultClassHint,
            controlBelow: true,
            control: AppDropdown<String>(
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
          FormSection(
            label: l.embassySettingsCidrsLabel,
            description: l.embassySettingsCidrsHelper,
            child: Column(
              crossAxisAlignment: CrossAxisAlignment.start,
              children: [
                for (final (index, c) in d.ranges.indexed)
                  Padding(
                    key: ObjectKey(c),
                    padding: const EdgeInsets.only(bottom: AppSpacing.x12),
                    child: AppTextField(
                      controller: c,
                      enabled: editable,
                      label: 'CIDR ${index + 1}',
                      hint: '172.20.0.0/16',
                      autocorrect: false,
                      enableSuggestions: false,
                      style: context.type.monoSmall,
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
                              onPressed:
                                  editable ? () => d.removeRange(c) : null,
                              icon: LineIconGlyph.trash,
                              size: AppIconButtonSize.lg,
                            )
                          : null,
                    ),
                  ),
                if (enabled)
                  SecondaryButton(
                    label: l.embassySettingsAddRange,
                    icon: LineIconGlyph.plus,
                    size: AppButtonSize.compact,
                    onPressed: editable ? d.addRange : null,
                  ),
              ],
            ),
          ),
        ],
      ),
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
    final n = draft.snapshot.notifications;
    return FormSection(
      topGap: 0,
      label: l.embassySettingsSectionNotifications,
      child: Column(
        children: [
          SettingsRow(
            label: l.embassySettingsPushLabel,
            description: l.embassySettingsPushDesc,
            control: ToggleSwitch(
              value: draft.push,
              semanticLabel: l.embassySettingsPushLabel,
              onChanged: enabled && !draft.busy
                  ? (v) {
                      draft.push = v;
                      draft.changed();
                    }
                  : null,
            ),
          ),
          if (n.emailSupported)
            SettingsRow(
              label: l.embassySettingsEmailLabel,
              description: l.embassySettingsEmailDescSupported,
              control: Text(
                n.emailEnabled
                    ? l.embassySettingsEmailEnabled
                    : l.embassySettingsEmailDisabled,
              ),
            ),
        ],
      ),
    );
  }
}

/// Only list values that actually differ. Never confuse an unsaved edit with
/// the configuration already staged for the next boot.
class NodeSettingsChanges extends StatelessWidget {
  const NodeSettingsChanges({super.key, required this.draft});
  final NodeSettingsDraft draft;
  @override
  Widget build(BuildContext context) {
    final l = context.l10n;
    final s = draft.snapshot;
    final old = s.llm, next = s.effectiveLlm;
    String state(bool v) =>
        v ? l.embassySettingsEmailEnabled : l.embassySettingsEmailDisabled;
    final rows = <(String, String, String)>[
      if (draft.section == SettingsSection.model) ...[
        (
          l.embassySettingsProviderLabel,
          nodeLlmProviderLabel(
            context,
            old.provider.isEmpty ? 'ollama' : old.provider,
          ),
          nodeLlmProviderLabel(context, next.provider)
        ),
        (l.embassySettingsModelLabel, old.model, next.model),
        (l.embassySettingsBaseUrlLabel, old.baseUrl, next.baseUrl),
        (
          l.embassySettingsCloudFlagLabel,
          state(old.cloudEnabled),
          state(next.cloudEnabled)
        ),
      ],
      if (draft.section == SettingsSection.data) ...[
        (
          l.embassySettingsDefaultClassLabel,
          nodeDefaultDataClassLabel(context, s.defaultDataClass),
          nodeDefaultDataClassLabel(context, s.effectiveDefaultDataClass)
        ),
        if (!sameNetworks(s.cidrs, s.effectiveCidrs))
          (
            l.embassySettingsCidrsLabel,
            s.cidrs.join(', '),
            s.effectiveCidrs.join(', ')
          ),
      ],
      if (draft.section == SettingsSection.notifications)
        (
          l.embassySettingsPushLabel,
          state(s.notifications.pushEnabled),
          state(s.effectivePushEnabled)
        ),
    ];
    return Column(
      crossAxisAlignment: CrossAxisAlignment.stretch,
      children: [
        if (draft.saved && !s.pending(draft.section))
          Semantics(
            liveRegion: true,
            child: InlineNote(l.embassySettingsSavedBanner, tone: NoteTone.ok),
          ),
        if (draft.saveError case final error?)
          Semantics(liveRegion: true, child: EmbassyErrorNote(error)),
        if (s.pending(draft.section)) ...[
          Semantics(
            liveRegion: true,
            child: InlineNote(
              l.embassySettingsRestartNotice,
              tone: NoteTone.warn,
            ),
          ),
          for (final (label, current, saved) in rows)
            if (current != saved) ...[
              Text(label, style: context.type.body),
              KeyValueList(
                adaptive: true,
                rows: [
                  (
                    l.embassySettingsCurrent,
                    Text(current.isEmpty ? '—' : current)
                  ),
                  (l.embassySettingsNext, Text(saved.isEmpty ? '—' : saved)),
                ],
              ),
            ],
          const Gap(AppSpacing.x16),
        ],
      ],
    );
  }
}
