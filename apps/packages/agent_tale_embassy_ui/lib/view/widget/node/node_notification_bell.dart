// The shared bell and panel on the node's own notifications.
import 'package:agent_tale_core/agent_tale_core.dart';
import 'package:flutter/material.dart';

import '../../../service/node/node_notifications.dart';
import 'node_scope.dart';

class NodeNotificationBell extends StatefulWidget {
  const NodeNotificationBell({super.key});

  @override
  State<NodeNotificationBell> createState() => _NodeNotificationBellState();
}

class _NodeNotificationBellState extends State<NodeNotificationBell> {
  NodeNotificationSource? _source;
  Object? _identity;
  bool _turkish = false;

  @override
  void didChangeDependencies() {
    super.didChangeDependencies();
    _turkish = Localizations.localeOf(context).languageCode == 'tr';
    final scope = NodeScope.of(context);
    final s = scope.session;
    // Another wallet or role reads another list: start over with a new bell.
    final identity = (
      s,
      scope.events,
      s.address,
      s.chatGeneration,
      Object.hashAllUnordered(s.roles),
    );
    if (identity == _identity) return;
    _identity = identity;
    _source = NodeNotificationSource(
      session: s,
      events: scope.events,
      routePrefix: scope.routePrefix,
      turkish: () => _turkish,
    );
  }

  @override
  Widget build(BuildContext context) => NotificationBell(
        key: ValueKey(_identity),
        source: _source!,
        inheritTheme: true,
        buttonBuilder: (context, label, badge, onPressed) => Stack(
          clipBehavior: Clip.none,
          children: [
            AppIconButton(
              icon: LineIconGlyph.bell,
              tooltip: label,
              onPressed: onPressed,
            ),
            if (badge != null)
              PositionedDirectional(
                top: -AppSpacing.x2,
                end: -AppSpacing.x4,
                child: IgnorePointer(
                  child: ShellCountPill(
                    text: badge,
                    color: context.colors.primary,
                    textColor: context.colors.onPrimary,
                  ),
                ),
              ),
          ],
        ),
      );
}
