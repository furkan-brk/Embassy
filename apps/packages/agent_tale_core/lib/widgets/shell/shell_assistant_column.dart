// Kenar Notu assistant column (`KAssistant.dc.html`): 320px open / 64px rail,
// width animated over 180ms, on the shell to the right of the page.
//
// Open: 72px header ("ASSISTANT" · bell · close), the conversation, and the
// pill composer. Closed: bell + open button. The conversation and composer
// are the host's (the real assistant controller); this widget is the frame.

import 'package:agent_tale_core/agent_tale_core.dart';
import 'package:flutter/material.dart';

class ShellAssistantColumn extends StatelessWidget {
  final bool open;
  final VoidCallback onToggle;

  /// The notification bell (a [ShellIconButton] with the unread pill); null
  /// when the host shows it elsewhere.
  final Widget? bell;

  /// Width while open.
  final double openWidth;

  /// Conversation shown while open.
  final Widget body;

  /// Composer pinned under [body]; null hides it (signed out).
  final Widget? composer;

  const ShellAssistantColumn({
    super.key,
    required this.open,
    required this.onToggle,
    this.bell,
    this.openWidth = AppSizing.assistantPanel,
    required this.body,
    this.composer,
  });

  @override
  Widget build(BuildContext context) {
    final c = context.colors;
    final width = open ? openWidth : AppSizing.assistantRail;
    final comp = composer;
    return ClipRect(
      child: AnimatedContainer(
        duration: AppAnimations.collapse,
        curve: Curves.easeOut,
        width: width,
        color: c.shellBg,
        // Laid out at the final width and anchored right, so the header
        // controls stay put while the column grows to the left.
        child: OverflowBox(
          minWidth: 0,
          maxWidth: openWidth,
          alignment: Alignment.topRight,
          child: SizedBox(
            width: width,
            child: Semantics(
              container: true,
              explicitChildNodes: true,
              label: context.l10n.assistantTitle,
              child: open
                  ? Column(
                      crossAxisAlignment: CrossAxisAlignment.stretch,
                      children: [
                        _Header(bell: bell, onClose: onToggle),
                        Expanded(child: body),
                        if (comp != null) comp,
                      ],
                    )
                  : Padding(
                      padding: const EdgeInsets.only(
                        top: AppSpacing.x14,
                        bottom: AppSpacing.x16,
                      ),
                      child: Column(
                        children: [
                          if (bell != null) ...[
                            bell!,
                            const Gap(AppSpacing.x8),
                          ],
                          ShellIconButton(
                            icon: LineIconGlyph.chat,
                            mark: const DungeonMasterMark.plain(),
                            label: context.l10n.shellAssistantOpen,
                            framed: true,
                            onTap: onToggle,
                          ),
                        ],
                      ),
                    ),
            ),
          ),
        ),
      ),
    );
  }
}

class _Header extends StatelessWidget {
  final Widget? bell;
  final VoidCallback onClose;
  const _Header({required this.bell, required this.onClose});

  @override
  Widget build(BuildContext context) {
    final c = context.colors;
    return Container(
      height: AppSizing.shellBar,
      padding: const EdgeInsets.fromLTRB(
        AppSpacing.x24,
        AppSpacing.x8,
        AppSpacing.x8,
        0,
      ),
      child: Row(
        children: [
          const DungeonMasterMark.plain(),
          const Gap(AppSpacing.x8),
          Expanded(
            child: Text(
              context.l10n.shellAssistantLabel,
              maxLines: 1,
              overflow: TextOverflow.ellipsis,
              style: context.type.eyebrow.copyWith(color: c.shellAccent),
            ),
          ),
          if (bell != null) ...[bell!, const Gap(AppSpacing.x4)],
          ShellIconButton(
            icon: LineIconGlyph.panelRightClose,
            label: context.l10n.shellAssistantClose,
            onTap: onClose,
          ),
        ],
      ),
    );
  }
}

/// Pill composer at the foot of the column (design: margin 12 16 16, padding
/// 6 6 6 16, `shellRaised` pill in a hairline, 36px round send button).
/// Must sit inside a `ShellScope` so the field and send button take shell
/// colours.
class ShellAssistantComposer extends StatefulWidget {
  final TextEditingController controller;
  final VoidCallback onSend;
  final bool busy;

  const ShellAssistantComposer({
    super.key,
    required this.controller,
    required this.onSend,
    this.busy = false,
  });

  static const double sendSize = AppSpacing.x36;

  @override
  State<ShellAssistantComposer> createState() => _ShellAssistantComposerState();
}

class _ShellAssistantComposerState extends State<ShellAssistantComposer> {
  @override
  void initState() {
    super.initState();
    widget.controller.addListener(_changed);
  }

  @override
  void didUpdateWidget(ShellAssistantComposer old) {
    super.didUpdateWidget(old);
    if (old.controller != widget.controller) {
      old.controller.removeListener(_changed);
      widget.controller.addListener(_changed);
    }
  }

  @override
  void dispose() {
    widget.controller.removeListener(_changed);
    super.dispose();
  }

  void _changed() => setState(() {});

  @override
  Widget build(BuildContext context) {
    final c = context.colors;
    final l10n = context.l10n;
    final canSend = !widget.busy && widget.controller.text.trim().isNotEmpty;
    return Container(
      margin: const EdgeInsets.fromLTRB(
        AppSpacing.x16,
        AppSpacing.x12,
        AppSpacing.x16,
        AppSpacing.x16,
      ),
      padding: const EdgeInsets.fromLTRB(
        AppSpacing.x16,
        AppSpacing.x6,
        AppSpacing.x6,
        AppSpacing.x6,
      ),
      decoration: BoxDecoration(
        color: c.shellRaised,
        borderRadius: BorderRadius.circular(AppRadius.pill),
        border: Border.all(color: c.shellHairline),
      ),
      child: Row(
        children: [
          Expanded(
            child: AppTextField(
              controller: widget.controller,
              fieldStyle: AppFieldStyle.bare,
              hint: l10n.assistantInputHint,
              semanticLabel: l10n.assistantInputHint,
              style: context.text.bodyMedium!.copyWith(color: c.onShell),
              onSubmitted: (_) {
                if (canSend) widget.onSend();
              },
            ),
          ),
          const Gap(AppSpacing.x8),
          ChatSendButton(
            onTap: canSend ? widget.onSend : null,
            tooltip: l10n.commonSend,
            size: ShellAssistantComposer.sendSize,
            radius: AppRadius.pill,
          ),
        ],
      ),
    );
  }
}
