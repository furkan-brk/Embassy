// Test call of one catalogue tool: the schema's parameters as fields (or as
// JSON), and the masked answer as a table when it is a list of records.
import 'dart:convert';

import 'package:agent_tale_core/agent_tale_core.dart';
import 'package:flutter/material.dart';
import 'package:flutter/services.dart';

import '../../../../model/node/node_models.dart';
import '../../../../model/node/node_ops_models.dart';
import '../../../../service/node/node_api_ops.dart';
import '../../general/mcp_tool_call_form.dart';
import '../common/embassy_error_note.dart';
import '../common/node_design.dart';
import '../delivery/node_report_table.dart';
import '../shell/node_scope.dart';
import 'node_tool_preview.dart';

const double _dialogWidth = 720;

/// Narrowest useful parameter field; decides how many fit side by side.
const double _fieldWidth = 190;
const double _rawHeight = 320;

Future<void> showNodeToolTestDialog(BuildContext context, NodeTool tool) {
  final scope = NodeScope.of(context);
  final route = [tool.method, tool.path].where((s) => s.isNotEmpty).join(' ');
  final place = [route, tool.service].where((s) => s.isNotEmpty).join(' · ');
  return showNodeModalDialog<void>(
    context,
    title: context.l10n.embassyToolTestTitle,
    subtitle: place.isEmpty ? tool.name : '${tool.name}\n$place',
    maxWidth: _dialogWidth,
    builder: (_) => NodeScope(
      session: scope.session,
      routePrefix: scope.routePrefix,
      events: scope.events,
      child: NodeToolTestForm(tool: tool),
    ),
  );
}

class NodeToolTestForm extends StatefulWidget {
  const NodeToolTestForm({super.key, required this.tool});
  final NodeTool tool;

  @override
  State<NodeToolTestForm> createState() => _NodeToolTestFormState();
}

class _NodeToolTestFormState extends State<NodeToolTestForm> {
  late final List<McpFormField> _fields =
      buildMcpFormFields(widget.tool.inputSchema);
  final _booleans = <String, bool>{};
  final _json = TextEditingController(text: '{}');

  /// Without a schema there are no fields to draw, only arguments to write.
  late bool _asJson = widget.tool.inputSchema is! Map;
  bool _confirm = false;
  bool _busy = false;
  bool _raw = false;
  bool _copied = false;
  Map<String, String> _issues = const {};
  String? _jsonIssue;
  NodeResult<NodeToolTest>? _result;
  ToolPreview? _preview;

  @override
  void dispose() {
    for (final f in _fields) {
      f.controller?.dispose();
    }
    _json.dispose();
    super.dispose();
  }

  /// An answer belongs to the parameters it was asked with.
  void _edited() => setState(() {
        _issues = const {};
        _jsonIssue = null;
        _result = null;
        _preview = null;
      });

  /// The JSON editor's arguments, or null with the reason under the field.
  Map<String, dynamic>? _readJson() {
    final l = context.l10n;
    final schema = widget.tool.inputSchema;
    final args = parseToolArgs(_json.text);
    final unknown =
        args == null ? const <String>[] : unknownToolArgs(schema, args);
    if (args != null && unknown.isEmpty) return args;
    final names = toolParameterNames(schema) ?? const [];
    setState(() {
      _result = null;
      _preview = null;
      _jsonIssue = args == null
          ? l.embassyToolArgsInvalid
          : [
              l.embassyToolArgsUnknown(unknown.join(', ')),
              names.isEmpty
                  ? l.embassyToolNoParams
                  : l.embassyToolArgsKnown(names.join(', ')),
            ].join('\n');
    });
    return null;
  }

  void _switchEditor() {
    if (!_asJson) {
      final (args, _) = toolFormArgs(_fields, _booleans);
      _json.text = const JsonEncoder.withIndent('  ').convert(args);
    } else {
      final args = _readJson();
      if (args == null) return;
      for (final f in _fields) {
        final v = args[f.key];
        if (f.kind == McpFieldKind.boolean) {
          v is bool ? _booleans[f.key] = v : _booleans.remove(f.key);
        } else {
          f.controller!.text = switch (v) {
            null => '',
            String() => v,
            _ => jsonEncode(v),
          };
        }
      }
    }
    _asJson = !_asJson;
    _edited();
  }

  Future<void> _run() async {
    if (_busy || (widget.tool.confidential && !_confirm)) return;
    final l = context.l10n;
    final Map<String, dynamic> args;
    if (_asJson) {
      final read = _readJson();
      if (read == null) return;
      args = read;
    } else {
      final (read, issues) = toolFormArgs(_fields, _booleans);
      if (issues.isNotEmpty) {
        _edited();
        setState(
          () => _issues = {
            for (final MapEntry(:key, :value) in issues.entries)
              key: switch (value) {
                ToolArgIssue.required => l.embassyToolArgRequired,
                ToolArgIssue.type => l.embassyToolArgType,
              },
          },
        );
        return;
      }
      args = read;
    }
    _edited();
    setState(() => _busy = true);
    final r = await NodeScope.of(context).session.api.testTool(
          widget.tool.id,
          args,
          confirmConfidential: _confirm,
        );
    if (!mounted) return;
    final data = r.data;
    setState(() {
      _busy = false;
      _copied = false;
      _raw = false;
      _result = r;
      _preview = data == null || data.preview.isEmpty
          ? null
          : ToolPreview.parse(data.preview, truncated: data.truncated);
    });
  }

  Future<void> _copy(String text) async {
    try {
      await Clipboard.setData(ClipboardData(text: text));
      if (mounted) setState(() => _copied = true);
    } catch (_) {
      if (mounted) AppSnackBar.error(context, context.l10n.embassyCopyError);
    }
  }

  @override
  Widget build(BuildContext context) {
    final l = context.l10n;
    final t = widget.tool;
    final r = _result;
    final hasSchema = t.inputSchema is Map;
    return Column(
      crossAxisAlignment: CrossAxisAlignment.stretch,
      mainAxisSize: MainAxisSize.min,
      children: [
        if (t.description.isNotEmpty) ...[
          Text(t.description, style: context.type.body),
          const Gap(AppSpacing.x4),
        ],
        Text(l.embassyToolTestLede, style: context.type.small),
        const Gap(AppSpacing.x8),
        if (_fields.isNotEmpty || !hasSchema)
          Wrap(
            alignment: WrapAlignment.spaceBetween,
            crossAxisAlignment: WrapCrossAlignment.center,
            spacing: AppSpacing.x16,
            runSpacing: AppSpacing.x8,
            children: [
              Text(
                _asJson
                    ? l.embassyToolArgs
                    : _fields.any((f) => f.required)
                        ? l.embassyToolEmptyOmitted
                        : l.embassyToolAllOptional,
                style: context.type.small,
              ),
              if (_fields.isNotEmpty)
                TextLinkButton(
                  label: _asJson ? l.embassyToolAsForm : l.embassyToolAsJson,
                  onPressed: _busy ? null : _switchEditor,
                ),
            ],
          ),
        const Gap(AppSpacing.x8),
        if (_asJson)
          AppTextField(
            controller: _json,
            semanticLabel: l.embassyToolArgs,
            enabled: !_busy,
            minLines: 4,
            maxLines: 10,
            autocorrect: false,
            enableSuggestions: false,
            errorText: _jsonIssue,
            style: context.type.monoSmall,
            onChanged: (_) => _edited(),
          )
        else if (_fields.isEmpty)
          Text(l.embassyToolNoParams, style: context.type.small)
        else
          _form(context),
        if (t.confidential) ...[
          const Gap(AppSpacing.x12),
          AppCheckboxRow(
            value: _confirm,
            onChanged: _busy ? null : (v) => setState(() => _confirm = v),
            title: Text(
              l.embassyToolConfirmConfidential,
              style: context.type.label,
            ),
            subtitle: Text(
              l.embassyToolConfidentialPrivate,
              style: context.type.small,
            ),
          ),
        ],
        const Gap(AppSpacing.x16),
        Align(
          alignment: AlignmentDirectional.centerStart,
          child: PrimaryButton(
            label: r == null ? l.embassyToolRun : l.embassyToolRunAgain,
            isLoading: _busy,
            onPressed: _busy || (t.confidential && !_confirm) ? null : _run,
          ),
        ),
        if (r != null && !r.ok) EmbassyErrorNote(r.error!),
        if (r?.data case final data?) _answer(context, data),
      ],
    );
  }

  Widget _form(BuildContext context) => LayoutBuilder(
        builder: (context, box) {
          const gap = AppSpacing.x16;
          final min = MediaQuery.textScalerOf(context).scale(_fieldWidth);
          final columns = ((box.maxWidth + gap) ~/ (min + gap))
              .clamp(1, _fields.length.clamp(1, 3));
          final width = (box.maxWidth - gap * (columns - 1)) / columns;
          return Wrap(
            spacing: gap,
            runSpacing: AppSpacing.x12,
            children: [
              for (final f in _fields)
                SizedBox(width: width, child: _field(context, f)),
            ],
          );
        },
      );

  Widget _field(BuildContext context, McpFormField f) {
    final l = context.l10n;
    final name = f.description.isEmpty ? f.key : f.description;
    final label = f.required ? l.embassyToolRequiredLabel(name) : name;
    return Column(
      crossAxisAlignment: CrossAxisAlignment.stretch,
      mainAxisSize: MainAxisSize.min,
      children: [
        ExcludeSemantics(child: Text(label, style: context.type.label)),
        const Gap(AppSpacing.x6),
        if (f.kind == McpFieldKind.boolean)
          Semantics(
            label: label,
            child: AppDropdown<bool?>(
              value: _booleans[f.key],
              errorText: _issues[f.key],
              items: [
                AppDropdownItem(null, l.embassyToolBoolUnset),
                AppDropdownItem(true, l.embassyToolBoolTrue),
                AppDropdownItem(false, l.embassyToolBoolFalse),
              ],
              onChanged: _busy
                  ? null
                  : (v) {
                      v == null
                          ? _booleans.remove(f.key)
                          : _booleans[f.key] = v;
                      _edited();
                    },
            ),
          )
        else
          AppTextField(
            key: ValueKey('tool-arg-${f.key}'),
            controller: f.controller,
            semanticLabel: label,
            enabled: !_busy,
            dense: true,
            autocorrect: false,
            enableSuggestions: false,
            maxLines: f.kind == McpFieldKind.other ? 3 : 1,
            minLines: 1,
            keyboardType: switch (f.kind) {
              McpFieldKind.integer ||
              McpFieldKind.number =>
                const TextInputType.numberWithOptions(
                  signed: true,
                  decimal: true,
                ),
              _ => null,
            },
            errorText: _issues[f.key],
            onChanged: (_) => _edited(),
            onSubmitted: (_) => _run(),
          ),
      ],
    );
  }

  Widget _answer(BuildContext context, NodeToolTest d) {
    final l = context.l10n;
    final c = context.colors;
    final title = d.invalidArgs.isNotEmpty
        ? l.embassyToolArgsRejected
        : d.ok
            ? l.embassyToolResultOk
            : d.error == 'timeout'
                ? l.embassyToolTimeout
                : d.error.isNotEmpty
                    ? l.embassyToolUnreachable
                    : l.embassyToolResultFail;
    final facts = [
      if (d.status > 0) l.embassyToolHttp(d.status),
      if (d.called) l.embassyToolMs(d.latencyMs),
      if (d.status > 0) toolAnswerSize(context, d.bytes),
      if (d.masked > 0) l.embassyToolMaskedCount(d.masked),
    ].join(' · ');
    return Column(
      crossAxisAlignment: CrossAxisAlignment.stretch,
      children: [
        const Gap(AppSpacing.x20),
        Semantics(
          liveRegion: true,
          container: true,
          child: Wrap(
            spacing: AppSpacing.x14,
            runSpacing: AppSpacing.x4,
            crossAxisAlignment: WrapCrossAlignment.center,
            children: [
              NodeStatusLabel(
                label: title,
                color: d.ok ? c.success : c.error,
                icon: d.ok
                    ? LineIconGlyph.checkCircle
                    : LineIconGlyph.alertCircle,
              ),
              if (facts.isNotEmpty) Text(facts, style: context.type.small),
            ],
          ),
        ),
        for (final a in d.invalidArgs) ...[
          const Gap(AppSpacing.x6),
          Text(
            [
              a.name,
              switch (a.kind) {
                'required' => l.embassyToolArgRequired,
                'type' => l.embassyToolArgType,
                _ => l.embassyToolArgValue,
              },
            ].join(': '),
            style: context.type.small,
          ),
        ],
        if (d.error.isNotEmpty) ...[
          const Gap(AppSpacing.x8),
          Text(l.embassyToolUnreachableHelp, style: context.type.body),
          if (d.error != 'timeout') ...[
            const Gap(AppSpacing.x6),
            SelectableText(d.error, style: context.type.monoSmall),
          ],
        ],
        if (_preview case final p?) _content(context, d, p),
      ],
    );
  }

  Widget _content(BuildContext context, NodeToolTest d, ToolPreview p) {
    final l = context.l10n;
    final records = p.records;
    final readable = records != null || p.empty;
    final raw = _raw || !readable;
    final note = !d.truncated
        ? ''
        : raw || records == null
            ? l.embassyToolCutRaw
            : p.total == null
                ? l.embassyToolCutRows(records.rows.length)
                : l.embassyToolCutRowsOf(p.total!, records.rows.length);
    return Column(
      crossAxisAlignment: CrossAxisAlignment.stretch,
      children: [
        const Gap(AppSpacing.x8),
        Wrap(
          alignment: WrapAlignment.spaceBetween,
          crossAxisAlignment: WrapCrossAlignment.center,
          spacing: AppSpacing.x12,
          runSpacing: AppSpacing.x8,
          children: [
            if (readable)
              AppTabs(
                horizontalPadding: AppSpacing.x10,
                tabs: [
                  AppTab(label: l.embassyToolViewTable),
                  AppTab(label: l.embassyToolViewRaw),
                ],
                selected: raw ? 1 : 0,
                onChanged: (i) => setState(() => _raw = i == 1),
              )
            else
              Text(l.embassyToolViewRaw, style: context.type.label),
            TextLinkButton(
              icon: LineIconGlyph.copy,
              label: _copied ? l.embassyCopied : l.embassyToolCopy,
              onPressed: () => _copy(p.text),
            ),
          ],
        ),
        if (note.isNotEmpty) InlineNote(note),
        if (raw) ...[
          const Gap(AppSpacing.x8),
          Container(
            constraints: const BoxConstraints(maxHeight: _rawHeight),
            decoration: BoxDecoration(
              color: context.colors.card2,
              borderRadius: BorderRadius.circular(AppRadius.md),
            ),
            child: SingleChildScrollView(
              primary: false,
              padding: const EdgeInsets.all(AppSpacing.x12),
              child: SelectableText(p.text, style: context.type.monoSmall),
            ),
          ),
        ] else if (records == null)
          InlineNote(l.embassyToolNoRecords)
        else ...[
          if (p.facts.isNotEmpty && !d.truncated) ...[
            const Gap(AppSpacing.x8),
            Text(
              [for (final (k, v) in p.facts) '$k: $v'].join(' · '),
              style: context.type.monoSmall,
            ),
          ],
          NodeReportTable(records, pageSize: 8),
        ],
      ],
    );
  }
}

/// `511 bytes`, `13.2 KB`, with the locale's decimal mark.
String toolAnswerSize(BuildContext context, int bytes) {
  final l = context.l10n;
  if (bytes < 1024) return l.embassyToolSizeBytes(bytes);
  return l.embassyToolSizeKb(bytes / 1024);
}
