// Side panel of the full-screen editors.
import 'package:agent_tale_core/tokens/ui.dart';
import 'package:flutter/material.dart';

/// Shared full-screen side panel. The owning editor controls width, visibility,
/// shortcuts, and the scroll behavior of its content.
class ToolPanel extends StatelessWidget {
  const ToolPanel({
    super.key,
    this.dividerAtStart = false,
    this.heading,
    this.action,
    required this.child,
  });

  final bool dividerAtStart;
  final Widget? heading;
  final Widget? action;
  final Widget child;

  @override
  Widget build(BuildContext context) {
    final c = context.colors;
    final divider = BorderSide(color: c.hairline);
    final heading = this.heading;
    final action = this.action;
    return DecoratedBox(
      decoration: BoxDecoration(
        color: c.surface,
        border: BorderDirectional(
          start: dividerAtStart ? divider : BorderSide.none,
          end: dividerAtStart ? BorderSide.none : divider,
        ),
      ),
      child: Column(
        crossAxisAlignment: CrossAxisAlignment.stretch,
        children: [
          if (heading != null || action != null)
            Padding(
              padding: const EdgeInsetsDirectional.only(end: AppSpacing.x4),
              child: Row(
                mainAxisAlignment: MainAxisAlignment.center,
                children: [
                  if (heading != null) Expanded(child: heading),
                  if (action != null) action,
                ],
              ),
            ),
          Expanded(child: child),
        ],
      ),
    );
  }
}
