// The Embassy node dashboard app (F-UI-01..12): its own session against the
// node API, one live event stream, and routes guarded by role. Mounted by
// apps/web/lib/main_embassy.dart.
import 'package:go_router/go_router.dart';

import '../model/node/node_models.dart';
import '../service/node/node_event_stream.dart';
import '../service/node/node_session.dart';
import 'screen/node/node_agreement_detail_screen.dart';
import 'screen/node/node_agreements_screen.dart';
import 'screen/node/node_approval_detail_screen.dart';
import 'screen/node/node_approvals_screen.dart';
import 'screen/node/node_audit_screen.dart';
import 'screen/node/node_dashboard_screen.dart';
import 'screen/node/node_delivery_screen.dart';
import 'screen/node/node_inbound_detail_screen.dart';
import 'screen/node/node_links_jobs_screen.dart';
import 'screen/node/node_login_screen.dart';
import 'screen/node/node_propose_screen.dart';
import 'screen/node/node_run_detail_screen.dart';
import 'screen/node/node_runs_screen.dart';
import 'screen/node/node_settings_screen.dart';
import 'screen/node/node_setup_screen.dart';
import 'screen/node/node_tools_screen.dart';
import 'widget/node/node_settings_widgets.dart';
import 'widget/node/node_shell.dart';

/// Which routes a role set may open; the gateway enforces the same matrix.
bool nodeRouteAllowed(String path, Set<NodeRole> roles) {
  if (path.startsWith('/setup')) return roles.contains(NodeRole.owner);
  if (path.startsWith('/officers')) {
    return roles.contains(NodeRole.owner) || roles.contains(NodeRole.operator);
  }
  if (path.startsWith('/outbox') ||
      path.startsWith('/inbound') ||
      path.startsWith('/links') ||
      path.startsWith('/jobs')) {
    return roles.contains(NodeRole.operator) ||
        roles.contains(NodeRole.officer);
  }
  for (final p in kNodePages) {
    if (path.startsWith(p.path)) return p.openFor(roles);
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

GoRouter buildNodeRouter(NodeSession session) => GoRouter(
      initialLocation: '/login',
      refreshListenable: session,
      redirect: (_, state) => nodeRedirect(session, state.matchedLocation),
      routes: [
        GoRoute(path: '/', redirect: (_, __) => '/login'),
        GoRoute(
          path: '/login',
          builder: (_, __) => const NodeLoginScreen(),
        ),
        GoRoute(
          path: '/setup',
          builder: (_, __) => const NodeSetupScreen(),
        ),
        ShellRoute(
          builder: (_, state, child) =>
              NodeShell(location: state.matchedLocation, child: child),
          routes: [
            GoRoute(
              path: '/dashboard',
              builder: (_, __) => const NodeDashboardScreen(),
            ),
            GoRoute(
              path: '/tools',
              builder: (_, __) => const NodeToolsScreen(),
            ),
            GoRoute(
              path: '/approvals',
              builder: (_, __) => const NodeApprovalsScreen(),
              routes: [
                GoRoute(
                  path: ':id',
                  builder: (_, state) => NodeApprovalDetailScreen(
                    id: state.pathParameters['id'] ?? '',
                  ),
                ),
              ],
            ),
            GoRoute(
              path: '/audit',
              builder: (_, __) => const NodeAuditScreen(),
            ),
            GoRoute(
              path: '/agreements',
              builder: (_, __) => const NodeAgreementsScreen(),
              routes: [
                GoRoute(
                  path: 'new',
                  builder: (_, __) => const NodeProposeScreen(),
                ),
                GoRoute(
                  path: ':id',
                  builder: (_, state) => NodeAgreementDetailScreen(
                    id: state.pathParameters['id'] ?? '',
                  ),
                ),
              ],
            ),
            GoRoute(
              path: '/runs',
              builder: (_, state) => NodeRunsScreen(
                assignment: int.tryParse(
                      state.uri.queryParameters['assignment'] ?? '',
                    ) ??
                    0,
              ),
              routes: [
                GoRoute(
                  path: ':id',
                  builder: (_, state) => NodeRunDetailScreen(
                    id: state.pathParameters['id'] ?? '',
                  ),
                ),
              ],
            ),
            GoRoute(
              path: '/delivery',
              builder: (_, __) => const NodeDeliveryScreen(),
            ),
            GoRoute(
              path: '/outbox',
              builder: (_, __) => const NodeDeliveryScreen(),
            ),
            GoRoute(
              path: '/inbound',
              builder: (_, __) => const NodeDeliveryScreen(initialTab: 1),
              routes: [
                GoRoute(
                  path: ':id',
                  builder: (_, state) => NodeInboundDetailScreen(
                    id: state.pathParameters['id'] ?? '',
                  ),
                ),
              ],
            ),
            GoRoute(
              path: '/links-jobs',
              builder: (_, __) => const NodeLinksJobsScreen(),
            ),
            GoRoute(
              path: '/links',
              builder: (_, __) => const NodeLinksJobsScreen(),
            ),
            GoRoute(
              path: '/jobs',
              builder: (_, __) => const NodeLinksJobsScreen(initialTab: 1),
            ),
            GoRoute(
              path: '/settings',
              builder: (_, __) => const NodeSettingsScreen(),
            ),
            GoRoute(
              path: '/officers',
              builder: (_, __) => const NodeOfficersHandoffScreen(),
            ),
          ],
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
