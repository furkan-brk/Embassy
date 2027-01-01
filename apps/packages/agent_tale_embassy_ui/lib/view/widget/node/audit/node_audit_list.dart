// The audit log's rows, event names and the detail of one entry with its hash
// chain (F-UI-05, F-UI-15, SDD Fig 23).
import 'package:agent_tale_core/agent_tale_core.dart';
import 'package:agent_tale_core/widgets/app_pressable.dart';
import 'package:flutter/material.dart';
import 'package:intl/intl.dart';

import '../../../../model/node/node_models.dart';
import '../../../../model/node/node_ops_models.dart';
import '../common/node_design.dart';
import '../jobs/node_run_widgets.dart';
import '../shell/node_role_labels.dart';

String _formatAuditTime(BuildContext context, DateTime? t) => t == null
    ? ''
    : DateFormat.yMd(context.l10n.localeName).add_jms().format(t.toLocal());

/// `1 Oca 2027 07:49`, for lists; the detail has the seconds.
String _shortAuditTime(BuildContext context, DateTime? t) => t == null
    ? ''
    : DateFormat.yMMMd(context.l10n.localeName).add_Hm().format(t.toLocal());

final _labels = <String, Map<String, String>>{};

/// Every audit event this panel knows, with its readable name.
Map<String, String> nodeAuditLabels(AppLocalizations l) =>
    _labels[l.localeName] ??= {
      'LOGIN': l.embassyAuditLogin,
      'LOGIN_FAILED': l.embassyAuditLoginFailed,
      'LOGIN_DENIED': l.embassyAuditLoginDenied,
      'ACCESS_DENIED': l.embassyAuditAccessDenied,
      'HEALTH_ALERT': l.embassyAuditHealthAlert,
      'AUDIT_VIEWED': l.embassyAuditViewed,
      'EXPORT_CREATED': l.embassyAuditCreated,
      'REPORT_APPROVED': l.embassyAuditApproved,
      'REPORT_REJECTED': l.embassyAuditRejected,
      'INTEGRITY_VERIFIED': l.embassyAuditVerified,
      'INTEGRITY_FAILURE': l.embassyAuditFailed,
      'NODE_REGISTERED': l.embassyEventNodeRegistered,
      'NODE_UPDATED': l.embassyEventNodeUpdated,
      'NODE_SETTINGS_UPDATED': l.embassyEventNodeSettingsUpdated,
      'NODE_SHUTDOWN': l.embassyEventNodeShutdown,
      'OFFICER_CHANGE_PROPOSED': l.embassyEventOfficerChangeProposed,
      'OFFICER_CHANGE_SUBMITTED': l.embassyEventOfficerChangeSubmitted,
      'OFFICER_PROPOSAL_CANCELLED': l.embassyEventOfficerProposalCancelled,
      'OFFICER_SET': l.embassyEventOfficerSet,
      'NODE_FREEZE_SUBMITTED': l.embassyEventNodeFreezeSubmitted,
      'NODE_FROZEN': l.embassyEventNodeFrozen,
      'VAULT_UNLOCKED': l.embassyEventVaultUnlocked,
      'RUN_STARTED': l.embassyEventRunStarted,
      'RUN_TURN': l.embassyEventRunTurn,
      'RUN_SKIPPED': l.embassyEventRunSkipped,
      'RUN_FINISHED': l.embassyEventRunFinished,
      'RUN_COMPLETED': l.embassyEventRunFinished,
      'RUN_FAILED': l.embassyEventRunFailed,
      'REPORT_VALIDATED': l.embassyEventReportValidated,
      'VALIDATION_FAILED': l.embassyEventValidationFailed,
      'REPORT_PENDING': l.embassyEventReportPending,
      'APPROVAL_REMINDER': l.embassyEventApprovalReminder,
      'REPORT_VOIDED': l.embassyEventReportVoided,
      'REPORT_ANCHORED': l.embassyEventReportAnchored,
      'DELIVERY_ATTEMPT': l.embassyEventDeliveryAttempt,
      'REPORT_DELIVERED': l.embassyEventReportDelivered,
      'DELIVERY_BLOCKED': l.embassyEventDeliveryBlocked,
      'DELIVERY_DEAD': l.embassyEventDeliveryDead,
      'DELIVERY_RETRY_SCHEDULED': l.embassyEventDeliveryRetryScheduled,
      'OUTBOX_RETRIED': l.embassyEventOutboxRetried,
      'REPORT_VERIFIED': l.embassyEventReportVerified,
      'REPORT_DISPUTED': l.embassyEventReportDisputed,
      'REPORT_SCHEMA_VIOLATION': l.embassyEventReportSchemaViolation,
      'AGREEMENT_PROPOSED': l.embassyEventAgreementProposed,
      'AGREEMENT_ACCEPTED': l.embassyEventAgreementAccepted,
      'AGREEMENT_REJECTED': l.embassyEventAgreementRejected,
      'AGREEMENT_CANCELLED': l.embassyEventAgreementCancelled,
      'AGREEMENT_EXPIRED': l.embassyEventAgreementExpired,
      'AGREEMENT_ACTIVATED': l.embassyEventAgreementActivated,
      'AGREEMENT_STATE_CHANGED': l.embassyEventAgreementStateChanged,
      'AGREEMENT_SUSPENDED': l.embassyEventAgreementSuspended,
      'AGREEMENT_RESUMED': l.embassyEventAgreementResumed,
      'AGREEMENT_TERMS_MISMATCH': l.embassyEventAgreementTermsMismatch,
      'AGREEMENT_CHANGE_REQUESTED': l.embassyEventAgreementChangeRequested,
      'PEER_PAIR_EXPIRED': l.embassyEventPeerPairExpired,
      'PEER_PAIRED': l.embassyEventPeerPaired,
      'PEER_REJECTED': l.embassyEventPeerRejected,
      'PEER_REVOKED': l.embassyEventPeerRevoked,
      'PEER_MESSAGE_DELIVERED': l.embassyEventPeerMessageDelivered,
      'LINK_PROPOSED': l.embassyEventLinkProposed,
      'LINK_COUNTERED': l.embassyEventLinkCountered,
      'LINK_REJECTED': l.embassyEventLinkRejected,
      'LINK_ACTIVATED': l.embassyEventLinkActivated,
      'LINK_GRANT_SET': l.embassyEventLinkGrantSet,
      'LINK_REVOKED': l.embassyEventLinkRevoked,
      'JOB_CREATED': l.embassyEventJobCreated,
      'JOB_ACCEPTED': l.embassyEventJobAccepted,
      'JOB_REJECTED': l.embassyEventJobRejected,
      'JOB_COMPLETED': l.embassyEventJobCompleted,
      'STATUS_MESSAGE_SENT': l.embassyEventStatusMessageSent,
      'AGENT_BOUND': l.embassyEventAgentBound,
      'AGENT_UNBOUND': l.embassyEventAgentUnbound,
      'AGREEMENT_CANCEL_REQUESTED': l.embassyEventAgreementCancelRequested,
      'AGREEMENT_LORE_SET': l.embassyEventAgreementLoreSet,
      'AGREEMENT_RECEIVED': l.embassyEventAgreementReceived,
      'AGREEMENT_WITHDRAWN': l.embassyEventAgreementWithdrawn,
      'ASSISTANT_PREVIEW': l.embassyEventAssistantPreview,
      'BACKUP_CREATED': l.embassyEventBackupCreated,
      'BLOB_EXPIRED': l.embassyEventBlobExpired,
      'DUNGEON_MASTER_TURN': l.embassyEventDungeonMasterTurn,
      'DUNGEON_MASTER_STEP': l.embassyEventDungeonMasterStep,
      'DUNGEON_MASTER_DECISION': l.embassyEventDungeonMasterDecision,
      'JOB_CANCEL_REQUESTED': l.embassyEventJobCancelRequested,
      'JOB_STATUS_CHANGED': l.embassyEventJobStatusChanged,
      'LINK_SCOPE_ATTACHED': l.embassyEventLinkScopeAttached,
      'NODE_ROTATION_CONFIRMED': l.embassyEventNodeRotationConfirmed,
      'NODE_ROTATION_SUBMITTED': l.embassyEventNodeRotationSubmitted,
      'PEER_MESSAGE_REFUSED': l.embassyEventPeerMessageRefused,
      'PEER_PAIR_REQUESTED': l.embassyEventPeerPairRequested,
      'POLICY_DELETED': l.embassyEventPolicyDeleted,
      'POLICY_UPDATED': l.embassyEventPolicyUpdated,
      'REPORT_ANCHOR_FAILED': l.embassyEventReportAnchorFailed,
      'REPORT_ANCHOR_SUBMITTED': l.embassyEventReportAnchorSubmitted,
      'REPORT_DOWNLOADED': l.embassyEventReportDownloaded,
      'REPORT_LORE_INDEX_FAILED': l.embassyEventReportLoreIndexFailed,
      'REPORT_LORE_INDEXED': l.embassyEventReportLoreIndexed,
      'REPORT_LORE_REMOVED': l.embassyEventReportLoreRemoved,
      'REPORT_PREVIEWED': l.embassyEventReportPreviewed,
      'REPORT_RECEIPT_CONFIRMED': l.embassyEventReportReceiptConfirmed,
      'REPORT_RECEIVED': l.embassyEventReportReceived,
      'SERVICE_AUTH_SET': l.embassyEventServiceAuthSet,
      'TAMPER_DETECTED': l.embassyEventTamperDetected,
      'TEMPLATE_CREATED': l.embassyEventTemplateCreated,
      'TEMPLATE_WORKSPACE': l.embassyEventTemplateWorkspace,
      'TOOL_CALLED': l.embassyEventToolCalled,
      'TOOL_CLASSIFIED': l.embassyEventToolClassified,
      'TOOL_TESTED': l.embassyEventToolTested,
      'TOOLS_IMPORTED': l.embassyEventToolsImported,
      'TOOLS_RESYNC_PENDING': l.embassyEventToolsResyncPending,
      'TOOLS_RESYNCED': l.embassyEventToolsResynced,
    };

/// Readable name of an audit event such as `RUN_STARTED`.
String nodeAuditLabel(AppLocalizations l, String event) =>
    nodeAuditLabels(l)[event] ?? event;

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
    _ when nodeRunLiveEventLabel(context, e) != e.type => nodeRunLiveEventLabel(
        context,
        e,
      ),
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

/// True when the audit page has room for its table and the filters in a row.
bool nodeAuditWide(BuildContext context, double width) =>
    !AppBreakpoints.isNarrow(width / MediaQuery.textScalerOf(context).scale(1));

/// The four columns of the audit table.
Widget _auditCells(Widget event, Widget actor, Widget time, Widget number) =>
    Row(
      children: [
        for (final (flex, cell) in [
          (40, event),
          (25, actor),
          (25, time),
          (10, number),
        ])
          Expanded(
            flex: flex,
            child: Padding(
              padding: const EdgeInsets.only(right: AppSpacing.x12),
              child: Align(
                alignment: AlignmentDirectional.centerStart,
                child: cell,
              ),
            ),
          ),
      ],
    );

/// Column names above a wide [NodeAuditList]; [sort] sits beside the number.
class NodeAuditTableHeader extends StatelessWidget {
  const NodeAuditTableHeader({super.key, required this.sort});
  final Widget sort;

  @override
  Widget build(BuildContext context) {
    final l = context.l10n;
    Text name(String text) => Text(text, style: context.type.label);
    return DecoratedBox(
      decoration: BoxDecoration(
        border: Border(bottom: BorderSide(color: context.colors.border)),
      ),
      child: Padding(
        padding: const EdgeInsets.symmetric(vertical: AppSpacing.x8),
        child: _auditCells(
          name(l.embassyAuditType),
          name(l.embassyAuditActor),
          name(l.embassyAuditTime),
          Row(
            mainAxisSize: MainAxisSize.min,
            children: [
              Flexible(child: name(l.embassyAuditNumber)),
              sort,
            ],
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
    this.onActor,
    this.brokenIdx,
    this.sliver = false,
  });

  final List<NodeAuditEntry> entries;
  final ValueChanged<NodeAuditEntry>? onSelect;

  /// Filters by who did it (wide [sliver] rows only).
  final ValueChanged<String>? onActor;
  final int? brokenIdx;

  /// The dashboard embeds a short preview. The audit trail can span many
  /// pages, and shows columns where they fit.
  final bool sliver;

  @override
  Widget build(BuildContext context) {
    if (sliver) {
      return SliverLayoutBuilder(
        builder: (context, box) {
          final wide = nodeAuditWide(context, box.crossAxisExtent);
          return SliverList.builder(
            itemCount: entries.length,
            itemBuilder: (context, i) => wide
                ? _tableRow(context, entries[i])
                : _row(context, entries[i]),
          );
        },
      );
    }
    return Column(children: [for (final e in entries) _row(context, e)]);
  }

  String _title(AppLocalizations l, NodeAuditEntry e) =>
      e.eventType == 'HEALTH_ALERT' && e.refs['alarm_state'] == 'resolved'
          ? l.embassyAuditHealthResolved
          : nodeAuditLabel(l, e.eventType);

  // Node services sign as a name (`health-monitor`), not an address.
  String _actor(NodeAuditEntry e) =>
      e.actor.startsWith('0x') ? shortAddress(e.actor) : e.actor;

  Widget _number(BuildContext context, NodeAuditEntry e) => Text(
        e.number,
        semanticsLabel: context.l10n.embassyAuditDetailTitle(e.idx),
        style: context.type.monoSmall,
      );

  Widget _brokenBadge(BuildContext context) => NodeStatusLabel(
        label: context.l10n.embassyAuditBrokenBadge,
        color: context.colors.error,
        icon: LineIconGlyph.alertCircle,
      );

  Widget _tableRow(BuildContext context, NodeAuditEntry e) {
    final l = context.l10n;
    final c = context.colors;
    final actor = Text(
      _actor(e),
      maxLines: 1,
      overflow: TextOverflow.ellipsis,
      style: context.type.monoSmall.copyWith(color: c.textB),
    );
    final pick = onActor;
    return ListRow(
      key: e.idx > 0 ? ValueKey(e.idx) : null,
      onTap: onSelect != null ? () => onSelect!(e) : null,
      child: _auditCells(
        Wrap(
          spacing: AppSpacing.x10,
          children: [
            Text(
              _title(l, e),
              style: context.type.body.copyWith(
                color: c.textH,
                fontWeight: FontWeight.w600,
              ),
            ),
            if (brokenIdx != null && e.idx == brokenIdx) _brokenBadge(context),
          ],
        ),
        pick == null || e.actor.isEmpty
            ? actor
            : Tooltip(
                message: l.embassyAuditFilterByActor,
                child: AppPressable(
                  onTap: () => pick(e.actor),
                  radius: AppRadius.sm,
                  builder: (context, hovered) => Padding(
                    padding: const EdgeInsets.symmetric(
                      vertical: AppSpacing.x4,
                    ),
                    child: DefaultTextStyle.merge(
                      style: TextStyle(
                        decoration: hovered ? TextDecoration.underline : null,
                        decorationColor: c.textB,
                      ),
                      child: actor,
                    ),
                  ),
                ),
              ),
        Text(_shortAuditTime(context, e.ts), style: context.type.small),
        _number(context, e),
      ),
    );
  }

  Widget _row(BuildContext context, NodeAuditEntry e) {
    final index = _number(context, e);
    return ListRow(
      key: e.idx > 0 ? ValueKey(e.idx) : null,
      title: _title(context.l10n, e),
      subtitle: [
        _shortAuditTime(context, e.ts),
        if (e.actor.isNotEmpty) _actor(e),
      ].join(' · '),
      trailing: brokenIdx != null && e.idx == brokenIdx
          ? FittedBox(
              fit: BoxFit.scaleDown,
              child: Row(
                mainAxisSize: MainAxisSize.min,
                children: [
                  _brokenBadge(context),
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
              style:
                  context.type.mono.copyWith(color: holds ? c.textH : c.error),
            ),
          ],
        );
    final own = side(l.embassyAuditPrevOwnHash(before.idx), before.entryHash);
    final written = side(l.embassyAuditPrevExpected(entry.idx), entry.prevHash);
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
              Text(_formatAuditTime(context, e.ts)),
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
                    : SelectableText(e.prevHash, style: context.type.monoSmall),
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
