// Conversation messages: markdown and code blocks, user and model bubbles,
// and the clarifying question.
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
    final c = context.colors;
    return Tooltip(
      message: context.l10n.gmCopyMessage,
      excludeFromSemantics: true,
      child: AppPressable(
        onTap: _handleCopy,
        radius: AppRadius.xs,
        semanticLabel: context.l10n.gmCopyMessage,
        builder: (_, hovered) {
          final color = hovered ? c.textH : c.textM;
          return ExcludeSemantics(
            child: Padding(
              padding: const EdgeInsets.symmetric(vertical: AppSpacing.x8),
              child: Row(
                mainAxisSize: MainAxisSize.min,
                children: [
                  LineIcon(
                    _copied ? LineIconGlyph.check : LineIconGlyph.copy,
                    size: 15,
                    color: color,
                  ),
                  const Gap(AppSpacing.x6),
                  Text(
                    context.l10n.gmCopy,
                    style: context.text.labelMedium!.copyWith(color: color),
                  ),
                ],
              ),
            ),
          );
        },
      ),
    );
  }
}

// ═══════════════════════ MESSAGES ═══════════════════════

/// Side of the square picture beside a message.
const double _kGmAvatar = 36;

/// Every turn has the same frame, whoever speaks: picture, name, content and
/// the copy button under the text at its left edge.
class _GmMessageFrame extends StatelessWidget {
  final Widget avatar;
  final String name;

  /// Muted words after the name: a member's role.
  final String note;
  final Widget child;
  final Widget? copy;

  const _GmMessageFrame({
    required this.avatar,
    required this.name,
    this.note = '',
    required this.child,
    this.copy,
  });

  @override
  Widget build(BuildContext context) {
    final c = context.colors;
    return Padding(
      padding: const EdgeInsets.only(bottom: AppSpacing.x24),
      child: Row(
        crossAxisAlignment: CrossAxisAlignment.start,
        children: [
          ExcludeSemantics(child: avatar),
          const Gap(AppSpacing.x16),
          Expanded(
            child: Column(
              crossAxisAlignment: CrossAxisAlignment.start,
              children: [
                Wrap(
                  spacing: AppSpacing.x8,
                  crossAxisAlignment: WrapCrossAlignment.center,
                  children: [
                    Text(
                      name,
                      style: context.text.titleSmall!.copyWith(
                        color: c.textH,
                        fontWeight: FontWeight.w600,
                      ),
                    ),
                    if (note.isNotEmpty)
                      Text(
                        note,
                        style: context.text.bodySmall!.copyWith(color: c.textM),
                      ),
                  ],
                ),
                const Gap(AppSpacing.x8),
                child,
                if (copy != null) ...[const Gap(AppSpacing.x4), copy!],
              ],
            ),
          ),
        ],
      ),
    );
  }
}

/// Dungeon Master's or a member's turn.
class GmAiMessage extends StatelessWidget {
  final Widget child;
  final String? agentTitle;
  final String? characterType;

  /// The member's store agent; 0 for a plain role.
  final int agentId;

  /// The member's job on this team; without one its type is named. Beside
  /// Dungeon Master's name, the mode it speaks in.
  final String role;
  final String? rawText;
  final VoidCallback? onCopy;

  const GmAiMessage({
    super.key,
    required this.child,
    this.agentTitle,
    this.characterType,
    this.agentId = 0,
    this.role = '',
    this.rawText,
    this.onCopy,
  });

  @override
  Widget build(BuildContext context) {
    final title = agentTitle ?? '';
    final type = characterType ?? '';
    final canCopy = (rawText != null && rawText!.isNotEmpty) || onCopy != null;
    final kind = type.isEmpty ? '' : characterTypeFromString(type).displayName;
    return _GmMessageFrame(
      avatar: title.isEmpty
          ? const _GmMasterAvatar()
          : GmMemberAvatar(agentId: agentId, type: type),
      name: title.isEmpty ? context.l10n.dungeonMasterTitle : title,
      note: title.isEmpty
          ? role
          : role.isNotEmpty
              ? role
              : kind == title
                  ? ''
                  : kind,
      copy: canCopy
          ? _GmMessageCopyButton(text: rawText ?? '', onCustomCopy: onCopy)
          : null,
      child: child,
    );
  }
}

class _GmMasterAvatar extends StatelessWidget {
  const _GmMasterAvatar();

  @override
  Widget build(BuildContext context) {
    final c = context.colors;
    return Container(
      width: _kGmAvatar,
      height: _kGmAvatar,
      decoration: BoxDecoration(
        gradient: LinearGradient(
          begin: Alignment.topLeft,
          end: Alignment.bottomRight,
          colors: [c.primary, c.gold],
        ),
        borderRadius: BorderRadius.circular(AppRadius.sm),
      ),
      alignment: Alignment.center,
      child: const DungeonMasterMark(size: 24),
    );
  }
}

/// The user's turn: a bubble as wide as its text, on the same left edge as
/// every other message.
class GmUserMessage extends StatelessWidget {
  final String text;
  final VoidCallback? onCopy;

  const GmUserMessage({super.key, required this.text, this.onCopy});

  @override
  Widget build(BuildContext context) {
    final c = context.colors;
    final name = context.l10n.gmYou;
    return _GmMessageFrame(
      avatar: Container(
        width: _kGmAvatar,
        height: _kGmAvatar,
        decoration: BoxDecoration(
          color: c.card2,
          borderRadius: BorderRadius.circular(AppRadius.sm),
        ),
        alignment: Alignment.center,
        child: Text(
          name.characters.first,
          style: context.text.titleSmall!.copyWith(color: c.textH),
        ),
      ),
      name: name,
      copy: _GmMessageCopyButton(text: text, onCustomCopy: onCopy),
      child: Container(
        padding: const EdgeInsets.symmetric(
          horizontal: AppSpacing.x16,
          vertical: AppSpacing.x10,
        ),
        decoration: BoxDecoration(
          color: c.card2,
          borderRadius: const BorderRadius.only(
            topLeft: Radius.circular(AppRadius.xs),
            topRight: Radius.circular(AppRadius.lg),
            bottomLeft: Radius.circular(AppRadius.lg),
            bottomRight: Radius.circular(AppRadius.lg),
          ),
        ),
        child: IntrinsicWidth(child: GmMarkdownBody(data: text, isUser: true)),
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
                onPressed: onSkip,
              ),
          ],
        ),
      ],
    );
  }
}

// ═══════════════════════ TEAM ═══════════════════════
