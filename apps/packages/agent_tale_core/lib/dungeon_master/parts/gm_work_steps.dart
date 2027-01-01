// The plan while the team works on it: one row per step with its state, and
// the details of a step under it.
part of '../dungeon_master_parts.dart';

/// How a step looks in the list.
enum GmStepState { queued, running, waiting, failed, done }

/// Hairline list of steps. A row with a [detail] opens and closes; the one
/// being worked on, waiting or failed is open from the start.
class GmWorkSteps extends StatelessWidget {
  final List<GuildPlanStep> plan;
  final List<SuggestedMember> team;
  final GmStepState Function(GuildPlanStep) stateOf;
  final Widget? Function(GuildPlanStep) detail;

  const GmWorkSteps({
    super.key,
    required this.plan,
    required this.team,
    required this.stateOf,
    required this.detail,
  });

  @override
  Widget build(BuildContext context) {
    final line = Divider(height: 1, color: context.colors.hairline);
    return Column(
      crossAxisAlignment: CrossAxisAlignment.stretch,
      children: [
        for (final s in plan) ...[
          line,
          _GmWorkRow(
            key: ValueKey(s.step),
            step: s,
            owner: team.where((m) => m.characterType == s.owner).firstOrNull,
            state: stateOf(s),
            detail: detail(s),
          ),
        ],
        line,
      ],
    );
  }
}

class _GmWorkRow extends StatefulWidget {
  final GuildPlanStep step;
  final SuggestedMember? owner;
  final GmStepState state;
  final Widget? detail;
  const _GmWorkRow({
    super.key,
    required this.step,
    required this.owner,
    required this.state,
    required this.detail,
  });

  @override
  State<_GmWorkRow> createState() => _GmWorkRowState();
}

class _GmWorkRowState extends State<_GmWorkRow> {
  /// The user's choice; null follows the state.
  bool? _open;

  @override
  void didUpdateWidget(_GmWorkRow old) {
    super.didUpdateWidget(old);
    if (old.state != widget.state) _open = null;
  }

  @override
  Widget build(BuildContext context) {
    final l = context.l10n;
    final c = context.colors;
    final s = widget.step;
    final detail = widget.detail;
    final (label, color, icon) = switch (widget.state) {
      GmStepState.done => (l.gmStepDone, c.success, LineIconGlyph.check),
      GmStepState.failed => (l.gmStepFailed, c.error, LineIconGlyph.close),
      GmStepState.waiting => (l.gmStepWaiting, c.warning, LineIconGlyph.circle),
      GmStepState.running => (l.gmStepRunning, c.textB, null),
      GmStepState.queued => (l.gmStepQueued, c.textM, null),
    };
    final open = detail != null &&
        (_open ??
            switch (widget.state) {
              GmStepState.done || GmStepState.queued => false,
              _ => true,
            });
    final meta = [
      if (widget.owner case final owner?) owner.title,
      [
        if (s.tools.isNotEmpty) l.gmStepTools(s.tools.length),
        if (s.ms > 0) l.gmStepSeconds(max(1, (s.ms / 1000).round())),
      ].join(', '),
    ].where((e) => e.isNotEmpty).join(' · ');
    final header = Padding(
      padding: const EdgeInsets.symmetric(vertical: AppSpacing.x12),
      child: Row(
        crossAxisAlignment: CrossAxisAlignment.start,
        children: [
          SizedBox(
            width: AppSpacing.x20,
            height: AppSpacing.x24,
            child: Center(
              child: widget.state == GmStepState.running
                  ? const AppSpinner(size: AppSpinnerSize.sm)
                  : icon == null
                      ? Text(
                          s.step.toString(),
                          style:
                              context.text.bodyMedium!.copyWith(color: c.textM),
                        )
                      : LineIcon(icon, size: 15, color: color),
            ),
          ),
          const Gap(AppSpacing.x10),
          Expanded(
            child: Wrap(
              spacing: AppSpacing.x10,
              crossAxisAlignment: WrapCrossAlignment.center,
              children: [
                Text(
                  s.title,
                  style: context.text.bodyLarge!.copyWith(
                    color:
                        widget.state == GmStepState.queued ? c.textB : c.textH,
                    fontWeight: FontWeight.w600,
                  ),
                ),
                if (meta.isNotEmpty)
                  Text(
                    meta,
                    style: context.text.bodySmall!.copyWith(color: c.textM),
                  ),
              ],
            ),
          ),
          const Gap(AppSpacing.x8),
          // A long state wraps on a phone instead of squeezing the title.
          ConstrainedBox(
            constraints: const BoxConstraints(maxWidth: AppSpacing.x120),
            child: Padding(
              padding: const EdgeInsets.only(top: AppSpacing.x2),
              child: Text(
                label,
                textAlign: TextAlign.end,
                style: context.text.bodySmall!.copyWith(color: color),
              ),
            ),
          ),
          const Gap(AppSpacing.x8),
          SizedBox(
            width: AppSpacing.x16,
            height: AppSpacing.x24,
            child: detail == null
                ? null
                : LineIcon(
                    open ? LineIconGlyph.caret : LineIconGlyph.chevronRight,
                    size: 14,
                    color: c.textM,
                  ),
          ),
        ],
      ),
    );
    return Column(
      crossAxisAlignment: CrossAxisAlignment.stretch,
      children: [
        if (detail == null)
          header
        else
          AppPressable(
            onTap: () => setState(() => _open = !open),
            radius: AppRadius.xs,
            builder: (_, __) => header,
          ),
        if (open)
          Padding(
            padding: const EdgeInsets.only(
              left: AppSpacing.x30,
              bottom: AppSpacing.x16,
            ),
            child: detail,
          ),
      ],
    );
  }
}
