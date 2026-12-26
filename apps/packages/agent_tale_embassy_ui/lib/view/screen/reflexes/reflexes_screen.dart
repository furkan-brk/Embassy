// Reflexes (v3.29 redesign, UI-only) — always-on automations that react on
// their own: Stimulus → Perception → Cognition → Reaction. Three internal
// views (dashboard / builder / monitor) switched in-screen, all fed from
// reflexes_mock.dart. No backend yet. Dashboard + monitor use the editorial
// module primitives (redesign-2026-10); the builder stays a full-bleed
// canvas with its own Scaffold.

import 'dart:async';

import 'package:agent_tale_core/agent_tale_core.dart';
import 'package:agent_tale_core/widgets/app_pressable.dart';
import 'package:agent_tale_embassy_ui/model/reflexes_data/reflexes_mock.dart';
import 'package:flutter/material.dart';
import 'package:path_drawing/path_drawing.dart';

enum _ReflexView { dashboard, builder, monitor }

/// Groups an integer with commas (1284 → "1,284") for mono display counts.
String _grouped(int n) => n
    .toString()
    .replaceAllMapped(RegExp(r'(\d)(?=(\d{3})+$)'), (m) => '${m[1]},');

class ReflexesScreen extends StatefulWidget {
  const ReflexesScreen({super.key});

  @override
  State<ReflexesScreen> createState() => _ReflexesScreenState();
}

class _ReflexesScreenState extends State<ReflexesScreen> {
  _ReflexView _view = _ReflexView.dashboard;
  String _filter = 'All';
  int _selectedNode = 2; // builder inspector defaults to Cognition
  final Map<int, bool> _armed = {
    for (var i = 0; i < kReflexesMock.length; i++)
      i: kReflexesMock[i].status != ReflexStatus.paused,
  };

  @override
  Widget build(BuildContext context) {
    // The builder is a full-bleed canvas editor (CanvasPage); the dashboard
    // and monitor are ordinary module pages.
    if (_view == _ReflexView.builder) {
      return CanvasPage(
        child: _Builder(
          selectedNode: _selectedNode,
          onSelectNode: (i) => setState(() => _selectedNode = i),
          onBack: () => setState(() => _view = _ReflexView.dashboard),
          onDryRun: () => setState(() => _view = _ReflexView.monitor),
        ),
      );
    }
    return ModulePage(
      maxWidth: AppSizing.pageMaxWide,
      child: switch (_view) {
        _ReflexView.dashboard => _Dashboard(
            filter: _filter,
            armed: _armed,
            onFilter: (f) => setState(() => _filter = f),
            // Demo data: arming changed only local state, so it is off.
            onToggle: null,
            onOpenBuilder: () => setState(() => _view = _ReflexView.builder),
            onOpenMonitor: () => setState(() => _view = _ReflexView.monitor),
          ),
        _ReflexView.monitor || _ReflexView.builder => _Monitor(
            onBack: () => setState(() => _view = _ReflexView.dashboard),
          ),
      },
    );
  }
}

// ═══════════════════════ DASHBOARD ═══════════════════════

class _Dashboard extends StatelessWidget {
  final String filter;
  final Map<int, bool> armed;
  final ValueChanged<String> onFilter;
  final void Function(int, bool)? onToggle;
  final VoidCallback onOpenBuilder;
  final VoidCallback onOpenMonitor;

  const _Dashboard({
    required this.filter,
    required this.armed,
    required this.onFilter,
    required this.onToggle,
    required this.onOpenBuilder,
    required this.onOpenMonitor,
  });

  static const _filters = ['All', 'Webhook', 'Schedule', 'Event', 'On-chain'];

  bool _matches(ReflexMock r) => switch (filter) {
        'Webhook' => r.trigger.startsWith('WEBHOOK'),
        'Schedule' => r.trigger.startsWith('SCHEDULE'),
        'Event' => r.trigger.startsWith('EVENT'),
        'On-chain' => r.trigger.startsWith('ON-CHAIN'),
        _ => true,
      };

  /// Filter keys stay English (they match the mock trigger prefixes); only
  /// the visible label is localised.
  String _filterLabel(BuildContext context, String f) => switch (f) {
        'Webhook' => context.l10n.reflexFilterWebhook,
        'Schedule' => context.l10n.reflexFilterSchedule,
        'Event' => context.l10n.reflexFilterEvent,
        'On-chain' => context.l10n.reflexFilterOnChain,
        _ => context.l10n.reflexFilterAll,
      };

  @override
  Widget build(BuildContext context) {
    final c = context.colors;
    final shown = <(int, ReflexMock)>[
      for (var i = 0; i < kReflexesMock.length; i++)
        if (_matches(kReflexesMock[i])) (i, kReflexesMock[i]),
    ];

    return Column(
      crossAxisAlignment: CrossAxisAlignment.stretch,
      children: [
        ModulePageHeader(
          eyebrow: context.l10n.reflexKicker,
          title: context.l10n.reflexTitle,
          subtitle: context.l10n.reflexSubtitle,
          tag: const PhaseTag(),
          ctaLabel: context.l10n.reflexNewButton,
          onCta: onOpenBuilder,
        ),
        const Gap(AppSpacing.x16),
        DemoDataBanner(detail: context.l10n.reflexDemoDetail),
        const Gap(AppSpacing.x24),
        // Filter chips — a true filter, so chips rather than tabs.
        PageToolbar(
          filters: [
            for (final f in _filters)
              AppChip(
                label: _filterLabel(context, f),
                selected: filter == f,
                accentColor: c.gold,
                onTap: () => onFilter(f),
              ),
          ],
        ),
        const Gap(AppSpacing.x20),
        if (shown.isEmpty)
          ModuleStateView(
            kind: ModuleStateKind.empty,
            eyebrow: context.l10n.reflexKicker,
            message: context.l10n.searchNoResultsTitle(
              _filterLabel(context, filter),
            ),
            actionLabel:
                filter == _filters.first ? null : context.l10n.searchClear,
            onAction: filter == _filters.first
                ? null
                : () => onFilter(_filters.first),
          )
        else
          GridView.builder(
            shrinkWrap: true,
            physics: const NeverScrollableScrollPhysics(),
            gridDelegate: const SliverGridDelegateWithMaxCrossAxisExtent(
              maxCrossAxisExtent: 380,
              crossAxisSpacing: AppSpacing.x16,
              mainAxisSpacing: AppSpacing.x16,
              mainAxisExtent: 196,
            ),
            itemCount: shown.length,
            itemBuilder: (_, i) {
              final (idx, r) = shown[i];
              return _ReflexCard(
                reflex: r,
                armed: armed[idx] ?? false,
                onToggle: null,
                // Only the sample with a monitor (Refund Reflex) opens one;
                // the others used to open that same page under a wrong name.
                onOpen: r.name == kReflexMockName ? onOpenMonitor : null,
              );
            },
          ),
      ],
    );
  }
}

class _ReflexCard extends StatelessWidget {
  final ReflexMock reflex;
  final bool armed;
  final ValueChanged<bool>? onToggle;
  final VoidCallback? onOpen;

  const _ReflexCard({
    required this.reflex,
    required this.armed,
    required this.onToggle,
    required this.onOpen,
  });

  @override
  Widget build(BuildContext context) {
    final c = context.colors;
    final (statusLabel, statusColor, pulse) = !armed
        ? (context.l10n.reflexStatusPaused, c.textM, false)
        : switch (reflex.status) {
            ReflexStatus.firing => (
                context.l10n.reflexStatusFiring,
                c.primary,
                true
              ),
            ReflexStatus.idle => (context.l10n.reflexStatusIdle, c.info, false),
            _ => (context.l10n.reflexStatusArmed, c.success, false),
          };

    return HoverCard(
      onTap: onOpen,
      padding: const EdgeInsets.all(AppSpacing.lg),
      semanticLabel: context.l10n.reflexCardSemantic(reflex.name),
      child: Column(
        crossAxisAlignment: CrossAxisAlignment.start,
        children: [
          Row(
            children: [
              Container(
                width: 38,
                height: 38,
                decoration: BoxDecoration(
                  color: c.plate,
                  borderRadius: BorderRadius.circular(AppRadius.sm),
                  border:
                      Border.all(color: reflex.accent.withValues(alpha: 0.3)),
                ),
                alignment: Alignment.center,
                child: LineIcon(reflex.icon, color: reflex.accent, size: 18),
              ),
              const SizedBox(width: AppSpacing.x11),
              Expanded(
                child: Column(
                  crossAxisAlignment: CrossAxisAlignment.start,
                  children: [
                    Text(
                      reflex.name,
                      maxLines: 1,
                      overflow: TextOverflow.ellipsis,
                      style: context.text.titleSmall!.copyWith(
                        color: c.textH,
                        fontWeight: FontWeight.w600,
                      ),
                    ),
                    Text(
                      reflex.trigger,
                      style: context.text.labelSmall!.copyWith(
                        color: c.textM,
                        fontWeight: FontWeight.w700,
                        letterSpacing: 1.4,
                      ),
                    ),
                  ],
                ),
              ),
              StatusPill(label: statusLabel, color: statusColor, pulse: pulse),
            ],
          ),
          const SizedBox(height: AppSpacing.md),
          Expanded(
            child: Text(
              reflex.when,
              maxLines: 3,
              overflow: TextOverflow.ellipsis,
              style: context.type.small.copyWith(height: 1.45),
            ),
          ),
          Container(
            padding: const EdgeInsets.only(top: AppSpacing.x11),
            decoration: BoxDecoration(
              border: Border(top: BorderSide(color: c.hairline)),
            ),
            child: Row(
              children: [
                LineIcon(LineIconGlyph.clock, size: 13, color: c.textM),
                const SizedBox(width: AppSpacing.x5),
                Flexible(
                  child: Text(
                    reflex.lastFired,
                    maxLines: 1,
                    overflow: TextOverflow.ellipsis,
                    style: context.text.bodySmall!.copyWith(color: c.textM),
                  ),
                ),
                const SizedBox(width: AppSpacing.x10),
                Text(
                  context.l10n.reflexFireCount(_grouped(reflex.fires)),
                  style: context.monoWith(size: 11, color: c.textB),
                ),
                const Spacer(),
                SizedBox(
                  width: 40,
                  height: 18,
                  child: CustomPaint(
                    painter: _SparkPainter(
                      points: reflex.spark,
                      color: reflex.accent,
                    ),
                  ),
                ),
                const SizedBox(width: AppSpacing.sm),
                ToggleSwitch(
                  value: armed,
                  semanticLabel: context.l10n.reflexArmSemantic(reflex.name),
                  activeColor: c.success,
                  onChanged: onToggle,
                ),
              ],
            ),
          ),
        ],
      ),
    );
  }
}

class _SparkPainter extends CustomPainter {
  final List<double> points;
  final Color color;
  const _SparkPainter({required this.points, required this.color});

  @override
  void paint(Canvas canvas, Size size) {
    if (points.length < 2) return;
    final paint = Paint()
      ..color = color
      ..style = PaintingStyle.stroke
      ..strokeWidth = 1.6
      ..strokeCap = StrokeCap.round;
    final path = Path();
    for (var i = 0; i < points.length; i++) {
      final x = size.width * i / (points.length - 1);
      final y = size.height * (1 - points[i].clamp(0.0, 1.0));
      i == 0 ? path.moveTo(x, y) : path.lineTo(x, y);
    }
    canvas.drawPath(path, paint);
  }

  @override
  bool shouldRepaint(_SparkPainter old) =>
      old.points != points || old.color != color;
}

// ═══════════════════════ BUILDER ═══════════════════════

class _Builder extends StatefulWidget {
  final int selectedNode;
  final ValueChanged<int> onSelectNode;
  final VoidCallback onBack;
  final VoidCallback onDryRun;

  const _Builder({
    required this.selectedNode,
    required this.onSelectNode,
    required this.onBack,
    required this.onDryRun,
  });

  @override
  State<_Builder> createState() => _BuilderState();
}

class _BuilderState extends State<_Builder> {
  // The reflex name is an inline-editable input in the reference toolbar.
  final _nameCtrl = TextEditingController(text: kReflexMockName);

  @override
  void dispose() {
    _nameCtrl.dispose();
    super.dispose();
  }

  @override
  Widget build(BuildContext context) {
    final c = context.colors;
    final width = MediaQuery.sizeOf(context).width;
    final wide = width >= AppBreakpoints.medium;

    return Column(
      children: [
        // Toolbar — 34px square back button · reflex glyph · editable name ·
        // ARMED pill · Dry run (gold tint) · Save (primary), per the reference.
        Container(
          padding: const EdgeInsets.symmetric(
            horizontal: AppSpacing.x22,
            vertical: AppSpacing.x13,
          ),
          decoration: BoxDecoration(
            color: c.surface,
            border: Border(bottom: BorderSide(color: c.hairline)),
          ),
          child: Row(
            children: [
              AppIconButton(
                icon: LineIconGlyph.arrowL,
                framed: true,
                tooltip: context.l10n.reflexBackToReflexes,
                onPressed: widget.onBack,
              ),
              const SizedBox(width: AppSpacing.md),
              LineIcon(LineIconGlyph.reflex, size: 18, color: c.primary),
              const SizedBox(width: AppSpacing.md),
              Flexible(
                child: ConstrainedBox(
                  constraints: const BoxConstraints(maxWidth: 200),
                  child: AppTextField(
                    controller: _nameCtrl,
                    fieldStyle: AppFieldStyle.bare,
                    style: context.text.titleMedium!.copyWith(
                      color: c.textH,
                      fontWeight: FontWeight.w700,
                      letterSpacing: -0.3,
                    ),
                  ),
                ),
              ),
              const SizedBox(width: AppSpacing.md),
              StatusPill(label: context.l10n.reflexArmedPill, color: c.success),
              const Spacer(),
              SecondaryButton(
                label: context.l10n.reflexDryRun,
                icon: LineIconGlyph.play,
                color: c.gold,
                onPressed: widget.onDryRun,
              ),
              const SizedBox(width: AppSpacing.x10),
              // Demo builder: nothing would be saved, so Save is off (it used
              // to just go back, implying the reflex was stored).
              PrimaryButton(
                label: context.l10n.commonSave,
                icon: LineIconGlyph.save,
                onPressed: null,
              ),
            ],
          ),
        ),
        Padding(
          padding: const EdgeInsets.fromLTRB(
            AppSpacing.x22,
            AppSpacing.x12,
            AppSpacing.x22,
            0,
          ),
          child: DemoDataBanner(detail: context.l10n.reflexDemoDetail),
        ),
        Expanded(
          child: wide
              ? Row(
                  children: [
                    Expanded(
                      child: _BuilderCanvas(
                        selected: widget.selectedNode,
                        onSelect: widget.onSelectNode,
                      ),
                    ),
                    SizedBox(
                      width: 344,
                      child: _BuilderInspector(nodeIndex: widget.selectedNode),
                    ),
                  ],
                )
              : ListView(
                  children: [
                    SizedBox(
                      height: 300,
                      child: _BuilderCanvas(
                        selected: widget.selectedNode,
                        onSelect: widget.onSelectNode,
                      ),
                    ),
                    _BuilderInspector(nodeIndex: widget.selectedNode),
                    const SizedBox(height: AppSizing.mobileNavBarInset),
                  ],
                ),
        ),
      ],
    );
  }
}

class _BuilderCanvas extends StatelessWidget {
  final int selected;
  final ValueChanged<int> onSelect;
  const _BuilderCanvas({required this.selected, required this.onSelect});

  @override
  Widget build(BuildContext context) {
    final c = context.colors;
    return ColoredBox(
      // Dot-grid backdrop — 24px grid of 1.2px dots, exactly the reference's
      // `radial-gradient(#4A3D28 70% ...) 24px 24px` canvas texture.
      color: c.bg,
      child: CustomPaint(
        painter: _CanvasDotGridPainter(
          dotColor: AppAccents.canvasDotGrid.withValues(alpha: 0.7),
        ),
        child: LayoutBuilder(
          builder: (context, cons) {
            return SingleChildScrollView(
              child: SingleChildScrollView(
                scrollDirection: Axis.horizontal,
                child: Container(
                  constraints: BoxConstraints(
                    minWidth: cons.maxWidth,
                    minHeight: cons.maxHeight,
                  ),
                  alignment: Alignment.center,
                  padding: const EdgeInsets.symmetric(
                    horizontal: AppSpacing.xl,
                    vertical: AppSpacing.x40,
                  ),
                  child: SizedBox(
                    width: kReflexCanvasWidth,
                    height: kReflexCanvasHeight,
                    child: Stack(
                      clipBehavior: Clip.none,
                      children: [
                        Positioned.fill(
                          child: CustomPaint(
                            painter: _WiresPainter(
                              selected: selected,
                              inactiveColor: c.border2,
                              activeColor: c.gold,
                            ),
                          ),
                        ),
                        for (var i = 0; i < kReflexBuilderNodesMock.length; i++)
                          Positioned(
                            left: kReflexBuilderNodesMock[i].x,
                            top: kReflexBuilderNodesMock[i].y,
                            child: _BuilderNode(
                              node: kReflexBuilderNodesMock[i],
                              selected: i == selected,
                              onTap: () => onSelect(i),
                            ),
                          ),
                      ],
                    ),
                  ),
                ),
              ),
            );
          },
        ),
      ),
    );
  }
}

class _CanvasDotGridPainter extends CustomPainter {
  final Color dotColor;
  const _CanvasDotGridPainter({required this.dotColor});

  @override
  void paint(Canvas canvas, Size size) {
    final paint = Paint()..color = dotColor;
    for (var x = 0.0; x < size.width; x += 24) {
      for (var y = 0.0; y < size.height; y += 24) {
        canvas.drawCircle(Offset(x, y), 1.2, paint);
      }
    }
  }

  @override
  bool shouldRepaint(_CanvasDotGridPainter old) => old.dotColor != dotColor;
}

/// Bezier wires between node ports. Segments touching the selected node are
/// solid gold with a soft halo; the rest are dotted (dash 1/7, round caps) —
/// matching wiresEl() in the reference exactly.
class _WiresPainter extends CustomPainter {
  final int selected;
  final Color inactiveColor;
  final Color activeColor;
  const _WiresPainter({
    required this.selected,
    required this.inactiveColor,
    required this.activeColor,
  });

  @override
  void paint(Canvas canvas, Size size) {
    for (var i = 0; i < kReflexBuilderNodesMock.length - 1; i++) {
      final a = kReflexBuilderNodesMock[i];
      final b = kReflexBuilderNodesMock[i + 1];
      final x1 = a.x + kReflexNodeWidth;
      final y1 = a.y + kReflexNodeHeight / 2;
      final x2 = b.x;
      final y2 = b.y + kReflexNodeHeight / 2;
      final dx = (x2 - x1) * 0.55;
      final path = Path()
        ..moveTo(x1, y1)
        ..cubicTo(x1 + dx, y1, x2 - dx, y2, x2, y2);

      final active = selected == i || selected == i + 1;
      if (active) {
        canvas.drawPath(
          path,
          Paint()
            ..color = activeColor.withValues(alpha: 0.22)
            ..style = PaintingStyle.stroke
            ..strokeWidth = 9,
        );
        canvas.drawPath(
          path,
          Paint()
            ..color = activeColor
            ..style = PaintingStyle.stroke
            ..strokeWidth = 3
            ..strokeCap = StrokeCap.round,
        );
      } else {
        canvas.drawPath(
          dashPath(path, dashArray: CircularIntervalList<double>([1, 7])),
          Paint()
            ..color = inactiveColor
            ..style = PaintingStyle.stroke
            ..strokeWidth = 2
            ..strokeCap = StrokeCap.round,
        );
      }
    }
  }

  @override
  bool shouldRepaint(_WiresPainter old) =>
      old.selected != selected ||
      old.inactiveColor != inactiveColor ||
      old.activeColor != activeColor;
}

class _BuilderNode extends StatelessWidget {
  final ReflexNodeMock node;
  final bool selected;
  final VoidCallback onTap;
  const _BuilderNode({
    required this.node,
    required this.selected,
    required this.onTap,
  });

  @override
  Widget build(BuildContext context) {
    final c = context.colors;
    return Semantics(
      button: true,
      selected: selected,
      label: context.l10n.reflexNodeSemantic(node.badge, node.label),
      child: MouseRegion(
        cursor: SystemMouseCursors.click,
        child: GestureDetector(
          onTap: onTap,
          child: Stack(
            clipBehavior: Clip.none,
            children: [
              Container(
                width: kReflexNodeWidth,
                padding: const EdgeInsets.symmetric(
                  horizontal: AppSpacing.x14,
                  vertical: AppSpacing.md,
                ),
                decoration: BoxDecoration(
                  color: c.card,
                  borderRadius: BorderRadius.circular(AppRadius.md),
                  // Selected node carries a 2px gold border + a 5px soft gold
                  // halo (design: `0 0 0 5px gold 14%` + drop shadow).
                  border: Border.all(
                    color: selected ? c.gold.withValues(alpha: 0.85) : c.border,
                    width: selected ? 2 : 1,
                  ),
                  boxShadow: selected
                      ? [
                          BoxShadow(
                            color: c.gold.withValues(alpha: 0.14),
                            spreadRadius: 5,
                          ),
                          ...AppShadows.md(context),
                        ]
                      : AppShadows.sm(context),
                ),
                child: Column(
                  crossAxisAlignment: CrossAxisAlignment.start,
                  children: [
                    Row(
                      children: [
                        Container(
                          padding: const EdgeInsets.symmetric(
                            horizontal: AppSpacing.x7,
                            vertical: AppSpacing.x3,
                          ),
                          decoration: BoxDecoration(
                            color: node.accent.withValues(alpha: 0.15),
                            borderRadius: BorderRadius.circular(AppRadius.xs),
                          ),
                          child: Text(
                            node.badge,
                            style: context.type.micro.copyWith(
                              color: node.accent,
                              fontWeight: FontWeight.w700,
                              letterSpacing: 1.4,
                            ),
                          ),
                        ),
                        const Spacer(),
                        LineIcon(node.icon, size: 18, color: node.accent),
                      ],
                    ),
                    const SizedBox(height: AppSpacing.x9),
                    Text(
                      node.label,
                      style: context.text.titleSmall!.copyWith(
                        color: c.textH,
                        height: 1.25,
                      ),
                    ),
                    if (node.sub != null) ...[
                      const SizedBox(height: AppSpacing.x6),
                      Text(
                        node.sub!,
                        style: context.monoWith(size: 10.5, color: c.textM),
                      ),
                    ],
                  ],
                ),
              ),
              // In/out port dots on the wire line (11px, bg fill, 2px accent
              // ring; selected node's ports get a 4px accent halo).
              Positioned(
                left: -6,
                top: kReflexNodeHeight / 2 - 5.5,
                child: _portDot(c),
              ),
              Positioned(
                left: kReflexNodeWidth - 5,
                top: kReflexNodeHeight / 2 - 5.5,
                child: _portDot(c),
              ),
            ],
          ),
        ),
      ),
    );
  }

  Widget _portDot(AppColors c) => Container(
        width: 11,
        height: 11,
        decoration: BoxDecoration(
          shape: BoxShape.circle,
          color: c.bg,
          border: Border.all(color: node.accent, width: 2),
          boxShadow: selected
              ? [
                  BoxShadow(
                    color: node.accent.withValues(alpha: 0.3),
                    spreadRadius: 4,
                  ),
                ]
              : null,
        ),
      );
}

class _BuilderInspector extends StatelessWidget {
  final int nodeIndex;
  const _BuilderInspector({required this.nodeIndex});

  @override
  Widget build(BuildContext context) {
    final c = context.colors;
    final node = kReflexBuilderNodesMock[nodeIndex];

    return DecoratedBox(
      decoration: BoxDecoration(
        color: c.surface,
        border: Border(left: BorderSide(color: c.hairline)),
      ),
      child: ListView(
        padding: const EdgeInsets.fromLTRB(
          AppSpacing.x18,
          AppSpacing.x18,
          AppSpacing.x18,
          AppSpacing.x40,
        ),
        children: [
          Row(
            children: [
              Container(
                width: 30,
                height: 30,
                decoration: BoxDecoration(
                  color: c.plate,
                  borderRadius: BorderRadius.circular(AppRadius.sm),
                  border:
                      Border.all(color: node.accent.withValues(alpha: 0.35)),
                ),
                child: LineIcon(node.icon, size: 15, color: node.accent),
              ),
              const SizedBox(width: AppSpacing.x10),
              Expanded(
                child: Column(
                  crossAxisAlignment: CrossAxisAlignment.start,
                  children: [
                    Text(node.badge, style: context.type.label),
                    Text(
                      node.inspectorTitle,
                      style: context.text.titleLarge!.copyWith(
                        color: c.textH,
                        fontWeight: FontWeight.w700,
                        letterSpacing: -0.3,
                      ),
                    ),
                  ],
                ),
              ),
            ],
          ),
          const SizedBox(height: AppSpacing.x10),
          // Per-node explainer paragraph (insDesc in the reference).
          Text(
            node.inspectorDesc,
            style: context.type.small.copyWith(height: 1.5),
          ),
          const SizedBox(height: AppSpacing.x18),
          ...switch (nodeIndex) {
            0 => _stimulusSection(context),
            1 => _perceptionSection(context),
            3 => _reactionSection(context),
            _ => _cognitionSection(context),
          },
        ],
      ),
    );
  }

  List<Widget> _sectionLabel(BuildContext context, String text, Color tick) => [
        Row(
          children: [
            Container(width: 2, height: 11, color: tick),
            const SizedBox(width: AppSpacing.x7),
            Text(
              text.toUpperCase(),
              style: context.type.label.copyWith(color: context.colors.textB),
            ),
          ],
        ),
        const SizedBox(height: AppSpacing.x11),
      ];

  Widget _fieldBox(BuildContext context, Widget child) => Container(
        height: 42,
        padding: const EdgeInsets.symmetric(horizontal: AppSpacing.x13),
        margin: const EdgeInsets.only(bottom: AppSpacing.lg),
        decoration: BoxDecoration(
          border: Border.all(color: context.colors.border),
          borderRadius: BorderRadius.circular(AppRadius.md),
          color: context.colors.bg,
        ),
        alignment: Alignment.centerLeft,
        child: child,
      );

  List<Widget> _stimulusSection(BuildContext context) {
    final c = context.colors;
    return [
      ..._sectionLabel(context, context.l10n.reflexSectionSource, c.info),
      _fieldBox(
        context,
        Row(
          children: [
            Expanded(
              child: Text(
                kReflexMockSource,
                style: context.text.bodyMedium!.copyWith(
                  color: c.textH,
                  fontWeight: FontWeight.w600,
                ),
              ),
            ),
            LineIcon(LineIconGlyph.caret, size: 18, color: c.textM),
          ],
        ),
      ),
      Text(
        context.l10n.reflexEventFilter,
        style: context.text.labelSmall!
            .copyWith(color: c.textM, fontWeight: FontWeight.w700),
      ),
      const SizedBox(height: AppSpacing.x6),
      _fieldBox(context, MonoText(kReflexMockEvent, color: c.textH)),
      Text(
        context.l10n.reflexSigningSecret,
        style: context.text.labelSmall!
            .copyWith(color: c.textM, fontWeight: FontWeight.w700),
      ),
      const SizedBox(height: AppSpacing.x6),
      _fieldBox(
        context,
        Row(
          children: [
            Expanded(child: MonoText(kReflexMockSecret, color: c.textM)),
            LineIcon(LineIconGlyph.check, size: 14, color: c.success),
          ],
        ),
      ),
    ];
  }

  List<Widget> _perceptionSection(BuildContext context) {
    final c = context.colors;
    return [
      ..._sectionLabel(context, context.l10n.reflexContextReads, c.olive),
      for (final rd in kReflexReadsMock)
        Container(
          padding: const EdgeInsets.symmetric(
            horizontal: AppSpacing.x13,
            vertical: AppSpacing.x11,
          ),
          margin: const EdgeInsets.only(bottom: AppSpacing.x9),
          decoration: BoxDecoration(
            border: Border.all(color: c.border),
            borderRadius: BorderRadius.circular(AppRadius.md),
            color: c.bg,
          ),
          child: Row(
            children: [
              Container(
                width: 26,
                height: 26,
                decoration: BoxDecoration(
                  color: c.plate,
                  borderRadius: BorderRadius.circular(AppRadius.xs),
                ),
                alignment: Alignment.center,
                child: LineIcon(rd.icon, size: 15, color: c.olive),
              ),
              const SizedBox(width: AppSpacing.x10),
              Expanded(
                child: Column(
                  crossAxisAlignment: CrossAxisAlignment.start,
                  children: [
                    Text(
                      rd.tool,
                      style: context.text.bodySmall!.copyWith(
                        color: c.textH,
                        fontWeight: FontWeight.w600,
                      ),
                    ),
                    Text(
                      rd.call,
                      style: context.monoWith(size: 10.5, color: c.textM),
                    ),
                  ],
                ),
              ),
            ],
          ),
        ),
      const SizedBox(height: AppSpacing.x5),
      _DashedAddButton(label: context.l10n.reflexAddRead),
    ];
  }

  List<Widget> _cognitionSection(BuildContext context) {
    final c = context.colors;
    return [
      ..._sectionLabel(context, context.l10n.reflexSectionDecision, c.gold),
      Text(
        context.l10n.reflexModel,
        style: context.text.labelSmall!
            .copyWith(color: c.textM, fontWeight: FontWeight.w700),
      ),
      const SizedBox(height: AppSpacing.x6),
      _fieldBox(
        context,
        Row(
          children: [
            Container(
              width: 8,
              height: 8,
              decoration: BoxDecoration(color: c.gold, shape: BoxShape.circle),
            ),
            const SizedBox(width: AppSpacing.sm),
            Expanded(
              child: Text(
                kReflexMockModel,
                style: context.text.bodyMedium!.copyWith(
                  color: c.textH,
                  fontWeight: FontWeight.w600,
                ),
              ),
            ),
            LineIcon(LineIconGlyph.caret, size: 18, color: c.textM),
          ],
        ),
      ),
      Text(
        context.l10n.reflexCondition,
        style: context.text.labelSmall!
            .copyWith(color: c.textM, fontWeight: FontWeight.w700),
      ),
      const SizedBox(height: AppSpacing.x6),
      // Editable prompt textarea (mono, focus ring in primary) — the
      // reference renders this as a real <textarea>, not static text.
      Padding(
        padding: const EdgeInsets.only(bottom: AppSpacing.x10),
        child: AppTextField(
          initialValue:
              'If refund amount ≤ \$200 and account age > 30d → approve.\nElse hold for human review.',
          minLines: 4,
          maxLines: null,
          dense: true,
          style: context
              .monoWith(size: 12.5, color: c.textH)
              .copyWith(height: 1.55),
        ),
      ),
      Wrap(
        spacing: 7,
        runSpacing: 7,
        children: [
          StatusPill(
            label: context.l10n.reflexBranchTrue,
            color: c.success,
            showDot: false,
          ),
          StatusPill(
            label: context.l10n.reflexBranchFalse,
            color: c.textM,
            showDot: false,
          ),
        ],
      ),
      const SizedBox(height: AppSpacing.x22),
      ..._sectionLabel(context, context.l10n.reflexGuardrails, c.primary),
      _GuardrailRow(
        title: context.l10n.reflexRefractoryTitle,
        sub: context.l10n.reflexRefractorySub,
        trailing: const _RefractoryStepper(),
      ),
      const SizedBox(height: AppSpacing.x11),
      _GuardrailRow(
        title: context.l10n.reflexApprovalTitle,
        sub: context.l10n.reflexApprovalSub,
        trailing: ToggleSwitch(
          value: true,
          semanticLabel: context.l10n.reflexRequiresApproval,
        ),
      ),
    ];
  }

  List<Widget> _reactionSection(BuildContext context) {
    final c = context.colors;
    return [
      ..._sectionLabel(context, context.l10n.reflexSectionAction, c.primary),
      _fieldBox(
        context,
        Row(
          children: [
            Expanded(
              child: Text(
                kReflexMockAction,
                style: context.text.bodyMedium!.copyWith(
                  color: c.textH,
                  fontWeight: FontWeight.w600,
                ),
              ),
            ),
            LineIcon(LineIconGlyph.caret, size: 18, color: c.textM),
          ],
        ),
      ),
      Text(
        context.l10n.reflexSectionTarget,
        style: context.text.labelSmall!
            .copyWith(color: c.textM, fontWeight: FontWeight.w700),
      ),
      const SizedBox(height: AppSpacing.x6),
      Container(
        height: 46,
        padding: const EdgeInsets.symmetric(horizontal: AppSpacing.x13),
        margin: const EdgeInsets.only(bottom: AppSpacing.x18),
        decoration: BoxDecoration(
          border: Border.all(color: c.primary.withValues(alpha: 0.4)),
          borderRadius: BorderRadius.circular(AppRadius.md),
          color: c.primary.withValues(alpha: 0.08),
        ),
        child: Row(
          children: [
            LineIcon(LineIconGlyph.reflex, size: 16, color: c.primary),
            const SizedBox(width: AppSpacing.x9),
            Expanded(
              child: Text(
                kReflexMockTarget,
                style: context.text.bodyMedium!
                    .copyWith(color: c.textH, fontWeight: FontWeight.w600),
              ),
            ),
            MonoText(kReflexMockTargetNodes, color: c.textM),
          ],
        ),
      ),
      ..._sectionLabel(context, context.l10n.reflexOnFailure, c.gold),
      _GuardrailRow(
        title: context.l10n.reflexRetryTitle,
        sub: context.l10n.reflexRetrySub,
        trailing: MonoText(kReflexMockRetry, color: c.gold),
      ),
    ];
  }
}

class _GuardrailRow extends StatelessWidget {
  final String title;
  final String sub;
  final Widget trailing;
  const _GuardrailRow({
    required this.title,
    required this.sub,
    required this.trailing,
  });

  @override
  Widget build(BuildContext context) {
    final c = context.colors;
    return Container(
      padding: const EdgeInsets.symmetric(
        horizontal: AppSpacing.x14,
        vertical: AppSpacing.md,
      ),
      decoration: BoxDecoration(
        border: Border.all(color: c.border),
        borderRadius: BorderRadius.circular(AppRadius.md),
        color: c.bg,
      ),
      child: Row(
        children: [
          Expanded(
            child: Column(
              crossAxisAlignment: CrossAxisAlignment.start,
              children: [
                Text(
                  title,
                  style: context.text.bodyMedium!
                      .copyWith(color: c.textH, fontWeight: FontWeight.w600),
                ),
                const SizedBox(height: AppSpacing.x2),
                Text(
                  sub,
                  style: context.text.bodySmall!.copyWith(color: c.textM),
                ),
              ],
            ),
          ),
          trailing,
        ],
      ),
    );
  }
}

/// −/+ stepper for the refractory-period guardrail (UI-only, local state).
class _RefractoryStepper extends StatefulWidget {
  const _RefractoryStepper();

  @override
  State<_RefractoryStepper> createState() => _RefractoryStepperState();
}

class _RefractoryStepperState extends State<_RefractoryStepper> {
  // Reference: cooldown starts at 5m, steps ±1, clamped to 1..60.
  int _minutes = 5;

  void _bump(int delta) =>
      setState(() => _minutes = (_minutes + delta).clamp(1, 60));

  @override
  Widget build(BuildContext context) {
    final c = context.colors;
    Widget btn(String sign, VoidCallback onTap, String semantic) => Semantics(
          button: true,
          label: semantic,
          child: MouseRegion(
            cursor: SystemMouseCursors.click,
            child: GestureDetector(
              onTap: onTap,
              child: Container(
                width: 30,
                height: 32,
                color: c.card,
                alignment: Alignment.center,
                child: Text(
                  sign,
                  style: context.text.titleMedium!.copyWith(color: c.textH),
                ),
              ),
            ),
          ),
        );
    // Joined −/label/+ segmented control inside one border, like the mock.
    return ClipRRect(
      borderRadius: BorderRadius.circular(AppRadius.sm),
      child: DecoratedBox(
        decoration: BoxDecoration(
          border: Border.all(color: c.border),
          borderRadius: BorderRadius.circular(AppRadius.sm),
        ),
        child: Row(
          mainAxisSize: MainAxisSize.min,
          children: [
            btn('−', () => _bump(-1), context.l10n.reflexDecreaseRefractory),
            Container(
              constraints: const BoxConstraints(minWidth: 46),
              alignment: Alignment.center,
              child: Text(
                '${_minutes}m',
                textAlign: TextAlign.center,
                style: context.monoWith(
                  size: 13,
                  weight: FontWeight.w600,
                  color: c.gold,
                ),
              ),
            ),
            btn('+', () => _bump(1), context.l10n.reflexIncreaseRefractory),
          ],
        ),
      ),
    );
  }
}

/// Full-width dashed-border "add" button (Add a read in the reference) —
/// 40px tall, plus glyph + label, muted until hovered (then gold).
class _DashedAddButton extends StatelessWidget {
  final String label;
  const _DashedAddButton({required this.label});

  // No action yet: Reflexes controls with no lasting effect stay disabled
  // (v3.223), so AppPressable gets a null onTap — no hover, announced as
  // disabled.
  @override
  Widget build(BuildContext context) {
    final c = context.colors;
    return AppPressable(
      onTap: null,
      semanticLabel: label,
      builder: (context, hovered) {
        final fg = hovered ? c.gold : c.textM;
        return CustomPaint(
          painter: _DashedBorderPainter(
            color: hovered ? c.gold : c.border2,
            radius: 10,
          ),
          child: SizedBox(
            height: 40,
            width: double.infinity,
            child: Row(
              mainAxisAlignment: MainAxisAlignment.center,
              children: [
                LineIcon(LineIconGlyph.plus, size: 16, color: fg),
                const SizedBox(width: AppSpacing.x7),
                Text(
                  label,
                  style: context.text.labelLarge!
                      .copyWith(color: fg, fontWeight: FontWeight.w600),
                ),
              ],
            ),
          ),
        );
      },
    );
  }
}

class _DashedBorderPainter extends CustomPainter {
  final Color color;
  final double radius;
  const _DashedBorderPainter({required this.color, required this.radius});

  @override
  void paint(Canvas canvas, Size size) {
    final rrect =
        RRect.fromRectAndRadius(Offset.zero & size, Radius.circular(radius));
    canvas.drawPath(
      dashPath(
        Path()..addRRect(rrect.deflate(0.5)),
        dashArray: CircularIntervalList<double>([4, 4]),
      ),
      Paint()
        ..color = color
        ..style = PaintingStyle.stroke
        ..strokeWidth = 1,
    );
  }

  @override
  bool shouldRepaint(_DashedBorderPainter old) =>
      old.color != color || old.radius != radius;
}

// ═══════════════════════ MONITOR ═══════════════════════

class _Monitor extends StatelessWidget {
  final VoidCallback onBack;
  const _Monitor({required this.onBack});

  @override
  Widget build(BuildContext context) {
    final c = context.colors;
    final wide = !AppBreakpoints.isMedium(MediaQuery.sizeOf(context).width);

    return Column(
      crossAxisAlignment: CrossAxisAlignment.start,
      children: [
        ModulePageHeader(
          eyebrow: context.l10n.reflexKicker,
          title: kReflexMockName,
          backLabel: context.l10n.reflexBackToReflexes,
          onBack: onBack,
          actions: [
            StatusPill(label: context.l10n.reflexArmedPill, color: c.success),
            const _CooldownPill(),
          ],
        ),
        const SizedBox(height: AppSpacing.x12),
        const DemoDataBanner(),
        const SizedBox(height: AppSpacing.x12),
        Text.rich(
          TextSpan(
            children: [
              const TextSpan(text: 'When Stripe '),
              TextSpan(
                text: kReflexMockEvent,
                style: context.monoWith(size: 12.5, color: c.textB),
              ),
              const TextSpan(
                text: ' fires → Claude decides → Run Issue Refund Legend.',
              ),
            ],
          ),
          style: context.text.bodyMedium!.copyWith(color: c.textM),
        ),
        const SizedBox(height: AppSpacing.x22),
        // Stats
        GridView.builder(
          shrinkWrap: true,
          physics: const NeverScrollableScrollPhysics(),
          gridDelegate: const SliverGridDelegateWithMaxCrossAxisExtent(
            maxCrossAxisExtent: 230,
            crossAxisSpacing: AppSpacing.x12,
            mainAxisSpacing: AppSpacing.x12,
            // Must fit StatTile's 3-line intrinsic height (label + 24px mono
            // value + sub ≈ 120px) — 116 clipped a few px at the bottom.
            mainAxisExtent: 128,
          ),
          itemCount: kReflexStatsMock.length,
          itemBuilder: (_, i) {
            final s = kReflexStatsMock[i];
            final tint = switch (s.tint) {
              'gold' => c.gold,
              'success' => c.success,
              'error' => c.error,
              _ => null,
            };
            return StatTile(
              label: s.label,
              value: s.value,
              sub: s.sub,
              valueColor: tint,
            );
          },
        ),
        const SizedBox(height: AppSpacing.xl),
        Flex(
          direction: wide ? Axis.horizontal : Axis.vertical,
          crossAxisAlignment: CrossAxisAlignment.start,
          children: [
            Flexible(
              flex: wide ? 2 : 0,
              fit: wide ? FlexFit.tight : FlexFit.loose,
              child: _FiringHistory(),
            ),
            SizedBox(
              width: wide ? AppSpacing.x18 : 0,
              height: wide ? 0 : AppSpacing.x18,
            ),
            Flexible(
              flex: wide ? 1 : 0,
              fit: wide ? FlexFit.tight : FlexFit.loose,
              child: const _StageDurations(),
            ),
          ],
        ),
      ],
    );
  }
}

/// "next eligible in Xm YYs" pill with a live 1s countdown — mirrors the
/// reference's `timer:192` state that ticks down and wraps back to 3m12s.
class _CooldownPill extends StatefulWidget {
  const _CooldownPill();

  @override
  State<_CooldownPill> createState() => _CooldownPillState();
}

class _CooldownPillState extends State<_CooldownPill> {
  static const _resetSeconds = 192; // 3m 12s, as the reference boots with
  int _seconds = _resetSeconds;
  Timer? _timer;

  @override
  void initState() {
    super.initState();
    _timer = Timer.periodic(const Duration(seconds: 1), (_) {
      setState(() => _seconds = _seconds > 0 ? _seconds - 1 : _resetSeconds);
    });
  }

  @override
  void dispose() {
    _timer?.cancel();
    super.dispose();
  }

  @override
  Widget build(BuildContext context) {
    final c = context.colors;
    final label =
        '${_seconds ~/ 60}m ${(_seconds % 60).toString().padLeft(2, '0')}s';
    return Container(
      padding: const EdgeInsets.symmetric(
        horizontal: AppSpacing.md,
        vertical: AppSpacing.x7,
      ),
      decoration: BoxDecoration(
        color: c.card,
        borderRadius: BorderRadius.circular(AppRadius.pill),
        border: Border.all(color: c.border),
      ),
      child: Row(
        mainAxisSize: MainAxisSize.min,
        children: [
          LineIcon(LineIconGlyph.clock, size: 13, color: c.textM),
          const SizedBox(width: AppSpacing.x7),
          Text(
            context.l10n.reflexNextEligible,
            style: context.text.bodySmall!.copyWith(color: c.textM),
          ),
          Semantics(
            liveRegion: true,
            child: Text(
              label,
              style: context.monoWith(
                size: 12,
                weight: FontWeight.w600,
                color: c.gold,
              ),
            ),
          ),
        ],
      ),
    );
  }
}

class _FiringHistory extends StatelessWidget {
  static const _railWidth = 26.0;

  @override
  Widget build(BuildContext context) {
    final c = context.colors;
    // Reference dot/tag tints: success · gold (awaiting) · primary (failed).
    Color dotFor(ReflexFiringMock f) => switch (f.tint) {
          'gold' => c.gold,
          'primary' => c.primary,
          _ => c.success,
        };
    const entries = kReflexFiringsMock;
    return ModuleSection(
      topGap: 0,
      label: context.l10n.reflexFiringHistory,
      child: Column(
        crossAxisAlignment: CrossAxisAlignment.start,
        children: [
          for (var i = 0; i < entries.length; i++)
            // IntrinsicHeight gives the stretch-aligned rail a definite height to
            // resolve against — a bare Row+stretch inside this unbounded-height
            // ListView throws "BoxConstraints forces an infinite height."
            IntrinsicHeight(
              child: Row(
                crossAxisAlignment: CrossAxisAlignment.stretch,
                children: [
                  SizedBox(
                    width: _railWidth,
                    child: Stack(
                      children: [
                        // Continuous rail line — spans the full stretched height of
                        // this row (card + its bottom gap), matching the reference's
                        // single absolute-positioned `top:6;bottom:6` divider.
                        Positioned(
                          left: _railWidth / 2 - 0.75,
                          top: 0,
                          bottom: 0,
                          width: 1.5,
                          child: ColoredBox(color: c.hairline),
                        ),
                        Positioned(
                          top: AppSpacing.x16,
                          left: 0,
                          right: 0,
                          child: Center(
                            child: _TimelineDot(
                              color: dotFor(entries[i]),
                              bg: c.bg,
                            ),
                          ),
                        ),
                      ],
                    ),
                  ),
                  Expanded(
                    child: Padding(
                      padding: EdgeInsets.only(
                        bottom: i == entries.length - 1 ? 0 : AppSpacing.md,
                      ),
                      child: _FiringCard(
                        firing: entries[i],
                        dotColor: dotFor(entries[i]),
                      ),
                    ),
                  ),
                ],
              ),
            ),
        ],
      ),
    );
  }
}

/// The dot on the firing-history rail — three concentric circles matching
/// the reference's `box-shadow:0 0 0 3px var(--bg),0 0 0 4px {dot}35%`
/// (a background-colour gap ring, then a soft tinted halo).
class _TimelineDot extends StatelessWidget {
  final Color color;
  final Color bg;
  const _TimelineDot({required this.color, required this.bg});

  @override
  Widget build(BuildContext context) {
    return Container(
      width: 19,
      height: 19,
      decoration: BoxDecoration(
        shape: BoxShape.circle,
        color: color.withValues(alpha: 0.35),
      ),
      alignment: Alignment.center,
      child: Container(
        width: 17,
        height: 17,
        decoration: BoxDecoration(shape: BoxShape.circle, color: bg),
        alignment: Alignment.center,
        child: Container(
          width: 11,
          height: 11,
          decoration: BoxDecoration(shape: BoxShape.circle, color: color),
        ),
      ),
    );
  }
}

class _FiringCard extends StatelessWidget {
  final ReflexFiringMock firing;
  final Color dotColor;
  const _FiringCard({required this.firing, required this.dotColor});

  @override
  Widget build(BuildContext context) {
    final c = context.colors;
    final f = firing;
    return Container(
      padding: const EdgeInsets.symmetric(
        horizontal: AppSpacing.x15,
        vertical: AppSpacing.x13,
      ),
      decoration: BoxDecoration(
        color: c.card,
        borderRadius: BorderRadius.circular(AppRadius.lg),
        border: Border.all(color: c.border),
        boxShadow: AppShadows.sm(context),
      ),
      child: Column(
        crossAxisAlignment: CrossAxisAlignment.start,
        children: [
          Row(
            children: [
              Text(f.time, style: context.monoWith(size: 11, color: c.textM)),
              const SizedBox(width: AppSpacing.x10),
              Flexible(
                child: Container(
                  padding: const EdgeInsets.symmetric(
                    horizontal: AppSpacing.sm,
                    vertical: AppSpacing.x3,
                  ),
                  decoration: BoxDecoration(
                    color: c.info.withValues(alpha: 0.14),
                    borderRadius: BorderRadius.circular(AppRadius.xs),
                    border: Border.all(color: c.info.withValues(alpha: 0.28)),
                  ),
                  child: Text(
                    f.stimulus,
                    maxLines: 1,
                    overflow: TextOverflow.ellipsis,
                    style: context.monoWith(
                      size: 10.5,
                      weight: FontWeight.w600,
                      color: c.info,
                    ),
                  ),
                ),
              ),
              const Spacer(),
              if (f.duration.isNotEmpty)
                Padding(
                  padding: const EdgeInsets.only(right: AppSpacing.sm),
                  child: Text(
                    f.duration,
                    style: context.monoWith(size: 10.5, color: c.textM),
                  ),
                ),
              StatusPill(label: f.tag, color: dotColor, showDot: false),
            ],
          ),
          const SizedBox(height: AppSpacing.sm),
          Text.rich(
            TextSpan(
              children: [
                TextSpan(
                  text: context.l10n.reflexDecisionLabel,
                  style: TextStyle(color: c.gold, fontWeight: FontWeight.w600),
                ),
                TextSpan(text: ' · ${f.decision}'),
              ],
            ),
            style:
                context.text.bodyMedium!.copyWith(color: c.textH, height: 1.4),
          ),
          const SizedBox(height: AppSpacing.x3),
          Text.rich(
            TextSpan(
              children: [
                TextSpan(
                  text: context.l10n.reflexReactionLabel,
                  style:
                      TextStyle(color: dotColor, fontWeight: FontWeight.w600),
                ),
                TextSpan(text: ' · ${f.reaction}'),
              ],
            ),
            style: context.type.small.copyWith(height: 1.4),
          ),
        ],
      ),
    );
  }
}

class _StageDurations extends StatelessWidget {
  const _StageDurations();

  @override
  Widget build(BuildContext context) {
    final c = context.colors;
    final stageColors = [c.info, c.olive, c.warning, c.primary];
    // Hairline section, no box (redesign-2026-10).
    return ModuleSection(
      topGap: 0,
      label: context.l10n.reflexPerStageDuration,
      child: Column(
        crossAxisAlignment: CrossAxisAlignment.start,
        children: [
          Text(kReflexMockLastFiring, style: context.type.small),
          const SizedBox(height: AppSpacing.lg),
          for (var i = 0; i < kReflexStagesMock.length; i++) ...[
            Row(
              children: [
                Container(
                  width: 8,
                  height: 8,
                  decoration: BoxDecoration(
                    color: stageColors[i],
                    borderRadius: BorderRadius.circular(AppRadius.hair),
                  ),
                ),
                const SizedBox(width: AppSpacing.x6),
                Expanded(
                  child: Text(
                    kReflexStagesMock[i].label,
                    style: context.type.small.copyWith(
                      color: c.textB,
                      fontWeight: FontWeight.w600,
                    ),
                  ),
                ),
                Text(
                  kReflexStagesMock[i].ms,
                  style: context.monoWith(size: 11, color: c.textM),
                ),
              ],
            ),
            const SizedBox(height: AppSpacing.x6),
            ClipRRect(
              borderRadius: BorderRadius.circular(AppRadius.xs),
              child: LinearProgressIndicator(
                value: kReflexStagesMock[i].pct,
                minHeight: 8,
                backgroundColor: c.bg,
                valueColor: AlwaysStoppedAnimation(stageColors[i]),
              ),
            ),
            if (i < kReflexStagesMock.length - 1)
              const SizedBox(height: AppSpacing.x15),
          ],
          const SizedBox(height: AppSpacing.x20),
          Container(
            padding: const EdgeInsets.only(top: AppSpacing.lg),
            decoration: BoxDecoration(
              border: Border(top: BorderSide(color: c.hairline)),
            ),
            child: Row(
              children: [
                LineIcon(LineIconGlyph.bolt, size: 16, color: c.gold),
                const SizedBox(width: AppSpacing.sm),
                Expanded(
                  child: Text(
                    context.l10n.reflexLatencyNote,
                    style: context.text.bodySmall!.copyWith(color: c.textM),
                  ),
                ),
              ],
            ),
          ),
        ],
      ),
    );
  }
}
