// General-purpose full-screen loading state, built around the Agent Tale
// brand mark — used for app bootstrap and any other "waiting on something"
// moment that deserves more than a bare spinner.

import 'package:agent_tale_core/tokens/ui.dart';
import 'package:agent_tale_core/utils/animations.dart';
import 'package:agent_tale_core/widgets/brand_mark.dart';
import 'package:agent_tale_core/widgets/brand_wordmark.dart';
import 'package:flutter/material.dart';

class AppLoadingScreen extends StatefulWidget {
  final String message;
  const AppLoadingScreen({super.key, this.message = 'Loading Agent Tale…'});

  @override
  State<AppLoadingScreen> createState() => _AppLoadingScreenState();
}

class _AppLoadingScreenState extends State<AppLoadingScreen>
    with SingleTickerProviderStateMixin {
  // repeat(reverse: true) + an ease-in-out curve gives continuous velocity
  // (no snap at the turnaround points), which reads as smooth rather than
  // the jerky feel a manual triangle-wave breathing effect had.
  late final AnimationController _ctrl = AnimationController(
    vsync: this,
    duration: AppAnimations.breatheLoop,
  )..repeat(reverse: true);
  late final Animation<double> _scale = Tween(begin: 1.0, end: 1.07)
      .animate(CurvedAnimation(parent: _ctrl, curve: Curves.easeInOut));

  @override
  void dispose() {
    _ctrl.dispose();
    super.dispose();
  }

  @override
  Widget build(BuildContext context) {
    final c = context.colors;
    return Scaffold(
      backgroundColor: c.bg,
      body: Center(
        child: Column(
          mainAxisSize: MainAxisSize.min,
          children: [
            // Isolated in its own repaint layer and its own tiny animated
            // subtree — the rest of the column (text, progress bar) is built
            // once and never touched again, so only this small icon repaints
            // every frame instead of the whole screen.
            RepaintBoundary(
              child: ScaleTransition(
                scale: _scale,
                child: DecoratedBox(
                  decoration: BoxDecoration(
                    shape: BoxShape.circle,
                    boxShadow: [
                      BoxShadow(
                        color: c.gold.withValues(alpha: 0.26),
                        blurRadius: 28,
                        spreadRadius: 2,
                      ),
                    ],
                  ),
                  child: const Padding(
                    padding: EdgeInsets.all(AppSpacing.x14),
                    child: BrandMark(size: 52),
                  ),
                ),
              ),
            ),
            const SizedBox(height: AppSpacing.x22),
            const BrandWordmark(product: BrandProduct.agentTale),
            const SizedBox(height: AppSpacing.x14),
            SizedBox(
              width: 120,
              height: 2,
              child: ClipRRect(
                borderRadius: BorderRadius.circular(AppRadius.hair),
                child: LinearProgressIndicator(
                  backgroundColor: c.hairline,
                  valueColor: AlwaysStoppedAnimation(c.gold),
                ),
              ),
            ),
            const SizedBox(height: AppSpacing.x14),
            Text(
              widget.message,
              style: context.text.bodySmall!.copyWith(color: c.textM),
            ),
          ],
        ),
      ),
    );
  }
}
