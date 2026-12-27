// One report's way from the run to the other organisation, drawn the same on
// the run page and in the panel of the Jobs page.
import 'dart:async';

import 'package:agent_tale_core/agent_tale_core.dart';
import 'package:flutter/material.dart';

import '../../../../model/node/node_models.dart';
import '../../../../model/node/node_run_models.dart';
import '../jobs/node_run_widgets.dart';
import '../shell/node_scope.dart';
import 'node_delivery_path.dart';

/// Time since [since], counting while it is on screen.
class NodeElapsed extends StatefulWidget {
  const NodeElapsed({super.key, required this.since, this.step = ''});
  final DateTime since;

  /// What is happening right now, shown before the time.
  final String step;

  @override
  State<NodeElapsed> createState() => _NodeElapsedState();
}

class _NodeElapsedState extends State<NodeElapsed> {
  late final Timer _tick;

  @override
  void initState() {
    super.initState();
    _tick = Timer.periodic(AppAnimations.clockTick, (_) => setState(() {}));
  }

  @override
  void dispose() {
    _tick.cancel();
    super.dispose();
  }

  @override
  Widget build(BuildContext context) {
    final past = DateTime.now().difference(widget.since);
    final seconds = past.isNegative ? 0 : past.inSeconds;
    final clock =
        '${seconds ~/ 60}:${(seconds % 60).toString().padLeft(2, '0')}';
    return Text(
      [if (widget.step.isNotEmpty) widget.step, clock].join(' · '),
      style: context.type.body.copyWith(color: context.colors.textM),
    );
  }
}

/// Ran → checked → approved → on chain → delivered. It stops at the step that
/// ended the report. [last] is the newest live event of a running report.
List<DeliveryStep> reportPathSteps(
  BuildContext context,
  NodeRun r, {
  NodeEvent? last,
  Widget? approval,
}) {
  final l = context.l10n;
  if (r.running) {
    final turn = last?.refs['turn'] ?? last?.refs['turns'] ?? '';
    return [
      DeliveryStep(
        l.embassyPathRunning,
        '',
        DeliveryStepState.waiting,
        child: NodeElapsed(
          since: r.startedAt ?? DateTime.now(),
          step: turn.isNotEmpty
              ? l.embassyRunLiveTurnNum(turn)
              : last == null
                  ? ''
                  : nodeRunLiveEventLabel(context, last),
        ),
      ),
      for (final title in [
        l.embassyPathCheckedNext,
        // A dry run ends with its checks.
        if (!r.dryRun) ...[
          l.embassyPathApprovedNext,
          l.embassyPathOnChainNext,
          l.embassyPathDeliveredNext,
        ],
      ])
        DeliveryStep(title, '', DeliveryStepState.waiting),
    ];
  }

  final steps = [
    DeliveryStep(
      l.embassyPathRan,
      nodeDateTime(context, r.finishedAt ?? r.startedAt),
      DeliveryStepState.done,
    ),
  ];
  DeliveryStep problem(String title, String detail) =>
      DeliveryStep(title, detail, DeliveryStepState.problem);
  // A report that was approved failed on its way out, not in its checks.
  final wasApproved = r.anchorTx.isNotEmpty || r.approvedHash.isNotEmpty;
  if (r.failed && !wasApproved) {
    return [
      problem(
        l.embassyRunStateFailed,
        r.failureReason.isEmpty ? r.lastError : nodeRunFailure(context, r),
      ),
    ];
  }
  if (r.state == 'tampered') {
    return [...steps, problem(l.embassyRunStateTampered, '')];
  }
  steps.add(DeliveryStep(l.embassyPathChecked, '', DeliveryStepState.done));
  if (r.dryRun || r.state == 'dry_run') return steps;
  if (r.state == 'void') {
    return [...steps, problem(l.embassyRunStateVoid, r.voidReason)];
  }
  if (r.state == 'rejected') {
    return [...steps, problem(l.embassyRunStateRejected, '')];
  }
  final waiting = r.pendingApproval;
  final onChain = r.anchorTx.isNotEmpty ||
      r.state == 'delivering' ||
      r.state == 'delivered';
  return [
    ...steps,
    DeliveryStep(
      waiting ? l.embassyPathApprovedNext : l.embassyPathApproved,
      waiting ? l.embassyPathWaitingOfficer : '',
      waiting ? DeliveryStepState.waiting : DeliveryStepState.done,
      child: waiting ? approval : null,
    ),
    DeliveryStep(
      onChain ? l.embassyPathOnChain : l.embassyPathOnChainNext,
      '',
      onChain ? DeliveryStepState.done : DeliveryStepState.waiting,
      tx: r.anchorTx,
    ),
    DeliveryStep(
      r.state == 'delivered'
          ? l.embassyPathDelivered
          : l.embassyPathDeliveredNext,
      r.failed ? r.lastError : '',
      r.failed
          ? DeliveryStepState.problem
          : r.state == 'delivered'
              ? DeliveryStepState.done
              : DeliveryStepState.waiting,
    ),
  ];
}

/// Opens the review of a report that waits for this wallet's decision.
Widget? nodeGoToApproval(BuildContext context, NodeRun r) =>
    r.pendingApproval &&
            NodeScope.of(context).session.roles.contains(NodeRole.officer)
        ? Align(
            alignment: Alignment.centerLeft,
            child: PrimaryButton(
              label: context.l10n.embassyPathGoToApproval,
              icon: LineIconGlyph.verified,
              onPressed: () => context.pushNode(
                '/approvals/${Uri.encodeComponent(r.id)}',
              ),
            ),
          )
        : null;
