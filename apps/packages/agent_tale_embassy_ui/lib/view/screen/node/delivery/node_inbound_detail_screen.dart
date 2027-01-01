// Inbound report detail (F-UI-14 Adım 2, F-DLV-07/09, F-EXE-10, UC-15, UC-25):
// - Delivery path (anchor hash, schema, on-chain receipt/dispute)
// - Officer-only verified report download (+ paginated preview)
// - Officer-only local Lore toggle with explicit "data stays on this node" note
// - Officer-only manual dispute with EIP-712 ManualDispute local verification.
import 'package:agent_tale_core/agent_tale_core.dart';
import 'package:flutter/material.dart';

import '../../../../model/node/node_delivery_models.dart';
import '../../../../model/node/node_models.dart';
import '../../../../service/node/node_api_delivery.dart';
import '../../../../service/node/node_api_fed.dart';
import '../../../../service/node/node_event_stream.dart';
import '../../../widget/node/common/embassy_error_note.dart';
import '../../../widget/node/common/node_design.dart';
import '../../../widget/node/common/node_detail_row.dart';
import '../../../widget/node/common/node_feedback.dart';
import '../../../widget/node/common/node_pdf_download.dart';
import '../../../widget/node/delivery/node_delivery_path.dart';
import '../../../widget/node/delivery/node_delivery_widgets.dart';
import '../../../widget/node/delivery/node_report_content_sheet.dart';
import '../../../widget/node/delivery/node_report_excel.dart';
import '../../../widget/node/shell/node_role_labels.dart';
import '../../../widget/node/shell/node_scope.dart';

export '../../../widget/node/delivery/node_delivery_path.dart'
    show NodeFileSaver;

class NodeInboundDetailScreen extends StatefulWidget {
  const NodeInboundDetailScreen({
    super.key,
    required this.id,
    this.embedded = false,
    this.contentPageSize = 40,
    this.onSaveFile,
    this.onSavePdf,
  });

  final String id;
  final bool embedded;
  final int contentPageSize;

  /// Optional file download hook (defaults to `downloadTextFile` on web).
  final NodeFileSaver? onSaveFile;
  final NodeSaveBytes? onSavePdf;

  @override
  State<NodeInboundDetailScreen> createState() =>
      _NodeInboundDetailScreenState();
}

class _NodeInboundDetailScreenState extends State<NodeInboundDetailScreen> {
  final _reason = TextEditingController();
  NodeInboundReport? _report;
  bool? _agreementLoreEnabled;
  NodeError? _error;

  NodeInboundDownload? _content;
  NodeError? _previewError;
  int _loadVersion = 0;
  int _previewVersion = 0;
  bool _previewing = false;
  bool _officer = false;

  Future<void> _preview() async {
    final r = _report;
    if (!_officer || r == null || !r.canDownload || _previewing) return;
    final version = ++_previewVersion;
    setState(() {
      _previewing = true;
      _previewError = null;
    });
    final res = await NodeScope.of(
      context,
    ).session.api.previewInbound(r.reportId);
    if (!mounted || version != _previewVersion) return;
    setState(() {
      _previewing = false;
      _previewError = res.error;
      _content = res.ok ? res.data : null;
    });
  }

  void _clearContent() {
    _previewVersion++;
    _previewing = false;
    _previewError = null;
    _content = null;
  }

  /// Which file is being prepared.
  ({bool pdf})? _downloading;

  bool _togglingLore = false;
  bool _enablingAgreementLore = false;

  bool _disputing = false;
  String _reasonHint = '';

  NodeLiveRefresher? _live;

  bool _isOfficer(BuildContext context) =>
      NodeScope.of(context).session.roles.contains(NodeRole.officer);

  @override
  void didChangeDependencies() {
    super.didChangeDependencies();
    final officer = _isOfficer(context);
    if (officer != _officer) {
      _officer = officer;
      _clearContent();
      if (officer && _report != null) _preview();
    }
    if (_live == null) {
      _live = NodeLiveRefresher(
        stream: NodeScope.of(context).events,
        matches: (e) {
          if (!isInboundEvent(e)) return false;
          final ref = e.refs['report_id'] ?? e.refs['report_uid'] ?? '';
          return ref.isEmpty || ref == widget.id;
        },
        debounce: Duration.zero,
        onRefresh: _load,
      );
      _load();
    }
  }

  @override
  void dispose() {
    _live?.cancel();
    _reason.dispose();
    super.dispose();
  }

  Future<void> _load() async {
    final api = NodeScope.of(context).session.api;
    final version = ++_loadVersion;
    final res = await api.inboundReport(widget.id);
    if (!mounted || version != _loadVersion) return;
    if (!res.ok) {
      setState(() {
        _clearContent();
        _report = null;
        _error = res.error;
      });
      return;
    }
    final report = res.data!;
    setState(() {
      if (!report.canDownload || _report?.anchoredHash != report.anchoredHash) {
        _clearContent();
      }
      _report = report;
      _error = null;
    });
    if (_content == null && _previewError == null) _preview();
    if (_officer && report.agreementId.isNotEmpty) {
      final agr = await api.agreement(report.agreementId);
      if (mounted && version == _loadVersion && agr.ok && agr.data != null) {
        setState(() => _agreementLoreEnabled = agr.data!.loreEnabled);
      }
    }
  }

  /// Both files come from the node's download, which writes the audit entry.
  Future<void> _download({bool pdf = false}) async {
    final r = _report;
    if (r == null || !r.canDownload || _downloading != null) return;
    setState(() => _downloading = (pdf: pdf));
    final res = await NodeScope.of(
      context,
    ).session.api.downloadInbound(r.reportId);
    if (!mounted) return;
    if (!_officer || _report?.canDownload != true) {
      setState(() => _downloading = null);
      return;
    }
    if (!res.ok) {
      setState(() => _downloading = null);
      showEmbassyError(context, res.error!);
      return;
    }
    final dl = res.data!;
    if (pdf) {
      await saveNodePdf(
        context,
        nodeReportContentSheet(
          context,
          item: DeliveryItem.received(r),
          file: dl,
          contentHash: r.anchoredHash,
        ),
        onSaveFile: widget.onSavePdf,
      );
      if (mounted) setState(() => _downloading = null);
      return;
    }
    final text = dl.formattedText;
    final saver = widget.onSaveFile ?? downloadTextFile;
    saver(dl.suggestedFilename, text, dl.mimeType);
    setState(() {
      _downloading = null;
      _clearContent();
      _content = dl;
    });
    AppSnackBar.success(
      context,
      context.l10n.embassyInbDownloadReady(dl.suggestedFilename),
    );
  }

  Future<void> _enableAgreementLore() async {
    final r = _report;
    if (r == null || r.agreementId.isEmpty) return;
    setState(() => _enablingAgreementLore = true);
    final res = await NodeScope.of(
      context,
    ).session.api.setAgreementLore(r.agreementId, enabled: true);
    if (!mounted) return;
    if (!res.ok) {
      setState(() => _enablingAgreementLore = false);
      showEmbassyError(context, res.error!);
      return;
    }
    setState(() {
      _enablingAgreementLore = false;
      _agreementLoreEnabled = res.data ?? true;
    });
    AppSnackBar.success(
      context,
      context.l10n.embassyInbLoreAgreementEnabledNotice,
    );
  }

  Future<void> _toggleLore(bool enable) async {
    final r = _report;
    if (r == null || !r.canToggleLore) return;
    setState(() => _togglingLore = true);
    final api = NodeScope.of(context).session.api;
    final res = enable
        ? await api.addInboundLore(r.reportId)
        : await api.removeInboundLore(r.reportId);
    if (!mounted) return;
    if (!res.ok) {
      setState(() => _togglingLore = false);
      showEmbassyError(context, res.error!);
      return;
    }
    final lore = res.data!;
    setState(() {
      _togglingLore = false;
      _report = r.copyWith(loreStatus: lore.loreStatus);
    });
    AppSnackBar.success(
      context,
      enable
          ? context.l10n.embassyInbLoreAddedNotice(lore.chunks)
          : context.l10n.embassyInbLoreRemovedNotice,
    );
  }

  Future<void> _dispute() async {
    final r = _report;
    if (r == null || !r.canManualDispute) return;
    final reason = _reason.text.trim();
    if (reason.isEmpty) {
      setState(
        () => _reasonHint = context.l10n.embassyInbDisputeReasonRequired,
      );
      return;
    }
    setState(() {
      _disputing = true;
      _reasonHint = '';
    });
    NodeError? error;
    final done = await runNodeManualDispute(
      context,
      report: r,
      reason: reason,
      onError: (e) => error = e,
    );
    if (!mounted) return;
    final l = context.l10n;
    setState(() {
      _disputing = false;
      if (done == null) return;
      if (done.txHash.isNotEmpty) {
        _report = r.copyWith(manualDisputeTx: done.txHash);
      } else if (done.taskId.isEmpty) {
        _report = r.copyWith(status: 'disputed');
      }
    });
    if (error case final e?) showEmbassyError(context, e);
    if (done == null) return;
    AppSnackBar.warning(
      context,
      done.txHash.isNotEmpty
          ? l.embassyInbDisputeConfirmedNotice(shortAddress(done.txHash))
          : done.taskId.isNotEmpty
              ? l.embassyInbDisputePendingNotice(done.taskId)
              : l.embassyInbDisputeRecordedNotice,
    );
  }

  Widget _frame({required Widget child}) {
    if (widget.embedded) return child;
    return ModulePage(child: child);
  }

  @override
  Widget build(BuildContext context) {
    final l = context.l10n;
    final r = _report;
    if (r == null) {
      return _frame(
        child: Column(
          crossAxisAlignment: CrossAxisAlignment.stretch,
          children: [
            if (!widget.embedded)
              ModulePageHeader(
                eyebrow: '',
                title: l.embassyInbBackToList,
                backLabel: l.embassyInbBackToList,
                onBack: () =>
                    context.backToNodeList('/inbound', const ['status']),
              ),
            _error != null
                ? EmbassyErrorNote(_error!, onRetry: _load)
                : const ModuleStateView(
                    kind: ModuleStateKind.loading,
                    eyebrow: '',
                  ),
          ],
        ),
      );
    }

    final isOfficer = _isOfficer(context);
    return _frame(
      child: DeliveryReader(
        item: DeliveryItem.received(r),
        compact: widget.embedded,
        backLabel: widget.embedded ? null : l.embassyInbBackToList,
        onBack: () => context.backToNodeList('/inbound', const ['status']),
        steps: inboundDeliverySteps(
          context,
          r,
          decision: isOfficer && r.canManualDispute ? _disputeForm(r) : null,
        ),
        report: _reportPanel(context, r, isOfficer),
        facts: [
          // Who sent it and when is already under the title.
          if (r.agreementId.isNotEmpty)
            NodeDetailRow(
              label: l.embassyAgrSignAgreement,
              value: shortAddress(r.agreementId),
            ),
          NodeDetailRow(
            label: l.embassyAppFormatLabel,
            value: r.format.toUpperCase(),
          ),
          if (r.canToggleLore) _loreRow(context, r, isOfficer),
        ],
        technical: DeliveryTechnical(
          ids: [
            (l.embassyAppSignReport, r.reportId),
            (l.embassyAgrSignAgreement, r.agreementId),
            (l.embassyInbSenderLabel, r.sender),
          ],
          hashes: [
            (l.embassyInbReceivedHashLabel, r.receivedHash),
            (l.embassyInbRecomputedHashLabel, r.recomputedHash),
            (l.embassyInbAnchoredHashLabel, r.anchoredHash),
          ],
          hashNote: _hashNote(context, r),
          transactions: [
            (l.embassyInbReceiptTxLabel, r.receiptTx),
            (l.embassyInbDisputeTxLabel, r.disputeTx),
            (l.embassyInbManualDisputeTxLabel, r.manualDisputeTx),
          ],
        ),
      ),
    );
  }

  /// Whether the received, recomputed and on-chain hashes agree.
  Widget _hashNote(BuildContext context, NodeInboundReport r) {
    final l = context.l10n;
    final c = context.colors;
    final (label, color, icon) = switch (r.hashesMatch) {
      true => (l.embassyTechHashesMatch, c.success, LineIconGlyph.checkCircle),
      false => (l.embassyTechHashesDiffer, c.error, LineIconGlyph.alertCircle),
      null => (l.embassyInbBadgeHashPending, c.textM, LineIconGlyph.clock),
    };
    return NodeStatusLabel(label: label, color: color, icon: icon);
  }

  Widget _reportPanel(
    BuildContext context,
    NodeInboundReport r,
    bool isOfficer,
  ) {
    final l = context.l10n;

    Widget small(String text) => Padding(
          padding: const EdgeInsets.symmetric(vertical: AppSpacing.x10),
          child: Text(text, style: context.type.small),
        );
    if (!isOfficer) {
      return DeliveryReport(children: [small(l.embassyInbDownloadOfficerOnly)]);
    }
    if (!r.canDownload) {
      return DeliveryReport(
        children: [small(l.embassyInbDownloadVerifiedOnly)],
      );
    }
    return DeliveryReport(
      pageSize: widget.contentPageSize,
      content: _content,
      actions: [
        SecondaryButton(
          label: l.embassyAgrDownloadPdf,
          size: AppButtonSize.compact,
          icon: LineIconGlyph.download,
          isLoading: _downloading?.pdf == true,
          onPressed: _downloading != null ? null : () => _download(pdf: true),
        ),
        SecondaryButton(
          label: l.embassyInbDownloadCta,
          size: AppButtonSize.compact,
          icon: LineIconGlyph.download,
          isLoading: _downloading?.pdf == false,
          onPressed: _downloading != null ? null : _download,
        ),
        if (NodeReportExcel.supports(r.format))
          NodeReportExcel(
            reportId: r.reportId,
            viewer: r.officeViewer,
            inbound: true,
          ),
      ],
      children: [
        if (_previewing)
          const Padding(
            padding: EdgeInsets.symmetric(vertical: AppSpacing.x16),
            child: Center(child: AppSpinner()),
          ),
        if (_previewError != null)
          EmbassyErrorNote(_previewError!, onRetry: _preview),
      ],
    );
  }

  /// Whether the report is searchable on this node, and the one action for it.
  NodeDetailRow _loreRow(
    BuildContext context,
    NodeInboundReport r,
    bool isOfficer,
  ) {
    final l = context.l10n;
    // Lore must be allowed on the agreement before a report can be added.
    final off = _agreementLoreEnabled == false && !r.inLore;
    final (label, busy, action) = off
        ? (
            l.embassyInbLoreEnableAgreementCta,
            _enablingAgreementLore,
            _enableAgreementLore,
          )
        : (
            r.inLore
                ? l.embassyInboundDetailRemoveFromLore
                : l.embassyInboundDetailAddToLore,
            _togglingLore,
            () => _toggleLore(!r.inLore),
          );
    return NodeDetailRow(
      label: l.navLore,
      value: off
          ? l.embassyInbLoreOffForAgreement
          : r.inLore
              ? l.embassyInbBadgeInLore
              : l.embassyInbBadgeNotInLore,
      note: l.embassyInbLoreStaysHere,
      action: !isOfficer || (off && r.agreementId.isEmpty)
          ? null
          : TextLinkButton(
              label: label,
              destructive: !off && r.inLore,
              isLoading: busy,
              onPressed: busy ? null : action,
            ),
    );
  }

  Widget _disputeForm(NodeInboundReport r) {
    final l = context.l10n;
    final field = AppTextField(
      controller: _reason,
      label: l.embassyInbDisputeReasonLabel,
      errorText: _reasonHint.isEmpty ? null : _reasonHint,
      dense: widget.embedded,
      maxLines: widget.embedded ? 1 : 3,
      minLines: 1,
      enabled: !_disputing,
      onChanged: (_) {
        if (_reasonHint.isNotEmpty) setState(() => _reasonHint = '');
      },
    );
    final button = DestructiveButton(
      label: l.embassyInbDisputeCta,
      size: widget.embedded ? AppButtonSize.compact : AppButtonSize.normal,
      isLoading: _disputing,
      onPressed: _disputing ? null : _dispute,
    );
    return Column(
      crossAxisAlignment: CrossAxisAlignment.stretch,
      children: [
        if (r.receiptTx.isEmpty) ...[
          Text(l.embassyInbDisputeReceiptHint, style: context.type.small),
          const Gap(AppSpacing.x6),
        ],
        if (widget.embedded)
          Row(
            children: [
              Expanded(child: field),
              const Gap(AppSpacing.x10),
              button,
            ],
          )
        else ...[
          field,
          const Gap(AppSpacing.x12),
          Align(alignment: Alignment.centerLeft, child: button),
        ],
      ],
    );
  }
}
