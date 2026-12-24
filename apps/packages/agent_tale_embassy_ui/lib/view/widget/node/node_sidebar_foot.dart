// Foot of the node menu: the signed-in wallet with its roles, settings beside
// it, and "Collapse menu" below. The profile opens a small menu with the full
// address and sign-out.
import 'package:agent_tale_core/agent_tale_core.dart';
import 'package:flutter/material.dart';

import 'node_role_labels.dart';

class NodeSidebarFoot extends StatefulWidget {
  const NodeSidebarFoot({
    super.key,
    required this.address,
    required this.roles,
    required this.collapsed,
    required this.settingsSelected,
    required this.onSettings,
    required this.onSignOut,
    required this.onToggleCollapsed,
  });

  final String address;

  /// The wallet's roles, already in the reader's language.
  final String roles;
  final bool collapsed;
  final bool settingsSelected;

  /// Null when the wallet's roles do not open Settings.
  final VoidCallback? onSettings;
  final VoidCallback onSignOut;
  final VoidCallback onToggleCollapsed;

  static const double menuWidth = 232;

  @override
  State<NodeSidebarFoot> createState() => _NodeSidebarFootState();
}

class _NodeSidebarFootState extends State<NodeSidebarFoot> {
  final _menu = MenuController();
  final _profileFocus = FocusNode(debugLabel: 'Node profile');
  final _signOutFocus = FocusNode(debugLabel: 'Node sign out');
  bool _open = false;

  @override
  void dispose() {
    _profileFocus.dispose();
    _signOutFocus.dispose();
    super.dispose();
  }

  void _toggle({bool focusMenu = false}) {
    if (_menu.isOpen) {
      _menu.close();
      return;
    }
    _menu.open();
    if (focusMenu) {
      WidgetsBinding.instance.addPostFrameCallback((_) {
        if (mounted) _signOutFocus.requestFocus();
      });
    }
  }

  @override
  Widget build(BuildContext context) {
    final c = context.colors;
    final collapsed = widget.collapsed;
    final onSettings = widget.onSettings;
    final settings = onSettings == null
        ? null
        : ShellIconButton(
            icon: LineIconGlyph.settings,
            label: context.l10n.embassyNodeNavSettings,
            selected: widget.settingsSelected,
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
    final name = shortAddress(widget.address);
    return MenuAnchor(
      controller: _menu,
      childFocusNode: _profileFocus,
      // Opens upwards from the foot, clear of the profile row.
      alignmentOffset: const Offset(0, AppSpacing.x12),
      onOpen: () => setState(() => _open = true),
      onClose: () {
        if (mounted) setState(() => _open = false);
      },
      style: MenuStyle(
        backgroundColor: WidgetStatePropertyAll(c.elevated),
        surfaceTintColor: const WidgetStatePropertyAll(AppColors.transparent),
        shadowColor: WidgetStatePropertyAll(c.shadow),
        padding: const WidgetStatePropertyAll(EdgeInsets.all(AppSpacing.x6)),
        shape: WidgetStatePropertyAll(
          RoundedRectangleBorder(
            borderRadius: BorderRadius.circular(AppRadius.md),
            side: BorderSide(color: c.shellHairline),
          ),
        ),
      ),
      menuChildren: [
        SizedBox(
          width: NodeSidebarFoot.menuWidth,
          child: Column(
            crossAxisAlignment: CrossAxisAlignment.stretch,
            children: [
              Padding(
                padding: const EdgeInsets.all(AppSpacing.x10),
                child: Column(
                  crossAxisAlignment: CrossAxisAlignment.start,
                  children: [
                    SelectableText(
                      widget.address,
                      style: context.type.monoSmall.copyWith(color: c.textH),
                    ),
                    const Gap(AppSpacing.x4),
                    Text(widget.roles, style: context.type.small),
                  ],
                ),
              ),
              const HairlineRule(),
              const Gap(AppSpacing.x4),
              ShellControl(
                focusNode: _signOutFocus,
                semanticLabel: l.embassyNodeSignOut,
                radius: AppRadius.sm,
                onTap: () {
                  _menu.close();
                  widget.onSignOut();
                },
                builder: (context, s) => _box(
                  lit: s.lit,
                  padding: AppSpacing.x10,
                  child: Row(
                    children: [
                      Expanded(
                        child: Text(
                          l.embassyNodeSignOut,
                          style:
                              context.type.small.copyWith(color: c.shellDanger),
                        ),
                      ),
                    ],
                  ),
                ),
              ),
            ],
          ),
        ),
      ],
      child: ShellControl(
        focusNode: _profileFocus,
        semanticLabel: '${l.embassyNodeAccount}, $name, ${widget.roles}',
        tooltip: widget.collapsed ? '$name\n${widget.roles}' : null,
        onTap: _toggle,
        onKeyActivate: () => _toggle(focusMenu: true),
        builder: (context, s) => _box(
          lit: s.lit || _open,
          padding: widget.collapsed ? 0 : AppSpacing.x8,
          child: widget.collapsed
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
                            widget.roles,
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
    final collapsed = widget.collapsed;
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
      onTap: widget.onToggleCollapsed,
      semanticLabel: label,
      tooltip: collapsed ? label : null,
      builder: (context, s) => _box(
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
  Widget _box({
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
