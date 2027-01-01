// External MCP: connect Claude or Codex to this node, choose what they may
// do, and review the operations they prepare.
import 'dart:convert';

import 'package:agent_tale_core/agent_tale_core.dart';
import 'package:flutter/material.dart';

import '../../../../model/node/node_external_models.dart';
import '../../../../model/node/node_models.dart';
import '../../../../service/node/node_api.dart';
import '../../../../tokens/node_page_type.dart';
import '../../../widget/node/dungeon_master/node_chat_actions.dart';
import '../../../widget/node/dungeon_master/node_chat_result.dart';
import '../../../widget/node/settings/node_external_widgets.dart';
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
  bool busy = false, downloading = false, failed = false;
  NodeExternalApp app = NodeExternalApp.claudeCode;

  /// How the page ended: 'connected', 'denied', or empty.
  String ending = '', detail = '', code = '';
  String? address;

  @override
  void didChangeDependencies() {
    super.didChangeDependencies();
    final wallet = NodeScope.of(context).session.address;
    if (address != wallet) {
      address = wallet;
      data = null;
      code = widget.code;
      ending = detail = '';
      selected.clear();
      WidgetsBinding.instance.addPostFrameCallback((_) {
        if (mounted) load();
      });
    }
  }

  Future<Map<String, dynamic>> call(
    String op, [
    Map<String, dynamic> fields = const {},
    Duration? timeout,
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
      timeout: timeout,
    );
    if (!reply.ok) throw reply.error!;
    if (!mounted || session.address != address) throw const FormatException();
    return reply.data!;
  }

  Future<void> run(Future<void> Function() task) async {
    if (busy) return;
    setState(() => busy = true);
    try {
      await task();
    } catch (_) {
      if (mounted) {
        AppSnackBar.error(context, context.l10n.embassyExternalFailed);
      }
    } finally {
      if (mounted) setState(() => busy = false);
    }
  }

  Future<void> load() async {
    if (busy) return;
    setState(() {
      busy = true;
      failed = false;
    });
    try {
      // A URL must never submit, reject or revoke an operation.
      final loaded = await call(
        switch (widget.mode) {
          'pair' => 'view',
          'edit' => 'edit',
          'review' => 'review',
          'list' => 'list',
          _ => throw const FormatException(),
        },
      );
      data = loaded;
      final device = NodeApi.map(loaded['device']);
      code = loaded['code'] as String? ?? '';
      if (device.isNotEmpty) {
        final choices = NodeApi.map(loaded['choices']);
        final grants = NodeExternalDevice.fromJson(device).grants;
        selected
          ..clear()
          ..addAll(
            // A new connection starts with reading only.
            (grants.isEmpty ? const ['read'] : grants)
                .where(choices.containsKey),
          );
      }
    } on NodeError catch (e) {
      // An older node has no such address while the feature is off.
      if (widget.mode == 'list' && e.status == 404) {
        data = const {'enabled': false};
      } else {
        failed = true;
      }
    } catch (_) {
      failed = true;
    } finally {
      if (mounted) setState(() => busy = false);
    }
  }

  Future<void> download() async {
    if (downloading) return;
    setState(() => downloading = true);
    try {
      final reply =
          await call('installer', const {}, const Duration(minutes: 3));
      downloadBinaryFile(
        'embassy-mcp.exe',
        base64.decode(reply['file'] as String),
        'application/octet-stream',
      );
    } catch (_) {
      if (mounted) {
        AppSnackBar.error(context, context.l10n.embassyExternalDownloadFailed);
      }
    } finally {
      if (mounted) setState(() => downloading = false);
    }
  }

  Future<void> authorize() => run(() async {
        final fields = {'grants': selected.toList()};
        final wallet = NodeScope.of(context).session.wallet;
        final challenge = await call('message', fields);
        final signature =
            await wallet.personalSign(challenge['message'] as String);
        if (!mounted || signature == null) return;
        await call('authorize', {...fields, 'signature': signature});
        ending = 'connected';
      });

  Future<void> deny() => run(() async {
        await call('deny');
        ending = 'denied';
      });

  Future<void> revoke(NodeExternalDevice device) async {
    final l = context.l10n;
    final sure = await ConfirmDialog.show(
      context,
      title: l.embassyExternalRevokeAsk(device.name),
      message: l.embassyExternalRevokeBody,
      confirmLabel: l.embassyExternalRevoke,
      isDestructive: true,
    );
    if (!sure || !mounted) return;
    await run(() async {
      await call('revoke', {'id': device.id});
      data = await call('list');
    });
  }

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
          detail = await executeNodeAction(context, action);
          state = detail.isEmpty ? 'completed' : 'submitted';
        } on NodeError catch (e) {
          state = e.code == 'SIGN_CANCELLED' ? 'cancelled' : 'failed';
          rethrow;
        } finally {
          if (mounted) data = await call('finish', {'state': state});
        }
      });

  /// The node's clock decides what has expired.
  int get now =>
      data?['now'] as int? ?? DateTime.now().millisecondsSinceEpoch ~/ 1000;

  String time(int seconds) {
    final l = context.l10n;
    final d = Duration(seconds: seconds);
    if (d.inDays > 0) return l.embassyExternalDays(d.inDays);
    final minutes = d.inMinutes % 60;
    return [
      if (d.inHours > 0) l.embassyExternalHours(d.inHours),
      if (d.inHours == 0 || minutes > 0)
        l.embassyExternalMinutes(d.inHours == 0 && minutes == 0 ? 1 : minutes),
    ].join(' ');
  }

  String summary(NodeExternalDevice d) {
    final l = context.l10n;
    final parts = [
      if (d.grants.contains('read')) l.embassyExternalSumRead,
      if (d.grants.contains('write')) l.embassyExternalSumWrite,
      if (d.grants.contains('reports')) l.embassyExternalSumReports,
      if (d.toolCount > 0) l.embassyExternalSumTools(d.toolCount),
    ];
    if (parts.isEmpty) return l.embassyExternalSumNone;
    final text = parts.length == 1
        ? parts.single
        : l.embassyExternalSumAnd(
            parts.take(parts.length - 1).join(', '),
            parts.last,
          );
    final first =
        text[0] == 'i' && l.localeName == 'tr' ? 'İ' : text[0].toUpperCase();
    return first + text.substring(1);
  }

  String used(NodeExternalDevice d) {
    final l = context.l10n;
    if (d.accessUntil <= now) return l.embassyExternalExpired;
    final ago = now - d.lastUsed;
    final last = d.lastUsed <= 0
        ? l.embassyExternalUsedNever
        : ago < 60
            ? l.embassyExternalUsedNow
            : l.embassyExternalUsed(time(ago));
    return '$last ${l.embassyExternalOpenFor(time(d.accessUntil - now))}';
  }

  @override
  Widget build(BuildContext context) {
    final l = context.l10n;
    final d = data;
    final edit = widget.mode == 'edit';
    final device = NodeExternalDevice.fromJson(NodeApi.map(d?['device']));
    final action = NodeApi.map(d?['action']);
    final name = device.name;
    final (title, intro) = switch (widget.mode) {
      _ when d == null || ending.isNotEmpty => (l.embassyExternalTitle, ''),
      'pair' => (l.embassyExternalPairTitle(name), l.embassyExternalPairIntro),
      'edit' => (l.embassyExternalEditTitle(name), l.embassyExternalEditIntro),
      'review' => (
          NodeChatAction(action['name'] as String, const {}).title(context),
          l.embassyExternalReviewIntro(
            NodeExternalApp.labelOf(d['client'] as String? ?? ''),
          ),
        ),
      _ => (l.embassyExternalTitle, l.embassyExternalIntro),
    };
    final body = failed
        ? _failed()
        : d == null
            ? const AppSpinner()
            : ending.isNotEmpty
                ? _ended(name)
                : switch (widget.mode) {
                    'pair' || 'edit' => _permissions(device, edit),
                    'review' => _review(d, action),
                    _ when d['enabled'] == false =>
                      _off((d['node'] as String? ?? '').isNotEmpty),
                    _ => _list(d),
                  };
    return LayoutBuilder(
      builder: (context, box) {
        final phone = AppBreakpoints.isMobile(box.maxWidth);
        return ModulePage(
          maxWidth: AppSizing.pageMaxWide,
          topPadding: phone ? AppSpacing.x20 : AppSpacing.x28,
          child: Padding(
            padding:
                EdgeInsets.symmetric(horizontal: phone ? 0 : AppSpacing.x24),
            child: Column(
              crossAxisAlignment: CrossAxisAlignment.start,
              children: [
                NodeExternalHead(
                  back: edit ? l.embassyExternalTitle : l.embassyProfileTitle,
                  onBack: () => context.goNode(edit ? '/external' : '/profile'),
                  title: title,
                  intro: intro,
                ),
                const Gap(AppSpacing.x28),
                body,
              ],
            ),
          ),
        );
      },
    );
  }

  Widget _message(String title, String body, {List<Widget> below = const []}) =>
      ConstrainedBox(
        constraints: const BoxConstraints(maxWidth: AppSizing.ledeMax),
        child: Semantics(
          liveRegion: true,
          container: true,
          child: Column(
            crossAxisAlignment: CrossAxisAlignment.start,
            children: [
              NodeExternalLabel(context.l10n.embassyExternalState),
              const Gap(AppSpacing.x20),
              Text(title, style: context.pageType.state),
              const Gap(AppSpacing.x4),
              Text(body, style: context.pageType.body),
              ...below,
            ],
          ),
        ),
      );

  Widget _see() => Padding(
        padding: const EdgeInsets.only(top: AppSpacing.x20),
        child: NodeTallButton(
          SecondaryButton(
            label: context.l10n.embassyExternalSee,
            onPressed: () => context.goNode('/external'),
          ),
        ),
      );

  Widget _failed() {
    final l = context.l10n;
    if (widget.mode != 'list') {
      return _message(
        l.embassyExternalLinkBad,
        widget.mode == 'review'
            ? l.embassyExternalReviewBadBody
            : l.embassyExternalLinkBadBody,
        below: [_see()],
      );
    }
    return _message(
      l.embassyExternalLoadFailed,
      l.embassyExternalLoadFailedBody,
      below: [_checkAgain()],
    );
  }

  Widget _checkAgain() => Padding(
        padding: const EdgeInsets.only(top: AppSpacing.x20),
        child: NodeTallButton(
          SecondaryButton(
            label: context.l10n.embassyExternalCheckAgain,
            isLoading: busy,
            onPressed: load,
          ),
        ),
      );

  Widget _ended(String name) {
    final l = context.l10n;
    return ending == 'connected'
        ? _message(
            l.embassyExternalConnected(name),
            l.embassyExternalConnectedBody,
            below: [_see()],
          )
        : _message(
            l.embassyExternalDenied,
            l.embassyExternalDeniedBody,
            below: [_see()],
          );
  }

  /// [local]: the node runs where its apps can reach it, so it can be
  /// turned on; the setting and service names are those of that node.
  Widget _off(bool local) {
    final l = context.l10n;
    return _message(
      l.embassyExternalOff,
      local ? l.embassyExternalOffBody : l.embassyExternalOffRemote,
      below: [
        if (local) ...[
          const Gap(AppSpacing.x20),
          NodeSteps([
            [
              NodeLeadText(l.embassyExternalOffSetting),
              const NodeCopyBlock('EMBASSY_B_EXTERNAL_MCP=true'),
            ],
            [
              NodeLeadText(l.embassyExternalOffRestart),
              const NodeCopyBlock('docker compose up -d embassy-node-b'),
            ],
            [
              NodeLeadText(
                l.embassyExternalOffUnlock,
                rest: l.embassyExternalOffUnlockBody,
              ),
            ],
          ]),
        ],
        _checkAgain(),
      ],
    );
  }

  Widget _list(Map<String, dynamic> d) {
    final l = context.l10n;
    final devices = [
      for (final j in NodeApi.list(d, 'devices'))
        NodeExternalDevice.fromJson(j),
    ];
    return NodeExternalColumns(
      fixed: 380,
      side: Column(
        crossAxisAlignment: CrossAxisAlignment.stretch,
        children: [
          NodeExternalLabel(l.embassyExternalConnections),
          if (devices.isEmpty) ...[
            const Gap(AppSpacing.x16),
            Text(l.embassyExternalEmptyTitle, style: context.pageType.name),
            Text(l.embassyExternalEmptyBody, style: context.pageType.body),
          ] else ...[
            for (final device in devices)
              NodeConnectionRow(
                name: device.name,
                permissions: summary(device),
                status: used(device),
                expired: device.accessUntil <= now,
                onManage: busy
                    ? null
                    : () => context.goNode('/external/edit/${device.id}'),
                onRevoke: busy ? null : () => revoke(device),
              ),
            const Gap(AppSpacing.x16),
            Text(l.embassyExternalRule, style: context.pageType.meta),
          ],
        ],
      ),
      main: (phone) => _how(d, phone),
    );
  }

  Widget _how(Map<String, dynamic> d, bool phone) {
    final l = context.l10n;
    final node = d['node'] as String? ?? '';
    final setup = NodeCopyBlock(
      app.setup(
        node: node.isEmpty ? 'https://localhost:8090' : node,
        panel: NodeScope.of(context).session.api.baseUrl,
        user: l.embassyExternalConfigUser,
      ),
    );
    return Column(
      crossAxisAlignment: CrossAxisAlignment.stretch,
      children: [
        NodeExternalLabel(l.embassyExternalHow, line: false),
        Gap(phone ? AppSpacing.x16 : AppSpacing.x24),
        AppTabs(
          tabs: [
            for (final a in NodeExternalApp.values) AppTab(label: a.label),
          ],
          selected: app.index,
          horizontalPadding: 0,
          gap: phone ? AppSpacing.x20 : AppSpacing.x24,
          onChanged: (i) => setState(() => app = NodeExternalApp.values[i]),
        ),
        Gap(phone ? AppSpacing.x16 : AppSpacing.x20),
        NodeSteps([
          if (phone)
            [
              Text(
                l.embassyExternalDownloadPhone,
                style: context.pageType.body,
              ),
            ]
          else
            [
              NodeLeadText(
                l.embassyExternalDownloadTitle,
                rest: l.embassyExternalDownloadBody,
              ),
              if (d['download'] == true)
                NodeTallButton(
                  SecondaryButton(
                    label: l.embassyExternalDownloadAction,
                    icon: LineIconGlyph.download,
                    isLoading: downloading,
                    onPressed: download,
                  ),
                )
              else
                Text(
                  l.embassyExternalDownloadMissing,
                  style: context.pageType.meta,
                ),
            ],
          [
            if (app.cli.isEmpty)
              NodeLeadText(
                l.embassyExternalConfigTitle,
                rest: l.embassyExternalConfigBody,
              )
            else
              NodeLeadText(l.embassyExternalCommandTitle),
            setup,
          ],
          [
            NodeLeadText(l.embassyExternalAskTitle),
            NodeCopyBlock(l.embassyExternalAskText),
          ],
          [
            NodeLeadText(
              l.embassyExternalOpenTitle,
              rest: l.embassyExternalOpenBody,
            ),
          ],
        ]),
      ],
    );
  }

  Widget _permissions(NodeExternalDevice device, bool edit) {
    final l = context.l10n;
    final type = context.pageType;
    final choices = NodeApi.map(data?['choices']);
    final tools = NodeApi.map(data?['tools']);
    final toolKeys = choices.keys.where((k) => k.startsWith('tool:')).toList()
      ..sort();
    Widget row(
      String key,
      String title,
      String body, {
      String tag = '',
      String id = '',
    }) =>
        NodePermissionRow(
          title: title,
          body: body,
          tag: tag,
          id: id,
          value: selected.contains(key),
          onChanged: busy
              ? null
              : (on) => setState(
                    () => on ? selected.add(key) : selected.remove(key),
                  ),
        );
    Widget tool(String key) {
      final info = NodeApi.map(tools[key]);
      final id = info['name'] as String? ?? key.split(':').elementAtOrNull(2);
      final known = switch (id) {
        'get_stock' => (
            l.embassyExternalToolStock,
            l.embassyExternalToolStockBody
          ),
        'get_low_stock' => (
            l.embassyExternalToolLowStock,
            l.embassyExternalToolLowStockBody,
          ),
        'list_shipments' => (
            l.embassyExternalToolShipments,
            l.embassyExternalToolShipmentsBody,
          ),
        'list_consignees' => (
            l.embassyExternalToolConsignees,
            l.embassyExternalToolConsigneesBody,
          ),
        _ => null,
      };
      return known == null
          ? row(key, id ?? key, info['description'] as String? ?? '')
          : row(key, known.$1, known.$2, id: id!);
    }

    return NodeExternalColumns(
      fixed: 320,
      sideFirst: true,
      side: Column(
        crossAxisAlignment: CrossAxisAlignment.stretch,
        children: [
          NodeExternalLabel(
            edit ? l.embassyExternalState : l.embassyExternalCode,
          ),
          const Gap(AppSpacing.x16),
          if (edit)
            Text(used(device), style: type.body)
          else ...[
            SelectableText(code, style: type.pairCode),
            const Gap(AppSpacing.x16),
            Text(
              l.embassyExternalCodeBody(time(device.codeUntil - now)),
              style: type.body,
            ),
          ],
          const Gap(AppSpacing.x16),
          Text(
            l.embassyExternalPrivacy(
              switch (device.client) {
                'codex' => 'codex',
                'claude-desktop' => 'desktop',
                _ => 'other',
              },
            ),
            style: type.meta,
          ),
        ],
      ),
      main: (phone) => Column(
        crossAxisAlignment: CrossAxisAlignment.stretch,
        children: [
          NodeExternalLabel(l.embassyExternalCan),
          if (choices.containsKey('read'))
            row(
              'read',
              l.embassyExternalRead,
              l.embassyExternalReadBody,
              tag: l.embassyExternalReadTag,
            ),
          if (choices.containsKey('write'))
            row('write', l.embassyExternalWrite, l.embassyExternalWriteBody),
          if (choices.containsKey('reports'))
            row(
              'reports',
              l.embassyExternalReports,
              l.embassyExternalReportsBody,
            ),
          if (toolKeys.isNotEmpty) ...[
            const Gap(AppSpacing.x24),
            NodeExternalLabel(l.embassyExternalTools),
            const Gap(AppSpacing.x14),
            Text(l.embassyExternalToolsNote, style: type.meta),
            for (final key in toolKeys) tool(key),
          ],
          const Gap(AppSpacing.x24),
          Wrap(
            spacing: AppSpacing.x12,
            runSpacing: AppSpacing.x12,
            children: [
              NodeTallButton(
                PrimaryButton(
                  label:
                      edit ? l.embassyExternalSignEdit : l.embassyExternalSign,
                  isLoading: busy,
                  onPressed: selected.isEmpty ? null : authorize,
                ),
              ),
              if (!edit)
                NodeTallButton(
                  SecondaryButton(
                    label: l.embassyReject,
                    onPressed: busy ? null : deny,
                  ),
                ),
            ],
          ),
        ],
      ),
    );
  }

  Widget _review(Map<String, dynamic> d, Map<String, dynamic> action) {
    final l = context.l10n;
    final type = context.pageType;
    final state = d['state'] as String? ?? '';
    final args = NodeApi.map(action['args']);
    final left = (d['expires'] as int? ?? 0) - now;
    final pending = state == 'pending';
    return NodeExternalColumns(
      fixed: 320,
      sideFirst: true,
      side: Semantics(
        liveRegion: true,
        child: Column(
          crossAxisAlignment: CrossAxisAlignment.stretch,
          children: [
            NodeExternalLabel(l.embassyExternalState),
            const Gap(AppSpacing.x16),
            Text(
              switch (state) {
                'pending' => l.embassyExternalReviewPending,
                'processing' => l.embassyExternalReviewProcessing,
                'submitted' => l.embassyJobStateSubmitted,
                'completed' => l.embassyJobStateCompleted,
                'rejected' => l.embassyJobStateRejected,
                'cancelled' => l.embassyJobStateCancelled,
                _ => l.embassyJobStateFailed,
              },
              style: type.state,
            ),
            const Gap(AppSpacing.x4),
            Text(
              pending
                  ? l.embassyExternalReviewTime(time(left < 0 ? 0 : left))
                  : state == 'completed' || state == 'submitted'
                      ? l.embassyExternalReviewDone
                      : state == 'processing'
                          ? ''
                          : l.embassyExternalReviewClosed,
              style: type.body,
            ),
            if (pending) ...[
              const Gap(AppSpacing.x16),
              Text(l.embassyExternalReviewNote, style: type.meta),
            ],
            if (detail.isNotEmpty) ...[
              const Gap(AppSpacing.x16),
              SelectableText(detail, style: type.id),
            ],
          ],
        ),
      ),
      main: (phone) => Column(
        crossAxisAlignment: CrossAxisAlignment.stretch,
        children: [
          NodeExternalLabel(l.embassyExternalReviewDetails),
          const Gap(AppSpacing.x8),
          if (args.isEmpty)
            Text(l.embassyExternalReviewNoDetails, style: type.body)
          else
            NodeChatFields(args, full: true),
          if (pending) ...[
            const Gap(AppSpacing.x24),
            Wrap(
              spacing: AppSpacing.x12,
              runSpacing: AppSpacing.x12,
              children: [
                NodeTallButton(
                  PrimaryButton(
                    label: l.embassyExternalReviewContinue,
                    isLoading: busy,
                    onPressed: () => review(true),
                  ),
                ),
                NodeTallButton(
                  SecondaryButton(
                    label: l.embassyReject,
                    onPressed: busy ? null : () => review(false),
                  ),
                ),
              ],
            ),
          ],
        ],
      ),
    );
  }
}
