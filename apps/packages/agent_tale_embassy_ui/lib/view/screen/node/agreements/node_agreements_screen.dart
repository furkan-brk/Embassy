// Agreements page (F-UI-07..11, F-UI-18): the list with the officer's open
// decisions first, the card of the selected agreement, the propose and
// incoming review modals, plus
// partner nodes and report templates tabs.
import 'dart:async';

import 'package:agent_tale_core/agent_tale_core.dart';
import 'package:flutter/material.dart';

import '../../../../model/node/node_delivery_models.dart';
import '../../../../model/node/node_fed_models.dart';
import '../../../../model/node/node_models.dart';
import '../../../../service/node/node_api_delivery.dart';
import '../../../../service/node/node_api_fed.dart';
import '../../../../service/node/node_event_stream.dart';
import '../../../widget/node/agreements/node_agreement_dialogs.dart';
import '../../../widget/node/agreements/node_agreement_widgets.dart';
import '../../../widget/node/common/node_feedback.dart';
import '../../../widget/node/partners/node_partner_widgets.dart';
import '../../../widget/node/shell/node_scope.dart';

class NodeAgreementsScreen extends StatefulWidget {
  const NodeAgreementsScreen({
    super.key,
    this.initialTab = 0,
    this.initialStatus = '',
    this.initialPartner = '',
  });
  final String initialStatus;

  /// Wallet of the partner whose agreements are listed; empty lists all.
  final String initialPartner;
  final int initialTab;

  @override
  State<NodeAgreementsScreen> createState() => _NodeAgreementsScreenState();
}

class _NodeAgreementsScreenState extends State<NodeAgreementsScreen> {
  late int _tab = widget.initialTab;

  String get _validStatus => kAgreementStatuses.contains(widget.initialStatus)
      ? widget.initialStatus
      : '';
  late String _status = _validStatus;
  late String _partner = widget.initialPartner;

  List<NodeAgreement>? _list;
  NodeError? _error;
  String _busyAction = '';
  String? _selected;

  Map<String, NodePeer> _peersByWallet = const {};
  Map<String, NodeDirectoryEntry> _directoryByWallet = const {};
  Map<String, NodeTemplate> _templatesByHash = const {};
  List<NodeInboundReport> _reports = const [];
  String _localNodeLabel = '';
  bool _metaLoaded = false;
  final ValueNotifier<int> _newTemplateTrigger = ValueNotifier<int>(0);
  final ValueNotifier<int> _addPartnerTrigger = ValueNotifier<int>(0);

  NodeLiveRefresher? _live;

  @override
  void didUpdateWidget(NodeAgreementsScreen oldWidget) {
    super.didUpdateWidget(oldWidget);
    if (widget.initialTab != oldWidget.initialTab) _tab = widget.initialTab;
    final statusMoved = widget.initialStatus != oldWidget.initialStatus &&
        _status != _validStatus;
    final partnerMoved = widget.initialPartner != oldWidget.initialPartner &&
        _partner != widget.initialPartner;
    if (statusMoved) _status = _validStatus;
    if (partnerMoved) _partner = widget.initialPartner;
    if (statusMoved || partnerMoved) {
      _list = null;
      _loadAgreements();
    }
  }

  @override
  void didChangeDependencies() {
    super.didChangeDependencies();
    if (_live == null) {
      _live = NodeLiveRefresher(
        stream: NodeScope.of(context).events,
        matches: (e) =>
            e.type.startsWith('agreement') ||
            e.type.startsWith('inbound.') ||
            e.type == 'delivery.acked',
        onRefresh: _refreshAll,
      );
      _refreshAll();
    }
  }

  @override
  void dispose() {
    _live?.cancel();
    _newTemplateTrigger.dispose();
    _addPartnerTrigger.dispose();
    super.dispose();
  }

  Future<void> _refreshAll() async {
    await _loadAgreements();
    if (!mounted) return;
    if (!_metaLoaded) {
      _metaLoaded = true;
      unawaited(_loadMeta());
    } else if (canReadNodePeers(NodeScope.of(context).session.roles)) {
      unawaited(_loadReports());
    }
  }

  Future<void> _loadAgreements() async {
    final status = _status;
    final partner = _partner;
    final r = await NodeScope.of(
      context,
    ).session.api.agreements(status: status, counterparty: partner);
    if (!mounted || status != _status || partner != _partner) return;
    final previous = _error;
    setState(() {
      _error = r.error;
      _list = r.data ?? _list;
    });
    if (_list != null) {
      showEmbassyRefreshError(context, r.error, previous: previous);
    }
  }

  Future<void> _loadMeta() async {
    final session = NodeScope.of(context).session;
    final api = session.api;
    final canRead = canReadNodePeers(session.roles);
    final (peersRes, dirRes, tplRes, repRes) = await (
      canRead
          ? api.peers()
          : Future.value(const NodeResult<List<NodePeer>>.ok([])),
      canRead
          ? api.directory()
          : Future.value(const NodeResult<NodeDirectory>.ok(null)),
      api.templates(),
      canRead
          ? api.inboundReports()
          : Future.value(const NodeResult<List<NodeInboundReport>>.ok([])),
    ).wait;
    if (!mounted) return;

    final peersMap = <String, NodePeer>{
      for (final p in peersRes.data ?? const <NodePeer>[])
        if (p.wallet.isNotEmpty) p.wallet.toLowerCase(): p,
    };
    final dirMap = <String, NodeDirectoryEntry>{};
    var selfLabel = '';
    for (final entry in dirRes.data?.nodes ?? const <NodeDirectoryEntry>[]) {
      if (entry.node.isNotEmpty) dirMap[entry.node.toLowerCase()] = entry;
      if (entry.self && entry.displayName.isNotEmpty) {
        selfLabel = entry.displayName;
      }
    }
    final tplMap = <String, NodeTemplate>{};
    for (final t in tplRes.data ?? const <NodeTemplate>[]) {
      final h = t.templateHash.trim().toLowerCase();
      if (h.isNotEmpty) {
        tplMap[h] = t;
        if (h.startsWith('0x')) tplMap[h.substring(2)] = t;
      }
    }
    setState(() {
      if (peersMap.isNotEmpty) _peersByWallet = peersMap;
      if (dirMap.isNotEmpty) _directoryByWallet = dirMap;
      if (tplMap.isNotEmpty) _templatesByHash = tplMap;
      if (repRes.data != null) _reports = repRes.data!;
      if (selfLabel.isNotEmpty) _localNodeLabel = selfLabel;
    });
  }

  Future<void> _loadReports() async {
    final repRes = await NodeScope.of(context).session.api.inboundReports();
    if (!mounted || repRes.data == null) return;
    setState(() => _reports = repRes.data!);
  }

  Map<String, String> get _filters => {'status': _status, 'partner': _partner};

  /// Lists the agreements of [wallet] in every state; empty lists all.
  void _showPartner(String wallet) {
    setState(() {
      _tab = 0;
      _partner = wallet;
      if (wallet.isNotEmpty) _status = '';
      _list = null;
    });
    context.selectNodeList('/agreements', _filters);
    _loadAgreements();
  }

  Future<void> _openProposeModal({
    String? initialTemplateHash,
    String? initialProvider,
  }) async {
    final created = await showNodeProposeAgreementDialog(
      context,
      initialTemplateHash: initialTemplateHash,
      initialProvider: initialProvider ?? (_partner.isEmpty ? null : _partner),
    );
    if (!mounted || created == null) return;
    setState(() {
      _tab = 0;
      _selected = created.id;
      // The new agreement must be in the list it is selected in.
      if (!sameHex(created.counterparty, _partner)) _partner = '';
    });
    context.selectNodeList('/agreements', _filters);
    await _loadAgreements();
  }

  Future<void> _openReviewIncoming(NodeAgreement agreement) async {
    final updated = await showNodeReviewIncomingDialog(
      context,
      agreement: agreement,
      peersByWallet: _peersByWallet,
      directoryByWallet: _directoryByWallet,
      templatesByHash: _templatesByHash,
    );
    if (!mounted || updated == null) return;
    setState(() => _selected = updated.id);
    await _loadAgreements();
  }

  Future<void> _withdraw(NodeAgreement agreement) async {
    final reason = await askNodeWithdrawReason(context, agreement);
    if (reason == null || !mounted) return;
    await _runQuickDecision(agreement, 'withdraw', reason: reason);
  }

  Future<void> _runQuickDecision(
    NodeAgreement agreement,
    String decision, {
    String reason = '',
  }) async {
    NodeError? error;
    setState(() => _busyAction = decision);
    final updated = await runNodeDecision(
      context,
      agreement: agreement,
      decision: decision,
      reason: reason,
      onError: (e) => error = e,
    );
    if (!mounted) return;
    setState(() => _busyAction = '');
    if (error case final e?) showEmbassyError(context, e);
    if (updated != null) {
      AppSnackBar.success(context, context.l10n.embassyAgrDecisionSent);
      await _loadAgreements();
    }
  }

  void _openFullDetail(NodeAgreement agreement) {
    // Not pushed: the address bar names the agreement, so it can be reloaded
    // and shared. The list stays underneath.
    context.goNode(
      context.nodeListPath(
        '/agreements/${Uri.encodeComponent(agreement.id)}',
        _filters,
      ),
    );
  }

  Widget _agreementsBody(BuildContext context, {required bool officer}) {
    final raw = _list;
    final list =
        raw == null ? null : nodeAgreementsByUrgency(raw, isOfficer: officer);
    final selected = list == null || list.isEmpty
        ? null
        : list.where((a) => a.id == _selected).firstOrNull ?? list.first;

    final filtered = _status.isNotEmpty || _partner.isNotEmpty;
    final table = NodeAgreementTable(
      agreements: list,
      selectedId: selected?.id,
      statusFilter: _status,
      onStatusChanged: (next) {
        setState(() {
          _status = next;
          _list = null;
        });
        context.selectNodeList('/agreements', _filters);
        _loadAgreements();
      },
      onSelect: (a) => setState(() => _selected = a.id),
      peersByWallet: _peersByWallet,
      directoryByWallet: _directoryByWallet,
      templatesByHash: _templatesByHash,
      isOfficer: officer,
      filtered: filtered,
      error: list == null ? _error : null,
      onRetry: _loadAgreements,
    );

    final inspector = selected == null
        ? null
        : NodeAgreementInspectorCard(
            key: ValueKey(selected.id),
            agreement: selected,
            peersByWallet: _peersByWallet,
            directoryByWallet: _directoryByWallet,
            templatesByHash: _templatesByHash,
            reports: _reports,
            localNodeLabel: _localNodeLabel,
            isOfficer: officer,
            busyAction: _busyAction,
            onReviewIncoming: () => _openReviewIncoming(selected),
            onCancelMutual: () =>
                _runQuickDecision(selected, 'request_cancellation'),
            onWithdraw: () => _withdraw(selected),
            onOpenFullDetail: () => _openFullDetail(selected),
          );

    return Column(
      crossAxisAlignment: CrossAxisAlignment.stretch,
      children: [
        if (_partner.isNotEmpty) ...[
          const Gap(AppSpacing.x16),
          Wrap(
            spacing: AppSpacing.x12,
            runSpacing: AppSpacing.x8,
            crossAxisAlignment: WrapCrossAlignment.center,
            children: [
              Text(
                context.l10n.embassyAgrWithPartner(
                  nodeResolvePeerLabel(
                    _partner,
                    peers: _peersByWallet,
                    directory: _directoryByWallet,
                  ),
                ),
                style: context.type.h3,
              ),
              TextLinkButton(
                label: context.l10n.embassyAgrAllPartners,
                onPressed: () => _showPartner(''),
              ),
            ],
          ),
        ],
        const Gap(AppSpacing.x20),
        LayoutBuilder(
          builder: (context, box) {
            final scaled =
                box.maxWidth / MediaQuery.textScalerOf(context).scale(1);
            // Only a node without agreements gives the list the whole width;
            // a filter or a reload must not move the columns.
            final split = AppBreakpoints.isDesktop(scaled) &&
                (inspector != null || list == null || filtered);
            if (split) {
              return Row(
                crossAxisAlignment: CrossAxisAlignment.start,
                children: [
                  Expanded(child: table),
                  const Gap(AppSpacing.x20),
                  SizedBox(
                    width: kNodeAgreementCardWidth,
                    child: inspector ??
                        NodeAgreementInspectorPlaceholder(
                          loading: list == null,
                        ),
                  ),
                ],
              );
            }
            return Column(
              crossAxisAlignment: CrossAxisAlignment.stretch,
              children: [
                table,
                if (inspector != null) ...[
                  const Gap(AppSpacing.x16),
                  inspector,
                ],
              ],
            );
          },
        ),
      ],
    );
  }

  @override
  Widget build(BuildContext context) {
    final l = context.l10n;
    final roles = NodeScope.of(context).session.roles;
    final officer = roles.contains(NodeRole.officer);
    final tabs = [0, if (canReadNodePeers(roles)) 1, 2];
    final activeTab = tabs.contains(_tab) ? _tab : 0;
    final (String title, String subtitle) = switch (activeTab) {
      1 => (
          l.embassyAgrTabPartners,
          context.l10n.embassyAgreementsPartnersHelp,
        ),
      2 => (
          context.l10n.embassyAgreementsReportTemplates,
          context.l10n.embassyAgreementsTemplatesHelp,
        ),
      _ => (l.embassyAgrHeroTitle, l.embassyAgrHeroSubtitle),
    };
    final operator = roles.contains(NodeRole.operator);
    final (String? ctaLabel, VoidCallback? onCta) = switch (activeTab) {
      0 when officer => (l.embassyAgrProposeCta, _openProposeModal),
      1 when operator => (l.embassyPeerAdd, () => _addPartnerTrigger.value++),
      2 when officer => (l.embassyTplNew, () => _newTemplateTrigger.value++),
      _ => (null, null),
    };
    final routePrefix = NodeScope.of(context).routePrefix;
    return LayoutBuilder(
      builder: (context, box) {
        final available =
            box.maxWidth / MediaQuery.textScalerOf(context).scale(1);
        final inDesktopSidebar =
            routePrefix.isEmpty && AppBreakpoints.isDesktop(available);
        return ModulePage(
          maxWidth: activeTab == 0 ? AppSizing.pageMax : AppSizing.pageMaxWide,
          child: Column(
            crossAxisAlignment: CrossAxisAlignment.stretch,
            children: [
              ModulePageHeader(
                eyebrow: '',
                title: title,
                subtitle: subtitle,
                ctaLabel: ctaLabel,
                onCta: onCta,
                expandStackedCta: activeTab == 0,
              ),
              if (!inDesktopSidebar) ...[
                const Gap(AppSpacing.x12),
                AppTabs(
                  revealSelected: true,
                  tabs: [
                    AppTab(label: l.embassyAgrTabAgreements),
                    if (tabs.contains(1))
                      AppTab(label: l.embassyAgrTabPartners),
                    AppTab(label: l.embassyAgrTabTemplates),
                  ],
                  selected: tabs.indexOf(activeTab),
                  onChanged: (index) {
                    final i = tabs[index];
                    // The partner filter belongs to one visit of the list.
                    if (_partner.isNotEmpty) _showPartner('');
                    setState(() => _tab = i);
                    context.selectNodeList('/agreements', {
                      'tab': const ['', 'partners', 'templates'][i],
                      'status': _status,
                    });
                  },
                ),
              ],
              switch (activeTab) {
                1 => NodePartnersPanel(
                    canManage: operator,
                    addTrigger: _addPartnerTrigger,
                    onPropose: officer
                        ? (peer) =>
                            _openProposeModal(initialProvider: peer.wallet)
                        : null,
                    onOpenAgreements: (peer) => _showPartner(peer.wallet),
                  ),
                2 => NodeTemplatesPanel(
                    canEdit: officer,
                    showCreateButton: false,
                    createTrigger: _newTemplateTrigger,
                    onProposeWithTemplate: officer
                        ? (tpl) => _openProposeModal(
                              initialTemplateHash: tpl.templateHash,
                            )
                        : null,
                  ),
                _ => _agreementsBody(context, officer: officer),
              },
            ],
          ),
        );
      },
    );
  }
}
