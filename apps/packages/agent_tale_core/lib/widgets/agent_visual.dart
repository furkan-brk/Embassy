// Single source for rendering an agent's Sigil visual. Prefers the real
// AI-generated image (server-hosted `imageUrl`, else base64 `generatedImage`),
// shows a spinner over the procedural emblem while the async pipeline is
// still `pending`, and falls back to the plain `SigilMark` emblem when no
// image exists yet (legacy agents, or generation failed). Drop-in
// replacement for the old bare `SigilMark(seed: '${a.id}', accent:, size:)`
// calls across Store/Library/Detail/Create-preview — same fixed-size
// footprint, so no layout changes at any call site.

import 'package:agent_tale_core/models/agent_model.dart';
import 'package:agent_tale_core/network/api_constants.dart';
import 'package:agent_tale_core/tokens/ui.dart';
import 'package:agent_tale_core/utils/animations.dart';
import 'package:agent_tale_core/utils/sigil_image_cache.dart';
import 'package:agent_tale_core/widgets/line_icon.dart';
import 'package:agent_tale_core/widgets/sigil_mark.dart';
import 'package:flutter/material.dart';

class AgentVisual extends StatelessWidget {
  final AgentModel agent;
  final Color accent;
  final double size;

  /// True for the agent detail hero — uses BoxFit.contain so a batch-import
  /// portrait (image_aspect "3:4") isn't cropped square; card plates keep
  /// the default cover fit.
  final bool respectImageAspect;

  /// Optional retry hook for the `failed` state. When null the failure is shown
  /// but not actionable — grids and cards stay presentational and only the
  /// surfaces that own an agent (create flow, detail) wire a retry.
  ///
  /// Regenerating charges credits, so this must always be an explicit user
  /// action; never call it automatically on render.
  final VoidCallback? onRetry;

  /// When true, a real generated image expands to fill its parent instead of
  /// being drawn at [size].
  ///
  /// The two visuals want opposite treatment. `SigilMark` is a glyph: it is
  /// meant to sit inside the decorated plate with the gradient and dot grid
  /// breathing around it, so it keeps [size]. A generated render is full-bleed
  /// art carrying its own background — drawn small and centered it reads as a
  /// sticker pasted onto the plate, and its background visibly clashes with the
  /// plate's. Filling makes the render replace the plate rather than sit on it.
  ///
  /// Pending/failed states always use [size]: they show the procedural emblem.
  final bool expandImage;

  /// Whether the `failed` state shows its corner marker. Surfaces that show
  /// other people's agents (the Discover grid) turn it off: the viewer can't
  /// regenerate someone else's Sigil, so the marker only reads as a broken
  /// image. The procedural emblem still renders either way.
  final bool showFailureMarker;

  const AgentVisual({
    super.key,
    required this.agent,
    required this.accent,
    required this.size,
    this.respectImageAspect = false,
    this.onRetry,
    this.expandImage = false,
    this.showFailureMarker = true,
  });

  @override
  Widget build(BuildContext context) {
    final fallback = SigilMark(seed: '${agent.id}', accent: accent, size: size);

    if (agent.imageStatus == 'pending') {
      return Stack(
        alignment: Alignment.center,
        children: [
          fallback,
          SizedBox(
            width: size * 0.9,
            height: size * 0.9,
            child: CircularProgressIndicator(
              strokeWidth: 2,
              valueColor: AlwaysStoppedAnimation(accent.withValues(alpha: 0.6)),
            ),
          ),
        ],
      );
    }

    // Generation reached a terminal failure. Without this branch the card is
    // byte-identical to an agent that never had an image, so the user sees a
    // placeholder with no indication anything went wrong and no way to retry.
    if (agent.imageStatus == 'failed') {
      if (!showFailureMarker) return fallback;
      return _FailedVisual(fallback: fallback, size: size, onRetry: onRetry);
    }

    final fit = respectImageAspect ? BoxFit.contain : BoxFit.cover;
    // double.infinity under a loose parent (Center/Stack) resolves to the
    // parent's size, so the render fills the plate it sits in.
    final imgW = expandImage ? double.infinity : size;
    final imgH = expandImage ? double.infinity : size;

    if (agent.imageUrl != null) {
      return Image.network(
        // Absolute (object-store) URLs must pass through unprefixed.
        ApiConstants.resolveMediaUrl(agent.imageUrl!),
        width: imgW,
        height: imgH,
        fit: fit,
        // Fade the render in once it decodes instead of popping in over the
        // plate; an image already in the cache shows on the first frame.
        frameBuilder: (context, child, frame, sync) => sync
            ? child
            : AnimatedOpacity(
                opacity: frame == null ? 0 : 1,
                duration: MediaQuery.of(context).disableAnimations
                    ? Duration.zero
                    : AppAnimations.transitionDuration,
                curve: AppAnimations.enterCurve,
                child: child,
              ),
        errorBuilder: (_, __, ___) => fallback,
      );
    }

    if (agent.generatedImage != null) {
      return Image.memory(
        SigilImageCache.decode(agent.generatedImage!),
        width: imgW,
        height: imgH,
        fit: fit,
        errorBuilder: (_, __, ___) => fallback,
      );
    }

    return fallback;
  }
}

/// The procedural emblem plus a small corner marker showing that image
/// generation failed. Tappable only when a retry callback is supplied.
class _FailedVisual extends StatelessWidget {
  final Widget fallback;
  final double size;
  final VoidCallback? onRetry;

  const _FailedVisual({
    required this.fallback,
    required this.size,
    this.onRetry,
  });

  @override
  Widget build(BuildContext context) {
    final c = context.colors;
    final l10n = context.l10n;
    final canRetry = onRetry != null;

    final marker = Container(
      padding: const EdgeInsets.all(AppSpacing.x4),
      decoration: BoxDecoration(
        color: c.surface.withValues(alpha: 0.85),
        borderRadius: BorderRadius.circular(AppRadius.sm),
        border: Border.all(color: c.error.withValues(alpha: 0.45)),
      ),
      child: LineIcon(
        canRetry ? LineIconGlyph.refresh : LineIconGlyph.imageOff,
        size: AppSpacing.x14,
        color: c.error,
      ),
    );

    return Semantics(
      button: canRetry,
      enabled: canRetry,
      label: canRetry ? l10n.agentImageRetry : l10n.agentImageFailed,
      child: Tooltip(
        message: canRetry
            ? '${l10n.agentImageFailed} — ${l10n.agentImageRetryCostHint}'
            : l10n.agentImageFailed,
        child: SizedBox(
          width: size,
          height: size,
          child: Stack(
            children: [
              Positioned.fill(child: fallback),
              Positioned(
                right: AppSpacing.x4,
                bottom: AppSpacing.x4,
                child: canRetry
                    ? InkWell(
                        onTap: onRetry,
                        borderRadius: BorderRadius.circular(AppRadius.sm),
                        child: marker,
                      )
                    : marker,
              ),
            ],
          ),
        ),
      ),
    );
  }
}
