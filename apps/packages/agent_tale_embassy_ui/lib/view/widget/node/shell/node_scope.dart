// Hands the node session and its live event stream to every node screen.
import 'package:flutter/widgets.dart';
import 'package:go_router/go_router.dart';

import '../../../../service/node/node_event_stream.dart';
import '../../../../service/node/node_session.dart';

typedef ChatTarget = (NodeSession, NodeEventStream);

class NodeScope extends InheritedNotifier<NodeSession> {
  const NodeScope({
    super.key,
    required NodeSession session,
    required this.events,
    this.routePrefix = '',
    this.terminalTarget,
    required super.child,
  }) : super(notifier: session);

  /// One stream per app; screens filter by event type.
  final NodeEventStream events;
  final ValueNotifier<ChatTarget?>? terminalTarget;

  /// Empty on the node itself, e.g. /embassy inside the platform.
  final String routePrefix;

  NodeSession get session => notifier!;

  static NodeScope of(BuildContext context) {
    final scope = context.dependOnInheritedWidgetOfExactType<NodeScope>();
    assert(scope != null, 'NodeScope missing above this widget');
    return scope!;
  }
}

extension NodeNavigation on BuildContext {
  void goNode(String path) => go('${NodeScope.of(this).routePrefix}$path');

  void pushNode(String path) {
    final prefix = NodeScope.of(this).routePrefix;
    if (prefix.isEmpty) {
      push(path);
    } else {
      // Declarative navigation keeps web history and the address bar in
      // sync. Nested detail routes keep the list underneath the detail.
      go('$prefix$path');
    }
  }

  // Only list controls belong in shareable URLs. Never copy search text,
  // job payloads, or unrelated query parameters into another screen.
  String nodeListPath(String path, Map<String, String> filters) {
    final query = Map.of(filters)..removeWhere((_, value) => value.isEmpty);
    return query.isEmpty ? path : '$path?${Uri(queryParameters: query).query}';
  }

  void selectNodeList(String path, Map<String, String> filters) {
    if (GoRouter.maybeOf(this) == null) return;
    goNode(nodeListPath(path, filters));
  }

  void backToNodeList(String path, List<String> keys) {
    if (GoRouter.maybeOf(this) == null) return;
    final uri = GoRouterState.of(this).uri;
    final delivery =
        path == '/inbound' && uri.path.contains('/delivery/inbound/');
    selectNodeList(delivery ? '/delivery' : path, {
      if (delivery) 'tab': 'inbound',
      for (final key in keys) key: uri.queryParameters[key] ?? '',
    });
  }

  void selectNodeTab(String path, String tab) {
    if (GoRouter.maybeOf(this) == null) return;
    goNode(tab.isEmpty ? path : '$path?tab=$tab');
  }
}
