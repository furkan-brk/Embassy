// Run pieces of the node app (F-UI-12): state, list rows, the value-free
// tool trace, the dry-run verdict and the agent binding form.
import 'dart:async';

import 'package:agent_tale_core/agent_tale_core.dart';
import 'package:flutter/material.dart';

import '../../../../model/node/node_fed_models.dart';
import '../../../../model/node/node_models.dart';
import '../../../../model/node/node_ops_models.dart';
import '../../../../model/node/node_run_models.dart';
import '../../../../service/node/node_api_ops.dart';
import '../../../../service/node/node_api_runs.dart';
import '../agreements/node_agreement_widgets.dart';
import '../common/embassy_error_note.dart';
import '../common/node_design.dart';
import '../common/node_feedback.dart';
import '../common/node_names.dart';
import '../shell/node_role_labels.dart';
import '../shell/node_scope.dart';

/// Readable name of a run's report, or null when its template is unknown.
String? nodeRunName(BuildContext context, NodeRun r) =>
    NodeNames.of(context).report(
      context,
      agreementId: r.agreementId,
      templateHash: r.templateHash,
      at: r.finishedAt ?? r.startedAt,
    );

String nodeDateTime(BuildContext context, DateTime? d) => d == null
    ? '—'
    : '${nodeDate(context, d)} '
        '${TimeOfDay.fromDateTime(d.toLocal()).format(context)}';

String nodeRunStateLabel(BuildContext context, String state) {
  final l = context.l10n;
  return switch (state) {
    'running' => l.embassyRunStateRunning,
    'pending_approval' => l.embassyRunStatePending,
    'anchoring' => l.embassyRunStateAnchoring,
    'approved' => l.embassyRunStateApproved,
    'delivering' => l.embassyRunStateDelivering,
    'delivered' => l.embassyRunStateDelivered,
    'rejected' => l.embassyRunStateRejected,
    'failed' || 'dead' => l.embassyRunStateFailed,
    'void' => l.embassyRunStateVoid,
    'tampered' => l.embassyRunStateTampered,
    'dry_run' => l.embassyRunStateDryRun,
    _ => state,
  };
}

Color nodeRunStateColor(AppColors c, String state) => switch (state) {
      'delivered' || 'approved' || 'dry_run' => c.success,
      // Amber waits for someone; what goes on by itself is blue.
      'pending_approval' => c.warning,
      'running' || 'anchoring' || 'delivering' => c.info,
      'failed' || 'dead' || 'rejected' || 'tampered' => c.error,
      'void' => c.textM,
      _ => c.textM,
    };

String nodeFailureLabel(BuildContext context, String reason) {
  final l = context.l10n;
  return switch (reason) {
    'interrupted' => l.embassyRunFailInterrupted,
    'tool_errors' => l.embassyRunFailToolErrors,
    'turn_timeout' => l.embassyRunFailTurnTimeout,
    'model_error' => l.embassyRunFailModel,
    'output_schema' => l.embassyRunFailSchema,
    'egress' => l.embassyRunFailEgress,
    'tools' => l.embassyRunFailTools,
    'no_tool_call' => l.embassyRunFailNoToolCall,
    'sandbox' => l.embassyRunFailSandbox,
    _ => reason,
  };
}

/// Why [run] failed, in one sentence; empty when it did not.
String nodeRunFailure(BuildContext context, NodeRun run) => run.outOfMemory
    ? context.l10n.embassyRunTheModelDidNotFitInMemoryAndCouldNotLoad
    : nodeFailureLabel(context, run.failureReason);

class NodeRunStatePill extends StatelessWidget {
  const NodeRunStatePill(this.run, {super.key});
  final NodeRun run;

  @override
  Widget build(BuildContext context) {
    final icon = switch (run.state) {
      'approved' || 'delivered' => LineIconGlyph.checkCircle,
      'failed' || 'rejected' => LineIconGlyph.alertCircle,
      'running' || 'anchoring' => LineIconGlyph.refresh,
      'pending_approval' => LineIconGlyph.clock,
      _ => null,
    };
    return NodeStatusLabel(
      label: nodeRunStateLabel(context, run.state),
      color: nodeRunStateColor(context.colors, run.state),
      icon: icon,
    );
  }
}

class NodeRunRow extends StatelessWidget {
  const NodeRunRow({super.key, required this.run, this.onTap});
  final NodeRun run;
  final VoidCallback? onTap;

  @override
  Widget build(BuildContext context) {
    final l = context.l10n;
    final r = run;
    final name = nodeRunName(context, r);
    return ListRow(
      adaptiveTrailing: true,
      title: name ?? shortAddress(r.id),
      subtitle: [
        if (name != null) shortAddress(r.id),
        l.embassyRunAssignment(r.assignmentId),
        if (r.dryRun) l.embassyRunStateDryRun,
        l.embassyRunToolCalls(r.toolCallCount),
        nodeDate(context, r.startedAt),
        if (r.failureReason.isNotEmpty) nodeRunFailure(context, r),
      ].join(' · '),
      trailing: NodeRunStatePill(r),
      onTap: onTap,
    );
  }
}

String nodeRunLiveEventLabel(BuildContext context, NodeEvent e) {
  final l = context.l10n;
  return switch (e.type) {
    'run.started' => l.embassyRunLiveEventStarted,
    'run.turn' => l.embassyRunLiveEventTurn,
    'report.validated' => l.embassyRunLiveEventValidated,
    'run.finished' => l.embassyRunLiveEventFinished,
    'run.failed' => l.embassyRunLiveEventFailed,
    'report.pending' => l.embassyRunLiveEventPending,
    'report.decided' => l.embassyRunLiveEventDecided,
    'report.anchored' => l.embassyRunLiveEventAnchored,
    final t when t.startsWith('delivery') => l.embassyRunLiveEventDelivery,
    _ => e.type,
  };
}

/// Content-free live SSE progress timeline for a running or recently updated
/// agent run (F-UI-18, FR-W4).
class NodeRunLiveProgress extends StatelessWidget {
  const NodeRunLiveProgress({
    super.key,
    required this.events,
    this.running = false,
  });

  final List<NodeEvent> events;
  final bool running;

  @override
  Widget build(BuildContext context) {
    if (events.isEmpty && !running) return const SizedBox.shrink();
    final l = context.l10n;
    final c = context.colors;
    return ModuleSection(
      label: l.embassyRunLiveTitle,
      trailing: running
          ? Semantics(
              liveRegion: true,
              child: NodeStatusLabel(
                label: l.embassyRunLiveStreaming,
                color: c.warning,
                icon: LineIconGlyph.refresh,
              ),
            )
          : null,
      child: events.isEmpty
          ? Text(l.embassyRunLiveEmpty, style: context.type.small)
          : Column(
              crossAxisAlignment: CrossAxisAlignment.stretch,
              children: [
                for (final e in events)
                  ListRow(
                    adaptiveTrailing: true,
                    leading: LineIcon(
                      e.type == 'run.failed'
                          ? LineIconGlyph.alertCircle
                          : e.type == 'run.finished' ||
                                  e.type == 'report.validated' ||
                                  e.type == 'report.anchored'
                              ? LineIconGlyph.checkCircle
                              : LineIconGlyph.bolt,
                      size: 16,
                      color: e.type == 'run.failed'
                          ? c.error
                          : e.type == 'run.finished' ||
                                  e.type == 'report.validated' ||
                                  e.type == 'report.anchored'
                              ? c.success
                              : c.warning,
                    ),
                    title: nodeRunLiveEventLabel(context, e),
                    subtitle: [
                      if ((e.refs['turn'] ?? e.refs['turns'] ?? '').isNotEmpty)
                        l.embassyRunLiveTurnNum(
                          e.refs['turn'] ?? e.refs['turns'] ?? '',
                        ),
                      if ((e.refs['tool'] ?? '').isNotEmpty) e.refs['tool']!,
                      if ((e.refs['status'] ?? '').isNotEmpty)
                        nodeRunStateLabel(context, e.refs['status']!),
                      if (e.ts != null) nodeDate(context, e.ts),
                    ].join(' · '),
                  ),
              ],
            ),
    );
  }
}

/// The newest live events of a run, newest first, one line each.
class NodeRunLiveSteps extends StatelessWidget {
  const NodeRunLiveSteps({super.key, required this.events});

  static const shown = 3;

  /// Oldest first.
  final List<NodeEvent> events;

  @override
  Widget build(BuildContext context) {
    final l = context.l10n;
    final small = context.type.small;
    if (events.isEmpty) return Text(l.embassyRunLiveEmpty, style: small);
    return Column(
      crossAxisAlignment: CrossAxisAlignment.stretch,
      children: [
        for (final e in events.reversed.take(shown))
          Padding(
            padding: const EdgeInsets.symmetric(vertical: AppSpacing.x4),
            child: Row(
              children: [
                Expanded(
                  child: Text(
                    [
                      if ((e.refs['turn'] ?? '').isNotEmpty)
                        l.embassyRunLiveTurnNum(e.refs['turn']!)
                      else
                        nodeRunLiveEventLabel(context, e),
                      if ((e.refs['tool'] ?? '').isNotEmpty) e.refs['tool']!,
                    ].join(' · '),
                    style: small.copyWith(color: context.colors.textB),
                  ),
                ),
                if (e.ts != null) ...[
                  const Gap(AppSpacing.x8),
                  Text(
                    TimeOfDay.fromDateTime(e.ts!.toLocal()).format(context),
                    style: small,
                  ),
                ],
              ],
            ),
          ),
      ],
    );
  }
}

/// Every tool call in order, by digest, size, latency and error kind.
class NodeRunTrace extends StatelessWidget {
  const NodeRunTrace({super.key, required this.calls});
  final List<NodeToolCall> calls;

  /// The node's error kinds in words; an unknown kind stays as it is.
  static String _callError(BuildContext context, String kind) => switch (kind) {
        '' || 'error' => context.l10n.embassyRunCallError,
        'denied' => context.l10n.embassyRunNotAllowed,
        'unknown_tool' => context.l10n.embassyRunUnknownTool,
        'bad_args' => context.l10n.embassyRunInvalidArguments,
        'timeout' => context.l10n.embassyRunTimedOut,
        'ssrf_blocked' => context.l10n.embassyRunAddressBlocked,
        'upstream_error' => context.l10n.embassyRunToolDidNotAnswer,
        _ => kind,
      };

  @override
  Widget build(BuildContext context) {
    final l = context.l10n;
    final c = context.colors;
    if (calls.isEmpty) {
      return ModuleStateView.inline(
        kind: ModuleStateKind.empty,
        message: l.embassyRunNoCalls,
      );
    }
    return Column(
      crossAxisAlignment: CrossAxisAlignment.stretch,
      children: [
        for (final (i, call) in calls.indexed)
          ListRow(
            adaptiveTrailing: true,
            leading: Text(
              (call.seq > 0 ? call.seq : i + 1).toString(),
              style: context.type.monoMicro,
            ),
            title: call.name,
            subtitle: [
              l.embassyRunCallBytes(call.argsBytes, call.resultBytes),
              if (call.ms > 0) l.embassyRunCallMs(call.ms),
              if (call.resultSha256.isNotEmpty) shortAddress(call.resultSha256),
            ].join(' · '),
            trailing: call.isError || call.err.isNotEmpty
                ? NodeStatusLabel(
                    label: _callError(context, call.err),
                    color: c.error,
                    icon: LineIconGlyph.alertCircle,
                  )
                : null,
          ),
      ],
    );
  }
}

/// The dry run's verdict and why.
class NodeDryRunVerdict extends StatelessWidget {
  const NodeDryRunVerdict({super.key, required this.result});
  final NodeBindResult result;

  @override
  Widget build(BuildContext context) {
    final l = context.l10n;
    final run = result.dryRun;
    if (run != null && run.running) {
      return Row(
        children: [
          Expanded(
            child: InlineNote(l.embassyDryRunning, tone: NoteTone.info),
          ),
          Padding(
            padding: const EdgeInsets.only(left: AppSpacing.x12),
            child: TextLinkButton(
              label: context.l10n.embassyRunnerWatch,
              onPressed: () =>
                  context.pushNode('/jobs/${Uri.encodeComponent(run.id)}'),
            ),
          ),
        ],
      );
    }
    return Column(
      crossAxisAlignment: CrossAxisAlignment.stretch,
      children: [
        InlineNote(
          result.enabled
              ? l.embassyBindDryRunPassed
              : l.embassyBindDryRunFailed,
          tone: result.enabled ? NoteTone.ok : NoteTone.error,
        ),
        if (run != null && run.failureReason.isNotEmpty)
          InlineNote(
            nodeRunFailure(context, run),
            tone: NoteTone.error,
          ),
        if (run != null)
          for (final v in run.violations)
            InlineNote(
              l.embassyRunViolation(v.kind, v.path),
              tone: NoteTone.warn,
            ),
        if (run != null) NodeRunTrace(calls: run.toolCalls),
      ],
    );
  }
}

/// Binds an agent to an active agreement (provider side, Operators): the
/// tools it may call, its turn limit and schedule. The node runs the dry
/// run before it answers; real runs start only after one that passed.
class NodeBindPanel extends StatefulWidget {
  const NodeBindPanel({super.key, required this.agreement});
  final NodeAgreement agreement;

  @override
  State<NodeBindPanel> createState() => _NodeBindPanelState();
}

class _NodeBindPanelState extends State<NodeBindPanel> {
  final _turns = TextEditingController(text: '5');
  final _cron = TextEditingController();
  final _title = TextEditingController();
  List<NodeTool>? _tools;
  final _allow = <String>{};
  NodeBindResult? _result;
  NodeError? _loadError;
  String _busy = '';
  bool _started = false;
  final List<NodeEvent> _liveEvents = [];
  StreamSubscription<NodeEvent>? _liveSub;

  @override
  void didChangeDependencies() {
    super.didChangeDependencies();
    if (_tools == null) _load();
    _liveSub ??= NodeScope.of(context).events.events.listen((e) {
      if (!_started) return;
      if (!e.type.startsWith('run') && !e.type.startsWith('report')) return;
      final asg = e.refs['assignment_id'] ?? e.refs['assignment'] ?? '';
      final currentAsg = _result?.assignmentId ?? 0;
      if (asg.isNotEmpty && currentAsg > 0 && asg != '$currentAsg') return;
      if (e.id.isNotEmpty && _liveEvents.any((x) => x.id == e.id)) return;
      if (!mounted) return;
      setState(() {
        _liveEvents.add(e);
        if (_liveEvents.length > 12) _liveEvents.removeAt(0);
      });
      final id = e.refs['report_uid'] ?? e.refs['run_id'] ?? '';
      if (e.type == 'run.started' &&
          id.isNotEmpty &&
          ModalRoute.isCurrentOf(context) != false) {
        context.pushNode('/jobs/${Uri.encodeComponent(id)}');
      }
    });
  }

  @override
  void dispose() {
    _liveSub?.cancel();
    _turns.dispose();
    _cron.dispose();
    _title.dispose();
    super.dispose();
  }

  Future<void> _load() async {
    _tools = const [];
    final r = await NodeScope.of(context).session.api.tools();
    if (!mounted) return;
    final required = widget.agreement.conditions.requiredTools.toSet();
    setState(() {
      _loadError = r.error;
      _tools = [
        for (final t in r.data?.tools ?? const <NodeTool>[])
          if (t.agentEnabled && !t.confidential) t,
      ];
      _allow.addAll(_tools!.map((t) => t.name).where(required.contains));
    });
  }

  Future<void> _bind() async {
    setState(() {
      _busy = 'bind';
      _started = false;
    });
    final r = await NodeScope.of(context).session.api.bindAgent(
          widget.agreement.id,
          allowList: _allow.toList()..sort(),
          maxTurns: int.tryParse(_turns.text.trim()) ?? 0,
          cron: _cron.text.trim(),
          title: _title.text.trim(),
        );
    if (!mounted) return;
    setState(() {
      _busy = '';
      if (r.ok) _result = r.data;
    });
    if (!r.ok) return showEmbassyError(context, r.error!);
    await _followDryRun();
  }

  /// Keeps the verdict up to date; leaving the page does not stop the run.
  Future<void> _followDryRun() async {
    final started = _result;
    if (started == null || !(started.dryRun?.running ?? false)) return;
    setState(() => _busy = 'dry');
    final r = await NodeScope.of(context)
        .session
        .api
        .dryRunVerdict(started, keepGoing: () => mounted);
    if (!mounted) return;
    setState(() {
      _busy = '';
      if (r.ok) _result = r.data;
    });
    if (!r.ok) return showEmbassyError(context, r.error!);
  }

  Future<void> _trigger({required bool dry}) async {
    final res = _result;
    if (res == null) return;
    setState(() {
      _busy = dry ? 'dry' : 'run';
      _started = false;
      if (!dry) _liveEvents.clear();
    });
    final r = await NodeScope.of(context)
        .session
        .api
        .triggerAssignment(res.assignmentId, dryRun: dry);
    if (!mounted) return;
    setState(() {
      _busy = '';
      if (r.ok && dry && r.data != null) _result = r.data;
      if (r.ok && !dry) _started = true;
    });
    if (!r.ok) return showEmbassyError(context, r.error!);
    if (dry) return _followDryRun();
    AppSnackBar.success(context, context.l10n.embassyBindRunStarted);
  }

  @override
  Widget build(BuildContext context) {
    final l = context.l10n;
    final tools = _tools;
    final res = _result;
    return Column(
      crossAxisAlignment: CrossAxisAlignment.stretch,
      children: [
        if (_loadError case final e?)
          EmbassyErrorNote(e, onRetry: _load)
        else if (tools == null || (tools.isEmpty && _busy.isEmpty))
          InlineNote(l.embassyBindNoTools, tone: NoteTone.warn)
        else
          for (final t in tools)
            ListRow(
              adaptiveTrailing: true,
              title: t.name,
              subtitle: [t.service, t.description]
                  .where((s) => s.isNotEmpty)
                  .join(' · '),
              trailing: ToggleSwitch(
                value: _allow.contains(t.name),
                semanticLabel: t.name,
                onChanged: res != null
                    ? null
                    : (v) => setState(
                          () => v ? _allow.add(t.name) : _allow.remove(t.name),
                        ),
              ),
            ),
        const Gap(AppSpacing.x12),
        Wrap(
          spacing: AppSpacing.x12,
          runSpacing: AppSpacing.x8,
          children: [
            SizedBox(
              width: 160,
              child: AppTextField(
                controller: _turns,
                label: l.embassyBindMaxTurns,
                keyboardType: TextInputType.number,
                dense: true,
                enabled: res == null,
              ),
            ),
            SizedBox(
              width: 220,
              child: AppTextField(
                controller: _cron,
                label: l.embassyBindCron,
                dense: true,
                enabled: res == null,
              ),
            ),
            SizedBox(
              width: 280,
              child: AppTextField(
                controller: _title,
                label: l.embassyBindTitle,
                dense: true,
                enabled: res == null,
              ),
            ),
          ],
        ),
        const Gap(AppSpacing.x12),
        if (res == null)
          Align(
            alignment: Alignment.centerLeft,
            child: PrimaryButton(
              label: l.embassyBindCta,
              isLoading: _busy == 'bind',
              onPressed: _busy.isEmpty && _allow.isNotEmpty ? _bind : null,
            ),
          )
        else ...[
          NodeDryRunVerdict(result: res),
          const Gap(AppSpacing.x12),
          if (_started && _liveEvents.isNotEmpty) ...[
            NodeRunLiveProgress(
              events: _liveEvents,
              running: _liveEvents.last.type != 'run.finished' &&
                  _liveEvents.last.type != 'run.failed',
            ),
            const Gap(AppSpacing.x12),
          ],
          Wrap(
            spacing: AppSpacing.x12,
            runSpacing: AppSpacing.x8,
            children: [
              PrimaryButton(
                label: l.embassyBindRunNow,
                isLoading: _busy == 'run',
                onPressed: res.enabled && _busy.isEmpty
                    ? () => _trigger(dry: false)
                    : null,
              ),
              SecondaryButton(
                label: l.embassyBindDryRunAgain,
                isLoading: _busy == 'dry',
                onPressed: _busy.isEmpty ? () => _trigger(dry: true) : null,
              ),
              TextLinkButton(
                label: l.embassyBindSeeRuns,
                onPressed: () =>
                    context.pushNode('/jobs?assignment=${res.assignmentId}'),
              ),
            ],
          ),
        ],
      ],
    );
  }
}
