// Shared chat building blocks: send button, typing dots, message bubble and
// composer shell. The guild room, agent chat and the assistant panel each
// carried their own copy of these (same shapes, drifting sizes and paddings).

import 'dart:math' as math;

import 'package:agent_tale_core/tokens/ui.dart';
import 'package:agent_tale_core/utils/animations.dart';
import 'package:agent_tale_core/widgets/app_form_fields.dart';
import 'package:agent_tale_core/widgets/line_icon.dart';
import 'package:flutter/material.dart';

/// Filled square "send" control. A null [onTap] renders the muted, disabled
/// look. Keyboard focus and Enter/Space activation come from
/// [FocusableActionDetector], like `HoverCard` and `AppIconButton`.
class ChatSendButton extends StatefulWidget {
  final VoidCallback? onTap;

  /// Tooltip and accessible name.
  final String tooltip;

  /// Edge of the square.
  final double size;

  const ChatSendButton({
    super.key,
    required this.onTap,
    required this.tooltip,
    this.size = ChatSendButton.defaultSize,
    this.radius = AppRadius.md,
  });

  /// Corner radius — `AppRadius.pill` for the round send button of a pill
  /// composer.
  final double radius;

  /// Matches the composer pill's 40px control height.
  static const double defaultSize = 40;

  @override
  State<ChatSendButton> createState() => _ChatSendButtonState();
}

class _ChatSendButtonState extends State<ChatSendButton> {
  bool _hovered = false;
  bool _focused = false;

  @override
  Widget build(BuildContext context) {
    final c = context.colors;
    final onTap = widget.onTap;
    final enabled = onTap != null;
    final lit = enabled && (_hovered || _focused);
    final fill = !enabled
        ? c.card2
        : (lit
            ? Color.alphaBlend(c.onPrimary.withValues(alpha: 0.12), c.primary)
            : c.primary);
    return Semantics(
      button: true,
      enabled: enabled,
      label: widget.tooltip,
      onTap: onTap,
      child: Tooltip(
        message: widget.tooltip,
        waitDuration: AppAnimations.tooltipWait,
        excludeFromSemantics: true,
        child: FocusableActionDetector(
          enabled: enabled,
          mouseCursor:
              enabled ? SystemMouseCursors.click : SystemMouseCursors.basic,
          onShowFocusHighlight: (v) => setState(() => _focused = v),
          actions: {
            ActivateIntent:
                CallbackAction<ActivateIntent>(onInvoke: (_) => onTap?.call()),
          },
          child: MouseRegion(
            onEnter: (_) => setState(() => _hovered = true),
            onExit: (_) => setState(() => _hovered = false),
            child: GestureDetector(
              behavior: HitTestBehavior.opaque,
              onTap: onTap,
              child: AnimatedContainer(
                duration: AppAnimations.hoverDuration,
                curve: AppAnimations.hoverCurve,
                width: widget.size,
                height: widget.size,
                alignment: Alignment.center,
                decoration: BoxDecoration(
                  color: fill,
                  borderRadius: BorderRadius.circular(widget.radius),
                ),
                child: LineIcon(
                  LineIconGlyph.arrowUp,
                  size: widget.size / 2,
                  color: enabled ? c.onPrimary : c.textM,
                ),
              ),
            ),
          ),
        ),
      ),
    );
  }
}

/// Three pulsing dots — the "agent is thinking" indicator.
class TypingDots extends StatefulWidget {
  /// Dot colour; defaults to `textM`.
  final Color? color;
  const TypingDots({super.key, this.color});

  /// Diameter of one dot.
  static const double dotSize = 6;

  @override
  State<TypingDots> createState() => _TypingDotsState();
}

class _TypingDotsState extends State<TypingDots>
    with SingleTickerProviderStateMixin {
  late final AnimationController _ctrl =
      AnimationController(vsync: this, duration: AppAnimations.pulseLoop)
        ..repeat();

  @override
  void dispose() {
    _ctrl.dispose();
    super.dispose();
  }

  @override
  Widget build(BuildContext context) {
    final color = widget.color ?? context.colors.textM;
    return ExcludeSemantics(
      child: AnimatedBuilder(
        animation: _ctrl,
        builder: (_, __) => Row(
          mainAxisSize: MainAxisSize.min,
          children: [
            for (var i = 0; i < 3; i++) ...[
              if (i > 0) const Gap(AppSpacing.x5),
              Opacity(
                opacity: 0.3 +
                    0.7 * math.sin((_ctrl.value * 2 * math.pi) - i * 0.6).abs(),
                child: Container(
                  width: TypingDots.dotSize,
                  height: TypingDots.dotSize,
                  decoration:
                      BoxDecoration(color: color, shape: BoxShape.circle),
                ),
              ),
            ],
          ],
        ),
      ),
    );
  }
}

enum ChatRole { user, agent }

/// Message bubble with the speech corner (a small radius on the speaker's
/// top corner). `agent` bubbles use the card tone, outlined in [accent] when
/// given (`border` otherwise); `user` bubbles are primary-tinted and
/// right-aligned.
///
/// Width: [maxWidth] when set (a bubble inside a fixed-width panel),
/// otherwise [widthFactor] of the viewport.
class ChatBubble extends StatelessWidget {
  final ChatRole role;
  final Widget child;
  final Color? accent;
  final double widthFactor;
  final double? maxWidth;

  const ChatBubble({
    super.key,
    required this.role,
    required this.child,
    this.accent,
    this.widthFactor = 0.78,
    this.maxWidth,
  });

  @override
  Widget build(BuildContext context) {
    final c = context.colors;
    final isUser = role == ChatRole.user;
    final a = accent;
    final outline = isUser
        ? c.primary.withValues(alpha: 0.30)
        : (a == null ? c.border : a.withValues(alpha: 0.24));
    final fill = isUser
        ? Color.alphaBlend(c.primary.withValues(alpha: 0.16), c.card)
        : c.card;
    const big = Radius.circular(AppRadius.lg);
    const small = Radius.circular(AppRadius.xxs);

    final bubble = Container(
      constraints: BoxConstraints(
        maxWidth: maxWidth ?? MediaQuery.sizeOf(context).width * widthFactor,
      ),
      padding: const EdgeInsets.symmetric(
        horizontal: AppSpacing.x14,
        vertical: AppSpacing.x11,
      ),
      decoration: BoxDecoration(
        color: fill,
        borderRadius: BorderRadius.only(
          topLeft: isUser ? big : small,
          topRight: isUser ? small : big,
          bottomLeft: big,
          bottomRight: big,
        ),
        border: Border.all(color: outline),
      ),
      child: child,
    );

    return Row(
      mainAxisAlignment:
          isUser ? MainAxisAlignment.end : MainAxisAlignment.start,
      children: [Flexible(child: bubble)],
    );
  }
}

/// Composer: an optional [header] row (mention chips), the bordered input
/// pill with a [ChatSendButton], and an optional [footer] line (a caption).
/// The caller owns the controller and focus node.
///
/// Send is enabled only while [enabled] is true, [busy] is false and the
/// field holds non-whitespace text. [enabled] false also locks the field;
/// [busy] keeps it editable while a reply is pending.
///
/// Pass [onKeyEvent] for a multiline field whose Enter key the caller handles
/// (Shift+Enter = newline); without it Enter submits.
class ChatComposer extends StatefulWidget {
  final TextEditingController controller;
  final FocusNode? focusNode;
  final VoidCallback onSend;
  final String hint;

  /// Tooltip / accessible name of the send button.
  final String sendLabel;
  final bool enabled;
  final bool busy;
  final Widget? header;
  final Widget? footer;
  final FocusOnKeyEventCallback? onKeyEvent;

  /// Lines before the field scrolls (ignored with [onKeyEvent], which grows
  /// up to [maxInputHeight]).
  final int maxLines;
  final double maxInputHeight;

  /// Input text style; defaults to `bodyLarge`.
  final TextStyle? style;
  final double maxWidth;

  /// Bar fill; defaults to `surface` (pass the host's fill inside a panel).
  final Color? color;

  const ChatComposer({
    super.key,
    required this.controller,
    required this.onSend,
    required this.hint,
    required this.sendLabel,
    this.focusNode,
    this.enabled = true,
    this.busy = false,
    this.header,
    this.footer,
    this.onKeyEvent,
    this.maxLines = 4,
    this.maxInputHeight = 120,
    this.style,
    this.maxWidth = AppSizing.chatColumnMax,
    this.color,
  });

  @override
  State<ChatComposer> createState() => _ChatComposerState();
}

class _ChatComposerState extends State<ChatComposer> {
  @override
  void initState() {
    super.initState();
    widget.controller.addListener(_onChanged);
  }

  @override
  void didUpdateWidget(ChatComposer old) {
    super.didUpdateWidget(old);
    if (old.controller != widget.controller) {
      old.controller.removeListener(_onChanged);
      widget.controller.addListener(_onChanged);
    }
  }

  @override
  void dispose() {
    widget.controller.removeListener(_onChanged);
    super.dispose();
  }

  void _onChanged() => setState(() {});

  @override
  Widget build(BuildContext context) {
    final c = context.colors;
    final canSend = widget.enabled &&
        !widget.busy &&
        widget.controller.text.trim().isNotEmpty;
    final multiline = widget.onKeyEvent != null;
    final style = widget.style ??
        context.text.bodyLarge!.copyWith(color: c.textH, height: 1.5);

    Widget field = AppTextField(
      controller: widget.controller,
      focusNode: widget.focusNode,
      enabled: widget.enabled,
      minLines: 1,
      maxLines: multiline ? null : widget.maxLines,
      keyboardType: multiline ? TextInputType.multiline : null,
      textInputAction: multiline ? TextInputAction.newline : null,
      fieldStyle: AppFieldStyle.bare,
      style: style,
      hint: widget.hint,
      onSubmitted: multiline
          ? null
          : (_) {
              if (canSend) widget.onSend();
            },
    );
    if (multiline) {
      field = ConstrainedBox(
        constraints: BoxConstraints(maxHeight: widget.maxInputHeight),
        child: Focus(onKeyEvent: widget.onKeyEvent, child: field),
      );
    }

    final header = widget.header;
    final footer = widget.footer;
    return Container(
      padding: EdgeInsets.fromLTRB(
        AppSpacing.x18,
        AppSpacing.x12,
        AppSpacing.x18,
        math.max(AppSpacing.x12, MediaQuery.paddingOf(context).bottom),
      ),
      decoration: BoxDecoration(
        color: widget.color ?? c.surface,
        border: Border(top: BorderSide(color: c.hairline)),
      ),
      child: Center(
        heightFactor: 1,
        child: ConstrainedBox(
          constraints: BoxConstraints(maxWidth: widget.maxWidth),
          child: Column(
            mainAxisSize: MainAxisSize.min,
            crossAxisAlignment: CrossAxisAlignment.stretch,
            children: [
              if (header != null)
                Padding(
                  padding: const EdgeInsets.only(bottom: AppSpacing.x9),
                  child: header,
                ),
              Container(
                // Children align to the bottom so the send button stays
                // pinned as a multi-line field grows.
                padding: const EdgeInsets.fromLTRB(
                  AppSpacing.x14,
                  AppSpacing.x8,
                  AppSpacing.x8,
                  AppSpacing.x8,
                ),
                decoration: BoxDecoration(
                  color: c.bg,
                  borderRadius: BorderRadius.circular(AppRadius.lg),
                  border: Border.all(color: c.border),
                ),
                child: Row(
                  crossAxisAlignment: CrossAxisAlignment.end,
                  children: [
                    Expanded(
                      child: Padding(
                        padding:
                            const EdgeInsets.symmetric(vertical: AppSpacing.x7),
                        child: field,
                      ),
                    ),
                    const Gap(AppSpacing.x8),
                    ChatSendButton(
                      onTap: canSend ? widget.onSend : null,
                      tooltip: widget.sendLabel,
                    ),
                  ],
                ),
              ),
              if (footer != null) ...[
                const Gap(AppSpacing.x6),
                footer,
              ],
            ],
          ),
        ),
      ),
    );
  }
}
