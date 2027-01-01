// Form that writes a new template or a new version of one.
part of 'node_partner_widgets.dart';

/// One template version: definition fields and schema or CSV columns.
class NodeTemplateEditor extends StatefulWidget {
  const NodeTemplateEditor({super.key, this.base, this.pickFile});
  final NodeTemplate? base;

  /// Asks for the example file; null opens the browser's own dialog.
  final Future<PickedFile?> Function()? pickFile;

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

  /// The columns while they are edited as a list.
  late List<TemplateColumn> _columns = [
    for (final c in parseCsvColumns(_csv.text)) _column(c),
  ];
  bool _asList = true;
  bool _formatChosen = false;

  /// In JSON, the schema is made from [_columns] until it is edited by hand.
  bool _schemaFromColumns = false;

  /// Everything but the columns: delimiter, decimal separator, row limit.
  late Map<String, dynamic> _csvRules = {
    if (widget.base?.definition['csv'] case final Map<dynamic, dynamic> csv)
      for (final e in csv.entries)
        if (e.key != 'columns') '${e.key}': e.value,
  };
  PickedFile? _file;
  NodeTemplateDraft? _draft;
  String _fileError = '';
  bool _reading = false;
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
    for (final c in _columns) {
      c.name.dispose();
    }
    super.dispose();
  }

  TemplateColumn _column(Map<String, dynamic> c, {TemplateColumn? from}) =>
      TemplateColumn(
        name: '${c['name'] ?? ''}',
        type: '${c['type'] ?? 'string'}',
        required: c['required'] == true,
        sample: from?.sample ?? '${c['sample'] ?? ''}',
        notes: from?.notes ??
            [for (final n in c['notes'] as List? ?? const []) '$n'],
      )..name.addListener(_clearValidation);

  bool get _listShown => _asList && (_format == 'csv' || _schemaFromColumns);

  List<Map<String, dynamic>> get _listed => [
        for (final c in _columns)
          if (c.name.text.trim().isNotEmpty) c.toJson(),
      ];

  String get _delimiter => _text(_csvRules['delimiter'], ',');
  String get _decimal => _text(_csvRules['decimal_separator'], '.');
  static String _text(Object? v, String otherwise) =>
      v is String && v.isNotEmpty ? v : otherwise;

  String _schemaText() =>
      const JsonEncoder.withIndent('  ').convert(columnsToSchema(_listed));

  /// Puts [next] in place and lets go of the old rows once they are gone.
  void _replaceColumns(List<TemplateColumn> next) {
    final old = _columns;
    _columns = next;
    WidgetsBinding.instance.addPostFrameCallback((_) {
      for (final c in old) {
        if (!next.contains(c)) c.name.dispose();
      }
    });
  }

  void _toggleList() {
    if (_format == 'json') {
      if (_asList) _schema.text = _schemaText();
    } else if (_asList) {
      _csv.text = formatCsvColumns({'columns': _listed});
    } else {
      final known = {for (final c in _columns) c.name.text.trim(): c};
      _replaceColumns([
        for (final c in parseCsvColumns(_csv.text))
          _column(c, from: known[c['name']]),
      ]);
    }
    setState(() => _asList = !_asList);
  }

  void _setFormat(String format) {
    _clearValidation();
    if (format == _format) return;
    if (!_asList) {
      // A schema written by hand has no list to go back to.
      if (_format == 'csv' || _schemaFromColumns) _toggleList();
    }
    if (_schemaFromColumns && _schema.text == _schemaText()) _schema.clear();
    setState(() {
      _format = format;
      _formatChosen = true;
      _schemaFromColumns =
          format == 'json' && _schema.text.trim().isEmpty && _listed.isNotEmpty;
      _asList = true;
    });
  }

  Future<void> _pickFile() async {
    final file =
        await (widget.pickFile?.call() ?? pickBinaryFile(accept: '.csv,.xlsx'));
    if (file != null && mounted) await _readFile(file);
  }

  Future<void> _readFile(
    PickedFile file, {
    String sheet = '',
    int headerRow = 0,
  }) async {
    final l = context.l10n;
    if (file.size > 5 * 1024 * 1024) {
      setState(() => _fileError = l.embassyTplFileTooLarge);
      return;
    }
    setState(() {
      _reading = true;
      _fileError = '';
      _error = null;
    });
    final r = await NodeScope.of(context).session.api.templateFromFile(
          file.name,
          file.bytes ?? Uint8List(0),
          sheet: sheet,
          headerRow: headerRow,
        );
    if (!mounted) return;
    final draft = r.data;
    if (!r.ok || draft == null) {
      final e = r.error;
      setState(() {
        _reading = false;
        if (e != null && e.detailCode.startsWith('file_')) {
          _fileError = e.detail;
        } else {
          _error = e;
        }
      });
      return;
    }
    if (_id.text.trim().isEmpty) _id.text = draft.templateId;
    if (_name.text.trim().isEmpty) _name.text = draft.name;
    _replaceColumns([for (final c in draft.columns) _column(c)]);
    setState(() {
      _reading = false;
      _file = file;
      _draft = draft;
      _asList = true;
      _preview = null;
      _badJson = false;
      // A flat table is a CSV report unless the Officer picks JSON.
      if (_draftFormat) _format = 'csv';
      _schemaFromColumns = _format == 'json';
      _csvRules = {
        for (final e in _csvRules.entries)
          if (e.key != 'delimiter' && e.key != 'decimal_separator')
            e.key: e.value,
        if (draft.delimiter.isNotEmpty) 'delimiter': draft.delimiter,
        if (draft.decimalSeparator.isNotEmpty)
          'decimal_separator': draft.decimalSeparator,
      };
    });
  }

  /// A new template whose format was not chosen yet.
  bool get _draftFormat =>
      widget.base == null && !_formatChosen && _schema.text.trim().isEmpty;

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
    if (_preview != null ||
        _badJson ||
        _error != null ||
        _fileError.isNotEmpty ||
        _schemaFromColumns) {
      setState(() {
        _preview = null;
        _badJson = false;
        _error = null;
        _fileError = '';
      });
    }
  }

  Future<void> _save([String op = 'publish']) async {
    _badJson = false;
    final schema = _format != 'json'
        ? null
        : _listShown
            ? columnsToSchema(_listed)
            : _json(_schema.text);
    if (_badJson) {
      setState(() {});
      return;
    }
    final csvCols = _format != 'csv'
        ? null
        : _listShown
            ? _listed
            : parseCsvColumns(_csv.text);
    final names = {for (final c in _listed) c['name']};
    if (_listShown && names.length < _listed.length) {
      setState(() => _fileError = context.l10n.embassyTplDuplicateColumn);
      return;
    }
    final example = _format == 'csv'
        ? synthesizeCsvExample(
            csvCols ?? const [],
            delimiter: _delimiter,
            decimalSeparator: _decimal,
          )
        : synthesizeJsonSchemaExample(schema);
    final def = <String, dynamic>{
      'templateId': _id.text.trim(),
      'name': _name.text.trim(),
      if (_purpose.text.trim().isNotEmpty) 'purpose': _purpose.text.trim(),
      'format': _format,
      'maxBytes': int.tryParse(_maxBytes.text.trim()) ?? 0,
      if (schema != null) 'schema': schema,
      if (_format == 'csv') 'csv': {..._csvRules, 'columns': csvCols},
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
    final busy = _saving || _previewing || _reading;
    final draft = _draft;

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
              Wrap(
                spacing: AppSpacing.x12,
                runSpacing: AppSpacing.x8,
                crossAxisAlignment: WrapCrossAlignment.center,
                children: [
                  SecondaryButton(
                    label: l.embassyTplFromFile,
                    icon: LineIconGlyph.fileUp,
                    size: AppButtonSize.compact,
                    isLoading: _reading,
                    onPressed: busy ? null : _pickFile,
                  ),
                  Text(
                    l.embassyTplFromFileHint,
                    style: context.type.small.copyWith(color: c.textM),
                  ),
                ],
              ),
              if (_fileError.isNotEmpty) ...[
                const Gap(AppSpacing.x10),
                Semantics(
                  liveRegion: true,
                  child: InlineNote(_fileError, tone: NoteTone.error),
                ),
              ],
              if (draft != null) ...[
                const Gap(AppSpacing.x10),
                NodeTemplateFileSummary(
                  draft: draft,
                  filename: _file?.name ?? '',
                  onSheet: (s) => _readFile(_file!, sheet: s),
                  onHeaderRow: (n) =>
                      _readFile(_file!, sheet: draft.sheet, headerRow: n),
                ),
              ],
              const Gap(AppSpacing.x16),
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
                    onChanged: (v) => _setFormat(v ?? 'json'),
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
              Wrap(
                spacing: AppSpacing.x12,
                alignment: WrapAlignment.spaceBetween,
                crossAxisAlignment: WrapCrossAlignment.center,
                children: [
                  Text(
                    _listShown
                        ? l.embassyTplColumns
                        : _format == 'json'
                            ? l.embassyTplSchema
                            : l.embassyTplCsvColumns,
                    style: context.text.bodySmall!.copyWith(
                      color: c.textH,
                      fontWeight: FontWeight.w600,
                    ),
                  ),
                  // A schema changed by hand no longer fits the list.
                  if (_format == 'csv' ||
                      _schemaFromColumns &&
                          (_asList || _schema.text == _schemaText()))
                    TextLinkButton(
                      label: _listShown
                          ? l.embassyTplEditAsText
                          : l.embassyTplEditAsList,
                      onPressed: busy
                          ? null
                          : () {
                              _clearValidation();
                              _toggleList();
                            },
                    ),
                ],
              ),
              const Gap(AppSpacing.x6),
              if (_listShown) ...[
                NodeTemplateColumns(
                  columns: _columns,
                  decimalComma: _format == 'csv' && _decimal == ',',
                  onChanged: () => setState(() {
                    _preview = null;
                    _error = null;
                  }),
                  onAdd: () => setState(
                    () => _columns = [..._columns, _column(const {})],
                  ),
                  onRemove: (col) => setState(
                    () => _replaceColumns(
                      [
                        for (final c in _columns)
                          if (c != col) c,
                      ],
                    ),
                  ),
                ),
                if (_format == 'csv' && (_delimiter != ',' || _decimal != '.'))
                  Padding(
                    padding: const EdgeInsets.only(top: AppSpacing.x8),
                    child: Text(
                      l.embassyTplSeparators(
                        _delimiter == '\t' ? l.embassyTplTab : _delimiter,
                        _decimal,
                      ),
                      style: context.type.small.copyWith(color: c.textM),
                    ),
                  ),
              ] else if (_format == 'json')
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
