// Assign-agent form for an MCP Base ("elçilik") — agent id plus an optional
// cron schedule. Lives here rather than inside projects_screen.dart so the
// submit/validation behaviour is directly testable, the same reason
// mcp_tool_call_form.dart sits in this folder.
//
// It performs the POST itself: the backend validates the cron expression
// (services/mcpbase-service/mcpbase/assignment.go, ErrInvalidSchedule → 400)
// and its message is worth showing verbatim, which means keeping the form open
// with the operator's input intact instead of popping and firing a snackbar.

import 'package:flutter/material.dart';

import 'package:agent_tale_core/agent_tale_core.dart';
import 'package:agent_tale_embassy_ui/service/api/mcp_base_api.dart';

/// Pops `true` once the assignment is created; `null` on cancel. `max_turns`
/// stays at the server default, and an empty schedule means manual-trigger only.
class AssignmentFormDialog extends StatefulWidget {
  final int baseId;

  const AssignmentFormDialog({super.key, required this.baseId});

  @override
  State<AssignmentFormDialog> createState() => _AssignmentFormDialogState();
}

class _AssignmentFormDialogState extends State<AssignmentFormDialog> {
  final _agentId = TextEditingController();
  final _schedule = TextEditingController();
  bool _submitting = false;
  String? _errorText;

  @override
  void dispose() {
    _agentId.dispose();
    _schedule.dispose();
    super.dispose();
  }

  int? get _parsed => int.tryParse(_agentId.text.trim());

  Future<void> _submit() async {
    final agentId = _parsed;
    if (agentId == null) return;
    setState(() {
      _submitting = true;
      _errorText = null;
    });
    final schedule = _schedule.text.trim();
    final res = await ApiService.instance.createBaseAssignment(
      widget.baseId,
      agentId,
      schedule: schedule.isEmpty ? null : schedule,
    );
    if (!mounted) return;
    if (res.model == null) {
      setState(() {
        _submitting = false;
        _errorText = res.error ?? context.l10n.mcpBaseAssignmentCreateFailed;
      });
      return;
    }
    Navigator.pop(context, true);
  }

  @override
  Widget build(BuildContext context) {
    return AppDialog(
      title: context.l10n.mcpBaseAssignmentAdd,
      icon: Icons.smart_toy_outlined,
      content: Column(
        mainAxisSize: MainAxisSize.min,
        crossAxisAlignment: CrossAxisAlignment.start,
        children: [
          Semantics(
            textField: true,
            label: context.l10n.mcpBaseAssignmentFieldAgentId,
            child: AppTextField(
              controller: _agentId,
              keyboardType: TextInputType.number,
              enabled: !_submitting,
              onChanged: (_) => setState(() {}),
              label: context.l10n.mcpBaseAssignmentFieldAgentId,
              dense: true,
            ),
          ),
          const Gap(AppSpacing.x12),
          Semantics(
            textField: true,
            label: context.l10n.mcpBaseAssignmentFieldSchedule,
            child: AppTextField(
              controller: _schedule,
              enabled: !_submitting,
              label: context.l10n.mcpBaseAssignmentFieldSchedule,
              helper: context.l10n.mcpBaseAssignmentFieldScheduleHint,
              dense: true,
            ),
          ),
          if (_errorText != null) ...[
            const Gap(AppSpacing.x12),
            Semantics(
              liveRegion: true,
              child: Text(
                _errorText!,
                style: context.text.bodySmall!
                    .copyWith(color: context.colors.error),
              ),
            ),
          ],
        ],
      ),
      actions: [
        DialogAction(
          label: context.l10n.commonCancel,
          onPressed: _submitting ? null : () => Navigator.pop(context),
        ),
        DialogAction(
          label: context.l10n.mcpBaseAssignmentAdd,
          isPrimary: true,
          isLoading: _submitting,
          onPressed: _parsed == null || _submitting ? null : _submit,
        ),
      ],
    );
  }
}
