// Form that writes a new template or a new version of one.
part of 'node_partner_widgets.dart';

/// One template version: definition fields and schema or CSV columns.
class NodeTemplateEditor extends StatefulWidget {
  const NodeTemplateEditor({super.key, this.base});
  final NodeTemplate? base;

  @override
  State<NodeTemplateEditor> createState() => _NodeTemplateEditorState();
}

class _NodeTemplateEditorState extends State<NodeTemplateEditor> {
  late final _id = TextEditingController(text: widget.base?.templateId ?? '');
  late final _name = TextEditingController(text: widget.base?.name ?? '');
  late final _purpose = TextEditingController(text: widget.base?.purpose ?? '');
  late final _maxBytes = TextEditingController(
    text: '${widget.base?.maxBytes ?? 65536}',
  );
  late final _schema = TextEditingController(
    text: widget.base?.definition['schema'] == null
        ? ''
        : const JsonEncoder.withIndent(
            '  ',
          ).convert(widget.base!.definition['schema']),
  );
  late final _csv = TextEditingController(
    text: formatCsvColumns(widget.base?.definition['csv']),
  );
  late String _format = widget.base?.format == 'csv' ? 'csv' : 'json';
  NodeError? _error;
  bool _badJson = false;
  bool _saving = false;
  bool _previewing = false;

  @override
  void dispose() {
    for (final c in [
      _id,
      _name,
      _purpose,
      _maxBytes,
      _schema,
      _csv,
    ]) {
      c.dispose();
    }
    super.dispose();
  }

  Object? _json(String text) {
    if (text.trim().isEmpty) return null;
    try {
      return jsonDecode(text);
    } on FormatException {
      _badJson = true;
      return null;
    }
  }

  String? _preview;

  @override
  void initState() {
    super.initState();
    for (final c in [
      _id,
      _name,
      _purpose,
      _maxBytes,
      _schema,
      _csv,
    ]) {
      c.addListener(_clearValidation);
    }
  }

  void _clearValidation() {
    if (_preview != null || _badJson || _error != null) {
      setState(() {
        _preview = null;
        _badJson = false;
        _error = null;
      });
    }
  }

  Future<void> _save([String op = 'publish']) async {
    _badJson = false;
    final schema = _format == 'json' ? _json(_schema.text) : null;
    if (_badJson) {
      setState(() {});
      return;
    }
    final csvCols = _format == 'csv' ? parseCsvColumns(_csv.text) : null;
    final example = _format == 'csv'
        ? synthesizeCsvExample(csvCols ?? const [])
        : synthesizeJsonSchemaExample(schema);
    final def = <String, dynamic>{
      'templateId': _id.text.trim(),
      'name': _name.text.trim(),
      if (_purpose.text.trim().isNotEmpty) 'purpose': _purpose.text.trim(),
      'format': _format,
      'maxBytes': int.tryParse(_maxBytes.text.trim()) ?? 0,
      if (schema != null) 'schema': schema,
      if (_format == 'csv') 'csv': {'columns': csvCols},
    };
    setState(() {
      _saving = op == 'publish';
      _previewing = op != 'publish';
      _error = null;
    });
    if (op != 'publish') {
      final res = await NodeScope.of(context).session.api.templateWorkspace({
        ...def,
        'operation': op,
        if (op == 'preview') 'example': example,
      });
      if (!mounted) return;
      if (res.ok && op == 'draft') {
        Navigator.of(context).pop(NodeTemplate.fromJson(def));
        return;
      }
      setState(() {
        _error = res.error;
        _previewing = false;
        _preview = res.data?['templateHash'] as String?;
      });
      return;
    }
    final r = await NodeScope.of(context).session.api.saveTemplate(
          def,
          example: example,
        );
    if (!mounted) return;
    if (r.ok) {
      Navigator.of(context).pop(r.data);
      return;
    }
    setState(() {
      _saving = false;
      _error = r.error;
    });
  }

  @override
  Widget build(BuildContext context) {
    final l = context.l10n;
    final c = context.colors;
    final editingVersion = widget.base != null;
    final heading = editingVersion ? l.embassyTplNewVersion : l.embassyTplNew;
    final busy = _saving || _previewing;

    return AbsorbPointer(
      absorbing: busy,
      child: ColoredBox(
        color: c.elevated,
        child: SingleChildScrollView(
          padding: const EdgeInsets.all(AppSpacing.x24),
          child: Column(
            crossAxisAlignment: CrossAxisAlignment.stretch,
            mainAxisSize: MainAxisSize.min,
            children: [
              Row(
                children: [
                  Expanded(child: Text(heading, style: context.type.h3)),
                  const Gap(AppSpacing.x12),
                  AppIconButton(
                    icon: LineIconGlyph.close,
                    tooltip: l.embassyProposeCloseTooltip,
                    onPressed: busy ? null : () => Navigator.of(context).pop(),
                  ),
                ],
              ),
              const Gap(AppSpacing.x14),
              LayoutBuilder(
                builder: (context, box) {
                  final mobile = AppBreakpoints.isMobile(
                    box.maxWidth / MediaQuery.textScalerOf(context).scale(1),
                  );
                  final idField = AppTextField(
                    controller: _id,
                    label: l.embassyTplId,
                    dense: true,
                    enabled: !editingVersion,
                  );
                  final nameField = AppTextField(
                    controller: _name,
                    label: l.embassyTplName,
                    dense: true,
                  );
                  final purposeField = AppTextField(
                    controller: _purpose,
                    label: l.embassyTplPurpose,
                    dense: true,
                  );
                  final formatField = AppDropdown<String>(
                    label: l.embassyTplFormat,
                    value: _format,
                    items: [
                      AppDropdownItem('json', l.embassyUiJson),
                      AppDropdownItem('csv', l.embassyAgrFormatCsv),
                    ],
                    onChanged: (v) {
                      _clearValidation();
                      setState(() => _format = v ?? 'json');
                    },
                  );
                  final maxBytesField = AppTextField(
                    controller: _maxBytes,
                    label: l.embassyTplMaxBytes,
                    dense: true,
                    keyboardType: TextInputType.number,
                  );
                  if (mobile) {
                    return Column(
                      crossAxisAlignment: CrossAxisAlignment.stretch,
                      children: [
                        idField,
                        const Gap(AppSpacing.x10),
                        nameField,
                        const Gap(AppSpacing.x10),
                        purposeField,
                        const Gap(AppSpacing.x10),
                        formatField,
                        const Gap(AppSpacing.x10),
                        maxBytesField,
                      ],
                    );
                  }
                  return Column(
                    crossAxisAlignment: CrossAxisAlignment.stretch,
                    children: [
                      Row(
                        crossAxisAlignment: CrossAxisAlignment.start,
                        children: [
                          Expanded(child: idField),
                          const Gap(AppSpacing.x12),
                          Expanded(child: nameField),
                        ],
                      ),
                      const Gap(AppSpacing.x10),
                      Row(
                        crossAxisAlignment: CrossAxisAlignment.start,
                        children: [
                          Expanded(flex: 3, child: purposeField),
                          const Gap(AppSpacing.x12),
                          Expanded(child: formatField),
                          const Gap(AppSpacing.x12),
                          Expanded(flex: 2, child: maxBytesField),
                        ],
                      ),
                    ],
                  );
                },
              ),
              const Gap(AppSpacing.x12),
              Text(
                _format == 'json' ? l.embassyTplSchema : l.embassyTplCsvColumns,
                style: context.text.bodySmall!.copyWith(
                  color: c.textH,
                  fontWeight: FontWeight.w600,
                ),
              ),
              const Gap(AppSpacing.x6),
              if (_format == 'json')
                Semantics(
                  textField: true,
                  label: l.embassyTplSchema,
                  child: AppTextField(
                    controller: _schema,
                    dense: true,
                    maxLines: 11,
                    minLines: 7,
                    autocorrect: false,
                    enableSuggestions: false,
                    style: context.type.monoSmall,
                  ),
                )
              else
                Semantics(
                  textField: true,
                  label: l.embassyTplCsvColumns,
                  child: AppTextField(
                    controller: _csv,
                    dense: true,
                    maxLines: 9,
                    minLines: 5,
                    autocorrect: false,
                    enableSuggestions: false,
                    style: context.type.monoSmall,
                  ),
                ),
              if (_preview != null) ...[
                const Gap(AppSpacing.x10),
                Row(
                  children: [
                    LineIcon(
                      LineIconGlyph.checkCircle,
                      size: 16,
                      color: c.success,
                    ),
                    const Gap(AppSpacing.x8),
                    Expanded(
                      child: SelectableText(
                        [l.embassyAgrTemplateHash, _preview].join(': '),
                        style: context.type.monoMicro.copyWith(
                          color: c.textH,
                        ),
                      ),
                    ),
                  ],
                ),
              ],
              if (_badJson) ...[
                const Gap(AppSpacing.x10),
                InlineNote(l.embassyTplBadJson, tone: NoteTone.error),
              ],
              if (_error != null) ...[
                const Gap(AppSpacing.x10),
                EmbassyErrorNote(_error!),
              ],
              const Gap(AppSpacing.x16),
              Wrap(
                spacing: AppSpacing.x12,
                runSpacing: AppSpacing.x8,
                alignment: WrapAlignment.spaceBetween,
                crossAxisAlignment: WrapCrossAlignment.center,
                children: [
                  SecondaryButton(
                    label: context
                        .l10n.embassyPartnerValidateExampleAndPreviewHash,
                    icon: LineIconGlyph.checkCircle,
                    size: AppButtonSize.compact,
                    isLoading: _previewing,
                    onPressed: busy ? null : () => _save('preview'),
                  ),
                  PrimaryButton(
                    label: l.embassyTplSave,
                    size: AppButtonSize.compact,
                    isLoading: _saving,
                    onPressed: busy ? null : _save,
                  ),
                ],
              ),
            ],
          ),
        ),
      ),
    );
  }
}
