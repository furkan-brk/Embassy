// The signed-in wallet on this node: full address, what its roles allow, when
// the session ends, and sign-out. Open to every role.
import 'package:agent_tale_core/agent_tale_core.dart';
import 'package:flutter/material.dart';
import 'package:flutter/services.dart';

import '../../../../model/node/node_models.dart';
import '../../../widget/node/common/node_names.dart';
import '../../../widget/node/jobs/node_run_widgets.dart';
import '../../../widget/node/settings/node_settings_rows.dart';
import '../../../widget/node/shell/node_role_labels.dart';
import '../../../widget/node/shell/node_scope.dart';

class NodeProfileScreen extends StatelessWidget {
  const NodeProfileScreen({super.key});

  static const _maxWidth = 760.0;

  Future<void> _copy(BuildContext context, String value) async {
    final l = context.l10n;
    try {
      await Clipboard.setData(ClipboardData(text: value));
      if (context.mounted) AppSnackBar.success(context, l.embassyCopied);
    } on Exception {
      if (context.mounted) AppSnackBar.error(context, l.embassyCopyError);
    }
  }

  Widget _address(BuildContext context, String label, String value) => Row(
        children: [
          Expanded(
            child: SelectableText(
              value,
              style:
                  context.type.monoSmall.copyWith(color: context.colors.textH),
            ),
          ),
          const Gap(AppSpacing.x8),
          AppIconButton(
            icon: LineIconGlyph.copy,
            tooltip: context.l10n.embassyCopyValue(label),
            size: AppIconButtonSize.sm,
            onPressed: () => _copy(context, value),
          ),
        ],
      );

  @override
  Widget build(BuildContext context) {
    final l = context.l10n;
    final session = NodeScope.of(context).session;
    final names = NodeNames.of(context);
    return ListenableBuilder(
      listenable: session,
      builder: (context, _) {
        final address = session.address ?? '';
        final node = session.nodeAddress ?? '';
        final expires = session.expiresAt;
        return ModulePage(
          maxWidth: _maxWidth,
          child: Column(
            crossAxisAlignment: CrossAxisAlignment.stretch,
            children: [
              ModulePageHeader(
                eyebrow: '',
                title: l.embassyProfileTitle,
                subtitle: nodeRolesLabel(context, session.roles),
                actions: [
                  SecondaryButton(
                    label: l.embassyNodeSignOut,
                    onPressed: session.signOut,
                  ),
                ],
              ),
              const Gap(AppSpacing.x20),
              NodeSettingGroup(
                children: [
                  NodeSettingRow(
                    label: l.embassyProfileWallet,
                    control: _address(context, l.embassyProfileWallet, address),
                  ),
                  NodeSettingRow(
                    label: l.embassyProfileNode,
                    description: names.selfName.isEmpty ? null : names.selfName,
                    control: node.isEmpty
                        ? Text(session.api.baseUrl, style: context.type.body)
                        : _address(context, l.embassyProfileNode, node),
                  ),
                  if (expires != null)
                    NodeSettingRow(
                      label: l.embassyProfileSession,
                      description: l.embassyProfileSessionHint,
                      control: Text(
                        nodeDateTime(context, expires),
                        style: context.type.body,
                      ),
                    ),
                ],
              ),
              ModuleSection(
                label: 'MCP',
                child: SecondaryButton(
                  label: Localizations.localeOf(context).languageCode == 'tr'
                      ? 'Dış MCP bağlantıları'
                      : 'External MCP connections',
                  onPressed: () => context.goNode('/external'),
                ),
              ),
              ModuleSection(
                label: l.embassyProfileRoles,
                child: Column(
                  crossAxisAlignment: CrossAxisAlignment.stretch,
                  children: [
                    for (final r in NodeRole.values)
                      if (session.roles.contains(r))
                        ListRow(
                          title: nodeRoleLabel(context, r),
                          subtitle: switch (r) {
                            NodeRole.owner => l.embassyProfileRoleOwner,
                            NodeRole.operator => l.embassyProfileRoleOperator,
                            NodeRole.officer => l.embassyProfileRoleOfficer,
                            NodeRole.auditor => l.embassyProfileRoleAuditor,
                          },
                        ),
                  ],
                ),
              ),
            ],
          ),
        );
      },
    );
  }
}
