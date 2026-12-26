// Foot of the node menu: the signed-in wallet with its roles, settings beside
// it, and "Collapse menu" below. The profile opens its own page.
import 'package:agent_tale_core/agent_tale_core.dart';
import 'package:flutter/material.dart';

import 'node_role_labels.dart';

class NodeSidebarFoot extends StatelessWidget {
  const NodeSidebarFoot({
    super.key,
    required this.address,
    required this.roles,
    required this.collapsed,
    required this.profileSelected,
    required this.settingsSelected,
    required this.onSettings,
    required this.onProfile,
    required this.onToggleCollapsed,
  });

  final String address;

  /// The wallet's roles, already in the reader's language.
  final String roles;
  final bool collapsed;
  final bool profileSelected;
  final bool settingsSelected;

  /// Null when the wallet's roles do not open Settings.
  final VoidCallback? onSettings;
  final VoidCallback onProfile;
  final VoidCallback onToggleCollapsed;

  @override
  Widget build(BuildContext context) {
    final c = context.colors;
    final onSettings = this.onSettings;
    final settings = onSettings == null
        ? null
        : ShellIconButton(
            icon: LineIconGlyph.settings,
            label: context.l10n.embassyNodeNavSettings,
            selected: settingsSelected,
            onTap: onSettings,
          );
    return Container(
      margin: const EdgeInsets.symmetric(horizontal: AppSpacing.x12),
      padding: const EdgeInsets.symmetric(vertical: AppSpacing.x12),
      decoration: BoxDecoration(
        border: Border(top: BorderSide(color: c.shellHairline)),
      ),
      child: Column(
        mainAxisSize: MainAxisSize.min,
        crossAxisAlignment: CrossAxisAlignment.stretch,
        children: [
          if (collapsed) ...[
            _profile(context),
            if (settings != null) ...[
              const Gap(AppSpacing.x4),
              Center(child: settings),
            ],
          ] else
            Row(
              children: [
                Expanded(child: _profile(context)),
                if (settings != null) ...[
                  const Gap(AppSpacing.x4),
                  settings,
                ],
              ],
            ),
          const Gap(AppSpacing.x4),
          _collapse(context),
        ],
      ),
    );
  }

  Widget _profile(BuildContext context) {
    final c = context.colors;
    final l = context.l10n;
    final name = shortAddress(address);
    return ShellControl(
      semanticLabel: '${l.embassyNodeAccount}, $name, $roles',
      tooltip: collapsed ? '$name\n$roles' : null,
      selected: profileSelected,
      onTap: onProfile,
      builder: (context, s) => _box(
        context,
        lit: s.lit || profileSelected,
        padding: collapsed ? 0 : AppSpacing.x8,
        child: collapsed
            ? Center(heightFactor: 1, child: _avatar(c))
            : Row(
                children: [
                  _avatar(c),
                  const Gap(AppSpacing.x10),
                  Expanded(
                    child: Column(
                      mainAxisSize: MainAxisSize.min,
                      crossAxisAlignment: CrossAxisAlignment.start,
                      children: [
                        Text(
                          name,
                          maxLines: 1,
                          overflow: TextOverflow.ellipsis,
                          style: context.type.small.copyWith(
                            color: c.onShell,
                            fontWeight: FontWeight.w600,
                          ),
                        ),
                        Text(
                          roles,
                          maxLines: 1,
                          overflow: TextOverflow.ellipsis,
                          style: context.type.monoSmall
                              .copyWith(color: c.onShellMuted),
                        ),
                      ],
                    ),
                  ),
                ],
              ),
      ),
    );
  }

  Widget _avatar(AppColors c) => Container(
        width: AppSpacing.x32,
        height: AppSpacing.x32,
        alignment: Alignment.center,
        decoration: BoxDecoration(
          color: c.shellRaised,
          shape: BoxShape.circle,
          border: Border.all(color: c.shellHairline),
        ),
        child: LineIcon(LineIconGlyph.user, size: 16, color: c.shellAccent),
      );

  Widget _collapse(BuildContext context) {
    final c = context.colors;
    final l = context.l10n;
    final label = collapsed ? l.shellExpandMenu : l.shellCollapseMenu;
    final icon = AnimatedRotation(
      turns: collapsed ? 0.5 : 0,
      duration: MediaQuery.disableAnimationsOf(context)
          ? Duration.zero
          : AppAnimations.collapse,
      child: LineIcon(
        LineIconGlyph.panelLeftClose,
        size: 18,
        color: c.onShellMuted,
      ),
    );
    return ShellControl(
      onTap: onToggleCollapsed,
      semanticLabel: label,
      tooltip: collapsed ? label : null,
      builder: (context, s) => _box(
        context,
        lit: s.lit,
        padding: collapsed ? 0 : AppSpacing.x12,
        child: collapsed
            ? Center(heightFactor: 1, child: icon)
            : Row(
                children: [
                  icon,
                  const Gap(AppSpacing.x12),
                  Expanded(
                    child: Text(
                      label,
                      style: context.type.small.copyWith(
                        color: c.onShellMuted,
                        fontWeight: FontWeight.w600,
                      ),
                    ),
                  ),
                ],
              ),
      ),
    );
  }

  /// Hover fill shared by the profile, the collapse row and the menu row.
  Widget _box(
    BuildContext context, {
    required bool lit,
    required double padding,
    required Widget child,
  }) =>
      AnimatedContainer(
        duration: AppAnimations.hoverDuration,
        curve: AppAnimations.hoverCurve,
        constraints: const BoxConstraints(minHeight: kShellRowHeight),
        padding: EdgeInsets.symmetric(
          horizontal: padding,
          vertical: AppSpacing.x4,
        ),
        decoration: BoxDecoration(
          color: lit ? context.colors.shellHover : AppColors.transparent,
          borderRadius: BorderRadius.circular(AppRadius.md),
        ),
        child: child,
      );
}
