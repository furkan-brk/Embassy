// Right-side slide-over notifications panel. Wired to the real notification
// inbox (GET /user/notifications/inbox + per-item read and clear, for all too);
// signed-out visitors see a connect prompt instead of a fake list.

import 'dart:async';
import 'dart:math';

import 'package:agent_tale_core/agent_tale_core.dart';
import 'package:flutter/material.dart';
import 'package:go_router/go_router.dart';

/// A button the server attached to a notification ({id, label, style?}).
/// Display only: the action endpoint decides what (if anything) it does.
class NotificationActionSpec {
  final String id;
  final String label;
  final String style;
  const NotificationActionSpec({
    required this.id,
    required this.label,
    this.style = '',
  });
}

/// One inbox event row, parsed from the backend NotificationEvent JSON
/// ({id, type, kind, title, body, link?, actions, read_at?, resolved_at?,
/// resolution?, created_at}).
class NotificationItem {
  final int id;
  final String type;
  final String kind;
  final String title;
  final String body;
  final String? link;
  final DateTime? createdAt;
  final List<NotificationActionSpec> actions;

  /// Overrides the glyph picked from [type].
  final LineIconGlyph? icon;
  bool unread;

  /// `approved` / `rejected` / `expired` once the request was dealt with
  /// (from the panel, the target's own page or the API); null while open.
  String? resolution;

  NotificationItem({
    required this.id,
    required this.type,
    required this.title,
    required this.body,
    required this.unread,
    this.kind = '',
    this.link,
    this.createdAt,
    this.actions = const [],
    this.icon,
    this.resolution,
  });

  bool get resolved => resolution != null;

  factory NotificationItem.fromJson(Map<String, dynamic> j) {
    final rawActions = j['actions'];
    final resolution = j['resolution'];
    return NotificationItem(
      id: (j['id'] as num?)?.toInt() ?? 0,
      type: (j['type'] as String?) ?? '',
      kind: (j['kind'] as String?) ?? '',
      title: (j['title'] as String?) ?? '',
      body: (j['body'] as String?) ?? '',
      link: j['link'] as String?,
      createdAt: DateTime.tryParse((j['created_at'] as String?) ?? ''),
      unread: j['read_at'] == null,
      actions: [
        if (rawActions is List)
          for (final a in rawActions.whereType<Map<String, dynamic>>())
            if (a['id'] is String && a['label'] is String)
              NotificationActionSpec(
                id: a['id'] as String,
                label: a['label'] as String,
                style: (a['style'] as String?) ?? '',
              ),
      ],
      // A resolved row always has resolved_at; resolution names the outcome.
      resolution: j['resolved_at'] == null
          ? null
          : (resolution is String && resolution.isNotEmpty
              ? resolution
              : 'resolved'),
    );
  }
}

/// Whether [n] shows its action buttons: it has some, is still open, and the
/// wallet allows acting from the panel ([panelActions]; null = not known yet,
/// so no button that could be refused).
bool notificationShowsActions(
  NotificationItem n, {
  required bool? panelActions,
}) =>
    panelActions == true && n.actions.isNotEmpty && !n.resolved;

/// Formats an absolute timestamp as the panel's relative "4 minutes ago" copy.
String relativeNotificationTime(
  AppLocalizations l10n,
  DateTime? d, {
  DateTime? now,
}) {
  if (d == null) return '';
  final diff = (now ?? DateTime.now()).difference(d.toLocal());
  if (diff.inMinutes < 1) return l10n.notifTimeNow;
  if (diff.inMinutes < 60) return l10n.notifTimeMinutes(diff.inMinutes);
  if (diff.inHours < 24) return l10n.notifTimeHours(diff.inHours);
  if (diff.inDays < 30) return l10n.notifTimeDays(diff.inDays);
  final months = diff.inDays ~/ 30;
  return months < 12
      ? l10n.notifTimeMonths(months)
      : l10n.notifTimeYears(diff.inDays ~/ 365);
}

/// Applies one live SSE event to the panel's list: [NotificationArrived]
/// prepends the row unless its id is already listed; [NotificationsRead]
/// clears the unread mark of the listed ids (or of every row). Other events
/// leave the list as is. Returns a new list; pure, so it is unit-tested.
List<NotificationItem> applyLiveNotificationEvent(
  List<NotificationItem> items,
  NotificationLiveEvent event,
) {
  switch (event) {
    case NotificationArrived():
      if (items.any((n) => n.id == event.id)) return items;
      return [NotificationItem.fromJson(event.row), ...items];
    case NotificationsRead():
      for (final n in items) {
        if (event.all || event.ids.contains(n.id)) n.unread = false;
      }
      return List.of(items);
    case NotificationsResolved():
      for (final n in items) {
        if (event.ids.contains(n.id)) {
          n.resolution ??= event.resolution;
          n.unread = false;
        }
      }
      return List.of(items);
    case NotificationStreamReconnected():
      return items;
  }
}

/// Maps a backend notification `type` to the panel's icon glyph.
LineIconGlyph notificationIcon(String type) => switch (type) {
      'approvals' => LineIconGlyph.check,
      'social' => LineIconGlyph.user,
      'runs' => LineIconGlyph.workflow,
      'security' => LineIconGlyph.alert,
      'product' => LineIconGlyph.star,
      _ => LineIconGlyph.bell,
    };

/// Shows the notifications slide-over as an [Overlay] entry: dimmed backdrop
/// (tap to close) + a fixed-width panel pinned to the right edge, matching
/// the mock's fixed-position panel (not a Material [Drawer]). The overlay sits
/// above the page, so it takes the app's theme; [inheritTheme] keeps the
/// caller's instead.
void showNotificationsPanel(
  BuildContext context, {
  NotificationSource source = const ApiNotificationSource(),
  bool inheritTheme = false,
  VoidCallback? onClosed,
}) {
  final overlay = Overlay.of(context);
  final themes = inheritTheme
      ? InheritedTheme.capture(from: context, to: overlay.context)
      : null;
  late OverlayEntry entry;
  entry = OverlayEntry(
    builder: (ctx) {
      final panel = _NotificationsOverlay(
        source: source,
        onClose: () {
          entry.remove();
          onClosed?.call();
        },
      );
      return themes?.wrap(panel) ?? panel;
    },
  );
  overlay.insert(entry);
}

class _NotificationsOverlay extends StatefulWidget {
  final NotificationSource source;
  final VoidCallback onClose;
  const _NotificationsOverlay({required this.source, required this.onClose});

  @override
  State<_NotificationsOverlay> createState() => _NotificationsOverlayState();
}

class _NotificationsOverlayState extends State<_NotificationsOverlay>
    with SingleTickerProviderStateMixin {
  List<NotificationItem>? _loaded; // null = loading
  // Cleared rows stay hidden here while the server is asked, so a reload in
  // between does not bring them back. A refusal takes them out again.
  final Set<int> _cleared = {};

  List<NotificationItem>? get _items => _cleared.isEmpty
      ? _loaded
      : _loaded?.where((n) => !_cleared.contains(n.id)).toList();
  bool _failed = false;

  // "Approve from the panel" (Settings); null until the prefs are read.
  bool? _panelActions;
  // Row id → the action id in flight for it.
  final Map<int, String> _busy = {};

  bool get _authed => widget.source.isAuthenticated;

  // Design: the panel/backdrop animate in over .2s ease (Agent Tale.dc.html
  // line 1901) — backdrop fades, panel slides in from the right edge.
  late final AnimationController _anim =
      AnimationController(vsync: this, duration: AppAnimations.medium);
  late final CurvedAnimation _curve =
      CurvedAnimation(parent: _anim, curve: Curves.ease);
  bool _closing = false;

  @override
  void initState() {
    super.initState();
    _anim.forward();
    widget.source.addListener(_onLive);
  }

  Locale? _locale;

  @override
  void didChangeDependencies() {
    super.didChangeDependencies();
    final locale = Localizations.localeOf(context);
    if (_locale == locale) return;
    _locale = locale;
    if (_authed) {
      _load();
      widget.source.push.load();
    }
  }

  /// Live SSE events while the panel is open: a new row goes on top, a read
  /// elsewhere (another tab) clears its unread mark, a resync reloads.
  void _onLive(NotificationLiveEvent event) {
    final items = _loaded;
    if (!mounted || items == null) return;
    setState(() => _loaded = applyLiveNotificationEvent(items, event));
    if (event is NotificationStreamReconnected && _authed) _load();
  }

  @override
  void dispose() {
    widget.source.removeListener(_onLive);
    _curve.dispose();
    _anim.dispose();
    super.dispose();
  }

  /// Reverse the slide, then tear down the overlay entry.
  Future<void> _close() async {
    if (_closing) return;
    _closing = true;
    await _anim.reverse();
    widget.onClose();
  }

  int _loadGeneration = 0;

  Future<void> _load() async {
    final generation = ++_loadGeneration;
    if (_failed) setState(() => _failed = false);
    final inbox = await widget.source.inbox(context.l10n);
    if (!mounted || generation != _loadGeneration) return;
    setState(() {
      // A failed reload keeps the rows already on screen.
      _failed = inbox == null && _loaded == null;
      if (inbox == null) return;
      _loaded = inbox.items;
      _panelActions = inbox.panelActions;
    });
  }

  /// Runs [action] on [n] through the action endpoint. The server re-checks
  /// ownership, the allow-list and the Settings switch; on success (or when
  /// it was already decided elsewhere) the row turns into its resolved label.
  Future<void> _act(NotificationItem n, String action) async {
    if (_busy.containsKey(n.id)) return;
    setState(() => _busy[n.id] = action);
    final out = await widget.source.act(n.id, action);
    if (!mounted) return;
    final l10n = context.l10n;
    setState(() {
      _busy.remove(n.id);
      switch (out.kind) {
        case NotificationActionOutcomeKind.done:
        case NotificationActionOutcomeKind.alreadyResolved:
          n.resolution =
              out.resolution ?? (action == 'reject' ? 'rejected' : 'approved');
          n.unread = false;
        case NotificationActionOutcomeKind.panelActionsOff:
          _panelActions = false;
        case NotificationActionOutcomeKind.failed:
          break;
      }
    });
    switch (out.kind) {
      case NotificationActionOutcomeKind.done:
        break;
      case NotificationActionOutcomeKind.alreadyResolved:
        AppSnackBar.info(context, l10n.notifActionAlreadyDecided);
      case NotificationActionOutcomeKind.panelActionsOff:
        AppSnackBar.info(context, l10n.notifActionPanelOff);
      case NotificationActionOutcomeKind.failed:
        AppSnackBar.error(context, l10n.notifActionFailed);
    }
  }

  Future<void> _markRead(NotificationItem n) async {
    if (!n.unread) return;
    setState(() => n.unread = false); // optimistic
    final ok = await widget.source.markRead(n.id);
    if (!ok && mounted) setState(() => n.unread = true);
  }

  Future<void> _markAllRead() async {
    final items = _items;
    if (items == null) return;
    final previously = items.where((n) => n.unread).toList();
    if (previously.isEmpty) return;
    setState(() {
      for (final n in previously) {
        n.unread = false;
      }
    });
    final ok = await widget.source.markAllRead();
    if (!ok && mounted) {
      setState(() {
        for (final n in previously) {
          n.unread = true;
        }
      });
    }
  }

  /// Clears [rows] at once; they come back if the server refuses. Clearing an
  /// approval only hides it: the request itself stays open.
  Future<void> _clear(
    List<NotificationItem> rows,
    Future<bool> Function() request,
  ) async {
    final ids = {for (final n in rows) n.id};
    setState(() => _cleared.addAll(ids));
    if (await request() || !mounted) return;
    setState(() => _cleared.removeAll(ids));
    AppSnackBar.error(context, context.l10n.notifClearFailed);
  }

  void _clearOne(NotificationItem n) => _clear([n], () async {
        final ok = await widget.source.dismiss(n.id);
        if (ok) unawaited(BrowserPush.instance.close(n.id, n.id));
        return ok;
      });

  /// Up to the newest row on screen: one that arrives meanwhile stays.
  void _clearAll() {
    final rows = _items;
    if (rows == null || rows.isEmpty) return;
    final through = rows.map((n) => n.id).reduce(max);
    _clear(rows, () async {
      final ok = await widget.source.dismissThrough(through);
      if (ok) unawaited(BrowserPush.instance.close(0, through));
      return ok;
    });
  }

  void _open(NotificationItem n) {
    _markRead(n);
    final link = n.link;
    if (link != null && link.startsWith('/')) {
      _close();
      context.go(link);
    }
  }

  @override
  Widget build(BuildContext context) {
    final c = context.colors;
    // Design: `width:min(380px,100%)` — full-bleed on small phones.
    final panelWidth = AppBreakpoints.dialogWidth(context, max: 380, margin: 0);
    return Stack(
      children: [
        Positioned.fill(
          child: GestureDetector(
            onTap: _close,
            child: FadeTransition(
              opacity: _curve,
              child: ColoredBox(color: AppColors.scrim.withValues(alpha: 0.45)),
            ),
          ),
        ),
        Positioned(
          top: 0,
          right: 0,
          bottom: 0,
          width: panelWidth,
          child: SlideTransition(
            position: Tween<Offset>(begin: const Offset(1, 0), end: Offset.zero)
                .animate(_curve),
            child: Material(
              color: c.elevated,
              elevation: 16,
              child: SafeArea(
                child: Column(
                  children: [
                    Container(
                      padding: const EdgeInsets.fromLTRB(
                        AppSpacing.x16,
                        AppSpacing.x16,
                        AppSpacing.x8,
                        AppSpacing.x16,
                      ),
                      decoration: BoxDecoration(
                        border: Border(bottom: BorderSide(color: c.hairline)),
                      ),
                      child: Row(
                        children: [
                          LineIcon(
                            LineIconGlyph.bell,
                            color: c.textH,
                          ),
                          const SizedBox(width: AppSpacing.x10),
                          Expanded(
                            child: Text(
                              context.l10n.notifTitle,
                              style: context.text.titleMedium!
                                  .copyWith(color: c.textH),
                            ),
                          ),
                          AppIconButton(
                            icon: LineIconGlyph.close,
                            tooltip: context.l10n.commonClose,
                            onPressed: _close,
                          ),
                        ],
                      ),
                    ),
                    if (_authed) _PushOffer(device: widget.source.push),
                    if (_authed && (_items?.isNotEmpty ?? false))
                      Container(
                        width: double.infinity,
                        padding: const EdgeInsets.fromLTRB(
                          AppSpacing.x16,
                          AppSpacing.x12,
                          AppSpacing.x16,
                          AppSpacing.x4,
                        ),
                        child: Wrap(
                          alignment: WrapAlignment.spaceBetween,
                          spacing: AppSpacing.x16,
                          runSpacing: AppSpacing.x8,
                          children: [
                            TextLinkButton(
                              label: context.l10n.notifMarkAllRead,
                              onPressed: _markAllRead,
                            ),
                            TextLinkButton(
                              label: context.l10n.notifClearAll,
                              onPressed: _clearAll,
                            ),
                          ],
                        ),
                      ),
                    Expanded(
                      child: Semantics(liveRegion: true, child: _body(context)),
                    ),
                  ],
                ),
              ),
            ),
          ),
        ),
      ],
    );
  }

  Widget _body(BuildContext context) {
    final c = context.colors;
    if (!_authed) {
      return _CenteredNote(
        icon: LineIconGlyph.wallet,
        text: context.l10n.notifConnectPrompt,
      );
    }
    if (_failed) {
      return Padding(
        padding: const EdgeInsets.all(AppSpacing.x20),
        child: ModuleStateView.inline(
          kind: ModuleStateKind.error,
          message: context.l10n.notifLoadFailed,
          actionLabel: context.l10n.commonRetry,
          onAction: _load,
        ),
      );
    }
    final items = _items;
    if (items == null) {
      return const Center(child: AppSpinner(size: AppSpinnerSize.lg));
    }
    if (items.isEmpty) {
      return _CenteredNote(
        icon: LineIconGlyph.bell,
        text: context.l10n.notifCaughtUp,
      );
    }
    return ListView.separated(
      padding: const EdgeInsets.symmetric(vertical: AppSpacing.x4),
      itemCount: items.length,
      separatorBuilder: (_, __) => Divider(height: 1, color: c.hairline),
      itemBuilder: (ctx, i) => NotificationRow(
        key: ValueKey(items[i].id),
        item: items[i],
        onClear: () => _clearOne(items[i]),
        onTap: () => _open(items[i]),
        showActions:
            notificationShowsActions(items[i], panelActions: _panelActions),
        busyAction: _busy[items[i].id],
        onAction: (action) => _act(items[i], action),
      ),
    );
  }
}

/// One panel row. Public (and router-free) so its narrow layout is
/// mount-tested at 375px. With [showActions] the row carries the server's
/// action buttons; a resolved row shows its outcome label instead.
class NotificationRow extends StatelessWidget {
  final NotificationItem item;
  final VoidCallback onTap;

  /// Null hides the row's x.
  final VoidCallback? onClear;
  final bool showActions;
  // The action id in flight, if any (that button spins, all are disabled).
  final String? busyAction;
  final ValueChanged<String>? onAction;
  const NotificationRow({
    super.key,
    required this.item,
    required this.onTap,
    this.onClear,
    this.showActions = false,
    this.busyAction,
    this.onAction,
  });

  @override
  Widget build(BuildContext context) {
    final c = context.colors;
    final accent = switch (item.type) {
      'approvals' || 'security' => c.warning,
      'runs' => c.success,
      'product' => c.gold,
      _ => c.info,
    };
    final text =
        item.body.isEmpty ? item.title : '${item.title} — ${item.body}';
    final row = ListRow(
      style: ListRowStyle.plain,
      onTap: onTap,
      crossAxisAlignment: CrossAxisAlignment.start,
      leading: Container(
        width: 30,
        height: 30,
        decoration: BoxDecoration(
          color: accent.withValues(alpha: 0.16),
          borderRadius: BorderRadius.circular(AppRadius.sm),
        ),
        child: LineIcon(
          item.icon ?? notificationIcon(item.type),
          color: accent,
          size: 15,
        ),
      ),
      trailing: Row(
        mainAxisSize: MainAxisSize.min,
        children: [
          if (item.unread)
            Container(
              width: 7,
              height: 7,
              decoration: BoxDecoration(
                color: c.primary,
                shape: BoxShape.circle,
              ),
            ),
          if (onClear != null)
            AppIconButton(
              icon: LineIconGlyph.close,
              tooltip: context.l10n.notifClear,
              onPressed: onClear,
            ),
        ],
      ),
      child: Column(
        crossAxisAlignment: CrossAxisAlignment.start,
        children: [
          Text(
            text,
            maxLines: 3,
            overflow: TextOverflow.ellipsis,
            style:
                context.text.bodyMedium!.copyWith(color: c.textH, height: 1.35),
          ),
          const SizedBox(height: AppSpacing.x4),
          Text(
            relativeNotificationTime(context.l10n, item.createdAt),
            style: context.text.labelSmall!.copyWith(color: c.textM),
          ),
          if (item.resolved) ...[
            const SizedBox(height: AppSpacing.x8),
            _ResolutionLabel(resolution: item.resolution!),
          ] else if (showActions) ...[
            const SizedBox(height: AppSpacing.x10),
            Wrap(
              spacing: AppSpacing.x8,
              runSpacing: AppSpacing.x8,
              children: [
                for (final a in item.actions) _actionButton(context, a),
              ],
            ),
          ],
        ],
      ),
    );
    // Unread items keep their faint gold wash under the shared row.
    return item.unread
        ? ColoredBox(color: c.gold.withValues(alpha: 0.07), child: row)
        : row;
  }

  Widget _actionButton(BuildContext context, NotificationActionSpec a) {
    // Known ids get localized labels; anything else shows the server label.
    final label = switch (a.id) {
      'approve' => context.l10n.notifActionApprove,
      'reject' => context.l10n.notifActionReject,
      _ => a.label,
    };
    final busy = busyAction != null;
    final onPressed = busy || onAction == null ? null : () => onAction!(a.id);
    final loading = busyAction == a.id;
    if (a.style == 'danger') {
      return DestructiveButton(
        label: label,
        onPressed: onPressed,
        isLoading: loading,
        size: AppButtonSize.compact,
      );
    }
    if (a.style == 'primary') {
      return PrimaryButton(
        label: label,
        onPressed: onPressed,
        isLoading: loading,
        size: AppButtonSize.compact,
      );
    }
    return SecondaryButton(
      label: label,
      onPressed: onPressed,
      isLoading: loading,
      size: AppButtonSize.compact,
    );
  }
}

/// "Approved" / "Rejected" / "No longer waiting" under a resolved request.
class _ResolutionLabel extends StatelessWidget {
  final String resolution;
  const _ResolutionLabel({required this.resolution});

  @override
  Widget build(BuildContext context) {
    final c = context.colors;
    final (glyph, color, text) = switch (resolution) {
      'approved' => (
          LineIconGlyph.check,
          c.success,
          context.l10n.notifResolvedApproved
        ),
      'rejected' => (
          LineIconGlyph.close,
          c.primaryText,
          context.l10n.notifResolvedRejected
        ),
      _ => (LineIconGlyph.clock, c.textM, context.l10n.notifResolvedExpired),
    };
    return Semantics(
      label: text,
      excludeSemantics: true,
      child: Row(
        mainAxisSize: MainAxisSize.min,
        children: [
          LineIcon(glyph, color: color, size: 14),
          const SizedBox(width: AppSpacing.x6),
          Text(
            text,
            style: context.text.labelMedium!
                .copyWith(color: color, fontWeight: FontWeight.w600),
          ),
        ],
      ),
    );
  }
}

/// One line while system notifications are off on this browser. The browser's
/// permission question appears only after the button is pressed.
class _PushOffer extends StatefulWidget {
  const _PushOffer({required this.device});
  final PushDevice device;

  @override
  State<_PushOffer> createState() => _PushOfferState();
}

class _PushOfferState extends State<_PushOffer> {
  bool _asked = false;

  @override
  Widget build(BuildContext context) {
    final l = context.l10n;
    return ListenableBuilder(
      listenable: widget.device,
      builder: (context, _) {
        final device = widget.device;
        final off = device.state == PushDeviceState.off;
        // "Blocked" is only worth saying to someone who just tried.
        final blocked = _asked && device.state == PushDeviceState.blocked;
        if (!off && !blocked) return const SizedBox.shrink();
        return Container(
          padding: const EdgeInsets.symmetric(
            horizontal: AppSpacing.x16,
            vertical: AppSpacing.x10,
          ),
          decoration: BoxDecoration(
            border: Border(bottom: BorderSide(color: context.colors.hairline)),
          ),
          child: Row(
            children: [
              Expanded(
                child: Text(
                  blocked
                      ? l.settingsPushDescBlocked
                      : device.failed
                          ? l.settingsPushFailed
                          : l.notifPushOffer,
                  style: context.type.small,
                ),
              ),
              if (off) ...[
                const SizedBox(width: AppSpacing.x12),
                SecondaryButton(
                  label: l.settingsPushEnable,
                  size: AppButtonSize.compact,
                  isLoading: device.busy,
                  onPressed: device.busy
                      ? null
                      : () {
                          _asked = true;
                          device.enable(l.localeName);
                        },
                ),
              ],
            ],
          ),
        );
      },
    );
  }
}

class _CenteredNote extends StatelessWidget {
  final LineIconGlyph icon;
  final String text;
  const _CenteredNote({required this.icon, required this.text});

  @override
  Widget build(BuildContext context) {
    final c = context.colors;
    return Center(
      child: Padding(
        padding: const EdgeInsets.all(AppSpacing.x24),
        child: Column(
          mainAxisSize: MainAxisSize.min,
          children: [
            LineIcon(icon, color: c.textM, size: 28),
            const SizedBox(height: AppSpacing.x10),
            Text(
              text,
              textAlign: TextAlign.center,
              style: context.text.bodyMedium!.copyWith(color: c.textM),
            ),
          ],
        ),
      ),
    );
  }
}
