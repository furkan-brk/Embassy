// Run pieces of the node app (F-UI-12): state, list rows, the value-free
// tool trace, the dry-run verdict and the agent binding form.
import 'package:agent_tale_core/agent_tale_core.dart';
import 'package:flutter/material.dart';
import 'package:go_router/go_router.dart';

import '../../../model/node/node_fed_models.dart';
import '../../../model/node/node_models.dart';
import '../../../model/node/node_ops_models.dart';
import '../../../model/node/node_run_models.dart';
import '../../../service/node/node_api_ops.dart';
import '../../../service/node/node_api_runs.dart';
import 'embassy_error_note.dart';
import 'node_agreement_widgets.dart';
import 'node_role_labels.dart';
import 'node_scope.dart';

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
      'running' ||
      'pending_approval' ||
      'anchoring' ||
      'delivering' =>
        c.warning,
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
    _ => reason,
  };
}

class NodeRunStatePill extends StatelessWidget {
  const NodeRunStatePill(this.run, {super.key});
  final NodeRun run;

  @override
  Widget build(BuildContext context) => StatusPill(
        label: nodeRunStateLabel(context, run.state),
        color: nodeRunStateColor(context.colors, run.state),
        pulse: run.running,
      );
}

class NodeRunRow extends StatelessWidget {
  const NodeRunRow({super.key, required this.run, this.onTap});
  final NodeRun run;
  final VoidCallback? onTap;

  @override
  Widget build(BuildContext context) {
    final l = context.l10n;
    final r = run;
    return ListRow(
      title: shortAddress(r.id),
      subtitle: [
        l.embassyRunAssignment(r.assignmentId),
        if (r.dryRun) l.embassyRunStateDryRun,
        l.embassyRunToolCalls(r.toolCallCount),
        nodeDate(context, r.startedAt),
        if (r.failureReason.isNotEmpty)
          nodeFailureLabel(context, r.failureReason),
      ].join(' · '),
      trailing: NodeRunStatePill(r),
      onTap: onTap,
    );
  }
}

/// Every tool call in order, by digest, size, latency and error kind.
class NodeRunTrace extends StatelessWidget {
  const NodeRunTrace({super.key, required this.calls});
  final List<NodeToolCall> calls;

  @override
  Widget build(BuildContext context) {
    final l = context.l10n;
    final c = context.colors;
    if (calls.isEmpty) return InlineNote(l.embassyRunNoCalls);
    return Column(
      crossAxisAlignment: CrossAxisAlignment.stretch,
      children: [
        for (final (i, call) in calls.indexed)
          ListRow(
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
                ? StatusPill(
                    label:
                        call.err.isNotEmpty ? call.err : l.embassyRunCallError,
                    color: c.error,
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
            nodeFailureLabel(context, run.failureReason),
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
  final _turns = TextEditingController(text: '8');
  final _cron = TextEditingController();
  final _title = TextEditingController();
  List<NodeTool>? _tools;
  final _allow = <String>{};
  NodeBindResult? _result;
  NodeError? _error;
  String _busy = '';
  bool _started = false;

  @override
  void didChangeDependencies() {
    super.didChangeDependencies();
    if (_tools == null) _load();
  }

  @override
  void dispose() {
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
      _error = r.error;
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
      _error = null;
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
      _error = r.error;
      if (r.ok) _result = r.data;
    });
  }

  Future<void> _trigger({required bool dry}) async {
    final res = _result;
    if (res == null) return;
    setState(() {
      _busy = dry ? 'dry' : 'run';
      _error = null;
      _started = false;
    });
    final r = await NodeScope.of(context)
        .session
        .api
        .triggerAssignment(res.assignmentId, dryRun: dry);
    if (!mounted) return;
    setState(() {
      _busy = '';
      _error = r.error;
      if (r.ok && dry && r.data != null) _result = r.data;
      if (r.ok && !dry) _started = true;
    });
  }

  @override
  Widget build(BuildContext context) {
    final l = context.l10n;
    final tools = _tools;
    final res = _result;
    return Column(
      crossAxisAlignment: CrossAxisAlignment.stretch,
      children: [
        if (_error != null) EmbassyErrorNote(_error!),
        if (tools == null || (tools.isEmpty && _busy.isEmpty && _error == null))
          InlineNote(l.embassyBindNoTools, tone: NoteTone.warn)
        else
          for (final t in tools)
            ListRow(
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
          if (_started) InlineNote(l.embassyBindRunStarted, tone: NoteTone.ok),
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
                    context.push('/runs?assignment=${res.assignmentId}'),
              ),
            ],
          ),
        ],
      ],
    );
  }
}
