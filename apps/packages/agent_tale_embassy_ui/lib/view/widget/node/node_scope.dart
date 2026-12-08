// Hands the node session and its live event stream to every node screen.
import 'package:flutter/widgets.dart';

import '../../../service/node/node_event_stream.dart';
import '../../../service/node/node_session.dart';

class NodeScope extends InheritedNotifier<NodeSession> {
  const NodeScope({
    super.key,
    required NodeSession session,
    required this.events,
    required super.child,
  }) : super(notifier: session);

  /// One stream per app; screens filter by event type.
  final NodeEventStream events;

  NodeSession get session => notifier!;

  static NodeScope of(BuildContext context) {
    final scope = context.dependOnInheritedWidgetOfExactType<NodeScope>();
    assert(scope != null, 'NodeScope missing above this widget');
    return scope!;
  }
}
