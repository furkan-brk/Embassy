// Unbypassable biometric / device-PIN lock gate for the Embassy Mobile Approver
// (EPIC 9, F-MOB-02):
// - Locks on cold launch and immediately on AppLifecycleState.paused / hidden
// - Never mounts the protected approval UI while locked (zero tap-through /
//   zero screenshot leak)
// - Blocks system Back navigation via PopScope(canPop: false)
// - Automatically prompts biometrics with device PIN fallback on open & resume
import 'package:agent_tale_core/agent_tale_core.dart';
import 'package:flutter/material.dart';

import '../../../service/node/mobile_biometric_lock.dart';

class EmbassyMobileLockGate extends StatefulWidget {
  const EmbassyMobileLockGate({
    super.key,
    required this.controller,
    required this.child,
    this.autoPromptOnLaunch = true,
  });

  final MobileLockController controller;
  final Widget child;
  final bool autoPromptOnLaunch;

  @override
  State<EmbassyMobileLockGate> createState() => _EmbassyMobileLockGateState();
}

class _EmbassyMobileLockGateState extends State<EmbassyMobileLockGate>
    with WidgetsBindingObserver {
  bool _initialPromptTriggered = false;

  @override
  void initState() {
    super.initState();
    WidgetsBinding.instance.addObserver(this);
    widget.controller.addListener(_onLockChanged);
    if (widget.autoPromptOnLaunch && widget.controller.isLocked) {
      WidgetsBinding.instance.addPostFrameCallback((_) {
        if (!mounted || _initialPromptTriggered) return;
        _initialPromptTriggered = true;
        _triggerUnlock();
      });
    }
  }

  @override
  void didUpdateWidget(covariant EmbassyMobileLockGate oldWidget) {
    super.didUpdateWidget(oldWidget);
    if (oldWidget.controller != widget.controller) {
      oldWidget.controller.removeListener(_onLockChanged);
      widget.controller.addListener(_onLockChanged);
    }
  }

  @override
  void dispose() {
    WidgetsBinding.instance.removeObserver(this);
    widget.controller.removeListener(_onLockChanged);
    super.dispose();
  }

  void _onLockChanged() {
    if (mounted) setState(() {});
  }

  @override
  void didChangeAppLifecycleState(AppLifecycleState state) {
    if (!widget.controller.enforceLock) return;
    if (state == AppLifecycleState.paused ||
        state == AppLifecycleState.hidden) {
      widget.controller.lockNow();
    } else if (state == AppLifecycleState.resumed &&
        widget.controller.isLocked &&
        !widget.controller.authenticating) {
      _triggerUnlock();
    }
  }

  Future<void> _triggerUnlock() async {
    if (!mounted) return;
    final reason = context.l10n.embassyMobLockReason;
    await widget.controller.unlock(localizedReason: reason);
  }

  String? _statusNote(BuildContext context) {
    final l = context.l10n;
    return switch (widget.controller.lastResult) {
      BiometricAuthResult.failed => l.embassyMobLockFailed,
      BiometricAuthResult.cancelled => l.embassyMobLockCancelled,
      BiometricAuthResult.lockedOut => l.embassyMobLockLockedOut,
      BiometricAuthResult.unavailable => l.embassyMobLockUnavailable,
      BiometricAuthResult.authenticated || null => null,
    };
  }

  @override
  Widget build(BuildContext context) {
    if (!widget.controller.isLocked) {
      return widget.child;
    }

    final l = context.l10n;
    final c = context.colors;
    final busy = widget.controller.authenticating;
    final unavailable =
        widget.controller.lastResult == BiometricAuthResult.unavailable;
    final note = _statusNote(context);

    return PopScope(
      canPop: false,
      child: ColoredBox(
        color: c.bg,
        child: Center(
          child: SingleChildScrollView(
            padding: const EdgeInsets.all(AppSpacing.x24),
            child: ConstrainedBox(
              constraints: const BoxConstraints(maxWidth: 420),
              child: Container(
                padding: const EdgeInsets.all(AppSpacing.x24),
                decoration: BoxDecoration(
                  color: c.card,
                  borderRadius: BorderRadius.circular(AppRadius.lg),
                  border: Border.all(color: c.borderStrong),
                ),
                child: Column(
                  mainAxisSize: MainAxisSize.min,
                  crossAxisAlignment: CrossAxisAlignment.stretch,
                  children: [
                    Center(
                      child: Container(
                        padding: const EdgeInsets.all(AppSpacing.x16),
                        decoration: BoxDecoration(
                          color: c.card2,
                          borderRadius: BorderRadius.circular(AppRadius.pill),
                          border: Border.all(color: c.hairline),
                        ),
                        child: LineIcon(
                          LineIconGlyph.lock,
                          size: 28,
                          color: c.primaryText,
                        ),
                      ),
                    ),
                    const Gap(AppSpacing.x16),
                    Text(
                      l.embassyMobLockTitle,
                      textAlign: TextAlign.center,
                      style: context.type.h2,
                    ),
                    const Gap(AppSpacing.x8),
                    Text(
                      l.embassyMobLockSubtitle,
                      textAlign: TextAlign.center,
                      style: context.type.small,
                    ),
                    if (note != null) ...[
                      const Gap(AppSpacing.x16),
                      InlineNote(note, tone: NoteTone.error),
                    ],
                    const Gap(AppSpacing.x20),
                    PrimaryButton(
                      label: busy
                          ? l.embassyMobLockAuthenticating
                          : (unavailable
                              ? l.embassyMobLockRecheckCta
                              : l.embassyMobLockUnlockCta),
                      icon: LineIconGlyph.shield,
                      isLoading: busy,
                      onPressed: busy ? null : _triggerUnlock,
                    ),
                  ],
                ),
              ),
            ),
          ),
        ),
      ),
    );
  }
}
