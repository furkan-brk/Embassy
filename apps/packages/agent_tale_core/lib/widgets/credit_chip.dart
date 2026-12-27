// Credit balance in the top bar.
import 'package:agent_tale_core/auth/auth_controller.dart';
import 'package:agent_tale_core/tokens/ui.dart';
import 'package:agent_tale_core/utils/animations.dart';
import 'package:agent_tale_core/widgets/app_focus_ring.dart';
import 'package:agent_tale_core/widgets/line_icon.dart';
import 'package:flutter/material.dart';
import 'package:get/get.dart';
import 'package:go_router/go_router.dart';

/// Always-visible, tappable credit balance pill for the app chrome. Routes to
/// the wallet placeholder on tap. Shown regardless of connection state for
/// this design pass (the mock always renders it in the top bar).
///
/// 40px tall like every other top-bar control. No glow — a plain gold-tinted
/// outline, kept subtle so it doesn't dominate the row.
class CreditChip extends StatefulWidget {
  final bool compact;
  const CreditChip({super.key, this.compact = false});

  @override
  State<CreditChip> createState() => _CreditChipState();
}

class _CreditChipState extends State<CreditChip> {
  bool _hover = false;

  @override
  Widget build(BuildContext context) {
    final c = context.colors;
    final auth = AuthController.to;

    return Obx(() {
      final credits = auth.credits.value;
      // Thousands separator matching the mock's mono "8,420" rendering.
      final label = credits
          .toString()
          .replaceAllMapped(RegExp(r'\B(?=(\d{3})+(?!\d))'), (_) => ',');
      return Semantics(
        button: true,
        label: context.l10n.creditsSemantics,
        child: MouseRegion(
          cursor: SystemMouseCursors.click,
          onEnter: (_) => setState(() => _hover = true),
          onExit: (_) => setState(() => _hover = false),
          child: AppFocusRing(
            onTap: () => context.go('/wallet'),
            child: AnimatedContainer(
              duration: AppAnimations.hoverDuration,
              height: AppSizing.topBarControl,
              padding: EdgeInsets.symmetric(
                horizontal: widget.compact ? AppSpacing.x8 : AppSpacing.x14,
              ),
              decoration: BoxDecoration(
                color: c.card2,
                borderRadius: BorderRadius.circular(AppRadius.md),
                border: Border.all(
                  color: c.gold.withValues(alpha: _hover ? 0.55 : 0.35),
                ),
              ),
              child: Row(
                mainAxisSize: MainAxisSize.min,
                children: [
                  LineIcon(LineIconGlyph.bolt, color: c.gold, size: 15),
                  const Gap(AppSpacing.x6),
                  Text(
                    label,
                    style: context.monoWith(
                      weight: FontWeight.w600,
                      color: c.textH,
                    ),
                  ),
                ],
              ),
            ),
          ),
        ),
      );
    });
  }
}
