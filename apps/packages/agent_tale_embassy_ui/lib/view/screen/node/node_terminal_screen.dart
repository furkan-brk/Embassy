import 'dart:async';

import 'package:agent_tale_core/agent_tale_core.dart';
import 'package:flutter/material.dart';
import 'package:flutter/services.dart';

import '../../../model/node/node_models.dart';
import '../../../service/node/node_api.dart';
import '../../../service/node/node_api_delivery.dart';
import '../../../service/node/node_api_ops.dart';
import '../../../service/node/node_api_runs.dart';
import '../../../service/node/node_api_settings.dart';
import '../../../service/node/node_event_stream.dart';
import '../../../service/node/node_session.dart';
import '../../widget/node/embassy_error_note.dart';
import '../../widget/node/node_audit_list.dart';
import '../../widget/node/node_design.dart';
import '../../widget/node/node_health_list.dart';
import '../../widget/node/node_link_terms.dart';
import '../../widget/node/node_live_status.dart';
import '../../widget/node/node_role_labels.dart';
import '../../widget/node/node_scope.dart';

// No user-supplied path, credentials or query can enter a node base URL.
Set<String> terminalOrigins(String input) {
  final result = <String>{};
  for (final value in input.split(',')) {
    final uri = Uri.tryParse(value.trim());
    if (uri != null &&
        uri.scheme == 'https' &&
        uri.host.isNotEmpty &&
        uri.userInfo.isEmpty &&
        !uri.hasQuery &&
        !uri.hasFragment &&
        (uri.path.isEmpty || uri.path == '/')) {
      result.add(uri.origin);
    }
  }
  return result;
}

class NodeTerminalScreen extends StatefulWidget {
  const NodeTerminalScreen({super.key});
  @override
  State<NodeTerminalScreen> createState() => _Terminal();
}

class _Terminal extends State<NodeTerminalScreen> {
  final sessions = <NodeSession, NodeEventStream>{};
  final subscriptions = <StreamSubscription<NodeEvent>>[];
  final lines = <NodeSession, List<String>>{};
  final health = <NodeSession, NodeHealthState>{};
  final names = <NodeSession, String>{};
  late NodeSession active;
  NodeError? error;
  bool working = false;
  @override
  void didChangeDependencies() {
    super.didChangeDependencies();
    final scope = NodeScope.of(context);
    if (sessions.isNotEmpty) return;
    active = scope.session;
    _attach(active, scope.events);
    const origins = String.fromEnvironment('EMBASSY_NODE_ORIGINS');
    for (final url in terminalOrigins(origins)) {
      if (url == scope.session.api.baseUrl.replaceFirst(RegExp(r'/+$'), '')) {
        continue;
      }
      final api = NodeApi(baseUrl: url, language: scope.session.api.language);
      final session = NodeSession(api: api, wallet: scope.session.wallet);
      final stream = NodeEventStream(api: api);
      session.addListener(() {
        if (!mounted) return;
        if (session.signedIn) {
          stream.start();
        } else {
          stream.stop(clearCursor: true);
          health.remove(session);
          lines[session]?.clear();
        }
        setState(() {});
      });
      _attach(session, stream);
    }
  }

  /// The organisation's name, or the address until the node has told it.
  String _name(NodeSession s) => names[s] ?? s.api.baseUrl;

  void _attach(NodeSession s, NodeEventStream events) {
    sessions[s] = events;
    lines[s] = [];
    if (s.signedIn) _refresh(s);
    subscriptions.add(
      events.events.listen((event) {
        if (!mounted || !s.signedIn) return;
        if (event.type == 'health.alert') _refresh(s);
        if (RegExp(r'^[a-zA-Z0-9._-]{1,64}$').hasMatch(event.type)) {
          _log(s, nodeEventLabel(context, event));
        }
      }),
    );
  }

  void _log(NodeSession s, String text) {
    final history = lines[s]!;
    setState(() {
      final now = DateTime.now().toIso8601String().substring(11, 19);
      history.insert(0, '$now  $text');
      if (history.length > 100) history.removeLast();
    });
  }

  Future<void> _refresh(NodeSession s) async {
    final result = await s.api.health();
    if (!mounted || !s.signedIn) return;
    setState(() => health[s] = result.data?.status ?? NodeHealthState.unknown);
    if (names.containsKey(s)) return;
    final self = await s.api.nodeIdentity();
    final name = self.data?.displayName ?? '';
    if (mounted && name.isNotEmpty) setState(() => names[s] = name);
  }

  Future<void> _connect(NodeSession s) async {
    NodeScope.of(context).terminalTarget?.value = (s, sessions[s]!);
    setState(() {
      active = s;
      error = null;
    });
    final err = await s.signIn();
    if (!mounted) return;
    if (active == s) setState(() => error = err);
    if (s.signedIn) _refresh(s);
  }

  Future<void> _action(bool retry) async {
    final s = active;
    final String label = retry
        ? embassyText(context, 'Teslimatı yeniden dene', 'Retry delivery')
        : embassyText(context, 'Atamayı çalıştır', 'Run assignment');
    setState(() => working = true);
    try {
      final available = <String, String>{};
      var executionEnabled = true;
      if (retry) {
        final r = await s.api.outbox();
        if (!mounted || active != s) return;
        if (!r.ok) {
          setState(() => error = r.error);
          return;
        }
        for (final entry in r.data!) {
          if (entry.status == 'dead') {
            available[entry.envelopeId] = entry.peerWallet.isEmpty
                ? entry.reportId
                : '${entry.envelopeId} · ${entry.peerWallet}';
          }
        }
      } else {
        final r = await s.api.assignments();
        if (!mounted || active != s) return;
        if (!r.ok) {
          setState(() => error = r.error);
          return;
        }
        executionEnabled = r.data!.executionEnabled;
        for (final item in r.data!.items) {
          if (item['enabled'] == true) {
            available['${item['id']}'] =
                '${item['agent_title']} · #${item['id']}';
          }
        }
      }
      if (!mounted || !s.signedIn || active != s) return;
      final emptyMessage = retry
          ? embassyText(
              context,
              'Yeniden denenecek başarısız teslimat yok.',
              'No failed deliveries to retry.',
            )
          : embassyText(
              context,
              'Çalıştırılacak etkin atama yok.',
              'No active assignments to run.',
            );
      final id = await showNodeModalDialog<String>(
        context,
        title: label,
        subtitle: _name(s),
        maxWidth: 540,
        actionsBuilder: (ctx) => [
          SecondaryButton(
            label: ctx.l10n.commonClose,
            size: AppButtonSize.compact,
            onPressed: () => Navigator.of(ctx).pop(),
          ),
        ],
        builder: (ctx) => Column(
          mainAxisSize: MainAxisSize.min,
          crossAxisAlignment: CrossAxisAlignment.stretch,
          children: [
            if (!executionEnabled)
              InlineNote(ctx.l10n.embassyRunDisabled)
            else if (available.isEmpty)
              InlineNote(emptyMessage)
            else
              for (final item in available.entries)
                ListRow(
                  title: item.value,
                  trailing: const LineIcon(
                    LineIconGlyph.chevronRight,
                    size: 16,
                  ),
                  onTap: () => Navigator.of(ctx).pop(item.key),
                ),
          ],
        ),
      );
      if (!mounted || id == null || active != s || !s.signedIn) return;
      final ok = await ConfirmDialog.show(
        context,
        title: label,
        message: '${_name(s)} · ${available[id]}',
        confirmLabel: label,
      );
      if (!mounted || ok != true || active != s || !s.signedIn) return;
      final err = retry
          ? (await s.api.retryOutbox(id)).error
          : (await s.api.triggerAssignment(int.parse(id))).error;
      if (!mounted || active != s || !s.signedIn) return;
      setState(() => error = err);
      if (err == null) _log(s, label);
    } finally {
      if (mounted) setState(() => working = false);
    }
  }

  Future<void> _verify() async {
    final s = active;
    final label =
        embassyText(context, 'Denetim zincirini doğrula', 'Verify audit chain');
    final ok = await ConfirmDialog.show(
      context,
      title: label,
      message: _name(s),
      confirmLabel: label,
    );
    if (!mounted || ok != true || active != s || !s.signedIn) return;
    setState(() => working = true);
    final res = await s.api.verifyAudit();
    if (!mounted) return;
    setState(() {
      working = false;
      if (active == s && s.signedIn) error = res.error;
    });
    if (s.signedIn && res.data != null) {
      final l = context.l10n;
      final r = res.data!;
      _log(
        s,
        r.valid
            ? l.embassyAuditVerifyOk(r.checkedCount)
            : r.firstBrokenIdx == null
                ? l.embassyAuditVerifyFailedGeneric(r.checkedCount)
                : l.embassyAuditVerifyBroken(
                    r.firstBrokenIdx!,
                    r.checkedCount,
                  ),
      );
    }
  }

  @override
  void dispose() {
    for (final sub in subscriptions) {
      sub.cancel();
    }
    for (final s in sessions.keys.skip(1)) {
      sessions[s]!.dispose();
      s.dispose();
      s.api.close();
    }
    super.dispose();
  }

  @override
  Widget build(BuildContext context) {
    String t(String tr, String en) => embassyText(context, tr, en);
    final l = context.l10n;
    return ModulePage(
      child: Column(
        crossAxisAlignment: CrossAxisAlignment.stretch,
        children: [
          ModulePageHeader(
            eyebrow: l.embassyNodeAppTitle,
            title: t('Çoklu düğüm terminali', 'Multi-node terminal'),
            subtitle: t(
              'İşlemler yalnız seçilen düğümde çalışır.',
              'Actions apply to the selected node only.',
            ),
          ),
          if (error != null) EmbassyErrorNote(error!),
          for (final s in sessions.keys)
            ListRow(
              adaptiveTrailing: true,
              title: _name(s),
              subtitle: s.signedIn
                  ? [
                      nodeHealthLabel(l, health[s]),
                      nodeRolesLabel(context, s.roles),
                      if (names.containsKey(s)) s.api.baseUrl,
                    ].join(' · ')
                  : l.embassyNodeLoginTitle,
              trailing: Wrap(
                crossAxisAlignment: WrapCrossAlignment.center,
                children: [
                  if (s.signedIn)
                    NodeLiveStatus(stream: sessions[s]!, hideWhenLive: true),
                  if (s == active)
                    LineIcon(
                      LineIconGlyph.checkCircle,
                      color: context.colors.primary,
                    ),
                  if (!s.signedIn)
                    TextLinkButton(
                      label: l.embassyNodeLoginTitle,
                      onPressed: s.busy ? null : () => _connect(s),
                    ),
                  if (s.signedIn && s != sessions.keys.first)
                    TextLinkButton(
                      label: l.embassyNodeSignOut,
                      onPressed: s.signOut,
                    ),
                ],
              ),
              onTap: () => setState(() {
                NodeScope.of(context).terminalTarget?.value = (s, sessions[s]!);
                active = s;
                error = null;
              }),
            ),
          const Gap(AppSpacing.x16),
          NodePanel(
            child: Column(
              crossAxisAlignment: CrossAxisAlignment.start,
              children: [
                SelectableText(_name(active), style: context.type.h3),
                Wrap(
                  spacing: AppSpacing.x12,
                  children: [
                    AppIconButton(
                      tooltip: t('Adresi kopyala', 'Copy address'),
                      icon: LineIconGlyph.copy,
                      onPressed: () => Clipboard.setData(
                        ClipboardData(text: active.api.baseUrl),
                      ),
                    ),
                    if (active.signedIn) ...[
                      TextLinkButton(
                        label: l.embassyAppRefresh,
                        onPressed: () => _refresh(active),
                      ),
                      if (active.roles.contains(NodeRole.operator)) ...[
                        TextLinkButton(
                          label: t('Teslimatı yeniden dene', 'Retry delivery'),
                          onPressed: working ? null : () => _action(true),
                        ),
                        TextLinkButton(
                          label: t('Atamayı çalıştır', 'Run assignment'),
                          onPressed: working ? null : () => _action(false),
                        ),
                      ],
                      if (active.roles.any((r) => r != NodeRole.officer))
                        TextLinkButton(
                          label: t('Denetimi doğrula', 'Verify audit'),
                          onPressed: working ? null : _verify,
                        ),
                    ],
                  ],
                ),
                for (final s in sessions.keys)
                  if (s.signedIn) ...[
                    const Divider(),
                    Text(_name(s), style: context.type.label),
                    if (lines[s]!.isEmpty)
                      Text(
                        t('Olay bekleniyor', 'Waiting for events'),
                        style: context.type.small,
                      ),
                    for (final text in lines[s]!.take(12))
                      SelectableText(
                        text,
                        style: context.type.small,
                      ),
                  ],
              ],
            ),
          ),
        ],
      ),
    );
  }
}
