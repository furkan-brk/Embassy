// Conversation messages: markdown and code blocks, user and model bubbles,
// mentions and the clarifying question.
part of '../dungeon_master_parts.dart';

/// Renders tokenized markdown with vintage RPG theme styling, headings,
/// code fences with language badge and copy action, bullet/numbered lists,
/// and inline bold/italic/code styling.
class GmMarkdownBody extends StatelessWidget {
  final String data;
  final bool isUser;

  const GmMarkdownBody({super.key, required this.data, this.isUser = false});

  @override
  Widget build(BuildContext context) {
    final c = context.colors;
    final nodes = GuildMarkdownParser.parse(data);

    if (nodes.isEmpty) return const SizedBox.shrink();

    return Column(
      crossAxisAlignment: CrossAxisAlignment.stretch,
      mainAxisSize: MainAxisSize.min,
      children: [
        for (var i = 0; i < nodes.length; i++) ...[
          _buildNode(context, nodes[i], c),
          if (i < nodes.length - 1) const Gap(AppSpacing.x10),
        ],
      ],
    );
  }

  Widget _buildNode(BuildContext context, GmMarkdownNode node, AppColors c) {
    return switch (node) {
      GmHeadingNode(:final level, :final text) => Padding(
          padding: const EdgeInsets.only(
            top: AppSpacing.x6,
            bottom: AppSpacing.x2,
          ),
          child: Text(
            text,
            style: switch (level) {
              1 => context.text.titleLarge!.copyWith(
                  color: c.textH,
                  fontWeight: FontWeight.w700,
                ),
              2 => context.text.titleMedium!.copyWith(
                  color: c.textH,
                  fontWeight: FontWeight.w600,
                ),
              _ => context.text.titleSmall!.copyWith(
                  color: c.textH,
                  fontWeight: FontWeight.w600,
                ),
            },
          ),
        ),
      GmCodeBlockNode(:final language, :final code) => GmCodeBlock(
          language: language,
          code: code,
        ),
      GmListNode(:final isOrdered, :final items) => Column(
          crossAxisAlignment: CrossAxisAlignment.start,
          mainAxisSize: MainAxisSize.min,
          children: [
            for (var j = 0; j < items.length; j++) ...[
              Padding(
                padding: const EdgeInsets.only(bottom: AppSpacing.x4),
                child: Row(
                  crossAxisAlignment: CrossAxisAlignment.start,
                  children: [
                    SizedBox(
                      width: isOrdered ? 24 : 16,
                      child: Text(
                        isOrdered ? '${j + 1}.' : '•',
                        style: context.text.bodyMedium!.copyWith(
                          color: c.gold,
                          fontWeight: FontWeight.bold,
                        ),
                      ),
                    ),
                    Expanded(
                      child: Text.rich(
                        TextSpan(
                          children: _buildInlineSpans(context, items[j], c),
                        ),
                      ),
                    ),
                  ],
                ),
              ),
            ],
          ],
        ),
      GmParagraphNode(:final text) => Text.rich(
          TextSpan(children: _buildInlineSpans(context, text, c)),
        ),
    };
  }

  List<InlineSpan> _buildInlineSpans(
    BuildContext context,
    String text,
    AppColors c,
  ) {
    final spans = GuildMarkdownParser.parseInline(text);
    final baseColor = isUser ? c.textH : c.textB;
    final baseStyle = context.text.bodyLarge!.copyWith(color: baseColor);

    return spans.map<InlineSpan>((s) {
      switch (s.type) {
        case GmInlineType.text:
          return TextSpan(text: s.text, style: baseStyle);
        case GmInlineType.bold:
          return TextSpan(
            text: s.text,
            style: baseStyle.copyWith(
              fontWeight: FontWeight.w700,
              color: c.textH,
            ),
          );
        case GmInlineType.italic:
          return TextSpan(
            text: s.text,
            style: baseStyle.copyWith(fontStyle: FontStyle.italic),
          );
        case GmInlineType.code:
          return WidgetSpan(
            alignment: PlaceholderAlignment.middle,
            child: Container(
              padding: const EdgeInsets.symmetric(
                horizontal: AppSpacing.x5,
                vertical: AppSpacing.x2,
              ),
              decoration: BoxDecoration(
                color: c.card2,
                borderRadius: BorderRadius.circular(AppRadius.xs),
                border: Border.all(color: c.border2),
              ),
              child: Text(
                s.text,
                style: context.monoWith(size: 12.5, color: c.gold),
              ),
            ),
          );
      }
    }).toList();
  }
}

/// Standalone or embedded monospace code block widget with language pill
/// and copy-to-clipboard button with visual feedback.
class GmCodeBlock extends StatefulWidget {
  final String language;
  final String code;

  const GmCodeBlock({super.key, required this.language, required this.code});

  @override
  State<GmCodeBlock> createState() => _GmCodeBlockState();
}

class _GmCodeBlockState extends State<GmCodeBlock> {
  bool _copied = false;
  Timer? _timer;

  @override
  void dispose() {
    _timer?.cancel();
    super.dispose();
  }

  Future<void> _handleCopy() async {
    await Clipboard.setData(ClipboardData(text: widget.code));
    if (!mounted) return;
    setState(() => _copied = true);
    _timer?.cancel();
    _timer = Timer(const Duration(seconds: 2), () {
      if (mounted) setState(() => _copied = false);
    });
    AppSnackBar.success(context, context.l10n.gmCodeCopied);
  }

  @override
  Widget build(BuildContext context) {
    final c = context.colors;
    final langLabel =
        widget.language.trim().isEmpty ? 'CODE' : widget.language.toUpperCase();

    return Container(
      margin: const EdgeInsets.symmetric(vertical: AppSpacing.x6),
      decoration: BoxDecoration(
        color: c.surface,
        borderRadius: BorderRadius.circular(AppRadius.md),
        border: Border.all(color: c.border2),
      ),
      clipBehavior: Clip.antiAlias,
      child: Column(
        crossAxisAlignment: CrossAxisAlignment.stretch,
        mainAxisSize: MainAxisSize.min,
        children: [
          Container(
            padding: const EdgeInsets.symmetric(
              horizontal: AppSpacing.x12,
              vertical: AppSpacing.x6,
            ),
            decoration: BoxDecoration(
              color: c.card2,
              border: Border(bottom: BorderSide(color: c.hairline)),
            ),
            child: Row(
              mainAxisAlignment: MainAxisAlignment.spaceBetween,
              children: [
                Row(
                  mainAxisSize: MainAxisSize.min,
                  children: [
                    LineIcon(LineIconGlyph.code, size: 14, color: c.gold),
                    const Gap(AppSpacing.x6),
                    Text(
                      langLabel,
                      style: context.text.labelSmall!.copyWith(
                        color: c.gold,
                        fontWeight: FontWeight.w700,
                        letterSpacing: 0.5,
                      ),
                    ),
                  ],
                ),
                Semantics(
                  button: true,
                  label: context.l10n.gmCopyCode,
                  child: AppIconButton(
                    onPressed: _handleCopy,
                    icon: _copied ? LineIconGlyph.check : LineIconGlyph.copy,
                    tooltip: context.l10n.gmCopyCode,
                    size: AppIconButtonSize.sm,
                  ),
                ),
              ],
            ),
          ),
          SingleChildScrollView(
            scrollDirection: Axis.horizontal,
            padding: const EdgeInsets.all(AppSpacing.x12),
            child: SelectableText(
              widget.code,
              style: context
                  .monoWith(size: 13, color: c.textH)
                  .copyWith(height: 1.45),
            ),
          ),
        ],
      ),
    );
  }
}

/// Interactive copy button with 2-second check indicator and snackbar toast.
class _GmMessageCopyButton extends StatefulWidget {
  final String text;
  final VoidCallback? onCustomCopy;

  const _GmMessageCopyButton({required this.text, this.onCustomCopy});

  @override
  State<_GmMessageCopyButton> createState() => _GmMessageCopyButtonState();
}

class _GmMessageCopyButtonState extends State<_GmMessageCopyButton> {
  bool _copied = false;
  Timer? _resetTimer;

  @override
  void dispose() {
    _resetTimer?.cancel();
    super.dispose();
  }

  Future<void> _handleCopy() async {
    if (widget.onCustomCopy != null) {
      widget.onCustomCopy!();
    } else {
      await Clipboard.setData(ClipboardData(text: widget.text));
    }
    if (!mounted) return;
    setState(() => _copied = true);
    _resetTimer?.cancel();
    _resetTimer = Timer(const Duration(seconds: 2), () {
      if (mounted) setState(() => _copied = false);
    });
    AppSnackBar.success(context, context.l10n.gmMessageCopied);
  }

  @override
  Widget build(BuildContext context) {
    return Semantics(
      button: true,
      label: context.l10n.gmCopyMessage,
      child: AppIconButton(
        onPressed: _handleCopy,
        icon: _copied ? LineIconGlyph.check : LineIconGlyph.copy,
        tooltip: context.l10n.gmCopyMessage,
        size: AppIconButtonSize.sm,
      ),
    );
  }
}

// ═══════════════════════ MESSAGES ═══════════════════════

/// Dungeon Master's or member agent's turn: avatar + free-form content.
class GmAiMessage extends StatelessWidget {
  final Widget child;
  final String? agentTitle;
  final String? characterType;
  final String? rawText;
  final VoidCallback? onCopy;

  const GmAiMessage({
    super.key,
    required this.child,
    this.agentTitle,
    this.characterType,
    this.rawText,
    this.onCopy,
  });

  @override
  Widget build(BuildContext context) {
    final c = context.colors;
    final isAttributedAgent = agentTitle != null && agentTitle!.isNotEmpty;
    final canCopy = (rawText != null && rawText!.isNotEmpty) || onCopy != null;

    return Padding(
      padding: const EdgeInsets.only(bottom: AppSpacing.x20),
      child: Row(
        crossAxisAlignment: CrossAxisAlignment.start,
        children: [
          Container(
            width: 34,
            height: 34,
            decoration: BoxDecoration(
              gradient: isAttributedAgent
                  ? null
                  : LinearGradient(
                      begin: Alignment.topLeft,
                      end: Alignment.bottomRight,
                      colors: [c.primary, c.gold],
                    ),
              color: isAttributedAgent
                  ? _accentFor(characterType ?? '').withValues(alpha: 0.16)
                  : null,
              borderRadius: BorderRadius.circular(AppRadius.sm),
              border: isAttributedAgent
                  ? Border.all(
                      color: _accentFor(
                        characterType ?? '',
                      ).withValues(alpha: 0.4),
                    )
                  : null,
            ),
            alignment: Alignment.center,
            child: isAttributedAgent
                ? LineIcon(
                    LineIconGlyph.bot,
                    size: 19,
                    color: _accentFor(characterType ?? ''),
                  )
                : const DungeonMasterMark(size: 24),
          ),
          const Gap(AppSpacing.x12),
          Expanded(
            child: Column(
              crossAxisAlignment: CrossAxisAlignment.start,
              children: [
                Row(
                  children: [
                    if (isAttributedAgent) ...[
                      Expanded(
                        child: Row(
                          children: [
                            Text(
                              agentTitle!,
                              style: context.text.titleSmall!.copyWith(
                                color: c.textH,
                                fontWeight: FontWeight.w600,
                              ),
                            ),
                            if (characterType != null &&
                                characterType!.isNotEmpty) ...[
                              const Gap(AppSpacing.x6),
                              AppChip(
                                label: _archetypeLabel(characterType!),
                                accentColor: _accentFor(characterType!),
                                dense: true,
                              ),
                            ],
                          ],
                        ),
                      ),
                    ] else
                      const Spacer(),
                    if (canCopy)
                      _GmMessageCopyButton(
                        text: rawText ?? '',
                        onCustomCopy: onCopy,
                      ),
                  ],
                ),
                const Gap(AppSpacing.x6),
                child,
              ],
            ),
          ),
        ],
      ),
    );
  }
}

/// The user's turn: right-aligned bubble with the corner notch on the side it
/// is anchored to.
class GmUserMessage extends StatelessWidget {
  final String text;
  final VoidCallback? onCopy;

  const GmUserMessage({super.key, required this.text, this.onCopy});

  @override
  Widget build(BuildContext context) {
    final c = context.colors;
    return Padding(
      padding: const EdgeInsets.only(bottom: AppSpacing.x20),
      child: Row(
        mainAxisAlignment: MainAxisAlignment.end,
        crossAxisAlignment: CrossAxisAlignment.start,
        children: [
          _GmMessageCopyButton(text: text, onCustomCopy: onCopy),
          const Gap(AppSpacing.x6),
          Flexible(
            child: Container(
              padding: const EdgeInsets.symmetric(
                horizontal: AppSpacing.x15,
                vertical: AppSpacing.x11,
              ),
              decoration: BoxDecoration(
                color: c.card2,
                border: Border.all(color: c.border),
                borderRadius: const BorderRadius.only(
                  topLeft: Radius.circular(AppRadius.lg),
                  topRight: Radius.circular(AppRadius.lg),
                  bottomLeft: Radius.circular(AppRadius.lg),
                  bottomRight: Radius.circular(AppRadius.xxs),
                ),
              ),
              child: GmMarkdownBody(data: text, isUser: true),
            ),
          ),
        ],
      ),
    );
  }
}

/// A compact horizontal row of filter chips above the composer in Sohbet mode
/// when the session has proposed team agents.
class GmMentionBar extends StatelessWidget {
  final List<SuggestedMember> team;
  final int?
      selectedTarget; // null = Dungeon Master, 0 = All Team, >0 = agentId
  final ValueChanged<int?> onSelectTarget;

  const GmMentionBar({
    super.key,
    required this.team,
    required this.selectedTarget,
    required this.onSelectTarget,
  });

  @override
  Widget build(BuildContext context) {
    final c = context.colors;
    final concreteMembers = team.where((m) => m.hasAgent).toList();
    if (concreteMembers.isEmpty) return const SizedBox.shrink();

    return Container(
      padding: const EdgeInsets.symmetric(
        horizontal: AppSpacing.x16,
        vertical: AppSpacing.x8,
      ),
      decoration: BoxDecoration(
        color: c.surface,
        border: Border(top: BorderSide(color: c.hairline)),
      ),
      child: SingleChildScrollView(
        scrollDirection: Axis.horizontal,
        child: Row(
          children: [
            AppChip(
              label: context.l10n.gmMentionAll,
              icon: LineIconGlyph.guilds,
              selected: selectedTarget == 0,
              onTap: () => onSelectTarget(0),
            ),
            const Gap(AppSpacing.x6),
            for (final m in concreteMembers) ...[
              AppChip(
                label: '@${m.title}',
                accentColor: _accentFor(m.characterType),
                selected: selectedTarget == m.agentId,
                onTap: () => onSelectTarget(m.agentId),
              ),
              const Gap(AppSpacing.x6),
            ],
            AppChip(
              label: context.l10n.gmMentionReplan,
              icon: LineIconGlyph.master,
              selected: selectedTarget == null,
              onTap: () => onSelectTarget(null),
            ),
          ],
        ),
      ),
    );
  }
}

// ═══════════════════════ CLARIFYING QUESTION ═══════════════════════

/// The one question Dungeon Master may ask before it assembles a team: option
/// chips and a quiet "Skip". Once answered the chips stay visible but inert,
/// so the transcript still reads as a conversation.
class GmClarifyQuestion extends StatelessWidget {
  final String question;
  final List<String> options;
  final ValueChanged<String>? onAnswer;
  final VoidCallback? onSkip;

  const GmClarifyQuestion({
    super.key,
    required this.question,
    required this.options,
    this.onAnswer,
    this.onSkip,
  });

  @override
  Widget build(BuildContext context) {
    final c = context.colors;
    final open = onAnswer != null;
    return Column(
      crossAxisAlignment: CrossAxisAlignment.start,
      children: [
        Text(
          context.l10n.gmClarifyIntro,
          style: context.text.bodyLarge!.copyWith(color: c.textB),
        ),
        const Gap(AppSpacing.x6),
        Text(question, style: context.text.bodyLarge!.copyWith(color: c.textH)),
        const Gap(AppSpacing.x10),
        Wrap(
          spacing: AppSpacing.x8,
          runSpacing: AppSpacing.x8,
          crossAxisAlignment: WrapCrossAlignment.center,
          children: [
            for (final o in options)
              SecondaryButton(
                label: o,
                size: AppButtonSize.compact,
                color: c.textH,
                onPressed: open ? () => onAnswer!(o) : null,
              ),
            if (open && onSkip != null)
              TextLinkButton(
                label: context.l10n.gmClarifySkip,
                color: c.gold,
                onPressed: onSkip,
              ),
          ],
        ),
      ],
    );
  }
}

// ═══════════════════════ TEAM ═══════════════════════
