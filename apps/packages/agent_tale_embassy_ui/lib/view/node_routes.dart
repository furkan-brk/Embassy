// Shared by both entry points. Keep this library free of screen imports so
// the platform can register deep links before loading the node UI.
import 'package:agent_tale_core/tokens/motion/app_transitions.dart';
import 'package:flutter/widgets.dart';
import 'package:go_router/go_router.dart';

enum NodeDestination {
  login,
  setup,
  dashboard,
  terminal,
  lore,
  dungeonMaster,
  tools,
  approvals,
  approval,
  audit,
  agreements,
  propose,
  agreement,
  runs,
  run,
  remoteJob,
  delivery,
  inbound,
  report,
  policies,
  jobs,
  settings,
  profile,
  external,
}

/// Each router owns its settings guard, including when the screen is deferred.
class NodeSettingsGuard {
  Future<bool> Function()? confirm;
  Future<String?> Function(String?)? changeTab;
}

class NodeSettingsScope extends InheritedWidget {
  const NodeSettingsScope({
    super.key,
    required this.guard,
    required super.child,
  });
  final NodeSettingsGuard guard;

  @override
  bool updateShouldNotify(NodeSettingsScope oldWidget) =>
      guard != oldWidget.guard;
}

List<GoRoute> nodeRoutes({
  String prefix = '',
  required Widget Function(NodeDestination, GoRouterState) screen,
}) {
  final settings = NodeSettingsGuard();
  String? linksRedirect(BuildContext _, GoRouterState state) =>
      switch (state.uri.queryParameters['tab'] ?? '') {
        '' || 'links' => '$prefix/tools?tab=links',
        'jobs' => '$prefix/jobs',
        'policies' => '$prefix/policies',
        _ => '$prefix/approvals?tab=jobs',
      };
  GoRoute route(
    String path,
    NodeDestination destination, [
    List<GoRoute> children = const [],
    GoRouterRedirect? redirect,
  ]) =>
      GoRoute(
        path: path.startsWith('/') ? '$prefix$path' : path,
        redirect: redirect,
        onExit: destination == NodeDestination.settings
            ? (_, __) => settings.confirm?.call() ?? true
            : null,
        pageBuilder: (_, state) => AppTransitions.page(
          state,
          destination == NodeDestination.settings
              ? NodeSettingsScope(
                  guard: settings,
                  child: screen(destination, state),
                )
              : screen(destination, state),
        ),
        routes: children,
      );

  return [
    route('/login', NodeDestination.login),
    route('/setup', NodeDestination.setup),
    route('/dashboard', NodeDestination.dashboard),
    route('/terminal', NodeDestination.terminal),
    route('/lore', NodeDestination.lore),
    route('/dungeon-master', NodeDestination.dungeonMaster),
    // The page's address before it was renamed.
    GoRoute(
      path: '$prefix/guild-master',
      redirect: (_, __) => '$prefix/dungeon-master',
    ),
    route('/tools', NodeDestination.tools),
    route('/approvals', NodeDestination.approvals, [
      route(':id', NodeDestination.approval),
    ]),
    route('/audit', NodeDestination.audit),
    route('/agreements', NodeDestination.agreements, [
      route('new', NodeDestination.propose),
      route(':id', NodeDestination.agreement),
    ]),
    route('/runs', NodeDestination.runs, [
      route(':id', NodeDestination.run),
    ]),
    route('/delivery', NodeDestination.delivery, [
      route('inbound/:id', NodeDestination.report),
    ]),
    route('/outbox', NodeDestination.delivery),
    route('/inbound', NodeDestination.inbound, [
      route(':id', NodeDestination.report),
    ]),
    // Tool links live on Tools, sent jobs on Jobs, policies on Policies, and
    // inbound job approvals under Approvals; old links-jobs URLs redirect.
    GoRoute(path: '$prefix/links-jobs', redirect: linksRedirect),
    GoRoute(path: '$prefix/links', redirect: linksRedirect),
    route('/policies', NodeDestination.policies),
    route('/jobs', NodeDestination.jobs, [
      route('remote/:id', NodeDestination.remoteJob),
      route(':id', NodeDestination.run),
    ]),
    route(
      '/settings',
      NodeDestination.settings,
      const [],
      (_, state) => settings.changeTab?.call(state.uri.queryParameters['tab']),
    ),
    route('/profile', NodeDestination.profile),
    route('/external', NodeDestination.external),
    route('/external/:mode/:id', NodeDestination.external),
    // Officers moved into Settings.
    GoRoute(
      path: '$prefix/officers',
      redirect: (_, __) => '$prefix/settings?tab=roles',
    ),
  ];
}
