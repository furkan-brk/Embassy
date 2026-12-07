// The Embassy node dashboard app (F-UI-01..03): its own session against the
// node API, one live event stream, and routes guarded by role. Mounted by
// apps/web/lib/main_embassy.dart.
import 'package:go_router/go_router.dart';

import '../model/node/node_models.dart';
import '../service/node/node_event_stream.dart';
import '../service/node/node_session.dart';
import 'screen/node/node_home_screen.dart';
import 'screen/node/node_login_screen.dart';

/// Which routes a role set may open; the gateway enforces the same matrix.
bool nodeRouteAllowed(String path, Set<NodeRole> roles) {
  bool any(List<NodeRole> r) => r.any(roles.contains);
  if (path.startsWith('/setup')) return any(const [NodeRole.owner]);
  if (path.startsWith('/dashboard')) {
    return any(const [NodeRole.owner, NodeRole.operator]);
  }
  if (path.startsWith('/agreements')) {
    return any(const [NodeRole.operator, NodeRole.officer, NodeRole.auditor]);
  }
  if (path.startsWith('/audit')) return roles.isNotEmpty;
  return true;
}

/// Redirect rule: signed-out → /login, signed-in on /login or on a route its
/// roles cannot open → its home.
String? nodeRedirect(NodeSession session, String location) {
  final atLogin = location == '/login';
  if (!session.signedIn) return atLogin ? null : '/login';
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
        for (final p in const ['/dashboard', '/agreements', '/audit'])
          GoRoute(path: p, builder: (_, __) => const NodeHomeScreen()),
      ],
    );

/// Starts the live stream while signed in, stops it on sign-out.
void bindNodeEvents(NodeSession session, NodeEventStream events) {
  void sync() => session.signedIn ? events.start() : events.stop();
  session.addListener(sync);
  sync();
}
