// Message field with @mention suggestions, who it goes to and the send button.
part of '../dungeon_master_parts.dart';

/// Full-featured chat composer with inline '@' keyboard autocomplete popup,
/// supporting Up/Down arrow selection, Enter/Tab completion, Escape dismissal,
/// and pointer tap selection.
class GmChatComposer extends StatefulWidget {
  final TextEditingController controller;
  final VoidCallback onSend;
  final List<SuggestedMember> team;
  final int? selectedTarget;

  /// Null leaves the "To" menu out. Targets: null is Dungeon Master, 0 the
  /// whole team, anything else one member's agent id.
  final ValueChanged<int?>? onSelectTarget;
  final FocusNode? focusNode;
  final bool enabled;

  /// While the team works: a Stop button takes the send button's place and
  /// [status] the target's.
  final VoidCallback? onStop;
  final String status;

  /// Placeholder; null shows the usual invitation.
  final String? hint;

  const GmChatComposer({
    super.key,
    required this.controller,
    required this.onSend,
    this.team = const [],
    this.selectedTarget,
    this.onSelectTarget,
    this.focusNode,
    this.enabled = true,
    this.hint,
    this.onStop,
    this.status = '',
  });

  @override
  State<GmChatComposer> createState() => _GmChatComposerState();
}

class _GmChatComposerState extends State<GmChatComposer> {
  late FocusNode _focusNode;
  bool _ownsFocusNode = false;

  MentionMatch? _currentMatch;
  List<MentionCandidate> _filteredCandidates = const [];
  int _selectedIndex = -1;
  bool _showPopup = false;

  @override
  void initState() {
    super.initState();
    if (widget.focusNode != null) {
      _focusNode = widget.focusNode!;
    } else {
      _focusNode = FocusNode(onKeyEvent: _onKey);
      _ownsFocusNode = true;
    }
    _focusNode.addListener(_onFocusChanged);
    widget.controller.addListener(_onTextChanged);
  }

  @override
  void didUpdateWidget(covariant GmChatComposer oldWidget) {
    super.didUpdateWidget(oldWidget);
    if (oldWidget.controller != widget.controller) {
      oldWidget.controller.removeListener(_onTextChanged);
      widget.controller.addListener(_onTextChanged);
    }
    if (oldWidget.team != widget.team) {
      _evaluateMention();
    }
  }

  @override
  void dispose() {
    widget.controller.removeListener(_onTextChanged);
    _focusNode.removeListener(_onFocusChanged);
    if (_ownsFocusNode) {
      _focusNode.dispose();
    }
    super.dispose();
  }

  void _onFocusChanged() {
    if (!_focusNode.hasFocus && _showPopup) {
      setState(() => _showPopup = false);
    }
  }

  void _onTextChanged() {
    _evaluateMention();
  }

  void _evaluateMention() {
    if (!_focusNode.hasFocus) {
      if (_showPopup) setState(() => _showPopup = false);
      return;
    }

    final text = widget.controller.text;
    final cursor = widget.controller.selection.baseOffset;
    final match = MentionFilter.extractMention(text, cursor);

    if (match.isMentioning && widget.team.isNotEmpty) {
      final allCandidates = MentionFilter.buildCandidates(widget.team);
      final filtered = MentionFilter.filterCandidates(
        query: match.query,
        candidates: allCandidates,
        limit: 8,
      );

      setState(() {
        _currentMatch = match;
        _filteredCandidates = filtered;
        _selectedIndex = filtered.isNotEmpty ? 0 : -1;
        _showPopup = filtered.isNotEmpty;
      });
    } else {
      if (_showPopup) {
        setState(() {
          _currentMatch = null;
          _filteredCandidates = const [];
          _selectedIndex = -1;
          _showPopup = false;
        });
      }
    }
  }

  KeyEventResult _onKey(FocusNode node, KeyEvent event) {
    if (event is! KeyDownEvent && event is! KeyRepeatEvent) {
      return KeyEventResult.ignored;
    }
    if (!_showPopup || _filteredCandidates.isEmpty) {
      return KeyEventResult.ignored;
    }

    if (event.logicalKey == LogicalKeyboardKey.escape) {
      setState(() {
        _showPopup = false;
        _currentMatch = null;
        _selectedIndex = -1;
      });
      return KeyEventResult.handled;
    }

    if (event.logicalKey == LogicalKeyboardKey.arrowDown) {
      setState(() {
        _selectedIndex = (_selectedIndex + 1) % _filteredCandidates.length;
      });
      return KeyEventResult.handled;
    }

    if (event.logicalKey == LogicalKeyboardKey.arrowUp) {
      setState(() {
        _selectedIndex = (_selectedIndex - 1 + _filteredCandidates.length) %
            _filteredCandidates.length;
      });
      return KeyEventResult.handled;
    }

    if (event.logicalKey == LogicalKeyboardKey.enter ||
        event.logicalKey == LogicalKeyboardKey.tab) {
      if (_selectedIndex >= 0 && _selectedIndex < _filteredCandidates.length) {
        _applyCandidate(_filteredCandidates[_selectedIndex]);
        return KeyEventResult.handled;
      }
    }

    return KeyEventResult.ignored;
  }

  void _applyCandidate(MentionCandidate candidate) {
    final match = _currentMatch;
    final range = match?.replaceRange;
    if (range != null) {
      final result = MentionFilter.applyCandidate(
        text: widget.controller.text,
        range: range,
        candidate: candidate,
      );
      widget.controller.value = TextEditingValue(
        text: result.text,
        selection: TextSelection.collapsed(offset: result.newCursorPosition),
      );
    }
    widget.onSelectTarget?.call(candidate.agentId);

    setState(() {
      _showPopup = false;
      _currentMatch = null;
      _filteredCandidates = const [];
      _selectedIndex = -1;
    });
    _focusNode.requestFocus();
  }

  /// Who the message goes to; nothing before there is a team.
  Widget _target(BuildContext context) {
    final select = widget.onSelectTarget;
    final members = widget.team.where((m) => m.hasAgent);
    if (select == null || members.isEmpty) return const SizedBox.shrink();
    return FilterMenuButton<int?>(
      label: context.l10n.gmSendTo,
      bordered: false,
      value: widget.selectedTarget,
      onSelected: select,
      options: [
        FilterMenuOption(null, context.l10n.dungeonMasterTitle),
        FilterMenuOption(0, context.l10n.gmMentionAll),
        for (final m in members) FilterMenuOption(m.agentId, m.title),
      ],
    );
  }

  @override
  Widget build(BuildContext context) {
    final c = context.colors;

    return Container(
      padding: EdgeInsets.fromLTRB(
        AppSpacing.x18,
        AppSpacing.x12,
        AppSpacing.x18,
        max(AppSpacing.x12, MediaQuery.paddingOf(context).bottom),
      ),
      decoration: BoxDecoration(
        color: c.bg,
      ),
      child: Center(
        child: ConstrainedBox(
          constraints: const BoxConstraints(maxWidth: kGmChatColumn),
          child: Column(
            mainAxisSize: MainAxisSize.min,
            crossAxisAlignment: CrossAxisAlignment.stretch,
            children: [
              if (_showPopup && _filteredCandidates.isNotEmpty) ...[
                _MentionCandidatePopup(
                  candidates: _filteredCandidates,
                  selectedIndex: _selectedIndex,
                  onSelect: _applyCandidate,
                ),
                const Gap(AppSpacing.x8),
              ],
              Container(
                padding: const EdgeInsets.all(AppSpacing.x8),
                decoration: BoxDecoration(
                  color: c.surface,
                  borderRadius: BorderRadius.circular(AppRadius.lg),
                  border: Border.all(color: c.border2),
                ),
                child: Column(
                  crossAxisAlignment: CrossAxisAlignment.stretch,
                  children: [
                    Padding(
                      padding: const EdgeInsets.all(AppSpacing.x8),
                      child: Focus(
                        onKeyEvent: _ownsFocusNode ? null : _onKey,
                        child: AppTextField(
                          controller: widget.controller,
                          focusNode: _focusNode,
                          enabled: widget.enabled,
                          maxLines: 4,
                          minLines: 1,
                          fieldStyle: AppFieldStyle.bare,
                          style: context.text.bodyLarge!.copyWith(
                            color: c.textH,
                          ),
                          hint: widget.hint ??
                              context.l10n.dungeonMasterInputHint,
                          onSubmitted: (_) {
                            if (!_showPopup) widget.onSend();
                          },
                        ),
                      ),
                    ),
                    Row(
                      children: [
                        Expanded(
                          child: Align(
                            alignment: AlignmentDirectional.centerStart,
                            child: widget.onStop == null
                                ? _target(context)
                                : Padding(
                                    padding: const EdgeInsets.only(
                                      left: AppSpacing.x8,
                                    ),
                                    child: Text(
                                      widget.status,
                                      style: context.text.bodySmall!.copyWith(
                                        color: c.textM,
                                      ),
                                    ),
                                  ),
                          ),
                        ),
                        const Gap(AppSpacing.x8),
                        if (widget.onStop == null)
                          _SendBtn(
                            onTap: widget.enabled ? widget.onSend : () {},
                          )
                        else
                          SecondaryButton(
                            label: context.l10n.gmStop,
                            icon: LineIconGlyph.stopCircle,
                            size: AppButtonSize.compact,
                            color: c.textH,
                            onPressed: widget.onStop,
                          ),
                      ],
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

class _MentionCandidatePopup extends StatelessWidget {
  final List<MentionCandidate> candidates;
  final int selectedIndex;
  final ValueChanged<MentionCandidate> onSelect;

  const _MentionCandidatePopup({
    required this.candidates,
    required this.selectedIndex,
    required this.onSelect,
  });

  @override
  Widget build(BuildContext context) {
    final c = context.colors;

    return Container(
      constraints: const BoxConstraints(maxHeight: 230),
      decoration: BoxDecoration(
        color: c.card,
        borderRadius: BorderRadius.circular(AppRadius.lg),
        border: Border.all(color: c.border2),
        boxShadow: AppShadows.md(context),
      ),
      clipBehavior: Clip.antiAlias,
      child: Column(
        mainAxisSize: MainAxisSize.min,
        crossAxisAlignment: CrossAxisAlignment.stretch,
        children: [
          Container(
            padding: const EdgeInsets.symmetric(
              horizontal: AppSpacing.x12,
              vertical: AppSpacing.x8,
            ),
            decoration: BoxDecoration(
              color: c.card2,
              border: Border(bottom: BorderSide(color: c.hairline)),
            ),
            child: Row(
              children: [
                LineIcon(LineIconGlyph.sparkles, size: 13, color: c.gold),
                const Gap(AppSpacing.x6),
                Text(
                  context.l10n.gmMentionPopupTitle,
                  style: context.text.labelSmall!.copyWith(
                    color: c.gold,
                    fontWeight: FontWeight.w700,
                  ),
                ),
              ],
            ),
          ),
          Flexible(
            child: ListView.separated(
              shrinkWrap: true,
              padding: const EdgeInsets.symmetric(vertical: AppSpacing.x4),
              itemCount: candidates.length,
              separatorBuilder: (_, __) =>
                  Divider(height: 1, color: c.hairline),
              itemBuilder: (context, i) {
                final cand = candidates[i];
                final isSelected = i == selectedIndex;
                return InkWell(
                  onTap: () => onSelect(cand),
                  child: Container(
                    padding: const EdgeInsets.symmetric(
                      horizontal: AppSpacing.x12,
                      vertical: AppSpacing.x8,
                    ),
                    color: isSelected
                        ? c.primary.withValues(alpha: 0.14)
                        : AppColors.transparent,
                    child: Row(
                      children: [
                        Container(
                          width: 24,
                          height: 24,
                          decoration: BoxDecoration(
                            color: cand.isAllTeam
                                ? c.gold.withValues(alpha: 0.2)
                                : _accentFor(
                                    cand.characterType ?? '',
                                  ).withValues(alpha: 0.2),
                            shape: BoxShape.circle,
                          ),
                          alignment: Alignment.center,
                          child: LineIcon(
                            cand.isAllTeam
                                ? LineIconGlyph.guilds
                                : LineIconGlyph.bot,
                            size: 13,
                            color: cand.isAllTeam
                                ? c.gold
                                : _accentFor(cand.characterType ?? ''),
                          ),
                        ),
                        const Gap(AppSpacing.x8),
                        Expanded(
                          child: Column(
                            crossAxisAlignment: CrossAxisAlignment.start,
                            children: [
                              Text(
                                cand.mentionText,
                                style: context.text.bodyMedium!.copyWith(
                                  color: isSelected ? c.textH : c.textB,
                                  fontWeight: isSelected
                                      ? FontWeight.w700
                                      : FontWeight.w500,
                                ),
                              ),
                              if (cand.isAllTeam)
                                Text(
                                  context.l10n.gmMentionAllTeamDesc,
                                  style: context.text.bodySmall!.copyWith(
                                    color: c.textM,
                                  ),
                                )
                              else if (cand.characterType != null)
                                Text(
                                  _archetypeLabel(cand.characterType!),
                                  style: context.text.bodySmall!.copyWith(
                                    color: _accentFor(cand.characterType!),
                                  ),
                                ),
                            ],
                          ),
                        ),
                        if (isSelected)
                          LineIcon(
                            LineIconGlyph.arrowRight,
                            size: 13,
                            color: c.primary,
                          ),
                      ],
                    ),
                  ),
                );
              },
            ),
          ),
        ],
      ),
    );
  }
}

class _SendBtn extends StatelessWidget {
  final VoidCallback onTap;
  const _SendBtn({required this.onTap});

  @override
  Widget build(BuildContext context) {
    final c = context.colors;
    return Semantics(
      button: true,
      enabled: true,
      label: context.l10n.dungeonMasterSend,
      excludeSemantics: true,
      child: InkWell(
        onTap: onTap,
        borderRadius: BorderRadius.circular(AppRadius.sm),
        child: Container(
          width: 36,
          height: 36,
          decoration: BoxDecoration(
            color: c.primary,
            borderRadius: BorderRadius.circular(AppRadius.sm),
          ),
          alignment: Alignment.center,
          child: LineIcon(LineIconGlyph.arrowUp, size: 18, color: c.onPrimary),
        ),
      ),
    );
  }
}
