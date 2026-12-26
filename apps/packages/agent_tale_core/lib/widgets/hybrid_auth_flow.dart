// Full-bleed hybrid Web2/Web3 auth UI: a 50/50 split-screen with an email
// form (Sign In / Sign Up / Forgot Password) on the left and Web3/social
// providers (Google / MetaMask) on the right. Self-contained — wire the
// callbacks below to the real AuthController / WalletService / API calls.
//
// Styling uses only design tokens (context.colors / AppSpacing / AppRadius /
// context.text) and l10n keys, per FRONTEND_RULES.md.

import 'dart:ui' show ImageFilter;

import 'package:agent_tale_core/tokens/ui.dart';
import 'package:agent_tale_core/utils/animations.dart';
import 'package:agent_tale_core/widgets/app_buttons.dart';
import 'package:agent_tale_core/widgets/app_form_fields.dart';
import 'package:agent_tale_core/widgets/app_icon_button.dart';
import 'package:agent_tale_core/widgets/line_icon.dart';
import 'package:flutter/material.dart';
import 'package:flutter/services.dart' show TextInputFormatter;

enum _AuthMode { signIn, signUp, forgot }

class HybridAuthFlow extends StatefulWidget {
  /// Returns true if MetaMask (window.ethereum) is available in-browser.
  final bool metaMaskAvailable;

  /// Called when the user taps "Continue with Google".
  final VoidCallback? onGoogleSignIn;

  /// Optional SDK-rendered Google button (google_sign_in_web). Web's FedCM/GIS
  /// policy forbids a programmatic sign-in call, so when Google auth is
  /// configured the caller supplies the real SDK button here and it is rendered
  /// in place of the styled fallback button. Kept as a `Widget` (not imported
  /// directly) so this file stays free of `dart:js_interop`/`package:web` taint
  /// and remains loadable on the Dart VM test platform.
  final Widget? googleButton;

  /// When true, the flow renders only the "Set username" step (used after a
  /// successful MetaMask connect for an account that has no real username yet).
  final bool requireUsername;

  /// Persists the chosen username. Return null on success, or an error string
  /// to show inline. Required behavior for [requireUsername].
  final Future<String?> Function(String username)? onSaveUsername;

  /// Called when the user taps "Connect with MetaMask".
  final VoidCallback? onConnectMetaMask;

  /// Called with email/password when "Sign In" is tapped.
  /// Return null on success, or an error string to show inline.
  final Future<String?> Function(String email, String password)?
      onSignInWithEmail;

  /// Called with name/email/password when "Create Account" is tapped.
  /// Return null on success, or an error string to show inline.
  final Future<String?> Function(String name, String email, String password)?
      onSignUpWithEmail;

  /// Called when the user taps "Send Link" in the forgot-password state.
  final void Function(String email)? onForgotPassword;

  const HybridAuthFlow({
    super.key,
    this.metaMaskAvailable = true,
    this.onGoogleSignIn,
    this.googleButton,
    this.requireUsername = false,
    this.onSaveUsername,
    this.onConnectMetaMask,
    this.onSignInWithEmail,
    this.onSignUpWithEmail,
    this.onForgotPassword,
  });

  @override
  State<HybridAuthFlow> createState() => _HybridAuthFlowState();
}

class _HybridAuthFlowState extends State<HybridAuthFlow> {
  _AuthMode _mode = _AuthMode.signIn;

  final _nameCtrl = TextEditingController();
  final _emailCtrl = TextEditingController();
  final _passwordCtrl = TextEditingController();
  final _usernameCtrl = TextEditingController();

  bool _obscurePassword = true;
  bool _remember = false;
  bool _agree = false;
  bool _loading = false;
  bool _savingUsername = false;
  String? _formError;
  String? _usernameError;

  @override
  void dispose() {
    _nameCtrl.dispose();
    _emailCtrl.dispose();
    _passwordCtrl.dispose();
    _usernameCtrl.dispose();
    super.dispose();
  }

  Future<void> _handleSaveUsername() async {
    final name = _usernameCtrl.text.trim();
    if (name.isEmpty) {
      setState(() => _usernameError = context.l10n.authUsernameEmpty);
      return;
    }
    setState(() {
      _savingUsername = true;
      _usernameError = null;
    });
    final err = await widget.onSaveUsername?.call(name);
    if (!mounted) return;
    setState(() {
      _savingUsername = false;
      _usernameError = err;
    });
  }

  bool _isValidEmail(String v) =>
      RegExp(r'^[^@\s]+@[^@\s]+\.[^@\s]+$').hasMatch(v.trim());

  void _switchMode(_AuthMode mode) => setState(() {
        _mode = mode;
        _formError = null;
        _obscurePassword = true;
      });

  Future<void> _handleSignIn() async {
    final email = _emailCtrl.text.trim();
    final password = _passwordCtrl.text;
    if (!_isValidEmail(email)) {
      setState(() => _formError = context.l10n.authErrorEmail);
      return;
    }
    if (password.isEmpty) {
      setState(() => _formError = context.l10n.authErrorPassword);
      return;
    }
    setState(() {
      _loading = true;
      _formError = null;
    });
    final err = await widget.onSignInWithEmail?.call(email, password);
    if (!mounted) return;
    setState(() {
      _loading = false;
      _formError = err;
    });
  }

  Future<void> _handleSignUp() async {
    final name = _nameCtrl.text.trim();
    final email = _emailCtrl.text.trim();
    final password = _passwordCtrl.text;
    if (!_isValidEmail(email)) {
      setState(() => _formError = context.l10n.authErrorEmail);
      return;
    }
    if (password.length < 8) {
      setState(() => _formError = context.l10n.authErrorPasswordLen);
      return;
    }
    setState(() {
      _loading = true;
      _formError = null;
    });
    final err = await widget.onSignUpWithEmail?.call(name, email, password);
    if (!mounted) return;
    setState(() {
      _loading = false;
      _formError = err;
    });
  }

  @override
  Widget build(BuildContext context) {
    final c = context.colors;
    return ColoredBox(
      color: c.bg,
      child: SizedBox(
        width: double.infinity,
        height: double.infinity,
        child: LayoutBuilder(
          builder: (context, constraints) {
            final wide = constraints.maxWidth >= AppBreakpoints.medium;
            return AppContentSwitcher(
              child: widget.requireUsername
                  ? _buildSetUsernameLayout(context)
                  : _mode == _AuthMode.forgot
                      ? _buildForgotLayout(context)
                      : _buildSplitLayout(context, wide: wide),
            );
          },
        ),
      ),
    );
  }

  // ─────────────────────────── LAYOUTS ───────────────────────────

  /// Sign In / Sign Up: form on the left, providers on the right (side-by-side
  /// on wide viewports, stacked on narrow ones).
  Widget _buildSplitLayout(BuildContext context, {required bool wide}) {
    final form = Center(
      child: SingleChildScrollView(
        padding: const EdgeInsets.all(AppSpacing.xl),
        child: ConstrainedBox(
          constraints: const BoxConstraints(maxWidth: 440),
          child: _buildForm(context),
        ),
      ),
    );
    final providers = Center(
      child: SingleChildScrollView(
        padding: const EdgeInsets.all(AppSpacing.xl),
        child: ConstrainedBox(
          constraints: const BoxConstraints(maxWidth: 360),
          child: _buildProviders(context),
        ),
      ),
    );

    if (!wide) {
      return SingleChildScrollView(
        key: const ValueKey('split-narrow'),
        padding: const EdgeInsets.symmetric(vertical: AppSpacing.xl),
        child: Column(
          children: [
            Padding(
              padding: const EdgeInsets.symmetric(horizontal: AppSpacing.xl),
              child: ConstrainedBox(
                constraints: const BoxConstraints(maxWidth: 440),
                child: _buildForm(context),
              ),
            ),
            const Gap.xl(),
            const _OrDivider(vertical: false),
            const Gap.xl(),
            Padding(
              padding: const EdgeInsets.symmetric(horizontal: AppSpacing.xl),
              child: ConstrainedBox(
                constraints: const BoxConstraints(maxWidth: 440),
                child: _buildProviders(context),
              ),
            ),
          ],
        ),
      );
    }

    return Row(
      key: const ValueKey('split-wide'),
      children: [
        Expanded(child: form),
        const _OrDivider(vertical: true),
        Expanded(child: providers),
      ],
    );
  }

  /// Forgot Password: single centered column; the Web3 column is animated away
  /// (this whole layout swaps in via the outer AnimatedSwitcher).
  Widget _buildForgotLayout(BuildContext context) {
    final c = context.colors;
    return Center(
      key: const ValueKey('forgot'),
      child: SingleChildScrollView(
        padding: const EdgeInsets.all(AppSpacing.xl),
        child: ConstrainedBox(
          constraints: const BoxConstraints(maxWidth: 400),
          child: Column(
            mainAxisSize: MainAxisSize.min,
            crossAxisAlignment: CrossAxisAlignment.stretch,
            children: [
              Text(
                context.l10n.authForgotTitle,
                textAlign: TextAlign.center,
                style: context.text.headlineSmall!
                    .copyWith(color: c.textH, fontWeight: FontWeight.w800),
              ),
              const Gap.sm(),
              Text(
                context.l10n.authForgotBody,
                textAlign: TextAlign.center,
                style: context.text.bodyMedium!.copyWith(color: c.textM),
              ),
              const Gap.xl(),
              _AuthField(
                label: context.l10n.authEmailLabel,
                controller: _emailCtrl,
                hint: context.l10n.authEmailHint,
                keyboardType: TextInputType.emailAddress,
              ),
              const Gap.lg(),
              PrimaryButton(
                label: context.l10n.authSendLink,
                expand: true,
                onPressed: () =>
                    widget.onForgotPassword?.call(_emailCtrl.text.trim()),
              ),
              const Gap.md(),
              TextLinkButton(
                label: context.l10n.authBackToSignIn,
                icon: LineIconGlyph.arrowL,
                onPressed: () => _switchMode(_AuthMode.signIn),
              ),
            ],
          ),
        ),
      ),
    );
  }

  /// Set Username: shown after a successful MetaMask connect when the account
  /// has no real username yet. The flow only completes once a non-empty
  /// username is saved — the raw wallet address is never used as a display name.
  Widget _buildSetUsernameLayout(BuildContext context) {
    final c = context.colors;
    return Center(
      key: const ValueKey('set-username'),
      child: SingleChildScrollView(
        padding: const EdgeInsets.all(AppSpacing.xl),
        child: ConstrainedBox(
          constraints: const BoxConstraints(maxWidth: 400),
          child: Column(
            mainAxisSize: MainAxisSize.min,
            crossAxisAlignment: CrossAxisAlignment.stretch,
            children: [
              Text(
                context.l10n.authSetUsernameTitle,
                textAlign: TextAlign.center,
                style: context.text.headlineSmall!
                    .copyWith(color: c.textH, fontWeight: FontWeight.w800),
              ),
              const Gap.sm(),
              Text(
                context.l10n.authSetUsernameBody,
                textAlign: TextAlign.center,
                style: context.text.bodyMedium!.copyWith(color: c.textM),
              ),
              const Gap.xl(),
              _AuthField(
                label: context.l10n.authUsernameLabel,
                controller: _usernameCtrl,
                hint: context.l10n.authUsernameHint,
                keyboardType: TextInputType.name,
                inputFormatters: [
                  TextInputFormatter.withFunction(
                    (oldValue, newValue) => newValue.copyWith(
                      text: newValue.text
                          .toLowerCase()
                          .replaceAll(RegExp(r'[^a-z0-9_-]'), ''),
                    ),
                  ),
                ],
                onSubmitted: (_) =>
                    _savingUsername ? null : _handleSaveUsername(),
              ),
              if (_usernameError != null) ...[
                const Gap.md(),
                Text(
                  _usernameError!,
                  style: context.text.bodySmall!.copyWith(color: c.error),
                ),
              ],
              const Gap.lg(),
              _GlowPrimaryButton(
                label: context.l10n.authSaveContinue,
                isLoading: _savingUsername,
                onPressed: _handleSaveUsername,
              ),
            ],
          ),
        ),
      ),
    );
  }

  // ─────────────────────────── FORM ───────────────────────────

  Widget _buildForm(BuildContext context) {
    final c = context.colors;
    final isSignIn = _mode == _AuthMode.signIn;
    return Column(
      mainAxisSize: MainAxisSize.min,
      crossAxisAlignment: CrossAxisAlignment.stretch,
      children: [
        _SegmentedToggle(mode: _mode, onChanged: _switchMode),
        const Gap.xl(),
        Text(
          isSignIn
              ? context.l10n.authWelcomeTitle
              : context.l10n.authCreateTitle,
          style: context.text.headlineSmall!
              .copyWith(color: c.textH, fontWeight: FontWeight.w800),
        ),
        const Gap.xs(),
        Text(
          isSignIn ? context.l10n.authWelcomeBody : context.l10n.authCreateBody,
          style: context.text.bodyMedium!.copyWith(color: c.textM),
        ),
        const Gap.xl(),
        AppContentSwitcher(
          animateSize: true,
          child: Column(
            key: ValueKey(_mode),
            crossAxisAlignment: CrossAxisAlignment.stretch,
            children: [
              if (!isSignIn) ...[
                _AuthField(
                  label: context.l10n.authFullNameLabel,
                  controller: _nameCtrl,
                  hint: context.l10n.authFullNameHint,
                  keyboardType: TextInputType.name,
                ),
                const Gap.md(),
              ],
              _AuthField(
                label: context.l10n.authEmailLabel,
                controller: _emailCtrl,
                hint: context.l10n.authEmailHint,
                keyboardType: TextInputType.emailAddress,
              ),
              const Gap.md(),
              _AuthField(
                label: context.l10n.authPasswordLabel,
                controller: _passwordCtrl,
                hint: context.l10n.authPasswordHint,
                obscureText: _obscurePassword,
                trailingLink: isSignIn
                    ? _InlineLink(
                        label: context.l10n.authForgot,
                        onTap: () => _switchMode(_AuthMode.forgot),
                      )
                    : null,
                suffixIcon: AppIconButton(
                  onPressed: () =>
                      setState(() => _obscurePassword = !_obscurePassword),
                  icon: _obscurePassword
                      ? LineIconGlyph.eye
                      : LineIconGlyph.eyeOff,
                  tooltip: _obscurePassword
                      ? context.l10n.authShowPassword
                      : context.l10n.authHidePassword,
                ),
                onSubmitted: (_) =>
                    isSignIn ? _handleSignIn() : _handleSignUp(),
              ),
            ],
          ),
        ),
        const Gap.md(),
        if (isSignIn)
          _CheckboxRow(
            value: _remember,
            onChanged: (v) => setState(() => _remember = v),
            child: Text(
              context.l10n.authRememberMe,
              style: context.text.bodyMedium!.copyWith(color: c.textB),
            ),
          )
        else
          _CheckboxRow(
            value: _agree,
            onChanged: (v) => setState(() => _agree = v),
            child: Wrap(
              crossAxisAlignment: WrapCrossAlignment.center,
              children: [
                Text(
                  context.l10n.authAgreePrefix,
                  style: context.text.bodyMedium!.copyWith(color: c.textB),
                ),
                _InlineLink(
                  label: context.l10n.authTermsLink,
                  onTap: () => _showTermsOverlay(context),
                ),
              ],
            ),
          ),
        if (_formError != null) ...[
          const Gap.md(),
          Text(
            _formError!,
            style: context.text.bodySmall!.copyWith(color: c.error),
          ),
        ],
        const Gap.lg(),
        _GlowPrimaryButton(
          label: isSignIn
              ? context.l10n.authSignInCta
              : context.l10n.authSignUpCta,
          isLoading: _loading,
          onPressed: isSignIn ? _handleSignIn : _handleSignUp,
        ),
      ],
    );
  }

  // ─────────────────────────── PROVIDERS ───────────────────────────

  Widget _buildProviders(BuildContext context) {
    final c = context.colors;
    return Column(
      mainAxisSize: MainAxisSize.min,
      crossAxisAlignment: CrossAxisAlignment.stretch,
      children: [
        Text(
          context.l10n.authProvidersTitle,
          textAlign: TextAlign.center,
          style: context.text.titleMedium!
              .copyWith(color: c.textH, fontWeight: FontWeight.w700),
        ),
        const Gap.xl(),
        // Google: prefer the SDK-rendered button when supplied (web FedCM/GIS
        // requires Google's own button to drive fresh consent); otherwise fall
        // back to the styled outlined button.
        if (widget.googleButton != null)
          SizedBox(
            height: 48,
            width: double.infinity,
            child: widget.googleButton,
          )
        else
          _ProviderButton(
            label: context.l10n.authGoogle,
            // No brand SVG/PNG assets ship in the repo and no icon-font
            // package is a dependency, so a built-in Material glyph is used
            // as a fail-safe fallback (zero missing-asset risk). Tinted with
            // the Google brand blue token for recognizability.
            glyph: const LineIcon(
              LineIconGlyph.google,
              size: 26,
              color: AppAccents.googleBlue,
            ),
            onPressed: widget.onGoogleSignIn,
          ),
        const Gap.md(),
        if (!widget.metaMaskAvailable) ...[
          _WarningBox(text: context.l10n.authMetaMaskMissing),
          const Gap.md(),
        ],
        _ProviderButton(
          label: context.l10n.authMetaMask,
          // Generic wallet glyph fallback (no MetaMask fox asset/icon-font in
          // the repo), tinted with the MetaMask brand orange token.
          glyph: const LineIcon(
            LineIconGlyph.wallet,
            size: 18,
            color: AppAccents.metaMaskOrange,
          ),
          onPressed: widget.metaMaskAvailable ? widget.onConnectMetaMask : null,
        ),
      ],
    );
  }
}

/// Provider auth button — dark surface plate, 1px hairline border, leading
/// brand glyph + 14px bold label. Google and MetaMask share this exact shell
/// so they render as visually identical outlined buttons.
class _ProviderButton extends StatelessWidget {
  final String label;
  final Widget glyph;
  final VoidCallback? onPressed;
  const _ProviderButton({
    required this.label,
    required this.glyph,
    this.onPressed,
  });

  @override
  Widget build(BuildContext context) {
    final c = context.colors;
    final enabled = onPressed != null;
    return Semantics(
      button: true,
      enabled: enabled,
      label: label,
      container: true,
      child: Opacity(
        opacity: enabled ? 1 : 0.5,
        child: Material(
          color: c.surface,
          borderRadius: BorderRadius.circular(AppRadius.md),
          child: InkWell(
            onTap: onPressed,
            borderRadius: BorderRadius.circular(AppRadius.md),
            child: Container(
              height: 48,
              alignment: Alignment.center,
              padding: const EdgeInsets.symmetric(horizontal: AppSpacing.lg),
              decoration: BoxDecoration(
                borderRadius: BorderRadius.circular(AppRadius.md),
                border: Border.all(color: c.border),
              ),
              child: Row(
                mainAxisSize: MainAxisSize.min,
                children: [
                  glyph,
                  const Gap.sm(),
                  Flexible(
                    child: Text(
                      label,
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
        ),
      ),
    );
  }
}

// ═══════════════════════ TERMS OVERLAY ═══════════════════════

void _showTermsOverlay(BuildContext context) {
  showGeneralDialog<void>(
    context: context,
    barrierDismissible: true,
    barrierLabel: context.l10n.authTermsTitle,
    barrierColor: AppColors.transparent,
    pageBuilder: (ctx, _, __) => const _TermsOverlay(),
    transitionBuilder: AppTransitions.dialog,
  );
}

class _TermsOverlay extends StatelessWidget {
  const _TermsOverlay();

  @override
  Widget build(BuildContext context) {
    final c = context.colors;
    return Stack(
      children: [
        Positioned.fill(
          child: BackdropFilter(
            filter: ImageFilter.blur(sigmaX: 8, sigmaY: 8),
            child: const ColoredBox(color: AppColors.scrim),
          ),
        ),
        Center(
          child: Padding(
            padding: const EdgeInsets.all(AppSpacing.xl),
            child: ConstrainedBox(
              constraints: const BoxConstraints(maxWidth: 600),
              child: DecoratedBox(
                decoration: BoxDecoration(
                  color: c.surface,
                  borderRadius: BorderRadius.circular(AppRadius.xl),
                  border: Border.all(color: c.border),
                  boxShadow: AppShadows.lg(context),
                ),
                child: Column(
                  mainAxisSize: MainAxisSize.min,
                  crossAxisAlignment: CrossAxisAlignment.stretch,
                  children: [
                    Padding(
                      padding: const EdgeInsets.fromLTRB(
                        AppSpacing.xl,
                        AppSpacing.xl,
                        AppSpacing.xl,
                        AppSpacing.md,
                      ),
                      child: Text(
                        context.l10n.authTermsTitle,
                        style: context.text.titleLarge!.copyWith(
                          color: c.textH,
                          fontWeight: FontWeight.w800,
                        ),
                      ),
                    ),
                    Flexible(
                      child: SingleChildScrollView(
                        padding: const EdgeInsets.symmetric(
                          horizontal: AppSpacing.xl,
                        ),
                        child: Column(
                          crossAxisAlignment: CrossAxisAlignment.start,
                          children: [
                            _TermsSection(
                              title: context.l10n.authTermsSection1Title,
                              body: context.l10n.authTermsSection1Body,
                            ),
                            _TermsSection(
                              title: context.l10n.authTermsSection2Title,
                              body: context.l10n.authTermsSection2Body,
                            ),
                            _TermsSection(
                              title: context.l10n.authTermsSection3Title,
                              body: context.l10n.authTermsSection3Body,
                            ),
                          ],
                        ),
                      ),
                    ),
                    Padding(
                      padding: const EdgeInsets.all(AppSpacing.xl),
                      child: PrimaryButton(
                        label: context.l10n.authTermsAgree,
                        expand: true,
                        onPressed: () => Navigator.of(context).pop(),
                      ),
                    ),
                  ],
                ),
              ),
            ),
          ),
        ),
      ],
    );
  }
}

class _TermsSection extends StatelessWidget {
  final String title;
  final String body;
  const _TermsSection({required this.title, required this.body});

  @override
  Widget build(BuildContext context) {
    final c = context.colors;
    return Padding(
      padding: const EdgeInsets.only(bottom: AppSpacing.lg),
      child: Column(
        crossAxisAlignment: CrossAxisAlignment.start,
        children: [
          Text(
            title,
            style: context.text.titleSmall!
                .copyWith(color: c.textH, fontWeight: FontWeight.w700),
          ),
          const Gap.xs(),
          Text(
            body,
            style:
                context.text.bodyMedium!.copyWith(color: c.textB, height: 1.5),
          ),
        ],
      ),
    );
  }
}

// ═══════════════════════ SHARED PIECES ═══════════════════════

/// Segmented pill toggle [Sign In] / [Sign Up] — app-bg container, active
/// segment lifts to the surface color with bold text.
class _SegmentedToggle extends StatelessWidget {
  final _AuthMode mode;
  final ValueChanged<_AuthMode> onChanged;
  const _SegmentedToggle({required this.mode, required this.onChanged});

  @override
  Widget build(BuildContext context) {
    final c = context.colors;
    return Container(
      padding: const EdgeInsets.all(AppSpacing.xs),
      decoration: BoxDecoration(
        color: c.bg,
        borderRadius: BorderRadius.circular(AppRadius.lg),
        border: Border.all(color: c.border),
      ),
      child: Row(
        children: [
          Expanded(
            child: _SegmentTab(
              label: context.l10n.authSignIn,
              selected: mode == _AuthMode.signIn,
              onTap: () => onChanged(_AuthMode.signIn),
            ),
          ),
          Expanded(
            child: _SegmentTab(
              label: context.l10n.authSignUp,
              selected: mode == _AuthMode.signUp,
              onTap: () => onChanged(_AuthMode.signUp),
            ),
          ),
        ],
      ),
    );
  }
}

class _SegmentTab extends StatelessWidget {
  final String label;
  final bool selected;
  final VoidCallback onTap;
  const _SegmentTab({
    required this.label,
    required this.selected,
    required this.onTap,
  });

  @override
  Widget build(BuildContext context) {
    final c = context.colors;
    return Semantics(
      button: true,
      selected: selected,
      label: label,
      child: GestureDetector(
        onTap: onTap,
        child: AnimatedContainer(
          duration: AppAnimations.hoverDuration,
          curve: Curves.easeOut,
          padding: const EdgeInsets.symmetric(vertical: AppSpacing.x10),
          alignment: Alignment.center,
          decoration: BoxDecoration(
            color: selected ? c.surface : AppColors.transparent,
            borderRadius: BorderRadius.circular(AppRadius.md),
            border: selected ? Border.all(color: c.border) : null,
          ),
          child: Text(
            label,
            style: context.text.labelLarge!.copyWith(
              color: selected ? c.textH : c.textM,
              fontWeight: selected ? FontWeight.w700 : FontWeight.w500,
            ),
          ),
        ),
      ),
    );
  }
}

/// Labeled text field used across the auth form.
class _AuthField extends StatelessWidget {
  final String label;
  final TextEditingController controller;
  final String hint;
  final TextInputType? keyboardType;
  final bool obscureText;
  final Widget? suffixIcon;
  final Widget? trailingLink;
  final ValueChanged<String>? onSubmitted;
  final List<TextInputFormatter>? inputFormatters;

  const _AuthField({
    required this.label,
    required this.controller,
    required this.hint,
    this.keyboardType,
    this.obscureText = false,
    this.suffixIcon,
    this.trailingLink,
    this.onSubmitted,
    this.inputFormatters,
  });

  @override
  Widget build(BuildContext context) {
    final c = context.colors;
    return Column(
      crossAxisAlignment: CrossAxisAlignment.stretch,
      children: [
        Row(
          mainAxisAlignment: MainAxisAlignment.spaceBetween,
          children: [
            Text(
              label,
              style: context.text.labelMedium!
                  .copyWith(color: c.textM, fontWeight: FontWeight.w600),
            ),
            if (trailingLink != null) trailingLink!,
          ],
        ),
        const Gap.xs(),
        AppTextField(
          controller: controller,
          keyboardType: keyboardType,
          obscureText: obscureText,
          inputFormatters: inputFormatters,
          onSubmitted: onSubmitted,
          style: context.text.bodyLarge!.copyWith(color: c.textH),
          hint: hint,
          suffixIcon: suffixIcon,
        ),
      ],
    );
  }
}

/// Small inline text link (Forgot? / Terms & Privacy).
class _InlineLink extends StatelessWidget {
  final String label;
  final VoidCallback onTap;
  const _InlineLink({required this.label, required this.onTap});

  @override
  Widget build(BuildContext context) {
    final c = context.colors;
    return Semantics(
      button: true,
      label: label,
      child: GestureDetector(
        onTap: onTap,
        child: Text(
          label,
          style: context.text.labelMedium!
              .copyWith(color: c.gold, fontWeight: FontWeight.w600),
        ),
      ),
    );
  }
}

/// Checkbox + arbitrary label on its own row.
class _CheckboxRow extends StatelessWidget {
  final bool value;
  final ValueChanged<bool> onChanged;
  final Widget child;
  const _CheckboxRow({
    required this.value,
    required this.onChanged,
    required this.child,
  });

  @override
  Widget build(BuildContext context) {
    final c = context.colors;
    return Row(
      children: [
        SizedBox(
          width: 22,
          height: 22,
          child: Checkbox(
            value: value,
            onChanged: (v) => onChanged(v ?? false),
            activeColor: c.primary,
            side: BorderSide(color: c.border2),
            materialTapTargetSize: MaterialTapTargetSize.shrinkWrap,
          ),
        ),
        const Gap.sm(),
        Flexible(child: child),
      ],
    );
  }
}

/// Full-width primary CTA with a soft ember glow (auth Sign In / Create).
class _GlowPrimaryButton extends StatelessWidget {
  final String label;
  final bool isLoading;
  final VoidCallback onPressed;
  const _GlowPrimaryButton({
    required this.label,
    required this.isLoading,
    required this.onPressed,
  });

  @override
  Widget build(BuildContext context) {
    return DecoratedBox(
      decoration: BoxDecoration(
        borderRadius: BorderRadius.circular(AppRadius.md),
        boxShadow: isLoading ? null : AppShadows.primaryGlow(context),
      ),
      child: PrimaryButton(
        label: label,
        expand: true,
        isLoading: isLoading,
        onPressed: onPressed,
      ),
    );
  }
}

/// Vertical (or horizontal) 1px divider carrying a centered "or" badge.
class _OrDivider extends StatelessWidget {
  final bool vertical;
  const _OrDivider({required this.vertical});

  @override
  Widget build(BuildContext context) {
    final c = context.colors;
    // Widened horizontal padding + single-line text so the "or" badge never
    // wraps to two vertical characters ('o' over 'r').
    final badge = Container(
      padding: const EdgeInsets.symmetric(
        horizontal: AppSpacing.md,
        vertical: AppSpacing.xs,
      ),
      decoration: BoxDecoration(
        color: c.bg,
        borderRadius: BorderRadius.circular(AppRadius.pill),
        border: Border.all(color: c.border),
      ),
      child: Text(
        context.l10n.authOr,
        softWrap: false,
        maxLines: 1,
        overflow: TextOverflow.visible,
        style: context.text.labelSmall!.copyWith(color: c.textM),
      ),
    );

    if (vertical) {
      return SizedBox(
        width: 1,
        child: Stack(
          alignment: Alignment.center,
          clipBehavior: Clip.none,
          children: [
            Positioned.fill(child: ColoredBox(color: c.border)),
            // The 1px column would otherwise constrain the badge to 1px wide,
            // forcing the text to wrap; OverflowBox lets it size to content.
            OverflowBox(
              minWidth: 0,
              maxWidth: double.infinity,
              child: badge,
            ),
          ],
        ),
      );
    }
    return Row(
      children: [
        Expanded(child: Divider(color: c.border, height: 1)),
        Padding(
          padding: const EdgeInsets.symmetric(horizontal: AppSpacing.md),
          child: badge,
        ),
        Expanded(child: Divider(color: c.border, height: 1)),
      ],
    );
  }
}

/// Warning box shown when MetaMask isn't detected.
class _WarningBox extends StatelessWidget {
  final String text;
  const _WarningBox({required this.text});

  @override
  Widget build(BuildContext context) {
    final c = context.colors;
    return Container(
      padding: const EdgeInsets.all(AppSpacing.md),
      decoration: BoxDecoration(
        color: c.error.withValues(alpha: 0.1),
        borderRadius: BorderRadius.circular(AppRadius.md),
        border: Border.all(color: c.error.withValues(alpha: 0.4)),
      ),
      child: Row(
        children: [
          LineIcon(LineIconGlyph.alert, color: c.error, size: 16),
          const Gap.sm(),
          Expanded(
            child: Text(
              text,
              style: context.text.bodySmall!.copyWith(color: c.textB),
            ),
          ),
        ],
      ),
    );
  }
}
