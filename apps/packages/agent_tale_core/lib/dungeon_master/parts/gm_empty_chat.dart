// What an empty conversation shows: a greeting and prompts to start from.
part of '../dungeon_master_parts.dart';

/// Centered ChatGPT-style welcome hero and prompt view with starter chips and
/// rounded composer.
class GmEmptyChatPrompt extends StatefulWidget {
  final TextEditingController? controller;
  final ValueChanged<String>? onSelectPrompt;

  /// Null turns sending off.
  final ValueChanged<String>? onSend;

  /// Shown above the composer: why sending is off, or what went wrong.
  final Widget? notice;

  /// Placeholder of the composer; null shows the usual invitation.
  final String? hint;

  /// Starter prompts; null shows the platform's own four.
  final List<String>? examples;

  /// Line under the headline; null shows the platform's own.
  final String? subtitle;

  const GmEmptyChatPrompt({
    super.key,
    this.controller,
    this.onSelectPrompt,
    this.onSend,
    this.notice,
    this.hint,
    this.examples,
    this.subtitle,
  });

  @override
  State<GmEmptyChatPrompt> createState() => _GmEmptyChatPromptState();
}

class _GmEmptyChatPromptState extends State<GmEmptyChatPrompt> {
  late final TextEditingController _ctrl;
  bool _internalCtrl = false;

  @override
  void initState() {
    super.initState();
    if (widget.controller != null) {
      _ctrl = widget.controller!;
    } else {
      _ctrl = TextEditingController();
      _internalCtrl = true;
    }
  }

  @override
  void dispose() {
    if (_internalCtrl) {
      _ctrl.dispose();
    }
    super.dispose();
  }

  void _submit() {
    final text = _ctrl.text.trim();
    if (text.isEmpty) return;
    widget.onSend?.call(text);
  }

  @override
  Widget build(BuildContext context) {
    final c = context.colors;
    final examples = widget.examples ??
        [
          context.l10n.gmExample1,
          context.l10n.gmExample2,
          context.l10n.gmExample3,
          context.l10n.gmExample4,
        ];

    return Center(
      child: ConstrainedBox(
        constraints: const BoxConstraints(maxWidth: 780),
        child: SingleChildScrollView(
          padding: const EdgeInsets.symmetric(
            horizontal: AppSpacing.x24,
            vertical: AppSpacing.x32,
          ),
          child: Column(
            mainAxisSize: MainAxisSize.min,
            children: [
              Container(
                width: 52,
                height: 52,
                decoration: BoxDecoration(
                  gradient: LinearGradient(
                    begin: Alignment.topLeft,
                    end: Alignment.bottomRight,
                    colors: [c.primary, c.gold],
                  ),
                  borderRadius: BorderRadius.circular(AppRadius.lg),
                ),
                alignment: Alignment.center,
                child: const DungeonMasterMark(size: 36),
              ),
              const Gap(AppSpacing.x16),
              Text(
                context.l10n.gmEmptyChatTitle,
                textAlign: TextAlign.center,
                style: context.text.headlineMedium!.copyWith(
                  color: c.textH,
                  fontWeight: FontWeight.w700,
                ),
              ),
              const Gap(AppSpacing.x8),
              ConstrainedBox(
                constraints: const BoxConstraints(maxWidth: 520),
                child: Text(
                  widget.subtitle ?? context.l10n.gmEmptyChatSubtitle,
                  textAlign: TextAlign.center,
                  style: context.text.bodyMedium!.copyWith(color: c.textM),
                ),
              ),
              const Gap(AppSpacing.x28),
              // Quick starter prompt chips in a responsive grid
              LayoutBuilder(
                builder: (context, constraints) {
                  final isNarrow = constraints.maxWidth < 600;
                  return Wrap(
                    spacing: AppSpacing.x12,
                    runSpacing: AppSpacing.x12,
                    alignment: WrapAlignment.center,
                    children: [
                      for (final ex in examples)
                        SizedBox(
                          width: isNarrow
                              ? constraints.maxWidth
                              : (constraints.maxWidth - AppSpacing.x12) / 2,
                          child: _ExampleChip(
                            label: ex,
                            onTap: () {
                              _ctrl.text = ex;
                              widget.onSelectPrompt?.call(ex);
                            },
                          ),
                        ),
                    ],
                  );
                },
              ),
              const Gap(AppSpacing.x24),
              if (widget.notice != null) ...[
                widget.notice!,
                const Gap(AppSpacing.x12),
              ],
              // Rounded pill/card composer
              Container(
                padding: const EdgeInsets.fromLTRB(
                  AppSpacing.x16,
                  AppSpacing.x8,
                  AppSpacing.x8,
                  AppSpacing.x8,
                ),
                decoration: BoxDecoration(
                  color: c.card2,
                  borderRadius: BorderRadius.circular(AppRadius.xl),
                  border: Border.all(color: c.border2),
                  boxShadow: [
                    BoxShadow(
                      color: c.shadow.withValues(alpha: 0.15),
                      blurRadius: 16,
                      offset: const Offset(0, 4),
                    ),
                  ],
                ),
                child: Row(
                  children: [
                    Expanded(
                      child: Padding(
                        padding: const EdgeInsets.symmetric(
                          vertical: AppSpacing.x8,
                        ),
                        child: AppTextField(
                          controller: _ctrl,
                          fieldStyle: AppFieldStyle.bare,
                          minLines: 1,
                          maxLines: 4,
                          onSubmitted: (_) => _submit(),
                          style: context.text.bodyLarge!.copyWith(
                            color: c.textH,
                          ),
                          hint: widget.hint ??
                              context.l10n.dungeonMasterInputHint,
                        ),
                      ),
                    ),
                    const Gap(AppSpacing.x8),
                    Semantics(
                      button: true,
                      enabled: widget.onSend != null,
                      label: context.l10n.commonSend,
                      child: InkWell(
                        onTap: widget.onSend == null ? null : _submit,
                        borderRadius: BorderRadius.circular(AppRadius.pill),
                        child: Container(
                          width: 36,
                          height: 36,
                          decoration: BoxDecoration(
                            color:
                                widget.onSend == null ? c.border2 : c.primary,
                            shape: BoxShape.circle,
                          ),
                          alignment: Alignment.center,
                          child: LineIcon(
                            LineIconGlyph.arrowUp,
                            size: 16,
                            color: c.onPrimary,
                          ),
                        ),
                      ),
                    ),
                  ],
                ),
              ),
            ],
          ),
        ),
      ),
    );
  }
}
