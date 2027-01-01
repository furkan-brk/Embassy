// The Delivery reader for a sent item. A sent report is read back from this
// node, so it shows the same report, steps and facts as a received one; a peer
// message has no report and names the agreement it is about.
import 'package:agent_tale_core/agent_tale_core.dart';
import 'package:flutter/material.dart';

import '../../../../model/node/node_approval_models.dart';
import '../../../../model/node/node_delivery_models.dart';
import '../../../../model/node/node_models.dart';
import '../../../../model/node/node_run_models.dart';
import '../../../../service/node/node_api_approvals.dart';
import '../../../../service/node/node_api_runs.dart';
import '../common/embassy_error_note.dart';
import '../common/node_design.dart';
import '../common/node_detail_row.dart';
import '../common/node_names.dart';
import '../common/node_pdf_download.dart';
import '../shell/node_role_labels.dart';
import '../shell/node_scope.dart';
import 'node_delivery_path.dart';
import 'node_delivery_widgets.dart';
import 'node_report_content_sheet.dart';
import 'node_report_excel.dart';

class NodeOutboxDetail extends StatefulWidget {
  const NodeOutboxDetail({
    super.key,
    required this.item,
    required this.canRetry,
    required this.retrying,
    required this.onRetry,
    this.compact = false,
    this.onBack,
    this.onSaveFile,
    this.onSavePdf,
  });
  final DeliveryItem item;
  final bool canRetry;
  final bool retrying;
  final VoidCallback onRetry;
  final bool compact;

  /// Shows a link back to the outbox above the title.
  final VoidCallback? onBack;

  /// Optional file download hook (defaults to `downloadTextFile` on web).
  final NodeFileSaver? onSaveFile;
  final NodeSaveBytes? onSavePdf;

  @override
  State<NodeOutboxDetail> createState() => _NodeOutboxDetailState();
}

class _NodeOutboxDetailState extends State<NodeOutboxDetail> {
  /// The sent report; without its content unless an Officer reads it.
  NodeRun? _report;
  NodeError? _error;
  bool? _officer;
  int _version = 0;
  bool _preparingPdf = false;

  @override
  void didChangeDependencies() {
    super.didChangeDependencies();
    final officer =
        NodeScope.of(context).session.roles.contains(NodeRole.officer);
    if (officer == _officer) return;
    _officer = officer;
    _report = null;
    _load();
  }

  @override
  void didUpdateWidget(covariant NodeOutboxDetail old) {
    super.didUpdateWidget(old);
    final other = old.item.id != widget.item.id;
    if (other) _report = null;
    // The chain record appears while the report is on its way.
    if (other || old.item.status != widget.item.status) _load();
  }

  Future<void> _load() async {
    final version = ++_version;
    _error = null;
    final id = widget.item.outbound!.reportId;
    if (widget.item.outbound!.isMessage || id.isEmpty) return;
    final api = NodeScope.of(context).session.api;
    final res = await (_officer! ? api.approval(id) : api.run(id));
    if (!mounted || version != _version) return;
    setState(() {
      _error = res.error;
      if (res.ok) _report = res.data;
    });
  }

  void _retryLoad() {
    setState(() => _error = null);
    _load();
  }

  NodeInboundDownload? get _content {
    final r = _report;
    if (_officer != true || r == null || r.rawContent.isEmpty) return null;
    return NodeInboundDownload(
      reportId: widget.item.outbound!.reportId,
      format: effectiveReportFormat(r),
      content: r.rawContent,
    );
  }

  Future<void> _downloadPdf(NodeInboundDownload file) async {
    setState(() => _preparingPdf = true);
    await saveNodePdf(
      context,
      nodeReportContentSheet(
        context,
        item: widget.item,
        file: file,
        contentHash: _report?.contentHash ?? '',
      ),
      onSaveFile: widget.onSavePdf,
    );
    if (mounted) setState(() => _preparingPdf = false);
  }

  void _download(NodeInboundDownload file) {
    (widget.onSaveFile ?? downloadTextFile)(
      file.suggestedFilename,
      file.formattedText,
      file.mimeType,
    );
    AppSnackBar.success(
      context,
      context.l10n.embassyDeliveryDownloaded(file.suggestedFilename),
    );
  }

  @override
  Widget build(BuildContext context) {
    final e = widget.item.outbound!;
    final l = context.l10n;
    final run = _report;
    final content = _content;
    final anchorTx = e.anchorTx.isNotEmpty ? e.anchorTx : run?.anchorTx ?? '';
    final contentHash =
        e.contentHash.isNotEmpty ? e.contentHash : run?.contentHash ?? '';
    final format =
        e.format.isNotEmpty ? e.format : content?.normalizedFormat ?? '';
    return DeliveryReader(
      item: widget.item,
      compact: widget.compact,
      backLabel: widget.onBack == null ? null : l.embassyDeliveryBackToOutbox,
      onBack: widget.onBack,
      steps: _steps(context, e, anchorTx),
      checksLabel: l.embassyNodeNavDelivery,
      report: e.isMessage ? null : _reportPanel(context, content),
      facts: [
        // The recipient and the last activity are already under the title.
        if (e.agreementId.isNotEmpty) _agreementRow(context, e),
        if (format.isNotEmpty)
          NodeDetailRow(
            label: l.embassyAppFormatLabel,
            value: format.toUpperCase(),
          ),
        NodeDetailRow(
          label: l.embassyDeliveryPathAttempts,
          value: _attempts(e),
        ),
      ],
      technical: DeliveryTechnical(
        ids: [
          (l.embassyDeliveryPathEnvelopeID, e.envelopeId),
          (l.embassyAppSignReport, e.reportId),
          (l.embassyAgrSignAgreement, e.agreementId),
          (l.embassyAppRecipient, widget.item.address),
        ],
        hashes: [(l.embassyRunContentHash, contentHash)],
        hashNote: run == null ? null : _hashNote(context, run),
        transactions: [(l.embassyDeliveryPathHashRecord, anchorTx)],
      ),
    );
  }

  static String _attempts(NodeOutboxEnvelope e) =>
      '${e.attempts}/${e.maxAttempts}';

  /// A message is about an agreement, so it names it and leads there.
  NodeDetailRow _agreementRow(BuildContext context, NodeOutboxEnvelope e) {
    final l = context.l10n;
    final names = NodeNames.of(context);
    final name = e.isMessage ? names.template(agreementId: e.agreementId) : '';
    return NodeDetailRow(
      label: l.embassyAgrSignAgreement,
      value: name.isNotEmpty ? name : shortAddress(e.agreementId),
      action: !e.isMessage || names.agreement(e.agreementId) == null
          ? null
          : TextLinkButton(
              label: l.embassyAgrView,
              onPressed: () => context.goNode(
                '/agreements/${Uri.encodeComponent(e.agreementId)}',
              ),
            ),
    );
  }

  /// Whether the content still matches the hash it was approved with.
  Widget? _hashNote(BuildContext context, NodeRun run) {
    final c = context.colors;
    return switch (verifyReportContentHash(run)) {
      true => NodeStatusLabel(
          label: context.l10n.embassyTechHashesMatch,
          color: c.success,
          icon: LineIconGlyph.checkCircle,
        ),
      false => NodeStatusLabel(
          label: context.l10n.embassyTechHashesDiffer,
          color: c.error,
          icon: LineIconGlyph.alertCircle,
        ),
      null => null,
    };
  }

  Widget _reportPanel(BuildContext context, NodeInboundDownload? content) {
    final l = context.l10n;
    final note = _officer != true
        ? l.embassyRunDetailOnlyAnOfficerCanSeeTheReportContent
        : _report != null && content == null
            ? l.embassyAgrReportMissing
            : '';
    return DeliveryReport(
      content: content,
      actions: [
        if (content != null) ...[
          SecondaryButton(
            label: l.embassyAgrDownloadPdf,
            size: AppButtonSize.compact,
            icon: LineIconGlyph.download,
            isLoading: _preparingPdf,
            onPressed: _preparingPdf ? null : () => _downloadPdf(content),
          ),
          SecondaryButton(
            label: l.embassyInbDownloadCta,
            size: AppButtonSize.compact,
            icon: LineIconGlyph.download,
            onPressed: () => _download(content),
          ),
          if (NodeReportExcel.supports(content.normalizedFormat))
            NodeReportExcel(
              reportId: content.reportId,
              viewer: _report!.officeViewer,
            ),
        ],
      ],
      children: [
        if (note.isNotEmpty)
          Padding(
            padding: const EdgeInsets.symmetric(vertical: AppSpacing.x10),
            child: Text(note, style: context.type.small),
          ),
        if (_error case final error?)
          EmbassyErrorNote(error, onRetry: _retryLoad)
        else if (_officer == true && _report == null)
          const Padding(
            padding: EdgeInsets.symmetric(vertical: AppSpacing.x16),
            child: Center(child: AppSpinner()),
          ),
      ],
    );
  }

  List<DeliveryStep> _steps(
    BuildContext context,
    NodeOutboxEnvelope e,
    String anchorTx,
  ) {
    final l = context.l10n;
    // A report's finishedAt is the end of its run, not of its delivery.
    final first = e.isMessage ? e.startedAt : e.finishedAt ?? e.startedAt;
    return [
      DeliveryStep(
        e.isMessage
            ? l.embassyDeliveryPathMessageQueued
            : l.embassyDeliveryPathReportPrepared,
        first == null ? '' : deliveryTime(context, first, full: true),
        DeliveryStepState.done,
      ),
      if (anchorTx.isNotEmpty)
        DeliveryStep(
          l.embassyDeliveryPathHashWrittenOnChain,
          '',
          DeliveryStepState.done,
          tx: anchorTx,
        ),
      if (e.isDelivered)
        DeliveryStep(
          l.embassyDeliveryPathReceivedByThePeerNode,
          e.isMessage && e.finishedAt != null
              ? deliveryTime(context, e.finishedAt, full: true)
              : '',
          DeliveryStepState.done,
        )
      else if (e.isDead)
        DeliveryStep(
          l.embassyNotificationsNotDelivered,
          l.embassyDeliveryNoRetry(_attempts(e)),
          DeliveryStepState.problem,
          child: _retry(context, e),
        )
      else if (e.isPending || e.isDelivering)
        DeliveryStep(
          l.embassyNodeNavDelivery,
          [
            l.embassyDeliveryAttemptCount(_attempts(e)),
            if (e.isPending)
              e.nextAttemptAt == null
                  ? l.embassyOutboxDueNow
                  : l.embassyOutboxNextAttempt(
                      deliveryTime(context, e.nextAttemptAt, full: true),
                    ),
          ].join(' · '),
          DeliveryStepState.waiting,
          child: e.lastError.isEmpty ? null : _lastError(context, e),
        )
      else
        DeliveryStep(
          l.embassyNodeNavDelivery,
          nodeOutboxStatusLabel(context, e.status),
          e.status == 'tampered'
              ? DeliveryStepState.problem
              : DeliveryStepState.waiting,
          child: e.lastError.isEmpty ? null : _lastError(context, e),
        ),
    ];
  }

  Widget _lastError(BuildContext context, NodeOutboxEnvelope e) =>
      SelectableText(e.lastError, style: context.type.body);

  Widget _retry(BuildContext context, NodeOutboxEnvelope e) {
    final l = context.l10n;
    return Column(
      crossAxisAlignment: CrossAxisAlignment.start,
      children: [
        if (e.lastError.isNotEmpty) ...[
          _lastError(context, e),
          const Gap(AppSpacing.x12),
        ],
        if (widget.canRetry)
          PrimaryButton(
            label: l.embassyOutboxRetryCta,
            icon: LineIconGlyph.refresh,
            isLoading: widget.retrying,
            onPressed: widget.retrying ? null : widget.onRetry,
          )
        else
          Text(l.embassyOutboxOperatorOnlyRetry, style: context.type.small),
      ],
    );
  }
}
