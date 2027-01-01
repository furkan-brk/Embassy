// Review of an agreement another organisation proposed: accept, reject or
// ask for a change, each signed by the Officer.
part of 'node_agreement_dialogs.dart';

/// Image 3 / F-UI-11 "Review incoming agreement" modal content.
class NodeReviewIncomingContent extends StatefulWidget {
  const NodeReviewIncomingContent({
    super.key,
    required this.agreement,
    this.peersByWallet = const {},
    this.directoryByWallet = const {},
    this.templatesByHash = const {},
    required this.onClose,
    required this.onDecided,
  });

  final NodeAgreement agreement;
  final Map<String, NodePeer> peersByWallet;
  final Map<String, NodeDirectoryEntry> directoryByWallet;
  final Map<String, NodeTemplate> templatesByHash;
  final VoidCallback onClose;
  final ValueChanged<NodeAgreement> onDecided;

  @override
  State<NodeReviewIncomingContent> createState() =>
      _NodeReviewIncomingContentState();
}

/// Which decision's fields are open; accepting has none.
enum _ReviewStep { overview, reject, change }

class _NodeReviewIncomingContentState extends State<NodeReviewIncomingContent> {
  final TextEditingController _reason = TextEditingController();
  final FocusNode _reasonFocus = FocusNode();
  late final TextEditingController _changeRuns = TextEditingController(
    text: widget.agreement.maxRuns > 0 ? '${widget.agreement.maxRuns}' : '',
  );
  late final String _proposedValidUntil = widget.agreement.validUntil == null
      ? ''
      : formatNodeIsoDate(nodeValidUntilDay(widget.agreement.validUntil));
  late final TextEditingController _changeValidUntil = TextEditingController(
    text: _proposedValidUntil,
  );
  _ReviewStep _step = _ReviewStep.overview;
  String _busy = '';

  /// The node's signature request did not match the terms on screen: a
  /// security warning, so it stays. Other failures go to the snackbar.
  NodeError? _mismatch;

  /// The decision waiting for its signature; shown over [_step], which keeps
  /// its fields for the way back.
  ({NodeTypedData data, Completer<String?> result})? _signing;

  @override
  void dispose() {
    // Closed while signing: nothing is sent.
    final result = _signing?.result;
    if (result != null && !result.isCompleted) result.complete(null);
    _reason.dispose();
    _reasonFocus.dispose();
    _changeRuns.dispose();
    _changeValidUntil.dispose();
    super.dispose();
  }

  Future<void> _decide(String decision) async {
    final a = widget.agreement;
    if (a.hasTermsMismatch) return;
    SnackBarService.clearError();
    setState(() {
      _busy = decision;
      _mismatch = null;
    });
    final reason = _reason.text.trim();
    Map<String, dynamic>? change;
    if (decision == 'change_request') {
      final runs = int.tryParse(_changeRuns.text.trim());
      final untilSec = parseNodeIsoDateEndOfDayUtc(_changeValidUntil.text);
      change = {
        if (reason.isNotEmpty) 'note': reason,
        if (runs != null && runs > 0 && runs != a.maxRuns) 'max_runs': runs,
        if (untilSec != null &&
            untilSec > 0 &&
            _changeValidUntil.text.trim() != _proposedValidUntil)
          'valid_until': untilSec,
      };
    }
    NodeError? error;
    final updated = await runNodeDecision(
      context,
      agreement: a,
      decision: decision,
      reason: reason,
      change: change,
      onError: (e) => error = e,
      sign: _signHere,
    );
    if (!mounted) return;
    if (updated != null) {
      // The signing step stays up while the dialog closes.
      widget.onDecided(updated);
      return;
    }
    setState(() {
      _busy = '';
      _signing = null;
      if (error?.code == NodeLocalError.digestMismatch) _mismatch = error;
    });
    if (error case final e? when _mismatch == null) {
      showEmbassyError(context, e);
    }
  }

  /// Shows the signature review in this dialog; null when the user goes back.
  Future<String?> _signHere(NodeTypedData data) {
    final result = Completer<String?>();
    setState(() => _signing = (data: data, result: result));
    WidgetsBinding.instance.addPostFrameCallback((_) {
      // The buttons sit at the end of the scroll; the review starts at the top.
      if (mounted) Scrollable.maybeOf(context)?.position.jumpTo(0);
    });
    return result.future;
  }

  void _openReject() {
    setState(() => _step = _ReviewStep.reject);
    WidgetsBinding.instance.addPostFrameCallback((_) {
      if (mounted) _reasonFocus.requestFocus();
    });
  }

  void _cancelStep() => setState(() {
        _step = _ReviewStep.overview;
        // A reason typed for a rejection must not travel with an acceptance.
        _reason.clear();
        _mismatch = null;
      });

  Widget _stepFields(BuildContext context, bool enabled) {
    final l = context.l10n;
    if (_step == _ReviewStep.reject) {
      return AppTextField(
        controller: _reason,
        label: l.embassyReviewRejectLabel,
        hint: l.embassyReviewRejectHint,
        enabled: enabled,
        focusNode: _reasonFocus,
        minLines: 1,
        maxLines: 3,
      );
    }
    final until = AppTextField(
      controller: _changeValidUntil,
      label: l.embassyProposeValidUntilLabel,
      hint: l.embassyProposeValidUntilHint,
      enabled: enabled,
    );
    final runs = AppTextField(
      controller: _changeRuns,
      label: l.embassyAgrSignMaxRuns,
      keyboardType: TextInputType.number,
      enabled: enabled,
    );
    return Column(
      crossAxisAlignment: CrossAxisAlignment.stretch,
      children: [
        LayoutBuilder(
          builder: (context, box) => _stacked(context, box)
              ? Column(
                  crossAxisAlignment: CrossAxisAlignment.stretch,
                  children: [until, const Gap(AppSpacing.x12), runs],
                )
              : Row(
                  crossAxisAlignment: CrossAxisAlignment.start,
                  children: [
                    Expanded(child: until),
                    const Gap(AppSpacing.x12),
                    Expanded(child: runs),
                  ],
                ),
        ),
        const Gap(AppSpacing.x12),
        AppTextField(
          controller: _reason,
          label: l.embassyAgrChangeNote,
          enabled: enabled,
          minLines: 1,
          maxLines: 3,
        ),
      ],
    );
  }

  /// The dialog is narrower than the mobile breakpoint even on a desktop, so
  /// the switch follows the room the buttons need, text size included.
  bool _stacked(BuildContext context, BoxConstraints box) =>
      box.maxWidth / MediaQuery.textScalerOf(context).scale(1) <
      AppSpacing.x120 * 4;

  Widget _footer(BuildContext context, bool canAct) => LayoutBuilder(
        builder: (context, box) {
          final stacked = _stacked(context, box);
          final buttons = _footerButtons(context, canAct, stacked);
          if (stacked) {
            return Column(
              crossAxisAlignment: CrossAxisAlignment.stretch,
              children: [
                for (final (i, b) in buttons.reversed.indexed) ...[
                  if (i > 0) const Gap(AppSpacing.x8),
                  b,
                ],
              ],
            );
          }
          return Row(
            children: [
              buttons.first,
              const Gap(AppSpacing.x8),
              const Spacer(),
              for (final (i, b) in buttons.skip(1).indexed) ...[
                if (i > 0) const Gap(AppSpacing.x8),
                b,
              ],
            ],
          );
        },
      );

  /// Leading button first, the main action last.
  List<Widget> _footerButtons(BuildContext context, bool canAct, bool expand) {
    final l = context.l10n;
    if (_step == _ReviewStep.overview) {
      return [
        SecondaryButton(
          label: l.embassyAgrReject,
          color: canAct ? context.colors.error : context.colors.textM,
          size: AppButtonSize.compact,
          expand: expand,
          onPressed: canAct ? _openReject : null,
        ),
        SecondaryButton(
          label: l.embassyAgrChange,
          color: canAct ? null : context.colors.textM,
          size: AppButtonSize.compact,
          expand: expand,
          onPressed:
              canAct ? () => setState(() => _step = _ReviewStep.change) : null,
        ),
        PrimaryButton(
          label: l.embassyReviewSignAccept,
          size: AppButtonSize.compact,
          expand: expand,
          isLoading: _busy == 'accept',
          onPressed: canAct ? () => _decide('accept') : null,
        ),
      ];
    }
    return [
      SecondaryButton(
        label: l.embassyReviewCancelStep,
        size: AppButtonSize.compact,
        expand: expand,
        onPressed: _busy.isEmpty ? _cancelStep : null,
      ),
      if (_step == _ReviewStep.reject)
        DestructiveButton(
          label: l.embassyAgrReject,
          size: AppButtonSize.compact,
          expand: expand,
          isLoading: _busy == 'reject',
          onPressed: canAct ? () => _decide('reject') : null,
        )
      else
        PrimaryButton(
          label: l.embassyReviewSendChange,
          size: AppButtonSize.compact,
          expand: expand,
          isLoading: _busy == 'change_request',
          onPressed: canAct ? () => _decide('change_request') : null,
        ),
    ];
  }

  @override
  Widget build(BuildContext context) {
    final l = context.l10n;
    final a = widget.agreement;
    final locked = a.hasTermsMismatch;
    final canAct = !locked && _busy.isEmpty;

    final proposerWallet =
        a.requester.isNotEmpty ? a.requester : a.counterparty;
    final proposerName = nodeResolvePeerLabel(
      proposerWallet,
      fallbackName:
          a.requesterName.isNotEmpty ? a.requesterName : a.counterpartyName,
      peers: widget.peersByWallet,
      directory: widget.directoryByWallet,
    );
    final tpl = nodeResolveTemplate(a, widget.templatesByHash);
    final signing = _signing;
    if (signing != null) {
      final session = NodeScope.of(context).session;
      return SignSummarySheet.step(
        data: signing.data,
        wallet: session.wallet,
        signer: session.address,
        what: nodeDecisionLabel(context, _busy),
        summary: [
          (l.embassyAgrCounterparty, proposerName),
          (l.embassyAgrTemplate, nodeAgreementTemplateTitle(a, tpl)),
        ],
        onSigned: signing.result.complete,
        onBack: () => signing.result.complete(null),
        onClose: widget.onClose,
      );
    }
    final templateHashOk =
        tpl != null ? tpl.hashVerified : a.templateHash.isNotEmpty;
    final policy = nodeConditionsPolicyParts(context, a.conditions);

    final warnings = <Widget>[
      if (locked)
        InlineNote(
          a.termsMismatch.isNotEmpty
              ? '${l.embassyAgrMismatch(a.termsMismatch)} ${l.embassyReviewHashMismatchLock}'
              : l.embassyReviewHashMismatchLock,
          tone: NoteTone.error,
        ),
      if (!templateHashOk)
        InlineNote(l.embassyReviewTemplateMismatch, tone: NoteTone.error),
      if (a.proposeTx.isEmpty)
        InlineNote(l.embassyReviewTxPendingOnMonad, tone: NoteTone.warn),
      for (final issue in a.feasibility) InlineNote(issue, tone: NoteTone.warn),
      if (_mismatch case final e?) EmbassyErrorNote(e),
    ];

    return Column(
      crossAxisAlignment: CrossAxisAlignment.stretch,
      children: [
        Row(
          children: [
            Expanded(
              child: Semantics(
                header: true,
                child: Text(l.embassyReviewTitle, style: context.type.h3),
              ),
            ),
            const Gap(AppSpacing.x12),
            AppIconButton(
              icon: LineIconGlyph.close,
              tooltip: l.embassyProposeCloseTooltip,
              onPressed: _busy.isEmpty ? widget.onClose : null,
            ),
          ],
        ),
        const Gap(AppSpacing.x4),
        Align(
          alignment: AlignmentDirectional.centerStart,
          child: NodeAgreementStatusPill(a),
        ),
        const Gap(AppSpacing.x16),
        KeyValueList(
          adaptive: true,
          rows: [
            (l.embassyReviewProposedBy, Text(proposerName)),
            (
              l.embassyReviewTemplateCard,
              Text(nodeAgreementTemplateTitle(a, tpl)),
            ),
            if (a.proposedAt != null)
              (
                l.embassyReviewProposedOn,
                Text(
                  l.embassyUiUtc(
                    DateFormat.yMd(l.localeName)
                        .add_Hm()
                        .format(a.proposedAt!.toUtc()),
                  ),
                ),
              ),
            (
              l.embassyProposeValidUntilLabel,
              Text(formatNodeIsoDate(nodeValidUntilDay(a.validUntil))),
            ),
            (l.embassyAgrSignMaxRuns, Text(a.maxRuns.toString())),
            if (a.schedule.isNotEmpty) (l.embassyAgrSchedule, Text(a.schedule)),
            (
              l.embassyReviewEgressPolicy,
              Column(
                crossAxisAlignment: CrossAxisAlignment.start,
                children: [
                  for (final rule in policy.isEmpty ? const ['—'] : policy)
                    Text(rule),
                ],
              ),
            ),
          ],
        ),
        DeliveryTechnicalDetails(
          DeliveryTechnical(
            ids: [
              (l.embassyAgrSignAgreement, a.id),
              (l.embassyReviewProposedBy, proposerWallet),
            ],
            hashes: [
              (l.embassyReviewTemplateCard, a.templateHash),
              (l.embassyAgrTermsHash, a.termsHash),
            ],
            transactions: [(l.embassyAgrTxProposed, a.proposeTx)],
          ),
        ),
        ...warnings,
        if (_step != _ReviewStep.overview) ...[
          const Gap(AppSpacing.x16),
          _stepFields(context, canAct),
        ],
        const Gap(AppSpacing.x20),
        _footer(context, canAct),
      ],
    );
  }
}
