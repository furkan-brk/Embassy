// The round Dungeon Master button floating over every node page.
import 'package:agent_tale_core/tokens/ui.dart';
import 'package:agent_tale_core/widgets/app_focus_ring.dart';
import 'package:agent_tale_core/widgets/line_icon.dart';
import 'package:flutter/material.dart';

class NodeChatBubble extends StatelessWidget {
  const NodeChatBubble({super.key, required this.onOpen, this.focusNode});

  final VoidCallback onOpen;
  final FocusNode? focusNode;

  @override
  Widget build(BuildContext context) {
    final c = context.colors;
    final label = context.l10n.shellAssistantOpen;
    return Tooltip(
      message: label,
      excludeFromSemantics: true,
      child: Semantics(
        button: true,
        label: label,
        child: AppFocusRing(
          radius: AppRadius.pill,
          focusNode: focusNode,
          onTap: onOpen,
          child: Container(
            width: AppSizing.floatingAction,
            height: AppSizing.floatingAction,
            alignment: Alignment.center,
            decoration: BoxDecoration(
              color: c.primary,
              shape: BoxShape.circle,
              boxShadow: AppShadows.float(context),
            ),
            child: LineIcon(LineIconGlyph.chat, size: 24, color: c.onPrimary),
          ),
        ),
      ),
    );
  }
}
