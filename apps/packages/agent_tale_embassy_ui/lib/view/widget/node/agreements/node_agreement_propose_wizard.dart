// The four steps of proposing an agreement: template, terms, review and
// signature. The terms hash is computed on this device.
part of 'node_agreement_dialogs.dart';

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
            .where(
              (x) => sameHex(x.templateHash, widget.initialTemplateHash!),
            )
            .firstOrNull;
    setState(() {
      _error = p.error ?? t.error;
      _peers = trusted;
      _templates = tpls;
      _provider ??= (trusted
                  .where(
                    (x) => sameHex(x.wallet, widget.initialProvider ?? ''),
                  )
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
        _error = const NodeError(status: 0, code: NodeLocalError.signCancelled);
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
          Text(
            nodeAgreementFormatLabel(context, tpl.format),
            maxLines: 1,
            overflow: TextOverflow.ellipsis,
            style: context.type.small,
          ),
        ],
      ],
    );

    return LayoutBuilder(
      builder: (context, box) {
        if (AppBreakpoints.isMobile(box.maxWidth)) {
          return Column(
            crossAxisAlignment: CrossAxisAlignment.stretch,
            children: [peerField, const Gap(AppSpacing.x14), templateField],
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
        ModuleSection(
          label: l.embassyProposeEgressTitle,
          topGap: AppSpacing.x20,
          child: _egressRows(context, [
            _egressRow(
              context,
              value: _conditions.localLlmOnly,
              title: l.embassyProposeLocalLlmTitle,
              description: l.embassyProposeLocalLlmDesc,
              onChanged: (v) => _conditions.copyWith(
                localLlmOnly: v,
                cloudLlm: v ? false : null,
              ),
            ),
            _egressRow(
              context,
              value: _conditions.humanApproval,
              title: l.embassyProposeHumanApprovalTitle,
              description: l.embassyProposeHumanApprovalDesc,
              onChanged: (v) => _conditions.copyWith(humanApproval: v),
            ),
            _egressRow(
              context,
              value: _conditions.noPii,
              title: l.embassyProposeFilterPiiTitle,
              description: l.embassyProposeFilterPiiDesc,
              onChanged: (v) => _conditions.copyWith(noPii: v),
            ),
          ]),
        ),
        NodeExpandableSection(
          label: l.embassyProposeAdvancedToggle,
          initiallyOpen: false,
          child: _advancedEgress(context),
        ),
        if (_invalid) ...[
          const Gap(AppSpacing.x8),
          InlineNote(l.embassyProposeValidDateError, tone: NoteTone.error),
        ],
      ],
    );
  }

  /// Protection rows on the same left edge as the fields above: the checkbox's
  /// own tap padding is taken back here only, other screens keep it.
  Widget _egressRows(BuildContext context, List<Widget> rows) =>
      Transform.translate(
        offset: const Offset(-AppSpacing.x3, 0),
        child: CheckboxTheme(
          data: CheckboxTheme.of(context).copyWith(
            visualDensity: const VisualDensity(
              horizontal: VisualDensity.minimumDensity,
              vertical: VisualDensity.minimumDensity,
            ),
          ),
          child: ListTileTheme.merge(
            minLeadingWidth: 0,
            minTileHeight: AppSpacing.x48,
            minVerticalPadding: AppSpacing.x6,
            horizontalTitleGap: AppSpacing.x12,
            child: Column(
              crossAxisAlignment: CrossAxisAlignment.stretch,
              children: rows,
            ),
          ),
        ),
      );

  Widget _egressRow(
    BuildContext context, {
    required bool value,
    required String title,
    String? description,
    required NodeConditions Function(bool) onChanged,
  }) =>
      AppCheckboxRow(
        value: value,
        onChanged: (v) => setState(() => _conditions = onChanged(v)),
        title: Text(
          title,
          style: context.text.bodySmall!.copyWith(
            color: context.colors.textH,
            fontWeight: FontWeight.w600,
          ),
        ),
        subtitle: description == null
            ? null
            : Text(description, style: context.type.small),
      );

  Widget _advancedEgress(BuildContext context) {
    final l = context.l10n;
    Widget field(
      TextEditingController controller,
      String label, {
      bool number = false,
    }) =>
        Column(
          crossAxisAlignment: CrossAxisAlignment.stretch,
          children: [
            _fieldLabel(context, label),
            AppTextField(
              controller: controller,
              semanticLabel: label,
              dense: true,
              keyboardType: number ? TextInputType.number : null,
              onChanged: (_) => _syncAdvancedConditions(),
            ),
          ],
        );
    final maxBytes = field(_maxBytes, l.embassyCondMaxBytes, number: true);
    final minGroup = field(_minGroup, l.embassyCondMinGroup, number: true);
    final forbidden = field(_forbidden, l.embassyCondForbidden);
    final tools = field(_tools, l.embassyCondTools);

    return Column(
      crossAxisAlignment: CrossAxisAlignment.stretch,
      children: [
        _egressRows(context, [
          _egressRow(
            context,
            value: _conditions.cloudLlm,
            title: l.embassyCondCloud,
            onChanged: (v) => _conditions.copyWith(
              cloudLlm: v,
              localLlmOnly: v ? false : null,
            ),
          ),
        ]),
        const Gap(AppSpacing.x8),
        LayoutBuilder(
          builder: (context, box) {
            if (AppBreakpoints.isMobile(box.maxWidth)) {
              return Column(
                crossAxisAlignment: CrossAxisAlignment.stretch,
                children: [
                  maxBytes,
                  const Gap(AppSpacing.x10),
                  minGroup,
                  const Gap(AppSpacing.x10),
                  forbidden,
                  const Gap(AppSpacing.x10),
                  tools,
                ],
              );
            }
            Widget pair(Widget first, Widget second) => Row(
                  crossAxisAlignment: CrossAxisAlignment.start,
                  children: [
                    Expanded(child: first),
                    const Gap(AppSpacing.x12),
                    Expanded(child: second),
                  ],
                );
            return Column(
              crossAxisAlignment: CrossAxisAlignment.stretch,
              children: [
                pair(maxBytes, minGroup),
                const Gap(AppSpacing.x10),
                pair(forbidden, tools),
              ],
            );
          },
        ),
        const Gap(AppSpacing.x16),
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
        NodeExpandableSection(
          label: l.embassyTechnicalDetails,
          // A failed check may be about these hashes, so show them.
          initiallyOpen: !_checksOk,
          child: Column(
            crossAxisAlignment: CrossAxisAlignment.stretch,
            children: [
              Text(l.embassyProposeHashExplain, style: context.type.small),
              const Gap(AppSpacing.x8),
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
          ),
        ),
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
                  child: Text(td.fields[i].name, style: context.type.monoMicro),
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
    return Wrap(
      spacing: AppSpacing.x12,
      runSpacing: AppSpacing.x10,
      alignment:
          leading == null ? WrapAlignment.end : WrapAlignment.spaceBetween,
      children: [if (leading != null) leading, primary],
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

    final header = Column(
      crossAxisAlignment: CrossAxisAlignment.stretch,
      mainAxisSize: MainAxisSize.min,
      children: [
        Row(
          children: [
            Expanded(
              child: Text(l.embassyProposeModalTitle, style: context.type.h3),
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
          // Keyed, so a section opened in one step stays closed in the next.
          KeyedSubtree(
            key: ValueKey(_step),
            child: switch (_step) {
              0 => _stepTemplateBody(context),
              1 => _stepTermsBody(context),
              2 => _stepReviewBody(context),
              _ => _stepSignBody(context),
            },
          ),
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
