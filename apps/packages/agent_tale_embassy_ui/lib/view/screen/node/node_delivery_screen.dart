// Delivery hub (F-UI-14):
// - Tab 0 (Outbox): outbound delivery queue, status filter, attempt counter,
//   next retry time, and Operator retry for dead envelopes.
// - Tab 1 (Inbound): received reports with verification status filter, detail
//   navigation, and Officer local Lore search (data stays on this node).
import 'dart:async';

import 'package:agent_tale_core/agent_tale_core.dart';
import 'package:flutter/material.dart';

import '../../../model/node/node_delivery_models.dart';
import '../../../model/node/node_models.dart';
import '../../../service/node/node_api_delivery.dart';
import '../../widget/node/embassy_error_note.dart';
import '../../widget/node/node_agreement_widgets.dart';
import '../../widget/node/node_delivery_widgets.dart';
import '../../widget/node/node_link_terms.dart';
import '../../widget/node/node_role_labels.dart';
import '../../widget/node/node_scope.dart';
import '../../widget/node/node_table.dart';

class NodeDeliveryScreen extends StatefulWidget {
  const NodeDeliveryScreen({
    super.key,
    this.initialTab = 0,
    this.initialStatus = '',
    this.inboundAlias = false,
  });
  final String initialStatus;
  final bool inboundAlias;

  /// `0` = Outbox, `1` = Inbound reports.
  final int initialTab;

  @override
  State<NodeDeliveryScreen> createState() => _NodeDeliveryScreenState();
}

class _NodeDeliveryScreenState extends State<NodeDeliveryScreen> {
  late int _tab = widget.initialTab.clamp(0, 1);
  late String _outboxFilter = _tab == 0 ? _validStatus : '';
  late String _inboundFilter = _tab == 1 ? _validStatus : '';

  String get _validStatus => (_tab == 0 ? kOutboxStatuses : kInboundStatuses)
          .contains(widget.initialStatus)
      ? widget.initialStatus
      : '';

  Map<String, String> get _filters => {
        if (_tab == 1 && !widget.inboundAlias) 'tab': 'inbound',
        'status': _tab == 0 ? _outboxFilter : _inboundFilter,
      };

  void _selectStatus(String? value) {
    setState(() {
      if (_tab == 0) {
        _outboxFilter = value ?? '';
      } else {
        _inboundFilter = value ?? '';
      }
    });
    context.selectNodeList(
      widget.inboundAlias ? '/inbound' : '/delivery',
      _filters,
    );
  }

  List<NodeOutboxEnvelope>? _outbox;
  NodeError? _outboxError;
  String _retryingId = '';
  bool _retriedNotice = false;

  List<NodeInboundReport>? _inbound;
  NodeError? _inboundError;

  final _loreQuery = TextEditingController();
  List<NodeLoreChunk>? _loreHits;
  NodeError? _loreError;
  bool _searchingLore = false;

  StreamSubscription<NodeEvent>? _sub;
  StreamSubscription<void>? _reconnectSub;
  Timer? _debounce;
  bool _dirtyOutbox = false;
  bool _dirtyInbound = false;

  @override
  void didUpdateWidget(covariant NodeDeliveryScreen oldWidget) {
    super.didUpdateWidget(oldWidget);
    if (oldWidget.initialTab != widget.initialTab) {
      _tab = widget.initialTab.clamp(0, 1);
    }
    if (oldWidget.initialStatus != widget.initialStatus ||
        oldWidget.initialTab != widget.initialTab) {
      if (_tab == 0) {
        _outboxFilter = _validStatus;
      } else {
        _inboundFilter = _validStatus;
      }
    }
  }

  void _scheduleDeliveryRefresh({bool outbox = false, bool inbound = false}) {
    _dirtyOutbox = _dirtyOutbox || outbox;
    _dirtyInbound = _dirtyInbound || inbound;
    _debounce?.cancel();
    _debounce = Timer(const Duration(seconds: 1), () {
      final doOutbox = _dirtyOutbox;
      final doInbound = _dirtyInbound;
      _dirtyOutbox = false;
      _dirtyInbound = false;
      if (doOutbox) _loadOutbox();
      if (doInbound) _loadInbound();
    });
  }

  @override
  void didChangeDependencies() {
    super.didChangeDependencies();
    if (_sub == null) {
      final stream = NodeScope.of(context).events;
      _sub = stream.events.listen((e) {
        final out = isOutboxEvent(e);
        final inb = isInboundEvent(e);
        if (!out && !inb) return;
        _scheduleDeliveryRefresh(outbox: out, inbound: inb);
      });
      _reconnectSub = stream.reconnected.listen(
        (_) => _scheduleDeliveryRefresh(outbox: true, inbound: true),
      );
      _loadOutbox();
      _loadInbound();
    }
  }

  @override
  void dispose() {
    _sub?.cancel();
    _reconnectSub?.cancel();
    _debounce?.cancel();
    _loreQuery.dispose();
    super.dispose();
  }

  Future<void> _loadOutbox() async {
    final res = await NodeScope.of(context).session.api.outbox();
    if (!mounted) return;
    setState(() {
      _outboxError = res.error;
      if (res.ok) _outbox = res.data ?? const [];
    });
  }

  Future<void> _loadInbound() async {
    final res = await NodeScope.of(context).session.api.inboundReports();
    if (!mounted) return;
    setState(() {
      _inboundError = res.error;
      if (res.ok) _inbound = res.data ?? const [];
    });
  }

  Future<void> _retryEnvelope(NodeOutboxEnvelope env) async {
    setState(() {
      _retryingId = env.envelopeId;
      _outboxError = null;
      _retriedNotice = false;
    });
    final res =
        await NodeScope.of(context).session.api.retryOutbox(env.envelopeId);
    if (!mounted) return;
    if (!res.ok) {
      setState(() {
        _retryingId = '';
        _outboxError = res.error;
      });
      return;
    }
    setState(() {
      _retryingId = '';
      _retriedNotice = true;
      _outbox = [
        for (final item in _outbox ?? const <NodeOutboxEnvelope>[])
          item.envelopeId == env.envelopeId
              ? item.copyWith(
                  status: res.data!.isNotEmpty ? res.data! : 'pending',
                  attempts: 0,
                  clearNextAttempt: true,
                  lastError: '',
                )
              : item,
      ];
    });
    await _loadOutbox();
  }

  Future<void> _searchLore() async {
    final q = _loreQuery.text.trim();
    if (q.isEmpty) {
      setState(() {
        _loreHits = null;
        _loreError = null;
      });
      return;
    }
    setState(() {
      _searchingLore = true;
      _loreError = null;
    });
    final res = await NodeScope.of(context).session.api.searchInboundLore(q);
    if (!mounted) return;
    setState(() {
      _searchingLore = false;
      _loreError = res.error;
      if (res.ok) _loreHits = res.data ?? const [];
    });
  }

  List<Widget> _buildOutboxTab(BuildContext context, bool canRetry) {
    final l = context.l10n;
    final list = _outbox;
    var pendingCount = 0;
    var deliveringCount = 0;
    var deliveredCount = 0;
    var deadCount = 0;
    final filtered = _outboxFilter.isEmpty ? null : <NodeOutboxEnvelope>[];
    for (final item in list ?? const <NodeOutboxEnvelope>[]) {
      if (item.isPending) pendingCount++;
      if (item.isDelivering) deliveringCount++;
      if (item.isDelivered) deliveredCount++;
      if (item.isDead) deadCount++;
      if (item.status == _outboxFilter) filtered?.add(item);
    }
    final visible = list == null ? null : filtered ?? list;
    final controls = _controls(
      context,
      filter: NodeFilterSelect(
        label: l.embassyOutboxFilterStatus,
        value: _outboxFilter,
        allLabel: l.embassyAgrFilterAll,
        options: {
          for (final s in kOutboxStatuses) s: nodeOutboxStatusLabel(context, s),
        },
        onChanged: _selectStatus,
        width: 240,
      ),
      onRefresh: _loadOutbox,
      summary: list != null && list.length > 1
          ? l.embassyOutboxSummary(
              pendingCount,
              deliveringCount,
              deliveredCount,
              deadCount,
            )
          : null,
      notes: [
        if (deadCount > 0)
          InlineNote(l.embassyOutboxDeadAlert(deadCount), tone: NoteTone.error),
        if (_retriedNotice)
          InlineNote(l.embassyOutboxRetryQueued, tone: NoteTone.ok),
        if (_outboxError != null) EmbassyErrorNote(_outboxError!),
      ],
      state: visible == null && _outboxError == null
          ? const ModuleStateView(kind: ModuleStateKind.loading, eyebrow: '')
          : _outboxError == null && visible != null && visible.isEmpty
              ? ModuleStateView(
                  kind: ModuleStateKind.empty,
                  eyebrow: l.embassyDlvTabOutbox,
                  message: _outboxFilter.isEmpty
                      ? l.embassyOutboxEmpty
                      : l.embassyNodeFilteredEmpty,
                )
              : null,
    );
    return [
      SliverToBoxAdapter(child: controls),
      if (visible != null && visible.isNotEmpty)
        SliverToBoxAdapter(
          child: NodeOutboxTable(
            items: visible,
            canRetry: canRetry,
            retryingId: _retryingId,
            onRetry: _retryEnvelope,
          ),
        ),
    ];
  }

  List<Widget> _buildInboundTab(BuildContext context, bool isOfficer) {
    final l = context.l10n;
    final list = _inbound;
    final visible = list == null
        ? null
        : _inboundFilter.isEmpty
            ? list
            : list
                .where((r) => r.status == _inboundFilter)
                .toList(growable: false);

    String t(String tr, String en) => embassyText(context, tr, en);
    final dispute = list == null ? null : nodeInboundDisputeNote(context, list);
    final controls = _controls(
      context,
      filter: NodeFilterSelect(
        label: l.embassyInbFilterStatus,
        value: _inboundFilter,
        allLabel: l.embassyAgrFilterAll,
        options: {
          for (final s in kInboundStatuses)
            s: nodeInboundStatusLabel(context, s),
        },
        onChanged: _selectStatus,
        width: 240,
      ),
      onRefresh: _loadInbound,
      summary: list != null && list.length > 1
          ? [
              '${t('Doğrulanan', 'Verified')} ${list.where((r) => r.isVerified).length}',
              '${t('İhlalli', 'With violations')} ${list.where((r) => r.isVerifiedWithViolations).length}',
              '${t('İtiraz', 'Disputed')} ${list.where((r) => r.isDisputed || r.hasManualDispute).length}',
              'Lore ${list.where((r) => r.inLore).length}',
            ].join(' · ')
          : null,
      notes: [
        if (dispute != null) InlineNote(dispute, tone: NoteTone.error),
        if (_inboundError != null) EmbassyErrorNote(_inboundError!),
      ],
      state: visible == null && _inboundError == null
          ? const ModuleStateView(kind: ModuleStateKind.loading, eyebrow: '')
          : _inboundError == null && visible != null && visible.isEmpty
              ? ModuleStateView(
                  kind: ModuleStateKind.empty,
                  eyebrow: l.embassyDlvTabInbound,
                  message: _inboundFilter.isEmpty
                      ? l.embassyInbEmpty
                      : l.embassyNodeFilteredEmpty,
                )
              : null,
    );
    final hits = _loreHits;
    return [
      SliverToBoxAdapter(child: controls),
      if (visible != null && visible.isNotEmpty)
        SliverToBoxAdapter(
          child: NodeInboundTable(
            items: visible,
            onOpen: (r) => context.pushNode(
              context.nodeListPath(
                '${widget.inboundAlias ? '' : '/delivery'}/inbound/${Uri.encodeComponent(r.reportId)}',
                _filters,
              ),
            ),
          ),
        ),
      if (isOfficer) ...[
        SliverToBoxAdapter(child: _loreSearch(context)),
        if (hits != null && hits.isNotEmpty)
          SliverList.builder(
            itemCount: hits.length,
            itemBuilder: (_, index) => _loreHit(context, hits[index]),
          ),
      ],
    ];
  }

  Widget _loreSearch(BuildContext context) {
    final l = context.l10n;
    return ModuleSection(
      label: l.embassyInbLoreSearchSection,
      child: Column(
        crossAxisAlignment: CrossAxisAlignment.stretch,
        children: [
          InlineNote(l.embassyInbLoreDataStaysNote, tone: NoteTone.info),
          const Gap(AppSpacing.x12),
          Wrap(
            spacing: AppSpacing.x12,
            runSpacing: AppSpacing.x8,
            crossAxisAlignment: WrapCrossAlignment.end,
            children: [
              SizedBox(
                width: 300,
                child: AppTextField(
                  controller: _loreQuery,
                  label: l.embassyInbLoreSearchLabel,
                  dense: true,
                  onSubmitted: (_) => _searchLore(),
                ),
              ),
              SecondaryButton(
                label: l.embassyInbLoreSearchCta,
                isLoading: _searchingLore,
                onPressed: _searchingLore ? null : _searchLore,
              ),
            ],
          ),
          if (_loreError != null) ...[
            const Gap(AppSpacing.x8),
            EmbassyErrorNote(_loreError!),
          ],
          if (_loreError == null &&
              _loreHits != null &&
              _loreHits!.isEmpty) ...[
            const Gap(AppSpacing.x8),
            Text(l.embassyInbLoreSearchEmpty, style: context.type.small),
          ],
          if (_loreHits != null && _loreHits!.isNotEmpty)
            const Gap(AppSpacing.x12),
        ],
      ),
    );
  }

  Widget _loreHit(BuildContext context, NodeLoreChunk chunk) {
    final l = context.l10n;
    return ListRow(
      adaptiveTrailing: true,
      padding: const EdgeInsets.symmetric(vertical: AppSpacing.x8),
      child: Column(
        crossAxisAlignment: CrossAxisAlignment.start,
        children: [
          Text(
            l.embassyInbLoreChunkMeta(
              shortAddress(chunk.reportId),
              chunk.chunkNo,
            ),
            style: context.type.eyebrow,
          ),
          const Gap(AppSpacing.x4),
          SelectableText(
            chunk.content,
            style: context.type.monoSmall,
          ),
        ],
      ),
    );
  }

  /// The control block both queues share: filter + Refresh, an optional
  /// summary line, notes and the loading/empty state, with equal spacing.
  Widget _controls(
    BuildContext context, {
    required Widget filter,
    required VoidCallback onRefresh,
    String? summary,
    List<Widget> notes = const [],
    Widget? state,
  }) =>
      Column(
        crossAxisAlignment: CrossAxisAlignment.stretch,
        children: [
          const Gap(AppSpacing.x16),
          Wrap(
            spacing: AppSpacing.x12,
            runSpacing: AppSpacing.x8,
            crossAxisAlignment: WrapCrossAlignment.end,
            children: [
              filter,
              SecondaryButton(
                label: context.l10n.embassyAppRefresh,
                icon: LineIconGlyph.refresh,
                onPressed: onRefresh,
              ),
            ],
          ),
          if (summary != null) ...[
            const Gap(AppSpacing.x12),
            Text(summary, style: context.type.small),
          ],
          for (final n in notes) ...[const Gap(AppSpacing.x8), n],
          const Gap(AppSpacing.x12),
          if (state != null) state,
        ],
      );

  Widget _outboxStats(BuildContext context, List<NodeOutboxEnvelope>? list) {
    final items = list ?? const <NodeOutboxEnvelope>[];
    String v(Object n) => list == null ? '—' : '$n';
    String t(String tr, String en) => embassyText(context, tr, en);
    final c = context.colors;
    final delivered = items.where((e) => e.isDelivered).toList();
    final retrying =
        items.where((e) => (e.isPending || e.isDelivering) && e.attempts > 1);
    final dead = items.where((e) => e.isDead).length;
    final worst = retrying.fold<NodeOutboxEnvelope?>(
      null,
      (m, e) => m == null || e.attempts > m.attempts ? e : m,
    );
    final median = nodeMedianDelivery(items);
    DateTime? last;
    for (final e in delivered) {
      final f = e.finishedAt;
      if (f != null && (last == null || f.isAfter(last))) last = f;
    }
    return NodeStatStrip([
      NodeStat(
        t('Teslim edilen', 'Delivered'),
        v(delivered.length),
        caption: last == null
            ? null
            : '${t('Son', 'Last')} ${nodeDate(context, last)}',
      ),
      NodeStat(
        t('Tekrar denemede', 'In retry'),
        v(retrying.length),
        caption: worst == null
            ? t('Yeniden deneme yok', 'No retries')
            : context.l10n.embassyOutboxAttempts(
                worst.attempts,
                worst.maxAttempts,
              ),
        color: retrying.isEmpty ? null : c.warning,
      ),
      NodeStat(
        t('Başarısız', 'Failed'),
        v(dead),
        caption: dead == 0
            ? t('Müdahale gerekmiyor', 'Nothing to fix')
            : t('Operatör yeniden denemeli', 'Needs an Operator retry'),
        color: dead == 0 ? null : c.error,
      ),
      NodeStat(
        t('Ortalama teslim', 'Median delivery'),
        median == null || list == null
            ? '—'
            : nodeShortDuration(context, median),
        caption: t('Kuyruktan teslime', 'Queue to receipt'),
      ),
    ]);
  }

  Widget _inboundStats(BuildContext context, List<NodeInboundReport>? list) {
    final items = list ?? const <NodeInboundReport>[];
    String v(Object n) => list == null ? '—' : '$n';
    String t(String tr, String en) => embassyText(context, tr, en);
    final c = context.colors;
    final disputes =
        items.where((r) => r.isDisputed || r.hasManualDispute).length;
    final violations = items.where((r) => r.isVerifiedWithViolations).length;
    return NodeStatStrip([
      NodeStat(
        t('Alınan', 'Received'),
        v(items.length),
        caption: t('Eşlerden gelen rapor', 'Reports from peers'),
      ),
      NodeStat(
        t('Doğrulanan', 'Verified'),
        v(items.where((r) => r.isVerified).length),
        caption: violations == 0
            ? t('Hash ve şema tuttu', 'Hash and schema match')
            : t('$violations ihlalli', '$violations with violations'),
      ),
      NodeStat(
        t('İtiraz', 'Disputes'),
        v(disputes),
        caption: t('Hash uyuşmazlığı', 'Hash mismatch'),
        color: disputes == 0 ? null : c.error,
      ),
      NodeStat(
        'Lore',
        v(items.where((r) => r.inLore).length),
        caption: t('Yerel bilgi tabanında', 'In local knowledge base'),
      ),
    ]);
  }

  @override
  Widget build(BuildContext context) {
    final l = context.l10n;
    final roles = NodeScope.of(context).session.roles;
    final canRetry = roles.contains(NodeRole.operator);
    final isOfficer = roles.contains(NodeRole.officer);

    return ModulePage(
      slivers: _tab == 0
          ? _buildOutboxTab(context, canRetry)
          : _buildInboundTab(context, isOfficer),
      child: Column(
        crossAxisAlignment: CrossAxisAlignment.stretch,
        children: [
          ModulePageHeader(
            eyebrow: l.embassyNodeAppTitle,
            title: l.embassyNodeNavDelivery,
            subtitle: l.embassyDlvLede,
          ),
          if (_tab == 0)
            _outboxStats(context, _outbox)
          else
            _inboundStats(context, _inbound),
          const Gap(AppSpacing.x20),
          AppTabs(
            revealSelected: true,
            tabs: [
              AppTab(label: l.embassyDlvTabOutbox),
              AppTab(label: l.embassyDlvTabInbound),
            ],
            selected: _tab,
            onChanged: (i) {
              setState(() => _tab = i);
              context.selectNodeList('/delivery', _filters);
            },
          ),
        ],
      ),
    );
  }
}
