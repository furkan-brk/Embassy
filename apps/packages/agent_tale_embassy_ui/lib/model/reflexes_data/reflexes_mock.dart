// UI-only mock data for the Reflexes surface (v3.29 redesign, mockup 989–1220).
// Always-on automations: Stimulus → Perception → Cognition → Reaction.
// No backend yet — this file is the single wiring seam for a future
// Reflex-engine sprint.

import 'package:agent_tale_core/agent_tale_core.dart';
import 'package:flutter/material.dart';

// Status vocabulary matches the handoff design: ARMED (green) · FIRING (red,
// pulsing) · PAUSED (muted) · IDLE (blue).
enum ReflexStatus { armed, firing, paused, idle }

class ReflexMock {
  final String name;
  final String trigger; // e.g. "WEBHOOK · STRIPE"
  final String when; // human sentence of the condition
  final LineIconGlyph icon;
  final Color accent;
  final ReflexStatus status;
  final String lastFired;
  final int fires;
  final List<double> spark; // normalized 0..1 sparkline points

  const ReflexMock({
    required this.name,
    required this.trigger,
    required this.when,
    required this.icon,
    required this.accent,
    required this.status,
    required this.lastFired,
    required this.fires,
    required this.spark,
  });
}

// Trigger labels lead with the trigger TYPE (WEBHOOK / ON-CHAIN / SCHEDULE /
// EVENT) so the dashboard's type filters key off the prefix.
const kReflexesMock = [
  ReflexMock(
    name: 'Refund Reflex',
    trigger: 'WEBHOOK · STRIPE',
    when: 'When Stripe charge.refunded → Claude decides → Run Issue Refund.',
    icon: LineIconGlyph.plug,
    accent: Color(0xFF5A7596),
    status: ReflexStatus.armed,
    lastFired: '2m ago',
    fires: 1284,
    spark: [.2, .4, .3, .7, .5, .9, .6, .8],
  ),
  ReflexMock(
    name: 'Whale Alert',
    trigger: 'ON-CHAIN · TRANSFER',
    when: 'When transfer > 50 ETH → Notify #treasury + tag wallet.',
    icon: LineIconGlyph.link,
    accent: Color(0xFFE0B24A),
    status: ReflexStatus.firing,
    lastFired: '4s ago',
    fires: 36,
    spark: [.1, .3, .2, .6, .4, .5, .9, 1.0],
  ),
  ReflexMock(
    name: 'Nightly Reconcile',
    trigger: 'SCHEDULE · NIGHTLY',
    when: 'When cron 0 2 * * * → Reconcile the on-chain ledger.',
    icon: LineIconGlyph.clock,
    accent: Color(0xFF97A653),
    status: ReflexStatus.armed,
    lastFired: '9h ago',
    fires: 412,
    spark: [.5, .5, .6, .4, .6, .5, .7, .6],
  ),
  ReflexMock(
    name: 'CVE Triage',
    trigger: 'EVENT · GITHUB',
    when: 'When a GitHub advisory lands → Claude triages severity → route.',
    icon: LineIconGlyph.bell,
    accent: Color(0xFFB09AC0),
    status: ReflexStatus.idle,
    lastFired: '1d ago',
    fires: 88,
    spark: [.2, .2, .1, .3, .2, .1, .2, .1],
  ),
  ReflexMock(
    name: 'Churn Rescue',
    trigger: 'SCHEDULE · DAILY',
    when: 'When daily 9am → Draft a win-back offer, await approval.',
    icon: LineIconGlyph.clock,
    accent: Color(0xFF6FA257),
    status: ReflexStatus.paused,
    lastFired: '3d ago',
    fires: 54,
    spark: [.4, .3, .4, .5, .2, .0, .0, .0],
  ),
  ReflexMock(
    name: 'Support Router',
    trigger: 'WEBHOOK · ZENDESK',
    when: 'When Zendesk ticket.created → classify, tag, route to queue.',
    icon: LineIconGlyph.plug,
    accent: Color(0xFF5A7596),
    status: ReflexStatus.armed,
    lastFired: '11m ago',
    fires: 2041,
    spark: [.3, .5, .4, .6, .7, .5, .6, .8],
  ),
];

// ── Monitor mock (Refund Reflex) ─────────────────────────────────────────────

class ReflexStatMock {
  final String label;
  final String value;
  final String sub;

  /// Which token to tint the value with: 'gold' | 'success' | 'error' | null.
  final String? tint;
  const ReflexStatMock(this.label, this.value, this.sub, [this.tint]);
}

// Values are the exact `stats` array from Reflexes.dc.html renderVals().
const kReflexStatsMock = [
  ReflexStatMock('Total fires', '1,284', '+38 today'),
  ReflexStatMock('Success rate', '97.2%', 'last 30 days', 'success'),
  ReflexStatMock('Avg latency', '1.8s', 'p95 · 4.1s'),
  ReflexStatMock('Credits spent', '642', 'this month', 'gold'),
  ReflexStatMock('Last fired', '2m', '840ms · ok'),
];

class ReflexFiringMock {
  final String time;
  final String stimulus;
  final String decision;
  final String reaction;
  final String duration; // empty string = no duration shown

  /// Tag pill text ('SUCCESS' / 'AWAITING APPROVAL' / 'FAILED · retry ×2').
  final String tag;

  /// Which token tints the pill, timeline dot and reaction label:
  /// 'success' | 'gold' | 'primary'.
  final String tint;

  const ReflexFiringMock({
    required this.time,
    required this.stimulus,
    required this.decision,
    required this.reaction,
    required this.duration,
    required this.tag,
    required this.tint,
  });
}

// The exact `firings` array from Reflexes.dc.html renderVals().
const kReflexFiringsMock = [
  ReflexFiringMock(
    time: '14:22:08',
    stimulus: 'charge.refunded',
    decision: 'Refund approved · amount \$48 ≤ \$200',
    reaction: 'Ran Issue Refund Legend · 6 steps',
    duration: '840ms',
    tag: 'SUCCESS',
    tint: 'success',
  ),
  ReflexFiringMock(
    time: '14:08:51',
    stimulus: 'charge.refunded',
    decision: 'Held for review · amount \$1,240 > \$200',
    reaction: 'Paused — waiting on @merlin',
    duration: '',
    tag: 'AWAITING APPROVAL',
    tint: 'gold',
  ),
  ReflexFiringMock(
    time: '13:44:12',
    stimulus: 'charge.refunded',
    decision: 'Refund approved · amount \$19 ≤ \$200',
    reaction: 'Ran Issue Refund Legend · 6 steps',
    duration: '910ms',
    tag: 'SUCCESS',
    tint: 'success',
  ),
  ReflexFiringMock(
    time: '12:59:30',
    stimulus: 'charge.refunded',
    decision: 'Connector timeout reaching Stripe',
    reaction: 'Retried twice, then failed',
    duration: '5.2s',
    tag: 'FAILED · retry ×2',
    tint: 'primary',
  ),
  ReflexFiringMock(
    time: '12:30:02',
    stimulus: 'charge.refunded',
    decision: 'Refund approved · amount \$76 ≤ \$200',
    reaction: 'Ran Issue Refund Legend · 6 steps',
    duration: '790ms',
    tag: 'SUCCESS',
    tint: 'success',
  ),
];

class ReflexStageMock {
  final String label;
  final String ms;
  final double pct; // 0..1 of total
  const ReflexStageMock(this.label, this.ms, this.pct);
}

// The exact `stages` array from Reflexes.dc.html renderVals().
const kReflexStagesMock = [
  ReflexStageMock('Stimulus', '40ms', .04),
  ReflexStageMock('Perception', '320ms', .27),
  ReflexStageMock('Cognition', '1.2s', 1.0),
  ReflexStageMock('Reaction', '240ms', .20),
];

// ── Builder mock ─────────────────────────────────────────────────────────────

// Node cards on the builder canvas — positions/labels are the exact NODE_DEFS
// values from Reflexes.dc.html (940x340 stage, node width 172 / height 70).
const double kReflexNodeWidth = 172;
const double kReflexNodeHeight = 70;
const double kReflexCanvasWidth = 940;
const double kReflexCanvasHeight = 340;

class ReflexNodeMock {
  final String badge; // STIMULUS / PERCEPTION / COGNITION / REACTION
  final String label;
  final String? sub;
  final LineIconGlyph icon;
  final Color accent;
  final double x; // canvas position (design coords)
  final double y;

  /// Inspector copy for this node (insMap in the reference).
  final String inspectorTitle;
  final String inspectorDesc;

  const ReflexNodeMock({
    required this.badge,
    required this.label,
    this.sub,
    required this.icon,
    required this.accent,
    required this.x,
    required this.y,
    required this.inspectorTitle,
    required this.inspectorDesc,
  });
}

const kReflexBuilderNodesMock = [
  ReflexNodeMock(
    badge: 'STIMULUS',
    label: 'Webhook received',
    sub: 'stripe · charge.refunded',
    icon: LineIconGlyph.bolt,
    accent: Color(0xFF5A7596),
    x: 20,
    y: 150,
    inspectorTitle: 'Stimulus',
    inspectorDesc:
        'What fires this reflex. A Stripe webhook delivers charge events to the arc.',
  ),
  ReflexNodeMock(
    badge: 'PERCEPTION',
    label: 'Fetch order + customer',
    icon: LineIconGlyph.eye,
    accent: Color(0xFF97A653),
    x: 252,
    y: 54,
    inspectorTitle: 'Perception',
    inspectorDesc:
        'Gather context before deciding. Reads run in parallel and feed Cognition.',
  ),
  ReflexNodeMock(
    badge: 'COGNITION',
    label: 'Claude decides: refund?',
    sub: 'true · false',
    icon: LineIconGlyph.brain,
    accent: Color(0xFFE0B24A),
    x: 484,
    y: 176,
    inspectorTitle: 'Cognition',
    inspectorDesc:
        'Claude evaluates the condition and picks a branch using the gathered context.',
  ),
  ReflexNodeMock(
    badge: 'REACTION',
    label: 'Run Legend: Issue Refund',
    icon: LineIconGlyph.burst,
    accent: Color(0xFFCF4332),
    x: 716,
    y: 70,
    inspectorTitle: 'Reaction',
    inspectorDesc:
        'What the reflex does when Cognition resolves true. Runs durably with retries.',
  ),
];

class ReflexReadMock {
  final String tool;
  final String call;
  final LineIconGlyph icon;
  const ReflexReadMock(this.tool, this.call, this.icon);
}

const kReflexReadsMock = [
  ReflexReadMock('Stripe', 'charges.retrieve(id)', LineIconGlyph.plug),
  ReflexReadMock('Stripe', 'customers.retrieve(id)', LineIconGlyph.eye),
  ReflexReadMock('Postgres', 'select * from orders…', LineIconGlyph.db),
];

/// Demo field values shown in the builder inspector and monitor — mock
/// CONTENT (FRONTEND_RULES §5.1: not l10n), kept here with the rest of the mock.
const kReflexMockName = 'Refund Reflex';
const kReflexMockSource = 'Webhook · Stripe';
const kReflexMockEvent = 'charge.refunded';
const kReflexMockSecret = 'whsec_••••••••••3f9a';
const kReflexMockModel = 'Claude Opus 4.8';
const kReflexMockAction = 'Run Legend';
const kReflexMockTarget = 'Issue Refund';
const kReflexMockTargetNodes = '6 nodes';
const kReflexMockRetry = '3× · backoff 2m';
const kReflexMockLastFiring = 'Last firing · 840ms total';
