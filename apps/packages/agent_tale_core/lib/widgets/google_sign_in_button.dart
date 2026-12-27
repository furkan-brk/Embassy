// Google's sign-in button in the app's style.
import 'package:agent_tale_core/tokens/ui.dart';
import 'package:agent_tale_core/widgets/line_icon.dart';
import 'package:flutter/material.dart';

import 'google_sign_in_button_render.dart';

/// Google's SDK-rendered "Continue with Google" button, restyled to match
/// the app's own dark provider-button look (same shell as the MetaMask
/// button) instead of Google's stock white/black theme.
///
/// FedCM/GIS policy requires the actual Google-rendered element to receive
/// the click (a synthetic/programmatic sign-in call isn't permitted on
/// web) — so the real button is still rendered, just made fully
/// transparent and stacked *above* a decorative overlay. Keeping the SDK
/// element as the top hit target matters on Flutter Web because the Google
/// button is an HTML platform view; relying on pointer pass-through from the
/// Flutter canvas to an underlying iframe can fail silently in browsers. The
/// tiny non-zero opacity also avoids treating the target as fully hidden while
/// leaving the app-styled button visually dominant. This project targets Flutter Web exclusively (see
/// local_kv_store.dart / wallet_service.dart), so there's no native
/// fallback to guard against.
///
/// A click here drives Google's flow directly; the result surfaces via
/// `GoogleAuthService.instance.authenticationEvents`, not a return value.
class GoogleSignInButton extends StatelessWidget {
  const GoogleSignInButton({super.key});

  @override
  Widget build(BuildContext context) {
    final c = context.colors;
    return SizedBox(
      height: 48,
      width: double.infinity,
      child: Stack(
        alignment: Alignment.center,
        children: [
          Positioned.fill(
            child: Container(
              alignment: Alignment.center,
              padding: const EdgeInsets.symmetric(horizontal: AppSpacing.lg),
              decoration: BoxDecoration(
                color: c.surface,
                borderRadius: BorderRadius.circular(AppRadius.md),
                border: Border.all(color: c.border),
              ),
              child: Row(
                mainAxisSize: MainAxisSize.min,
                children: [
                  const LineIcon(
                    LineIconGlyph.google,
                    size: 26,
                    color: AppAccents.googleBlue,
                  ),
                  const Gap.sm(),
                  Flexible(
                    child: Text(
                      context.l10n.authGoogle,
                      maxLines: 1,
                      overflow: TextOverflow.ellipsis,
                      style: context.text.labelLarge!.copyWith(
                        color: c.textH,
                        fontWeight: FontWeight.w700,
                      ),
                    ),
                  ),
                ],
              ),
            ),
          ),
          Positioned.fill(
            child: Opacity(
              opacity: 0.01,
              child: renderGsiButton(),
            ),
          ),
        ],
      ),
    );
  }
}
