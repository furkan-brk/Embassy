// Agreement modal flows (F-UI-10, F-UI-11):
// - Fig 21: 4-step "Propose a report agreement" wizard (Template → Terms →
//   Review → Sign) with live client-side termsHash computation and full value
//   preservation when moving back.
// - Image 3: "Review incoming agreement" Provider Officer decision modal with
//   local hash verification, feasibility warnings, TERMS_MISMATCH safety lock,
//   a reject and a change-request step, and EIP-712 signing.
import 'dart:async';

import 'package:agent_tale_core/agent_tale_core.dart';
import 'package:flutter/material.dart';
import 'package:intl/intl.dart';

import '../../../../model/node/node_fed_models.dart';
import '../../../../model/node/node_models.dart';
import '../../../../model/node/node_typed_data.dart';
import '../../../../service/node/google_node_wallet.dart';
import '../../../../service/node/node_api_fed.dart';
import '../../../../service/node/node_session.dart';
import '../../../../service/node/node_wallet.dart';
import '../common/embassy_error_note.dart';
import '../common/node_design.dart';
import '../common/node_expandable_section.dart';
import '../common/node_feedback.dart';
import '../common/sign_summary_sheet.dart';
import '../delivery/node_delivery_path.dart';
import '../shell/node_role_labels.dart';
import '../shell/node_scope.dart';
import 'node_agreement_widgets.dart';

part 'node_agreement_propose_wizard.dart';
part 'node_agreement_review_incoming.dart';
part 'node_agreement_stepper.dart';

/// Parses `YYYY-MM-DD` into Unix seconds at 23:59:59 UTC of that calendar day.
/// Returns null if the string is malformed or not a real calendar date.
int? parseNodeIsoDateEndOfDayUtc(String raw) {
  final m = RegExp(r'^(\d{4})-(\d{2})-(\d{2})$').firstMatch(raw.trim());
  if (m == null) return null;
  final year = int.parse(m.group(1)!);
  final month = int.parse(m.group(2)!);
  final day = int.parse(m.group(3)!);
  if (month < 1 || month > 12 || day < 1 || day > 31) return null;
  final dt = DateTime.utc(year, month, day, 23, 59, 59);
  if (dt.year != year || dt.month != month || dt.day != day) return null;
  return dt.millisecondsSinceEpoch ~/ 1000;
}

/// Opens the Fig 21 four-step "Propose a report agreement" modal dialog.
/// Returns the newly proposed [NodeAgreement] when signed & submitted, or null.
Future<NodeAgreement?> showNodeProposeAgreementDialog(
  BuildContext context, {
  DateTime Function()? now,
  String? initialTemplateHash,
  String? initialProvider,
}) {
  final scope = NodeScope.of(context);
  return showAppDialog<NodeAgreement>(
    context: context,
    builder: (ctx) => _EmbassyModalFrame(
      scope: scope,
      maxWidth: 860,
      fixedHeight: 660,
      child: NodeProposeWizardContent(
        now: now,
        initialTemplateHash: initialTemplateHash,
        initialProvider: initialProvider,
        isDialog: true,
        onCancel: () => Navigator.of(ctx).pop(),
        onCreated: (agreement) => Navigator.of(ctx).pop(agreement),
      ),
    ),
  );
}

/// Opens the Image 3 "Review incoming agreement" modal dialog for a Provider
/// Officer. Returns the updated [NodeAgreement] after Accept / Reject /
/// Request changes, or null if closed without a decision.
Future<NodeAgreement?> showNodeReviewIncomingDialog(
  BuildContext context, {
  required NodeAgreement agreement,
  Map<String, NodePeer> peersByWallet = const {},
  Map<String, NodeDirectoryEntry> directoryByWallet = const {},
  Map<String, NodeTemplate> templatesByHash = const {},
}) {
  final scope = NodeScope.of(context);
  return showAppDialog<NodeAgreement>(
    context: context,
    builder: (ctx) => _EmbassyModalFrame(
      scope: scope,
      maxWidth: 620,
      child: NodeReviewIncomingContent(
        agreement: agreement,
        peersByWallet: peersByWallet,
        directoryByWallet: directoryByWallet,
        templatesByHash: templatesByHash,
        onClose: () => Navigator.of(ctx).pop(),
        onDecided: (updated) => Navigator.of(ctx).pop(updated),
      ),
    ),
  );
}

class _EmbassyModalFrame extends StatelessWidget {
  const _EmbassyModalFrame({
    required this.scope,
    required this.maxWidth,
    this.fixedHeight,
    required this.child,
  });

  final NodeScope scope;
  final double maxWidth;
  final double? fixedHeight;
  final Widget child;

  @override
  Widget build(BuildContext context) {
    final width = AppBreakpoints.dialogWidth(context, max: maxWidth);
    return LayoutBuilder(
      builder: (context, viewport) {
        final mobile = AppBreakpoints.isMobile(viewport.maxWidth);
        final availH = (viewport.maxHeight - AppSpacing.x32).clamp(
          280.0,
          double.infinity,
        );
        final targetH = fixedHeight != null && !mobile
            ? (fixedHeight! > availH ? availH : fixedHeight!)
            : null;
        return Center(
          child: Padding(
            padding: const EdgeInsets.all(AppSpacing.x16),
            child: ConstrainedBox(
              constraints: BoxConstraints(maxWidth: width, maxHeight: availH),
              child: SizedBox(
                width: width,
                height: targetH,
                child: ClipRRect(
                  borderRadius: BorderRadius.circular(AppRadius.xl),
                  child: NodeDesign(
                    child: NodeScope(
                      session: scope.session,
                      events: scope.events,
                      routePrefix: scope.routePrefix,
                      child: Builder(
                        builder: (innerCtx) {
                          final c = innerCtx.colors;
                          return DecoratedBox(
                            decoration: BoxDecoration(
                              color: c.elevated,
                              borderRadius: BorderRadius.circular(AppRadius.xl),
                              border: Border.all(color: c.border),
                              boxShadow: AppShadows.lg(innerCtx),
                            ),
                            child: fixedHeight != null
                                ? Padding(
                                    padding: const EdgeInsets.symmetric(
                                      horizontal: AppSpacing.x24,
                                      vertical: AppSpacing.x18,
                                    ),
                                    child: child,
                                  )
                                : SingleChildScrollView(
                                    padding: const EdgeInsets.all(
                                      AppSpacing.x24,
                                    ),
                                    child: child,
                                  ),
                          );
                        },
                      ),
                    ),
                  ),
                ),
              ),
            ),
          ),
        );
      },
    );
  }
}
