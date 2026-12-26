// Standard left node roster, right node/edge inspector, and add-node modal for
// the multi-node Embassy topology workspace. Every control reuses Embassy's
// shared widgets (AppTextField, PrimaryButton, SecondaryButton, TextLinkButton,
// AppIconButton, NodeStatusLabel, NodeHealthList, NodeModalDialog) so controls
// match every other tab identically.
import 'package:agent_tale_core/agent_tale_core.dart';
import 'package:flutter/material.dart';
import 'package:flutter/services.dart';

import '../../../model/embassy_models.dart';
import '../../../model/node/node_fed_models.dart';
import '../../../model/node/node_models.dart';
import '../../../model/node/node_topology_models.dart';
import '../../../service/node/node_event_stream.dart';
import 'node_agreement_widgets.dart';
import 'node_design.dart';
import 'node_health_list.dart';
import 'node_link_terms.dart';
import 'node_live_status.dart';
import 'node_partner_widgets.dart';
import 'node_role_labels.dart';
import 'node_topology_canvas.dart';

/// Left roster panel listing managed nodes, paired peers, and directory nodes
/// with live search filtering and click-to-focus selection.
class NodeTopologySidebar extends StatelessWidget {
  const NodeTopologySidebar({
    super.key,
    required this.graph,
    required this.searchController,
    required this.query,
    required this.onQueryChanged,
    required this.selectedNodeId,
    required this.onSelectNode,
    this.streamsByOrigin = const {},
    this.onCollapse,
  });

  final TopologyGraph graph;
  final TextEditingController searchController;
  final String query;
  final ValueChanged<String> onQueryChanged;
  final String? selectedNodeId;
  final ValueChanged<String> onSelectNode;
  final Map<String, NodeEventStream> streamsByOrigin;
  final VoidCallback? onCollapse;

  @override
  Widget build(BuildContext context) {
    final c = context.colors;
    final l = context.l10n;
    String t(String tr, String en) => embassyText(context, tr, en);

    final filtered = [
      for (final n in graph.nodes)
        if (n.matchesQuery(query)) n,
    ];
    final managed = [
      for (final n in filtered)
        if (n.isManaged) n,
    ];
    final peers = [
      for (final n in filtered)
        if (n.kind == TopologyNodeKind.peer) n,
    ];
    final directory = [
      for (final n in filtered)
        if (n.kind == TopologyNodeKind.directory) n,
    ];

    return ColoredBox(
      color: c.surface,
      child: Column(
        crossAxisAlignment: CrossAxisAlignment.stretch,
        children: [
          Padding(
            padding: const EdgeInsets.fromLTRB(
              AppSpacing.x14,
              AppSpacing.x12,
              AppSpacing.x8,
              AppSpacing.x10,
            ),
            child: Row(
              children: [
                Expanded(
                  child: Text(
                    context.upper(t('Düğümler', 'Nodes')),
                    maxLines: 1,
                    overflow: TextOverflow.ellipsis,
                    style: context.type.label,
                  ),
                ),
                if (onCollapse != null)
                  AppIconButton(
                    icon: LineIconGlyph.arrowL,
                    tooltip: t('Listeyi gizle', 'Hide node list'),
                    size: AppIconButtonSize.sm,
                    onPressed: onCollapse,
                  ),
              ],
            ),
          ),
          Padding(
            padding: const EdgeInsets.fromLTRB(
              AppSpacing.x12,
              0,
              AppSpacing.x12,
              AppSpacing.x10,
            ),
            child: AppTextField(
              key: const ValueKey('topology-search-field'),
              controller: searchController,
              dense: true,
              hint: t('Düğüm ara', 'Search nodes'),
              semanticLabel: t('Düğüm ara', 'Search nodes'),
              prefixIcon: const Center(
                widthFactor: 1,
                child: LineIcon(LineIconGlyph.search, size: 16),
              ),
              onChanged: onQueryChanged,
            ),
          ),
          const HairlineRule(),
          Expanded(
            child: filtered.isEmpty
                ? Padding(
                    padding: const EdgeInsets.all(AppSpacing.x12),
                    child: Align(
                      alignment: Alignment.topLeft,
                      child: ModuleStateView.inline(
                        kind: ModuleStateKind.empty,
                        message: l.embassyNodeFilteredEmpty,
                      ),
                    ),
                  )
                : ListView(
                    primary: false,
                    padding: const EdgeInsets.symmetric(
                      horizontal: AppSpacing.x10,
                      vertical: AppSpacing.x10,
                    ),
                    children: [
                      if (managed.isNotEmpty) ...[
                        _sectionLabel(
                          context,
                          t('Yönetilen düğümler', 'Managed nodes'),
                        ),
                        for (final n in managed)
                          TopologyRosterRow(
                            node: n,
                            selected: n.id == selectedNodeId,
                            stream: n.sessionOrigin == null
                                ? null
                                : streamsByOrigin[n.sessionOrigin!],
                            onTap: () => onSelectNode(n.id),
                          ),
                      ],
                      if (peers.isNotEmpty) ...[
                        if (managed.isNotEmpty) const Gap(AppSpacing.x12),
                        _sectionLabel(context, t('Eş düğümler', 'Peer nodes')),
                        for (final n in peers)
                          TopologyRosterRow(
                            node: n,
                            selected: n.id == selectedNodeId,
                            onTap: () => onSelectNode(n.id),
                          ),
                      ],
                      if (directory.isNotEmpty) ...[
                        if (managed.isNotEmpty || peers.isNotEmpty)
                          const Gap(AppSpacing.x12),
                        _sectionLabel(
                          context,
                          t('Registry dizini', 'Registry directory'),
                        ),
                        for (final n in directory)
                          TopologyRosterRow(
                            node: n,
                            selected: n.id == selectedNodeId,
                            onTap: () => onSelectNode(n.id),
                          ),
                      ],
                    ],
                  ),
          ),
        ],
      ),
    );
  }

  Widget _sectionLabel(BuildContext context, String label) => Padding(
        padding: const EdgeInsets.fromLTRB(
          AppSpacing.x6,
          AppSpacing.x2,
          AppSpacing.x6,
          AppSpacing.x6,
        ),
        child: Text(
          context.upper(label),
          maxLines: 1,
          overflow: TextOverflow.ellipsis,
          style: context.type.micro.copyWith(
            color: context.colors.textM,
            fontWeight: FontWeight.w700,
          ),
        ),
      );
}

/// One node entry in [NodeTopologySidebar].
class TopologyRosterRow extends StatelessWidget {
  const TopologyRosterRow({
    super.key,
    required this.node,
    required this.selected,
    required this.onTap,
    this.stream,
  });

  final TopologyNode node;
  final bool selected;
  final VoidCallback onTap;
  final NodeEventStream? stream;

  @override
  Widget build(BuildContext context) {
    final c = context.colors;
    final l = context.l10n;
    final accent = topologyNodeAccent(c, node);
    final icon = switch (node.kind) {
      TopologyNodeKind.primary || TopologyNodeKind.managed => LineIconGlyph.db,
      TopologyNodeKind.peer => LineIconGlyph.globe,
      TopologyNodeKind.directory => LineIconGlyph.network,
    };
    final subtitle = node.isManaged
        ? (node.signedIn
            ? nodeHealthLabel(l, node.health)
            : l.embassyNodeLoginTitle)
        : (node.trust != null
            ? nodeTrustLabel(context, node.trust!)
            : node.subtitle);

    return Padding(
      padding: const EdgeInsets.only(bottom: AppSpacing.x4),
      child: Semantics(
        button: true,
        selected: selected,
        label: '${node.title}, $subtitle',
        child: AppFocusRing(
          onTap: onTap,
          child: Container(
            padding: const EdgeInsets.symmetric(
              horizontal: AppSpacing.x8,
              vertical: AppSpacing.x8,
            ),
            decoration: BoxDecoration(
              color: selected
                  ? Color.alphaBlend(
                      c.primary.withValues(alpha: 0.08),
                      c.elevated,
                    )
                  : AppColors.transparent,
              borderRadius: BorderRadius.circular(AppRadius.md),
              border: Border.all(
                color: selected
                    ? c.primary.withValues(alpha: 0.45)
                    : AppColors.transparent,
              ),
            ),
            child: Row(
              children: [
                Container(
                  width: 28,
                  height: 28,
                  alignment: Alignment.center,
                  decoration: BoxDecoration(
                    color: accent.withValues(alpha: 0.12),
                    borderRadius: BorderRadius.circular(AppRadius.sm),
                    border: Border.all(color: accent.withValues(alpha: 0.28)),
                  ),
                  child: LineIcon(icon, size: 15, color: accent),
                ),
                const Gap(AppSpacing.x8),
                Expanded(
                  child: Column(
                    crossAxisAlignment: CrossAxisAlignment.start,
                    mainAxisSize: MainAxisSize.min,
                    children: [
                      Text(
                        node.title,
                        maxLines: 1,
                        overflow: TextOverflow.ellipsis,
                        style: context.type.small.copyWith(
                          color: c.textH,
                          fontWeight:
                              selected ? FontWeight.w700 : FontWeight.w600,
                        ),
                      ),
                      Text(
                        subtitle,
                        maxLines: 1,
                        overflow: TextOverflow.ellipsis,
                        style: context.type.micro.copyWith(color: c.textM),
                      ),
                    ],
                  ),
                ),
                if (selected) ...[
                  const Gap(AppSpacing.x4),
                  LineIcon(
                    LineIconGlyph.checkCircle,
                    size: 15,
                    color: c.primary,
                  ),
                ],
              ],
            ),
          ),
        ),
      ),
    );
  }
}

/// Right inspector panel showing full details, actions, component health, and
/// live terminal event stream for the selected node or connection edge.
class NodeTopologyInspector extends StatefulWidget {
  const NodeTopologyInspector({
    super.key,
    required this.graph,
    required this.selectedNode,
    required this.selectedEdge,
    required this.working,
    required this.selectedLogLines,
    required this.allNodeLogs,
    required this.onRefreshNode,
    required this.onRetryDelivery,
    required this.onRunAssignment,
    required this.onVerifyAudit,
    required this.onConnectManaged,
    required this.onSignOutManaged,
    required this.onClearLogs,
    required this.onAttachPeerAsSession,
    required this.onNavigate,
    this.activeStream,
    this.isPrimaryManaged = false,
    this.canAttachOrigin,
    this.onCollapse,
  });

  final TopologyGraph graph;
  final TopologyNode? selectedNode;
  final TopologyEdge? selectedEdge;
  final bool working;
  final List<String> selectedLogLines;
  final List<({String name, List<String> lines})> allNodeLogs;
  final VoidCallback onRefreshNode;
  final VoidCallback onRetryDelivery;
  final VoidCallback onRunAssignment;
  final VoidCallback onVerifyAudit;
  final VoidCallback onConnectManaged;
  final VoidCallback onSignOutManaged;
  final VoidCallback onClearLogs;
  final ValueChanged<String> onAttachPeerAsSession;
  final ValueChanged<String> onNavigate;
  final NodeEventStream? activeStream;
  final bool isPrimaryManaged;
  final bool Function(String endpoint)? canAttachOrigin;
  final VoidCallback? onCollapse;

  @override
  State<NodeTopologyInspector> createState() => _NodeTopologyInspectorState();
}

class _NodeTopologyInspectorState extends State<NodeTopologyInspector> {
  int _logScope = 0; // 0 = selected node, 1 = all signed-in nodes
  bool _healthExpanded = false;

  @override
  Widget build(BuildContext context) {
    final c = context.colors;
    String t(String tr, String en) => embassyText(context, tr, en);
    final edge = widget.selectedEdge;
    final node = widget.selectedNode;
    final heading = edge != null
        ? t('Bağlantı denetçisi', 'Connection inspector')
        : t('Düğüm denetçisi', 'Node inspector');

    return ColoredBox(
      color: c.surface,
      child: Column(
        crossAxisAlignment: CrossAxisAlignment.stretch,
        children: [
          Padding(
            padding: const EdgeInsets.fromLTRB(
              AppSpacing.x16,
              AppSpacing.x12,
              AppSpacing.x8,
              AppSpacing.x10,
            ),
            child: Row(
              children: [
                Expanded(
                  child: Text(
                    context.upper(heading),
                    maxLines: 1,
                    overflow: TextOverflow.ellipsis,
                    style: context.type.label,
                  ),
                ),
                if (widget.onCollapse != null)
                  AppIconButton(
                    icon: LineIconGlyph.chevronRight,
                    tooltip: t('Denetçiyi gizle', 'Hide inspector'),
                    size: AppIconButtonSize.sm,
                    onPressed: widget.onCollapse,
                  ),
              ],
            ),
          ),
          const HairlineRule(),
          Expanded(
            child: SingleChildScrollView(
              key: ValueKey('inspector-body-${edge?.id ?? node?.id ?? 'none'}'),
              primary: false,
              padding: const EdgeInsets.all(AppSpacing.x16),
              child: edge != null
                  ? _buildEdgeInspector(context, edge)
                  : node != null
                      ? (node.isManaged
                          ? _buildManagedInspector(context, node)
                          : _buildPeerInspector(context, node))
                      : Text(
                          t(
                            'İncelemek ve işlem yapmak için haritadan bir düğüm veya bağlantı seçin.',
                            'Select a node or connection on the map to inspect and act on it.',
                          ),
                          style: context.type.small,
                        ),
            ),
          ),
        ],
      ),
    );
  }

  Widget _buildManagedInspector(BuildContext context, TopologyNode node) {
    final c = context.colors;
    final l = context.l10n;
    String t(String tr, String en) => embassyText(context, tr, en);
    final healthState = node.health ?? NodeHealthState.unknown;
    final healthColor =
        node.signedIn ? nodeHealthColor(c, healthState) : c.textM;
    final healthIcon =
        node.signedIn ? nodeHealthIcon(healthState) : LineIconGlyph.lock;
    final statusText = node.signedIn
        ? nodeHealthLabel(l, node.health)
        : l.embassyNodeLoginTitle;

    final hasComponents = node.healthDetail != null &&
        node.healthDetail!.components.values
            .any((s) => s != NodeHealthState.unknown);
    final multiSession = widget.allNodeLogs.length > 1;

    return Column(
      crossAxisAlignment: CrossAxisAlignment.stretch,
      children: [
        Wrap(
          alignment: WrapAlignment.spaceBetween,
          crossAxisAlignment: WrapCrossAlignment.center,
          spacing: AppSpacing.x8,
          runSpacing: AppSpacing.x4,
          children: [
            SelectableText(node.title, style: context.type.h3),
            NodeStatusLabel(
              label: statusText,
              color: healthColor,
              icon: healthIcon,
            ),
          ],
        ),
        const Gap(AppSpacing.x4),
        Row(
          children: [
            Expanded(
              child: SelectableText(
                node.endpoint,
                style: context.type.monoSmall.copyWith(color: c.textM),
              ),
            ),
            AppIconButton(
              tooltip: t('Adresi kopyala', 'Copy address'),
              icon: LineIconGlyph.copy,
              size: AppIconButtonSize.sm,
              onPressed: () =>
                  Clipboard.setData(ClipboardData(text: node.endpoint)),
            ),
          ],
        ),
        if (node.signedIn && node.roles.isNotEmpty) ...[
          const Gap(AppSpacing.x4),
          Text(
            nodeRolesLabel(context, node.roles),
            style: context.type.small,
          ),
        ],
        if (widget.activeStream != null && node.signedIn) ...[
          const Gap(AppSpacing.x6),
          Align(
            alignment: Alignment.centerLeft,
            child: NodeLiveStatus(
              stream: widget.activeStream!,
              hideWhenLive: true,
            ),
          ),
        ],
        if (!node.signedIn) ...[
          const Gap(AppSpacing.x12),
          PrimaryButton(
            label: l.embassyNodeLoginTitle,
            icon: LineIconGlyph.key,
            expand: true,
            size: AppButtonSize.compact,
            isLoading: node.busy,
            onPressed: node.busy ? null : widget.onConnectManaged,
          ),
        ] else ...[
          const Gap(AppSpacing.x16),
          const HairlineRule(),
          const Gap(AppSpacing.x12),
          Text(
            context.upper(t('Düğüm işlemleri', 'Node actions')),
            style: context.type.label,
          ),
          const Gap(AppSpacing.x10),
          SecondaryButton(
            label: l.embassyAppRefresh,
            icon: LineIconGlyph.refresh,
            expand: true,
            size: AppButtonSize.compact,
            onPressed: widget.onRefreshNode,
          ),
          if (node.roles.contains(NodeRole.operator)) ...[
            const Gap(AppSpacing.x8),
            SecondaryButton(
              label: t('Teslimatı yeniden dene', 'Retry delivery'),
              icon: LineIconGlyph.send,
              expand: true,
              size: AppButtonSize.compact,
              onPressed: widget.working ? null : widget.onRetryDelivery,
            ),
            const Gap(AppSpacing.x8),
            SecondaryButton(
              label: t('Atamayı çalıştır', 'Run assignment'),
              icon: LineIconGlyph.play,
              expand: true,
              size: AppButtonSize.compact,
              onPressed: widget.working ? null : widget.onRunAssignment,
            ),
          ],
          if (node.roles.any((r) => r != NodeRole.officer)) ...[
            const Gap(AppSpacing.x8),
            SecondaryButton(
              label: t('Denetimi doğrula', 'Verify audit'),
              icon: LineIconGlyph.verified,
              expand: true,
              size: AppButtonSize.compact,
              onPressed: widget.working ? null : widget.onVerifyAudit,
            ),
          ],
          if (!widget.isPrimaryManaged) ...[
            const Gap(AppSpacing.x8),
            Align(
              alignment: Alignment.centerLeft,
              child: TextLinkButton(
                label: l.embassyNodeSignOut,
                icon: LineIconGlyph.logOut,
                flush: true,
                onPressed: widget.onSignOutManaged,
              ),
            ),
          ],
          if (hasComponents) ...[
            const Gap(AppSpacing.x16),
            const HairlineRule(),
            const Gap(AppSpacing.x10),
            _buildHealthAccordion(context, node.healthDetail!),
          ],
          const Gap(AppSpacing.x16),
          const HairlineRule(),
          const Gap(AppSpacing.x12),
          Row(
            children: [
              Expanded(
                child: Text(
                  context.upper(t('Canlı olaylar', 'Live events')),
                  style: context.type.label,
                ),
              ),
              if (widget.selectedLogLines.isNotEmpty)
                TextLinkButton(
                  label: t('Temizle', 'Clear'),
                  onPressed: widget.onClearLogs,
                ),
            ],
          ),
          if (multiSession) ...[
            const Gap(AppSpacing.x8),
            AppTabs(
              tabs: [
                AppTab(label: t('Seçili düğüm', 'Selected')),
                AppTab(label: t('Tüm düğümler', 'All nodes')),
              ],
              selected: _logScope,
              onChanged: (i) => setState(() => _logScope = i),
            ),
          ],
          const Gap(AppSpacing.x8),
          Container(
            padding: const EdgeInsets.all(AppSpacing.x12),
            decoration: BoxDecoration(
              color: c.bg,
              borderRadius: BorderRadius.circular(AppRadius.md),
              border: Border.all(color: c.hairline),
            ),
            child: _logScope == 1 && multiSession
                ? _buildAllLogs(context)
                : _buildSingleLog(context, widget.selectedLogLines),
          ),
        ],
      ],
    );
  }

  Widget _buildHealthAccordion(BuildContext context, NodeHealth health) {
    final c = context.colors;
    String t(String tr, String en) => embassyText(context, tr, en);
    final known = [
      for (final s in health.components.values)
        if (s != NodeHealthState.unknown && s != NodeHealthState.disabled) s,
    ];
    final okCount = known.where((s) => s == NodeHealthState.ok).length;
    final hasIssue = known.any(
      (s) => s == NodeHealthState.degraded || s == NodeHealthState.down,
    );
    final expanded = _healthExpanded || hasIssue;
    final summary = known.isEmpty
        ? ''
        : t(
            '$okCount/${known.length} çalışıyor',
            '$okCount/${known.length} ok',
          );
    return Column(
      crossAxisAlignment: CrossAxisAlignment.stretch,
      children: [
        Semantics(
          button: true,
          expanded: expanded,
          label: t('Bileşen durumları', 'Component health'),
          child: AppFocusRing(
            onTap: () => setState(() => _healthExpanded = !_healthExpanded),
            child: Padding(
              padding: const EdgeInsets.symmetric(vertical: AppSpacing.x4),
              child: Row(
                children: [
                  Expanded(
                    child: Text(
                      context.upper(t('Bileşen durumları', 'Component health')),
                      style: context.type.label,
                    ),
                  ),
                  if (summary.isNotEmpty) ...[
                    Text(
                      summary,
                      style: context.type.small.copyWith(
                        color: hasIssue ? c.error : c.success,
                        fontWeight: FontWeight.w600,
                      ),
                    ),
                    const Gap(AppSpacing.x6),
                  ],
                  AnimatedRotation(
                    turns: expanded ? 0.5 : 0,
                    duration: AppAnimations.hoverDuration,
                    child: LineIcon(
                      LineIconGlyph.caret,
                      size: 14,
                      color: c.textM,
                    ),
                  ),
                ],
              ),
            ),
          ),
        ),
        if (expanded) ...[
          const Gap(AppSpacing.x8),
          NodeHealthList(health: health, columns: 1),
        ],
      ],
    );
  }

  Widget _buildSingleLog(BuildContext context, List<String> lines) {
    String t(String tr, String en) => embassyText(context, tr, en);
    if (lines.isEmpty) {
      return Text(
        t('Olay bekleniyor', 'Waiting for events'),
        style: context.type.small,
      );
    }
    return Column(
      crossAxisAlignment: CrossAxisAlignment.stretch,
      children: [
        for (final (i, text) in lines.take(15).indexed) ...[
          if (i > 0) const Gap(AppSpacing.x4),
          SelectableText(text, style: context.type.monoSmall),
        ],
      ],
    );
  }

  Widget _buildAllLogs(BuildContext context) {
    String t(String tr, String en) => embassyText(context, tr, en);
    return Column(
      crossAxisAlignment: CrossAxisAlignment.stretch,
      children: [
        for (final (i, group) in widget.allNodeLogs.indexed) ...[
          if (i > 0) ...[
            const Gap(AppSpacing.x8),
            const HairlineRule(),
            const Gap(AppSpacing.x8),
          ],
          Text(group.name, style: context.type.label),
          const Gap(AppSpacing.x4),
          if (group.lines.isEmpty)
            Text(
              t('Olay bekleniyor', 'Waiting for events'),
              style: context.type.small,
            )
          else
            for (final line in group.lines.take(8))
              Padding(
                padding: const EdgeInsets.only(bottom: AppSpacing.x2),
                child: SelectableText(line, style: context.type.monoSmall),
              ),
        ],
      ],
    );
  }

  Widget _buildPeerInspector(BuildContext context, TopologyNode node) {
    final c = context.colors;
    String t(String tr, String en) => embassyText(context, tr, en);
    final accent = topologyNodeAccent(c, node);
    final trustLabel = node.frozen
        ? t('Dondurulmuş', 'Frozen')
        : node.trust != null
            ? nodeTrustLabel(context, node.trust!)
            : t('Registry dizini', 'Registry directory');
    final edges = widget.graph.edgesForNode(node.id);
    final agreements = [for (final e in edges) ...e.agreements];
    final links = [for (final e in edges) ...e.links];
    final attachable = node.endpoint.isNotEmpty &&
        (widget.canAttachOrigin?.call(node.endpoint) ?? false);

    return Column(
      crossAxisAlignment: CrossAxisAlignment.stretch,
      children: [
        Wrap(
          alignment: WrapAlignment.spaceBetween,
          crossAxisAlignment: WrapCrossAlignment.center,
          spacing: AppSpacing.x8,
          runSpacing: AppSpacing.x4,
          children: [
            SelectableText(node.title, style: context.type.h3),
            NodeStatusLabel(
              label: trustLabel,
              color: accent,
              icon: node.frozen
                  ? LineIconGlyph.alertCircle
                  : node.trust == PeerTrust.trusted
                      ? LineIconGlyph.checkCircle
                      : LineIconGlyph.clock,
            ),
          ],
        ),
        if (node.wallet.isNotEmpty) ...[
          const Gap(AppSpacing.x8),
          _copyRow(
            context,
            label: t('Düğüm cüzdanı', 'Node wallet'),
            display: shortAddress(node.wallet),
            raw: node.wallet,
          ),
        ],
        if (node.endpoint.isNotEmpty) ...[
          const Gap(AppSpacing.x6),
          _copyRow(
            context,
            label: t('Uç nokta', 'Endpoint'),
            display: node.endpoint,
            raw: node.endpoint,
          ),
        ],
        if (node.keyVersion > 0) ...[
          const Gap(AppSpacing.x6),
          Text(
            t(
              'Anahtar sürümü · v${node.keyVersion}',
              'Key version · v${node.keyVersion}',
            ),
            style: context.type.small,
          ),
        ],
        const Gap(AppSpacing.x16),
        const HairlineRule(),
        const Gap(AppSpacing.x12),
        if (attachable) ...[
          PrimaryButton(
            label: t('Yönetilen oturum ekle', 'Add as managed session'),
            icon: LineIconGlyph.plug,
            expand: true,
            size: AppButtonSize.compact,
            onPressed: () => widget.onAttachPeerAsSession(node.endpoint),
          ),
          const Gap(AppSpacing.x8),
        ],
        SecondaryButton(
          label: t('Ortaklarda aç', 'Open in Partners'),
          icon: LineIconGlyph.guilds,
          expand: true,
          size: AppButtonSize.compact,
          onPressed: () => widget.onNavigate('/agreements?tab=partners'),
        ),
        const Gap(AppSpacing.x8),
        SecondaryButton(
          label: t('Anlaşmaları gör', 'View agreements'),
          icon: LineIconGlyph.receipt,
          expand: true,
          size: AppButtonSize.compact,
          onPressed: () => widget.onNavigate('/agreements'),
        ),
        if (agreements.isNotEmpty) ...[
          const Gap(AppSpacing.x16),
          const HairlineRule(),
          const Gap(AppSpacing.x12),
          Text(
            context.upper(t('Anlaşmalar', 'Agreements')),
            style: context.type.label,
          ),
          const Gap(AppSpacing.x8),
          for (final agr in agreements) _agreementSummaryCard(context, agr),
        ],
        if (links.isNotEmpty) ...[
          const Gap(AppSpacing.x16),
          const HairlineRule(),
          const Gap(AppSpacing.x12),
          Text(
            context.upper(t('Araç bağlantıları', 'Tool links')),
            style: context.type.label,
          ),
          const Gap(AppSpacing.x8),
          for (final link in links) _linkSummaryCard(context, link),
        ],
      ],
    );
  }

  Widget _buildEdgeInspector(BuildContext context, TopologyEdge edge) {
    final c = context.colors;
    String t(String tr, String en) => embassyText(context, tr, en);
    final from = widget.graph.nodeById(edge.fromId);
    final to = widget.graph.nodeById(edge.toId);
    final color = topologyEdgeColor(c, edge);
    final fromTitle = from?.title ?? edge.fromId;
    final toTitle = to?.title ?? edge.toId;

    return Column(
      crossAxisAlignment: CrossAxisAlignment.stretch,
      children: [
        Wrap(
          crossAxisAlignment: WrapCrossAlignment.center,
          spacing: AppSpacing.x6,
          runSpacing: AppSpacing.x4,
          children: [
            Text(fromTitle, style: context.type.h3),
            LineIcon(LineIconGlyph.swap, size: 16, color: c.textM),
            Text(toTitle, style: context.type.h3),
          ],
        ),
        const Gap(AppSpacing.x6),
        Align(
          alignment: Alignment.centerLeft,
          child: NodeStatusLabel(
            label: topologyEdgeBadgeLabel(context, edge),
            color: color,
            icon: edge.state == TopologyEdgeState.problem
                ? LineIconGlyph.alertCircle
                : edge.state == TopologyEdgeState.pending
                    ? LineIconGlyph.clock
                    : LineIconGlyph.checkCircle,
          ),
        ),
        if (edge.agreements.isNotEmpty) ...[
          const Gap(AppSpacing.x16),
          const HairlineRule(),
          const Gap(AppSpacing.x12),
          Text(
            context.upper(t('Anlaşmalar', 'Agreements')),
            style: context.type.label,
          ),
          const Gap(AppSpacing.x8),
          for (final agr in edge.agreements)
            _agreementSummaryCard(context, agr),
        ],
        if (edge.links.isNotEmpty) ...[
          const Gap(AppSpacing.x16),
          const HairlineRule(),
          const Gap(AppSpacing.x12),
          Text(
            context.upper(t('Araç bağlantıları', 'Tool links')),
            style: context.type.label,
          ),
          const Gap(AppSpacing.x8),
          for (final link in edge.links) _linkSummaryCard(context, link),
        ],
        if (edge.agreements.isEmpty && edge.links.isEmpty) ...[
          const Gap(AppSpacing.x12),
          ModuleStateView.inline(
            kind: ModuleStateKind.empty,
            message: t(
              'Bu düğümler arasında aktif anlaşma veya araç bağlantısı bulunmuyor.',
              'No active agreements or tool links between these nodes yet.',
            ),
          ),
        ],
        const Gap(AppSpacing.x16),
        const HairlineRule(),
        const Gap(AppSpacing.x12),
        SecondaryButton(
          label: t('Anlaşmaları gör', 'View agreements'),
          icon: LineIconGlyph.receipt,
          expand: true,
          size: AppButtonSize.compact,
          onPressed: () => widget.onNavigate('/agreements'),
        ),
        const Gap(AppSpacing.x8),
        SecondaryButton(
          label: t('Araç bağlantıları', 'Tool links'),
          icon: LineIconGlyph.link,
          expand: true,
          size: AppButtonSize.compact,
          onPressed: () => widget.onNavigate('/tools?tab=links'),
        ),
      ],
    );
  }

  Widget _copyRow(
    BuildContext context, {
    required String label,
    required String display,
    required String raw,
  }) {
    final c = context.colors;
    String t(String tr, String en) => embassyText(context, tr, en);
    return Column(
      crossAxisAlignment: CrossAxisAlignment.start,
      children: [
        Text(label, style: context.type.micro.copyWith(color: c.textM)),
        Row(
          children: [
            Expanded(
              child: SelectableText(
                display,
                style: context.type.monoSmall.copyWith(color: c.textH),
              ),
            ),
            AppIconButton(
              tooltip: t('Kopyala', 'Copy'),
              icon: LineIconGlyph.copy,
              size: AppIconButtonSize.sm,
              onPressed: () => Clipboard.setData(ClipboardData(text: raw)),
            ),
          ],
        ),
      ],
    );
  }

  Widget _agreementSummaryCard(BuildContext context, NodeAgreement agr) {
    final c = context.colors;
    final title =
        agr.templateName.isNotEmpty ? agr.templateName : shortAddress(agr.id);
    final runs = agr.maxRuns > 0 ? '${agr.runsConfirmed} / ${agr.maxRuns}' : '';
    return Padding(
      padding: const EdgeInsets.only(bottom: AppSpacing.x8),
      child: Container(
        padding: const EdgeInsets.all(AppSpacing.x10),
        decoration: BoxDecoration(
          color: c.bg,
          borderRadius: BorderRadius.circular(AppRadius.md),
          border: Border.all(color: c.hairline),
        ),
        child: Column(
          crossAxisAlignment: CrossAxisAlignment.start,
          children: [
            Row(
              children: [
                Expanded(
                  child: Text(
                    title,
                    maxLines: 1,
                    overflow: TextOverflow.ellipsis,
                    style: context.type.small.copyWith(
                      color: c.textH,
                      fontWeight: FontWeight.w600,
                    ),
                  ),
                ),
                const Gap(AppSpacing.x6),
                NodeAgreementStatusPill(agr),
              ],
            ),
            if (runs.isNotEmpty || agr.schedule.isNotEmpty) ...[
              const Gap(AppSpacing.x4),
              Text(
                [
                  if (runs.isNotEmpty) runs,
                  if (agr.schedule.isNotEmpty) agr.schedule,
                ].join(' · '),
                style: context.type.micro.copyWith(color: c.textM),
              ),
            ],
          ],
        ),
      ),
    );
  }

  Widget _linkSummaryCard(BuildContext context, EmbassyLink link) {
    final c = context.colors;
    final l = context.l10n;
    String t(String tr, String en) => embassyText(context, tr, en);
    final tools = link.effectiveTools ??
        link.agreedTools ??
        link.pendingTools ??
        const <String>[];
    final dirLabel = link.isOut
        ? t('Biz çağırıyoruz', 'We call')
        : t('Bize açık', 'Open to them');
    final stateLabel = switch (link.state) {
      'active' => l.embassyAgrStatusActive,
      'revoked' => l.embassyPeerTrustRevoked,
      'proposed' => l.embassyAgrStatusProposed,
      'none' => l.embassyLinkNone,
      _ => link.state,
    };
    return Padding(
      padding: const EdgeInsets.only(bottom: AppSpacing.x8),
      child: Container(
        padding: const EdgeInsets.all(AppSpacing.x10),
        decoration: BoxDecoration(
          color: c.bg,
          borderRadius: BorderRadius.circular(AppRadius.md),
          border: Border.all(color: c.hairline),
        ),
        child: Column(
          crossAxisAlignment: CrossAxisAlignment.start,
          children: [
            Row(
              children: [
                Expanded(
                  child: Text(
                    dirLabel,
                    style: context.type.small.copyWith(
                      color: c.textH,
                      fontWeight: FontWeight.w600,
                    ),
                  ),
                ),
                NodeStatusLabel(
                  label: stateLabel,
                  color: link.state == 'active'
                      ? c.success
                      : link.state == 'revoked'
                          ? c.error
                          : c.warning,
                  icon: link.state == 'active'
                      ? LineIconGlyph.checkCircle
                      : link.state == 'revoked'
                          ? LineIconGlyph.alertCircle
                          : LineIconGlyph.clock,
                ),
              ],
            ),
            if (tools.isNotEmpty) ...[
              const Gap(AppSpacing.x4),
              Text(
                tools.join(', '),
                maxLines: 2,
                overflow: TextOverflow.ellipsis,
                style: context.type.monoSmall.copyWith(color: c.textM),
              ),
            ],
          ],
        ),
      ),
    );
  }
}

/// Centered web-native modal dialog to attach an additional HTTPS Embassy node
/// origin to the multi-node topology workspace.
Future<String?> showAddTerminalNodeDialog(
  BuildContext context, {
  required Set<String> existingOrigins,
  required Set<String> Function(String input) parseOrigin,
}) =>
    showNodeModalDialog<String>(
      context,
      title: embassyText(context, 'Düğüm ekle', 'Add node'),
      maxWidth: 480,
      builder: (_) => AddTerminalNodeForm(
        existingOrigins: existingOrigins,
        parseOrigin: parseOrigin,
      ),
    );

/// Form body inside [showAddTerminalNodeDialog] that owns and disposes its
/// [TextEditingController] cleanly after the dialog exit animation finishes.
class AddTerminalNodeForm extends StatefulWidget {
  const AddTerminalNodeForm({
    super.key,
    required this.existingOrigins,
    required this.parseOrigin,
  });

  final Set<String> existingOrigins;
  final Set<String> Function(String input) parseOrigin;

  @override
  State<AddTerminalNodeForm> createState() => _AddTerminalNodeFormState();
}

class _AddTerminalNodeFormState extends State<AddTerminalNodeForm> {
  final _controller = TextEditingController();
  String? _errorText;

  @override
  void dispose() {
    _controller.dispose();
    super.dispose();
  }

  void _submit() {
    final parsed = widget.parseOrigin(_controller.text);
    if (parsed.length != 1) {
      setState(() {
        _errorText = embassyText(
          context,
          'Yalnız tam HTTPS kökü girilebilir (ör. https://node-b.example:8443).',
          'Only an exact HTTPS origin is accepted (e.g. https://node-b.example:8443).',
        );
      });
      return;
    }
    final origin = parsed.single;
    if (widget.existingOrigins.contains(origin)) {
      setState(() {
        _errorText = embassyText(
          context,
          'Bu düğüm zaten haritada yer alıyor.',
          'This node is already on the map.',
        );
      });
      return;
    }
    Navigator.of(context).pop(origin);
  }

  @override
  Widget build(BuildContext context) => Column(
        mainAxisSize: MainAxisSize.min,
        crossAxisAlignment: CrossAxisAlignment.stretch,
        children: [
          Text(
            embassyText(
              context,
              'Yönetmek istediğiniz başka bir Embassy düğümünün tam HTTPS adresini girin.',
              'Enter the exact HTTPS origin of another Embassy node to manage.',
            ),
            style: context.type.small,
          ),
          const Gap(AppSpacing.x16),
          Text(
            embassyText(
              context,
              'Düğüm HTTPS adresi',
              'Node HTTPS origin',
            ),
            style: context.type.small.copyWith(
              color: context.colors.textH,
              fontWeight: FontWeight.w600,
            ),
          ),
          const Gap(AppSpacing.x6),
          AppTextField(
            controller: _controller,
            semanticLabel: embassyText(
              context,
              'Düğüm HTTPS adresi',
              'Node HTTPS origin',
            ),
            hint: 'https://node-b.example:8443',
            errorText: _errorText,
            dense: true,
            keyboardType: TextInputType.url,
            autocorrect: false,
            enableSuggestions: false,
            autofocus: true,
            onChanged: (_) {
              if (_errorText != null) setState(() => _errorText = null);
            },
            onSubmitted: (_) => _submit(),
          ),
          const Gap(AppSpacing.x16),
          Row(
            mainAxisAlignment: MainAxisAlignment.end,
            children: [
              SecondaryButton(
                label: context.l10n.commonCancel,
                size: AppButtonSize.compact,
                onPressed: () => Navigator.of(context).pop(),
              ),
              const Gap(AppSpacing.x8),
              PrimaryButton(
                label: embassyText(context, 'Haritaya ekle', 'Add to map'),
                icon: LineIconGlyph.plus,
                size: AppButtonSize.compact,
                onPressed: _submit,
              ),
            ],
          ),
        ],
      );
}

/// Which edge of the multi-node topology workspace a sliding panel attaches to.
enum TopologyPanelSide { left, right }

/// Sliding-door side panel for the multi-node topology workspace.
/// Glides a fixed-width panel cleanly into or out of the frame edge without
/// squishing or reflowing its contents, and unmounts once fully closed.
class NodeTopologySlidingPanel extends StatefulWidget {
  const NodeTopologySlidingPanel({
    super.key,
    required this.open,
    required this.width,
    required this.side,
    required this.child,
  });

  final bool open;
  final double width;
  final TopologyPanelSide side;
  final Widget child;

  @override
  State<NodeTopologySlidingPanel> createState() =>
      _NodeTopologySlidingPanelState();
}

class _NodeTopologySlidingPanelState extends State<NodeTopologySlidingPanel>
    with SingleTickerProviderStateMixin {
  late final AnimationController _ctrl = AnimationController(
    vsync: this,
    duration: AppAnimations.transitionDuration,
    value: widget.open ? 1.0 : 0.0,
  );
  late final Animation<double> _curve = CurvedAnimation(
    parent: _ctrl,
    curve: Curves.easeInOutCubic,
    reverseCurve: Curves.easeInOutCubic,
  );

  @override
  void didUpdateWidget(covariant NodeTopologySlidingPanel oldWidget) {
    super.didUpdateWidget(oldWidget);
    if (oldWidget.open == widget.open) return;
    if (MediaQuery.disableAnimationsOf(context)) {
      _ctrl.value = widget.open ? 1.0 : 0.0;
    } else if (widget.open) {
      _ctrl.forward();
    } else {
      _ctrl.reverse();
    }
  }

  @override
  void dispose() {
    _ctrl.dispose();
    super.dispose();
  }

  @override
  Widget build(BuildContext context) {
    final c = context.colors;
    final isLeft = widget.side == TopologyPanelSide.left;
    final totalWidth = widget.width + 1;
    return AnimatedBuilder(
      animation: _ctrl,
      builder: (context, child) {
        if (_ctrl.isDismissed && !widget.open) {
          return const SizedBox.shrink();
        }
        return ClipRect(
          child: Align(
            alignment: isLeft
                ? AlignmentDirectional.centerEnd
                : AlignmentDirectional.centerStart,
            widthFactor: _curve.value.clamp(0.0, 1.0),
            child: child,
          ),
        );
      },
      child: IgnorePointer(
        ignoring: !widget.open,
        child: ExcludeSemantics(
          excluding: !widget.open,
          child: SizedBox(
            width: totalWidth,
            height: double.infinity,
            child: Row(
              crossAxisAlignment: CrossAxisAlignment.stretch,
              children: [
                if (!isLeft) VerticalDivider(width: 1, color: c.hairline),
                Expanded(child: widget.child),
                if (isLeft) VerticalDivider(width: 1, color: c.hairline),
              ],
            ),
          ),
        ),
      ),
    );
  }
}

/// Square elevated edge handle matching [NodeTopologyZoomBar]'s visual frame,
/// shown on the canvas edge when a [NodeTopologySlidingPanel] is closed so the
/// user can slide it back open in-place with the opposing directional chevron.
class NodeTopologyEdgeToggle extends StatelessWidget {
  const NodeTopologyEdgeToggle({
    super.key,
    required this.visible,
    required this.side,
    required this.tooltip,
    required this.onPressed,
  });

  /// Outer width/height of the toggle card (matches [NodeTopologyZoomBar]).
  static const double size = 38.0;

  final bool visible;
  final TopologyPanelSide side;
  final String tooltip;
  final VoidCallback onPressed;

  @override
  Widget build(BuildContext context) {
    final c = context.colors;
    final isLeft = side == TopologyPanelSide.left;
    final dur = MediaQuery.disableAnimationsOf(context)
        ? Duration.zero
        : AppAnimations.transitionDuration;

    return AnimatedSwitcher(
      duration: dur,
      switchInCurve: const Interval(0.55, 1.0, curve: Curves.easeOutCubic),
      switchOutCurve: const Interval(0.6, 1.0, curve: Curves.easeInCubic),
      transitionBuilder: (child, anim) => FadeTransition(
        opacity: anim,
        child: SlideTransition(
          position: Tween<Offset>(
            begin: Offset(isLeft ? -0.35 : 0.35, 0),
            end: Offset.zero,
          ).animate(anim),
          child: child,
        ),
      ),
      child: !visible
          ? const SizedBox.shrink(key: ValueKey('edge-toggle-hidden'))
          : Container(
              key: ValueKey('edge-toggle-${side.name}'),
              width: size,
              height: size,
              alignment: Alignment.center,
              decoration: BoxDecoration(
                color: c.elevated,
                border: Border.all(color: c.border),
                borderRadius: BorderRadius.circular(AppRadius.md),
                boxShadow: AppShadows.md(context),
              ),
              child: AppIconButton(
                icon:
                    isLeft ? LineIconGlyph.chevronRight : LineIconGlyph.arrowL,
                tooltip: tooltip,
                size: AppIconButtonSize.sm,
                onPressed: onPressed,
              ),
            ),
    );
  }
}
