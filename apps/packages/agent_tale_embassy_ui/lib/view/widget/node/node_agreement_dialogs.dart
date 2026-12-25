// Agreement modal flows (F-UI-10, F-UI-11):
// - Fig 21: 4-step "Propose a report agreement" wizard (Template → Terms →
//   Review → Sign) with live client-side termsHash computation and full value
//   preservation when moving back.
// - Image 3: "Review incoming agreement" Provider Officer decision modal with
//   local hash verification, feasibility warnings, TERMS_MISMATCH safety lock,
//   a reject and a change-request step, and EIP-712 signing.
import 'package:agent_tale_core/agent_tale_core.dart';
import 'package:flutter/material.dart';

import '../../../model/node/node_fed_models.dart';
import '../../../model/node/node_models.dart';
import '../../../service/node/node_api_fed.dart';
import '../../../service/node/node_session.dart';
import '../../../service/node/node_wallet.dart';
import 'embassy_error_note.dart';
import 'node_agreement_widgets.dart';
import 'node_delivery_path.dart';
import 'node_design.dart';
import 'node_expandable_section.dart';
import 'node_role_labels.dart';
import 'node_scope.dart';

/// Parses `YYYY-MM-DD` into Unix seconds at 23:59:59 UTC of that calendar day.
/// Returns null if the string is malformed or not a real calendar date.
int? parseNodeIsoDateEndOfDayUtc(String raw) {
  final m = RegExp(r'^(\d{4})-(\d{2})-(\d{2})$').firstMatch(raw.trim());
  if (m == null) return null;
  final year = int.parse(m.group(1)!);
  final month = int.parse(m.group(2)!);
  final day = int.parse(m.group(3)!);
  if (month < 1 || month > 12 || day < 1 || day > 31) return null;
  final dt = DateTime.utc(year, month, day, 23, 59, 59);
  if (dt.year != year || dt.month != month || dt.day != day) return null;
  return dt.millisecondsSinceEpoch ~/ 1000;
}

/// Opens the Fig 21 four-step "Propose a report agreement" modal dialog.
/// Returns the newly proposed [NodeAgreement] when signed & submitted, or null.
Future<NodeAgreement?> showNodeProposeAgreementDialog(
  BuildContext context, {
  DateTime Function()? now,
  String? initialTemplateHash,
  String? initialProvider,
}) {
  final scope = NodeScope.of(context);
  return showAppDialog<NodeAgreement>(
    context: context,
    builder: (ctx) => _EmbassyModalFrame(
      scope: scope,
      maxWidth: 860,
      fixedHeight: 660,
      child: NodeProposeWizardContent(
        now: now,
        initialTemplateHash: initialTemplateHash,
        initialProvider: initialProvider,
        isDialog: true,
        onCancel: () => Navigator.of(ctx).pop(),
        onCreated: (agreement) => Navigator.of(ctx).pop(agreement),
      ),
    ),
  );
}

/// Opens the Image 3 "Review incoming agreement" modal dialog for a Provider
/// Officer. Returns the updated [NodeAgreement] after Accept / Reject /
/// Request changes, or null if closed without a decision.
Future<NodeAgreement?> showNodeReviewIncomingDialog(
  BuildContext context, {
  required NodeAgreement agreement,
  Map<String, NodePeer> peersByWallet = const {},
  Map<String, NodeDirectoryEntry> directoryByWallet = const {},
  Map<String, NodeTemplate> templatesByHash = const {},
}) {
  final scope = NodeScope.of(context);
  return showAppDialog<NodeAgreement>(
    context: context,
    builder: (ctx) => _EmbassyModalFrame(
      scope: scope,
      maxWidth: 620,
      child: NodeReviewIncomingContent(
        agreement: agreement,
        peersByWallet: peersByWallet,
        directoryByWallet: directoryByWallet,
        templatesByHash: templatesByHash,
        onClose: () => Navigator.of(ctx).pop(),
        onDecided: (updated) => Navigator.of(ctx).pop(updated),
      ),
    ),
  );
}

class _EmbassyModalFrame extends StatelessWidget {
  const _EmbassyModalFrame({
    required this.scope,
    required this.maxWidth,
    this.fixedHeight,
    required this.child,
  });

  final NodeScope scope;
  final double maxWidth;
  final double? fixedHeight;
  final Widget child;

  @override
  Widget build(BuildContext context) {
    final width = AppBreakpoints.dialogWidth(context, max: maxWidth);
    return LayoutBuilder(
      builder: (context, viewport) {
        final mobile = AppBreakpoints.isMobile(viewport.maxWidth);
        final availH = (viewport.maxHeight - AppSpacing.x32).clamp(
          280.0,
          double.infinity,
        );
        final targetH = fixedHeight != null && !mobile
            ? (fixedHeight! > availH ? availH : fixedHeight!)
            : null;
        return Center(
          child: Padding(
            padding: const EdgeInsets.all(AppSpacing.x16),
            child: ConstrainedBox(
              constraints: BoxConstraints(
                maxWidth: width,
                maxHeight: availH,
              ),
              child: SizedBox(
                width: width,
                height: targetH,
                child: ClipRRect(
                  borderRadius: BorderRadius.circular(AppRadius.xl),
                  child: NodeDesign(
                    child: NodeScope(
                      session: scope.session,
                      events: scope.events,
                      routePrefix: scope.routePrefix,
                      child: Builder(
                        builder: (innerCtx) {
                          final c = innerCtx.colors;
                          return DecoratedBox(
                            decoration: BoxDecoration(
                              color: c.elevated,
                              borderRadius: BorderRadius.circular(AppRadius.xl),
                              border: Border.all(color: c.border),
                              boxShadow: AppShadows.lg(innerCtx),
                            ),
                            child: fixedHeight != null
                                ? Padding(
                                    padding: const EdgeInsets.symmetric(
                                      horizontal: AppSpacing.x24,
                                      vertical: AppSpacing.x18,
                                    ),
                                    child: child,
                                  )
                                : SingleChildScrollView(
                                    padding: const EdgeInsets.all(
                                      AppSpacing.x24,
                                    ),
                                    child: child,
                                  ),
                          );
                        },
                      ),
                    ),
                  ),
                ),
              ),
            ),
          ),
        );
      },
    );
  }
}

/// Four-step agreement proposal wizard shared by the Fig 21 modal dialog and
/// the `/agreements/new` route (`NodeProposeScreen`).
class NodeProposeWizardContent extends StatefulWidget {
  const NodeProposeWizardContent({
    super.key,
    this.now,
    this.initialTemplateHash,
    this.initialProvider,
    this.isDialog = false,
    this.onCancel,
    this.onCreated,
  });

  /// Test seam for current time when computing default and validating dates.
  final DateTime Function()? now;
  final String? initialTemplateHash;

  /// Partner wallet selected at first; ignored when it is not trusted.
  final String? initialProvider;
  final bool isDialog;
  final VoidCallback? onCancel;
  final ValueChanged<NodeAgreement>? onCreated;

  @override
  State<NodeProposeWizardContent> createState() =>
      _NodeProposeWizardContentState();
}

class _NodeProposeWizardContentState extends State<NodeProposeWizardContent> {
  int _step = 0;
  List<NodePeer>? _peers;
  List<NodeTemplate>? _templates;
  String? _provider;
  NodeTemplate? _template;

  late final TextEditingController _validUntil = TextEditingController(
    text: formatNodeIsoDate(_clock().add(const Duration(days: 30))),
  );
  final TextEditingController _runs = TextEditingController(text: '8');
  final TextEditingController _schedule = TextEditingController();
  final TextEditingController _maxBytes = TextEditingController(text: '65536');
  final TextEditingController _forbidden = TextEditingController();
  final TextEditingController _minGroup = TextEditingController();
  final TextEditingController _tools = TextEditingController();

  NodeConditions _conditions = const NodeConditions();
  bool _showAdvanced = false;
  NodeDraftRequest? _req;
  NodeDraft? _draft;
  List<DraftCheck> _checks = const [];
  NodeError? _error;
  bool _busy = false;
  bool _switchingNetwork = false;
  bool _invalid = false;

  DateTime _clock() => (widget.now ?? DateTime.now)();

  @override
  void didChangeDependencies() {
    super.didChangeDependencies();
    if (_peers == null) _load();
  }

  @override
  void dispose() {
    _validUntil.dispose();
    _runs.dispose();
    _schedule.dispose();
    _maxBytes.dispose();
    _forbidden.dispose();
    _minGroup.dispose();
    _tools.dispose();
    super.dispose();
  }

  Future<void> _load() async {
    _peers = const [];
    final api = NodeScope.of(context).session.api;
    final p = await api.peers();
    final t = await api.templates();
    if (!mounted) return;
    final trusted = [
      for (final x in p.data ?? const <NodePeer>[])
        if (x.trust == PeerTrust.trusted) x,
    ];
    final tpls = t.data ?? const <NodeTemplate>[];
    final preferred = widget.initialTemplateHash == null
        ? null
        : tpls
            .where((x) => sameHex(x.templateHash, widget.initialTemplateHash!))
            .firstOrNull;
    setState(() {
      _error = p.error ?? t.error;
      _peers = trusted;
      _templates = tpls;
      _provider ??= (trusted
                  .where((x) => sameHex(x.wallet, widget.initialProvider ?? ''))
                  .firstOrNull ??
              trusted.firstOrNull)
          ?.wallet;
      _template ??= preferred ??
          tpls.where((x) => x.hashVerified).firstOrNull ??
          (tpls.isNotEmpty ? tpls.first : null);
    });
  }

  List<String> _splitCsv(String raw) => [
        for (final part in raw.split(','))
          if (part.trim().isNotEmpty) part.trim(),
      ];

  void _syncAdvancedConditions() {
    setState(() {
      _conditions = _conditions.copyWith(
        maxBytes: int.tryParse(_maxBytes.text.trim()) ?? 65536,
        forbiddenFields: _splitCsv(_forbidden.text),
        minGroupSize: int.tryParse(_minGroup.text.trim()) ?? 0,
        requiredTools: _splitCsv(_tools.text),
      );
    });
  }

  Future<void> _pickValidUntilDate() async {
    final now = _clock();
    final currentSec = parseNodeIsoDateEndOfDayUtc(_validUntil.text);
    final initial = currentSec != null
        ? nodeValidUntilDay(
            DateTime.fromMillisecondsSinceEpoch(currentSec * 1000),
          )!
        : now.add(const Duration(days: 30));
    final first = DateTime(now.year, now.month, now.day + 1);
    final last = DateTime(now.year + 5, 12, 31);
    final clamped = initial.isBefore(first)
        ? first
        : (initial.isAfter(last) ? last : initial);
    final picked = await showDatePicker(
      context: context,
      initialDate: clamped,
      firstDate: first,
      lastDate: last,
    );
    if (picked == null || !mounted) return;
    setState(() {
      _validUntil.text = formatNodeIsoDate(picked);
      _invalid = false;
    });
  }

  String _liveTermsHash(BuildContext context) {
    final provider = _provider ?? '';
    final tplHash = _template?.templateHash ?? '';
    if (provider.isEmpty || tplHash.isEmpty) return '—';
    final validUntil = parseNodeIsoDateEndOfDayUtc(_validUntil.text) ?? 0;
    final maxRuns = int.tryParse(_runs.text.trim()) ?? 0;
    final requester = NodeScope.of(context).session.nodeAddress ??
        NodeScope.of(context).session.address ??
        '';
    final hash = computeDraftTermsHashPreview(
      requester: requester,
      provider: provider,
      templateHash: tplHash,
      validUntil: validUntil,
      maxRuns: maxRuns,
      schedule: _schedule.text.trim(),
      conditions: _conditions,
    );
    return shortAddress(hash);
  }

  Future<void> _buildDraft() async {
    final validUntilSec = parseNodeIsoDateEndOfDayUtc(_validUntil.text);
    final nowSec = _clock().millisecondsSinceEpoch ~/ 1000;
    final runs = int.tryParse(_runs.text.trim()) ?? 0;
    if (_provider == null ||
        _template == null ||
        !_template!.hashVerified ||
        validUntilSec == null ||
        validUntilSec <= nowSec ||
        runs <= 0) {
      setState(() => _invalid = true);
      return;
    }
    final req = NodeDraftRequest(
      provider: _provider!,
      templateHash: _template!.templateHash,
      validUntil: validUntilSec,
      maxRuns: runs,
      schedule: _schedule.text.trim(),
      conditions: _conditions,
    );
    setState(() {
      _busy = true;
      _invalid = false;
      _error = null;
    });
    final r = await NodeScope.of(context).session.api.draftAgreement(req);
    if (!mounted) return;
    setState(() {
      _busy = false;
      if (!r.ok) {
        _error = r.error;
        return;
      }
      _req = req;
      _draft = r.data;
      _checks = checkDraft(r.data!, req);
      _step = 2;
    });
  }

  bool get _checksOk => _checks.isNotEmpty && _checks.every((c) => c.ok);

  Future<void> _addMonadNetwork() async {
    setState(() => _switchingNetwork = true);
    try {
      await NodeScope.of(context).session.wallet.switchToMonad();
    } finally {
      if (mounted) setState(() => _switchingNetwork = false);
    }
  }

  Future<void> _signAndSubmit() async {
    final d = _draft;
    final req = _req;
    final td = d?.typedData;
    if (d == null ||
        req == null ||
        td == null ||
        !_checksOk ||
        !td.digestMatches) {
      return;
    }
    final scope = NodeScope.of(context);
    setState(() {
      _busy = true;
      _error = null;
    });
    final want = td.domain.chainId;
    if (want == kMonadTestnetChainId &&
        await scope.session.wallet.chainId() != want) {
      await scope.session.wallet.switchToMonad();
    }
    final sig = await scope.session.wallet.signTypedData(
      td.toWalletJson(),
      signer: scope.session.address,
    );
    if (!mounted) return;
    if (sig == null || sig.isEmpty) {
      setState(() {
        _busy = false;
        _error = const NodeError(
          status: 0,
          code: NodeLocalError.signCancelled,
        );
      });
      return;
    }
    final r = await scope.session.api.proposeAgreement(req, d, sig);
    if (!mounted) return;
    setState(() => _busy = false);
    if (!r.ok) {
      setState(() => _error = r.error);
      return;
    }
    final created = r.data!;
    if (widget.onCreated != null) {
      widget.onCreated!(created);
    } else {
      context.goNode('/agreements/${Uri.encodeComponent(created.id)}');
    }
  }

  String _formatSignedValue(Object? v) {
    final s = '$v';
    return RegExp(r'^0x[0-9a-fA-F]{40}$').hasMatch(s) ? s.toLowerCase() : s;
  }

  String _selectedPeerLabel() {
    final peer = _peers?.where((p) => p.wallet == _provider).firstOrNull;
    if (peer != null) return peer.label;
    return _provider == null ? '—' : shortAddress(_provider!);
  }

  Widget _fieldLabel(BuildContext context, String text) => Padding(
        padding: const EdgeInsets.only(bottom: AppSpacing.x6),
        child: Text(
          text,
          style: context.text.bodySmall!.copyWith(
            color: context.colors.textH,
            fontWeight: FontWeight.w600,
          ),
        ),
      );

  Widget _pairAndTemplateFields(BuildContext context) {
    final l = context.l10n;
    final peers = _peers ?? const <NodePeer>[];
    final templates = _templates ?? const <NodeTemplate>[];
    final selectedPeer = peers.where((p) => p.wallet == _provider).firstOrNull;
    final tpl = _template;

    final peerField = Column(
      crossAxisAlignment: CrossAxisAlignment.stretch,
      children: [
        _fieldLabel(context, l.embassyAgrColCounterparty),
        if (peers.isEmpty)
          InlineNote(l.embassyProposeNoPeers, tone: NoteTone.warn)
        else
          AppDropdown<String>(
            value: _provider,
            hint: l.embassyProposeProvider,
            items: [
              for (final p in peers)
                AppDropdownItem(
                  p.wallet,
                  '${p.label} · ${shortAddress(p.wallet)}',
                ),
            ],
            onChanged: (v) => setState(() {
              _provider = v;
              _invalid = false;
            }),
          ),
        if (selectedPeer != null) ...[
          const Gap(AppSpacing.x6),
          Text(
            selectedPeer.endpoint.isNotEmpty
                ? '${l.embassyProposeTrustedPeer} · ${selectedPeer.endpoint}'
                : l.embassyProposeTrustedPeer,
            maxLines: 1,
            overflow: TextOverflow.ellipsis,
            style: context.type.small,
          ),
        ],
      ],
    );

    final templateField = Column(
      crossAxisAlignment: CrossAxisAlignment.stretch,
      children: [
        _fieldLabel(context, l.embassyProposeTemplate),
        if (templates.isEmpty)
          InlineNote(l.embassyProposeNoTemplates, tone: NoteTone.warn)
        else
          AppDropdown<String>(
            value: _template?.templateHash,
            hint: l.embassyProposeTemplate,
            items: [
              for (final t in templates)
                AppDropdownItem(
                  t.templateHash,
                  '${t.name} ${l.embassyTplVersion(t.version)}',
                ),
            ],
            onChanged: (v) => setState(() {
              _template =
                  templates.where((t) => t.templateHash == v).firstOrNull;
              _invalid = false;
            }),
          ),
        if (tpl != null) ...[
          const Gap(AppSpacing.x6),
          Builder(
            builder: (ctx) {
              final meta =
                  '${nodeAgreementFormatLabel(ctx, tpl.format)} · ${shortAddress(tpl.templateHash)}';
              return Text(
                meta,
                maxLines: 1,
                overflow: TextOverflow.ellipsis,
                style: ctx.type.monoSmall,
              );
            },
          ),
        ],
      ],
    );

    return LayoutBuilder(
      builder: (context, box) {
        if (AppBreakpoints.isMobile(box.maxWidth)) {
          return Column(
            crossAxisAlignment: CrossAxisAlignment.stretch,
            children: [
              peerField,
              const Gap(AppSpacing.x14),
              templateField,
            ],
          );
        }
        return Row(
          crossAxisAlignment: CrossAxisAlignment.start,
          children: [
            Expanded(child: peerField),
            const Gap(AppSpacing.x16),
            Expanded(child: templateField),
          ],
        );
      },
    );
  }

  Widget _compactRow(
    BuildContext context,
    String label,
    Widget value, {
    double labelWidth = 120,
    bool divider = true,
  }) {
    final c = context.colors;
    return Container(
      padding: const EdgeInsets.symmetric(vertical: AppSpacing.x4),
      decoration: divider
          ? BoxDecoration(
              border: Border(bottom: BorderSide(color: c.hairline)),
            )
          : null,
      child: Row(
        crossAxisAlignment: CrossAxisAlignment.start,
        children: [
          SizedBox(
            width: labelWidth,
            child: Text(label, style: context.type.small),
          ),
          const Gap(AppSpacing.x8),
          Expanded(
            child: DefaultTextStyle.merge(
              style: context.text.bodySmall!.copyWith(
                color: c.textH,
                fontWeight: FontWeight.w500,
              ),
              child: value,
            ),
          ),
        ],
      ),
    );
  }

  Widget _stepTemplateBody(BuildContext context) {
    final l = context.l10n;
    final c = context.colors;
    if (_peers == null || _templates == null) {
      return const ModuleStateView(kind: ModuleStateKind.loading, eyebrow: '');
    }
    final tpl = _template;
    return Column(
      crossAxisAlignment: CrossAxisAlignment.stretch,
      children: [
        _pairAndTemplateFields(context),
        if (tpl != null && !tpl.hashVerified) ...[
          const Gap(AppSpacing.x12),
          InlineNote(l.embassyProposeHashUnverified, tone: NoteTone.error),
        ],
        if (tpl != null) ...[
          const Gap(AppSpacing.x16),
          Container(
            padding: const EdgeInsets.all(AppSpacing.x16),
            decoration: BoxDecoration(
              color: c.bg,
              borderRadius: BorderRadius.circular(AppRadius.md),
              border: Border.all(color: c.hairline),
            ),
            child: Column(
              crossAxisAlignment: CrossAxisAlignment.start,
              children: [
                if (tpl.purpose.isNotEmpty) ...[
                  Text(tpl.purpose, style: context.type.body),
                  const Gap(AppSpacing.x12),
                ],
                _compactRow(
                  context,
                  l.embassyAgrTemplateHash,
                  SelectableText(
                    tpl.templateHash,
                    style: context.type.monoMicro.copyWith(color: c.textH),
                  ),
                ),
                _compactRow(
                  context,
                  l.embassyCondMaxBytes,
                  Text(tpl.maxBytes.toString()),
                  divider: false,
                ),
              ],
            ),
          ),
        ],
      ],
    );
  }

  Widget _stepTermsBody(BuildContext context) {
    final l = context.l10n;
    final c = context.colors;
    final tpl = _template;
    final tplHash = tpl?.templateHash ?? '';
    final contextSummary = tpl == null
        ? _selectedPeerLabel()
        : '${_selectedPeerLabel()} · ${tpl.name} ${l.embassyTplVersion(tpl.version)}';

    final dateField = Column(
      crossAxisAlignment: CrossAxisAlignment.stretch,
      children: [
        _fieldLabel(context, l.embassyProposeValidUntilLabel),
        AppTextField(
          controller: _validUntil,
          hint: l.embassyProposeValidUntilHint,
          dense: true,
          onChanged: (_) => setState(() => _invalid = false),
          suffixIcon: Padding(
            padding: const EdgeInsetsDirectional.only(end: AppSpacing.x4),
            child: AppIconButton(
              icon: LineIconGlyph.clock,
              size: AppIconButtonSize.sm,
              tooltip: l.embassyProposePickDateTooltip,
              onPressed: _pickValidUntilDate,
            ),
          ),
        ),
      ],
    );

    final runsField = Column(
      crossAxisAlignment: CrossAxisAlignment.stretch,
      children: [
        _fieldLabel(context, l.embassyProposeMaxRuns),
        AppTextField(
          controller: _runs,
          dense: true,
          keyboardType: TextInputType.number,
          onChanged: (_) => setState(() => _invalid = false),
        ),
      ],
    );

    final scheduleField = Column(
      crossAxisAlignment: CrossAxisAlignment.stretch,
      children: [
        _fieldLabel(context, l.embassyProposeSchedule),
        AppTextField(
          controller: _schedule,
          hint: '0 6 * * 1',
          dense: true,
          onChanged: (_) => setState(() {}),
        ),
      ],
    );

    return Column(
      crossAxisAlignment: CrossAxisAlignment.stretch,
      children: [
        Text(
          contextSummary,
          maxLines: 1,
          overflow: TextOverflow.ellipsis,
          style: context.type.small.copyWith(
            color: c.textH,
            fontWeight: FontWeight.w600,
          ),
        ),
        const Gap(AppSpacing.x12),
        LayoutBuilder(
          builder: (context, box) {
            if (AppBreakpoints.isMobile(box.maxWidth)) {
              return Column(
                crossAxisAlignment: CrossAxisAlignment.stretch,
                children: [
                  dateField,
                  const Gap(AppSpacing.x10),
                  runsField,
                  const Gap(AppSpacing.x10),
                  scheduleField,
                ],
              );
            }
            return Row(
              crossAxisAlignment: CrossAxisAlignment.start,
              children: [
                Expanded(child: dateField),
                const Gap(AppSpacing.x12),
                Expanded(child: runsField),
                const Gap(AppSpacing.x12),
                Expanded(child: scheduleField),
              ],
            );
          },
        ),
        const Gap(AppSpacing.x12),
        Container(
          padding: const EdgeInsets.symmetric(
            horizontal: AppSpacing.x14,
            vertical: AppSpacing.x10,
          ),
          decoration: BoxDecoration(
            color: c.bg,
            borderRadius: BorderRadius.circular(AppRadius.md),
            border: Border.all(color: c.hairline),
          ),
          child: Column(
            crossAxisAlignment: CrossAxisAlignment.stretch,
            children: [
              Text(l.embassyProposeEgressTitle, style: context.type.monoCaps),
              const Gap(AppSpacing.x4),
              LayoutBuilder(
                builder: (context, box) {
                  final localLlm = AppCheckboxRow(
                    value: _conditions.localLlmOnly,
                    onChanged: (v) => setState(
                      () => _conditions = _conditions.copyWith(
                        localLlmOnly: v,
                        cloudLlm: v ? false : null,
                      ),
                    ),
                    title: Text(
                      l.embassyProposeLocalLlmTitle,
                      style: context.text.bodySmall!.copyWith(
                        color: c.textH,
                        fontWeight: FontWeight.w600,
                      ),
                    ),
                    subtitle: Text(
                      l.embassyProposeLocalLlmDesc,
                      style: context.type.small,
                    ),
                  );
                  final humanApproval = AppCheckboxRow(
                    value: _conditions.humanApproval,
                    onChanged: (v) => setState(
                      () =>
                          _conditions = _conditions.copyWith(humanApproval: v),
                    ),
                    title: Text(
                      l.embassyProposeHumanApprovalTitle,
                      style: context.text.bodySmall!.copyWith(
                        color: c.textH,
                        fontWeight: FontWeight.w600,
                      ),
                    ),
                    subtitle: Text(
                      l.embassyProposeHumanApprovalDesc,
                      style: context.type.small,
                    ),
                  );
                  final filterPii = AppCheckboxRow(
                    value: _conditions.noPii,
                    onChanged: (v) => setState(
                      () => _conditions = _conditions.copyWith(noPii: v),
                    ),
                    title: Text(
                      l.embassyProposeFilterPiiTitle,
                      style: context.text.bodySmall!.copyWith(
                        color: c.textH,
                        fontWeight: FontWeight.w600,
                      ),
                    ),
                    subtitle: Text(
                      l.embassyProposeFilterPiiDesc,
                      style: context.type.small,
                    ),
                  );
                  final advancedToggle = Align(
                    alignment: AlignmentDirectional.centerStart,
                    child: TextLinkButton(
                      label: l.embassyProposeAdvancedToggle,
                      icon: _showAdvanced
                          ? LineIconGlyph.caretUp
                          : LineIconGlyph.caret,
                      onPressed: () =>
                          setState(() => _showAdvanced = !_showAdvanced),
                    ),
                  );
                  if (AppBreakpoints.isMobile(box.maxWidth)) {
                    return Column(
                      crossAxisAlignment: CrossAxisAlignment.stretch,
                      children: [
                        localLlm,
                        humanApproval,
                        filterPii,
                        advancedToggle,
                      ],
                    );
                  }
                  return Column(
                    crossAxisAlignment: CrossAxisAlignment.stretch,
                    children: [
                      Row(
                        crossAxisAlignment: CrossAxisAlignment.start,
                        children: [
                          Expanded(child: localLlm),
                          const Gap(AppSpacing.x12),
                          Expanded(child: humanApproval),
                        ],
                      ),
                      Row(
                        children: [
                          Expanded(child: filterPii),
                          const Gap(AppSpacing.x12),
                          Expanded(child: advancedToggle),
                        ],
                      ),
                    ],
                  );
                },
              ),
              if (_showAdvanced) ...[
                const Gap(AppSpacing.x8),
                AppCheckboxRow(
                  value: _conditions.cloudLlm,
                  onChanged: (v) => setState(
                    () => _conditions = _conditions.copyWith(
                      cloudLlm: v,
                      localLlmOnly: v ? false : null,
                    ),
                  ),
                  title: Text(
                    l.embassyCondCloud,
                    style: context.text.bodySmall!.copyWith(color: c.textH),
                  ),
                ),
                const Gap(AppSpacing.x8),
                Row(
                  children: [
                    Expanded(
                      child: AppTextField(
                        controller: _maxBytes,
                        label: l.embassyCondMaxBytes,
                        floatingLabelBehavior: FloatingLabelBehavior.always,
                        dense: true,
                        keyboardType: TextInputType.number,
                        onChanged: (_) => _syncAdvancedConditions(),
                      ),
                    ),
                    const Gap(AppSpacing.x10),
                    Expanded(
                      child: AppTextField(
                        controller: _minGroup,
                        label: l.embassyCondMinGroup,
                        floatingLabelBehavior: FloatingLabelBehavior.always,
                        dense: true,
                        keyboardType: TextInputType.number,
                        onChanged: (_) => _syncAdvancedConditions(),
                      ),
                    ),
                  ],
                ),
                const Gap(AppSpacing.x8),
                Row(
                  children: [
                    Expanded(
                      child: AppTextField(
                        controller: _forbidden,
                        label: l.embassyCondForbidden,
                        floatingLabelBehavior: FloatingLabelBehavior.always,
                        dense: true,
                        onChanged: (_) => _syncAdvancedConditions(),
                      ),
                    ),
                    const Gap(AppSpacing.x10),
                    Expanded(
                      child: AppTextField(
                        controller: _tools,
                        label: l.embassyCondTools,
                        floatingLabelBehavior: FloatingLabelBehavior.always,
                        dense: true,
                        onChanged: (_) => _syncAdvancedConditions(),
                      ),
                    ),
                  ],
                ),
              ],
            ],
          ),
        ),
        const Gap(AppSpacing.x10),
        Wrap(
          spacing: AppSpacing.x20,
          runSpacing: AppSpacing.x6,
          alignment: WrapAlignment.spaceBetween,
          children: [
            Row(
              mainAxisSize: MainAxisSize.min,
              children: [
                Text(l.embassyAgrTemplateHash, style: context.type.small),
                const Gap(AppSpacing.x8),
                Text(
                  tplHash.isEmpty ? '—' : shortAddress(tplHash),
                  style: context.type.monoSmall.copyWith(
                    color: c.textH,
                    fontWeight: FontWeight.w600,
                  ),
                ),
              ],
            ),
            Row(
              mainAxisSize: MainAxisSize.min,
              children: [
                Text(
                  l.embassyProposeTermsHashComputed,
                  style: context.type.small,
                ),
                const Gap(AppSpacing.x8),
                Text(
                  _liveTermsHash(context),
                  style: context.type.monoSmall.copyWith(
                    color: c.textH,
                    fontWeight: FontWeight.w600,
                  ),
                ),
              ],
            ),
          ],
        ),
        if (_invalid) ...[
          const Gap(AppSpacing.x8),
          InlineNote(l.embassyProposeValidDateError, tone: NoteTone.error),
        ],
      ],
    );
  }

  Widget _stepReviewBody(BuildContext context) {
    final l = context.l10n;
    final c = context.colors;
    final d = _draft!;
    final req = _req!;

    final summaryColumn = Column(
      crossAxisAlignment: CrossAxisAlignment.stretch,
      children: [
        _compactRow(
          context,
          l.embassyAgrSignProvider,
          Text(_selectedPeerLabel()),
        ),
        _compactRow(
          context,
          l.embassyAgrTemplate,
          Text(
            _template == null
                ? shortAddress(req.templateHash)
                : '${_template!.name} ${l.embassyTplVersion(_template!.version)}',
          ),
        ),
        _compactRow(
          context,
          l.embassyAgrSignMaxRuns,
          Text(req.maxRuns.toString()),
        ),
        _compactRow(
          context,
          l.embassyAgrSignValidUntil,
          Text(
            formatNodeIsoDate(
              nodeValidUntilDay(
                DateTime.fromMillisecondsSinceEpoch(req.validUntil * 1000),
              ),
            ),
          ),
        ),
        if (req.schedule.isNotEmpty)
          _compactRow(context, l.embassyAgrSchedule, Text(req.schedule)),
        _compactRow(
          context,
          l.embassyReviewEgressPolicy,
          Text(nodeConditionsPolicySummary(context, req.conditions)),
        ),
        _compactRow(
          context,
          l.embassyAgrTemplateHash,
          SelectableText(
            req.templateHash,
            style: context.type.monoMicro.copyWith(color: c.textH),
          ),
        ),
        _compactRow(
          context,
          l.embassyAgrTermsHash,
          SelectableText(
            d.termsHash,
            style: context.type.monoMicro.copyWith(color: c.textH),
          ),
          divider: false,
        ),
      ],
    );

    final checksPanel = Container(
      padding: const EdgeInsets.all(AppSpacing.x10),
      decoration: BoxDecoration(
        color: c.bg,
        borderRadius: BorderRadius.circular(AppRadius.md),
        border: Border.all(color: c.hairline),
      ),
      child: Column(
        crossAxisAlignment: CrossAxisAlignment.stretch,
        children: [
          for (var i = 0; i < _checks.length; i++) ...[
            if (i > 0) const Gap(AppSpacing.x6),
            Row(
              crossAxisAlignment: CrossAxisAlignment.start,
              children: [
                Padding(
                  padding: const EdgeInsets.only(top: AppSpacing.x2),
                  child: LineIcon(
                    _checks[i].ok ? LineIconGlyph.check : LineIconGlyph.close,
                    color: _checks[i].ok ? c.success : c.error,
                    size: 14,
                  ),
                ),
                const Gap(AppSpacing.x8),
                Expanded(
                  child: Text(
                    nodeDraftCheckLabel(context, _checks[i].key),
                    style: context.type.small.copyWith(color: c.textH),
                  ),
                ),
              ],
            ),
          ],
        ],
      ),
    );

    return Column(
      crossAxisAlignment: CrossAxisAlignment.stretch,
      children: [
        Container(
          padding: const EdgeInsets.only(left: AppSpacing.x10),
          decoration: BoxDecoration(
            border: Border(left: BorderSide(color: c.info, width: 2)),
          ),
          child: Text(l.embassyProposeHashExplain, style: context.type.small),
        ),
        const Gap(AppSpacing.x10),
        LayoutBuilder(
          builder: (context, box) {
            if (AppBreakpoints.isMobile(box.maxWidth)) {
              return Column(
                crossAxisAlignment: CrossAxisAlignment.stretch,
                children: [
                  summaryColumn,
                  const Gap(AppSpacing.x10),
                  checksPanel,
                ],
              );
            }
            return Row(
              crossAxisAlignment: CrossAxisAlignment.start,
              children: [
                Expanded(flex: 6, child: summaryColumn),
                const Gap(AppSpacing.x14),
                Expanded(flex: 5, child: checksPanel),
              ],
            );
          },
        ),
        if (!_checksOk) ...[
          const Gap(AppSpacing.x8),
          InlineNote(l.embassyProposeChecksFailed, tone: NoteTone.error),
        ],
      ],
    );
  }

  Widget _stepSignBody(BuildContext context) {
    final l = context.l10n;
    final c = context.colors;
    final d = _draft!;
    final req = _req!;
    final td = d.typedData!;
    final localDigest = td.localDigest();
    final matches = td.digestMatches;
    final contract = '${td.domain.name} v${td.domain.version} · '
        '${shortAddress(td.domain.verifyingContract)}';
    final chain = '${td.domain.chainId}';

    final summaryColumn = Column(
      crossAxisAlignment: CrossAxisAlignment.stretch,
      children: [
        _compactRow(
          context,
          l.embassyAgrSignProvider,
          Text(_selectedPeerLabel()),
          labelWidth: 112,
        ),
        _compactRow(
          context,
          l.embassyAgrTemplate,
          Text(_template?.name ?? shortAddress(req.templateHash)),
          labelWidth: 112,
        ),
        _compactRow(
          context,
          l.embassyAgrSignMaxRuns,
          Text(req.maxRuns.toString()),
          labelWidth: 112,
        ),
        _compactRow(
          context,
          l.embassyAgrSignValidUntil,
          Text(
            formatNodeIsoDate(
              nodeValidUntilDay(
                DateTime.fromMillisecondsSinceEpoch(req.validUntil * 1000),
              ),
            ),
          ),
          labelWidth: 112,
        ),
      ],
    );

    final fieldsPanel = Container(
      padding: const EdgeInsets.all(AppSpacing.x10),
      decoration: BoxDecoration(
        color: c.bg,
        borderRadius: BorderRadius.circular(AppRadius.md),
        border: Border.all(color: c.hairline),
      ),
      child: Column(
        crossAxisAlignment: CrossAxisAlignment.stretch,
        children: [
          for (var i = 0; i < td.fields.length; i++) ...[
            if (i > 0) const Gap(AppSpacing.x4),
            Row(
              crossAxisAlignment: CrossAxisAlignment.start,
              children: [
                SizedBox(
                  width: 92,
                  child: Text(
                    td.fields[i].name,
                    style: context.type.monoMicro,
                  ),
                ),
                const Gap(AppSpacing.x8),
                Expanded(
                  child: SelectableText(
                    _formatSignedValue(td.message[td.fields[i].name]),
                    style: context.type.monoMicro.copyWith(color: c.textH),
                  ),
                ),
              ],
            ),
          ],
        ],
      ),
    );

    return Column(
      crossAxisAlignment: CrossAxisAlignment.stretch,
      children: [
        Wrap(
          spacing: AppSpacing.x12,
          runSpacing: AppSpacing.x4,
          alignment: WrapAlignment.spaceBetween,
          crossAxisAlignment: WrapCrossAlignment.center,
          children: [
            Text(
              l.embassySignStatement(l.embassyProposeModalTitle),
              style: context.type.body,
            ),
            Wrap(
              spacing: AppSpacing.x12,
              runSpacing: AppSpacing.x4,
              crossAxisAlignment: WrapCrossAlignment.center,
              children: [
                if (matches)
                  NodeStatusLabel(
                    label: l.embassySignDigestOk,
                    color: c.success,
                    icon: LineIconGlyph.checkCircle,
                  ),
                if (td.domain.chainId == kMonadTestnetChainId)
                  TextLinkButton(
                    label: l.embassySignAddMonadCta,
                    icon: LineIconGlyph.network,
                    onPressed:
                        _busy || _switchingNetwork ? null : _addMonadNetwork,
                  ),
              ],
            ),
          ],
        ),
        if (!matches) ...[
          const Gap(AppSpacing.x8),
          const EmbassyErrorNote(
            NodeError(status: 0, code: NodeLocalError.digestMismatch),
          ),
        ],
        const Gap(AppSpacing.x10),
        summaryColumn,
        NodeExpandableSection(
          label: l.embassyTechnicalDetails,
          // A mismatch is explained by the fields, so show them.
          initiallyOpen: !matches,
          child: Column(
            crossAxisAlignment: CrossAxisAlignment.stretch,
            children: [
              _compactRow(
                context,
                l.embassySignType,
                SelectableText(td.primaryType),
                labelWidth: 112,
              ),
              _compactRow(
                context,
                l.embassySignContract,
                SelectableText(contract),
                labelWidth: 112,
              ),
              _compactRow(
                context,
                l.embassySignChain,
                Text(chain),
                labelWidth: 112,
              ),
              _compactRow(
                context,
                l.embassySignDigest,
                SelectableText(
                  localDigest ?? td.serverDigest,
                  style: context.type.monoMicro.copyWith(color: c.textH),
                ),
                labelWidth: 112,
                divider: false,
              ),
              const Gap(AppSpacing.x10),
              fieldsPanel,
            ],
          ),
        ),
      ],
    );
  }

  Widget _stepFooter(BuildContext context) {
    final l = context.l10n;
    switch (_step) {
      case 0:
        final ready = _peers != null && _templates != null;
        final canContinue = ready &&
            _provider != null &&
            _template != null &&
            _template!.hashVerified;
        return _wizardFooter(
          context,
          primary: PrimaryButton(
            label: l.embassyProposeContinueTerms,
            size: AppButtonSize.compact,
            onPressed: canContinue ? () => setState(() => _step = 1) : null,
          ),
        );
      case 1:
        return _wizardFooter(
          context,
          leading: SecondaryButton(
            label: l.embassyProposeBack,
            size: AppButtonSize.compact,
            onPressed: _busy ? null : () => setState(() => _step = 0),
          ),
          primary: PrimaryButton(
            label: l.embassyProposeContinueReview,
            size: AppButtonSize.compact,
            isLoading: _busy,
            onPressed: _busy ? null : _buildDraft,
          ),
        );
      case 2:
        final hasTypedData = _draft?.typedData != null;
        return _wizardFooter(
          context,
          leading: SecondaryButton(
            label: l.embassyProposeBack,
            size: AppButtonSize.compact,
            onPressed: _busy ? null : () => setState(() => _step = 1),
          ),
          primary: PrimaryButton(
            label: l.embassyProposeContinueSign,
            size: AppButtonSize.compact,
            onPressed: _checksOk && hasTypedData && !_busy
                ? () => setState(() {
                      _step = 3;
                      _error = null;
                    })
                : null,
          ),
        );
      default:
        final td = _draft?.typedData;
        final matches = td?.digestMatches ?? false;
        return _wizardFooter(
          context,
          leading: SecondaryButton(
            label: l.embassyProposeBack,
            size: AppButtonSize.compact,
            onPressed: _busy
                ? null
                : () => setState(() {
                      _step = 2;
                      _error = null;
                    }),
          ),
          primary: PrimaryButton(
            label: l.embassyProposeSign,
            icon: LineIconGlyph.pencil,
            size: AppButtonSize.compact,
            isLoading: _busy,
            onPressed: _checksOk && matches && !_busy ? _signAndSubmit : null,
          ),
        );
    }
  }

  Widget _wizardFooter(
    BuildContext context, {
    Widget? leading,
    required Widget primary,
  }) {
    final l = context.l10n;
    return LayoutBuilder(
      builder: (context, box) {
        final actions = Wrap(
          spacing: AppSpacing.x10,
          runSpacing: AppSpacing.x8,
          crossAxisAlignment: WrapCrossAlignment.center,
          alignment: WrapAlignment.end,
          children: [
            if (widget.onCancel != null)
              TextLinkButton(
                label: l.embassyProposeCancel,
                onPressed: _busy ? null : widget.onCancel,
              ),
            primary,
          ],
        );
        if (AppBreakpoints.isMobile(box.maxWidth)) {
          return Column(
            crossAxisAlignment: CrossAxisAlignment.stretch,
            children: [
              if (leading != null) ...[
                Align(
                  alignment: AlignmentDirectional.centerStart,
                  child: leading,
                ),
                const Gap(AppSpacing.x10),
              ],
              Align(alignment: AlignmentDirectional.centerEnd, child: actions),
            ],
          );
        }
        return Row(
          children: [
            if (leading != null)
              Expanded(
                child: Align(
                  alignment: AlignmentDirectional.centerStart,
                  child: leading,
                ),
              )
            else
              const Spacer(),
            const Gap(AppSpacing.x12),
            actions,
          ],
        );
      },
    );
  }

  @override
  Widget build(BuildContext context) {
    final l = context.l10n;
    final stepLabels = [
      l.embassyProposeStepTemplateShort,
      l.embassyProposeStepTerms,
      l.embassyProposeStepReview,
      l.embassyProposeStepSign,
    ];
    final currentLabel = stepLabels[_step.clamp(0, stepLabels.length - 1)];

    final header = Column(
      crossAxisAlignment: CrossAxisAlignment.stretch,
      mainAxisSize: MainAxisSize.min,
      children: [
        Row(
          crossAxisAlignment: CrossAxisAlignment.start,
          children: [
            Expanded(
              child: Column(
                crossAxisAlignment: CrossAxisAlignment.start,
                children: [
                  Text(
                    l.embassyProposeStepEyebrow(
                      _step + 1,
                      context.upper(currentLabel),
                    ),
                    style: context.type.monoCaps,
                  ),
                  const Gap(AppSpacing.x4),
                  Text(l.embassyProposeModalTitle, style: context.type.h3),
                ],
              ),
            ),
            if (widget.onCancel != null) ...[
              const Gap(AppSpacing.x12),
              AppIconButton(
                icon: LineIconGlyph.close,
                tooltip: l.embassyProposeCloseTooltip,
                onPressed: _busy ? null : widget.onCancel,
              ),
            ],
          ],
        ),
        const Gap(AppSpacing.x12),
        _WizardStepperBar(
          labels: stepLabels,
          currentStep: _step,
          onSelectCompleted: (idx) {
            if (!_busy && idx < _step) {
              setState(() {
                _step = idx;
                _error = null;
              });
            }
          },
        ),
        const Gap(AppSpacing.x12),
        Divider(height: AppSpacing.x1, color: context.colors.hairline),
      ],
    );

    final bodyContent = Column(
      crossAxisAlignment: CrossAxisAlignment.stretch,
      mainAxisSize: MainAxisSize.min,
      children: [
        if (_error != null) ...[
          EmbassyErrorNote(_error!, onRetry: _step == 0 ? _load : null),
          const Gap(AppSpacing.x12),
        ],
        if (_step != 0 || _error == null)
          switch (_step) {
            0 => _stepTemplateBody(context),
            1 => _stepTermsBody(context),
            2 => _stepReviewBody(context),
            _ => _stepSignBody(context),
          },
      ],
    );

    final footer = _stepFooter(context);

    if (widget.isDialog) {
      return Column(
        crossAxisAlignment: CrossAxisAlignment.stretch,
        children: [
          header,
          Expanded(
            child: SingleChildScrollView(
              padding: const EdgeInsets.symmetric(vertical: AppSpacing.x12),
              child: bodyContent,
            ),
          ),
          Divider(height: AppSpacing.x1, color: context.colors.hairline),
          const Gap(AppSpacing.x12),
          footer,
        ],
      );
    }

    return Column(
      crossAxisAlignment: CrossAxisAlignment.stretch,
      children: [
        header,
        const Gap(AppSpacing.x16),
        bodyContent,
        const Gap(AppSpacing.x20),
        Divider(height: AppSpacing.x1, color: context.colors.hairline),
        const Gap(AppSpacing.x14),
        footer,
      ],
    );
  }
}

class _WizardStepperBar extends StatelessWidget {
  const _WizardStepperBar({
    required this.labels,
    required this.currentStep,
    required this.onSelectCompleted,
  });

  final List<String> labels;
  final int currentStep;
  final ValueChanged<int> onSelectCompleted;

  @override
  Widget build(BuildContext context) {
    final c = context.colors;
    return LayoutBuilder(
      builder: (context, box) {
        final compact = AppBreakpoints.isMobile(box.maxWidth);
        if (compact) {
          return Wrap(
            spacing: AppSpacing.x12,
            runSpacing: AppSpacing.x8,
            children: [
              for (var i = 0; i < labels.length; i++)
                _stepChip(context, i, labels[i], c),
            ],
          );
        }
        return Row(
          children: [
            for (var i = 0; i < labels.length; i++) ...[
              _stepChip(context, i, labels[i], c),
              if (i < labels.length - 1)
                Expanded(
                  child: Container(
                    height: AppSpacing.x1,
                    margin: const EdgeInsets.symmetric(
                      horizontal: AppSpacing.x10,
                    ),
                    color: i < currentStep ? c.success : c.hairline,
                  ),
                ),
            ],
          ],
        );
      },
    );
  }

  Widget _stepChip(BuildContext context, int i, String label, AppColors c) {
    final done = i < currentStep;
    final active = i == currentStep;
    final stepNum = '${i + 1}';
    final circle = Container(
      width: AppSpacing.x22,
      height: AppSpacing.x22,
      alignment: Alignment.center,
      decoration: BoxDecoration(
        shape: BoxShape.circle,
        color: done ? c.success : AppColors.transparent,
        border: Border.all(
          color: done ? c.success : (active ? c.primary : c.border2),
          width: active ? 1.5 : 1,
        ),
      ),
      child: done
          ? LineIcon(LineIconGlyph.check, size: 12, color: c.onPrimary)
          : Text(
              stepNum,
              style: context.type.monoMicro.copyWith(
                color: active ? c.primaryText : c.textM,
                fontWeight: FontWeight.w700,
              ),
            ),
    );
    final content = Row(
      mainAxisSize: MainAxisSize.min,
      children: [
        circle,
        const Gap(AppSpacing.x8),
        Text(
          label,
          style: context.text.bodySmall!.copyWith(
            color: active ? c.textH : c.textM,
            fontWeight: active ? FontWeight.w700 : FontWeight.w500,
          ),
        ),
      ],
    );
    if (!done) return content;
    return AppFocusRing(
      radius: AppRadius.sm,
      onTap: () => onSelectCompleted(i),
      child: content,
    );
  }
}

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
  late final TextEditingController _changeValidUntil =
      TextEditingController(text: _proposedValidUntil);
  _ReviewStep _step = _ReviewStep.overview;
  String _busy = '';
  NodeError? _error;

  @override
  void dispose() {
    _reason.dispose();
    _reasonFocus.dispose();
    _changeRuns.dispose();
    _changeValidUntil.dispose();
    super.dispose();
  }

  Future<void> _decide(String decision) async {
    final a = widget.agreement;
    if (a.hasTermsMismatch) return;
    setState(() {
      _busy = decision;
      _error = null;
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
    final updated = await runNodeDecision(
      context,
      agreement: a,
      decision: decision,
      reason: reason,
      change: change,
      onError: (e) => _error = e,
    );
    if (!mounted) return;
    setState(() => _busy = '');
    if (updated != null) {
      widget.onDecided(updated);
    }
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
        _error = null;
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
  List<Widget> _footerButtons(
    BuildContext context,
    bool canAct,
    bool expand,
  ) {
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
      if (_error != null) EmbassyErrorNote(_error!),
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
                Text(formatNodeUtcTimestamp(a.proposedAt)),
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
        const Gap(AppSpacing.x8),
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
