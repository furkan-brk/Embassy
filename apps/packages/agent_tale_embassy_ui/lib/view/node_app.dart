// The Embassy node dashboard app (F-UI-01..12): its own session against the
// node API, one live event stream, and routes guarded by role. The platform
// mounts the same screens and navigation under /embassy.
import 'package:flutter/widgets.dart';
import 'package:go_router/go_router.dart';

import '../model/node/node_delivery_models.dart';
import '../model/node/node_models.dart';
import '../service/node/node_event_stream.dart';
import '../service/node/node_session.dart';
import 'node_routes.dart';
import 'screen/node/agreements/node_agreement_detail_screen.dart';
import 'screen/node/agreements/node_agreements_screen.dart';
import 'screen/node/agreements/node_propose_screen.dart';
import 'screen/node/audit/node_audit_screen.dart';
import 'screen/node/delivery/node_approval_detail_screen.dart';
import 'screen/node/delivery/node_approvals_screen.dart';
import 'screen/node/delivery/node_delivery_screen.dart';
import 'screen/node/delivery/node_inbound_detail_screen.dart';
import 'screen/node/dungeon_master/node_dungeon_master_screen.dart';
import 'screen/node/jobs/node_remote_job_screen.dart';
import 'screen/node/jobs/node_run_detail_screen.dart';
import 'screen/node/jobs/node_runs_screen.dart';
import 'screen/node/policies/node_policies_screen.dart';
import 'screen/node/settings/node_external_screen.dart';
import 'screen/node/settings/node_profile_screen.dart';
import 'screen/node/settings/node_settings_screen.dart';
import 'screen/node/sign_in/node_login_screen.dart';
import 'screen/node/sign_in/node_setup_screen.dart';
import 'screen/node/tools/node_lore_screen.dart';
import 'screen/node/tools/node_tools_screen.dart';
import 'screen/node/topology/node_dashboard_screen.dart';
import 'screen/node/topology/node_terminal_screen.dart';
import 'widget/node/common/node_design.dart';
import 'widget/node/shell/node_shell.dart';

/// Which routes a role set may open; the gateway enforces the same matrix.
bool nodeRouteAllowed(String path, Set<NodeRole> roles) {
  if (path.startsWith('/setup')) return roles.contains(NodeRole.owner);
  if (path.startsWith('/officers')) {
    return roles.contains(NodeRole.owner) || roles.contains(NodeRole.operator);
  }
  if (path.startsWith('/approvals/')) {
    return roles.contains(NodeRole.officer);
  }
  if (path.startsWith('/outbox') ||
      path.startsWith('/inbound') ||
      path.startsWith('/links')) {
    return roles.contains(NodeRole.operator) ||
        roles.contains(NodeRole.officer);
  }
  // Run details keep their `/runs/:id` address under the Jobs page.
  final page = path.startsWith('/runs') ? '/jobs' : path;
  for (final p in kNodePages) {
    if (page.startsWith(p.path)) return p.openFor(roles);
  }
  return true;
}

/// Redirect rule: signed-out → /login (setup stays open: nobody has a role
/// before registration); signed-in on /login or on a route its roles cannot
/// open → its home.
String? nodeRedirect(NodeSession session, String location) {
  final atLogin = location == '/login';
  if (!session.signedIn) {
    return atLogin || location.startsWith('/setup') ? null : '/login';
  }
  final home = nodeHomeFor(session.roles);
  if (atLogin || location == '/') return home;
  return nodeRouteAllowed(location, session.roles) ? null : home;
}

Widget buildNodeScreen(NodeDestination destination, GoRouterState state) {
  final id = state.pathParameters['id'] ?? '';
  final query = state.uri.queryParameters;
  final tab = query['tab'];
  final status = query['status'] ?? '';
  final page = int.tryParse(query['page'] ?? '') ?? 1;
  final assignment =
      int.tryParse(state.uri.queryParameters['assignment'] ?? '') ?? 0;
  // GoRouter can reuse a page when just its parameters change. Key the
  // affected screens so their subscriptions and first load follow the URL.
  return switch (destination) {
    NodeDestination.login => const NodeLoginScreen(),
    NodeDestination.setup => const NodeSetupScreen(),
    NodeDestination.terminal => const NodeTerminalScreen(),
    NodeDestination.lore => const NodeLoreScreen(),
    NodeDestination.dungeonMaster => const NodeDungeonMasterScreen(),
    NodeDestination.dashboard => const NodeDashboardScreen(),
    NodeDestination.tools => NodeToolsScreen(
        initialTab: tab == 'links' ? 1 : 0,
      ),
    NodeDestination.approvals => NodeApprovalsScreen(
        initialStatus: status,
        initialPage: page > 0 ? page : 1,
        initialTab: tab == 'jobs' ? 1 : 0,
      ),
    NodeDestination.approval =>
      NodeApprovalDetailScreen(key: ValueKey(id), id: id),
    NodeDestination.audit => const NodeAuditScreen(),
    NodeDestination.agreements => NodeAgreementsScreen(
        initialStatus: status,
        initialPartner: query['partner'] ?? '',
        initialTab: switch (tab) { 'partners' => 1, 'templates' => 2, _ => 0 },
      ),
    NodeDestination.propose => const NodeProposeScreen(),
    NodeDestination.agreement =>
      NodeAgreementDetailScreen(key: ValueKey(id), id: id),
    NodeDestination.runs || NodeDestination.jobs => NodeRunsScreen(
        key: ValueKey(assignment),
        assignment: assignment,
        history: tab == 'history',
        openSendForm: tab == 'send',
      ),
    NodeDestination.run => NodeRunDetailScreen(key: ValueKey(id), id: id),
    NodeDestination.remoteJob => NodeRemoteJobScreen(
        key: ValueKey(id),
        id: int.tryParse(id) ?? 0,
      ),
    NodeDestination.delivery => NodeDeliveryScreen(
        detailOpen: state.uri.path.contains('/delivery/inbound/'),
        initialTab: state.uri.path.endsWith('/outbox') ||
                tab == 'outbox' ||
                (tab == null &&
                    kOutboxStatuses.contains(status) &&
                    !state.uri.path.contains('/delivery/inbound/'))
            ? 0
            : 1,
        initialStatus: status,
      ),
    NodeDestination.inbound => NodeDeliveryScreen(
        detailOpen: state.uri.path.contains('/inbound/'),
        initialStatus: status,
        inboundAlias: true,
      ),
    NodeDestination.report =>
      NodeInboundDetailScreen(key: ValueKey(id), id: id),
    NodeDestination.policies => const NodePoliciesScreen(),
    NodeDestination.settings => NodeSettingsScreen(tab: tab),
    NodeDestination.profile => const NodeProfileScreen(),
    NodeDestination.external => NodeExternalScreen(
        key: ValueKey(state.uri.toString()),
        mode: state.pathParameters['mode'] ?? 'list',
        id: id,
        code: query['code'] ?? '',
      ),
  };
}

GoRouter buildNodeRouter(NodeSession session) => GoRouter(
      initialLocation: '/login',
      refreshListenable: session,
      redirect: (_, state) {
        final pending = state.uri.queryParameters['review'];
        if (session.signedIn &&
            state.uri.path == '/login' &&
            pending != null &&
            RegExp(r'^/external/(pair|review)/[a-f0-9]{32}(\?code=[0-9a-f]{8})?$')
                .hasMatch(pending)) {
          return pending;
        }
        if (!session.signedIn && state.uri.path.startsWith('/external/')) {
          return Uri(
            path: '/login',
            queryParameters: {'review': state.uri.toString()},
          ).toString();
        }
        return nodeRedirect(session, state.matchedLocation);
      },
      routes: [
        GoRoute(path: '/', redirect: (_, __) => '/login'),
        ShellRoute(
          builder: (_, state, child) => switch (state.uri.path) {
            '/login' || '/setup' => NodeDesign(child: child),
            final path => NodeShell(
                location: path,
                templatesSelected: path == '/agreements' &&
                    state.uri.queryParameters['tab'] == 'templates',
                partnersSelected: path == '/agreements' &&
                    state.uri.queryParameters['tab'] == 'partners',
                child: child,
              ),
          },
          routes: nodeRoutes(screen: buildNodeScreen),
        ),
      ],
    );

/// Starts the live stream while signed in, stops it on sign-out (clearing
/// Last-Event-ID so a subsequent login starts with its own role cursor).
void bindNodeEvents(NodeSession session, NodeEventStream events) {
  void sync() =>
      session.signedIn ? events.start() : events.stop(clearCursor: true);
  session.addListener(sync);
  sync();
}
