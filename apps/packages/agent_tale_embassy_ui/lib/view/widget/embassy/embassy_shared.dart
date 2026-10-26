// lib/view/widget/embassy/embassy_shared.dart — pieces every Embassy sub-view
// shares: localized error messages for the backend codes, the inline
// loading/error/empty switch used by the Settings developer sections, the
// hairline section header and row, state colours, and the scope-list field.

import 'package:flutter/material.dart';

import 'package:agent_tale_embassy_ui/model/embassy_logic.dart';
import 'package:agent_tale_embassy_ui/model/embassy_models.dart';
import 'package:agent_tale_core/agent_tale_core.dart';

/// Localized explanation of a failed embassy call. Known codes get a specific
/// sentence; otherwise the server's own text (when present) beats a generic.
String embassyErrorText(BuildContext context, EmbassyResult<dynamic> r) {
  final kind = embassyErrorKind(r);
  final generic = kind == EmbassyErrorKind.badRequest ||
      kind == EmbassyErrorKind.conflict ||
      kind == EmbassyErrorKind.unknown;
  if (generic && (r.error ?? '').isNotEmpty) return r.error!;
  return embassyKindText(context, kind);
}

String embassyKindText(BuildContext context, EmbassyErrorKind k) {
  final l = context.l10n;
  return switch (k) {
    EmbassyErrorKind.invalidBody => l.embassyErrInvalidBody,
    EmbassyErrorKind.invalidDisplayName => l.embassyErrInvalidDisplayName,
    EmbassyErrorKind.invalidBlobEndpoint => l.embassyErrInvalidBlobEndpoint,
    EmbassyErrorKind.nothingToUpdate => l.embassyErrNothingToUpdate,
    EmbassyErrorKind.confirmationRequired => l.embassyErrConfirmationRequired,
    EmbassyErrorKind.notRegistered => l.embassyErrNotRegistered,
    EmbassyErrorKind.alreadyRegistered => l.embassyErrAlreadyRegistered,
    EmbassyErrorKind.keyMismatch => l.embassyErrKeyMismatch,
    EmbassyErrorKind.rotationIncomplete => l.embassyErrRotationIncomplete,
    EmbassyErrorKind.keyAheadOfChain => l.embassyErrKeyAheadOfChain,
    EmbassyErrorKind.insufficientGas => l.embassyErrInsufficientGas,
    EmbassyErrorKind.signerMismatch => l.embassyErrSignerMismatch,
    EmbassyErrorKind.registryPaused => l.embassyErrRegistryPaused,
    EmbassyErrorKind.chainNotConfigured => l.embassyErrChainNotConfigured,
    EmbassyErrorKind.chainWritesUnavailable =>
      l.embassyErrChainWritesUnavailable,
    EmbassyErrorKind.chainReadsUnavailable => l.embassyErrChainReadsUnavailable,
    EmbassyErrorKind.chainReadFailed => l.embassyErrChainReadFailed,
    EmbassyErrorKind.chainTimeout => l.embassyErrChainTimeout,
    EmbassyErrorKind.chainWriteFailed => l.embassyErrChainWriteFailed,
    EmbassyErrorKind.keyringError => l.embassyErrKeyringError,
    EmbassyErrorKind.badScope => l.embassyErrBadScope,
    EmbassyErrorKind.directionRequired => l.embassyErrDirectionRequired,
    EmbassyErrorKind.notAuthorized => l.embassyErrNotAuthorized,
    EmbassyErrorKind.scopeMismatch => l.embassyErrScopeMismatch,
    EmbassyErrorKind.linkState => l.embassyErrLinkState,
    EmbassyErrorKind.linkNotActive => l.embassyErrLinkNotActive,
    EmbassyErrorKind.nodeInactive => l.embassyErrNodeInactive,
    EmbassyErrorKind.chainFailed => l.embassyErrChainWriteFailed,
    EmbassyErrorKind.paused => l.embassyErrRegistryPaused,
    EmbassyErrorKind.forbidden => l.embassyErrForbidden,
    EmbassyErrorKind.notFound => l.embassyErrNotFound,
    EmbassyErrorKind.badRequest => l.embassyErrBadRequest,
    EmbassyErrorKind.conflict => l.embassyErrConflict,
    EmbassyErrorKind.unavailable => l.embassyErrUnavailable,
    EmbassyErrorKind.network => l.embassyErrNetwork,
    EmbassyErrorKind.unknown => l.embassyErrUnknown,
  };
}

/// Message for a load failure. A 404 on a read means the Embassy component
/// is not deployed here (monolith mode), not "row missing".
String embassyLoadErrorText(BuildContext context, EmbassyErrorKind k) =>
    k == EmbassyErrorKind.notFound
        ? context.l10n.embassyNotDeployed
        : embassyKindText(context, k);

/// The inline loading → error → empty → content switch the Settings developer
/// sections use (same shape as StdioPackagesPanel).
class EmbassyStateSwitch extends StatelessWidget {
  final bool loading;
  final EmbassyErrorKind? error;
  final bool empty;
  final String emptyText;
  final VoidCallback onRetry;
  final WidgetBuilder builder;

  const EmbassyStateSwitch({
    super.key,
    required this.loading,
    required this.error,
    required this.empty,
    required this.emptyText,
    required this.onRetry,
    required this.builder,
  });

  @override
  Widget build(BuildContext context) {
    final c = context.colors;
    if (loading) {
      return Padding(
        padding: const EdgeInsets.symmetric(vertical: AppSpacing.x12),
        child: Center(
          child: AppSpinner(
            size: AppSpinnerSize.lg,
            semanticLabel: context.l10n.commonLoading,
          ),
        ),
      );
    }
    final err = error;
    if (err != null) {
      return Semantics(
        liveRegion: true,
        child: Row(
          children: [
            Expanded(
              child: Text(embassyLoadErrorText(context, err),
                  style: context.text.bodySmall?.copyWith(color: c.error)),
            ),
            TextLinkButton(label: context.l10n.commonRetry, onPressed: onRetry),
          ],
        ),
      );
    }
    if (empty) {
      return Text(emptyText,
          style: context.text.bodySmall?.copyWith(color: c.textM));
    }
    return builder(context);
  }
}

/// Eyebrow + optional trailing action over a hairline — the editorial section
/// opener (no boxed panels).
class EmbassySectionHeader extends StatelessWidget {
  final String title;
  final Widget? trailing;
  const EmbassySectionHeader(this.title, {super.key, this.trailing});

  @override
  Widget build(BuildContext context) {
    final c = context.colors;
    return Column(
      crossAxisAlignment: CrossAxisAlignment.stretch,
      children: [
        Row(
          children: [
            Expanded(
              child: Semantics(
                header: true,
                child: Text(title.toUpperCase(),
                    style: context.type.label.copyWith(color: c.gold)),
              ),
            ),
            if (trailing != null) trailing!,
          ],
        ),
        const Gap(AppSpacing.x6),
        Divider(height: 1, thickness: 1, color: c.hairline),
      ],
    );
  }
}

/// One hairline-separated row.
class EmbassyRow extends StatelessWidget {
  final Widget child;
  const EmbassyRow({super.key, required this.child});

  @override
  Widget build(BuildContext context) {
    return DecoratedBox(
      decoration: BoxDecoration(
        border: Border(bottom: BorderSide(color: context.colors.hairline)),
      ),
      child: Padding(
        padding: const EdgeInsets.symmetric(vertical: AppSpacing.x12),
        child: child,
      ),
    );
  }
}

/// Small key/value line (`LABEL  value`) used in details.
class EmbassyKv extends StatelessWidget {
  final String label;
  final String value;
  final bool mono;
  final Color? valueColor;
  const EmbassyKv(this.label, this.value,
      {super.key, this.mono = true, this.valueColor});

  @override
  Widget build(BuildContext context) {
    final c = context.colors;
    return Padding(
      padding: const EdgeInsets.symmetric(vertical: AppSpacing.x2),
      child: Wrap(
        spacing: AppSpacing.x8,
        crossAxisAlignment: WrapCrossAlignment.center,
        children: [
          Text(label,
              style: context.text.labelSmall
                  ?.copyWith(color: c.textM, letterSpacing: 0.6)),
          SelectableText(
            value,
            style: mono
                ? context.monoWith(size: 12, color: valueColor ?? c.textH)
                : context.text.bodySmall
                    ?.copyWith(color: valueColor ?? c.textH),
          ),
        ],
      ),
    );
  }
}

/// Colour for a job / link / gas state word.
Color embassyStateColor(BuildContext context, String state) {
  final c = context.colors;
  return switch (state) {
    'completed' || 'active' || 'ok' || 'converged' || 'auto' => c.success,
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

/// Shown in place of an operator-only view for other wallets.
class EmbassyOperatorOnly extends StatelessWidget {
  const EmbassyOperatorOnly({super.key});

  @override
  Widget build(BuildContext context) {
    final c = context.colors;
    return Semantics(
      liveRegion: true,
      child: Text(context.l10n.embassyOperatorRequired,
          style: context.text.bodySmall?.copyWith(color: c.textM)),
    );
  }
}

/// Multi-line `<toolset>/<tool>` list entry with inline validation.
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

String? scopeIssueText(BuildContext context,
    ({List<String> tools, ScopeIssue? issue, String bad}) r) {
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
              child: Text(itemLabel(it),
                  overflow: TextOverflow.ellipsis, style: style),
            ),
        ],
        onChanged: onChanged,
      ),
    );
  }
}
