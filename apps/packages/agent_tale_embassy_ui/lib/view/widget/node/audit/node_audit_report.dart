// What a "Verify integrity" run found, as a report: the dialog, its PDF and
// the one line the page keeps (F-UI-15, F-STO-07, FR-U4).
import 'package:agent_tale_core/agent_tale_core.dart';
import 'package:flutter/material.dart';
import 'package:intl/intl.dart';

import '../../../../model/node/node_ops_models.dart';
import '../../../../model/node/node_report_sheet.dart';
import '../common/node_design.dart';
import '../common/node_pdf_download.dart';
import '../shell/node_role_labels.dart';

/// How a check went. [open] could not be finished; nothing was found wrong.
enum NodeAuditOutcome { ok, open, failed }

/// One line of the report.
class NodeAuditCheck {
  const NodeAuditCheck(this.outcome, this.name, this.state, this.detail);
  final NodeAuditOutcome outcome;
  final String name;
  final String state;
  final String detail;
}

/// A verify result with who ran it and when. The node keeps the event, not the
/// report, so this lives as long as the page does.
class NodeAuditReport {
  const NodeAuditReport({
    required this.result,
    required this.at,
    this.nodeName = '',
    this.nodeAddress = '',
    this.verifiedBy = '',
  });
  final NodeAuditVerifyResult result;
  final DateTime at;
  final String nodeName;
  final String nodeAddress;
  final String verifiedBy;

  NodeAuditOutcome get outcome => !result.valid
      ? NodeAuditOutcome.failed
      : result.partial
          ? NodeAuditOutcome.open
          : NodeAuditOutcome.ok;

  String title(AppLocalizations l) => switch (outcome) {
        NodeAuditOutcome.ok => l.embassyAuditReportOk,
        NodeAuditOutcome.open => l.embassyAuditReportPartial,
        NodeAuditOutcome.failed => result.firstBrokenIdx != null
            ? l.embassyAuditReportBroken
            : l.embassyAuditReportMismatch,
      };

  String lead(AppLocalizations l) => switch (outcome) {
        NodeAuditOutcome.ok => l.embassyAuditReportOkLead,
        NodeAuditOutcome.open => l.embassyAuditReportPartialLead,
        NodeAuditOutcome.failed => switch (result.firstBrokenIdx) {
            final idx? => l.embassyAuditReportBrokenLead(idx),
            null => l.embassyAuditReportMismatchLead,
          },
      };

  /// The result in a few words, after the time of the check.
  String summary(AppLocalizations l) => switch (outcome) {
        NodeAuditOutcome.ok => l.embassyAuditShortOk(result.checkedCount),
        NodeAuditOutcome.open =>
          l.embassyAuditShortPartial(result.checkedCount),
        NodeAuditOutcome.failed => switch (result.firstBrokenIdx) {
            final idx? => l.embassyAuditShortBroken(idx),
            null => l.embassyAuditShortMismatch,
          },
      };

  List<NodeAuditCheck> checks(AppLocalizations l) => [
        switch (result.firstBrokenIdx) {
          final idx? => NodeAuditCheck(
              NodeAuditOutcome.failed,
              l.embassyAuditDetailChainSection,
              l.embassyAuditCheckBreaks(idx),
              l.embassyAuditCheckSoundBefore(result.checkedCount),
            ),
          null => NodeAuditCheck(
              NodeAuditOutcome.ok,
              l.embassyAuditDetailChainSection,
              l.embassyAuditCheckSound,
              l.embassyAuditCheckSoundText(result.checkedCount),
            ),
        },
        _anchor(l),
        if (result.events case final events?) _events(l, events),
      ];

  NodeAuditCheck _anchor(AppLocalizations l) {
    final name = l.embassyAuditCheckAnchor;
    final chain = result.chain;
    if (chain == null) {
      return NodeAuditCheck(
        NodeAuditOutcome.open,
        name,
        l.embassyAuditCheckNotDone,
        l.embassyAuditCheckNoChain,
      );
    }
    if (chain.error.isNotEmpty) {
      return NodeAuditCheck(
        NodeAuditOutcome.open,
        name,
        l.embassyAuditCheckNotDone,
        l.embassyChainUnavailable,
      );
    }
    if (chain.notAnchored) {
      return NodeAuditCheck(
        NodeAuditOutcome.open,
        name,
        l.embassyAuditCheckNotDone,
        l.embassyAuditChainNotAnchored,
      );
    }
    final head = shortAddress(chain.chainHead);
    return chain.match
        ? NodeAuditCheck(
            NodeAuditOutcome.ok,
            name,
            l.embassyAuditCheckMatches,
            l.embassyAuditChainMatch(chain.anchorIdx, head),
          )
        : NodeAuditCheck(
            NodeAuditOutcome.failed,
            name,
            l.embassyAuditCheckDiffers,
            l.embassyAuditChainMismatch(
              head,
              chain.anchorIdx,
              shortAddress(chain.anchorHead),
            ),
          );
  }

  NodeAuditCheck _events(AppLocalizations l, NodeAuditEventsCheck events) {
    final name = l.embassyAuditCheckEvents;
    final count = '${events.matchedCount} / ${events.checkedCount}';
    final mismatch = events.firstMismatch;
    if (!events.match && events.status != 'unavailable') {
      return NodeAuditCheck(
        NodeAuditOutcome.failed,
        name,
        count,
        mismatch == null
            ? l.embassyAuditCheckEventsDiffer
            : l.embassyAuditEventsMismatch(
                mismatch.chainEvent,
                mismatch.detail,
              ),
      );
    }
    if (events.status == 'matched') {
      return NodeAuditCheck(
        NodeAuditOutcome.ok,
        name,
        count,
        l.embassyAuditCheckEventsMatch,
      );
    }
    return NodeAuditCheck(
      NodeAuditOutcome.open,
      name,
      l.embassyAuditCheckNotDone,
      events.scope == 'unconfigured'
          ? l.embassyAuditCheckNoChain
          : l.embassyAuditCheckEventsOpen,
    );
  }

  List<(String, String)> facts(AppLocalizations l, {bool short = true}) {
    String address(String v) => v.isEmpty
        ? '—'
        : short
            ? shortAddress(v)
            : v;
    return [
      (l.embassyAuditReportNode, address(nodeAddress)),
      (l.embassyAuditReportBy, address(verifiedBy)),
      (
        l.embassyAuditDate,
        DateFormat.yMMMMd(l.localeName).add_Hm().format(at.toLocal()),
      ),
      (l.embassyAuditReportChecked, '${result.checkedCount}'),
    ];
  }

  /// The same report on paper. It is unsigned and says so.
  NodeReportContentSheet sheet(BuildContext context) {
    final l = context.l10n;
    final local = at.toLocal();
    return NodeReportContentSheet(
      title: l.embassyAuditReportTitle,
      kicker: context.upper(title(l)),
      version: nodeName,
      facts: facts(l),
      values: [
        (l.embassyAuditReportResult, lead(l)),
        for (final c in checks(l)) (c.name, '${c.state}. ${c.detail}'),
      ],
      note: l.embassyAuditReportUnsigned,
      ids: [
        for (final (label, value) in facts(l, short: false).take(2))
          if (value != '—') (label, value),
      ],
      fileName:
          'embassy-audit-${DateFormat('yyyy-MM-dd-HHmm').format(local)}.pdf',
    );
  }
}

(LineIconGlyph, Color) _mark(BuildContext context, NodeAuditOutcome o) {
  final c = context.colors;
  return switch (o) {
    NodeAuditOutcome.ok => (LineIconGlyph.checkCircle, c.success),
    NodeAuditOutcome.open => (LineIconGlyph.triangleAlert, c.warning),
    NodeAuditOutcome.failed => (LineIconGlyph.alertCircle, c.error),
  };
}

/// "Last check: 07:49, 574 entries, intact" with a link to the report.
class NodeAuditLastCheck extends StatelessWidget {
  const NodeAuditLastCheck({
    super.key,
    required this.report,
    required this.onOpen,
  });
  final NodeAuditReport report;
  final VoidCallback onOpen;

  @override
  Widget build(BuildContext context) {
    final l = context.l10n;
    final (icon, color) = _mark(context, report.outcome);
    return Semantics(
      liveRegion: true,
      container: true,
      child: Wrap(
        spacing: AppSpacing.x8,
        runSpacing: AppSpacing.x4,
        crossAxisAlignment: WrapCrossAlignment.center,
        children: [
          LineIcon(icon, size: 16, color: color),
          Text(
            l.embassyAuditLastCheck(
              DateFormat.Hm(l.localeName).format(report.at.toLocal()),
              report.summary(l),
            ),
            style: context.type.body,
          ),
          TextLinkButton(label: l.embassyAuditOpenReport, onPressed: onOpen),
        ],
      ),
    );
  }
}

/// Opens the report. Returns true when the reader asked for the broken entry.
Future<bool> showNodeAuditReport(
  BuildContext context,
  NodeAuditReport report, {
  NodeSaveBytes? onSavePdf,
}) async =>
    await showNodeModalDialog<bool>(
      context,
      title: context.l10n.embassyAuditReportTitle,
      subtitle: report.nodeName.isEmpty ? null : report.nodeName,
      maxWidth: 680,
      actionsBuilder: (ctx) => [
        _PdfButton(report: report, onSavePdf: onSavePdf),
        PrimaryButton(
          label: ctx.l10n.commonClose,
          size: AppButtonSize.compact,
          onPressed: () => Navigator.of(ctx).pop(),
        ),
      ],
      builder: (ctx) => NodeAuditReportView(
        report: report,
        onOpenBroken: () => Navigator.of(ctx).pop(true),
      ),
    ) ??
    false;

class _PdfButton extends StatefulWidget {
  const _PdfButton({required this.report, this.onSavePdf});
  final NodeAuditReport report;
  final NodeSaveBytes? onSavePdf;

  @override
  State<_PdfButton> createState() => _PdfButtonState();
}

class _PdfButtonState extends State<_PdfButton> {
  bool _preparing = false;

  Future<void> _download() async {
    setState(() => _preparing = true);
    await saveNodePdf(
      context,
      widget.report.sheet(context),
      onSaveFile: widget.onSavePdf,
    );
    if (mounted) setState(() => _preparing = false);
  }

  @override
  Widget build(BuildContext context) => SecondaryButton(
        label: context.l10n.embassyAgrDownloadPdf,
        icon: LineIconGlyph.download,
        size: AppButtonSize.compact,
        isLoading: _preparing,
        onPressed: _preparing ? null : _download,
      );
}

/// The report's body.
class NodeAuditReportView extends StatelessWidget {
  const NodeAuditReportView({
    super.key,
    required this.report,
    required this.onOpenBroken,
  });
  final NodeAuditReport report;
  final VoidCallback onOpenBroken;

  @override
  Widget build(BuildContext context) {
    final l = context.l10n;
    final c = context.colors;
    final failed = report.outcome == NodeAuditOutcome.failed;
    final (icon, color) = _mark(context, report.outcome);
    return Column(
      crossAxisAlignment: CrossAxisAlignment.stretch,
      children: [
        Row(
          crossAxisAlignment: CrossAxisAlignment.start,
          children: [
            LineIcon(icon, size: 32, color: color),
            const Gap(AppSpacing.x12),
            Expanded(
              child: Column(
                crossAxisAlignment: CrossAxisAlignment.start,
                children: [
                  Semantics(
                    header: true,
                    child: Text(
                      report.title(l),
                      style: context.type.h2.copyWith(
                        color: failed ? c.error : c.textH,
                      ),
                    ),
                  ),
                  const Gap(AppSpacing.x6),
                  Text(report.lead(l), style: context.type.body),
                  if (report.result.firstBrokenIdx != null) ...[
                    const Gap(AppSpacing.x16),
                    PrimaryButton(
                      label: l.embassyAuditGoBroken,
                      onPressed: onOpenBroken,
                    ),
                  ],
                ],
              ),
            ),
          ],
        ),
        const Gap(AppSpacing.x24),
        Divider(height: 1, thickness: 1, color: c.borderStrong),
        const Gap(AppSpacing.x16),
        LayoutBuilder(
          builder: (context, box) => Wrap(
            runSpacing: AppSpacing.x16,
            children: [
              for (final (label, value) in report.facts(l))
                SizedBox(
                  width: box.maxWidth / 2,
                  child: Padding(
                    padding: const EdgeInsets.only(right: AppSpacing.x12),
                    child: Column(
                      crossAxisAlignment: CrossAxisAlignment.start,
                      children: [
                        Text(label, style: context.type.small),
                        const Gap(AppSpacing.x2),
                        Text(
                          value,
                          style: value.startsWith('0x')
                              ? context.type.mono.copyWith(color: c.textH)
                              : context.type.body.copyWith(
                                  color: c.textH,
                                  fontWeight: FontWeight.w600,
                                ),
                        ),
                      ],
                    ),
                  ),
                ),
            ],
          ),
        ),
        const Gap(AppSpacing.x16),
        Divider(height: 1, thickness: 1, color: c.hairline),
        for (final check in report.checks(l)) _check(context, check),
        const Gap(AppSpacing.x16),
        Text(l.embassyAuditReportUnsigned, style: context.type.small),
      ],
    );
  }

  Widget _check(BuildContext context, NodeAuditCheck check) {
    final c = context.colors;
    final (icon, color) = _mark(context, check.outcome);
    final strong = context.type.body.copyWith(fontWeight: FontWeight.w600);
    return DecoratedBox(
      decoration: BoxDecoration(
        border: Border(bottom: BorderSide(color: c.hairline)),
      ),
      child: Padding(
        padding: const EdgeInsets.symmetric(vertical: AppSpacing.x14),
        child: Row(
          crossAxisAlignment: CrossAxisAlignment.start,
          children: [
            LineIcon(icon, color: color),
            const Gap(AppSpacing.x12),
            Expanded(
              child: Column(
                crossAxisAlignment: CrossAxisAlignment.stretch,
                children: [
                  Wrap(
                    alignment: WrapAlignment.spaceBetween,
                    spacing: AppSpacing.x16,
                    children: [
                      Text(check.name, style: strong.copyWith(color: c.textH)),
                      Text(check.state, style: strong.copyWith(color: color)),
                    ],
                  ),
                  const Gap(AppSpacing.x2),
                  Text(check.detail, style: context.type.body),
                ],
              ),
            ),
          ],
        ),
      ),
    );
  }
}
