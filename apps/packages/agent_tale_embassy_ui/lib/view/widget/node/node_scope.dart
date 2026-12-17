// Hands the node session and its live event stream to every node screen.
import 'package:flutter/widgets.dart';
import 'package:go_router/go_router.dart';

import '../../../service/node/node_event_stream.dart';
import '../../../service/node/node_session.dart';

class NodeScope extends InheritedNotifier<NodeSession> {
  const NodeScope({
    super.key,
    required NodeSession session,
    required this.events,
    this.routePrefix = '',
    required super.child,
  }) : super(notifier: session);

  /// One stream per app; screens filter by event type.
  final NodeEventStream events;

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

  void selectNodeTab(String path, String tab) {
    if (GoRouter.maybeOf(this) == null) return;
    goNode(tab.isEmpty ? path : '$path?tab=$tab');
  }
}
