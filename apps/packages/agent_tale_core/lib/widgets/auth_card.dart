// Shared card shell for the auth screens (`/authorize`, `/cli-login`, and
// Finter Tail's sign-in). Moved to core so finter_tail_ui can use it.
//
// Originally for the browser-handoff screens (`/authorize` and
// `/cli-login`). Both screens used to carry byte-near-identical private
// `_CardFrame` / `_InvalidCallbackCard` copies that differed only in their
// l10n keys; those keys are now constructor parameters.

import 'package:agent_tale_core/tokens/ui.dart';
import 'package:agent_tale_core/widgets/line_icon.dart';
import 'package:flutter/material.dart';

/// Full-width card surface with generous vertical padding; its children are
/// stacked in a centred, shrink-wrapped column.
class AuthCardFrame extends StatelessWidget {
  /// Border tint; defaults to the theme `border` token.
  final Color? borderColor;
  final List<Widget> children;
  final CrossAxisAlignment contentAlignment;

  const AuthCardFrame({
    super.key,
    this.borderColor,
    this.contentAlignment = CrossAxisAlignment.center,
    required this.children,
  });

  /// Size of the hero glyph at the top of every auth card.
  static const double heroIcon = 40;

  @override
  Widget build(BuildContext context) {
    final c = context.colors;
    return LayoutBuilder(
      builder: (context, box) {
        return Container(
          width: double.infinity,
          padding: EdgeInsets.symmetric(
            horizontal: AppBreakpoints.isMobile(box.maxWidth)
                ? AppSpacing.x16
                : AppSpacing.x24,
            vertical: AppSpacing.x48,
          ),
          decoration: BoxDecoration(
            color: c.card,
            borderRadius: BorderRadius.circular(AppRadius.lg),
            border: Border.all(color: borderColor ?? c.border),
          ),
          child: Column(
            mainAxisSize: MainAxisSize.min,
            crossAxisAlignment: contentAlignment,
            children: children,
          ),
        );
      },
    );
  }
}

/// Keeps standalone authentication content centered and scrollable, even
/// when the keyboard, text scale, or a long consent request makes it tall.
class AuthPageFrame extends StatelessWidget {
  const AuthPageFrame({super.key, this.maxWidth = 420, required this.child});

  final double maxWidth;
  final Widget child;

  @override
  Widget build(BuildContext context) => SafeArea(
        child: LayoutBuilder(
          builder: (context, box) {
            const vertical = AppSpacing.x24;
            return SingleChildScrollView(
              padding: EdgeInsets.symmetric(
                horizontal: AppSpacing.screenH(box.maxWidth),
                vertical: vertical,
              ),
              child: ConstrainedBox(
                constraints: BoxConstraints(
                  minHeight: (box.maxHeight - vertical * 2)
                      .clamp(0.0, double.infinity),
                ),
                child: Center(
                  child: ConstrainedBox(
                    constraints: BoxConstraints(maxWidth: maxWidth),
                    child: child,
                  ),
                ),
              ),
            );
          },
        ),
      );
}

/// Shared title and supporting copy for an authentication step.
class AuthCardHeading extends StatelessWidget {
  const AuthCardHeading({
    super.key,
    this.eyebrow,
    required this.title,
    required this.description,
    this.alignment = CrossAxisAlignment.center,
  });

  final String? eyebrow;
  final String title;
  final String description;
  final CrossAxisAlignment alignment;

  @override
  Widget build(BuildContext context) {
    final c = context.colors;
    final alignment = this.alignment;
    final textAlign = alignment == CrossAxisAlignment.center
        ? TextAlign.center
        : TextAlign.start;
    return Column(
      crossAxisAlignment: alignment,
      children: [
        if (eyebrow != null) ...[
          Text(context.upper(eyebrow!), style: context.type.eyebrow),
          const Gap(AppSpacing.x12),
        ],
        Semantics(
          header: true,
          child: Text(
            title,
            textAlign: textAlign,
            style: context.text.headlineSmall!
                .copyWith(color: c.textH, fontWeight: FontWeight.w800),
          ),
        ),
        const Gap(AppSpacing.x8),
        Text(
          description,
          textAlign: textAlign,
          style: context.text.bodyMedium!.copyWith(color: c.textM),
        ),
      ],
    );
  }
}

/// Shown when the screen was opened without a valid (loopback) callback URL —
/// there is nowhere safe to hand the token back to.
class InvalidCallbackCard extends StatelessWidget {
  final String title;
  final String body;

  const InvalidCallbackCard({
    super.key,
    required this.title,
    required this.body,
  });

  @override
  Widget build(BuildContext context) {
    final c = context.colors;
    return AuthCardFrame(
      borderColor: c.error.withValues(alpha: 0.4),
      children: [
        LineIcon(
          LineIconGlyph.shieldX,
          color: c.error,
          size: AuthCardFrame.heroIcon,
        ),
        const Gap(AppSpacing.md),
        AuthCardHeading(title: title, description: body),
      ],
    );
  }
}
