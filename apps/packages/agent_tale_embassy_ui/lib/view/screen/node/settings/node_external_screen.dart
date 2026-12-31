import 'dart:convert';

import 'package:agent_tale_core/agent_tale_core.dart';
import 'package:flutter/material.dart';

import '../../../../model/node/node_models.dart';
import '../../../../service/node/node_api.dart';
import '../../../widget/node/dungeon_master/node_chat_actions.dart';
import '../../../widget/node/shell/node_scope.dart';

class NodeExternalScreen extends StatefulWidget {
  const NodeExternalScreen({
    super.key,
    required this.id,
    required this.mode,
    required this.code,
  });
  final String id, mode, code;

  @override
  State<NodeExternalScreen> createState() => _ExternalState();
}

class _ExternalState extends State<NodeExternalScreen> {
  final selected = <String>{};
  Map<String, dynamic>? data;
  bool busy = false;
  String error = '', result = '', code = '';
  String? address;
  String tr(String turkish, String english) =>
      Localizations.localeOf(context).languageCode == 'tr' ? turkish : english;

  @override
  void didChangeDependencies() {
    super.didChangeDependencies();
    final wallet = NodeScope.of(context).session.address;
    if (address != wallet) {
      address = wallet;
      data = null;
      code = widget.code;
      selected.clear();
      WidgetsBinding.instance.addPostFrameCallback((_) {
        if (mounted) load();
      });
    }
  }

  Future<Map<String, dynamic>> call(
    String op, [
    Map<String, dynamic> fields = const {},
  ]) async {
    final session = NodeScope.of(context).session;
    if (!session.signedIn || session.address != address) {
      throw const FormatException();
    }
    final reply = await session.api.send(
      'POST',
      '/api/v1/external-mcp',
      body: {'op': op, 'id': widget.id, 'code': code, ...fields},
      parse: NodeApi.map,
    );
    if (!reply.ok) throw reply.error!;
    if (!mounted || session.address != address) throw const FormatException();
    return reply.data!;
  }

  Future<void> run(Future<void> Function() task) async {
    if (busy) return;
    setState(() {
      busy = true;
      error = '';
    });
    try {
      await task();
    } catch (e) {
      if (mounted) {
        error = e is NodeError && e.status == 404
            ? tr(
                'Bağlantı bulunamadı veya bu düğümde dış MCP kapalı.',
                'Unknown device or external MCP is disabled.',
              )
            : tr(
                'İşlem tamamlanamadı. Cüzdanını, izinlerini ve bağlantının süresini kontrol et.',
                'Check your wallet, permissions and link expiry.',
              );
      }
    } finally {
      if (mounted) setState(() => busy = false);
    }
  }

  Future<void> load() => run(() async {
        // A URL must never submit, reject or revoke an operation.
        final operation = switch (widget.mode) {
          'pair' => 'view',
          'edit' => 'edit',
          'review' => 'review',
          'list' => 'list',
          _ => throw const FormatException(),
        };
        data = await call(operation);
        final device = NodeApi.map(data?['device']);
        code = data?['code'] as String? ?? '';
        if (device.isNotEmpty) {
          selected.addAll(
            (jsonDecode(device['Grants'] as String) as List)
                .cast<String>()
                .where(NodeApi.map(data?['choices']).containsKey),
          );
        }
      });
  Future<void> authorize() => run(() async {
        final fields = {'grants': selected.toList()};
        final wallet = NodeScope.of(context).session.wallet;
        final challenge = await call('message', fields);
        final signature =
            await wallet.personalSign(challenge['message'] as String);
        if (!mounted || signature == null) return;
        await call('authorize', {...fields, 'signature': signature});
        if (mounted) {
          result = tr(
            'Erişim açıldı. Sohbete dönebilirsin.',
            'Access granted. Return to your conversation.',
          );
        }
      });
  Future<void> review(bool approve) => run(() async {
        final info = await call(approve ? 'claim' : 'reject');
        if (!mounted) return;
        data = info;
        if (!approve) return;
        final a = NodeApi.map(info['action']);
        var state = 'failed';
        try {
          final action =
              NodeChatAction(a['name'] as String, NodeApi.map(a['args']));
          final detail = await executeNodeAction(context, action);
          state = detail.isEmpty ? 'completed' : 'submitted';
          if (mounted) {
            result =
                '${tr('Panel işlemi tamamlandı.', 'Panel action completed.')} $detail';
          }
        } on NodeError catch (e) {
          state = e.code == 'SIGN_CANCELLED' ? 'cancelled' : 'failed';
          rethrow;
        } finally {
          if (mounted) data = await call('finish', {'state': state});
        }
      });
  String date(dynamic value) => value is int && value > 0
      ? DateTime.fromMillisecondsSinceEpoch(value * 1000)
          .toLocal()
          .toString()
          .split('.')
          .first
      : '—';
  Widget button(String label, VoidCallback fn) =>
      SecondaryButton(label: label, onPressed: busy ? null : fn);
  @override
  Widget build(BuildContext context) {
    final d = data ?? {};
    final device = NodeApi.map(d['device']);
    final choices = NodeApi.map(d['choices']);
    final devices = NodeApi.list(d, 'devices');
    final action = NodeApi.map(d['action']);
    final warning = tr(
      'İzin verdiğin veriler model sağlayıcısına iletilebilir. Seçilen kurum araçları doğrudan çalışır. Yalnızca kendi sohbetindeki kodu onayla.',
      'Authorized data may reach the model provider. Selected tools run directly. Only approve a code from your own conversation.',
    );
    return ModulePage(
      maxWidth: 760,
      child: Column(
        crossAxisAlignment: CrossAxisAlignment.stretch,
        children: [
          ModulePageHeader(
            eyebrow: 'MCP',
            title: tr('Dış MCP bağlantıları', 'External MCP connections'),
            subtitle: address ?? '',
            actions: [
              button(
                tr('Profil', 'Profile'),
                () => context.goNode('/profile'),
              ),
            ],
          ),
          const Gap(AppSpacing.x20),
          if (busy) const LinearProgressIndicator(),
          if (error.isNotEmpty) Text(error, style: context.type.body),
          if (result.isNotEmpty)
            Text(result, style: context.type.body)
          else if (data != null) ...[
            if (widget.mode == 'list') ...[
              Text(
                tr(
                  'Yeni bağlantı için Codex veya Claude sohbetinde embassy_connect aracını çağır.',
                  'Call embassy_connect in Codex or Claude to connect a new device.',
                ),
                style: context.type.body,
              ),
              for (final item in devices)
                ModuleSection(
                  label: item['Client'] as String,
                  child: Column(
                    crossAxisAlignment: CrossAxisAlignment.start,
                    children: [
                      Text(
                        [
                          '${tr('Son kullanım', 'Last use')}  ${date(item['LastUsed'])}',
                          '${tr('Erişim bitişi', 'Access until')}  ${date(item['AccessUntil'])}',
                          '${tr('Eşleştirme bitişi', 'Remember until')}  ${date(item['RememberUntil'])}',
                        ].join('\n'),
                        style: context.type.body,
                      ),
                      Wrap(
                        spacing: 12,
                        children: [
                          button(
                            tr('İzinleri yönet', 'Manage permissions'),
                            () =>
                                context.goNode('/external/edit/${item['ID']}'),
                          ),
                          button(
                            tr('Erişimi iptal et', 'Revoke'),
                            () => run(() async {
                              await call('revoke', {'id': item['ID']});
                              data = await call('list');
                            }),
                          ),
                        ],
                      ),
                    ],
                  ),
                ),
            ],
            if (device.isNotEmpty) ...[
              SelectableText(
                [device['Client'], code].join('  ·  '),
                style: context.type.monoSmall,
              ),
              const Gap(AppSpacing.x12),
              Text(warning, style: context.type.body),
              for (final entry in choices.entries)
                CheckboxListTile(
                  title: Text(
                    switch (entry.key) {
                      'read' => tr(
                          'Embassy kayıtlarını oku',
                          'Read Embassy records',
                        ),
                      'write' => tr(
                          'Embassy işlemlerini yönet',
                          'Manage Embassy operations',
                        ),
                      'reports' => tr(
                          'Rapor içeriklerini oku',
                          'Read report contents',
                        ),
                      _ => entry.value.toString()
                    },
                    style: context.type.body,
                  ),
                  value: selected.contains(entry.key),
                  onChanged: busy
                      ? null
                      : (v) => setState(() {
                            if (v == true) {
                              selected.add(entry.key);
                            } else {
                              selected.remove(entry.key);
                            }
                          }),
                ),
              Text(
                tr(
                  'Eşleştirme 30 gün saklanır. Her erişim en fazla 8 saat sürer.',
                  'Pairing lasts 30 days. Each session lasts up to 8 hours.',
                ),
                style: context.type.body,
              ),
              if (selected.isNotEmpty)
                button(
                  tr('Cüzdanla erişimi aç', 'Authorize with wallet'),
                  authorize,
                ),
            ],
            if (action.isNotEmpty) ...[
              Text(
                [d['client'], d['state'], date(d['expires'])].join(' · '),
                style: context.type.body,
              ),
              ModuleSection(
                label:
                    NodeChatAction(action['name'] as String, {}).title(context),
                child: SelectableText(
                  const JsonEncoder.withIndent('  ').convert(action['args']),
                  style: context.type.monoSmall,
                ),
              ),
              if (d['state'] == 'pending')
                Wrap(
                  spacing: 12,
                  children: [
                    button(
                      tr('İncele ve devam et', 'Review and continue'),
                      () => review(true),
                    ),
                    button(tr('Reddet', 'Reject'), () => review(false)),
                  ],
                ),
            ],
          ],
        ],
      ),
    );
  }
}
