// The node's own notifications (GET /api/v1/notifications) behind the shared
// bell and panel. Rows carry ids and states only; the words and the page each
// one opens are decided here.
import 'dart:async';

import 'package:agent_tale_core/agent_tale_core.dart';

import '../../model/node/node_models.dart';
import '../../view/widget/node/shell/node_role_labels.dart' show shortAddress;
import 'node_api.dart';
import 'node_event_stream.dart';
import 'node_session.dart';

class NodeNotificationSource extends NotificationSource {
  NodeNotificationSource({
    required this.session,
    required this.events,
    this.routePrefix = '',
    this.debounce = AppAnimations.inputDebounce,
  });

  final NodeSession session;
  final NodeEventStream events;

  final String routePrefix;
  final Duration debounce;

  final _live = <NotificationLiveCallback, List<StreamSubscription<void>>>{};
  final _timers = <NotificationLiveCallback, Timer>{};

  static const _path = '/api/v1/notifications';

  @override
  bool get isAuthenticated => session.signedIn;

  @override
  Future<int?> unreadCount() async {
    final res = await session.api.send<int>(
      'GET',
      '$_path/unread-count',
      parse: (j) => (NodeApi.map(j)['unread'] as num?)?.toInt() ?? 0,
    );
    return res.ok ? res.data : null;
  }

  @override
  Future<NotificationInbox?> inbox(AppLocalizations l) async {
    final res = await session.api.send<List<NotificationItem>>(
      'GET',
      _path,
      query: const {'limit': '30'},
      parse: (j) => [
        for (final row in NodeApi.list(j, 'notifications'))
          nodeNotificationItem(
            row,
            l: l,
            routePrefix: routePrefix,
            roles: session.roles,
          ),
      ],
    );
    // Decisions need the wallet's signature, so none is made in the panel.
    return res.ok ? (items: res.data!, panelActions: false) : null;
  }

  Future<bool> _post(String path) async =>
      (await session.api.send<Object?>('POST', path, body: const {})).ok;

  @override
  Future<bool> markRead(int id) => _post('$_path/$id/read');

  @override
  Future<bool> markAllRead() => _post('$_path/read-all');

  @override
  Future<bool> dismiss(int id) async =>
      (await session.api.send<Object?>('DELETE', '$_path/$id')).ok;

  @override
  Future<bool> dismissThrough(int through) async =>
      (await session.api.send<Object?>(
        'DELETE',
        _path,
        query: {'through': '$through'},
      ))
          .ok;

  @override
  PushDevice get push => session.push;

  // The stream names what changed, not the notification row, so any event is
  // a cue to refetch.
  @override
  void addListener(NotificationLiveCallback listener) {
    void cue(Object? _) {
      _timers[listener]?.cancel();
      _timers[listener] = Timer(
        debounce,
        () => listener(const NotificationStreamReconnected()),
      );
    }

    removeListener(listener);
    _live[listener] = [
      events.events.listen(cue),
      events.reconnected.listen(cue),
    ];
  }

  @override
  void removeListener(NotificationLiveCallback listener) {
    _timers.remove(listener)?.cancel();
    for (final sub in _live.remove(listener) ?? const []) {
      sub.cancel();
    }
  }
}

/// The node stores this browser's push subscription and sends to it itself.
class NodePushBackend extends PushBackend {
  const NodePushBackend(this.api);
  final NodeApi api;

  static const _path = '/api/v1/notifications/push';

  @override
  Future<String?> key() async {
    final res = await api.send<String>(
      'GET',
      _path,
      parse: (j) => '${NodeApi.map(j)['public_key'] ?? ''}',
    );
    return res.data;
  }

  @override
  Future<bool> stored(String endpoint) async {
    final res = await api.send<bool>(
      'POST',
      '$_path/subscriptions/status',
      body: {'endpoint': endpoint},
      parse: (j) => NodeApi.map(j)['subscribed'] == true,
    );
    return res.data ?? false;
  }

  @override
  Future<bool> save(Map<String, dynamic> subscription, String lang) async =>
      (await api.send<Object?>(
        'POST',
        '$_path/subscriptions',
        body: {...subscription, 'lang': lang},
      ))
          .ok;

  @override
  Future<bool> remove(String endpoint) async => (await api.send<Object?>(
        'DELETE',
        '$_path/subscriptions',
        body: {'endpoint': endpoint},
      ))
          .ok;
}

/// One API row as a panel row: `{id, kind, event, created_at, refs, read}`.
NotificationItem nodeNotificationItem(
  Map<String, dynamic> j, {
  required AppLocalizations l,
  required Set<NodeRole> roles,
  String routePrefix = '',
}) {
  final kind = '${j['kind'] ?? ''}';
  final event = '${j['event'] ?? ''}';
  final refs = NodeApi.map(j['refs'] ?? const <String, dynamic>{});
  String ref(List<String> keys) {
    for (final key in keys) {
      final value = '${refs[key] ?? ''}';
      if (value.isNotEmpty) return value;
    }
    return '';
  }

  final peer = ref(const ['peer', 'peer_wallet', 'from']);
  final who = peer.isEmpty ? '' : shortAddress(peer);
  final report = ref(const ['report_uid', 'report_id']);
  final agreement = ref(const ['agreement', 'agreement_id']);
  final status = ref(const ['status']);
  String page(String base, String id) =>
      id.isEmpty ? base : '$base/${Uri.encodeComponent(id)}';

  const ok = LineIconGlyph.checkCircle;
  const alert = LineIconGlyph.alertCircle;
  final operates =
      roles.contains(NodeRole.operator) || roles.contains(NodeRole.officer);

  final (type, icon, title, body, link) = switch (kind) {
    'report_pending' => (
        'approvals',
        LineIconGlyph.verified,
        event == 'APPROVAL_REMINDER'
            ? l.embassyNotificationsReportStillWaiting
            : l.embassyNotificationsAReportAwaitsYourApproval,
        l.embassyNotificationsOpenItToSign,
        page('/approvals', report),
      ),
    'run_failed' => (
        'security',
        alert,
        l.embassyRunLiveEventFailed,
        '',
        page('/runs', report),
      ),
    'delivery_failed' => event == 'DELIVERY_BLOCKED'
        ? (
            'security',
            alert,
            l.embassyNotificationsDeliveryStopped,
            l.embassyNotificationsHashMismatch,
            '/delivery?tab=outbox',
          )
        : (
            'security',
            alert,
            l.embassyNotificationsNotDelivered,
            l.embassyNotificationsPeerUnavailable,
            '/delivery?tab=outbox&status=dead',
          ),
    'inbound_received' => switch (status) {
        'disputed' => (
            'security',
            alert,
            l.embassyNotificationsReceivedReportDisputed,
            l.embassyNotificationsTheContentDoesNotMatchTheHashOnChain,
            page('/delivery/inbound', report),
          ),
        'verified_with_violations' => (
            'approvals',
            alert,
            l.embassyNotificationsReceivedReportHasViolations,
            l.embassyNotificationsSomeFieldsBreakTheSchema,
            page('/delivery/inbound', report),
          ),
        'verified' => (
            'runs',
            ok,
            l.embassyNotificationsNewReportVerified,
            who,
            page('/delivery/inbound', report),
          ),
        _ => (
            'social',
            LineIconGlyph.mailCheck,
            l.embassyNotificationsNewReportReceived,
            who,
            page('/delivery/inbound', report),
          ),
      },
    'job' => (
        switch (status) {
          'waiting_approval' => 'approvals',
          'completed' => 'runs',
          _ => 'security',
        },
        status == 'completed'
            ? ok
            : status == 'waiting_approval'
                ? LineIconGlyph.verified
                : alert,
        switch (status) {
          'waiting_approval' => l.embassyNotificationsAJobAwaitsYourApproval,
          'completed' => l.embassyNotificationsRemoteJobCompleted,
          'rejected' => l.embassyNotificationsRemoteJobRejected,
          'expired' => l.embassyNotificationsRemoteJobExpired,
          _ => l.embassyNotificationsJobFailed,
        },
        who,
        status == 'waiting_approval' && operates
            ? '/approvals?tab=jobs'
            : '/jobs',
      ),
    'agreement' => (
        event == 'AGREEMENT_ACTIVATED'
            ? 'runs'
            : event == 'AGREEMENT_RECEIVED'
                ? 'approvals'
                : 'social',
        event == 'AGREEMENT_ACTIVATED' ? ok : LineIconGlyph.receipt,
        switch (event) {
          'AGREEMENT_RECEIVED' => l.embassyNotificationsNewAgreementProposal,
          'AGREEMENT_ACTIVATED' => l.embassyNotificationsAgreementIsActive,
          'AGREEMENT_REJECTED' => l.embassyEventAgreementRejected,
          'AGREEMENT_CANCELLED' => l.embassyEventAgreementCancelled,
          'AGREEMENT_EXPIRED' => l.embassyEventAgreementExpired,
          'AGREEMENT_SUSPENDED' => l.embassyEventAgreementSuspended,
          'AGREEMENT_RESUMED' => l.embassyEventAgreementResumed,
          'AGREEMENT_TERMS_MISMATCH' =>
            l.embassyNotificationsAgreementTermsDoNotMatch,
          'AGREEMENT_CHANGE_REQUESTED' =>
            l.embassyNotificationsAgreementChangeRequested,
          'AGREEMENT_WITHDRAWN' => l.embassyEventAgreementWithdrawn,
          'AGREEMENT_CANCEL_REQUESTED' =>
            l.embassyNotificationsAgreementCancellationRequested,
          _ => l.embassyNotificationsAgreementUpdated,
        },
        who,
        page('/agreements', agreement),
      ),
    'peer' => (
        event == 'PEER_PAIR_REQUESTED' ? 'approvals' : 'social',
        LineIconGlyph.guilds,
        switch (event) {
          'PEER_PAIR_REQUESTED' => l.embassyNotificationsNewPairingRequest,
          'PEER_PAIRED' => l.embassyNotificationsPairingComplete,
          'PEER_REJECTED' => l.embassyNotificationsPairingRejected,
          'PEER_REVOKED' => l.embassyNotificationsPairingRemoved,
          'PEER_PAIR_EXPIRED' => l.embassyNotificationsPairingRequestExpired,
          _ => l.embassyNotificationsPairingUpdated,
        },
        who,
        '/agreements?tab=partners',
      ),
    'link' => (
        event == 'LINK_PROPOSED' || event == 'LINK_COUNTERED'
            ? 'approvals'
            : 'social',
        LineIconGlyph.wrench,
        switch (event) {
          'LINK_PROPOSED' => l.embassyNotificationsNewToolLinkProposal,
          'LINK_COUNTERED' => l.embassyNotificationsCounterOfferOnAToolLink,
          'LINK_ACTIVATED' => l.embassyNotificationsToolLinkIsActive,
          'LINK_REJECTED' => l.embassyNotificationsToolLinkRejected,
          'LINK_REVOKED' => l.embassyNotificationsToolLinkRemoved,
          _ => l.embassyNotificationsToolLinkUpdated,
        },
        who,
        '/tools?tab=links',
      ),
    'health' => (
        'security',
        alert,
        l.embassyNotificationsNodeHealthProblem,
        switch (ref(const ['component'])) {
          'llm' => l.embassyNotificationsTheModelIsNotResponding,
          'rpc' => l.embassyNotificationsTheChainRPCHasAProblem,
          'audit' => l.embassyNotificationsTheAuditLogFailedItsIntegrityCheck,
          'db' => l.embassyNotificationsTheDatabaseIsDown,
          'peers' => l.embassyNotificationsPeerNodesCannotBeReached,
          'chain_worker' =>
            l.embassyNotificationsChainTransactionsAreNotBeingSent,
          'listener_lag' => l.embassyNotificationsChainEventsAreLaggingBehind,
          final other => other,
        },
        roles.contains(NodeRole.owner) || roles.contains(NodeRole.operator)
            ? '/dashboard'
            : '/audit',
      ),
    _ => ('', LineIconGlyph.bell, event, '', '/audit'),
  };
  return NotificationItem(
    id: (j['id'] as num?)?.toInt() ?? 0,
    type: type,
    kind: kind,
    icon: icon,
    title: title,
    body: body,
    link: '$routePrefix$link',
    unread: j['read'] != true,
    createdAt: j['created_at'] is num
        ? DateTime.fromMillisecondsSinceEpoch((j['created_at'] as num).toInt())
        : null,
  );
}
