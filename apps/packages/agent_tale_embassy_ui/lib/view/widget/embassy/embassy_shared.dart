// Form fields shared by the Embassy forms.
import 'package:agent_tale_core/agent_tale_core.dart';
import 'package:agent_tale_embassy_ui/model/embassy_logic.dart';
import 'package:flutter/material.dart';

Color embassyStateColor(BuildContext context, String state) {
  final c = context.colors;
  return switch (state) {
    'completed' || 'active' || 'ok' || 'converged' => c.success,
    'rejected' ||
    'failed' ||
    'expired' ||
    'revoked' ||
    'critical' ||
    'deny' =>
      c.error,
    'waiting_approval' ||
    'low' ||
    'proposed' ||
    'countered' ||
    'approve' ||
    'pending' =>
      c.warning,
    'cancelled' || 'none' || 'unknown' => c.textM,
    _ => c.info,
  };
}

String jobStateLabel(BuildContext context, String state) {
  final l = context.l10n;
  return switch (state) {
    'submitted' => l.embassyJobStateSubmitted,
    'creating' => l.embassyJobStateCreating,
    'open' => l.embassyJobStateOpen,
    'received' => l.embassyJobStateReceived,
    'waiting_approval' => l.embassyJobStateWaitingApproval,
    'accepted' => l.embassyJobStateAccepted,
    'running' => l.embassyJobStateRunning,
    'completed' => l.embassyJobStateCompleted,
    'rejected' => l.embassyJobStateRejected,
    'cancelled' => l.embassyJobStateCancelled,
    'expired' => l.embassyJobStateExpired,
    'failed' => l.embassyJobStateFailed,
    _ => state,
  };
}

String reasonCodeLabel(BuildContext context, int code) {
  final l = context.l10n;
  return switch (code) {
    1 => l.embassyReason1,
    2 => l.embassyReason2,
    3 => l.embassyReason3,
    4 => l.embassyReason4,
    5 => l.embassyReason5,
    6 => l.embassyReason6,
    7 => l.embassyReason7,
    8 => l.embassyReason8,
    _ => l.embassyReason0,
  };
}

class EmbassyScopeField extends StatelessWidget {
  final TextEditingController controller;
  final String? errorText;
  final bool enabled;
  final String? label;
  const EmbassyScopeField({
    super.key,
    required this.controller,
    this.errorText,
    this.enabled = true,
    this.label,
  });

  @override
  Widget build(BuildContext context) {
    final c = context.colors;
    final text = label ?? context.l10n.embassyScopeLabel;
    return Semantics(
      textField: true,
      label: text,
      child: AppTextField(
        controller: controller,
        enabled: enabled,
        minLines: 2,
        maxLines: 6,
        style: context.monoWith(size: 12, color: c.textH),
        label: text,
        helper: context.l10n.embassyScopeHelper,
        errorText: errorText,
        dense: true,
      ),
    );
  }
}

String? scopeIssueText(
  BuildContext context,
  ({List<String> tools, ScopeIssue? issue, String bad}) r,
) {
  return switch (r.issue) {
    null => null,
    ScopeIssue.empty => context.l10n.embassyScopeEmpty,
    ScopeIssue.badEntry => context.l10n.embassyScopeBadEntry(r.bad),
    ScopeIssue.tooMany => context.l10n.embassyScopeTooMany(maxScopeTools),
  };
}

/// Plain labelled text field (mono value) used by the embassy forms.
class EmbassyField extends StatelessWidget {
  final TextEditingController controller;
  final String label;
  final String? hint;
  final String? helper;
  final String? errorText;
  final bool enabled;
  final ValueChanged<String>? onChanged;
  final int maxLines;
  const EmbassyField({
    super.key,
    required this.controller,
    required this.label,
    this.hint,
    this.helper,
    this.errorText,
    this.enabled = true,
    this.onChanged,
    this.maxLines = 1,
  });

  @override
  Widget build(BuildContext context) {
    final c = context.colors;
    return Semantics(
      textField: true,
      label: label,
      child: AppTextField(
        controller: controller,
        enabled: enabled,
        onChanged: onChanged,
        maxLines: maxLines,
        minLines: maxLines > 1 ? 3 : 1,
        style: context.monoWith(size: 12, color: c.textH),
        label: label,
        hint: hint,
        helper: helper,
        errorText: errorText,
        dense: true,
      ),
    );
  }
}

/// Labelled dropdown that keeps keyboard focus traversal (DropdownButtonFormField).
class EmbassyDropdown<T> extends StatelessWidget {
  final String label;
  final T? value;
  final List<T> items;
  final String Function(T) itemLabel;
  final ValueChanged<T?>? onChanged;
  final bool mono;
  const EmbassyDropdown({
    super.key,
    required this.label,
    required this.value,
    required this.items,
    required this.itemLabel,
    required this.onChanged,
    this.mono = false,
  });

  @override
  Widget build(BuildContext context) {
    final c = context.colors;
    final style = mono
        ? context.monoWith(size: 12, color: c.textH)
        : context.text.bodySmall?.copyWith(color: c.textH);
    return Semantics(
      label: label,
      child: AppDropdown<T>(
        value: value,
        label: label,
        items: [
          for (final it in items)
            AppDropdownItem(
              it,
              itemLabel(it),
              child: Text(
                itemLabel(it),
                overflow: TextOverflow.ellipsis,
                style: style,
              ),
            ),
        ],
        onChanged: onChanged,
      ),
    );
  }
}
