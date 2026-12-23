// The node's own notifications (GET /api/v1/notifications) behind the shared
// bell and panel. Rows carry ids and states only; the words and the page each
// one opens are decided here.
import 'dart:async';

import 'package:agent_tale_core/agent_tale_core.dart';

import '../../model/node/node_models.dart';
import '../../view/widget/node/node_role_labels.dart' show shortAddress;
import 'node_api.dart';
import 'node_event_stream.dart';
import 'node_session.dart';

class NodeNotificationSource extends NotificationSource {
  NodeNotificationSource({
    required this.session,
    required this.events,
    required this.turkish,
    this.routePrefix = '',
    this.debounce = AppAnimations.inputDebounce,
  });

  final NodeSession session;
  final NodeEventStream events;

  /// Read at load time, so a language change needs no new source.
  final bool Function() turkish;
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
  Future<NotificationInbox?> inbox() async {
    final res = await session.api.send<List<NotificationItem>>(
      'GET',
      _path,
      query: const {'limit': '30'},
      parse: (j) => [
        for (final row in NodeApi.list(j, 'notifications'))
          nodeNotificationItem(
            row,
            turkish: turkish(),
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

/// One API row as a panel row: `{id, kind, event, created_at, refs, read}`.
NotificationItem nodeNotificationItem(
  Map<String, dynamic> j, {
  required bool turkish,
  required Set<NodeRole> roles,
  String routePrefix = '',
}) {
  String t(String tr, String en) => turkish ? tr : en;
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
        t('Bir rapor onayını bekliyor', 'A report awaits your approval'),
        t('İmzalamak için aç.', 'Open it to sign.'),
        page('/approvals', report),
      ),
    'run_failed' => (
        'security',
        alert,
        t('Çalıştırma başarısız', 'Run failed'),
        '',
        page('/runs', report),
      ),
    'delivery_failed' => event == 'DELIVERY_BLOCKED'
        ? (
            'security',
            alert,
            t('Teslimat durduruldu', 'Delivery stopped'),
            t(
              'Rapor içeriği onaylanan özetle uyuşmuyor.',
              'The report no longer matches its approved hash.',
            ),
            '/delivery?tab=outbox',
          )
        : (
            'security',
            alert,
            t('Teslim edilemedi', 'Not delivered'),
            t(
              'Karşı düğüme ulaşılamadı. Yeniden denenebilir.',
              'The peer node could not be reached. It can be retried.',
            ),
            '/delivery?tab=outbox&status=dead',
          ),
    'inbound_received' => switch (status) {
        'disputed' => (
            'security',
            alert,
            t('Gelen rapora itiraz edildi', 'Received report disputed'),
            t(
              'İçerik zincirdeki özetle aynı değil.',
              'The content does not match the hash on chain.',
            ),
            page('/delivery/inbound', report),
          ),
        'verified_with_violations' => (
            'approvals',
            alert,
            t('Gelen raporda ihlal var', 'Received report has violations'),
            t('Şemaya uymayan alanlar var.', 'Some fields break the schema.'),
            page('/delivery/inbound', report),
          ),
        'verified' => (
            'runs',
            ok,
            t('Yeni rapor doğrulandı', 'New report verified'),
            who,
            page('/delivery/inbound', report),
          ),
        _ => (
            'social',
            LineIconGlyph.mailCheck,
            t('Yeni rapor geldi', 'New report received'),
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
          'waiting_approval' => t(
              'Bir iş onayını bekliyor',
              'A job awaits your approval',
            ),
          'completed' => t('Uzak iş tamamlandı', 'Remote job completed'),
          'rejected' => t('Uzak iş reddedildi', 'Remote job rejected'),
          'expired' => t('Uzak işin süresi doldu', 'Remote job expired'),
          _ => t('İş başarısız', 'Job failed'),
        },
        who,
        status == 'waiting_approval' && operates
            ? '/links-jobs?tab=inbox'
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
          'AGREEMENT_RECEIVED' => t(
              'Yeni anlaşma önerisi',
              'New agreement proposal',
            ),
          'AGREEMENT_ACTIVATED' => t(
              'Anlaşma yürürlüğe girdi',
              'Agreement is active',
            ),
          'AGREEMENT_REJECTED' => t(
              'Anlaşma reddedildi',
              'Agreement rejected',
            ),
          'AGREEMENT_CANCELLED' => t(
              'Anlaşma iptal edildi',
              'Agreement cancelled',
            ),
          'AGREEMENT_EXPIRED' => t(
              'Anlaşmanın süresi doldu',
              'Agreement expired',
            ),
          'AGREEMENT_SUSPENDED' => t(
              'Anlaşma askıya alındı',
              'Agreement suspended',
            ),
          'AGREEMENT_TERMS_MISMATCH' => t(
              'Anlaşma şartları uyuşmuyor',
              'Agreement terms do not match',
            ),
          'AGREEMENT_CHANGE_REQUESTED' => t(
              'Anlaşmada değişiklik istendi',
              'Agreement change requested',
            ),
          'AGREEMENT_WITHDRAWN' => t(
              'Anlaşma önerisi geri çekildi',
              'Agreement proposal withdrawn',
            ),
          'AGREEMENT_CANCEL_REQUESTED' => t(
              'Anlaşmanın iptali istendi',
              'Agreement cancellation requested',
            ),
          _ => t('Anlaşma güncellendi', 'Agreement updated'),
        },
        who,
        page('/agreements', agreement),
      ),
    'peer' => (
        event == 'PEER_PAIR_REQUESTED' ? 'approvals' : 'social',
        LineIconGlyph.guilds,
        switch (event) {
          'PEER_PAIR_REQUESTED' => t(
              'Yeni eşleşme isteği',
              'New pairing request',
            ),
          'PEER_PAIRED' => t('Eşleşme tamamlandı', 'Pairing complete'),
          'PEER_REJECTED' => t('Eşleşme reddedildi', 'Pairing rejected'),
          'PEER_REVOKED' => t('Eşleşme kaldırıldı', 'Pairing removed'),
          'PEER_PAIR_EXPIRED' => t(
              'Eşleşme isteğinin süresi doldu',
              'Pairing request expired',
            ),
          _ => t('Eşleşme güncellendi', 'Pairing updated'),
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
          'LINK_PROPOSED' => t(
              'Yeni araç bağlantısı önerisi',
              'New tool link proposal',
            ),
          'LINK_COUNTERED' => t(
              'Araç bağlantısına karşı öneri',
              'Counter-offer on a tool link',
            ),
          'LINK_ACTIVATED' => t(
              'Araç bağlantısı açıldı',
              'Tool link is active',
            ),
          'LINK_REJECTED' => t(
              'Araç bağlantısı reddedildi',
              'Tool link rejected',
            ),
          'LINK_REVOKED' => t(
              'Araç bağlantısı kaldırıldı',
              'Tool link removed',
            ),
          _ => t('Araç bağlantısı güncellendi', 'Tool link updated'),
        },
        who,
        '/tools?tab=links',
      ),
    'health' => (
        'security',
        alert,
        t('Düğüm sağlığı bozuldu', 'Node health problem'),
        switch (ref(const ['component'])) {
          'llm' =>
            t('Dil modeli yanıt vermiyor.', 'The model is not responding.'),
          'rpc' =>
            t('Zincir bağlantısı sorunlu.', 'The chain RPC has a problem.'),
          'audit' => t(
              'Denetim kaydı bütünlük kontrolünden geçmedi.',
              'The audit log failed its integrity check.',
            ),
          'db' => t('Veritabanı yanıt vermiyor.', 'The database is down.'),
          'peers' => t(
              'Eş düğümlere ulaşılamıyor.',
              'Peer nodes cannot be reached.',
            ),
          'chain_worker' => t(
              'Zincir işlemleri gönderilemiyor.',
              'Chain transactions are not being sent.',
            ),
          'listener_lag' => t(
              'Zincir olayları geriden geliyor.',
              'Chain events are lagging behind.',
            ),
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
