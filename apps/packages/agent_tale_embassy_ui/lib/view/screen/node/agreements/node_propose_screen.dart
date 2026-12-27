// Propose an agreement (F-UI-10), four steps: provider and template →
// terms → review (every hash and field of the message to sign checked on
// this device) → the Officer signs and the node proposes on-chain.
// Reuses the shared Fig 21 wizard content from `node_agreement_dialogs.dart`.
import 'package:agent_tale_core/agent_tale_core.dart';
import 'package:flutter/material.dart';

import '../../../widget/node/agreements/node_agreement_dialogs.dart';
import '../../../widget/node/common/node_design.dart';
import '../../../widget/node/shell/node_scope.dart';

/// Unix seconds [days] after [now] (UTC midnight is not required: the
/// contract compares seconds).
int nodeValidUntil(DateTime now, int days) =>
    now.add(Duration(days: days)).millisecondsSinceEpoch ~/ 1000;

class NodeProposeScreen extends StatelessWidget {
  const NodeProposeScreen({super.key, this.now});

  /// Test seam for the validity end.
  final DateTime Function()? now;

  @override
  Widget build(BuildContext context) {
    final l = context.l10n;
    return ModulePage(
      child: Column(
        crossAxisAlignment: CrossAxisAlignment.stretch,
        children: [
          ModulePageHeader(
            eyebrow: '',
            title: l.embassyAgrProposeCta,
            backLabel: l.embassyNodeNavAgreements,
            onBack: () =>
                context.backToNodeList('/agreements', const ['status']),
          ),
          const Gap(AppSpacing.x20),
          NodePanel(
            padding: AppSpacing.x24,
            child: NodeProposeWizardContent(
              now: now,
              onCancel: () =>
                  context.backToNodeList('/agreements', const ['status']),
            ),
          ),
        ],
      ),
    );
  }
}
