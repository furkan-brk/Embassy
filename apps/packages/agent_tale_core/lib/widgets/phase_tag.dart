// Quiet phase tag for surfaces that are not built yet (faz 5, prototype v10's
// "Planned"): one muted word beside the page title, never a coloured chip and
// never in the sidebar. The tooltip and the screen-reader label say what it
// means. Remove it from a page once the page is wired to the backend.

import 'package:agent_tale_core/tokens/ui.dart';
import 'package:flutter/material.dart';

class PhaseTag extends StatelessWidget {
  const PhaseTag({super.key});

  @override
  Widget build(BuildContext context) {
    final l10n = context.l10n;
    return Semantics(
      label: '${l10n.phaseTagPlanned}. ${l10n.phaseTagPlannedHint}',
      excludeSemantics: true,
      child: Tooltip(
        message: l10n.phaseTagPlannedHint,
        child: Text(
          l10n.phaseTagPlanned,
          style: context.text.bodySmall!.copyWith(
            color: context.colors.textM,
            fontWeight: FontWeight.w500,
          ),
        ),
      ),
    );
  }
}
