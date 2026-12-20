// Node Links & Jobs UI widgets and Officer EIP-712 JobDecision flow
// (F-UI-16, K-14, F-FED-12..15): aligns existing embassy_models, embassy_logic
// and embassy_shared helpers with NodeScope, NodeApi and SignSummarySheet.
import 'package:agent_tale_core/agent_tale_core.dart';
import 'package:flutter/material.dart';

import '../../../model/embassy_logic.dart';
import '../../../model/embassy_models.dart';
import '../../../model/node/node_approval_models.dart';
import '../../../model/node/node_links_jobs_models.dart';
import '../../../model/node/node_models.dart';
import '../../../service/node/node_api.dart';
import '../../../service/node/node_api_links_jobs.dart';
import '../../../service/node/node_session.dart';
import '../embassy/embassy_shared.dart';
import 'node_agreement_widgets.dart';
import 'node_expandable_section.dart';
import 'node_link_terms.dart';
import 'node_scope.dart';
import 'sign_summary_sheet.dart';

/// Maps a [LinkAction] enum value from `embassy_logic.dart` to the node API
/// `POST /api/v1/links/{peer}/decision` wire keyword.
String linkDecisionWire(LinkAction action) => switch (action) {
      LinkAction.accept => 'accept',
      LinkAction.counter => 'counter',
      LinkAction.acceptCounter => 'accept_counter',
      LinkAction.reject => 'reject',
      _ => '',
    };

String nodeLinkActionLabel(BuildContext context, LinkAction action) {
  final l = context.l10n;
  return switch (action) {
    LinkAction.accept => l.embassyLinkAccept,
    LinkAction.counter => l.embassyLinkCounter,
    LinkAction.acceptCounter => l.embassyLinkAcceptCounter,
    LinkAction.reject => l.embassyLinkReject,
    LinkAction.revoke => l.embassyLinkRevoke,
    LinkAction.grant => l.embassyLinkGrant,
    LinkAction.attachScope => l.embassyLinkAttachScope,
  };
}

/// One tool-link row aligned to the node dashboard's hairline list style.
class NodeLinkRow extends StatelessWidget {
  const NodeLinkRow({
    super.key,
    required this.link,
    required this.actions,
    this.busy = false,
    this.onAction,
  });

  final EmbassyLink link;
  final Set<LinkAction> actions;
  final bool busy;
  final ValueChanged<LinkAction>? onAction;

  @override
  Widget build(BuildContext context) {
    final l = context.l10n;
    final visibleActions = actions.toList(growable: false);
    final dirLabel =
        link.isOut ? l.embassyLjDirectionOut : l.embassyLjDirectionIn;
    final tools = link.effectiveTools ??
        link.agreedTools ??
        link.pendingTools ??
        const <String>[];
    final stateText = [
      if (link.state != 'none' || !link.hasPending)
        switch (link.state) {
          'active' => l.embassyAgrStatusActive,
          'revoked' => l.embassyPeerTrustRevoked,
          'none' => l.embassyLinkNone,
          _ => link.state,
        },
      if (link.hasPending)
        switch (link.pending) {
          'proposed' => l.embassyAgrStatusProposed,
          'countered' => l.embassyLinkCounter,
          _ => link.pending,
        },
    ].join(' · ');

    return ListRow(
      adaptiveTrailing: true,
      child: Column(
        crossAxisAlignment: CrossAxisAlignment.start,
        children: [
          Wrap(
            spacing: AppSpacing.x8,
            runSpacing: AppSpacing.x6,
            crossAxisAlignment: WrapCrossAlignment.center,
            children: [
              Text(
                peerLabel(link.peerName, link.peer),
                style: context.type.body.copyWith(fontWeight: FontWeight.w600),
              ),
              StatusPill(label: dirLabel, color: context.colors.textM),
              StatusPill(
                label: stateText,
                color: embassyStateColor(
                  context,
                  link.hasPending ? link.pending : link.state,
                ),
              ),
              if (link.agreedTerms != null)
                LinkTermsSummary(
                  link.agreedTerms!,
                  remaining: link.remaining,
                  nextAt: link.nextAt,
                ),
              if (link.pendingTerms != null)
                LinkTermsSummary(link.pendingTerms!),
              if (link.version > 0)
                Text('v${link.version}', style: context.type.monoMicro),
            ],
          ),
          if (tools.isNotEmpty) ...[
            const Gap(AppSpacing.x4),
            Text(
              tools.join(', '),
              style: context.type.monoSmall,
            ),
          ],
          if (visibleActions.isNotEmpty && onAction != null) ...[
            const Gap(AppSpacing.x8),
            Wrap(
              spacing: AppSpacing.x8,
              runSpacing: AppSpacing.x8,
              children: [
                for (final a in visibleActions)
                  if (a == LinkAction.accept || a == LinkAction.acceptCounter)
                    PrimaryButton(
                      label: nodeLinkActionLabel(context, a),
                      isLoading: busy,
                      onPressed: busy ? null : () => onAction!(a),
                    )
                  else if (a == LinkAction.reject || a == LinkAction.revoke)
                    DestructiveButton(
                      label: nodeLinkActionLabel(context, a),
                      isLoading: busy,
                      onPressed: busy ? null : () => onAction!(a),
                    )
                  else
                    SecondaryButton(
                      label: nodeLinkActionLabel(context, a),
                      isLoading: busy,
                      onPressed: busy ? null : () => onAction!(a),
                    ),
              ],
            ),
          ],
        ],
      ),
    );
  }
}

/// Dialog for entering a `<toolset>/<tool>` scope list on counter/grant/accept.
class NodeLinkScopeDialog extends StatefulWidget {
  const NodeLinkScopeDialog({
    super.key,
    required this.link,
    required this.action,
  });

  final EmbassyLink link;
  final LinkAction action;

  @override
  State<NodeLinkScopeDialog> createState() => _NodeLinkScopeDialogState();
}

class _NodeLinkScopeDialogState extends State<NodeLinkScopeDialog> {
  late final TextEditingController _tools = TextEditingController(
    text: (widget.action == LinkAction.grant
            ? (widget.link.grantTools ?? const <String>[])
            : (widget.link.pendingTools ??
                widget.link.agreedTools ??
                const <String>[]))
        .join('\n'),
  );
  String? _error;
  late String _kind = missingScopeKinds(widget.link).first;

  @override
  void dispose() {
    _tools.dispose();
    super.dispose();
  }

  final _editor = GlobalKey<LinkTermsEditorState>();
  bool get _allowEmpty =>
      widget.action == LinkAction.grant ||
      widget.action == LinkAction.accept ||
      widget.action == LinkAction.acceptCounter;

  void _submit() {
    final parsed = parseScopeList(_tools.text, allowEmpty: _allowEmpty);
    final issue = scopeIssueText(context, parsed);
    if (issue != null) {
      setState(() => _error = issue);
      return;
    }
    if (_editor.currentState?.validate() == false) return;
    Navigator.of(context).pop(
      (
        terms: widget.action == LinkAction.counter
            ? _editor.currentState?.terms
            : widget.link.pendingTerms,
        tools: parsed.tools,
        kind: widget.action == LinkAction.attachScope ? _kind : ''
      ),
    );
  }

  @override
  Widget build(BuildContext context) {
    final l = context.l10n;
    return AppDialog(
      title: nodeLinkActionLabel(context, widget.action),
      content: Column(
        mainAxisSize: MainAxisSize.min,
        crossAxisAlignment: CrossAxisAlignment.stretch,
        children: [
          Text(
            peerLabel(widget.link.peerName, widget.link.peer),
            style: context.type.small,
          ),
          const Gap(AppSpacing.x12),
          if (widget.link.pendingTerms != null) ...[
            LinkTermsSummary(widget.link.pendingTerms!),
            SelectableText(
              widget.link.pendingScopeHash,
              style: context.type.monoSmall,
            ),
            if (widget.action == LinkAction.counter)
              LinkTermsEditor(
                key: _editor,
                initial: widget.link.pendingTerms,
                required: true,
              ),
          ],
          if (widget.action == LinkAction.attachScope) ...[
            EmbassyDropdown<String>(
              label: l.embassyScopeKindLabel,
              value: _kind,
              items: missingScopeKinds(widget.link),
              itemLabel: (k) => switch (k) {
                'agreed' => l.embassyScopeKindAgreed,
                'grant' => l.embassyScopeKindGrant,
                _ => l.embassyScopeKindPending
              },
              onChanged: (v) {
                if (v != null) {
                  setState(() {
                    _kind = v;
                    _tools.clear();
                  });
                }
              },
            ),
            SelectableText(
              switch (_kind) {
                'agreed' => widget.link.agreedScopeHash,
                'grant' => widget.link.grantScopeHash,
                _ => widget.link.pendingScopeHash
              },
              style: context.type.monoSmall,
            ),
            InlineNote(l.embassyScopeExactHint, tone: NoteTone.info),
          ],
          EmbassyScopeField(
            controller: _tools,
            errorText: _error,
          ),
        ],
      ),
      actions: [
        DialogAction(
          label: l.commonCancel,
          onPressed: () => Navigator.of(context).pop(),
        ),
        DialogAction(
          label: nodeLinkActionLabel(context, widget.action),
          isPrimary: true,
          onPressed: _submit,
        ),
      ],
    );
  }
}

/// One remote job row (outbound or inbound) with expandable result/error detail.
class NodeJobRow extends StatelessWidget {
  const NodeJobRow({
    super.key,
    required this.job,
    required this.expanded,
    required this.onToggle,
    this.onCancel,
    this.loading = false,
    this.detailLoaded = false,
  });

  final EmbassyJob job;
  final bool expanded;
  final VoidCallback onToggle;
  final VoidCallback? onCancel;
  final bool loading, detailLoaded;

  @override
  Widget build(BuildContext context) {
    final l = context.l10n;
    final c = context.colors;
    final j = job;
    final dir =
        j.direction == 'in' ? l.embassyLjDirectionIn : l.embassyLjDirectionOut;
    final meta = [
      dir,
      if (j.peer.isNotEmpty) peerLabel(j.peerName, j.peer),
      if (j.jobId.isNotEmpty) '#${j.jobId}',
      if (j.createdAt != null) nodeDate(context, j.createdAt),
    ].join(' · ');

    return Column(
      crossAxisAlignment: CrossAxisAlignment.stretch,
      children: [
        ListRow(
          adaptiveTrailing: true,
          title: j.tool.isNotEmpty ? j.tool : '#${j.id}',
          subtitle: meta,
          trailing: FittedBox(
            fit: BoxFit.scaleDown,
            child: StatusPill(
              label: jobStateLabel(context, j.state),
              color: embassyStateColor(context, j.state),
              pulse: !j.isTerminal && !j.isWaitingApproval,
            ),
          ),
          onTap: onToggle,
        ),
        if (expanded)
          Container(
            padding: const EdgeInsets.all(AppSpacing.x12),
            decoration: BoxDecoration(
              color: c.surface,
              border: Border(bottom: BorderSide(color: c.hairline)),
            ),
            child: Column(
              crossAxisAlignment: CrossAxisAlignment.stretch,
              children: [
                KeyValueList(
                  adaptive: true,
                  rows: [
                    if (j.jobId.isNotEmpty) (l.embassyLjSignJob, Text(j.jobId)),
                    if (j.peer.isNotEmpty)
                      (
                        l.embassyLjSignPeer,
                        SelectableText(j.peer, style: context.type.monoSmall),
                      ),
                    if (j.reasonCode > 0)
                      (
                        l.embassyLjSignReasonCode,
                        Text(reasonCodeLabel(context, j.reasonCode)),
                      ),
                    if (j.decidedBy.isNotEmpty)
                      (
                        l.embassyAppDecisionByLabel,
                        SelectableText(
                          j.decidedBy,
                          style: context.type.monoSmall,
                        ),
                      ),
                    if (j.createTxHash.isNotEmpty)
                      (
                        l.embassyAgrTx,
                        SelectableText(
                          j.createTxHash,
                          style: context.type.monoSmall,
                        ),
                      ),
                  ],
                ),
                if (j.error.isNotEmpty) ...[
                  const Gap(AppSpacing.x8),
                  InlineNote(j.error, tone: NoteTone.error),
                ],
                if (loading)
                  Text(l.embassyResultLoading)
                else if (detailLoaded &&
                    j.direction == 'out' &&
                    j.state == 'completed')
                  Text(
                    j.result == null
                        ? l.embassyResultShredded
                        : j.result!.ok
                            ? l.embassyResultOk
                            : l.embassyResultFailed(j.result!.error),
                  ),
                if (onCancel != null)
                  Align(
                    alignment: Alignment.centerLeft,
                    child: DestructiveButton(
                      label: l.embassyCancelJob,
                      onPressed: onCancel,
                    ),
                  ),
                if (j.result?.output != null) ...[
                  const Gap(AppSpacing.x8),
                  NodeExpandableSection(
                    label: l.embassyJobResults,
                    initiallyOpen: false,
                    child: SelectableText(
                      prettyJson(j.result!.output),
                      style: context.type.monoSmall,
                    ),
                  ),
                ],
              ],
            ),
          ),
      ],
    );
  }
}

/// One inbound `waiting_approval` job row for Officer EIP-712 signing (`K-14`).
class NodeJobInboxRow extends StatelessWidget {
  const NodeJobInboxRow({
    super.key,
    required this.job,
    required this.isOfficer,
    this.busy = false,
    this.onApprove,
    this.onReject,
  });

  final EmbassyJob job;
  final bool isOfficer;
  final bool busy;
  final VoidCallback? onApprove;
  final VoidCallback? onReject;

  @override
  Widget build(BuildContext context) {
    final l = context.l10n;
    final c = context.colors;
    final j = job;
    final toolName = (j.call?.tool.isNotEmpty ?? false) ? j.call!.tool : j.tool;

    return ListRow(
      adaptiveTrailing: true,
      child: Column(
        crossAxisAlignment: CrossAxisAlignment.stretch,
        children: [
          Wrap(
            spacing: AppSpacing.x8,
            runSpacing: AppSpacing.x6,
            crossAxisAlignment: WrapCrossAlignment.center,
            children: [
              Text(
                toolName.isNotEmpty ? toolName : '#${j.id}',
                style: context.type.body.copyWith(fontWeight: FontWeight.w600),
              ),
              StatusPill(
                label: jobStateLabel(context, j.state),
                color: embassyStateColor(context, j.state),
              ),
              if (j.jobId.isNotEmpty)
                Text('#${j.jobId}', style: context.type.monoMicro),
            ],
          ),
          const Gap(AppSpacing.x4),
          Text(
            peerLabel(j.peerName, j.peer),
            style: context.type.small,
          ),
          if (j.call != null && j.call!.args.isNotEmpty) ...[
            const Gap(AppSpacing.x8),
            Container(
              padding: const EdgeInsets.all(AppSpacing.x8),
              decoration: BoxDecoration(
                color: c.surface,
                border: Border.all(color: c.hairline),
                borderRadius: BorderRadius.circular(AppRadius.sm),
              ),
              child: SelectableText(
                prettyJson(j.call!.args),
                style: context.type.monoSmall,
              ),
            ),
          ],
          const Gap(AppSpacing.x8),
          if (isOfficer)
            Wrap(
              spacing: AppSpacing.x8,
              runSpacing: AppSpacing.x8,
              children: [
                PrimaryButton(
                  label: l.embassyApprove,
                  icon: LineIconGlyph.check,
                  isLoading: busy,
                  onPressed: busy ? null : onApprove,
                ),
                DestructiveButton(
                  label: l.embassyReject,
                  icon: LineIconGlyph.close,
                  isLoading: busy,
                  onPressed: busy ? null : onReject,
                ),
              ],
            )
          else
            InlineNote(l.embassyLjOfficerOnlyDecide, tone: NoteTone.info),
        ],
      ),
    );
  }
}

/// Officer note + optional reject reason code dialog before EIP-712 signing.
class NodeJobDecisionDialog extends StatefulWidget {
  const NodeJobDecisionDialog({
    super.key,
    required this.job,
    required this.approve,
  });

  final EmbassyJob job;
  final bool approve;

  @override
  State<NodeJobDecisionDialog> createState() => _NodeJobDecisionDialogState();
}

class _NodeJobDecisionDialogState extends State<NodeJobDecisionDialog> {
  final _note = TextEditingController();
  int _reasonCode = defaultRejectReason;

  @override
  void dispose() {
    _note.dispose();
    super.dispose();
  }

  @override
  Widget build(BuildContext context) {
    final l = context.l10n;
    final toolName = (widget.job.call?.tool.isNotEmpty ?? false)
        ? widget.job.call!.tool
        : widget.job.tool;
    return AppDialog(
      title:
          widget.approve ? l.embassyLjApproveAction : l.embassyLjRejectAction,
      content: Column(
        mainAxisSize: MainAxisSize.min,
        crossAxisAlignment: CrossAxisAlignment.stretch,
        children: [
          Text(
            '$toolName · ${peerLabel(widget.job.peerName, widget.job.peer)}',
            style: context.type.small,
          ),
          if (!widget.approve) ...[
            const Gap(AppSpacing.x12),
            EmbassyDropdown<int>(
              label: l.embassyLjSignReasonCode,
              value: _reasonCode,
              items: rejectReasonCodes,
              itemLabel: (code) => '$code · ${reasonCodeLabel(context, code)}',
              onChanged: (v) {
                if (v != null) setState(() => _reasonCode = v);
              },
            ),
          ],
          const Gap(AppSpacing.x12),
          AppTextField(
            controller: _note,
            label: l.embassyLjSignNote,
            maxLines: 3,
            minLines: 1,
          ),
        ],
      ),
      actions: [
        DialogAction(
          label: l.commonCancel,
          onPressed: () => Navigator.of(context).pop(),
        ),
        DialogAction(
          label: widget.approve ? l.embassyApprove : l.embassyReject,
          isPrimary: true,
          isDestructive: !widget.approve,
          onPressed: () => Navigator.of(context).pop(
            (
              reasonCode: widget.approve ? 0 : _reasonCode,
              note: _note.text.trim(),
            ),
          ),
        ),
      ],
    );
  }
}

/// Two-step Officer EIP-712 `JobDecision` signing flow (`F-UI-16 Adım 2`,
/// `K-14`, `officer_decision.go`):
/// 1. Request `JobDecision` EIP-712 challenge from `POST /api/v1/jobs/{id}/decision`.
/// 2. Verify all 7 fields & local digest via [verifyJobDecisionChallenge].
/// 3. Show `SignSummarySheet`, sign with `eth_signTypedData_v4`, and submit.
Future<NodeJobDecisionStep?> runNodeJobDecision(
  BuildContext context, {
  required EmbassyJob job,
  required bool approve,
  int reasonCode = 0,
  String note = '',
  required ValueChanged<NodeError> onError,
}) async {
  final scope = NodeScope.of(context);
  final api = scope.session.api;
  final generation = scope.session.chatGeneration;
  final cleanNote = normalizeApprovalReason(note);
  final effectiveReason =
      approve ? 0 : (reasonCode > 0 ? reasonCode : defaultRejectReason);

  final step = await api.decideJob(
    job.id,
    approve: approve,
    reasonCode: effectiveReason,
    note: cleanNote,
  );
  if (!step.ok) {
    onError(step.error!);
    return null;
  }
  final data = step.data!;
  if (!data.needsSignature) return data;

  final ch = data.challenge!;
  final td = ch.typedData;
  if (td == null) {
    onError(const NodeError(status: 200, code: NodeApi.badResponse));
    return null;
  }
  if (!verifyJobDecisionChallenge(
    job: job,
    challenge: ch,
    approve: approve,
    reasonCode: effectiveReason,
    note: cleanNote,
  )) {
    onError(const NodeError(status: 0, code: NodeLocalError.digestMismatch));
    return null;
  }
  if (!context.mounted || generation != scope.session.chatGeneration) {
    return null;
  }
  final l = context.l10n;
  final toolName =
      (job.call?.tool.isNotEmpty ?? false) ? job.call!.tool : job.tool;
  final sig = await signNodeTypedData(
    context,
    data: td,
    wallet: scope.session.wallet,
    signer: scope.session.address,
    summary: [
      (
        l.embassyAgrSignDecision,
        approve ? l.embassyLjApproveAction : l.embassyLjRejectAction,
      ),
      if (job.jobId.isNotEmpty) (l.embassyLjSignJob, job.jobId),
      if (toolName.isNotEmpty) (l.embassyLjSignTool, toolName),
      if (job.peer.isNotEmpty)
        (l.embassyLjSignPeer, peerLabel(job.peerName, job.peer)),
      if (!approve)
        (
          l.embassyLjSignReasonCode,
          '$effectiveReason · ${reasonCodeLabel(context, effectiveReason)}',
        ),
      if (cleanNote.isNotEmpty) (l.embassyLjSignNote, cleanNote),
    ],
  );
  if (sig == null ||
      !context.mounted ||
      generation != scope.session.chatGeneration) {
    return null;
  }

  final done = await api.decideJob(
    job.id,
    approve: approve,
    reasonCode: effectiveReason,
    note: cleanNote,
    signature: sig,
    deadline: ch.deadline,
  );
  if (!done.ok) {
    onError(done.error!);
    return null;
  }
  return done.data;
}
