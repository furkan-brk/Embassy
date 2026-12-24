// Tool links on the Tools page (F-UI-16, F-FED-12..15): on-chain links with
// peers — which of our tools a peer may call and which peer tools we call —
// as a table with Operator actions and the "Propose link" form. Moved from
// Links & jobs so the catalogue and its links sit on one page; refreshed by
// `link.*` SSE events.
import 'dart:async';

import 'package:agent_tale_core/agent_tale_core.dart';
import 'package:flutter/material.dart';

import '../../../model/embassy_logic.dart';
import '../../../model/embassy_models.dart';
import '../../../model/node/node_links_jobs_models.dart';
import '../../../model/node/node_models.dart';
import '../../../service/node/node_api_links_jobs.dart';
import '../embassy/embassy_shared.dart';
import 'embassy_error_note.dart';
import 'node_design.dart';
import 'node_link_terms.dart';
import 'node_links_jobs_widgets.dart';
import 'node_scope.dart';
import 'node_table.dart';

/// Sliver group: notes, the links table and the propose form.
class NodeToolLinksSection extends StatefulWidget {
  const NodeToolLinksSection({
    super.key,
    required this.formOpen,
    this.refreshTrigger,
    this.onTool,
    this.knowsTool,
  });

  /// Propose form toggle, owned by the page header button.
  final ValueNotifier<bool> formOpen;

  /// Optional refresh trigger, owned by the page header Refresh button.
  final Listenable? refreshTrigger;

  /// A scoped tool name was tapped (filters the catalogue).
  final ValueChanged<String>? onTool;

  /// Whether a scoped tool name is in the local catalogue (links only then).
  final bool Function(String)? knowsTool;

  @override
  State<NodeToolLinksSection> createState() => _NodeToolLinksSectionState();
}

class _NodeToolLinksSectionState extends State<NodeToolLinksSection> {
  // Links state
  EmbassyLinks? _links;
  NodeError? _linksError;
  final _termsKey = GlobalKey<LinkTermsEditorState>();
  String _checkedPeer = '';
  Map<String, dynamic>? _capabilities;
  bool _checking = false;
  Future<void> _checkPeer() async {
    final peer = _proposePeer.text.trim();
    if (!isPeerAddress(peer)) {
      setState(() => _peerError = context.l10n.embassyAddressInvalid);
      return;
    }
    setState(() {
      _checking = true;
      _peerError = null;
    });
    final result =
        await NodeScope.of(context).session.api.linkCapabilities(peer);
    if (mounted) {
      setState(() {
        _checking = false;
        _checkedPeer = peer;
        _capabilities = result.data;
      });
    }
  }

  final _proposePeer = TextEditingController();
  final _proposeTools = TextEditingController();
  String? _peerError;
  String? _toolsError;
  bool _proposing = false;
  String _busyLinkKey = '';
  String _linksNotice = '';

  StreamSubscription<NodeEvent>? _sub;
  StreamSubscription<void>? _reconnectSub;
  Timer? _debounce;

  @override
  void initState() {
    super.initState();
    widget.refreshTrigger?.addListener(_loadLinks);
  }

  @override
  void didUpdateWidget(covariant NodeToolLinksSection oldWidget) {
    super.didUpdateWidget(oldWidget);
    if (oldWidget.refreshTrigger != widget.refreshTrigger) {
      oldWidget.refreshTrigger?.removeListener(_loadLinks);
      widget.refreshTrigger?.addListener(_loadLinks);
    }
  }

  @override
  void didChangeDependencies() {
    super.didChangeDependencies();
    if (_sub != null) return;
    final stream = NodeScope.of(context).events;
    _sub = stream.events.listen((e) {
      if (!isLinkEvent(e)) return;
      _debounce?.cancel();
      _debounce = Timer(const Duration(seconds: 1), _loadLinks);
    });
    _reconnectSub = stream.reconnected.listen((_) => _loadLinks());
    _loadLinks();
  }

  @override
  void dispose() {
    widget.refreshTrigger?.removeListener(_loadLinks);
    _sub?.cancel();
    _reconnectSub?.cancel();
    _debounce?.cancel();
    _proposePeer.dispose();
    _proposeTools.dispose();
    super.dispose();
  }

  Future<void> _loadLinks() async {
    final res = await NodeScope.of(context).session.api.links();
    if (!mounted) return;
    setState(() {
      _linksError = res.error;
      if (res.ok) _links = res.data ?? const EmbassyLinks();
    });
  }

  Future<void> _proposeLink() async {
    final l = context.l10n;
    final peer = _proposePeer.text.trim();
    final scope = parseScopeList(_proposeTools.text);
    setState(() {
      _peerError = isPeerAddress(peer) ? null : l.embassyAddressInvalid;
      _toolsError = scopeIssueText(context, scope);
      _linksError = null;
      _linksNotice = '';
    });
    if (_peerError != null || _toolsError != null) return;
    final editor = _termsKey.currentState;
    if (editor != null && !editor.validate()) return;
    final terms = editor?.terms;
    if (terms != null && peer != _checkedPeer) return;
    setState(() => _proposing = true);
    final res = await NodeScope.of(context)
        .session
        .api
        .createLink(peer: peer, tools: scope.tools, terms: terms);
    if (!mounted) return;
    setState(() {
      _proposing = false;
      _linksError = res.error;
      if (res.ok) {
        _checkedPeer = '';
        _capabilities = null;
        _proposePeer.clear();
        _proposeTools.clear();
        widget.formOpen.value = false;
        _linksNotice = (res.data?.pending ?? false)
            ? l.embassyPendingOnChain
            : l.embassyLinkSent;
      }
    });
    if (res.ok) await _loadLinks();
  }

  Future<void> _actOnLink(EmbassyLink link, LinkAction action) async {
    final l = context.l10n;
    final api = NodeScope.of(context).session.api;
    final key = '${link.peer}/${link.direction}';

    if (action == LinkAction.reject || action == LinkAction.revoke) {
      final ok = await ConfirmDialog.show(
        context,
        title: action == LinkAction.reject
            ? l.embassyLinkRejectTitle
            : l.embassyLinkRevokeTitle,
        message: action == LinkAction.reject
            ? l.embassyLinkRejectBody(link.peer)
            : l.embassyLinkRevokeBody(link.peer),
        confirmLabel: action == LinkAction.reject
            ? l.embassyLinkReject
            : l.embassyLinkRevoke,
        cancelLabel: l.commonCancel,
        isDestructive: true,
      );
      if (!ok || !mounted) return;
      setState(() {
        _busyLinkKey = key;
        _linksError = null;
        _linksNotice = '';
      });
      final res = action == LinkAction.reject
          ? await api.decideLink(
              peer: link.peer,
              decision: 'reject',
              direction: link.direction,
            )
          : await api.revokeLink(peer: link.peer, direction: link.direction);
      if (!mounted) return;
      setState(() {
        _busyLinkKey = '';
        _linksError = res.error;
        if (res.ok) {
          _linksNotice = (res.data?.pending ?? false)
              ? l.embassyPendingOnChain
              : l.embassyLinkSent;
        }
      });
      if (res.ok) await _loadLinks();
      return;
    }

    final choice = await showAppDialog<
        ({List<String> tools, String kind, LinkTerms? terms})>(
      context: context,
      builder: (_) => NodeLinkScopeDialog(link: link, action: action),
    );
    if (choice == null || !mounted) return;
    final tools = choice.tools;
    setState(() {
      _busyLinkKey = key;
      _linksError = null;
      _linksNotice = '';
    });
    final res = action == LinkAction.attachScope
        ? await api.attachScope(link, choice.kind, tools)
        : action == LinkAction.grant
            ? await api.grantLink(peer: link.peer, tools: tools)
            : await api.decideLink(
                peer: link.peer,
                terms: choice.terms,
                decision: linkDecisionWire(action),
                tools: tools,
                direction: link.direction,
              );
    if (!mounted) return;
    setState(() {
      _busyLinkKey = '';
      _linksError = res.error;
      if (res.ok) {
        _linksNotice = (res.data?.pending ?? false)
            ? l.embassyPendingOnChain
            : l.embassyLinkSent;
      }
    });
    if (res.ok) await _loadLinks();
  }

  Widget _proposeSection(BuildContext context) {
    final l = context.l10n;
    return ModuleSection(
      label: l.embassyProposeTitle,
      trailing: TextLinkButton(
        label: embassyText(context, 'Kapat', 'Close'),
        onPressed: () => widget.formOpen.value = false,
      ),
      child: ConstrainedBox(
        constraints: const BoxConstraints(maxWidth: 720),
        child: Column(
          crossAxisAlignment: CrossAxisAlignment.stretch,
          children: [
            LayoutBuilder(
              builder: (context, box) {
                final stacked = AppBreakpoints.isMobile(
                  box.maxWidth / MediaQuery.textScalerOf(context).scale(1),
                );
                final peerField = EmbassyField(
                  controller: _proposePeer,
                  label: l.embassyPeerAddressLabel,
                  errorText: _peerError,
                  enabled: !_proposing,
                );
                final checkButton = SecondaryButton(
                  label: embassyText(
                    context,
                    'Araçları ve kotayı kontrol et',
                    'Check tools & quota',
                  ),
                  icon: LineIconGlyph.search,
                  isLoading: _checking,
                  onPressed: _checking || _proposing ? null : _checkPeer,
                );
                if (stacked) {
                  return Column(
                    crossAxisAlignment: CrossAxisAlignment.start,
                    children: [
                      peerField,
                      const Gap(AppSpacing.x8),
                      checkButton,
                    ],
                  );
                }
                return Row(
                  crossAxisAlignment: CrossAxisAlignment.start,
                  children: [
                    Expanded(child: peerField),
                    const Gap(AppSpacing.x12),
                    checkButton,
                  ],
                );
              },
            ),
            ValueListenableBuilder<TextEditingValue>(
              valueListenable: _proposePeer,
              builder: (context, value, _) {
                final peer = value.text.trim();
                final checked = peer.isNotEmpty && peer == _checkedPeer;
                if (!checked) return const SizedBox.shrink();
                return Padding(
                  padding: const EdgeInsets.only(top: AppSpacing.x12),
                  child: Column(
                    crossAxisAlignment: CrossAxisAlignment.start,
                    children: [
                      if (_capabilities?['link_scope_v2'] == true) ...[
                        Wrap(
                          spacing: AppSpacing.x8,
                          runSpacing: AppSpacing.x6,
                          children: [
                            for (final tool
                                in (_capabilities?['tools'] as List? ?? [])
                                    .whereType<String>())
                              ActionChip(
                                label: Text(tool),
                                onPressed: () {
                                  final list =
                                      parseScopeList(_proposeTools.text).tools;
                                  _proposeTools.text =
                                      {...list, tool}.join('\n');
                                },
                              ),
                          ],
                        ),
                        LinkTermsEditor(key: _termsKey),
                      ] else
                        InlineNote(
                          embassyText(
                            context,
                            'Koşullu bağlantı desteği doğrulanamadı. Yalnızca araç listesi gönderilebilir.',
                            'Could not verify support for conditions. Only a tool list can be sent.',
                          ),
                        ),
                    ],
                  ),
                );
              },
            ),
            const Gap(AppSpacing.x12),
            EmbassyScopeField(
              controller: _proposeTools,
              errorText: _toolsError,
              enabled: !_proposing,
            ),
            const Gap(AppSpacing.x12),
            Align(
              alignment: Alignment.centerLeft,
              child: PrimaryButton(
                label: l.embassyPropose,
                isLoading: _proposing,
                onPressed: _proposing ? null : _proposeLink,
              ),
            ),
          ],
        ),
      ),
    );
  }

  NodeTableRow _row(BuildContext context, EmbassyLink link, String self) {
    final l = context.l10n;
    final isOperator =
        NodeScope.of(context).session.roles.contains(NodeRole.operator);
    final id = '${link.peer}/${link.direction}';
    final busy = _busyLinkKey == id;
    final actions =
        isOperator ? linkActions(link, self).toList() : const <LinkAction>[];
    final tools = link.effectiveTools ??
        link.agreedTools ??
        link.pendingTools ??
        const <String>[];
    final stateText = [
      if (link.state != 'none' || !link.hasPending)
        switch (link.state) {
          'active' => l.embassyAgrStatusActive,
          'revoked' => l.embassyPeerTrustRevoked,
          'none' => l.embassyLinkNone,
          _ => link.state,
        },
      if (link.hasPending)
        switch (link.pending) {
          'proposed' => l.embassyAgrStatusProposed,
          'countered' => l.embassyLinkCounter,
          _ => link.pending,
        },
    ].join(' · ');
    final terms = link.agreedTerms ?? link.pendingTerms;
    final extra = '+${tools.length - 2}';
    return NodeTableRow(
      key: ValueKey(id),
      cells: [
        NodeCellText(
          link.peerName.isNotEmpty ? link.peerName : shortAddress(link.peer),
          sub: link.peerName.isNotEmpty ? shortAddress(link.peer) : null,
        ),
        Text(
          link.isOut
              ? embassyText(context, 'Biz çağırıyoruz', 'We call')
              : embassyText(context, 'Bize açık', 'Open to them'),
        ),
        tools.isEmpty
            ? const Text(kNodeEmptyCell)
            : Wrap(
                spacing: AppSpacing.x8,
                runSpacing: AppSpacing.x4,
                children: [
                  for (final t in tools.take(2))
                    widget.onTool == null ||
                            link.isOut ||
                            !(widget.knowsTool?.call(t) ?? true)
                        ? Text(t, style: context.type.monoSmall)
                        : TextLinkButton(
                            label: t,
                            onPressed: () => widget.onTool!(t),
                          ),
                  if (tools.length > 2) Text(extra, style: context.type.small),
                ],
              ),
        terms == null
            ? const Text(kNodeEmptyCell)
            : LinkTermsSummary(
                terms,
                remaining: link.agreedTerms == null ? null : link.remaining,
                nextAt: link.agreedTerms == null ? null : link.nextAt,
              ),
        Column(
          crossAxisAlignment: CrossAxisAlignment.start,
          mainAxisSize: MainAxisSize.min,
          children: [
            NodeStatusLabel(
              label: stateText,
              color: embassyStateColor(
                context,
                link.hasPending ? link.pending : link.state,
              ),
            ),
            if (actions.isNotEmpty) ...[
              const Gap(AppSpacing.x8),
              Wrap(
                spacing: AppSpacing.x8,
                runSpacing: AppSpacing.x8,
                children: [
                  for (final a in actions)
                    if (a == LinkAction.accept || a == LinkAction.acceptCounter)
                      PrimaryButton(
                        label: nodeLinkActionLabel(context, a),
                        isLoading: busy,
                        onPressed: busy ? null : () => _actOnLink(link, a),
                      )
                    else if (a == LinkAction.revoke)
                      TextLinkButton(
                        label: nodeLinkActionLabel(context, a),
                        onPressed: busy ? null : () => _actOnLink(link, a),
                      )
                    else if (a == LinkAction.reject)
                      DestructiveButton(
                        label: nodeLinkActionLabel(context, a),
                        isLoading: busy,
                        onPressed: busy ? null : () => _actOnLink(link, a),
                      )
                    else
                      SecondaryButton(
                        label: nodeLinkActionLabel(context, a),
                        isLoading: busy,
                        onPressed: busy ? null : () => _actOnLink(link, a),
                      ),
                ],
              ),
            ],
          ],
        ),
      ],
    );
  }

  @override
  Widget build(BuildContext context) {
    final l = context.l10n;
    String t(String tr, String en) => embassyText(context, tr, en);
    final isOperator =
        NodeScope.of(context).session.roles.contains(NodeRole.operator);
    final view = _links;
    final list = view?.links;
    final self = view?.self ?? '';
    return SliverMainAxisGroup(
      slivers: [
        if (isOperator)
          SliverToBoxAdapter(
            child: ValueListenableBuilder<bool>(
              valueListenable: widget.formOpen,
              builder: (context, open, _) =>
                  open ? _proposeSection(context) : const SizedBox.shrink(),
            ),
          ),
        SliverToBoxAdapter(
          child: ModuleSection(
            label: l.embassyLjTabLinks,
            trailing: list != null && list.isNotEmpty
                ? Text(list.length.toString(), style: context.type.small)
                : null,
            child: Column(
              crossAxisAlignment: CrossAxisAlignment.stretch,
              children: [
                Text(
                  t(
                    'Eşlerle zincir üstü araç bağlantıları: hangi aracımızı çağırabilecekleri ve hangi araçlarını çağırabileceğimiz.',
                    'On-chain tool links with peers: which of our tools they may call and which of theirs we call.',
                  ),
                  style: context.type.small,
                ),
                if (!isOperator) ...[
                  const Gap(AppSpacing.x8),
                  InlineNote(l.embassyLjOperatorOnlyWrite, tone: NoteTone.info),
                ],
                if (_linksNotice.isNotEmpty) ...[
                  const Gap(AppSpacing.x8),
                  InlineNote(_linksNotice, tone: NoteTone.ok),
                ],
                if (_linksError != null) ...[
                  const Gap(AppSpacing.x8),
                  EmbassyErrorNote(_linksError!, onRetry: _loadLinks),
                ],
                const Gap(AppSpacing.x12),
              ],
            ),
          ),
        ),
        SliverToBoxAdapter(
          child: NodeTable(
            columns: [
              NodeColumn(t('Eş', 'Peer'), flex: 3),
              NodeColumn(t('Yön', 'Direction')),
              NodeColumn(t('Araçlar', 'Tools'), flex: 3),
              NodeColumn(t('Koşullar', 'Terms'), flex: 3),
              NodeColumn(t('Durum', 'State'), flex: 3),
            ],
            rows: [
              for (final link in list ?? const <EmbassyLink>[])
                _row(context, link, self),
            ],
            placeholder: list == null
                ? (_linksError == null ? const NodeTableSkeleton() : null)
                : NodeTableNote(l.embassyLinksEmpty),
          ),
        ),
      ],
    );
  }
}
