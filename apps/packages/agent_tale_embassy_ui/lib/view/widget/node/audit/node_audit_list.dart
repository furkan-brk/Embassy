// Audit Trail UI widgets (F-UI-05, F-UI-15, SDD Fig 23):
// - Compact cursor-paged audit entry list with tamper idx highlighting
// - Entry detail sheet (all fields, payload refs, and prev_hash -> entry_hash)
// - Integrity verification result banner (including firstBrokenIdx & chain head)
// - Signed export summary (manifest range, head_hash, SHA-256, Ed25519 sig).
import 'package:agent_tale_core/agent_tale_core.dart';
import 'package:flutter/material.dart';
import 'package:flutter/services.dart';
import 'package:intl/intl.dart';

import '../../../../model/node/node_models.dart';
import '../../../../model/node/node_ops_models.dart';
import '../common/node_design.dart';
import '../jobs/node_run_widgets.dart';
import '../shell/node_role_labels.dart';

String _formatAuditTime(BuildContext context, DateTime? t) => t == null
    ? ''
    : DateFormat.yMd(context.l10n.localeName).add_jms().format(t.toLocal());

/// Readable name of an audit event such as `RUN_STARTED`.
String nodeAuditLabel(AppLocalizations l, String event) => switch (event) {
      'LOGIN' => l.embassyAuditLogin,
      'LOGIN_FAILED' => l.embassyAuditLoginFailed,
      'LOGIN_DENIED' => l.embassyAuditLoginDenied,
      'ACCESS_DENIED' => l.embassyAuditAccessDenied,
      'HEALTH_ALERT' => l.embassyAuditHealthAlert,
      'AUDIT_VIEWED' => l.embassyAuditViewed,
      'EXPORT_CREATED' => l.embassyAuditCreated,
      'REPORT_APPROVED' => l.embassyAuditApproved,
      'REPORT_REJECTED' => l.embassyAuditRejected,
      'INTEGRITY_VERIFIED' => l.embassyAuditVerified,
      'INTEGRITY_FAILURE' => l.embassyAuditFailed,
      'NODE_REGISTERED' => l.embassyEventNodeRegistered,
      'NODE_UPDATED' => l.embassyEventNodeUpdated,
      'NODE_SETTINGS_UPDATED' => l.embassyEventNodeSettingsUpdated,
      'NODE_SHUTDOWN' => l.embassyEventNodeShutdown,
      'OFFICER_CHANGE_PROPOSED' => l.embassyEventOfficerChangeProposed,
      'OFFICER_CHANGE_SUBMITTED' => l.embassyEventOfficerChangeSubmitted,
      'OFFICER_PROPOSAL_CANCELLED' => l.embassyEventOfficerProposalCancelled,
      'OFFICER_SET' => l.embassyEventOfficerSet,
      'NODE_FREEZE_SUBMITTED' => l.embassyEventNodeFreezeSubmitted,
      'NODE_FROZEN' => l.embassyEventNodeFrozen,
      'VAULT_UNLOCKED' => l.embassyEventVaultUnlocked,
      'RUN_STARTED' => l.embassyEventRunStarted,
      'RUN_TURN' => l.embassyEventRunTurn,
      'RUN_SKIPPED' => l.embassyEventRunSkipped,
      'RUN_FINISHED' || 'RUN_COMPLETED' => l.embassyEventRunFinished,
      'RUN_FAILED' => l.embassyEventRunFailed,
      'REPORT_VALIDATED' => l.embassyEventReportValidated,
      'VALIDATION_FAILED' => l.embassyEventValidationFailed,
      'REPORT_PENDING' => l.embassyEventReportPending,
      'APPROVAL_REMINDER' => l.embassyEventApprovalReminder,
      'REPORT_VOIDED' => l.embassyEventReportVoided,
      'REPORT_ANCHORED' => l.embassyEventReportAnchored,
      'DELIVERY_ATTEMPT' => l.embassyEventDeliveryAttempt,
      'REPORT_DELIVERED' => l.embassyEventReportDelivered,
      'DELIVERY_BLOCKED' => l.embassyEventDeliveryBlocked,
      'DELIVERY_DEAD' => l.embassyEventDeliveryDead,
      'DELIVERY_RETRY_SCHEDULED' => l.embassyEventDeliveryRetryScheduled,
      'OUTBOX_RETRIED' => l.embassyEventOutboxRetried,
      'REPORT_VERIFIED' => l.embassyEventReportVerified,
      'REPORT_DISPUTED' => l.embassyEventReportDisputed,
      'REPORT_SCHEMA_VIOLATION' => l.embassyEventReportSchemaViolation,
      'AGREEMENT_PROPOSED' => l.embassyEventAgreementProposed,
      'AGREEMENT_ACCEPTED' => l.embassyEventAgreementAccepted,
      'AGREEMENT_REJECTED' => l.embassyEventAgreementRejected,
      'AGREEMENT_CANCELLED' => l.embassyEventAgreementCancelled,
      'AGREEMENT_EXPIRED' => l.embassyEventAgreementExpired,
      'AGREEMENT_ACTIVATED' => l.embassyEventAgreementActivated,
      'AGREEMENT_STATE_CHANGED' => l.embassyEventAgreementStateChanged,
      'AGREEMENT_SUSPENDED' => l.embassyEventAgreementSuspended,
      'AGREEMENT_RESUMED' => l.embassyEventAgreementResumed,
      'AGREEMENT_TERMS_MISMATCH' => l.embassyEventAgreementTermsMismatch,
      'AGREEMENT_CHANGE_REQUESTED' => l.embassyEventAgreementChangeRequested,
      'PEER_PAIR_EXPIRED' => l.embassyEventPeerPairExpired,
      'PEER_PAIRED' => l.embassyEventPeerPaired,
      'PEER_REJECTED' => l.embassyEventPeerRejected,
      'PEER_REVOKED' => l.embassyEventPeerRevoked,
      'PEER_MESSAGE_DELIVERED' => l.embassyEventPeerMessageDelivered,
      'LINK_PROPOSED' => l.embassyEventLinkProposed,
      'LINK_COUNTERED' => l.embassyEventLinkCountered,
      'LINK_REJECTED' => l.embassyEventLinkRejected,
      'LINK_ACTIVATED' => l.embassyEventLinkActivated,
      'LINK_GRANT_SET' => l.embassyEventLinkGrantSet,
      'LINK_REVOKED' => l.embassyEventLinkRevoked,
      'JOB_CREATED' => l.embassyEventJobCreated,
      'JOB_ACCEPTED' => l.embassyEventJobAccepted,
      'JOB_REJECTED' => l.embassyEventJobRejected,
      'JOB_COMPLETED' => l.embassyEventJobCompleted,
      'STATUS_MESSAGE_SENT' => l.embassyEventStatusMessageSent,
      'AGENT_BOUND' => l.embassyEventAgentBound,
      'AGENT_UNBOUND' => l.embassyEventAgentUnbound,
      'AGREEMENT_CANCEL_REQUESTED' => l.embassyEventAgreementCancelRequested,
      'AGREEMENT_LORE_SET' => l.embassyEventAgreementLoreSet,
      'AGREEMENT_RECEIVED' => l.embassyEventAgreementReceived,
      'AGREEMENT_WITHDRAWN' => l.embassyEventAgreementWithdrawn,
      'ASSISTANT_PREVIEW' => l.embassyEventAssistantPreview,
      'BACKUP_CREATED' => l.embassyEventBackupCreated,
      'BLOB_EXPIRED' => l.embassyEventBlobExpired,
      'DUNGEON_MASTER_TURN' => l.embassyEventDungeonMasterTurn,
      'JOB_CANCEL_REQUESTED' => l.embassyEventJobCancelRequested,
      'JOB_STATUS_CHANGED' => l.embassyEventJobStatusChanged,
      'LINK_SCOPE_ATTACHED' => l.embassyEventLinkScopeAttached,
      'NODE_ROTATION_CONFIRMED' => l.embassyEventNodeRotationConfirmed,
      'NODE_ROTATION_SUBMITTED' => l.embassyEventNodeRotationSubmitted,
      'PEER_MESSAGE_REFUSED' => l.embassyEventPeerMessageRefused,
      'PEER_PAIR_REQUESTED' => l.embassyEventPeerPairRequested,
      'POLICY_DELETED' => l.embassyEventPolicyDeleted,
      'POLICY_UPDATED' => l.embassyEventPolicyUpdated,
      'REPORT_ANCHOR_FAILED' => l.embassyEventReportAnchorFailed,
      'REPORT_ANCHOR_SUBMITTED' => l.embassyEventReportAnchorSubmitted,
      'REPORT_DOWNLOADED' => l.embassyEventReportDownloaded,
      'REPORT_LORE_INDEX_FAILED' => l.embassyEventReportLoreIndexFailed,
      'REPORT_LORE_INDEXED' => l.embassyEventReportLoreIndexed,
      'REPORT_LORE_REMOVED' => l.embassyEventReportLoreRemoved,
      'REPORT_PREVIEWED' => l.embassyEventReportPreviewed,
      'REPORT_RECEIPT_CONFIRMED' => l.embassyEventReportReceiptConfirmed,
      'REPORT_RECEIVED' => l.embassyEventReportReceived,
      'SERVICE_AUTH_SET' => l.embassyEventServiceAuthSet,
      'TAMPER_DETECTED' => l.embassyEventTamperDetected,
      'TEMPLATE_CREATED' => l.embassyEventTemplateCreated,
      'TEMPLATE_WORKSPACE' => l.embassyEventTemplateWorkspace,
      'TOOL_CALLED' => l.embassyEventToolCalled,
      'TOOL_CLASSIFIED' => l.embassyEventToolClassified,
      'TOOL_TESTED' => l.embassyEventToolTested,
      'TOOLS_IMPORTED' => l.embassyEventToolsImported,
      'TOOLS_RESYNC_PENDING' => l.embassyEventToolsResyncPending,
      'TOOLS_RESYNCED' => l.embassyEventToolsResynced,
      _ => event,
    };

/// Readable name of a live node event.
String nodeEventLabel(BuildContext context, NodeEvent e) {
  final l = context.l10n;
  return switch (e.type) {
    'delivery.acked' => l.embassyEventReportDelivered,
    'inbound.verified' => l.embassyEventReportVerified,
    'inbound.disputed' => l.embassyEventReportDisputed,
    'agreement.status' => l.embassyEventAgreementStateChanged,
    'peer.status' => context.l10n.embassyAuditListPeerStatusChanged,
    'link.status' => context.l10n.embassyAuditListToolLinkChanged,
    'job.status' => context.l10n.embassyEventJobStatusChanged,
    'node.governance' => l.embassyEventOfficerSet,
    'audit.integrity' => l.embassyAuditFailed,
    _ when nodeRunLiveEventLabel(context, e) != e.type =>
      nodeRunLiveEventLabel(context, e),
    _ => nodeAuditLabel(l, e.type.toUpperCase().replaceAll('.', '_')),
  };
}

/// Minimal icon-only directional sort toggle (`↓↑`) shared by the Dashboard
/// recent activity section and the Audit records section.
///
/// The active direction arrow is highlighted in the theme primary color while
/// the opposite arrow stays muted; tapping flips newest-first <-> oldest-first.
class NodeSortOrderToggle extends StatelessWidget {
  const NodeSortOrderToggle({
    super.key,
    required this.newestFirst,
    required this.onToggle,
    this.enabled = true,
  });

  static const Key toggleKey = ValueKey('node-audit-sort-toggle');

  final bool newestFirst;
  final VoidCallback? onToggle;
  final bool enabled;

  @override
  Widget build(BuildContext context) {
    final c = context.colors;
    final label = newestFirst
        ? context.l10n.embassyUiSortNewest
        : context.l10n.embassyUiSortOldest;
    final active = enabled ? c.primary : c.textM.withValues(alpha: 0.45);
    final muted = c.textM.withValues(alpha: enabled ? 0.36 : 0.2);

    return Tooltip(
      message: label,
      child: Semantics(
        button: true,
        enabled: enabled && onToggle != null,
        label: label,
        child: Material(
          color: AppColors.transparent,
          shape: RoundedRectangleBorder(
            borderRadius: BorderRadius.circular(AppRadius.sm),
          ),
          clipBehavior: Clip.antiAlias,
          child: InkWell(
            onTap: enabled ? onToggle : null,
            hoverColor: c.primary.withValues(alpha: 0.08),
            focusColor: c.primary.withValues(alpha: 0.12),
            child: Padding(
              padding: const EdgeInsets.symmetric(
                horizontal: AppSpacing.x6,
                vertical: AppSpacing.x4,
              ),
              child: Row(
                mainAxisSize: MainAxisSize.min,
                children: [
                  LineIcon(
                    LineIconGlyph.arrowDown,
                    size: 14,
                    color: newestFirst ? active : muted,
                  ),
                  LineIcon(
                    LineIconGlyph.arrowUp,
                    size: 14,
                    color: newestFirst ? muted : active,
                  ),
                ],
              ),
            ),
          ),
        ),
      ),
    );
  }
}

/// Show a readable summary. The original event and refs stay in the detail sheet.
/// When [onSelect] is provided, tapping any row opens its full hash-chain detail.
/// When [brokenIdx] matches an entry's idx, it is flagged with a tamper badge.
class NodeAuditList extends StatelessWidget {
  const NodeAuditList({
    super.key,
    required this.entries,
    this.onSelect,
    this.brokenIdx,
    this.sliver = false,
  });

  final List<NodeAuditEntry> entries;
  final ValueChanged<NodeAuditEntry>? onSelect;
  final int? brokenIdx;

  /// The dashboard embeds a short preview. The audit trail can span many pages.
  final bool sliver;

  @override
  Widget build(BuildContext context) {
    if (sliver) {
      return SliverList.builder(
        itemCount: entries.length,
        itemBuilder: (context, i) => _row(context, entries[i]),
      );
    }
    return Column(children: [for (final e in entries) _row(context, e)]);
  }

  Widget _row(BuildContext context, NodeAuditEntry e) {
    final l = context.l10n;
    final c = context.colors;
    final entryNumber = '#${e.idx}';
    final index = Text(
      entryNumber,
      semanticsLabel: l.embassyAuditDetailTitle(e.idx),
      style: context.type.monoSmall,
    );
    return ListRow(
      key: e.idx > 0 ? ValueKey(e.idx) : null,
      title:
          e.eventType == 'HEALTH_ALERT' && e.refs['alarm_state'] == 'resolved'
              ? l.embassyAuditHealthResolved
              : nodeAuditLabel(l, e.eventType),
      subtitle: [
        _formatAuditTime(context, e.ts),
        // Node services sign as a name (`health-monitor`), not an address.
        if (e.actor.startsWith('0x'))
          shortAddress(e.actor)
        else if (e.actor.isNotEmpty)
          e.actor,
      ].join(' · '),
      trailing: brokenIdx != null && e.idx == brokenIdx
          ? FittedBox(
              fit: BoxFit.scaleDown,
              child: Row(
                mainAxisSize: MainAxisSize.min,
                children: [
                  NodeStatusLabel(
                    label: l.embassyAuditBrokenBadge,
                    color: c.error,
                    icon: LineIconGlyph.alertCircle,
                  ),
                  const Gap(AppSpacing.x6),
                  index,
                ],
              ),
            )
          : index,
      onTap: onSelect != null ? () => onSelect!(e) : null,
    );
  }
}

/// Opens a centered web modal showing an entry's full fields and hash chain.
Future<void> showNodeAuditEntrySheet(
  BuildContext context,
  NodeAuditEntry entry, {
  bool isBroken = false,
  NodeAuditEntry? previous,
}) =>
    showNodeModalDialog<void>(
      context,
      title: context.l10n.embassyAuditDetailTitle(entry.idx),
      maxWidth: 620,
      actionsBuilder: (ctx) => [
        SecondaryButton(
          label: ctx.l10n.commonClose,
          size: AppButtonSize.compact,
          onPressed: () => Navigator.of(ctx).pop(),
        ),
      ],
      builder: (_) => NodeAuditEntryDetail(
        entry: entry,
        isBroken: isBroken,
        previous: previous,
      ),
    );

/// Full audit entry inspection view: metadata, payload refs, and hash chain.
class NodeAuditEntryDetail extends StatelessWidget {
  const NodeAuditEntryDetail({
    super.key,
    required this.entry,
    this.isBroken = false,
    this.previous,
  });

  final NodeAuditEntry entry;
  final bool isBroken;

  /// The entry before a broken one; its hash is shown next to the one [entry]
  /// recorded.
  final NodeAuditEntry? previous;

  Widget _comparison(BuildContext context, NodeAuditEntry before) {
    final l = context.l10n;
    final c = context.colors;
    final holds = before.entryHash == entry.prevHash;
    Widget side(String label, String hash) => Column(
          crossAxisAlignment: CrossAxisAlignment.start,
          children: [
            Text(label, style: context.type.small),
            const Gap(AppSpacing.x4),
            SelectableText(
              hash,
              style: context.type.mono.copyWith(
                color: holds ? c.textH : c.error,
              ),
            ),
          ],
        );
    final own = side(l.embassyAuditPrevOwnHash(before.idx), before.entryHash);
    final written = side(
      l.embassyAuditPrevExpected(entry.idx),
      entry.prevHash,
    );
    return Column(
      crossAxisAlignment: CrossAxisAlignment.stretch,
      children: [
        // One above the other, so the digits line up.
        own,
        const Gap(AppSpacing.x12),
        written,
        const Gap(AppSpacing.x12),
        Text(
          holds ? l.embassyAuditLinkHolds : l.embassyAuditLinkBroken,
          style: context.type.body,
        ),
        const Gap(AppSpacing.x20),
      ],
    );
  }

  @override
  Widget build(BuildContext context) {
    final l = context.l10n;
    final e = entry;
    return Column(
      crossAxisAlignment: CrossAxisAlignment.stretch,
      children: [
        if (isBroken) ...[
          InlineNote(l.embassyAuditDetailBrokenWarning, tone: NoteTone.error),
          const Gap(AppSpacing.x12),
          if (previous != null) _comparison(context, previous!),
        ],
        KeyValueList(
          adaptive: true,
          rows: [
            (l.embassyAuditDetailEvent, Text(e.eventType)),
            (
              l.embassyAuditDetailTimestamp,
              Text(_formatAuditTime(context, e.ts))
            ),
            if (e.actor.isNotEmpty)
              (
                l.embassyAuditDetailActor,
                SelectableText(e.actor, style: context.type.monoSmall),
              ),
          ],
        ),
        ModuleSection(
          label: l.embassyAuditDetailRefsSection,
          child: e.refs.isEmpty
              ? Text(l.embassyAuditDetailNoRefs, style: context.type.small)
              : KeyValueList(
                  adaptive: true,
                  rows: [
                    for (final kv in e.refs.entries)
                      (
                        kv.key,
                        SelectableText(kv.value, style: context.type.monoSmall),
                      ),
                  ],
                ),
        ),
        ModuleSection(
          label: l.embassyAuditDetailChainSection,
          child: KeyValueList(
            adaptive: true,
            rows: [
              (
                l.embassyAuditDetailPrevHash,
                e.isGenesis
                    ? Text(l.embassyAuditDetailGenesis)
                    : SelectableText(
                        e.prevHash,
                        style: context.type.monoSmall,
                      ),
              ),
              (
                l.embassyAuditDetailEntryHash,
                SelectableText(
                  e.entryHash.isEmpty ? '—' : e.entryHash,
                  style: context.type.monoSmall,
                ),
              ),
            ],
          ),
        ),
      ],
    );
  }
}

/// Renders the outcome of `POST /api/v1/audit/verify`, including the exact
/// `firstBrokenIdx` on tampering and any on-chain audit head cross-check.
class NodeAuditVerifyBanner extends StatelessWidget {
  const NodeAuditVerifyBanner({
    super.key,
    required this.result,
    this.onOpenBroken,
    this.opening = false,
  });
  final NodeAuditVerifyResult result;

  /// Opens the first broken entry, which may be on a page not loaded yet.
  final VoidCallback? onOpenBroken;
  final bool opening;

  @override
  Widget build(BuildContext context) {
    final l = context.l10n;
    final r = result;
    final chain = r.chain;

    final primaryText = r.valid
        ? l.embassyAuditVerifyOk(r.checkedCount)
        : (r.firstBrokenIdx != null
            ? l.embassyAuditVerifyBroken(r.firstBrokenIdx!, r.checkedCount)
            : l.embassyAuditVerifyFailedGeneric(r.checkedCount));

    return Semantics(
      liveRegion: true,
      container: true,
      child: Column(
        crossAxisAlignment: CrossAxisAlignment.stretch,
        children: [
          Row(
            crossAxisAlignment: CrossAxisAlignment.start,
            children: [
              LineIcon(
                r.valid ? LineIconGlyph.checkCircle : LineIconGlyph.alertCircle,
                color: r.valid ? context.colors.success : context.colors.error,
              ),
              const Gap(AppSpacing.x12),
              Expanded(
                child: Text(
                  primaryText,
                  style: context.type.h3.copyWith(
                    color: r.valid ? null : context.colors.error,
                  ),
                ),
              ),
            ],
          ),
          if (r.firstBrokenIdx != null && onOpenBroken != null) ...[
            const Gap(AppSpacing.x12),
            Align(
              alignment: Alignment.centerLeft,
              child: PrimaryButton(
                label: l.embassyAuditGoBroken,
                isLoading: opening,
                onPressed: opening ? null : onOpenBroken,
              ),
            ),
          ],
          if (chain != null) ...[
            const Gap(AppSpacing.x8),
            if (chain.error.isNotEmpty)
              InlineNote(l.embassyChainUnavailable, tone: NoteTone.warn)
            else if (chain.notAnchored)
              InlineNote(l.embassyAuditChainNotAnchored, tone: NoteTone.info)
            else if (chain.match)
              InlineNote(
                l.embassyAuditChainMatch(
                  chain.anchorIdx,
                  shortAddress(chain.chainHead),
                ),
                tone: NoteTone.ok,
              )
            else
              InlineNote(
                l.embassyAuditChainMismatch(
                  shortAddress(chain.chainHead),
                  chain.anchorIdx,
                  shortAddress(chain.anchorHead),
                ),
                tone: NoteTone.error,
              ),
          ],
          if (r.events case final events?) ...[
            const Gap(AppSpacing.x8),
            if (!events.match && events.firstMismatch != null)
              InlineNote(
                l.embassyAuditEventsMismatch(
                  events.firstMismatch!.chainEvent,
                  events.firstMismatch!.detail,
                ),
                tone: NoteTone.error,
              )
            else if (events.status == 'matched')
              InlineNote(
                l.embassyAuditEventsMatched(
                  events.matchedCount,
                  events.checkedCount,
                ),
                tone: NoteTone.ok,
              )
            else
              InlineNote(
                l.embassyAuditEventsPartial(
                  events.reason.isNotEmpty
                      ? events.reason
                      : r.verificationScope,
                ),
                tone: NoteTone.info,
              ),
          ],
          if (r.partial && r.valid) ...[
            const Gap(AppSpacing.x8),
            InlineNote(
              l.embassyAuditVerifyPartial(r.verificationScope),
              tone: NoteTone.warn,
            ),
          ],
        ],
      ),
    );
  }
}

/// Summary of the most recent signed audit export (`POST /api/v1/audit/export`).
class NodeAuditExportSummary extends StatelessWidget {
  const NodeAuditExportSummary({super.key, required this.export});
  final NodeAuditExport export;

  @override
  Widget build(BuildContext context) {
    final l = context.l10n;
    final e = export;
    return Column(
      crossAxisAlignment: CrossAxisAlignment.stretch,
      children: [
        InlineNote(
          l.embassyAuditExportReady(e.suggestedFilename, e.count),
          tone: NoteTone.ok,
        ),
        const Gap(AppSpacing.x8),
        KeyValueList(
          adaptive: true,
          rows: [
            if (e.firstIdx > 0 && e.lastIdx >= e.firstIdx)
              (
                l.embassyAuditExportRange(e.firstIdx, e.lastIdx),
                Text(e.normalizedFormat.toUpperCase()),
              ),
            if (e.headHash.isNotEmpty)
              (
                l.embassyAuditExportHeadHash,
                SelectableText(e.headHash, style: context.type.monoSmall),
              ),
            if (e.contentSha256.isNotEmpty)
              (
                l.embassyAuditExportSha256,
                SelectableText(e.contentSha256, style: context.type.monoSmall),
              ),
            if (e.signature.isNotEmpty)
              (
                l.embassyAuditExportSignature,
                SelectableText(e.signature, style: context.type.monoSmall),
              ),
          ],
        ),
      ],
    );
  }
}

/// Keep the filter fields in reading order as the shell changes width.
/// The verification and export controls need a full row or a single column.
class NodeAuditGrid extends StatelessWidget {
  const NodeAuditGrid({super.key, required this.children, this.tools = false});

  final List<Widget> children;
  final bool tools;

  @override
  Widget build(BuildContext context) => LayoutBuilder(
        builder: (context, constraints) {
          const gap = AppSpacing.x16;
          final width = constraints.maxWidth;
          final fontSize = context.type.body.fontSize!;
          final scaledWidth = width *
              fontSize /
              MediaQuery.textScalerOf(context).scale(fontSize);
          final columns = !AppBreakpoints.isMedium(scaledWidth)
              ? 3
              : tools || AppBreakpoints.isMobile(scaledWidth)
                  ? 1
                  : 2;
          final cellWidth = (width - gap * (columns - 1)) / columns;
          return Wrap(
            spacing: gap,
            runSpacing: gap,
            crossAxisAlignment: WrapCrossAlignment.center,
            children: [
              for (final child in children)
                SizedBox(width: cellWidth, child: child),
            ],
          );
        },
      );
}

/// Compact dropdown trigger that opens the audit filter form in a floating
/// overlay popover directly below the button so the audit log list underneath
/// never shifts vertically when filters are opened or closed.
class NodeAuditFilterDropdown extends StatefulWidget {
  const NodeAuditFilterDropdown({
    super.key,
    required this.label,
    required this.child,
    this.activeCount = 0,
    this.summary,
    this.clearLabel,
    this.onClear,
    this.errorText = '',
  });

  static const Key triggerKey = ValueKey<String>('node_audit_filters_trigger');
  static const Key popoverKey = ValueKey<String>('node_audit_filters_popover');

  final String label;
  final Widget child;
  final int activeCount;
  final String? summary;
  final String? clearLabel;
  final VoidCallback? onClear;
  final String errorText;

  @override
  State<NodeAuditFilterDropdown> createState() =>
      NodeAuditFilterDropdownState();
}

class NodeAuditFilterDropdownState extends State<NodeAuditFilterDropdown> {
  final _overlay = OverlayPortalController();
  final _link = LayerLink();
  final _tapGroup = Object();
  double _popoverWidth = 0;

  bool get isOpen => _overlay.isShowing;

  void open() {
    if (_overlay.isShowing) return;
    setState(_overlay.show);
  }

  void close() {
    if (!_overlay.isShowing) return;
    setState(_overlay.hide);
  }

  void toggle() => isOpen ? close() : open();

  @override
  Widget build(BuildContext context) {
    final c = context.colors;
    final material = MaterialLocalizations.of(context);
    final openNow = _overlay.isShowing;
    final hasActive = widget.activeCount > 0;

    final borderColor = openNow ? c.primary : (hasActive ? c.gold : c.border);
    final fillColor = openNow ? c.surface : c.card;
    final iconColor = openNow ? c.primary : (hasActive ? c.gold : c.textM);

    final trigger = AnimatedContainer(
      duration: AppAnimations.fast,
      constraints: const BoxConstraints(minHeight: AppSizing.filterControl),
      padding: const EdgeInsets.symmetric(
        horizontal: AppSpacing.x12,
        vertical: AppSpacing.x8,
      ),
      decoration: BoxDecoration(
        color: fillColor,
        borderRadius: BorderRadius.circular(AppRadius.md),
        border: Border.all(color: borderColor),
      ),
      child: Row(
        mainAxisSize: MainAxisSize.min,
        children: [
          LineIcon(LineIconGlyph.filter, size: 15, color: iconColor),
          const Gap(AppSpacing.x8),
          Flexible(
            child: Text(
              widget.label,
              style: context.text.labelMedium!.copyWith(
                color: c.textH,
                fontWeight: FontWeight.w600,
              ),
            ),
          ),
          if (hasActive) ...[
            const Gap(AppSpacing.x8),
            Container(
              padding: const EdgeInsets.symmetric(
                horizontal: AppSpacing.x6,
                vertical: AppSpacing.x2,
              ),
              decoration: BoxDecoration(
                color: c.primary.withValues(alpha: 0.12),
                borderRadius: BorderRadius.circular(AppRadius.pill),
              ),
              child: Text(
                widget.activeCount.toString(),
                style: context.text.labelSmall!.copyWith(
                  color: c.primaryText,
                  fontWeight: FontWeight.w600,
                ),
              ),
            ),
          ],
          const Gap(AppSpacing.x8),
          AnimatedRotation(
            turns: openNow ? 0.5 : 0.0,
            duration: AppAnimations.fast,
            child: LineIcon(
              LineIconGlyph.caret,
              size: 14,
              color: openNow ? c.primary : c.textM,
            ),
          ),
        ],
      ),
    );

    final semanticHint =
        openNow ? material.expandedIconTapHint : material.collapsedIconTapHint;

    return LayoutBuilder(
      builder: (context, constraints) {
        _popoverWidth = constraints.maxWidth;
        return CompositedTransformTarget(
          link: _link,
          child: OverlayPortal(
            controller: _overlay,
            overlayChildBuilder: (overlayCtx) => LayoutBuilder(
              builder: (_, overlayBox) {
                final maxW = _popoverWidth > 0
                    ? _popoverWidth.clamp(0.0, overlayBox.maxWidth)
                    : overlayBox.maxWidth;
                final maxH = overlayBox.maxHeight * 0.65;
                final oc = overlayCtx.colors;
                return CompositedTransformFollower(
                  link: _link,
                  showWhenUnlinked: false,
                  targetAnchor: Alignment.bottomLeft,
                  offset: const Offset(0, AppSpacing.x8),
                  child: Align(
                    alignment: Alignment.topLeft,
                    child: TapRegion(
                      groupId: _tapGroup,
                      onTapOutside: (_) {
                        if (ModalRoute.of(context)?.isCurrent == true) {
                          close();
                        }
                      },
                      child: CallbackShortcuts(
                        bindings: {
                          const SingleActivator(LogicalKeyboardKey.escape):
                              close,
                        },
                        child: Container(
                          key: NodeAuditFilterDropdown.popoverKey,
                          width: maxW,
                          constraints: BoxConstraints(maxHeight: maxH),
                          decoration: BoxDecoration(
                            color: oc.elevated,
                            borderRadius: BorderRadius.circular(AppRadius.lg),
                            border: Border.all(color: oc.border),
                            boxShadow: AppShadows.float(overlayCtx),
                          ),
                          child: Material(
                            type: MaterialType.transparency,
                            child: SingleChildScrollView(
                              padding: const EdgeInsets.all(AppSpacing.x16),
                              child: Column(
                                mainAxisSize: MainAxisSize.min,
                                crossAxisAlignment: CrossAxisAlignment.stretch,
                                children: [
                                  widget.child,
                                  if (widget.errorText.isNotEmpty) ...[
                                    const Gap(AppSpacing.x10),
                                    InlineNote(
                                      widget.errorText,
                                      tone: NoteTone.warn,
                                    ),
                                  ],
                                ],
                              ),
                            ),
                          ),
                        ),
                      ),
                    ),
                  ),
                );
              },
            ),
            child: ConstrainedBox(
              constraints: const BoxConstraints(
                minHeight: AppSizing.toolbarControl,
              ),
              child: Align(
                alignment: Alignment.centerLeft,
                child: Wrap(
                  spacing: AppSpacing.x12,
                  runSpacing: AppSpacing.x8,
                  crossAxisAlignment: WrapCrossAlignment.center,
                  children: [
                    TapRegion(
                      groupId: _tapGroup,
                      child: Semantics(
                        button: true,
                        expanded: openNow,
                        label: '${widget.label} · $semanticHint',
                        onTap: toggle,
                        excludeSemantics: true,
                        child: Actions(
                          actions: {
                            ButtonActivateIntent:
                                CallbackAction<ButtonActivateIntent>(
                              onInvoke: (_) {
                                toggle();
                                return null;
                              },
                            ),
                          },
                          child: AppFocusRing(
                            key: NodeAuditFilterDropdown.triggerKey,
                            onTap: toggle,
                            child: trigger,
                          ),
                        ),
                      ),
                    ),
                    if (hasActive && widget.summary != null)
                      Text(widget.summary!, style: context.type.small),
                    if (!openNow &&
                        hasActive &&
                        widget.clearLabel != null &&
                        widget.onClear != null)
                      TextLinkButton(
                        label: widget.clearLabel!,
                        onPressed: widget.onClear,
                      ),
                  ],
                ),
              ),
            ),
          ),
        );
      },
    );
  }
}
