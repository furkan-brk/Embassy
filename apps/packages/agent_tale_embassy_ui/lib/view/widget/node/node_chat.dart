import 'dart:convert';

import 'package:agent_tale_core/agent_tale_core.dart';
import 'package:flutter/material.dart';

import '../../../model/node/node_models.dart';
import '../../../service/node/node_api.dart';
import '../../../service/node/node_api_delivery.dart';
import 'embassy_error_note.dart';
import 'node_chat_actions.dart';
import 'node_chat_editor.dart';
import 'node_link_terms.dart';
import 'node_role_labels.dart';
import 'node_scope.dart';

class NodeChat extends StatefulWidget {
  const NodeChat({super.key, required this.location, required this.onClose});
  final String location;
  final VoidCallback onClose;
  @override
  State<NodeChat> createState() => _NodeChatState();
}

class _NodeChatState extends State<NodeChat> {
  final input = TextEditingController();
  final scroll = ScrollController();
  final messages = <({bool user, String text, List<dynamic> results})>[];
  final history = <String>[];
  List<NodeChatAction> plan = [];
  bool busy = false;
  NodeError? error;
  String t(String tr, String en) => embassyText(context, tr, en);
  @override
  void dispose() {
    input.dispose();
    scroll.dispose();
    super.dispose();
  }

  void update(VoidCallback fn) {
    if (!mounted) return;
    setState(fn);
    WidgetsBinding.instance.addPostFrameCallback((_) {
      if (mounted && scroll.hasClients) {
        scroll.jumpTo(scroll.position.maxScrollExtent);
      }
    });
  }

  void append(
    String text, {
    bool user = false,
    List<dynamic> results = const [],
    bool remember = true,
  }) {
    messages.add((user: user, text: text, results: results));
    if (messages.length > 80) messages.removeAt(0);
    if (remember) {
      final line = '${user ? 'User' : 'Dungeon Master'}: $text';
      history.add(line.length > 640 ? line.substring(0, 640) : line);
      if (history.length > 10) history.removeAt(0);
    }
  }

  Future<void> edit([int? index]) async {
    if (busy) return;
    final session = NodeScope.of(context).session;
    final generation = session.chatGeneration;
    setState(() => busy = true);
    final response = await session.api.send<Map<String, dynamic>>(
      'POST',
      '/api/v1/assistant/chat',
      body: const {'catalog': true},
      parse: NodeApi.map,
    );
    if (!mounted || session.chatGeneration != generation) return;
    if (!response.ok) {
      update(() {
        busy = false;
        error = response.error;
      });
      return;
    }
    setState(() => busy = false);
    final step = await editChatStep(
      context,
      NodeApi.map(response.data?['catalog']),
      step: index == null ? null : plan[index],
      onlyChanges: plan.isNotEmpty,
    );
    if (!mounted || session.chatGeneration != generation) return;
    if (step == null) return;
    final next = [...plan];
    if (index == null) {
      next.add(step);
    } else {
      next[index] = step;
    }
    await send(chatLabel(context, step.name), next);
  }

  Future<void> send([String? suggestion, List<NodeChatAction>? review]) async {
    final text = (suggestion ?? input.text).trim();
    final s = NodeScope.of(context).session;
    if (!s.signedIn || busy || text.isEmpty) return;
    final generation = s.chatGeneration;
    final prior = [...history];
    update(() {
      input.clear();
      busy = true;
      error = null;
      plan = [];
      append(text, user: true, remember: false);
    });
    final res = await s.api.send<Map<String, dynamic>>(
      'POST',
      '/api/v1/assistant/chat',
      body: review != null
          ? {
              'review': [for (final a in review) a.toJson()],
            }
          : {
              'message': text,
              'page': widget.location.split('?').first,
              'history': prior,
            },
      timeout: const Duration(seconds: 95),
      parse: NodeApi.map,
    );
    if (!mounted || generation != s.chatGeneration) return;
    final previews = <String, String>{};
    if (res.ok && res.data?['results'] is List) {
      for (final row in res.data!['results'] as List) {
        if (row is! Map || row['name'] != 'previewReport') continue;
        final id = NodeApi.map(row['data'])['id'];
        if (id is! String || id.isEmpty) continue;
        final preview = await s.api.previewInbound(id);
        if (!mounted || generation != s.chatGeneration) return;
        if (preview.ok) {
          previews[id] = preview.data!.formattedText;
        } else {
          error = preview.error;
        }
      }
    }
    update(() {
      busy = false;
      if (!res.ok) {
        error = res.error;
        return;
      }
      try {
        final data = res.data!;
        final steps = <NodeChatAction>[];
        final keys = <String>{};
        for (final raw in (data['actions'] as List? ?? const [])) {
          final name = raw['name'] as String;
          if (!nodeActionLabels.containsKey(name) || steps.length >= 20) {
            throw const FormatException();
          }
          final a = NodeChatAction(name, NodeApi.map(raw['args'] ?? {}));
          if (!keys.add(jsonEncode(a.toJson()))) throw const FormatException();
          steps.add(a);
        }
        final reply = data['clarify'] == true
            ? t(
                'Değişiklik yapılmadı. İşlemi ve hedefi belirtin veya Tüm işlemler menüsünden seçin.',
                'No changes made. Specify the action and target or choose from All actions.',
              )
            : data['reply'] as String? ?? '';
        final results = data['results'] as List? ?? const [];
        history
            .add('User: ${text.length > 640 ? text.substring(0, 640) : text}');
        append(
          steps.isEmpty
              ? (reply.isEmpty && results.isNotEmpty
                  ? t('Sonuçlar aşağıda.', 'Results below.')
                  : reply)
              : t(
                  'İşlem önerisi hazır. Ayrıntıları kontrol edin.',
                  'Review the proposed actions.',
                ),
          results: [
            for (final row in results)
              if (row['name'] == 'previewReport')
                {
                  'name': 'previewReport',
                  'data': previews[row['data']['id']] ?? row['data'],
                }
              else
                row,
          ],
        );
        final refs = jsonEncode(
          steps.isNotEmpty ? steps.map((a) => a.toJson()).toList() : results,
        );
        if (refs.length > 2) {
          history.add(
            'Context: ${refs.length > 1200 ? refs.substring(0, 1200) : refs}',
          );
        }
        while (history.length > 10) {
          history.removeAt(0);
        }
        plan = steps;
      } catch (_) {
        error = const NodeError(status: 200, code: NodeApi.badResponse);
      }
    });
  }

  Future<void> confirm() async {
    if (busy || plan.isEmpty) return;
    final scope = NodeScope.of(context);
    final s = scope.session;
    final generation = s.chatGeneration;
    final steps = plan;
    update(() {
      busy = true;
      error = null;
      plan = [];
    });
    for (var i = 0; i < steps.length; i++) {
      if (!mounted || !s.signedIn || generation != s.chatGeneration) return;
      final a = steps[i];
      final label = '${i + 1}/${steps.length} · ${a.title(context)}';
      try {
        final note = await executeNodeAction(context, a);
        if (!mounted || generation != s.chatGeneration) return;
        scope.events.refreshViews();
        update(() => append('✓ $label${note.isEmpty ? '' : '\n$note'}'));
      } catch (e) {
        if (!mounted || generation != s.chatGeneration) return;
        update(() {
          error = e is NodeError
              ? e
              : const NodeError(status: 400, code: 'BAD_REQUEST');
          append(
            '$label\n${t("Durduruldu. Kalan işlemler başlatılmadı.", "Stopped. Remaining steps were not started.")}',
          );
        });
        break;
      }
    }
    if (mounted) update(() => busy = false);
  }

  @override
  Widget build(BuildContext context) {
    final s = NodeScope.of(context).session;
    final c = context.colors;
    final l = context.l10n;
    return Material(
      color: c.surface,
      child: Container(
        decoration: BoxDecoration(
          border: Border(left: BorderSide(color: c.hairline)),
        ),
        padding: const EdgeInsets.all(AppSpacing.x12),
        child: Column(
          crossAxisAlignment: CrossAxisAlignment.stretch,
          children: [
            Row(
              children: [
                Expanded(
                  child: Text(l.assistantTitle, style: context.type.h3),
                ),
                AppIconButton(
                  icon: LineIconGlyph.close,
                  tooltip: l.commonClose,
                  onPressed: () {
                    FocusScope.of(context).unfocus();
                    widget.onClose();
                  },
                ),
              ],
            ),
            Text(s.api.baseUrl, style: context.type.monoSmall),
            Text(
              [
                shortAddress(s.address ?? ''),
                nodeRolesLabel(context, s.roles),
              ].join(' · '),
              style: context.type.small,
            ),
            const Divider(),
            if (!s.signedIn)
              Text(l.embassyNodeLoginTitle)
            else ...[
              Expanded(
                child: ListView(
                  controller: scroll,
                  primary: false,
                  children: [
                    if (messages.isEmpty) ...[
                      Text(
                        t(
                          'Bu düğümde ne yapmak istersiniz?',
                          'What would you like to do on this node?',
                        ),
                        style: context.type.body,
                      ),
                      const Gap(AppSpacing.x12),
                      for (final prompt in [
                        t('Düğümün durumunu göster', 'Show node health'),
                        if (s.has(NodeRole.operator) || s.has(NodeRole.officer))
                          t(
                            'Bekleyen işleri listele',
                            'List pending jobs',
                          ),
                        if (s.has(NodeRole.officer))
                          t(
                            'Onay bekleyen raporları göster',
                            'Show reports awaiting approval',
                          ),
                        t(
                          'Son denetim kayıtlarını özetle',
                          'Summarize recent audit entries',
                        ),
                      ])
                        Align(
                          alignment: Alignment.centerLeft,
                          child: TextLinkButton(
                            label: prompt,
                            onPressed: () => send(prompt),
                          ),
                        ),
                      Text(
                        t(
                          'Parola, anahtar veya imza paylaşmayın.',
                          'Never share passwords, keys or signatures.',
                        ),
                        style: context.type.small,
                      ),
                    ],
                    for (final m in messages) ...[
                      if (m.text.isNotEmpty)
                        ChatBubble(
                          role: m.user ? ChatRole.user : ChatRole.agent,
                          widthFactor: 0.98,
                          child: SelectableText(m.text),
                        ),
                      for (final row in m.results)
                        ExpansionTile(
                          tilePadding: EdgeInsets.zero,
                          title: Text(
                            chatLabel(context, row['name'] as String),
                            style: context.type.small,
                          ),
                          children: [
                            SelectableText(
                              row['data'] is String
                                  ? row['data'] as String
                                  : const JsonEncoder.withIndent('  ')
                                      .convert(row['data']),
                              style: context.type.monoSmall,
                            ),
                          ],
                        ),
                      const Gap(AppSpacing.x12),
                    ],
                    if (busy)
                      Semantics(
                        liveRegion: true,
                        child: const LinearProgressIndicator(),
                      ),
                    if (error != null) EmbassyErrorNote(error!),
                    if (plan.isNotEmpty) ...[
                      Text(
                        t('Onay bekliyor', 'Awaiting your approval'),
                        style: context.type.label,
                      ),
                      SelectableText(
                        [s.api.baseUrl, s.address ?? ''].join('\n'),
                        style: context.type.monoSmall,
                      ),
                      for (final (i, a) in plan.indexed) ...[
                        const Divider(),
                        Text(
                          ['${i + 1}.', a.title(context)].join(' '),
                          style: context.type.label,
                        ),
                        for (final entry in a.args.entries)
                          SelectableText(
                            [entry.key, jsonEncode(entry.value)].join(' · '),
                            style: context.type.monoSmall,
                          ),
                        Wrap(
                          children: [
                            TextLinkButton(
                              label: t('Düzenle', 'Edit'),
                              onPressed: busy ? null : () => edit(i),
                            ),
                            if (plan.length > 1)
                              TextLinkButton(
                                label: t('Çıkar', 'Remove'),
                                onPressed: busy
                                    ? null
                                    : () => update(() => plan.removeAt(i)),
                              ),
                          ],
                        ),
                      ],
                      const Gap(AppSpacing.x12),
                      PrimaryButton(
                        label: t('Onayla ve uygula', 'Confirm and apply'),
                        onPressed: busy ? null : confirm,
                      ),
                      Wrap(
                        children: [
                          TextLinkButton(
                            label: t('Vazgeç', 'Cancel'),
                            onPressed: busy
                                ? null
                                : () => update(() {
                                      plan = [];
                                      append(
                                        t(
                                          'Öneri iptal edildi.',
                                          'Proposal cancelled.',
                                        ),
                                      );
                                    }),
                          ),
                        ],
                      ),
                    ],
                  ],
                ),
              ),
              if (plan.length < 20)
                TextLinkButton(
                  label: plan.isEmpty
                      ? t('Tüm işlemler', 'All actions')
                      : t('Adım ekle', 'Add step'),
                  onPressed: busy ? null : edit,
                ),
              ChatComposer(
                controller: input,
                onSend: send,
                hint: l.assistantInputHint,
                sendLabel: l.commonSend,
                busy: busy,
                enabled: !busy,
              ),
            ],
          ],
        ),
      ),
    );
  }
}
