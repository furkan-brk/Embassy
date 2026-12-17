// Agreement pieces of the node app (F-UI-09..11): status, list rows, the
// conditions editor, the propose review checks and the signed Officer
// decision (the node returns the typed data, the wallet signs it here).
import 'package:agent_tale_core/agent_tale_core.dart';
import 'package:flutter/material.dart';

import '../../../model/node/node_fed_models.dart';
import '../../../model/node/node_models.dart';
import '../../../service/node/node_api.dart';
import '../../../service/node/node_api_fed.dart';
import '../../../service/node/node_session.dart';
import 'node_role_labels.dart';
import 'node_scope.dart';
import 'sign_summary_sheet.dart';

String nodeAgreementStatusLabel(BuildContext context, String status) {
  final l = context.l10n;
  return switch (status) {
    'proposed' => l.embassyAgrStatusProposed,
    'active' => l.embassyAgrStatusActive,
    'rejected' => l.embassyAgrStatusRejected,
    'cancelled' => l.embassyAgrStatusCancelled,
    'expired' => l.embassyAgrStatusExpired,
    _ => status,
  };
}

Color nodeAgreementStatusColor(AppColors c, String status) => switch (status) {
      'active' => c.success,
      'proposed' => c.warning,
      'rejected' || 'cancelled' => c.error,
      _ => c.textM,
    };

String nodeDate(BuildContext context, DateTime? d) => d == null
    ? '—'
    : MaterialLocalizations.of(context).formatMediumDate(d.toLocal());

class NodeAgreementStatusPill extends StatelessWidget {
  const NodeAgreementStatusPill(this.agreement, {super.key});
  final NodeAgreement agreement;

  @override
  Widget build(BuildContext context) {
    final status = agreement.chainStatus.isNotEmpty
        ? agreement.chainStatus
        : agreement.status;
    return StatusPill(
      label: agreement.suspended
          ? context.l10n.embassyAgrSuspended
          : nodeAgreementStatusLabel(context, status),
      color: agreement.suspended
          ? context.colors.error
          : nodeAgreementStatusColor(context.colors, status),
    );
  }
}

class NodeAgreementRow extends StatelessWidget {
  const NodeAgreementRow({super.key, required this.agreement, this.onTap});
  final NodeAgreement agreement;
  final VoidCallback? onTap;

  @override
  Widget build(BuildContext context) {
    final l = context.l10n;
    final a = agreement;
    final side =
        a.isProvider ? l.embassyAgrRoleProvider : l.embassyAgrRoleRequester;
    return ListRow(
      adaptiveTrailing: true,
      title: shortAddress(a.counterparty),
      subtitle: [
        side,
        l.embassyAgrRuns(a.runsConfirmed, a.maxRuns),
        l.embassyAgrUntil(nodeDate(context, a.validUntil)),
      ].join(' · '),
      trailing: NodeAgreementStatusPill(a),
      onTap: onTap,
    );
  }
}

List<String> _csv(String v) => [
      for (final p in v.split(','))
        if (p.trim().isNotEmpty) p.trim(),
    ];

/// Edits [NodeConditions]; every change is reported whole.
class NodeConditionsEditor extends StatefulWidget {
  const NodeConditionsEditor({
    super.key,
    required this.value,
    required this.onChanged,
  });
  final NodeConditions value;
  final ValueChanged<NodeConditions> onChanged;

  @override
  State<NodeConditionsEditor> createState() => _NodeConditionsEditorState();
}

class _NodeConditionsEditorState extends State<NodeConditionsEditor> {
  late final _maxBytes =
      TextEditingController(text: '${widget.value.maxBytes}');
  late final _forbidden =
      TextEditingController(text: widget.value.forbiddenFields.join(', '));
  late final _minGroup = TextEditingController(
    text: widget.value.minGroupSize > 0 ? '${widget.value.minGroupSize}' : '',
  );
  late final _tools =
      TextEditingController(text: widget.value.requiredTools.join(', '));

  @override
  void dispose() {
    _maxBytes.dispose();
    _forbidden.dispose();
    _minGroup.dispose();
    _tools.dispose();
    super.dispose();
  }

  void _texts() => widget.onChanged(
        widget.value.copyWith(
          maxBytes: int.tryParse(_maxBytes.text.trim()) ?? 0,
          forbiddenFields: _csv(_forbidden.text),
          minGroupSize: int.tryParse(_minGroup.text.trim()) ?? 0,
          requiredTools: _csv(_tools.text),
        ),
      );

  Widget _toggle(String label, bool v, NodeConditions Function(bool) set) =>
      Padding(
        padding: const EdgeInsets.only(bottom: AppSpacing.x8),
        child: Row(
          children: [
            Expanded(child: Text(label)),
            ToggleSwitch(
              value: v,
              semanticLabel: label,
              onChanged: (b) => widget.onChanged(set(b)),
            ),
          ],
        ),
      );

  @override
  Widget build(BuildContext context) {
    final l = context.l10n;
    final c = widget.value;
    return Column(
      crossAxisAlignment: CrossAxisAlignment.stretch,
      children: [
        _toggle(l.embassyCondNoPii, c.noPii, (b) => c.copyWith(noPii: b)),
        _toggle(
          l.embassyCondLocalLlm,
          c.localLlmOnly,
          (b) => c.copyWith(localLlmOnly: b, cloudLlm: b ? false : null),
        ),
        _toggle(
          l.embassyCondCloud,
          c.cloudLlm,
          (b) => c.copyWith(cloudLlm: b, localLlmOnly: b ? false : null),
        ),
        _toggle(
          l.embassyCondHuman,
          c.humanApproval,
          (b) => c.copyWith(humanApproval: b),
        ),
        AppTextField(
          controller: _maxBytes,
          label: l.embassyCondMaxBytes,
          keyboardType: TextInputType.number,
          onChanged: (_) => _texts(),
        ),
        const Gap(AppSpacing.x12),
        AppTextField(
          controller: _forbidden,
          label: l.embassyCondForbidden,
          onChanged: (_) => _texts(),
        ),
        const Gap(AppSpacing.x12),
        AppTextField(
          controller: _minGroup,
          label: l.embassyCondMinGroup,
          keyboardType: TextInputType.number,
          onChanged: (_) => _texts(),
        ),
        const Gap(AppSpacing.x12),
        AppTextField(
          controller: _tools,
          label: l.embassyCondTools,
          onChanged: (_) => _texts(),
        ),
      ],
    );
  }
}

String nodeDraftCheckLabel(BuildContext context, String key) {
  final l = context.l10n;
  return switch (key) {
    'terms_hash' => l.embassyCheckTermsHash,
    'signed_terms' => l.embassyCheckSignedTerms,
    'template' => l.embassyCheckTemplate,
    'provider' => l.embassyCheckProvider,
    'max_runs' => l.embassyCheckMaxRuns,
    'valid_until' => l.embassyCheckValidUntil,
    'digest' => l.embassyCheckDigest,
    _ => key,
  };
}

class NodeDraftChecks extends StatelessWidget {
  const NodeDraftChecks({super.key, required this.checks});
  final List<DraftCheck> checks;

  @override
  Widget build(BuildContext context) {
    final c = context.colors;
    return Column(
      crossAxisAlignment: CrossAxisAlignment.stretch,
      children: [
        for (final k in checks)
          ListRow(
            adaptiveTrailing: true,
            leading: LineIcon(
              k.ok ? LineIconGlyph.check : LineIconGlyph.close,
              color: k.ok ? c.success : c.error,
              size: 16,
            ),
            title: nodeDraftCheckLabel(context, k.key),
          ),
      ],
    );
  }
}

/// The conditions as read-only rows.
List<(String, Widget)> nodeConditionRows(
  BuildContext context,
  NodeConditions c,
) {
  final l = context.l10n;
  String yes(bool b) => b ? l.embassyYes : l.embassyNo;
  return [
    (l.embassyCondNoPii, Text(yes(c.noPii))),
    (l.embassyCondLocalLlm, Text(yes(c.localLlmOnly))),
    (l.embassyCondCloud, Text(yes(c.cloudLlm))),
    (l.embassyCondHuman, Text(yes(c.humanApproval))),
    (l.embassyCondMaxBytes, Text(c.maxBytes.toString())),
    if (c.forbiddenFields.isNotEmpty)
      (l.embassyCondForbidden, Text(c.forbiddenFields.join(', '))),
    if (c.minGroupSize > 0)
      (l.embassyCondMinGroup, Text(c.minGroupSize.toString())),
    if (c.requiredTools.isNotEmpty)
      (l.embassyCondTools, Text(c.requiredTools.join(', '))),
  ];
}

String nodeDecisionLabel(BuildContext context, String decision) {
  final l = context.l10n;
  return switch (decision) {
    'accept' => l.embassyAgrAccept,
    'reject' => l.embassyAgrReject,
    'change_request' => l.embassyAgrChange,
    'withdraw' => l.embassyAgrWithdraw,
    'request_cancellation' => l.embassyAgrRequestCancel,
    _ => decision,
  };
}

/// The two-step Officer decision: ask the node for the AgreementDecision,
/// check it names this agreement and these terms, let the wallet sign it
/// in the review sheet, send the signature. Returns the updated agreement,
/// or null (cancelled, or [onError] was called).
Future<NodeAgreement?> runNodeDecision(
  BuildContext context, {
  required NodeAgreement agreement,
  required String decision,
  String reason = '',
  Map<String, dynamic>? change,
  required ValueChanged<NodeError> onError,
}) async {
  final scope = NodeScope.of(context);
  final api = scope.session.api;
  final step = await api.decideAgreement(
    agreement.id,
    decision,
    reason: reason,
    change: change,
  );
  if (!step.ok) {
    onError(step.error!);
    return null;
  }
  if (step.data!.agreement != null) return step.data!.agreement;
  final ch = step.data!.challenge!;
  final td = ch.typedData;
  if (td == null) {
    onError(const NodeError(status: 200, code: NodeApi.badResponse));
    return null;
  }
  // The message must name exactly this agreement and these terms, and the
  // node's two digests must be the same one.
  if ((ch.digest.isNotEmpty && !sameHex(ch.digest, td.serverDigest)) ||
      !sameHex('${td.message['agreementId'] ?? ''}', agreement.id) ||
      !sameHex('${td.message['termsHash'] ?? ''}', agreement.termsHash)) {
    onError(const NodeError(status: 0, code: NodeLocalError.digestMismatch));
    return null;
  }
  if (!context.mounted) return null;
  final l = context.l10n;
  final sig = await signNodeTypedData(
    context,
    data: td,
    wallet: scope.session.wallet,
    signer: scope.session.address,
    summary: [
      (l.embassyAgrSignDecision, nodeDecisionLabel(context, decision)),
      (l.embassyAgrSignAgreement, shortAddress(agreement.id)),
      (l.embassyAgrCounterparty, shortAddress(agreement.counterparty)),
      (l.embassyAgrTermsHash, shortAddress(agreement.termsHash)),
    ],
  );
  if (sig == null) return null;
  final done = await api.decideAgreement(
    agreement.id,
    decision,
    officerSig: sig,
    deadline: ch.deadline,
    reason: reason,
    change: change,
  );
  if (!done.ok) {
    onError(done.error!);
    return null;
  }
  return done.data!.agreement ?? agreement;
}
