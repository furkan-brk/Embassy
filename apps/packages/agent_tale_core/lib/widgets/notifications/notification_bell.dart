// Top-bar bell: opens the notifications panel and shows the unread count.
// The count comes from GET /user/notifications/unread-count and follows the
// private SSE stream live (NotificationBadgeController); it is refetched when
// the stream reconnects, when the app regains focus and when the panel closes.

import 'package:agent_tale_core/agent_tale_core.dart';
import 'package:flutter/material.dart';

/// Draws the bell's button: [label] is the accessible name (with the exact
/// count), [badgeText] the capped pill text or null, [onPressed] opens the
/// panel.
typedef NotificationBellButtonBuilder = Widget Function(
  BuildContext context,
  String label,
  String? badgeText,
  VoidCallback onPressed,
);

class NotificationBell extends StatefulWidget {
  /// Custom button (the shell's assistant column); null = the boxed
  /// [TopBarIconButton] of the narrow top bar.
  final NotificationBellButtonBuilder? buttonBuilder;

  /// The inbox behind the bell and its panel.
  final NotificationSource source;

  /// Opens the panel in the bell's own theme (an Embassy node's).
  final bool inheritTheme;

  const NotificationBell({
    super.key,
    this.buttonBuilder,
    this.source = const ApiNotificationSource(),
    this.inheritTheme = false,
  });

  @override
  State<NotificationBell> createState() => _NotificationBellState();
}

class _NotificationBellState extends State<NotificationBell>
    with WidgetsBindingObserver {
  late final NotificationBadgeController _badge = NotificationBadgeController(
    fetchCount: widget.source.unreadCount,
    isAuthenticated: () => widget.source.isAuthenticated,
  );

  @override
  void initState() {
    super.initState();
    WidgetsBinding.instance.addObserver(this);
    widget.source.addListener(_badge.handle);
    _badge.refresh();
  }

  @override
  void dispose() {
    WidgetsBinding.instance.removeObserver(this);
    widget.source.removeListener(_badge.handle);
    _badge.dispose();
    super.dispose();
  }

  @override
  void didChangeAppLifecycleState(AppLifecycleState state) {
    // On the web this fires when the tab becomes visible/focused again.
    if (state == AppLifecycleState.resumed) _badge.refresh();
  }

  @override
  Widget build(BuildContext context) {
    final l10n = context.l10n;
    return ListenableBuilder(
      listenable: _badge,
      builder: (context, _) {
        final count = _badge.count;
        final text =
            unreadBadgeText(count, overflow: l10n.notifUnreadBadgeOverflow);
        // The exact count goes to assistive tech (the badge caps at "9+").
        final label = count > 0
            ? l10n.notifOpenSemanticsUnread(count)
            : l10n.notifOpenSemantics;
        void open() => showNotificationsPanel(
              context,
              source: widget.source,
              inheritTheme: widget.inheritTheme,
              onClosed: _badge.refresh,
            );
        final custom = widget.buttonBuilder;
        if (custom != null) return custom(context, label, text, open);
        return TopBarIconButton(
          glyph: LineIconGlyph.bell,
          label: label,
          onPressed: open,
          badge: text == null
              ? null
              // The button's label already carries the count; the pill is
              // visual only, so it must not be read out a second time.
              : ExcludeSemantics(
                  child: AppBadge(
                    label: text,
                    color: context.colors.primary,
                    solid: true,
                  ),
                ),
        );
      },
    );
  }
}
