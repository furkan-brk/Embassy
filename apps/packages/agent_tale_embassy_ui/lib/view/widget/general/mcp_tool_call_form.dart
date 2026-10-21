// Dynamic JSON-Schema-driven argument form for invoking one MCP tool exposed
// by an MCP Base (services/mcpbase-service/mcpbase/proxy.go). A Dart port of
// the TUI's build_fields/fields_to_json (apps/tui/src/app.rs): the same scope
// limit (flat top-level properties, no recursion) and the same lenient
// coercion rules, so both clients send identical argument payloads.

import 'dart:convert';

import 'package:flutter/material.dart';

import 'package:agent_tale_core/agent_tale_core.dart';

enum McpFieldKind { string, number, integer, boolean, other }

class McpFormField {
  final String key;
  final McpFieldKind kind;
  final bool required;
  final String description;

  /// Null for [McpFieldKind.boolean], which is edited as a switch instead.
  final TextEditingController? controller;
  bool boolValue;

  McpFormField({
    required this.key,
    required this.kind,
    required this.required,
    this.description = '',
    this.controller,
    this.boolValue = false,
  });
}

/// Port of `build_fields` — reads only the schema's top-level `properties`
/// (no recursion into nested objects) and its `required` list. Any property
/// whose `type` is missing or unrecognised becomes [McpFieldKind.other], which
/// is edited as raw JSON text. A malformed or non-map schema yields no fields.
List<McpFormField> buildMcpFormFields(dynamic inputSchema) {
  if (inputSchema is! Map) return [];
  final required = <String>{
    for (final r in (inputSchema['required'] as List<dynamic>? ?? const []))
      if (r is String) r,
  };
  final properties = inputSchema['properties'];
  if (properties is! Map) return [];

  final fields = <McpFormField>[];
  properties.forEach((key, def) {
    if (key is! String || def is! Map) return;
    final kind = switch (def['type']) {
      'number' => McpFieldKind.number,
      'integer' => McpFieldKind.integer,
      'boolean' => McpFieldKind.boolean,
      'string' => McpFieldKind.string,
      _ => McpFieldKind.other,
    };
    fields.add(McpFormField(
      key: key,
      kind: kind,
      required: required.contains(key),
      description: (def['description'] as String?) ?? '',
      controller: kind == McpFieldKind.boolean ? null : TextEditingController(),
    ));
  });
  return fields;
}

/// Port of `fields_to_json` — a required field left empty throws a
/// [FormatException]; an optional empty one is OMITTED rather than sent as
/// null; an "other" field tries a raw JSON parse and falls back to its literal
/// text as a string, so a malformed value never blocks the call.
Map<String, dynamic> mcpFieldsToArguments(List<McpFormField> fields) {
  final out = <String, dynamic>{};
  for (final f in fields) {
    if (f.kind == McpFieldKind.boolean) {
      out[f.key] = f.boolValue;
      continue;
    }
    final raw = f.controller?.text.trim() ?? '';
    if (raw.isEmpty) {
      if (f.required) throw FormatException("'${f.key}' is required");
      continue;
    }
    switch (f.kind) {
      case McpFieldKind.number:
        final v = double.tryParse(raw);
        if (v == null) throw FormatException("'${f.key}' must be a number");
        out[f.key] = v;
      case McpFieldKind.integer:
        final v = int.tryParse(raw);
        if (v == null) throw FormatException("'${f.key}' must be an integer");
        out[f.key] = v;
      case McpFieldKind.other:
        try {
          out[f.key] = jsonDecode(raw);
        } catch (_) {
          out[f.key] = raw;
        }
      case McpFieldKind.string:
      case McpFieldKind.boolean:
        out[f.key] = raw;
    }
  }
  return out;
}

class McpToolCallForm extends StatefulWidget {
  final String toolName;
  final dynamic inputSchema;
  final Future<void> Function(Map<String, dynamic> arguments) onSubmit;

  const McpToolCallForm({
    super.key,
    required this.toolName,
    required this.inputSchema,
    required this.onSubmit,
  });

  @override
  State<McpToolCallForm> createState() => _McpToolCallFormState();
}

class _McpToolCallFormState extends State<McpToolCallForm> {
  late final List<McpFormField> _fields = buildMcpFormFields(widget.inputSchema);
  String? _error;
  bool _submitting = false;

  @override
  void dispose() {
    for (final f in _fields) {
      f.controller?.dispose();
    }
    super.dispose();
  }

  Future<void> _submit() async {
    setState(() => _error = null);
    final Map<String, dynamic> args;
    try {
      args = mcpFieldsToArguments(_fields);
    } on FormatException catch (e) {
      setState(() => _error = e.message);
      return;
    }
    setState(() => _submitting = true);
    await widget.onSubmit(args);
    if (mounted) setState(() => _submitting = false);
  }

  @override
  Widget build(BuildContext context) {
    final c = context.colors;
    return Column(
      crossAxisAlignment: CrossAxisAlignment.start,
      mainAxisSize: MainAxisSize.min,
      children: [
        for (final f in _fields) ...[
          _buildField(context, f),
          const SizedBox(height: AppSpacing.x12),
        ],
        if (_fields.isEmpty) ...[
          Text(
            context.l10n.mcpBaseToolCallNoArguments,
            style: context.text.labelSmall!.copyWith(color: c.textM),
          ),
          const SizedBox(height: AppSpacing.x12),
        ],
        if (_error != null) ...[
          Text(
            _error!,
            style: context.text.labelSmall!.copyWith(color: c.error),
          ),
          const SizedBox(height: AppSpacing.x8),
        ],
        PrimaryButton(
          label: context.l10n.mcpBaseToolCallSubmit,
          isLoading: _submitting,
          onPressed: _submitting ? null : _submit,
        ),
      ],
    );
  }

  Widget _buildField(BuildContext context, McpFormField f) {
    final c = context.colors;
    final label = f.required ? '${f.key} *' : f.key;
    final hint = f.description.isEmpty
        ? null
        : Padding(
            padding: const EdgeInsets.only(top: AppSpacing.x4),
            child: Text(
              f.description,
              style: context.text.labelSmall!.copyWith(color: c.textM),
            ),
          );

    if (f.kind == McpFieldKind.boolean) {
      return Column(
        crossAxisAlignment: CrossAxisAlignment.start,
        mainAxisSize: MainAxisSize.min,
        children: [
          SwitchListTile(
            contentPadding: EdgeInsets.zero,
            dense: true,
            value: f.boolValue,
            title: Text(label,
                style: context.text.bodySmall!.copyWith(color: c.textH)),
            onChanged: _submitting
                ? null
                : (v) => setState(() => f.boolValue = v),
          ),
          if (hint != null) hint,
        ],
      );
    }

    final numeric =
        f.kind == McpFieldKind.number || f.kind == McpFieldKind.integer;
    return Column(
      crossAxisAlignment: CrossAxisAlignment.start,
      mainAxisSize: MainAxisSize.min,
      children: [
        Semantics(
          textField: true,
          label: label,
          child: TextField(
            controller: f.controller,
            enabled: !_submitting,
            keyboardType: numeric ? TextInputType.number : null,
            maxLines: f.kind == McpFieldKind.other ? 3 : 1,
            style: context.text.bodySmall,
            decoration: InputDecoration(
              isDense: true,
              labelText: label,
              labelStyle: context.text.bodySmall,
            ),
          ),
        ),
        if (hint != null) hint,
      ],
    );
  }
}
