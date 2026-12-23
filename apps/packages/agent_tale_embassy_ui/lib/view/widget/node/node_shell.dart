// Top bar of the signed-in node app: the pages this wallet's roles open,
// live-updates state, the wallet and sign-out.
import 'package:agent_tale_core/agent_tale_core.dart';
import 'package:flutter/material.dart';

import '../../../model/node/node_links_jobs_models.dart';
import '../../../model/node/node_models.dart';
import '../../../service/node/node_event_stream.dart';
import '../../../service/node/node_session.dart';
import 'node_approval_widgets.dart';
import 'node_chat.dart';
import 'node_chat_bubble.dart';
import 'node_design.dart';
import 'node_link_terms.dart';
import 'node_live_status.dart';
import 'node_names.dart';
import 'node_notification_bell.dart';
import 'node_role_labels.dart';
import 'node_scope.dart';

/// A page in the node app and the roles that open it (same matrix as the
/// gateway's rbac.go; the node enforces it, this only hides dead links).
class NodePage {
  const NodePage(this.path, this.roles);
  final String path;
  final Set<NodeRole> roles;

  bool openFor(Set<NodeRole> r) => roles.any(r.contains);
}

const kNodePages = [
  NodePage('/dashboard', {NodeRole.owner, NodeRole.operator}),
  NodePage('/tools', {NodeRole.operator, NodeRole.officer}),
  NodePage(
    '/agreements',
    {NodeRole.operator, NodeRole.officer, NodeRole.auditor},
  ),
  NodePage('/jobs', {NodeRole.operator, NodeRole.officer, NodeRole.auditor}),
  NodePage('/approvals', {NodeRole.officer}),
  NodePage('/links-jobs', {NodeRole.operator, NodeRole.officer}),
  NodePage('/policies', {NodeRole.operator}),
  NodePage('/delivery', {NodeRole.operator, NodeRole.officer}),
  NodePage('/lore', {NodeRole.officer}),
  NodePage('/dungeon-master', {
    NodeRole.owner,
    NodeRole.operator,
    NodeRole.officer,
    NodeRole.auditor,
  }),
  NodePage('/terminal', {NodeRole.owner, NodeRole.operator}),
  NodePage('/audit', {
    NodeRole.owner,
    NodeRole.operator,
    NodeRole.officer,
    NodeRole.auditor,
  }),
  NodePage('/settings', {NodeRole.owner, NodeRole.operator}),
];

String nodePageLabel(BuildContext context, String path) {
  final l = context.l10n;
  return switch (path) {
    '/dashboard' => l.embassyNodeNavDashboard,
    '/tools' => l.embassyNodeNavTools,
    '/approvals' => l.embassyNodeNavApprovals,
    '/agreements?tab=templates' => l.embassyAgrTabTemplates,
    '/agreements?tab=partners' => l.embassyAgrTabPartners,
    '/agreements' => l.embassyNodeNavAgreements,
    '/jobs' || '/runs' => l.embassyNodeNavRuns,
    '/delivery' => l.embassyNodeNavDelivery,
    '/links-jobs' => l.embassyNodeNavLinksJobs,
    '/policies' => l.embassyTabPolicies,
    '/lore' => 'Lore',
    '/dungeon-master' => l.dungeonMasterTitle,
    '/terminal' => embassyText(context, 'Çoklu düğüm', 'Multi-node'),
    '/audit' => l.embassyNodeNavAudit,
    '/settings' => l.embassyNodeNavSettings,
    _ => path,
  };
}

String? pendingJobLabel(int? n) => n == null || n <= 0
    ? null
    : n > 99
        ? '99+'
        : '$n';

class NodeShell extends StatefulWidget {
  const NodeShell({
    super.key,
    required this.location,
    required this.child,
    this.trailing,
    this.templatesSelected = false,
    this.partnersSelected = false,
  });
  final String location;
  final bool templatesSelected;
  final bool partnersSelected;
  final Widget child;
  final Widget? trailing;

  @override
  State<NodeShell> createState() => _NodeShellState();
}

class _NodeShellState extends State<NodeShell> {
  final _target = ValueNotifier<ChatTarget?>(null);
  // Not disposed: a page leaving together with the shell still resets it after
  // the frame. It holds nothing but its own listeners.
  final _footer = ValueNotifier<double>(0);
  final _chatFocus = FocusNode(
    debugLabel: 'Dungeon Master panel',
    skipTraversal: true,
  );
  final _bubbleFocus = FocusNode(debugLabel: 'Dungeon Master bubble');
  bool _chatOpen = false;

  /// Opens or closes the panel and moves the focus with it.
  void _showChat(bool open) {
    setState(() => _chatOpen = open);
    WidgetsBinding.instance.addPostFrameCallback((_) {
      if (mounted) (open ? _chatFocus : _bubbleFocus).requestFocus();
    });
  }

  @override
  void didUpdateWidget(NodeShell oldWidget) {
    super.didUpdateWidget(oldWidget);
    if (oldWidget.location != widget.location) {
      _target.value = null;
    }
  }

  NodeLiveRefresher? _live;
  NodeLiveRefresher? _approvals;
  NodeSession? _session;
  NodeEventStream? _events;
  String? _address;

  @override
  void didChangeDependencies() {
    super.didChangeDependencies();
    final scope = NodeScope.of(context);
    final session = scope.session;
    final allowed = kNodePages
        .firstWhere((p) => p.path == '/links-jobs')
        .openFor(session.roles);
    final officer = session.roles.contains(NodeRole.officer);
    if (_session == session &&
        _events == scope.events &&
        _address == session.address &&
        allowed == (_live != null) &&
        officer == (_approvals != null)) {
      return;
    }
    _live?.cancel();
    _live = null;
    _approvals?.cancel();
    _approvals = null;
    _session = session;
    _address = session.address;
    _events = scope.events;
    if (allowed) {
      _live = NodeLiveRefresher(
        stream: scope.events,
        matches: isJobEvent,
        onRefresh: session.refreshPendingCount,
      );
      session.refreshPendingCount();
    }
    if (officer) {
      _approvals = NodeLiveRefresher(
        stream: scope.events,
        matches: isApprovalEvent,
        onRefresh: session.refreshPendingApprovals,
      );
      session.refreshPendingApprovals();
    }
  }

  @override
  void dispose() {
    _target.dispose();
    _chatFocus.dispose();
    _bubbleFocus.dispose();
    _live?.cancel();
    _approvals?.cancel();
    super.dispose();
  }

  @override
  Widget build(BuildContext context) {
    return NodeDesign(
      child: NodeNamesHost(
        child: Builder(
          builder: (context) => LayoutBuilder(
            builder: (context, b) {
              final scope = NodeScope.of(context);
              final width =
                  b.maxWidth / MediaQuery.textScalerOf(context).scale(1);
              final docked = AppBreakpoints.isDesktop(width);
              final space =
                  docked && _chatOpen ? AppSizing.assistantPanel : 0.0;
              final panel = docked ? AppSizing.assistantPanel : b.maxWidth;
              final page = NodeScope(
                session: scope.session,
                events: scope.events,
                routePrefix: scope.routePrefix,
                terminalTarget: _target,
                child: ExcludeFocus(
                  excluding: _chatOpen && !docked,
                  child: PageFloat(
                    footer: _footer,
                    child: _layout(context, width - space),
                  ),
                ),
              );
              // Beside the page on desktop, over it when narrow; both slide in
              // from the right edge.
              return TweenAnimationBuilder<double>(
                tween: Tween(end: _chatOpen ? 1 : 0),
                duration: MediaQuery.disableAnimationsOf(context)
                    ? Duration.zero
                    : AppAnimations.collapse,
                curve: Curves.easeOut,
                builder: (context, shown, chat) => Stack(
                  children: [
                    Positioned.fill(
                      right: docked ? panel * shown : 0,
                      child: page,
                    ),
                    Positioned(
                      top: 0,
                      bottom: 0,
                      right: panel * (shown - 1),
                      width: panel,
                      child: Visibility(
                        visible: shown > 0,
                        maintainState: true,
                        child: Focus(focusNode: _chatFocus, child: chat!),
                      ),
                    ),
                    // Dungeon Master has its own composer in that corner; the
                    // top bar still opens the Dungeon Master there.
                    if (!_chatOpen &&
                        !widget.location.startsWith('/dungeon-master'))
                      ValueListenableBuilder<double>(
                        valueListenable: _footer,
                        builder: (context, footer, bubble) =>
                            PositionedDirectional(
                          end: AppSpacing.screenH(b.maxWidth),
                          bottom: AppSpacing.x24 + footer,
                          child: bubble!,
                        ),
                        child: NodeChatBubble(
                          focusNode: _bubbleFocus,
                          onOpen: () => _showChat(true),
                        ),
                      ),
                  ],
                ),
                child: ValueListenableBuilder<ChatTarget?>(
                  valueListenable: _target,
                  builder: (context, target, _) {
                    final (session, events) =
                        target ?? (scope.session, scope.events);
                    return NodeScope(
                      session: session,
                      events: events,
                      routePrefix: scope.routePrefix,
                      child: Builder(
                        builder: (context) {
                          final current = NodeScope.of(context).session;
                          return NodeChat(
                            key: ValueKey(
                              (
                                current,
                                current.address,
                                current.chatGeneration,
                                Object.hashAllUnordered(current.roles)
                              ),
                            ),
                            location: widget.location,
                            onClose: () => _showChat(false),
                          );
                        },
                      ),
                    );
                  },
                ),
              );
            },
          ),
        ),
      ),
    );
  }

  Widget _layout(BuildContext context, double available) {
    final location = widget.location;
    final trailing = widget.trailing;
    final child = widget.child;
    final scope = NodeScope.of(context);
    final s = scope.session;
    final pages = [
      for (final p in kNodePages)
        if (p.openFor(s.roles)) p,
    ];
    final selected = pages.indexWhere(
      (p) =>
          location.startsWith(p.path) ||
          (p.path == '/delivery' &&
              (location.startsWith('/outbox') ||
                  location.startsWith('/inbound'))) ||
          (p.path == '/links-jobs' && location.startsWith('/links')) ||
          (p.path == '/jobs' && location.startsWith('/runs')) ||
          (p.path == '/settings' && location.startsWith('/officers')),
    );
    final waiting =
        Listenable.merge([s.pendingJobCount, s.pendingApprovalCount]);
    String? pendingLabel(String path) => pendingJobLabel(
          switch (path) {
            '/links-jobs' => s.pendingJobCount.value,
            '/approvals' => s.pendingApprovalCount.value,
            _ => null,
          },
        );
    final c = context.colors;
    final names = NodeNames.of(context);
    final nodeSide = names.side(context);
    final nodeId =
        s.nodeAddress == null ? s.api.baseUrl : shortAddress(s.nodeAddress!);
    final who = '${shortAddress(s.address ?? '')} · '
        '${nodeRolesLabel(context, s.roles)}';
    final side =
        scope.routePrefix.isEmpty && AppBreakpoints.isDesktop(available);
    const templates = '/agreements?tab=templates';
    const partners = '/agreements?tab=partners';
    final current = selected < 0 ? '/dashboard' : pages[selected].path;
    final active = current == '/agreements'
        ? (widget.templatesSelected
            ? templates
            : (widget.partnersSelected && canReadNodePeers(s.roles)
                ? partners
                : current))
        : current;
    String norm(String path) =>
        path == templates || path == partners ? '/agreements' : path;
    bool visible(String path) =>
        (path != partners || canReadNodePeers(s.roles)) &&
        pages.any((p) => p.path == norm(path));
    String navTarget(String path) =>
        path == '/links-jobs' ? '/links-jobs?tab=inbox' : path;
    final homeTarget = visible('/dashboard')
        ? '/dashboard'
        : (pages.isNotEmpty ? navTarget(pages.first.path) : '/dashboard');
    final body = Column(
      crossAxisAlignment: CrossAxisAlignment.stretch,
      children: [
        Container(
          decoration: BoxDecoration(
            border: Border(bottom: BorderSide(color: c.hairline)),
          ),
          padding: const EdgeInsets.symmetric(horizontal: AppSpacing.x16),
          child: LayoutBuilder(
            builder: (context, box) {
              final compact = AppBreakpoints.isMedium(
                box.maxWidth / MediaQuery.textScalerOf(context).scale(1),
              );
              final l = context.l10n;
              return Column(
                crossAxisAlignment: CrossAxisAlignment.stretch,
                children: [
                  Padding(
                    padding:
                        const EdgeInsets.symmetric(vertical: AppSpacing.x4),
                    child: Row(
                      children: [
                        if (side) ...[
                          Text(
                            nodePageLabel(
                              context,
                              active,
                            ),
                            style: context.type.label,
                          ),
                          const Gap(AppSpacing.x16),
                        ] else if (!compact) ...[
                          Semantics(
                            button: true,
                            label: nodePageLabel(context, '/dashboard'),
                            child: AppFocusRing(
                              radius: AppRadius.sm,
                              onTap: () => context.goNode(homeTarget),
                              child: Padding(
                                padding: const EdgeInsets.symmetric(
                                  horizontal: AppSpacing.x4,
                                  vertical: AppSpacing.x4,
                                ),
                                child: Text(
                                  names.selfName.isEmpty
                                      ? l.embassyNodeAppTitle
                                      : names.selfName,
                                  style: context.type.eyebrow,
                                ),
                              ),
                            ),
                          ),
                          const Gap(AppSpacing.x16),
                        ],
                        if (compact)
                          Expanded(
                            child: Align(
                              alignment: Alignment.centerLeft,
                              child: NodeLiveStatus(
                                stream: scope.events,
                                hideWhenLive: true,
                              ),
                            ),
                          )
                        else
                          NodeLiveStatus(
                            stream: scope.events,
                            hideWhenLive: true,
                          ),
                        const Gap(AppSpacing.x8),
                        if (!compact) ...[
                          Expanded(
                            child: Text(
                              who,
                              textAlign: TextAlign.end,
                              style: context.type.small,
                            ),
                          ),
                          const Gap(AppSpacing.x12),
                        ],
                        AppIconButton(
                          icon: LineIconGlyph.chat,
                          tooltip: 'Dungeon Master',
                          onPressed: () => _showChat(!_chatOpen),
                        ),
                        const NodeNotificationBell(),
                        if (compact) ...[
                          if (trailing != null) Flexible(child: trailing),
                          AppIconButton(
                            icon: LineIconGlyph.user,
                            tooltip: l.embassyNodeAccount,
                            size: AppIconButtonSize.lg,
                            onPressed: () => AppSheet.show<void>(
                              context,
                              builder: (ctx) => AppSheet(
                                title: l.embassyNodeAccount,
                                child: Column(
                                  crossAxisAlignment: CrossAxisAlignment.start,
                                  children: [
                                    SelectableText(
                                      s.address ?? '',
                                      style: context.type.mono,
                                    ),
                                    Text(
                                      nodeRolesLabel(
                                        context,
                                        s.roles,
                                      ),
                                      style: context.type.body,
                                    ),
                                    const Gap(AppSpacing.x16),
                                    TextLinkButton(
                                      label: l.embassyNodeSignOut,
                                      onPressed: () {
                                        Navigator.pop(ctx);
                                        s.signOut();
                                      },
                                    ),
                                  ],
                                ),
                              ),
                            ),
                          ),
                        ] else ...[
                          const Gap(AppSpacing.x4),
                          TextLinkButton(
                            label: l.embassyNodeSignOut,
                            onPressed: s.signOut,
                          ),
                          if (trailing != null) Flexible(child: trailing),
                        ],
                      ],
                    ),
                  ),
                  if (!side)
                    ListenableBuilder(
                      listenable: waiting,
                      builder: (context, _) => AppTabs(
                        revealSelected: true,
                        tabs: [
                          for (final p in pages)
                            AppTab(
                              label: nodePageLabel(context, p.path),
                              countLabel: pendingLabel(p.path),
                            ),
                        ],
                        selected: selected < 0 ? 0 : selected,
                        onChanged: (i) =>
                            context.goNode(navTarget(pages[i].path)),
                      ),
                    ),
                ],
              );
            },
          ),
        ),
        NodeReconnectBanner(stream: scope.events),
        Expanded(child: child),
      ],
    );
    // Keep the terminal and its active session mounted when docking chat
    // changes the available width across the navigation breakpoint.
    final content = Expanded(key: const ValueKey('node-body'), child: body);
    if (!side) return Row(children: [content]);
    final groups = [
      ('', {'/dashboard': LineIconGlyph.grid}),
      (
        embassyText(context, 'Sözleşmeler', 'Contracts'),
        {
          templates: LineIconGlyph.file,
          '/agreements': LineIconGlyph.receipt,
          '/approvals': LineIconGlyph.verified,
          '/links-jobs': LineIconGlyph.checkCircle,
          '/delivery': LineIconGlyph.send,
        }
      ),
      (
        embassyText(context, 'Yerel çalışma', 'Local work'),
        {
          '/tools': LineIconGlyph.wrench,
          '/jobs': LineIconGlyph.playCircle,
          '/lore': LineIconGlyph.book,
          '/dungeon-master': LineIconGlyph.master,
        }
      ),
      (
        embassyText(context, 'Federasyon ve denetim', 'Federation & audit'),
        {
          partners: LineIconGlyph.guilds,
          '/policies': LineIconGlyph.sliders,
          '/audit': LineIconGlyph.history,
          '/terminal': LineIconGlyph.terminal,
        }
      ),
      (
        embassyText(context, 'Düğüm', 'Node'),
        {'/settings': LineIconGlyph.settings}
      ),
    ];
    return Row(
      children: [
        Container(
          width: 236,
          decoration: BoxDecoration(
            color: c.surface,
            border: Border(right: BorderSide(color: c.hairline)),
          ),
          child: Column(
            children: [
              Padding(
                padding: const EdgeInsets.all(AppSpacing.x16),
                child: Semantics(
                  button: true,
                  label: nodePageLabel(context, '/dashboard'),
                  child: AppFocusRing(
                    radius: AppRadius.sm,
                    onTap: () => context.goNode(homeTarget),
                    child: const Padding(
                      padding: EdgeInsets.all(AppSpacing.x4),
                      child: Align(
                        alignment: Alignment.centerLeft,
                        child: FittedBox(
                          fit: BoxFit.scaleDown,
                          child: BrandWordmark(
                            product: BrandProduct.embassyTail,
                            showMark: true,
                          ),
                        ),
                      ),
                    ),
                  ),
                ),
              ),
              Padding(
                padding: const EdgeInsets.symmetric(horizontal: AppSpacing.x12),
                child: NodePanel(
                  padding: AppSpacing.x12,
                  child: Row(
                    children: [
                      LineIcon(LineIconGlyph.db, color: c.textM, size: 18),
                      const Gap(AppSpacing.x8),
                      Expanded(
                        child: Column(
                          crossAxisAlignment: CrossAxisAlignment.start,
                          children: [
                            if (names.selfName.isNotEmpty)
                              Text(
                                names.selfName,
                                maxLines: 1,
                                overflow: TextOverflow.ellipsis,
                                style: context.type.body.copyWith(
                                  color: c.textH,
                                  fontWeight: FontWeight.w600,
                                ),
                              ),
                            if (nodeSide.isNotEmpty)
                              Text(nodeSide, style: context.type.small),
                            Text(
                              nodeId,
                              overflow: TextOverflow.ellipsis,
                              style: context.type.monoSmall,
                            ),
                          ],
                        ),
                      ),
                    ],
                  ),
                ),
              ),
              Expanded(
                child: ListenableBuilder(
                  listenable: waiting,
                  builder: (context, _) => ListView(
                    padding: const EdgeInsets.all(AppSpacing.x12),
                    children: [
                      for (final (name, items) in groups)
                        if (items.keys.any(visible)) ...[
                          if (name.isNotEmpty)
                            Padding(
                              padding: const EdgeInsets.fromLTRB(
                                AppSpacing.x12,
                                AppSpacing.x20,
                                AppSpacing.x4,
                                AppSpacing.x8,
                              ),
                              child: Text(
                                context.upper(name),
                                style: context.type.micro,
                              ),
                            ),
                          for (final item in items.entries)
                            if (visible(item.key))
                              ListTile(
                                dense: true,
                                visualDensity: VisualDensity.compact,
                                shape: RoundedRectangleBorder(
                                  borderRadius:
                                      BorderRadius.circular(AppRadius.sm),
                                ),
                                contentPadding: const EdgeInsets.symmetric(
                                  horizontal: AppSpacing.x12,
                                ),
                                selected: active == item.key,
                                selectedColor: c.primaryText,
                                selectedTileColor:
                                    c.primary.withValues(alpha: 0.09),
                                leading: LineIcon(item.value, size: 19),
                                minLeadingWidth: 18,
                                horizontalTitleGap: 10,
                                title: Text(
                                  nodePageLabel(context, item.key),
                                  style: context.type.small.copyWith(
                                    fontWeight: FontWeight.w600,
                                    color: active == item.key
                                        ? c.primaryText
                                        : c.textB,
                                  ),
                                ),
                                trailing: switch (pendingLabel(item.key)) {
                                  final label? => Text(label),
                                  null => null,
                                },
                                onTap: () =>
                                    context.goNode(navTarget(item.key)),
                              ),
                        ],
                    ],
                  ),
                ),
              ),
              Padding(
                padding: const EdgeInsets.all(AppSpacing.x16),
                child: Text(who, style: context.type.small),
              ),
            ],
          ),
        ),
        content,
      ],
    );
  }
}
