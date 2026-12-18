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
import '../../widget/node/node_delivery_widgets.dart';
import '../../widget/node/node_design.dart';
import '../../widget/node/node_link_terms.dart';
import '../../widget/node/node_role_labels.dart';
import '../../widget/node/node_scope.dart';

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
    final controls = Column(
      crossAxisAlignment: CrossAxisAlignment.stretch,
      children: [
        const Gap(AppSpacing.x16),
        Wrap(
          spacing: AppSpacing.x12,
          runSpacing: AppSpacing.x8,
          crossAxisAlignment: WrapCrossAlignment.end,
          children: [
            SizedBox(
              width: 240,
              child: AppDropdown<String>(
                label: l.embassyOutboxFilterStatus,
                value: _outboxFilter,
                items: [
                  AppDropdownItem('', l.embassyAgrFilterAll),
                  for (final s in kOutboxStatuses)
                    AppDropdownItem(s, nodeOutboxStatusLabel(context, s)),
                ],
                onChanged: _selectStatus,
              ),
            ),
            SecondaryButton(
              label: l.embassyAppRefresh,
              icon: LineIconGlyph.refresh,
              onPressed: _loadOutbox,
            ),
          ],
        ),
        if (list != null) ...[
          const Gap(AppSpacing.x12),
          Text(
            l.embassyOutboxSummary(
              pendingCount,
              deliveringCount,
              deliveredCount,
              deadCount,
            ),
            style: context.type.small,
          ),
        ],
        if (deadCount > 0) ...[
          const Gap(AppSpacing.x8),
          InlineNote(l.embassyOutboxDeadAlert(deadCount), tone: NoteTone.error),
        ],
        if (_retriedNotice) ...[
          const Gap(AppSpacing.x8),
          InlineNote(l.embassyOutboxRetryQueued, tone: NoteTone.ok),
        ],
        if (_outboxError != null) ...[
          const Gap(AppSpacing.x8),
          EmbassyErrorNote(_outboxError!),
        ],
        const Gap(AppSpacing.x12),
        if (visible == null && _outboxError == null)
          const ModuleStateView(kind: ModuleStateKind.loading, eyebrow: '')
        else if (_outboxError == null && visible != null && visible.isEmpty)
          ModuleStateView(
            kind: ModuleStateKind.empty,
            eyebrow: l.embassyDlvTabOutbox,
            message: _outboxFilter.isEmpty
                ? l.embassyOutboxEmpty
                : l.embassyNodeFilteredEmpty,
            showMark: false,
          ),
      ],
    );
    return [
      SliverToBoxAdapter(child: controls),
      if (visible != null && visible.isNotEmpty)
        SliverList.builder(
          itemCount: visible.length,
          itemBuilder: (_, index) {
            final e = visible[index];
            return NodeOutboxRow(
              key: ValueKey(e.envelopeId),
              envelope: e,
              canRetry: canRetry,
              retrying: _retryingId == e.envelopeId,
              onRetry: () => _retryEnvelope(e),
            );
          },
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

    final controls = Column(
      crossAxisAlignment: CrossAxisAlignment.stretch,
      children: [
        const Gap(AppSpacing.x16),
        Wrap(
          spacing: AppSpacing.x12,
          runSpacing: AppSpacing.x8,
          crossAxisAlignment: WrapCrossAlignment.end,
          children: [
            SizedBox(
              width: 240,
              child: AppDropdown<String>(
                label: l.embassyInbFilterStatus,
                value: _inboundFilter,
                items: [
                  AppDropdownItem('', l.embassyAgrFilterAll),
                  for (final s in kInboundStatuses)
                    AppDropdownItem(s, nodeInboundStatusLabel(context, s)),
                ],
                onChanged: _selectStatus,
              ),
            ),
            SecondaryButton(
              label: l.embassyAppRefresh,
              icon: LineIconGlyph.refresh,
              onPressed: _loadInbound,
            ),
          ],
        ),
        if (_inboundError != null) ...[
          const Gap(AppSpacing.x8),
          EmbassyErrorNote(_inboundError!),
        ],
        const Gap(AppSpacing.x12),
        if (visible == null && _inboundError == null)
          const ModuleStateView(kind: ModuleStateKind.loading, eyebrow: '')
        else if (_inboundError == null && visible != null && visible.isEmpty)
          ModuleStateView(
            kind: ModuleStateKind.empty,
            eyebrow: l.embassyDlvTabInbound,
            message: _inboundFilter.isEmpty
                ? l.embassyInbEmpty
                : l.embassyNodeFilteredEmpty,
            showMark: false,
          ),
      ],
    );
    final hits = _loreHits;
    return [
      SliverToBoxAdapter(child: controls),
      if (visible != null && visible.isNotEmpty)
        SliverList.builder(
          itemCount: visible.length,
          itemBuilder: (_, index) {
            final r = visible[index];
            return NodeInboundRow(
              key: ValueKey(r.reportId),
              report: r,
              onTap: () => context.pushNode(
                context.nodeListPath(
                  '${widget.inboundAlias ? '' : '/delivery'}/inbound/${Uri.encodeComponent(r.reportId)}',
                  _filters,
                ),
              ),
            );
          },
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
          if (_tab == 0 && _outbox?.isNotEmpty == true)
            NodeMetrics({
              embassyText(context, 'Teslim edilen', 'Delivered'):
                  _outbox!.where((r) => r.status == 'delivered').length,
              embassyText(context, 'Bekleyen', 'Pending'): _outbox!
                  .where(
                    (r) => r.status == 'pending' || r.status == 'delivering',
                  )
                  .length,
              embassyText(context, 'Tekrar deneme', 'Retries'):
                  _outbox!.fold<int>(
                0,
                (n, r) => n + (r.attempts > 1 ? r.attempts - 1 : 0),
              ),
              embassyText(context, 'Başarısız', 'Failed'):
                  _outbox!.where((r) => r.status == 'dead').length,
            }),
          if (_tab == 1 && _inbound?.isNotEmpty == true)
            NodeMetrics({
              embassyText(context, 'Alınan', 'Received'): _inbound!.length,
              embassyText(context, 'Doğrulanan', 'Verified'):
                  _inbound!.where((r) => r.isVerified).length,
              embassyText(context, 'İtiraz', 'Disputes'): _inbound!
                  .where((r) => r.isDisputed || r.hasManualDispute)
                  .length,
              'Lore': _inbound!.where((r) => r.inLore).length,
            }),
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
