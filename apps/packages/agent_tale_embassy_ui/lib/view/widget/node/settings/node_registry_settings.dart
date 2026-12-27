// Registry actions: update, rotate the key, deregister.
import 'package:agent_tale_core/agent_tale_core.dart';
import 'package:flutter/material.dart';
import '../../../../model/embassy_logic.dart';
import '../../../../model/node/node_models.dart';
import '../../../../model/node/node_settings_models.dart';
import '../../../../service/node/node_api_settings.dart';
import '../../embassy/embassy_shared.dart';
import '../common/node_feedback.dart';
import '../shell/node_scope.dart';
import 'node_settings_rows.dart';

class NodeRegistrySettings extends StatefulWidget {
  const NodeRegistrySettings({
    super.key,
    required this.identity,
    required this.onRefresh,
    required this.canEdit,
  });
  final NodeIdentitySummary identity;
  final VoidCallback onRefresh;
  final bool canEdit;
  @override
  State<NodeRegistrySettings> createState() => _RegistrySettingsState();
}

class _RegistrySettingsState extends State<NodeRegistrySettings> {
  bool _busy = false;
  NodeIdentitySummary? _submitted;

  bool get _awaitingConfirmation {
    final before = _submitted;
    final current = widget.identity;
    return before != null &&
        current.registered &&
        current.keyVersion == before.keyVersion &&
        current.displayName == before.displayName &&
        current.blobEndpoint == before.blobEndpoint;
  }

  Future<void> _write(String action, Map<String, dynamic> fields) async {
    final session = NodeScope.of(context).session;
    if (_busy || !session.roles.contains(NodeRole.operator)) return;
    setState(() {
      _busy = true;
      _submitted = null;
    });
    final before = widget.identity;
    final result = await session.api.registryWrite(action, fields);
    if (!mounted) return;
    setState(() {
      _busy = false;
      if (result.ok) _submitted = before;
    });
    if (!result.ok) return showEmbassyError(context, result.error!);
    widget.onRefresh();
  }

  Future<void> _edit(bool name) async {
    final n = widget.identity;
    final value = await showAppDialog<String>(
      context: context,
      builder: (_) => _RegistrationField(
        name: name,
        value: name ? n.displayName : n.blobEndpoint,
      ),
    );
    if (value != null && mounted) {
      await _write('update', {(name ? 'displayName' : 'blobEndpoint'): value});
    }
  }

  Future<void> _rotate() async {
    final emergency = await showAppDialog<bool>(
      context: context,
      builder: (_) => const _RotateDialog(),
    );
    if (emergency != null && mounted) {
      await _write('rotate-key', {'compromised': emergency});
    }
  }

  Future<void> _leave() async {
    final confirm = await showAppDialog<String>(
      context: context,
      builder: (_) => _DeregisterDialog(address: widget.identity.operatorAddr),
    );
    if (confirm != null && mounted) {
      await _write('deregister', {'confirm': confirm});
    }
  }

  @override
  Widget build(BuildContext context) {
    final l = context.l10n;
    final n = widget.identity;
    final c = context.colors;
    final enabled = !_busy && !n.insufficientGas && !n.rotationPending;
    final editable = widget.canEdit && n.registered && !n.frozen;
    Widget value(String text, {bool mono = false}) => SelectableText(
          text.isEmpty ? '—' : text,
          style: (mono ? context.type.mono : context.type.body).copyWith(
            color: c.textH,
          ),
        );
    Widget field(String label, String text, bool name) => NodeSettingRow(
          label: label,
          control: Row(
            children: [
              Expanded(child: value(text, mono: !name)),
              if (editable) ...[
                const Gap(AppSpacing.x16),
                NodeSettingAction(
                  label: l.embassySettingsChange,
                  semanticLabel: '$label: ${l.embassySettingsChange}',
                  onPressed: enabled ? () => _edit(name) : null,
                ),
              ],
            ],
          ),
        );
    final notes = <Widget>[
      if (n.lowGas || n.insufficientGas)
        NodeSettingNote(
          n.insufficientGas ? l.embassyGasCritical : l.embassyGasLow,
          color: n.insufficientGas ? c.error : c.warning,
        ),
      if (n.rotationPending)
        NodeSettingNote(l.embassyPendingOnChain, color: c.info)
      else if (n.registered && n.keyHealthy == false)
        NodeSettingNote(l.embassyKeyMismatchTitle, color: c.error)
      else if (_awaitingConfirmation)
        NodeSettingNote(l.embassyPendingOnChain, color: c.info),
    ];
    return Column(
      crossAxisAlignment: CrossAxisAlignment.stretch,
      children: [
        NodeSettingLead(
          label: l.embassySettingsNodeAddress,
          value: n.operatorAddr,
          status: n.registered ? l.embassyRegistered : l.embassyNotRegistered,
          statusColor: n.registered ? c.success : c.textM,
        ),
        for (final note in notes) ...[note, const Gap(AppSpacing.x16)],
        NodeSettingGroup(
          children: [
            if (n.registered) ...[
              field(l.embassyDisplayNameLabel, n.displayName, true),
              field(l.embassyBlobEndpointLabel, n.blobEndpoint, false),
            ],
            NodeSettingRow(
              label: l.embassyGasTitle,
              control: value(
                n.balanceWei.isEmpty
                    ? l.embassyGasBalanceUnknown
                    : l.embassyGasBalance(formatWei(n.balanceWei)),
              ),
            ),
            NodeSettingRow(
              label: l.embassyKeyVersionsLabel,
              control: value(
                l.embassyKeyVersions(n.localKeyVersion, n.keyVersion),
              ),
            ),
          ],
        ),
        if (editable) ...[
          const Gap(AppSpacing.x40),
          Semantics(
            header: true,
            child: Text(
              l.embassySettingsCritical,
              style: context.type.body.copyWith(
                color: c.textH,
                fontWeight: FontWeight.w700,
              ),
            ),
          ),
          const Gap(AppSpacing.x12),
          NodeSettingGroup(
            children: [
              NodeSettingRow(
                label: l.embassySettingsKeyRow,
                description: l.embassySettingsKeyRowDesc,
                inline: true,
                control: NodeSettingAction(
                  label: l.embassyRotateKey,
                  onPressed: enabled ? _rotate : null,
                ),
              ),
              NodeSettingRow(
                label: l.embassySettingsRegistryRow,
                description: l.embassySettingsRegistryRowDesc,
                inline: true,
                control: NodeSettingAction(
                  label: l.embassyDeregister,
                  destructive: true,
                  onPressed: enabled ? _leave : null,
                ),
              ),
            ],
          ),
        ],
      ],
    );
  }
}

class _RegistrationField extends StatefulWidget {
  const _RegistrationField({required this.name, required this.value});
  final bool name;
  final String value;
  @override
  State<_RegistrationField> createState() => _RegistrationFieldState();
}

class _RegistrationFieldState extends State<_RegistrationField> {
  late final _input = TextEditingController(text: widget.value);
  @override
  void dispose() {
    _input.dispose();
    super.dispose();
  }

  @override
  Widget build(BuildContext context) {
    final l = context.l10n;
    final value = _input.text.trim();
    final valid =
        widget.name ? isValidDisplayName(value) : isValidBlobEndpoint(value);
    return AppDialog(
      title: l.embassyUpdateTitle,
      content: EmbassyField(
        controller: _input,
        label: widget.name
            ? l.embassyDisplayNameLabel
            : l.embassyBlobEndpointLabel,
        errorText: valid
            ? null
            : widget.name
                ? l.embassyErrInvalidDisplayName
                : l.embassyErrInvalidBlobEndpoint,
        onChanged: (_) => setState(() {}),
      ),
      actions: [
        DialogAction(
          label: l.commonCancel,
          onPressed: () => Navigator.pop(context),
        ),
        DialogAction(
          label: l.embassyUpdate,
          isPrimary: true,
          onPressed: valid && value != widget.value
              ? () => Navigator.pop(context, value)
              : null,
        ),
      ],
    );
  }
}

Future<bool?> reviewNodeRotation(BuildContext context) => showAppDialog<bool>(
      context: context,
      builder: (_) => const _RotateDialog(),
    );

Future<String?> reviewNodeDeregistration(
  BuildContext context,
  String address,
) =>
    showAppDialog<String>(
      context: context,
      builder: (_) => _DeregisterDialog(address: address),
    );

class _RotateDialog extends StatefulWidget {
  const _RotateDialog();

  @override
  State<_RotateDialog> createState() => _RotateDialogState();
}

class _RotateDialogState extends State<_RotateDialog> {
  bool _compromised = false;
  bool _confirmed = false;

  @override
  Widget build(BuildContext context) {
    final l = context.l10n;
    final c = context.colors;
    return AppDialog(
      title: l.embassyRotateTitle,
      icon: LineIconGlyph.key,
      content: Column(
        mainAxisSize: MainAxisSize.min,
        crossAxisAlignment: CrossAxisAlignment.stretch,
        children: [
          Text(l.embassyRotateBody),
          const Gap(AppSpacing.x10),
          RadioListTile<bool>(
            contentPadding: EdgeInsets.zero,
            dense: true,
            value: false,
            groupValue: _compromised,
            onChanged: (v) => setState(() {
              _compromised = false;
              _confirmed = false;
            }),
            title: Text(l.embassyRotateNormal),
          ),
          RadioListTile<bool>(
            contentPadding: EdgeInsets.zero,
            dense: true,
            value: true,
            groupValue: _compromised,
            onChanged: (v) => setState(() => _compromised = true),
            title: Text(
              l.embassyRotateCompromised,
              style: context.text.bodyMedium?.copyWith(color: c.error),
            ),
          ),
          if (_compromised)
            AppCheckboxRow(
              value: _confirmed,
              onChanged: (v) => setState(() => _confirmed = v),
              title: Text(l.embassyRotateCompromisedConfirm),
            ),
        ],
      ),
      actions: [
        DialogAction(
          label: l.commonCancel,
          onPressed: () => Navigator.pop(context),
        ),
        DialogAction(
          label: l.embassyRotateKey,
          isPrimary: true,
          isDestructive: _compromised,
          onPressed: _compromised && !_confirmed
              ? null
              : () => Navigator.pop(context, _compromised),
        ),
      ],
    );
  }
}

/// Pops the typed address once it matches this node's address.
class _DeregisterDialog extends StatefulWidget {
  final String address;
  const _DeregisterDialog({required this.address});

  @override
  State<_DeregisterDialog> createState() => _DeregisterDialogState();
}

class _DeregisterDialogState extends State<_DeregisterDialog> {
  final _typed = TextEditingController();

  @override
  void dispose() {
    _typed.dispose();
    super.dispose();
  }

  bool get _matches =>
      _typed.text.trim().toLowerCase() == widget.address.toLowerCase() &&
      widget.address.isNotEmpty;

  @override
  Widget build(BuildContext context) {
    final l = context.l10n;
    return AppDialog(
      title: l.embassyDeregisterTitle,
      icon: LineIconGlyph.alert,
      iconColor: context.colors.error,
      content: Column(
        mainAxisSize: MainAxisSize.min,
        crossAxisAlignment: CrossAxisAlignment.stretch,
        children: [
          Text(l.embassyDeregisterBody),
          const Gap(AppSpacing.x8),
          SelectableText(
            widget.address,
            style: context.monoWith(size: 12, color: context.colors.textH),
          ),
          const Gap(AppSpacing.x10),
          EmbassyField(
            controller: _typed,
            label: l.embassyDeregisterTypeLabel,
            onChanged: (_) => setState(() {}),
          ),
        ],
      ),
      actions: [
        DialogAction(
          label: l.commonCancel,
          onPressed: () => Navigator.pop(context),
        ),
        DialogAction(
          label: l.embassyDeregister,
          isPrimary: true,
          isDestructive: true,
          onPressed: _matches
              ? () => Navigator.pop(context, _typed.text.trim())
              : null,
        ),
      ],
    );
  }
}
