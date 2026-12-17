// Audit Trail UI widgets (F-UI-05, F-UI-15, SDD Fig 23):
// - Compact cursor-paged audit entry list with tamper idx highlighting
// - Entry detail sheet (all fields, payload refs, and prev_hash -> entry_hash)
// - Integrity verification result banner (including firstBrokenIdx & chain head)
// - Signed export summary (manifest range, head_hash, SHA-256, Ed25519 sig).
import 'package:agent_tale_core/agent_tale_core.dart';
import 'package:flutter/material.dart';

import '../../../model/node/node_ops_models.dart';
import 'node_role_labels.dart';

String _formatAuditTime(DateTime? t) {
  if (t == null) return '';
  final l = t.toLocal();
  String two(int n) => n.toString().padLeft(2, '0');
  return '${l.year}-${two(l.month)}-${two(l.day)} '
      '${two(l.hour)}:${two(l.minute)}:${two(l.second)}';
}

String _auditLabel(AppLocalizations l, String event) => switch (event) {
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
      _ => event,
    };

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
      title: _auditLabel(l, e.eventType),
      subtitle: [
        _formatAuditTime(e.ts),
        if (e.actor.isNotEmpty) shortAddress(e.actor),
      ].join(' · '),
      trailing: brokenIdx != null && e.idx == brokenIdx
          ? FittedBox(
              fit: BoxFit.scaleDown,
              child: Row(
                mainAxisSize: MainAxisSize.min,
                children: [
                  StatusPill(
                    label: l.embassyAuditBrokenBadge,
                    color: c.error,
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

/// Opens the modal bottom sheet showing an entry's full fields and hash chain.
Future<void> showNodeAuditEntrySheet(
  BuildContext context,
  NodeAuditEntry entry, {
  bool isBroken = false,
}) =>
    AppSheet.show<void>(
      context,
      builder: (ctx) => AppSheet(
        title: ctx.l10n.embassyAuditDetailTitle(entry.idx),
        child: NodeAuditEntryDetail(entry: entry, isBroken: isBroken),
      ),
    );

/// Full audit entry inspection view: metadata, payload refs, and hash chain.
class NodeAuditEntryDetail extends StatelessWidget {
  const NodeAuditEntryDetail({
    super.key,
    required this.entry,
    this.isBroken = false,
  });

  final NodeAuditEntry entry;
  final bool isBroken;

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
        ],
        KeyValueList(
          adaptive: true,
          rows: [
            (l.embassyAuditDetailEvent, Text(e.eventType)),
            (l.embassyAuditDetailTimestamp, Text(_formatAuditTime(e.ts))),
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
  const NodeAuditVerifyBanner({super.key, required this.result});
  final NodeAuditVerifyResult result;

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
          InlineNote(
            primaryText,
            tone: r.valid ? NoteTone.ok : NoteTone.error,
          ),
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
