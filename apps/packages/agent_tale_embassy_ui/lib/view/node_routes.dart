// Shared by both entry points. Keep this library free of screen imports so
// the platform can register deep links before loading the node UI.
import 'package:agent_tale_core/tokens/motion/app_transitions.dart';
import 'package:flutter/widgets.dart';
import 'package:go_router/go_router.dart';

enum NodeDestination {
  login,
  setup,
  dashboard,
  tools,
  approvals,
  approval,
  audit,
  agreements,
  propose,
  agreement,
  runs,
  run,
  delivery,
  inbound,
  report,
  linksJobs,
  jobs,
  settings,
  officers,
}

List<GoRoute> nodeRoutes({
  String prefix = '',
  required Widget Function(NodeDestination, GoRouterState) screen,
}) {
  GoRoute route(
    String path,
    NodeDestination destination, [
    List<GoRoute> children = const [],
  ]) =>
      GoRoute(
        path: path.startsWith('/') ? '$prefix$path' : path,
        pageBuilder: (_, state) => AppTransitions.page(
          state,
          screen(destination, state),
        ),
        routes: children,
      );

  return [
    route('/login', NodeDestination.login),
    route('/setup', NodeDestination.setup),
    route('/dashboard', NodeDestination.dashboard),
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
    route('/delivery', NodeDestination.delivery),
    route('/outbox', NodeDestination.delivery),
    route('/inbound', NodeDestination.inbound, [
      route(':id', NodeDestination.report),
    ]),
    route('/links-jobs', NodeDestination.linksJobs),
    route('/links', NodeDestination.linksJobs),
    route('/jobs', NodeDestination.jobs),
    route('/settings', NodeDestination.settings),
    route('/officers', NodeDestination.officers),
  ];
}
