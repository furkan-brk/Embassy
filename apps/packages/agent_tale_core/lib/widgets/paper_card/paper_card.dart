// PaperCard: one card face of Discover (and Collection) — an agent title
// page, a Tale, a Mission or a guild bookplate. The face shows only the
// name; rarity is the frame. Stats live in the drawer the tap opens.
//
// The scene is recorded once per look and shared (see paperPicture); the
// card lifts on hover and takes the gold focus ring on keyboard focus.

import 'package:agent_tale_core/tokens/ui.dart';
import 'package:agent_tale_core/utils/animations.dart';
import 'package:agent_tale_core/widgets/app_focus_ring.dart';
import 'package:agent_tale_core/widgets/hover_card.dart';
import 'package:agent_tale_core/widgets/paper_card/sheets.dart';
import 'package:agent_tale_core/widgets/skeleton_box.dart';
import 'package:flutter/material.dart';

export 'package:agent_tale_core/widgets/paper_card/sheets.dart'
    show PaperCardSpec, PaperKind, paperTier, paperHash;

class PaperCard extends StatefulWidget {
  final PaperCardSpec spec;
  final VoidCallback? onTap;

  /// Accessible name; defaults to the card's name.
  final String? semanticLabel;

  const PaperCard({
    super.key,
    required this.spec,
    this.onTap,
    this.semanticLabel,
  });

  /// Width / height of every card.
  static const double aspectRatio = kPaperCardWidth / kPaperCardHeight;

  @override
  State<PaperCard> createState() => _PaperCardState();
}

class _PaperCardState extends State<PaperCard> {
  bool _hovered = false;

  @override
  void initState() {
    super.initState();
    ensurePaperGrain();
  }

  @override
  Widget build(BuildContext context) {
    final turkish = Localizations.maybeLocaleOf(context)?.languageCode == 'tr';
    final lifted = _hovered && widget.onTap != null;
    final face = AspectRatio(
      aspectRatio: PaperCard.aspectRatio,
      child: LayoutBuilder(
        builder: (context, box) {
          final radius = box.maxWidth * 10 / kPaperCardWidth;
          return AnimatedContainer(
            duration: AppAnimations.hoverDuration,
            curve: AppAnimations.hoverCurve,
            transform:
                Matrix4.translationValues(0, lifted ? -HoverCard.lift : 0, 0),
            decoration: BoxDecoration(
              borderRadius: BorderRadius.circular(radius),
              boxShadow:
                  lifted ? AppShadows.lg(context) : AppShadows.sm(context),
            ),
            child: RepaintBoundary(
              child: CustomPaint(
                painter: _PaperPainter(widget.spec, turkish: turkish),
                size: Size.infinite,
              ),
            ),
          );
        },
      ),
    );
    return Semantics(
      button: widget.onTap != null,
      label: widget.semanticLabel ?? widget.spec.name,
      excludeSemantics: true,
      child: MouseRegion(
        onEnter: (_) => setState(() => _hovered = true),
        onExit: (_) => setState(() => _hovered = false),
        child: AppFocusRing(
          onTap: widget.onTap,
          child: face,
        ),
      ),
    );
  }
}

/// Loading placeholder in a paper card's shape.
class PaperCardSkeleton extends StatelessWidget {
  const PaperCardSkeleton({super.key});

  @override
  Widget build(BuildContext context) => AspectRatio(
        aspectRatio: PaperCard.aspectRatio,
        child: SkeletonBox(base: context.colors.plate, radius: AppRadius.md),
      );
}

class _PaperPainter extends CustomPainter {
  final PaperCardSpec spec;
  final bool turkish;

  _PaperPainter(this.spec, {required this.turkish})
      : super(
          repaint: Listenable.merge(
            [paperGrain, PaintingBinding.instance.systemFonts],
          ),
        );

  @override
  void paint(Canvas canvas, Size size) {
    canvas.save();
    canvas.scale(size.width / kPaperCardWidth, size.height / kPaperCardHeight);
    canvas
        .clipRect(const Rect.fromLTWH(0, 0, kPaperCardWidth, kPaperCardHeight));
    canvas.drawPicture(paperPicture(spec));
    paintPaperName(
      canvas,
      spec,
      paperNameLayout(spec, paperUpper(spec.name, turkish: turkish)),
    );
    canvas.restore();
  }

  @override
  bool shouldRepaint(_PaperPainter old) =>
      old.spec != spec || old.turkish != turkish;
}
