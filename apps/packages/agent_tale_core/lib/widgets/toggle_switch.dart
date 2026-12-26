// Shared toggle switch — the 44×25 pill switch from the design spec, used by
// Settings (prefs) and future Reflexes/Tester Squad surfaces. Prefer this over
// raw Material `Switch` where the spec's compact pill is wanted.

import 'package:agent_tale_core/tokens/ui.dart';
import 'package:agent_tale_core/utils/animations.dart';
import 'package:agent_tale_core/widgets/app_focus_ring.dart';
import 'package:flutter/material.dart';

class ToggleSwitch extends StatelessWidget {
  final bool value;
  final ValueChanged<bool>? onChanged;

  /// Accent for the "on" track. Defaults to theme primary.
  final Color? activeColor;

  /// Optional semantic label for screen readers.
  final String? semanticLabel;

  const ToggleSwitch({
    super.key,
    required this.value,
    this.onChanged,
    this.activeColor,
    this.semanticLabel,
  });

  @override
  Widget build(BuildContext context) {
    final c = context.colors;
    final accent = activeColor ?? c.primary;
    final enabled = onChanged != null;

    return Semantics(
      label: semanticLabel,
      toggled: value,
      button: true,
      enabled: enabled,
      excludeSemantics: true,
      child: MouseRegion(
        cursor:
            enabled ? SystemMouseCursors.click : SystemMouseCursors.forbidden,
        child: AppFocusRing(
          onTap: enabled ? () => onChanged!(!value) : null,
          radius: AppRadius.pill,
          child: AnimatedContainer(
            duration: AppAnimations.fast,
            width: 44,
            height: 25,
            padding: const EdgeInsets.all(AppSpacing.x2),
            alignment: value ? Alignment.centerRight : Alignment.centerLeft,
            decoration: BoxDecoration(
              color: value ? accent.withValues(alpha: 0.85) : c.card2,
              borderRadius: BorderRadius.circular(AppRadius.pill),
              border: Border.all(color: value ? accent : c.borderStrong),
            ),
            child: Container(
              width: 19,
              height: 19,
              decoration: BoxDecoration(
                color: value ? c.onPrimary : c.textM,
                shape: BoxShape.circle,
              ),
            ),
          ),
        ),
      ),
    );
  }
}
