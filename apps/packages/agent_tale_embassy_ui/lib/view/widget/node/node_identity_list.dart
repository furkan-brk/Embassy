import 'package:agent_tale_core/agent_tale_core.dart';
import 'package:flutter/material.dart';

import '../../../model/node/node_models.dart';

/// Registration details, with full selectable addresses even on small screens.
class NodeIdentityList extends StatelessWidget {
  const NodeIdentityList({super.key, required this.setup, required this.stack});

  final SetupStatus setup;
  final bool stack;

  @override
  Widget build(BuildContext context) {
    final l = context.l10n;
    final state = switch (setup.state) {
      SetupState.uninitialized => l.embassyDashUninitialized,
      SetupState.locked => l.embassyDashLocked,
      SetupState.keysReady => l.embassyDashKeysReady,
      SetupState.registering => l.embassyDashRegistering,
      SetupState.registered => l.embassyRegistered,
    };
    final rows = [
      (l.embassyDashState, Text(state, style: context.type.body)),
      (
        l.embassySetupOperator,
        SelectableText(setup.operatorAddr, style: context.type.mono)
      ),
      if (setup.ownerAddr.isNotEmpty)
        (
          l.embassySetupOwner,
          SelectableText(setup.ownerAddr, style: context.type.mono)
        ),
      if (setup.blobEndpoint.isNotEmpty)
        (
          l.embassySetupBlobEndpoint,
          SelectableText(setup.blobEndpoint, style: context.type.body)
        ),
      if (setup.keyVersion > 0)
        (
          l.embassySetupKeyVersion,
          Text(setup.keyVersion.toString(), style: context.type.body)
        ),
    ];
    return LayoutBuilder(
      builder: (context, constraints) {
        return Column(
          children: [
            for (final (label, value) in rows)
              ListRow(
                leading: stack
                    ? null
                    : SizedBox(
                        width: constraints.maxWidth * .28,
                        child: Text(label, style: context.type.body),
                      ),
                child: stack
                    ? Column(
                        crossAxisAlignment: CrossAxisAlignment.start,
                        children: [
                          Text(label, style: context.type.small),
                          const Gap(AppSpacing.x4),
                          value,
                        ],
                      )
                    : value,
              ),
          ],
        );
      },
    );
  }
}
