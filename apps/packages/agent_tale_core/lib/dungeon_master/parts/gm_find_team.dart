// First screen of a session: the goal field with its examples, then the
// progress steps while a team is being found.
part of '../dungeon_master_parts.dart';

class GmInputPhase extends StatelessWidget {
  final TextEditingController controller;
  final VoidCallback onFindTeam;
  final ValueChanged<String> onExample;

  const GmInputPhase({
    super.key,
    required this.controller,
    required this.onFindTeam,
    required this.onExample,
  });

  @override
  Widget build(BuildContext context) {
    final c = context.colors;
    final examples = [
      context.l10n.gmExample1,
      context.l10n.gmExample2,
      context.l10n.gmExample3,
      context.l10n.gmExample4,
    ];

    // Intro block sits in the upper area, composer pinned at the bottom, both
    // centered on the same axis at the same width (kGmInputContainerWidth) so
    // their left/right edges line up. The empty space between them is
    // deliberate — it is the reference layout's shape, not a gap to collapse.
    return Column(
      children: [
        Expanded(
          child: LayoutBuilder(
            builder: (_, constraints) {
              final pad = AppSpacing.screenH(constraints.maxWidth);
              return SingleChildScrollView(
                padding: EdgeInsets.symmetric(
                  horizontal: pad,
                  vertical: AppSpacing.x40,
                ),
                child: Column(
                  children: [
                    Container(
                      width: 56,
                      height: 56,
                      decoration: BoxDecoration(
                        gradient: LinearGradient(
                          begin: Alignment.topLeft,
                          end: Alignment.bottomRight,
                          colors: [c.primary, c.gold],
                        ),
                        borderRadius: BorderRadius.circular(AppRadius.lg),
                      ),
                      alignment: Alignment.center,
                      child: LineIcon(
                        LineIconGlyph.master,
                        size: 28,
                        color: c.onPrimary,
                      ),
                    ),
                    const Gap(AppSpacing.x20),
                    Text(
                      context.l10n.gmInputTitle,
                      textAlign: TextAlign.center,
                      style: context.text.headlineMedium!.copyWith(
                        color: c.textH,
                      ),
                    ),
                    const Gap(AppSpacing.x8),
                    ConstrainedBox(
                      constraints: const BoxConstraints(maxWidth: 440),
                      child: Text(
                        context.l10n.gmInputBody,
                        textAlign: TextAlign.center,
                        style: context.text.bodyLarge!.copyWith(color: c.textB),
                      ),
                    ),
                    const Gap(AppSpacing.x28),
                    // All four chips on ONE row, in order, each taking an equal
                    // quarter of the container. A Wrap would break them onto
                    // separate lines (no two of these sentences fit side by
                    // side at their natural width); equal Expanded slots plus
                    // the chip's own 3-line allowance keeps them in one row.
                    ConstrainedBox(
                      constraints: const BoxConstraints(
                        maxWidth: kGmInputContainerWidth,
                      ),
                      child: IntrinsicHeight(
                        child: Row(
                          crossAxisAlignment: CrossAxisAlignment.stretch,
                          children: [
                            for (var i = 0; i < examples.length; i++) ...[
                              if (i > 0) const Gap(AppSpacing.x8),
                              Expanded(
                                child: _ExampleChip(
                                  label: examples[i],
                                  onTap: () => onExample(examples[i]),
                                ),
                              ),
                            ],
                          ],
                        ),
                      ),
                    ),
                  ],
                ),
              );
            },
          ),
        ),
        _GoalComposer(controller: controller, onFindTeam: onFindTeam),
      ],
    );
  }
}

/// Pins the goal card to the bottom of the phase. Shares the chip row's
/// horizontal box (same width, same centering) so the two line up, and paints
/// the phase's own `c.bg` with no border so it reads as one surface rather
/// than a separate bar.
class _GoalComposer extends StatelessWidget {
  final TextEditingController controller;
  final VoidCallback onFindTeam;
  const _GoalComposer({required this.controller, required this.onFindTeam});

  @override
  Widget build(BuildContext context) {
    final c = context.colors;
    return LayoutBuilder(
      builder: (_, constraints) {
        final pad = AppSpacing.screenH(constraints.maxWidth);
        return Container(
          padding: EdgeInsets.fromLTRB(
            pad,
            AppSpacing.x16,
            pad,
            max(
              AppSpacing.x24,
              MediaQuery.paddingOf(context).bottom + AppSpacing.x8,
            ),
          ),
          color: c.bg,
          child: Center(
            child: ConstrainedBox(
              constraints: const BoxConstraints(
                maxWidth: kGmInputContainerWidth,
              ),
              child: _GoalCard(controller: controller, onFindTeam: onFindTeam),
            ),
          ),
        );
      },
    );
  }
}

/// The goal composer: a raised card holding the textarea and its action row.
class _GoalCard extends StatelessWidget {
  final TextEditingController controller;
  final VoidCallback onFindTeam;
  const _GoalCard({required this.controller, required this.onFindTeam});

  @override
  Widget build(BuildContext context) {
    final c = context.colors;
    return Container(
      padding: const EdgeInsets.all(AppSpacing.x16),
      decoration: BoxDecoration(
        color: c.card,
        borderRadius: BorderRadius.circular(AppRadius.lg),
        border: Border.all(color: c.border2),
        boxShadow: AppShadows.md(context),
      ),
      child: Column(
        crossAxisAlignment: CrossAxisAlignment.stretch,
        children: [
          ConstrainedBox(
            constraints: const BoxConstraints(minHeight: 70),
            child: AppTextField(
              controller: controller,
              maxLines: null,
              minLines: 2,
              textInputAction: TextInputAction.newline,
              fieldStyle: AppFieldStyle.bare,
              style: context.text.bodyLarge!.copyWith(color: c.textH),
              hint: context.l10n.gmInputHint,
            ),
          ),
          const Gap(AppSpacing.x12),
          Container(
            padding: const EdgeInsets.only(top: AppSpacing.x12),
            decoration: BoxDecoration(
              border: Border(top: BorderSide(color: c.hairline)),
            ),
            // Spec footer: `justify-content:space-between; align-items:center`
            // — hint hard left, CTA hard right, nothing in between.
            child: Row(
              mainAxisAlignment: MainAxisAlignment.spaceBetween,
              children: [
                Flexible(
                  child: Text(
                    context.l10n.gmComposeHint,
                    maxLines: 1,
                    overflow: TextOverflow.ellipsis,
                    style: context.text.bodySmall!.copyWith(color: c.textM),
                  ),
                ),
                const Gap(AppSpacing.x12),
                _FindTeamButton(onTap: onFindTeam),
              ],
            ),
          ),
        ],
      ),
    );
  }
}

/// "Find my team" CTA, built local rather than from the shared PrimaryButton:
/// the design (`dungeon-master.html` phaseInput) specifies exact numbers —
/// height 42, radius 11, `0 20px` padding, an 8px icon/label gap, and a
/// primary-tinted glow — that don't match PrimaryButton's app-wide sizing.
class _FindTeamButton extends StatelessWidget {
  final VoidCallback onTap;
  const _FindTeamButton({required this.onTap});

  @override
  Widget build(BuildContext context) {
    final c = context.colors;
    return Semantics(
      button: true,
      label: context.l10n.dungeonMasterFindTeam,
      excludeSemantics: true,
      child: InkWell(
        onTap: onTap,
        borderRadius: BorderRadius.circular(AppRadius.md),
        child: Container(
          height: 42,
          padding: const EdgeInsets.symmetric(horizontal: AppSpacing.x20),
          decoration: BoxDecoration(
            color: c.primary,
            borderRadius: BorderRadius.circular(AppRadius.md),
            // Spec's `0 8px 24px rgba(207,67,50,0.35)` is exactly this token.
            boxShadow: AppShadows.primaryGlow(context),
          ),
          child: Row(
            mainAxisSize: MainAxisSize.min,
            children: [
              LineIcon(LineIconGlyph.master, size: 19, color: c.onPrimary),
              const Gap(AppSpacing.x8),
              Text(
                context.l10n.dungeonMasterFindTeam,
                style: context.text.bodyLarge!.copyWith(
                  color: c.onPrimary,
                  fontWeight: FontWeight.w600,
                ),
              ),
            ],
          ),
        ),
      ),
    );
  }
}

class _ExampleChip extends StatelessWidget {
  final String label;
  final VoidCallback onTap;
  const _ExampleChip({required this.label, required this.onTap});

  @override
  Widget build(BuildContext context) {
    final c = context.colors;
    return AppPressable(
      onTap: onTap,
      semanticLabel: label,
      builder: (context, hovered) => ExcludeSemantics(
        child: Container(
          constraints: const BoxConstraints(minHeight: 34),
          padding: const EdgeInsets.symmetric(
            horizontal: AppSpacing.x14,
            vertical: AppSpacing.x8,
          ),
          alignment: Alignment.center,
          decoration: BoxDecoration(
            color: hovered ? c.elevated : c.card2,
            borderRadius: BorderRadius.circular(AppRadius.md),
            border: Border.all(color: hovered ? c.border2 : c.border),
          ),
          child: Text(
            label,
            textAlign: TextAlign.center,
            maxLines: 3,
            overflow: TextOverflow.ellipsis,
            style: context.text.bodyMedium!.copyWith(color: c.textB),
          ),
        ),
      ),
    );
  }
}

// ═══════════════════════ PHASE 2 — THINKING ═══════════════════════

/// Progressive status list plus placeholder team cards. The steps advance on a
/// timer: this phase has no progress signal from the backend, so the list
/// conveys "work is happening in stages" without claiming to measure it.
class GmThinkingPhase extends StatefulWidget {
  final String goal;
  final int? currentStep;
  final String? streamingReasoning;

  const GmThinkingPhase({
    super.key,
    this.goal = '',
    this.currentStep,
    this.streamingReasoning,
  });

  @override
  State<GmThinkingPhase> createState() => _GmThinkingPhaseState();
}

class _GmThinkingPhaseState extends State<GmThinkingPhase> {
  int _step = 0;
  Timer? _timer;

  @override
  void initState() {
    super.initState();
    if (widget.currentStep != null) {
      _step = _mapServerStep(widget.currentStep!);
    } else {
      _timer = Timer.periodic(AppAnimations.thinkingStep, (t) {
        if (!mounted) return;
        setState(() => _step = _step + 1);
        if (_step >= 4) t.cancel();
      });
    }
  }

  @override
  void didUpdateWidget(covariant GmThinkingPhase oldWidget) {
    super.didUpdateWidget(oldWidget);
    if (widget.currentStep != null &&
        widget.currentStep != oldWidget.currentStep) {
      _timer?.cancel();
      setState(() => _step = _mapServerStep(widget.currentStep!));
    }
  }

  int _mapServerStep(int serverStep) {
    return switch (serverStep) {
      0 => 0, // reading goal
      1 => 1, // scanning store
      2 => 2, // matching & balance
      _ => 4, // drafting roles
    };
  }

  @override
  void dispose() {
    _timer?.cancel();
    super.dispose();
  }

  @override
  Widget build(BuildContext context) {
    final c = context.colors;
    final steps = [
      context.l10n.gmStepReadGoal,
      context.l10n.gmStepScanStore,
      context.l10n.gmStepMatch,
      context.l10n.gmStepBalance,
      context.l10n.gmStepRoles,
    ];

    return LayoutBuilder(
      builder: (_, constraints) {
        final pad = AppSpacing.screenH(constraints.maxWidth);
        return SingleChildScrollView(
          padding: EdgeInsets.symmetric(
            horizontal: pad,
            vertical: AppSpacing.x32,
          ),
          child: Column(
            crossAxisAlignment: CrossAxisAlignment.stretch,
            children: [
              if (widget.goal.isNotEmpty) GmUserMessage(text: widget.goal),
              GmAiMessage(
                child: Column(
                  crossAxisAlignment: CrossAxisAlignment.start,
                  children: [
                    Text(
                      context.l10n.gmThinkingTitle,
                      style: context.text.labelLarge!.copyWith(color: c.textH),
                    ),
                    const Gap(AppSpacing.x16),
                    for (var i = 0; i < steps.length; i++) ...[
                      _Step(
                        label: steps[i],
                        state: i < _step
                            ? _StepState.done
                            : (i == _step
                                ? _StepState.active
                                : _StepState.pending),
                      ),
                      if (i != steps.length - 1) const Gap(AppSpacing.x12),
                    ],
                    if (widget.streamingReasoning != null &&
                        widget.streamingReasoning!.isNotEmpty) ...[
                      const Gap(AppSpacing.x16),
                      Container(
                        padding: const EdgeInsets.all(AppSpacing.x12),
                        decoration: BoxDecoration(
                          color: c.card2,
                          borderRadius: BorderRadius.circular(AppRadius.md),
                          border: Border.all(color: c.hairline),
                        ),
                        child: GmMarkdownBody(data: widget.streamingReasoning!),
                      ),
                    ],
                    const Gap(AppSpacing.x22),
                    SizedBox(
                      height: 186,
                      child: ListView.separated(
                        scrollDirection: Axis.horizontal,
                        itemCount: 3,
                        separatorBuilder: (_, __) => const Gap(AppSpacing.x12),
                        itemBuilder: (_, __) => const SizedBox(
                          width: 186 * PaperCard.aspectRatio,
                          child: PaperCardSkeleton(),
                        ),
                      ),
                    ),
                  ],
                ),
              ),
            ],
          ),
        );
      },
    );
  }
}

enum _StepState { done, active, pending }

class _Step extends StatelessWidget {
  final String label;
  final _StepState state;
  const _Step({required this.label, required this.state});

  @override
  Widget build(BuildContext context) {
    final c = context.colors;
    final marker = switch (state) {
      _StepState.done => Container(
          width: 20,
          height: 20,
          decoration: BoxDecoration(
            shape: BoxShape.circle,
            color: c.success.withValues(alpha: 0.15),
            border: Border.all(color: c.success),
          ),
          alignment: Alignment.center,
          child: LineIcon(LineIconGlyph.check, size: 13, color: c.success),
        ),
      _StepState.active => SizedBox.square(
          dimension: 20,
          child: Center(child: AppSpinner(color: c.gold)),
        ),
      _StepState.pending => Container(
          width: 20,
          height: 20,
          decoration: BoxDecoration(
            shape: BoxShape.circle,
            border: Border.all(color: c.border, width: 1.5),
          ),
        ),
    };

    return Row(
      children: [
        marker,
        const Gap(AppSpacing.x11),
        Flexible(
          child: Text(
            label,
            style: context.text.bodyLarge!.copyWith(
              color: switch (state) {
                _StepState.pending => c.textM,
                _StepState.active => c.textH,
                _StepState.done => c.textB,
              },
              fontWeight: state == _StepState.active
                  ? FontWeight.w600
                  : FontWeight.w500,
            ),
          ),
        ),
      ],
    );
  }
}

// ═══════════════════════ MARKDOWN RENDERING ═══════════════════════
