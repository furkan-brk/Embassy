// Inbound report detail (F-UI-14 Adım 2, F-DLV-07/09, F-EXE-10, UC-15, UC-25):
// - Verification badges (anchor hash, schema, on-chain receipt/dispute, Lore)
// - Officer-only verified report download (+ paginated preview)
// - Officer-only local Lore toggle with explicit "data stays on this node" note
// - Officer-only manual dispute with EIP-712 ManualDispute local verification.
import 'package:agent_tale_core/agent_tale_core.dart';
import 'package:flutter/material.dart';

import '../../../model/node/node_delivery_models.dart';
import '../../../model/node/node_models.dart';
import '../../../service/node/node_api_delivery.dart';
import '../../../service/node/node_api_fed.dart';
import '../../../service/node/node_event_stream.dart';
import '../../widget/node/embassy_error_note.dart';
import '../../widget/node/node_agreement_widgets.dart';
import '../../widget/node/node_approval_widgets.dart';
import '../../widget/node/node_delivery_widgets.dart';
import '../../widget/node/node_link_terms.dart';
import '../../widget/node/node_role_labels.dart';
import '../../widget/node/node_scope.dart';

typedef NodeFileSaver = void Function(
  String filename,
  String content,
  String mimeType,
);

class NodeInboundDetailScreen extends StatefulWidget {
  const NodeInboundDetailScreen({
    super.key,
    required this.id,
    this.embedded = false,
    this.contentPageSize = 40,
    this.onSaveFile,
  });

  final String id;
  final bool embedded;
  final int contentPageSize;

  /// Optional file download hook (defaults to `downloadTextFile` on web).
  final NodeFileSaver? onSaveFile;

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
    final res =
        await NodeScope.of(context).session.api.previewInbound(r.reportId);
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

  String _downloadNotice = '';
  bool _downloading = false;

  bool _togglingLore = false;
  bool _enablingAgreementLore = false;
  String _loreNotice = '';

  bool _disputing = false;
  String _reasonHint = '';
  String _disputeNotice = '';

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

  Future<void> _download() async {
    final r = _report;
    if (r == null || !r.canDownload) return;
    setState(() {
      _downloading = true;
      _error = null;
      _downloadNotice = '';
    });
    final res =
        await NodeScope.of(context).session.api.downloadInbound(r.reportId);
    if (!mounted) return;
    if (!_officer || _report?.canDownload != true) {
      setState(() => _downloading = false);
      return;
    }
    if (!res.ok) {
      setState(() {
        _downloading = false;
        _error = res.error;
      });
      return;
    }
    final dl = res.data!;
    final text = dl.formattedText;
    final saver = widget.onSaveFile ?? downloadTextFile;
    saver(dl.suggestedFilename, text, dl.mimeType);
    setState(() {
      _downloading = false;
      _clearContent();
      _content = dl;
      _downloadNotice =
          context.l10n.embassyInbDownloadReady(dl.suggestedFilename);
    });
  }

  Future<void> _enableAgreementLore() async {
    final r = _report;
    if (r == null || r.agreementId.isEmpty) return;
    setState(() {
      _enablingAgreementLore = true;
      _error = null;
      _loreNotice = '';
    });
    final res = await NodeScope.of(context)
        .session
        .api
        .setAgreementLore(r.agreementId, enabled: true);
    if (!mounted) return;
    if (!res.ok) {
      setState(() {
        _enablingAgreementLore = false;
        _error = res.error;
      });
      return;
    }
    setState(() {
      _enablingAgreementLore = false;
      _agreementLoreEnabled = res.data ?? true;
      _loreNotice = context.l10n.embassyInbLoreAgreementEnabledNotice;
    });
  }

  Future<void> _toggleLore(bool enable) async {
    final r = _report;
    if (r == null || !r.canToggleLore) return;
    setState(() {
      _togglingLore = true;
      _error = null;
      _loreNotice = '';
    });
    final api = NodeScope.of(context).session.api;
    final res = enable
        ? await api.addInboundLore(r.reportId)
        : await api.removeInboundLore(r.reportId);
    if (!mounted) return;
    if (!res.ok) {
      setState(() {
        _togglingLore = false;
        _error = res.error;
      });
      return;
    }
    final lore = res.data!;
    setState(() {
      _togglingLore = false;
      _report = r.copyWith(loreStatus: lore.loreStatus);
      _loreNotice = enable
          ? context.l10n.embassyInbLoreAddedNotice(lore.chunks)
          : context.l10n.embassyInbLoreRemovedNotice;
    });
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
      _error = null;
      _reasonHint = '';
      _disputeNotice = '';
    });
    final done = await runNodeManualDispute(
      context,
      report: r,
      reason: reason,
      onError: (e) => _error = e,
    );
    if (!mounted) return;
    final l = context.l10n;
    setState(() {
      _disputing = false;
      if (done != null) {
        if (done.txHash.isNotEmpty) {
          _report = r.copyWith(manualDisputeTx: done.txHash);
          _disputeNotice = l.embassyInbDisputeConfirmedNotice(
            shortAddress(done.txHash),
          );
        } else if (done.taskId.isNotEmpty) {
          _disputeNotice = l.embassyInbDisputePendingNotice(done.taskId);
        } else {
          _report = r.copyWith(status: 'disputed');
          _disputeNotice = l.embassyInbDisputeRecordedNotice;
        }
      }
    });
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
                eyebrow: l.embassyNodeAppTitle,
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
      child: Column(
        crossAxisAlignment: CrossAxisAlignment.stretch,
        children: [
          ModulePageHeader(
            backLabel: widget.embedded ? null : l.embassyInbBackToList,
            onBack: () => context.backToNodeList('/inbound', const ['status']),
            eyebrow: widget.embedded ? '' : l.embassyNodeNavDelivery,
            title: DeliveryItem.received(r).title(context),
            subtitle: [
              if (r.sender.isNotEmpty)
                l.embassyInbSender(shortAddress(r.sender)),
              if (r.agreementId.isNotEmpty) shortAddress(r.agreementId),
              if (r.receivedAt != null)
                deliveryTime(context, r.receivedAt, full: true),
            ].join(' · '),
            subtitleStyle: context.type.small,
            actions: [
              FittedBox(
                fit: BoxFit.scaleDown,
                child: NodeInboundStatePill(r),
              ),
            ],
          ),
          if (_error != null) EmbassyErrorNote(_error!),
          if (_downloadNotice.isNotEmpty)
            InlineNote(_downloadNotice, tone: NoteTone.ok),
          if (_loreNotice.isNotEmpty)
            InlineNote(_loreNotice, tone: NoteTone.ok),
          if (_disputeNotice.isNotEmpty)
            InlineNote(_disputeNotice, tone: NoteTone.warn),
          if (!isOfficer)
            InlineNote(l.embassyInbDownloadOfficerOnly, tone: NoteTone.info),
          for (final v in r.violations)
            InlineNote(
              l.embassyRunViolation(v.kind, v.path),
              tone: NoteTone.warn,
            ),
          if (isOfficer) ...[
            ModuleSection(
              label: embassyText(context, 'Rapor içeriği', 'Report content'),
              child: Column(
                crossAxisAlignment: CrossAxisAlignment.stretch,
                children: [
                  if (!r.canDownload)
                    InlineNote(
                      l.embassyInbDownloadVerifiedOnly,
                      tone: NoteTone.warn,
                    ),
                  Align(
                    alignment: Alignment.centerLeft,
                    child: PrimaryButton(
                      label: l.embassyInbDownloadCta,
                      icon: LineIconGlyph.download,
                      isLoading: _downloading,
                      onPressed:
                          r.canDownload && !_downloading ? _download : null,
                    ),
                  ),
                  if (_previewing) const LinearProgressIndicator(),
                  if (_previewError != null)
                    EmbassyErrorNote(_previewError!, onRetry: _preview),
                  if (_content != null) ...[
                    const Gap(AppSpacing.x12),
                    NodePaginatedContentViewer(
                      rawContent: _content!.formattedText,
                      format: _content!.normalizedFormat,
                      pageSize: widget.contentPageSize,
                    ),
                  ],
                ],
              ),
            ),
          ],
          ModuleSection(
            label: l.embassyAppVerificationSection,
            child: NodeInboundVerificationBadges(report: r),
          ),
          if (isOfficer) ...[
            ModuleSection(
              label: l.embassyInbLoreSection,
              child: NodeInboundLorePanel(
                report: r,
                busy: _togglingLore,
                onToggle: _toggleLore,
                agreementLoreEnabled: _agreementLoreEnabled,
                enablingAgreementLore: _enablingAgreementLore,
                onEnableAgreementLore:
                    r.agreementId.isNotEmpty ? _enableAgreementLore : null,
              ),
            ),
            ModuleSection(
              label: l.embassyInbDisputeSection,
              child: _buildDisputeSection(context, r),
            ),
          ],
          DeliveryTechnicalDetails(
            children: [
              KeyValueList(
                adaptive: true,
                rows: [
                  (
                    l.embassyAppSignReport,
                    SelectableText(r.reportId, style: context.type.monoSmall),
                  ),
                  if (r.agreementId.isNotEmpty)
                    (
                      l.embassyAgrSignAgreement,
                      SelectableText(
                        r.agreementId,
                        style: context.type.monoSmall,
                      ),
                    ),
                  if (r.sender.isNotEmpty)
                    (
                      l.embassyInbSenderLabel,
                      SelectableText(r.sender, style: context.type.monoSmall),
                    ),
                  (l.embassyAppFormatLabel, Text(r.format.toUpperCase())),
                  (
                    l.embassyInbReceivedAtLabel,
                    Text(nodeDate(context, r.receivedAt)),
                  ),
                  if (r.receivedHash.isNotEmpty)
                    (
                      l.embassyInbReceivedHashLabel,
                      SelectableText(
                        r.receivedHash,
                        style: context.type.monoSmall,
                      ),
                    ),
                  if (r.recomputedHash.isNotEmpty)
                    (
                      l.embassyInbRecomputedHashLabel,
                      SelectableText(
                        r.recomputedHash,
                        style: context.type.monoSmall,
                      ),
                    ),
                  if (r.anchoredHash.isNotEmpty)
                    (
                      l.embassyInbAnchoredHashLabel,
                      SelectableText(
                        r.anchoredHash,
                        style: context.type.monoSmall,
                      ),
                    ),
                  if (r.receiptTx.isNotEmpty)
                    (
                      l.embassyInbReceiptTxLabel,
                      SelectableText(
                        r.receiptTx,
                        style: context.type.monoSmall,
                      ),
                    ),
                  if (r.disputeTx.isNotEmpty)
                    (
                      l.embassyInbDisputeTxLabel,
                      SelectableText(
                        r.disputeTx,
                        style: context.type.monoSmall,
                      ),
                    ),
                  if (r.manualDisputeTx.isNotEmpty)
                    (
                      l.embassyInbManualDisputeTxLabel,
                      SelectableText(
                        r.manualDisputeTx,
                        style: context.type.monoSmall,
                      ),
                    ),
                ],
              ),
            ],
          ),
        ],
      ),
    );
  }

  Widget _buildDisputeSection(BuildContext context, NodeInboundReport r) {
    final l = context.l10n;
    if (r.isDisputed || r.hasManualDispute) {
      return InlineNote(l.embassyInbDisputeAlreadyFinal, tone: NoteTone.error);
    }
    if (!r.canManualDispute) {
      return InlineNote(l.embassyInbDisputeCleanInfo, tone: NoteTone.info);
    }
    return Column(
      crossAxisAlignment: CrossAxisAlignment.stretch,
      children: [
        if (r.receiptTx.isEmpty) ...[
          InlineNote(l.embassyInbDisputeReceiptHint, tone: NoteTone.warn),
          const Gap(AppSpacing.x8),
        ],
        AppTextField(
          controller: _reason,
          label: l.embassyInbDisputeReasonLabel,
          maxLines: 3,
          minLines: 1,
          enabled: !_disputing,
          onChanged: (_) {
            if (_reasonHint.isNotEmpty) setState(() => _reasonHint = '');
          },
        ),
        if (_reasonHint.isNotEmpty) ...[
          const Gap(AppSpacing.x8),
          InlineNote(_reasonHint, tone: NoteTone.warn),
        ],
        const Gap(AppSpacing.x12),
        Align(
          alignment: Alignment.centerLeft,
          child: DestructiveButton(
            label: l.embassyInbDisputeCta,
            isLoading: _disputing,
            onPressed: _disputing ? null : _dispute,
          ),
        ),
      ],
    );
  }
}
