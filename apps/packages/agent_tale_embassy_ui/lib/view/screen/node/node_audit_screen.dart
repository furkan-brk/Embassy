// Node audit log (Auditor home): entries in log order, filter by event type
// or actor, page with `after`, and whether the log is hash-chained.
import 'package:agent_tale_core/agent_tale_core.dart';
import 'package:flutter/material.dart';

import '../../../model/node/node_models.dart';
import '../../../model/node/node_ops_models.dart';
import '../../../service/node/node_api_ops.dart';
import '../../widget/node/embassy_error_note.dart';
import '../../widget/node/node_audit_list.dart';
import '../../widget/node/node_scope.dart';

class NodeAuditScreen extends StatefulWidget {
  const NodeAuditScreen({super.key});

  @override
  State<NodeAuditScreen> createState() => _NodeAuditScreenState();
}

class _NodeAuditScreenState extends State<NodeAuditScreen> {
  final _type = TextEditingController();
  final _actor = TextEditingController();
  final _entries = <NodeAuditEntry>[];
  NodeAuditPage? _last;
  NodeError? _error;
  bool _loading = false;

  @override
  void didChangeDependencies() {
    super.didChangeDependencies();
    if (_last == null && !_loading) _load(reset: true);
  }

  @override
  void dispose() {
    _type.dispose();
    _actor.dispose();
    super.dispose();
  }

  Future<void> _load({required bool reset}) async {
    setState(() {
      _loading = true;
      _error = null;
    });
    final r = await NodeScope.of(context).session.api.audit(
          after: reset ? null : _last?.nextAfter,
          type: _type.text.trim().toUpperCase(),
          actor: _actor.text.trim(),
        );
    if (!mounted) return;
    setState(() {
      _loading = false;
      if (!r.ok) {
        _error = r.error;
        return;
      }
      if (reset) _entries.clear();
      _entries.addAll(r.data!.entries);
      _last = r.data;
    });
  }

  @override
  Widget build(BuildContext context) {
    final l = context.l10n;
    final last = _last;
    return ModulePage(
      child: Column(
        crossAxisAlignment: CrossAxisAlignment.start,
        children: [
          ModulePageHeader(
            eyebrow: l.embassyNodeAppTitle,
            title: l.embassyNodeNavAudit,
            subtitle: last == null
                ? null
                : last.hashChained
                    ? l.embassyAuditChained(last.total)
                    : l.embassyAuditUnchained(last.total),
          ),
          Wrap(
            spacing: AppSpacing.x12,
            runSpacing: AppSpacing.x8,
            crossAxisAlignment: WrapCrossAlignment.end,
            children: [
              SizedBox(
                width: 220,
                child: AppTextField(
                  controller: _type,
                  label: l.embassyAuditType,
                  dense: true,
                  onSubmitted: (_) => _load(reset: true),
                ),
              ),
              SizedBox(
                width: 320,
                child: AppTextField(
                  controller: _actor,
                  label: l.embassyAuditActor,
                  dense: true,
                  onSubmitted: (_) => _load(reset: true),
                ),
              ),
              SecondaryButton(
                label: l.embassyAuditApply,
                onPressed: _loading ? null : () => _load(reset: true),
              ),
            ],
          ),
          if (_error != null) EmbassyErrorNote(_error!),
          const Gap(AppSpacing.x16),
          if (last == null && _error == null)
            const ModuleStateView(kind: ModuleStateKind.loading, eyebrow: '')
          else if (_entries.isEmpty && _error == null)
            ModuleStateView(
              kind: ModuleStateKind.empty,
              eyebrow: l.embassyNodeNavAudit,
              message: l.embassyDashNoActivity,
            )
          else
            NodeAuditList(entries: _entries),
          if (last?.nextAfter != null)
            Padding(
              padding: const EdgeInsets.only(top: AppSpacing.x16),
              child: SecondaryButton(
                label: l.embassyAuditMore,
                isLoading: _loading,
                onPressed: _loading ? null : () => _load(reset: false),
              ),
            ),
        ],
      ),
    );
  }
}
