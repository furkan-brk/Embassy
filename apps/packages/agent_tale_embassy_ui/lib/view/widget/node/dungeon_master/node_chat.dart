// Dungeon Master chat about this node.
import 'dart:convert';

import 'package:agent_tale_core/agent_tale_core.dart';
import 'package:flutter/material.dart';

import '../../../../model/node/node_models.dart';
import '../../../../service/node/node_api.dart';
import '../../../../service/node/node_api_delivery.dart';
import '../common/node_design.dart';
import '../common/node_feedback.dart';
import '../shell/node_role_labels.dart';
import '../shell/node_scope.dart';
import 'node_chat_actions.dart';
import 'node_chat_editor.dart';
import 'node_chat_result.dart';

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
      setState(() => busy = false);
      return showEmbassyError(context, response.error!);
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
    NodeError? error;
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
            ? context.l10n.embassyChatNoChanges
            : data['reply'] as String? ?? '';
        final results = data['results'] as List? ?? const [];
        history
            .add('User: ${text.length > 640 ? text.substring(0, 640) : text}');
        append(
          steps.isEmpty
              ? (reply.isEmpty && results.isNotEmpty
                  ? context.l10n.embassyChatResultsBelow
                  : reply)
              : context.l10n.embassyChatReviewTheProposedActions,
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
    if (error case final e?) showEmbassyError(context, e);
  }

  Future<void> confirm() async {
    if (busy || plan.isEmpty) return;
    final scope = NodeScope.of(context);
    final s = scope.session;
    final generation = s.chatGeneration;
    final steps = plan;
    update(() {
      busy = true;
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
          append(
            '$label\n${context.l10n.embassyChatStoppedRemainingStepsWereNotStarted}',
          );
        });
        showEmbassyError(
          context,
          e is NodeError
              ? e
              : const NodeError(status: 400, code: 'BAD_REQUEST'),
        );
        break;
      }
    }
    if (mounted) update(() => busy = false);
  }

  /// The shared assistant column on the node's own palette instead of the
  /// platform's dark shell.
  ThemeData _columnTheme(BuildContext context) {
    final theme = Theme.of(context);
    final c = context.colors;
    return theme.copyWith(
      extensions: [
        for (final x in theme.extensions.values)
          if (x is! AppColors) x,
        c.copyWith(
          shellBg: c.surface,
          shellRaised: c.card,
          shellHairline: c.borderStrong,
          shellHover: c.card2,
          shellAccent: c.primaryText,
          onShell: c.textH,
          onShellMuted: c.textM,
        ),
      ],
    );
  }

  @override
  Widget build(BuildContext context) {
    final s = NodeScope.of(context).session;
    final c = context.colors;
    final signedIn = s.signedIn;
    // On its own panel the column is part of the shell and keeps the shell
    // palette it sits in; inside Agent Tale it is a surface of the page.
    final onShell = NodeScope.of(context).routePrefix.isEmpty;
    return Theme(
      data: onShell ? Theme.of(context) : _columnTheme(context),
      child: Material(
        color: onShell ? c.shellBg : c.surface,
        child: DecoratedBox(
          position: DecorationPosition.foreground,
          decoration: BoxDecoration(
            border:
                onShell ? null : Border(left: BorderSide(color: c.hairline)),
          ),
          child: LayoutBuilder(
            builder: (context, box) => ShellAssistantColumn(
              open: true,
              openWidth: box.maxWidth,
              onToggle: () {
                FocusScope.of(context).unfocus();
                widget.onClose();
              },
              body: Column(
                crossAxisAlignment: CrossAxisAlignment.stretch,
                children: [
                  Padding(
                    padding: const EdgeInsets.fromLTRB(
                      AppSpacing.x24,
                      0,
                      AppSpacing.x24,
                      AppSpacing.x12,
                    ),
                    child: Text(
                      [
                        Uri.tryParse(s.api.baseUrl)?.host ?? s.api.baseUrl,
                        nodeRolesLabel(context, s.roles),
                      ].where((e) => e.isNotEmpty).join(' · '),
                      maxLines: 1,
                      overflow: TextOverflow.ellipsis,
                      style: context.type.small,
                    ),
                  ),
                  const HairlineRule(),
                  Expanded(
                    child: signedIn
                        ? _conversation(context, box.maxWidth)
                        : Padding(
                            padding: const EdgeInsets.all(AppSpacing.x24),
                            child: Text(context.l10n.embassyNodeLoginTitle),
                          ),
                  ),
                ],
              ),
              composer: signedIn ? _composer(context) : null,
            ),
          ),
        ),
      ),
    );
  }

  Widget _composer(BuildContext context) => Column(
        crossAxisAlignment: CrossAxisAlignment.stretch,
        children: [
          const HairlineRule(),
          ShellAssistantComposer(controller: input, onSend: send, busy: busy),
          if (plan.length < 20)
            Padding(
              padding: const EdgeInsets.only(
                left: AppSpacing.x16,
                bottom: AppSpacing.x12,
              ),
              child: Align(
                alignment: Alignment.centerLeft,
                child: TextLinkButton(
                  label: plan.isEmpty
                      ? context.l10n.embassyChatAllActions
                      : context.l10n.embassyChatAddStep,
                  onPressed: busy ? null : edit,
                ),
              ),
            ),
        ],
      );

  Widget _conversation(BuildContext context, double width) {
    final bubble = width - AppSpacing.x48 - AppSpacing.x24;
    return ListView(
      controller: scroll,
      primary: false,
      padding: const EdgeInsets.symmetric(
        horizontal: AppSpacing.x24,
        vertical: AppSpacing.x16,
      ),
      children: [
        if (messages.isEmpty) ..._empty(context),
        for (final m in messages) ...[
          if (m.text.isNotEmpty)
            ChatBubble(
              role: m.user ? ChatRole.user : ChatRole.agent,
              maxWidth: bubble,
              child: SelectableText(m.text, style: context.type.body),
            ),
          for (final row in m.results)
            NodeChatResult(name: row['name'] as String, data: row['data']),
          const Gap(AppSpacing.x12),
        ],
        if (busy)
          Semantics(
            liveRegion: true,
            label: context.l10n.embassyChatDungeonMasterIsTyping,
            child: const ChatBubble(role: ChatRole.agent, child: TypingDots()),
          ),
        if (plan.isNotEmpty) _proposal(context),
      ],
    );
  }

  List<Widget> _empty(BuildContext context) {
    final s = NodeScope.of(context).session;
    final operates = s.has(NodeRole.operator) || s.has(NodeRole.officer);
    return [
      Text(
        context.l10n.embassyChatWhatWouldYouLikeToDoOnThisNode,
        style: context.type.h3,
      ),
      const Gap(AppSpacing.x12),
      for (final prompt in [
        context.l10n.embassyChatShowNodeHealth,
        if (operates) context.l10n.embassyChatListPendingJobs,
        if (s.has(NodeRole.officer))
          context.l10n.embassyChatShowReportsAwaitingApproval,
        context.l10n.embassyChatSummarizeRecentAuditEntries,
      ])
        ListRow(
          onTap: () => send(prompt),
          padding: const EdgeInsets.symmetric(vertical: AppSpacing.x12),
          child: Text(prompt, style: context.type.body),
        ),
      const Gap(AppSpacing.x16),
      Text(
        context.l10n.embassyChatNeverSharePasswordsKeysOrSignatures,
        style: context.type.small,
      ),
    ];
  }

  /// Nothing runs until this is confirmed, so it names the node and wallet it
  /// will act with.
  Widget _proposal(BuildContext context) {
    final s = NodeScope.of(context).session;
    return NodePanel(
      padding: AppSpacing.x16,
      child: Column(
        crossAxisAlignment: CrossAxisAlignment.stretch,
        children: [
          Text(
            context.l10n.embassyChatAwaitingYourApproval,
            style: context.type.body.copyWith(
              color: context.colors.textH,
              fontWeight: FontWeight.w600,
            ),
          ),
          const Gap(AppSpacing.x4),
          SelectableText(
            [s.api.baseUrl, shortAddress(s.address ?? '')].join('\n'),
            style: context.type.small,
          ),
          for (final (i, a) in plan.indexed) ...[
            const Gap(AppSpacing.x12),
            const HairlineRule(),
            const Gap(AppSpacing.x12),
            Text(
              plan.length == 1
                  ? a.title(context)
                  : ['${i + 1}.', a.title(context)].join(' '),
              style: context.type.body.copyWith(
                color: context.colors.textH,
                fontWeight: FontWeight.w600,
              ),
            ),
            NodeChatFields(a.args, full: true),
            const Gap(AppSpacing.x8),
            Wrap(
              spacing: AppSpacing.x8,
              runSpacing: AppSpacing.x8,
              children: [
                TextLinkButton(
                  label: context.l10n.embassyPolicyEdit,
                  onPressed: busy ? null : () => edit(i),
                ),
                if (plan.length > 1)
                  TextLinkButton(
                    label: context.l10n.embassyChatRemove,
                    destructive: true,
                    onPressed:
                        busy ? null : () => update(() => plan.removeAt(i)),
                  ),
              ],
            ),
          ],
          const Gap(AppSpacing.x12),
          PrimaryButton(
            label: context.l10n.embassyChatConfirmAndApply,
            onPressed: busy ? null : confirm,
          ),
          const Gap(AppSpacing.x8),
          TextLinkButton(
            label: context.l10n.embassyReviewCancelStep,
            destructive: true,
            onPressed: busy
                ? null
                : () => update(() {
                      plan = [];
                      append(context.l10n.embassyChatProposalCancelled);
                    }),
          ),
        ],
      ),
    );
  }
}
