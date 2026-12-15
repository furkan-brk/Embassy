// Compact, privacy-first mobile approval review screen (EPIC 9, F-MOB-01):
// displays ONLY summary metadata, validation/egress badges, and reportHash.
// Raw report content is NEVER rendered on mobile (EPIC 9 §4 privacy rule).
// WalletConnect EIP-712 signing lands in F-MOB-03.
import 'package:agent_tale_core/agent_tale_core.dart';
import 'package:flutter/material.dart';

import '../../../model/node/node_models.dart';
import '../../../model/node/node_run_models.dart';
import '../../../service/node/node_api_approvals.dart';
import '../../widget/node/embassy_error_note.dart';
import '../../widget/node/node_agreement_widgets.dart';
import '../../widget/node/node_approval_widgets.dart';
import '../../widget/node/node_devices_widgets.dart';
import '../../widget/node/node_role_labels.dart';
import '../../widget/node/node_run_widgets.dart';
import '../../widget/node/node_scope.dart';

class NodeMobileApprovalDetailScreen extends StatefulWidget {
  const NodeMobileApprovalDetailScreen({super.key, required this.id});

  final String id;

  @override
  State<NodeMobileApprovalDetailScreen> createState() =>
      _NodeMobileApprovalDetailScreenState();
}

class _NodeMobileApprovalDetailScreenState
    extends State<NodeMobileApprovalDetailScreen> {
  NodeRun? _report;
  NodeError? _error;
  bool _loading = false;
  bool _loaded = false;

  @override
  void didChangeDependencies() {
    super.didChangeDependencies();
    if (!_loaded) {
      _loaded = true;
      _load();
    }
  }

  Future<void> _load() async {
    setState(() {
      _loading = true;
      _error = null;
    });
    final res = await NodeScope.of(context).session.api.approval(widget.id);
    if (!mounted) return;
    setState(() {
      _loading = false;
      _error = res.error;
      if (res.ok) _report = res.data;
    });
  }

  @override
  Widget build(BuildContext context) {
    final l = context.l10n;
    final report = _report;

    return ModulePage(
      maxWidth: 640,
      child: Column(
        crossAxisAlignment: CrossAxisAlignment.stretch,
        children: [
          ModulePageHeader(
            eyebrow: l.embassyMobEyebrow,
            title: l.embassyMobReviewTitle,
            subtitle: shortAddress(widget.id),
            actions: [
              SecondaryButton(
                label: l.embassyMobReviewBack,
                icon: LineIconGlyph.arrowL,
                size: AppButtonSize.compact,
                onPressed: () => context.goNode('/approvals'),
              ),
            ],
          ),
          if (_error != null) EmbassyErrorNote(_error!),
          if (_loading && report == null)
            const ModuleStateView(kind: ModuleStateKind.loading, eyebrow: '')
          else if (report != null) ...[
            InlineNote(l.embassyMobReviewHashOnlyNote, tone: NoteTone.info),
            const Gap(AppSpacing.x12),
            Wrap(
              spacing: AppSpacing.x8,
              runSpacing: AppSpacing.x8,
              crossAxisAlignment: WrapCrossAlignment.center,
              children: [
                NodeRunStatePill(report),
                NodeApprovalBadges(report: report),
              ],
            ),
            const Gap(AppSpacing.x16),
            NodeMobileMetaRow(
              label: l.embassyAppReportHashLabel,
              value: report.contentHash.isNotEmpty
                  ? report.contentHash
                  : l.embassyAppHashUnavailable,
              mono: true,
            ),
            if (report.agreementId.isNotEmpty)
              NodeMobileMetaRow(
                label: l.embassyNodeNavAgreements,
                value: report.agreementId,
                mono: true,
              ),
            NodeMobileMetaRow(
              label: l.embassyRunToolCalls(report.toolCallCount),
              value: nodeDate(context, report.finishedAt ?? report.startedAt),
            ),
            const Gap(AppSpacing.x16),
            InlineNote(l.embassyMobReviewWalletSignHint, tone: NoteTone.info),
          ],
        ],
      ),
    );
  }
}
