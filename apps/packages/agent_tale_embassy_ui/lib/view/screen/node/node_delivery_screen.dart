// Delivery hub (F-UI-14):
// - Tab 0 (Outbox): outbound delivery queue, status filter, attempt counter,
//   next retry time, and Operator retry for dead envelopes.
// - Tab 1 (Inbound): received reports with verification status filter, detail
//   navigation, and Officer local Lore search (data stays on this node).
import 'dart:async';
import 'dart:math' as math;

import 'package:agent_tale_core/agent_tale_core.dart';
import 'package:flutter/material.dart';

import '../../../model/node/node_delivery_models.dart';
import '../../../model/node/node_models.dart';
import '../../../service/node/node_api_delivery.dart';
import '../../widget/node/embassy_error_note.dart';
import '../../widget/node/node_delivery_path.dart';
import '../../widget/node/node_delivery_widgets.dart';
import '../../widget/node/node_design.dart';
import '../../widget/node/node_feedback.dart';
import '../../widget/node/node_link_terms.dart';
import '../../widget/node/node_role_labels.dart';
import '../../widget/node/node_scope.dart';
import 'node_inbound_detail_screen.dart';

class NodeDeliveryScreen extends StatefulWidget {
  const NodeDeliveryScreen({
    super.key,
    this.initialTab = 1,
    this.initialStatus = '',
    this.inboundAlias = false,
    this.detailOpen = false,
  });
  final String initialStatus;
  final bool inboundAlias;

  /// A nested detail route already owns the only visible report preview.
  final bool detailOpen;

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
        if (_tab == 0) 'tab': 'outbox',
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
      _mobileOutbox = false;
      _showLore = false;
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
    for (final q in _queries) {
      q.dispose();
    }
    _loreQuery.dispose();
    super.dispose();
  }

  Future<void> _loadOutbox() async {
    final version = ++_outVersion;
    final res = await NodeScope.of(context).session.api.outbox();
    if (!mounted || version != _outVersion) return;
    final previous = _outboxError;
    setState(() {
      _outboxError = res.error;
      if (res.ok) _outbox = res.data ?? const [];
    });
    if (_outbox != null) {
      showEmbassyRefreshError(context, res.error, previous: previous);
    }
  }

  Future<void> _loadInbound() async {
    final version = ++_inVersion;
    final res = await NodeScope.of(context).session.api.inboundReports();
    if (!mounted || version != _inVersion) return;
    final previous = _inboundError;
    setState(() {
      _inboundError = res.error;
      if (res.ok) _inbound = res.data ?? const [];
    });
    if (_inbound != null) {
      showEmbassyRefreshError(context, res.error, previous: previous);
    }
  }

  Future<void> _retryEnvelope(NodeOutboxEnvelope env) async {
    setState(() => _retryingId = env.envelopeId);
    final res =
        await NodeScope.of(context).session.api.retryOutbox(env.envelopeId);
    if (!mounted) return;
    if (!res.ok) {
      setState(() => _retryingId = '');
      showEmbassyError(context, res.error!);
      return;
    }
    setState(() {
      _retryingId = '';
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
    AppSnackBar.success(context, context.l10n.embassyOutboxRetryQueued);
    await _loadOutbox();
  }

  Future<void> _searchLore() async {
    final version = ++_loreVersion;
    final q = _loreQuery.text.trim();
    if (q.isEmpty) {
      setState(() {
        _searchingLore = false;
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
    if (!mounted || version != _loreVersion) return;
    setState(() {
      _searchingLore = false;
      _loreError = res.error;
      if (res.ok) _loreHits = res.data ?? const [];
    });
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

  final _queries = [TextEditingController(), TextEditingController()];
  final _selected = <String?>[null, null];
  bool _showLore = false;
  bool _mobileOutbox = false;
  int _outVersion = 0;
  int _inVersion = 0;
  int _loreVersion = 0;

  String get _status => _tab == 0 ? _outboxFilter : _inboundFilter;
  bool get _incoming => _tab == 1;

  Widget _metrics(BuildContext context) {
    String tr(String a, String b) => embassyText(context, a, b);
    final reports = _inbound;
    final envelopes = _outbox;
    // Reserve the taller set when localized labels wrap, so switching
    // folders never moves the tabs or the start of the list.
    return IndexedStack(
      index: _incoming ? 0 : 1,
      children: [
        NodeMetrics({
          tr('Alınan', 'Received'): reports?.length,
          tr('Doğrulanan', 'Verified'):
              reports?.where((r) => r.isVerified).length,
          tr('İtiraz', 'Disputes'):
              reports?.where((r) => r.isDisputed || r.hasManualDispute).length,
          'Lore': reports?.where((r) => r.inLore).length,
        }),
        NodeMetrics({
          tr('Teslim edilen', 'Delivered'):
              envelopes?.where((r) => r.isDelivered).length,
          tr('Bekleyen', 'Pending'):
              envelopes?.where((r) => r.isPending || r.isDelivering).length,
          tr('Tekrar deneme', 'Retries'): envelopes?.fold<int>(
            0,
            (n, r) => n + (r.attempts > 1 ? r.attempts - 1 : 0),
          ),
          tr('Başarısız', 'Failed'): envelopes?.where((r) => r.isDead).length,
        }),
      ],
    );
  }

  Widget _header(
    BuildContext context,
    bool officer,
    bool lore, {
    required bool compact,
  }) {
    final l = context.l10n;
    String tr(String a, String b) => embassyText(context, a, b);
    final dead = _outbox?.where((e) => e.isDead).length ?? 0;
    return Column(
      crossAxisAlignment: CrossAxisAlignment.stretch,
      children: [
        ModulePageHeader(
          eyebrow: '',
          title: l.embassyNodeNavDelivery,
          subtitle: tr(
            'Eş düğümlerden gelen ve giden rapor teslimatları.',
            'Inbound and outbound report deliveries with peer nodes.',
          ),
        ),
        const Gap(AppSpacing.x20),
        _metrics(context),
        ConstrainedBox(
          constraints:
              const BoxConstraints(minHeight: kMinInteractiveDimension),
          child: Row(
            children: [
              Expanded(
                child: AppTabs(
                  revealSelected: true,
                  tabs: [
                    AppTab(
                      label: tr('Gelen', 'Inbox'),
                      icon: LineIconGlyph.mailCheck,
                      count: _inbound?.length,
                    ),
                    AppTab(
                      label: tr('Giden', 'Outbox'),
                      icon: LineIconGlyph.send,
                      count: _outbox?.length,
                    ),
                  ],
                  selected: 1 - _tab,
                  onChanged: (i) {
                    setState(() {
                      _tab = 1 - i;
                      _showLore = false;
                      _mobileOutbox = false;
                    });
                    context.selectNodeList('/delivery', _filters);
                  },
                ),
              ),
              if (compact && _incoming && officer && !lore)
                Tooltip(
                  message: l.embassyInbLoreSearchSection,
                  child: TextLinkButton(
                    label: 'Lore',
                    icon: LineIconGlyph.search,
                    onPressed: () => setState(() => _showLore = true),
                  ),
                ),
            ],
          ),
        ),
        const Gap(AppSpacing.x8),
        PageToolbar(
          search: AppTextField(
            key: ValueKey(lore ? 'lore-query' : 'delivery-query-$_tab'),
            controller: lore ? _loreQuery : _queries[_tab],
            prefixIcon: const Center(
              widthFactor: 1,
              child: LineIcon(LineIconGlyph.search, size: 18),
            ),
            hint: lore
                ? tr('Yerel Lore’da ara', 'Search local Lore')
                : tr('Listedeki teslimatlarda ara', 'Search listed deliveries'),
            dense: true,
            onChanged: lore ? null : (_) => setState(() {}),
            onSubmitted: lore ? (_) => _searchLore() : null,
          ),
          filters: [
            if (lore)
              SecondaryButton(
                label: l.embassyInbLoreSearchCta,
                isLoading: _searchingLore,
                onPressed: _searchingLore ? null : _searchLore,
              )
            else ...[
              SizedBox(
                width: 204,
                child: AppDropdown<String>(
                  label: _incoming
                      ? l.embassyInbFilterStatus
                      : l.embassyOutboxFilterStatus,
                  value: _status,
                  items: [
                    AppDropdownItem('', l.embassyAgrFilterAll),
                    for (final status
                        in _incoming ? kInboundStatuses : kOutboxStatuses)
                      AppDropdownItem(
                        status,
                        _incoming
                            ? nodeInboundStatusLabel(context, status)
                            : nodeOutboxStatusLabel(context, status),
                      ),
                  ],
                  onChanged: _selectStatus,
                ),
              ),
              SecondaryButton(
                label: l.embassyAppRefresh,
                icon: LineIconGlyph.refresh,
                onPressed: () {
                  // Asked for by hand: a repeated failure shows again.
                  _inboundError = _outboxError = null;
                  _incoming ? _loadInbound() : _loadOutbox();
                },
              ),
            ],
            if (_incoming && officer && (!compact || lore))
              TextLinkButton(
                label: lore
                    ? tr('Listeye dön', 'Back to list')
                    : l.embassyInbLoreSearchSection,
                onPressed: () => setState(() => _showLore = !lore),
              ),
          ],
        ),
        const Gap(AppSpacing.x8),
        if (lore)
          InlineNote(l.embassyInbLoreDataStaysNote, tone: NoteTone.info),
        if (!_incoming && dead > 0)
          InlineNote(l.embassyOutboxDeadAlert(dead), tone: NoteTone.error),
      ],
    );
  }

  List<Widget> _list(
    BuildContext context,
    List<DeliveryItem> items,
    bool split,
    bool lore,
  ) {
    final l = context.l10n;
    final error = lore
        ? _loreError
        : _incoming
            ? (_inbound == null ? _inboundError : null)
            : (_outbox == null ? _outboxError : null);
    final loading = lore
        ? _searchingLore
        : _incoming
            ? _inbound == null
            : _outbox == null;
    final filtered =
        _status.isNotEmpty || _queries[_tab].text.trim().isNotEmpty;
    return [
      if (error != null)
        SliverToBoxAdapter(
          child: EmbassyErrorNote(
            error,
            onRetry: lore
                ? _searchLore
                : _incoming
                    ? _loadInbound
                    : _loadOutbox,
          ),
        ),
      if (loading && error == null)
        const SliverToBoxAdapter(
          child: ModuleStateView(kind: ModuleStateKind.loading, eyebrow: ''),
        )
      else if (lore) ...[
        if (error == null && _loreHits != null && _loreHits!.isEmpty)
          SliverToBoxAdapter(
            child: Text(l.embassyInbLoreSearchEmpty, style: context.type.small),
          ),
        if (error == null && _loreHits != null)
          SliverList.builder(
            itemCount: _loreHits!.length,
            itemBuilder: (_, i) => _loreHit(context, _loreHits![i]),
          ),
      ] else if (items.isEmpty && error == null)
        SliverToBoxAdapter(
          child: ModuleStateView(
            kind: ModuleStateKind.empty,
            eyebrow: '',
            message: filtered
                ? l.embassyNodeFilteredEmpty
                : _incoming
                    ? l.embassyInbEmpty
                    : l.embassyOutboxEmpty,
            showMark: false,
          ),
        )
      else
        SliverList.builder(
          itemCount: items.length,
          itemBuilder: (_, index) {
            final item = items[index];
            return Column(
              key: ValueKey(item.id),
              children: [
                NodeDeliveryRow(
                  item: item,
                  selected: split && item.id == _selected[_tab],
                  onTap: () {
                    setState(() {
                      _selected[_tab] = item.id;
                      _mobileOutbox = !split && !_incoming;
                    });
                    if (!split && _incoming) {
                      context.pushNode(
                        context.nodeListPath(
                          '${widget.inboundAlias ? '' : '/delivery'}/inbound/${Uri.encodeComponent(item.id)}',
                          _filters,
                        ),
                      );
                    }
                  },
                ),
                Divider(height: 1, color: context.colors.border),
              ],
            );
          },
        ),
    ];
  }

  Widget _reader(
    BuildContext context,
    DeliveryItem item,
    bool canRetry, {
    bool compact = false,
  }) {
    if (item.inbound != null) {
      return NodeInboundDetailScreen(
        key: ValueKey((item.id, item.status, item.inbound!.anchoredHash)),
        id: item.id,
        embedded: true,
      );
    }
    return NodeOutboxDetail(
      item: item,
      canRetry: canRetry,
      retrying: _retryingId.isNotEmpty,
      onRetry: () => _retryEnvelope(item.outbound!),
      compact: compact,
    );
  }

  @override
  Widget build(BuildContext context) {
    final roles = NodeScope.of(context).session.roles;
    final canRetry = roles.contains(NodeRole.operator);
    final officer = roles.contains(NodeRole.officer);
    final lore = officer && _incoming && _showLore;
    final query = _queries[_tab].text.trim().toLowerCase();
    final items = (_incoming
                ? _inbound?.map(DeliveryItem.received)
                : _outbox?.map(DeliveryItem.sent))
            ?.where(
              (item) =>
                  (_status.isEmpty || item.status == _status) &&
                  item.matches(context, query),
            )
            .toList() ??
        <DeliveryItem>[];
    items.sort(DeliveryItem.newestFirst);
    final chosen = items.where((e) => e.id == _selected[_tab]).firstOrNull;
    final item = chosen ?? items.firstOrNull;
    if (chosen == null) _mobileOutbox = false;
    _selected[_tab] = item?.id;
    return LayoutBuilder(
      builder: (context, box) {
        final width = math.min(box.maxWidth, AppSizing.pageMaxWide) -
            AppSpacing.screenH(box.maxWidth) * 2;
        final scaled = width / MediaQuery.textScalerOf(context).scale(1);
        final split = AppBreakpoints.isDesktop(scaled);
        final header = _header(
          context,
          officer,
          lore,
          compact: AppBreakpoints.isNarrow(scaled),
        );
        if (!split || lore || widget.detailOpen) {
          if (!split && !_incoming && _mobileOutbox && chosen != null) {
            void close() => setState(() => _mobileOutbox = false);
            return PopScope(
              canPop: false,
              onPopInvokedWithResult: (popped, _) {
                if (!popped) close();
              },
              child: ModulePage(
                key: ValueKey(chosen.id),
                child: Column(
                  crossAxisAlignment: CrossAxisAlignment.stretch,
                  children: [
                    TextLinkButton(
                      label: embassyText(
                        context,
                        'Giden kutusuna dön',
                        'Back to outbox',
                      ),
                      icon: LineIconGlyph.arrowL,
                      onPressed: close,
                    ),
                    _reader(context, chosen, canRetry),
                  ],
                ),
              ),
            );
          }
          return ModulePage(
            key: PageStorageKey('mobile-$_tab-$lore'),
            maxWidth: AppSizing.pageMaxWide,
            slivers: _list(context, items, false, lore),
            child: header,
          );
        }
        return ModulePage(
          maxWidth: AppSizing.pageMaxWide,
          scrollable: false,
          bottomPadding: AppSpacing.x16,
          child: LayoutBuilder(
            builder: (context, space) => Column(
              crossAxisAlignment: CrossAxisAlignment.stretch,
              children: [
                ConstrainedBox(
                  constraints: BoxConstraints(maxHeight: space.maxHeight * .65),
                  child: SingleChildScrollView(
                    primary: false,
                    child: header,
                  ),
                ),
                Divider(height: 1, color: context.colors.border),
                Expanded(
                  child: Row(
                    crossAxisAlignment: CrossAxisAlignment.stretch,
                    children: [
                      Expanded(
                        flex: 2,
                        child: CustomScrollView(
                          key: PageStorageKey('delivery-list-$_tab'),
                          primary: false,
                          slivers: _list(context, items, true, false),
                        ),
                      ),
                      VerticalDivider(
                        width: 1,
                        color: context.colors.border,
                      ),
                      Expanded(
                        flex: 3,
                        child: item == null
                            ? Center(
                                child: LineIcon(
                                  LineIconGlyph.mailCheck,
                                  size: 48,
                                  color: context.colors.textM,
                                ),
                              )
                            : SingleChildScrollView(
                                key: ValueKey('reader-$_tab-${item.id}'),
                                primary: false,
                                padding: const EdgeInsets.symmetric(
                                  horizontal: AppSpacing.x28,
                                  vertical: AppSpacing.x16,
                                ),
                                child: Align(
                                  alignment: Alignment.topLeft,
                                  child: ConstrainedBox(
                                    constraints: const BoxConstraints(
                                      maxWidth: AppSizing.pageMax,
                                    ),
                                    child: _reader(
                                      context,
                                      item,
                                      canRetry,
                                      compact: true,
                                    ),
                                  ),
                                ),
                              ),
                      ),
                    ],
                  ),
                ),
              ],
            ),
          ),
        );
      },
    );
  }
}
