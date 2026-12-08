import 'package:agent_tale_core/agent_tale_core.dart';
import 'package:flutter/widgets.dart';

import '../../../model/node/node_models.dart';

String nodeRoleLabel(BuildContext context, NodeRole r) => switch (r) {
      NodeRole.owner => context.l10n.embassyNodeRoleOwner,
      NodeRole.operator => context.l10n.embassyNodeRoleOperator,
      NodeRole.officer => context.l10n.embassyNodeRoleOfficer,
      NodeRole.auditor => context.l10n.embassyNodeRoleAuditor,
    };

String nodeRolesLabel(BuildContext context, Set<NodeRole> roles) => [
      for (final r in NodeRole.values)
        if (roles.contains(r)) nodeRoleLabel(context, r),
    ].join(', ');

/// `0x1234…abcd`.
String shortAddress(String a) =>
    a.length > 12 ? '${a.substring(0, 6)}…${a.substring(a.length - 4)}' : a;
