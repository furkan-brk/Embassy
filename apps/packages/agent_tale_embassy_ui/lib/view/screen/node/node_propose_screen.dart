// Propose an agreement (F-UI-10), four steps: provider and template →
// terms → review (every hash and field of the message to sign checked on
// this device) → the Officer signs and the node proposes on-chain.
import 'package:agent_tale_core/agent_tale_core.dart';
import 'package:flutter/material.dart';

import '../../../model/node/node_fed_models.dart';
import '../../../model/node/node_models.dart';
import '../../../service/node/node_api_fed.dart';
import '../../widget/node/embassy_error_note.dart';
import '../../widget/node/node_agreement_widgets.dart';
import '../../widget/node/node_role_labels.dart';
import '../../widget/node/node_scope.dart';
import '../../widget/node/sign_summary_sheet.dart';

/// Unix seconds [days] after [now] (UTC midnight is not required: the
/// contract compares seconds).
int nodeValidUntil(DateTime now, int days) =>
    now.add(Duration(days: days)).millisecondsSinceEpoch ~/ 1000;

class NodeProposeScreen extends StatefulWidget {
  const NodeProposeScreen({super.key, this.now});

  /// Test seam for the validity end.
  final DateTime Function()? now;

  @override
  State<NodeProposeScreen> createState() => _NodeProposeScreenState();
}

class _NodeProposeScreenState extends State<NodeProposeScreen> {
  int _step = 0;
  List<NodePeer>? _peers;
  List<NodeTemplate>? _templates;
  String? _provider;
  NodeTemplate? _template;
  final _days = TextEditingController(text: '30');
  final _runs = TextEditingController(text: '10');
  final _schedule = TextEditingController();
  NodeConditions _conditions = const NodeConditions();
  NodeDraftRequest? _req;
  NodeDraft? _draft;
  List<DraftCheck> _checks = const [];
  NodeError? _error;
  bool _busy = false;
  bool _invalid = false;

  @override
  void didChangeDependencies() {
    super.didChangeDependencies();
    if (_peers == null) _load();
  }

  @override
  void dispose() {
    _days.dispose();
    _runs.dispose();
    _schedule.dispose();
    super.dispose();
  }

  Future<void> _load() async {
    _peers = const [];
    final api = NodeScope.of(context).session.api;
    final p = await api.peers();
    final t = await api.templates();
    if (!mounted) return;
    setState(() {
      _error = p.error ?? t.error;
      _peers = [
        for (final x in p.data ?? const <NodePeer>[])
          if (x.trust == PeerTrust.trusted) x,
      ];
      _templates = t.data ?? const [];
    });
  }

  Future<void> _build() async {
    final days = int.tryParse(_days.text.trim()) ?? 0;
    final runs = int.tryParse(_runs.text.trim()) ?? 0;
    if (_provider == null || _template == null || days <= 0 || runs <= 0) {
      setState(() => _invalid = true);
      return;
    }
    final req = NodeDraftRequest(
      provider: _provider!,
      templateHash: _template!.templateHash,
      validUntil: nodeValidUntil((widget.now ?? DateTime.now)(), days),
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

  Future<void> _sign() async {
    final d = _draft;
    final req = _req;
    if (d == null || req == null || !_checksOk) return;
    final scope = NodeScope.of(context);
    final l = context.l10n;
    setState(() {
      _step = 3;
      _error = null;
    });
    final sig = await signNodeTypedData(
      context,
      data: d.typedData!,
      wallet: scope.session.wallet,
      signer: scope.session.address,
      summary: [
        (l.embassyAgrSignProvider, shortAddress(req.provider)),
        (l.embassyAgrTemplate, _template?.name ?? ''),
        (l.embassyAgrSignMaxRuns, req.maxRuns.toString()),
        (
          l.embassyAgrSignValidUntil,
          nodeDate(
            context,
            DateTime.fromMillisecondsSinceEpoch(req.validUntil * 1000),
          ),
        ),
        (l.embassyAgrTermsHash, shortAddress(d.termsHash)),
      ],
    );
    if (sig == null || !mounted) {
      if (mounted) setState(() => _step = 2);
      return;
    }
    setState(() => _busy = true);
    final r = await scope.session.api.proposeAgreement(req, d, sig);
    if (!mounted) return;
    setState(() => _busy = false);
    if (!r.ok) {
      setState(() => _error = r.error);
      return;
    }
    context.goNode('/agreements/${Uri.encodeComponent(r.data!.id)}');
  }

  Widget _choose(BuildContext context) {
    final l = context.l10n;
    final peers = _peers;
    final templates = _templates;
    if (peers == null || templates == null) {
      return const ModuleStateView(kind: ModuleStateKind.loading, eyebrow: '');
    }
    return Column(
      crossAxisAlignment: CrossAxisAlignment.stretch,
      children: [
        if (peers.isEmpty)
          InlineNote(l.embassyProposeNoPeers, tone: NoteTone.warn)
        else
          AppDropdown<String>(
            label: l.embassyProposeProvider,
            value: _provider,
            items: [
              for (final p in peers)
                AppDropdownItem(
                  p.wallet,
                  '${p.label} · ${shortAddress(p.wallet)}',
                ),
            ],
            onChanged: (v) => setState(() => _provider = v),
          ),
        const Gap(AppSpacing.x12),
        if (templates.isEmpty)
          InlineNote(l.embassyProposeNoTemplates, tone: NoteTone.warn)
        else
          AppDropdown<String>(
            label: l.embassyProposeTemplate,
            value: _template?.templateHash,
            items: [
              for (final t in templates)
                AppDropdownItem(
                  t.templateHash,
                  '${t.name} · ${l.embassyTplVersion(t.version)}',
                ),
            ],
            onChanged: (v) => setState(
              () => _template =
                  templates.where((t) => t.templateHash == v).firstOrNull,
            ),
          ),
        if (_template != null && !_template!.hashVerified)
          InlineNote(l.embassyProposeHashUnverified, tone: NoteTone.error),
        const Gap(AppSpacing.x16),
        FormActionBar(
          primary: PrimaryButton(
            label: l.embassyProposeNext,
            onPressed: _provider != null &&
                    _template != null &&
                    _template!.hashVerified
                ? () => setState(() => _step = 1)
                : null,
          ),
        ),
      ],
    );
  }

  Widget _terms(BuildContext context) {
    final l = context.l10n;
    return Column(
      crossAxisAlignment: CrossAxisAlignment.stretch,
      children: [
        AppTextField(
          controller: _days,
          label: l.embassyProposeValidDays,
          keyboardType: TextInputType.number,
        ),
        const Gap(AppSpacing.x12),
        AppTextField(
          controller: _runs,
          label: l.embassyProposeMaxRuns,
          keyboardType: TextInputType.number,
        ),
        const Gap(AppSpacing.x12),
        AppTextField(controller: _schedule, label: l.embassyProposeSchedule),
        ModuleSection(
          label: l.embassyAgrConditions,
          topGap: AppSpacing.x20,
          child: NodeConditionsEditor(
            value: _conditions,
            onChanged: (c) => setState(() => _conditions = c),
          ),
        ),
        if (_invalid) InlineNote(l.embassyProposeInvalid, tone: NoteTone.error),
        const Gap(AppSpacing.x16),
        FormActionBar(
          secondary: SecondaryButton(
            label: l.embassyProposeBack,
            onPressed: () => setState(() => _step = 0),
          ),
          primary: PrimaryButton(
            label: l.embassyProposeBuild,
            isLoading: _busy,
            onPressed: _busy ? null : _build,
          ),
        ),
      ],
    );
  }

  Widget _review(BuildContext context) {
    final l = context.l10n;
    final d = _draft!;
    final req = _req!;
    return Column(
      crossAxisAlignment: CrossAxisAlignment.stretch,
      children: [
        KeyValueList(
          adaptive: true,
          rows: [
            (l.embassyAgrSignProvider, SelectableText(req.provider)),
            (l.embassyAgrTemplate, SelectableText(req.templateHash)),
            (l.embassyAgrTermsHash, SelectableText(d.termsHash)),
            (l.embassyAgrSignMaxRuns, Text(req.maxRuns.toString())),
            (
              l.embassyAgrSignValidUntil,
              Text(
                nodeDate(
                  context,
                  DateTime.fromMillisecondsSinceEpoch(req.validUntil * 1000),
                ),
              ),
            ),
            ...nodeConditionRows(context, req.conditions),
          ],
        ),
        const Gap(AppSpacing.x16),
        NodeDraftChecks(checks: _checks),
        if (!_checksOk)
          InlineNote(l.embassyProposeChecksFailed, tone: NoteTone.error),
        const Gap(AppSpacing.x16),
        FormActionBar(
          secondary: SecondaryButton(
            label: l.embassyProposeBack,
            onPressed: _busy ? null : () => setState(() => _step = 1),
          ),
          primary: PrimaryButton(
            label: l.embassyProposeSign,
            isLoading: _busy,
            onPressed: _checksOk && !_busy ? _sign : null,
          ),
        ),
      ],
    );
  }

  @override
  Widget build(BuildContext context) {
    final l = context.l10n;
    return ModulePage(
      child: Column(
        crossAxisAlignment: CrossAxisAlignment.stretch,
        children: [
          ModulePageHeader(
            eyebrow: l.embassyNodeNavAgreements,
            title: l.embassyAgrPropose,
          ),
          StepIndicator(
            labels: [
              l.embassyProposeStepTemplate,
              l.embassyProposeStepTerms,
              l.embassyProposeStepReview,
              l.embassyProposeStepSign,
            ],
            currentIndex: _step,
          ),
          const Gap(AppSpacing.x20),
          if (_error != null)
            EmbassyErrorNote(_error!, onRetry: _step == 0 ? _load : null),
          if (_step != 0 || _error == null)
            switch (_step) {
              0 => _choose(context),
              1 => _terms(context),
              _ => _review(context),
            },
        ],
      ),
    );
  }
}
