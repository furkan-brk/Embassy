// Visible "sample data" notice for pages that render fixtures instead of the
// user's data (Reflexes, Tester Squad, Image Engines — v3.222). The quiet
// PhaseTag beside a title was easy to miss while the page itself showed
// "1,284 fires · 97.2% success" as if it were real; this sits above the
// content in plain words. Remove it from a page once it reads real data.

import 'package:agent_tale_core/tokens/ui.dart';
import 'package:agent_tale_core/widgets/editorial.dart';
import 'package:flutter/material.dart';

class DemoDataBanner extends StatelessWidget {
  /// Optional page-specific second sentence (what is not saved / not real).
  final String? detail;
  const DemoDataBanner({super.key, this.detail});

  @override
  Widget build(BuildContext context) {
    final l10n = context.l10n;
    final extra = detail;
    return Semantics(
      container: true,
      label: l10n.demoDataBannerSemantics,
      child: InlineNote(
        extra == null ? l10n.demoDataBanner : '${l10n.demoDataBanner} $extra',
        tone: NoteTone.warn,
      ),
    );
  }
}
