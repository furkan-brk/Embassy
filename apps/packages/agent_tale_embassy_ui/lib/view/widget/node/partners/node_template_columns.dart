// Column list of the template form: one editable row per column, the same
// columns as text, and as the JSON Schema of a list of records.
part of 'node_partner_widgets.dart';

/// One column while it is being edited. [sample] and [notes] come from an
/// uploaded file and stay on this screen.
class TemplateColumn {
  TemplateColumn({
    String name = '',
    this.type = 'string',
    this.required = false,
    this.sample = '',
    this.notes = const [],
  }) : name = TextEditingController(text: name);

  final TextEditingController name;
  String type;
  bool required;
  final String sample;
  final List<String> notes;

  Map<String, dynamic> toJson() =>
      {'name': name.text.trim(), 'type': type, 'required': required};
}

/// The key a JSON report keeps its rows under.
const templateRowsKey = 'kalemler';

/// JSON Schema of a report that lists one record per row.
Map<String, dynamic> columnsToSchema(List<Map<String, dynamic>> columns) => {
      r'$schema': 'https://json-schema.org/draft/2020-12/schema',
      'type': 'object',
      'additionalProperties': false,
      'required': [templateRowsKey],
      'properties': {
        templateRowsKey: {
          'type': 'array',
          'items': {
            'type': 'object',
            'additionalProperties': false,
            'required': [
              for (final c in columns)
                if (c['required'] == true) c['name'],
            ],
            'properties': {
              for (final c in columns)
                '${c['name']}': switch (c['type']) {
                  'int' => {'type': 'integer'},
                  'number' || 'decimal' => {'type': 'number'},
                  'bool' => {'type': 'boolean'},
                  'date' => {
                      'type': 'string',
                      'format': 'date',
                      'pattern': r'^[0-9]{4}-[0-9]{2}-[0-9]{2}$',
                      'description': 'YYYY-MM-DD',
                    },
                  _ => {'type': 'string'},
                },
            },
          },
        },
      },
    };

String templateNote(AppLocalizations l, String code) => switch (code) {
      'code' => l.embassyTplNoteCode,
      'date_format' => l.embassyTplNoteDateFormat,
      'date_time' => l.embassyTplNoteDateTime,
      'bool_words' => l.embassyTplNoteBoolWords,
      'empty' => l.embassyTplNoteEmpty,
      'mixed' => l.embassyTplNoteMixed,
      'ambiguous_number' => l.embassyTplNoteAmbiguous,
      'unnamed' => l.embassyTplNoteUnnamed,
      'duplicate' => l.embassyTplNoteDuplicate,
      'personal' => l.embassyTplNotePersonal,
      'total_row' => l.embassyTplNoteTotalRow,
      'no_rows' => l.embassyTplNoteNoRows,
      'header_uncertain' => l.embassyTplNoteHeader,
      'two_row_header' => l.embassyTplNoteTwoHeader,
      _ => '',
    };

/// Rows to name, type, require, add and remove columns.
class NodeTemplateColumns extends StatelessWidget {
  const NodeTemplateColumns({
    super.key,
    required this.columns,
    required this.decimalComma,
    required this.onChanged,
    required this.onAdd,
    required this.onRemove,
  });

  final List<TemplateColumn> columns;

  /// The report writes 1,5 instead of 1.5.
  final bool decimalComma;
  final VoidCallback onChanged;
  final VoidCallback onAdd;
  final ValueChanged<TemplateColumn> onRemove;

  Widget _row(BuildContext context, TemplateColumn col) {
    final l = context.l10n;
    final c = context.colors;
    final name = AppTextField(
      controller: col.name,
      hint: l.embassyTplColumnName,
      semanticLabel: l.embassyTplColumnName,
      dense: true,
      autocorrect: false,
      enableSuggestions: false,
    );
    final type = AppDropdown<String>(
      value: col.type,
      items: [
        AppDropdownItem('string', l.embassyTplTypeText),
        AppDropdownItem('int', l.embassyTplTypeInt),
        AppDropdownItem('number', l.embassyTplTypeNumber),
        if (decimalComma || col.type == 'decimal')
          AppDropdownItem('decimal', l.embassyTplTypeDecimal),
        AppDropdownItem('date', l.embassyTplTypeDate),
        AppDropdownItem('bool', l.embassyTplTypeBool),
      ],
      onChanged: (v) {
        col.type = v ?? col.type;
        onChanged();
      },
    );
    final required = AppCheckboxRow(
      value: col.required,
      title: Text(l.embassyTplRequired, style: context.type.small),
      onChanged: (v) {
        col.required = v;
        onChanged();
      },
    );
    final remove = AppIconButton(
      icon: LineIconGlyph.trash,
      tooltip: l.embassyTplRemoveColumn,
      onPressed: () => onRemove(col),
    );
    return Padding(
      padding: const EdgeInsets.symmetric(vertical: AppSpacing.x8),
      child: LayoutBuilder(
        builder: (context, box) {
          final narrow = AppBreakpoints.isMobile(
            box.maxWidth / MediaQuery.textScalerOf(context).scale(1),
          );
          return Column(
            crossAxisAlignment: CrossAxisAlignment.stretch,
            children: [
              if (narrow) ...[
                Row(children: [Expanded(child: name), remove]),
                const Gap(AppSpacing.x6),
                Row(
                  children: [
                    Expanded(child: type),
                    const Gap(AppSpacing.x8),
                    Expanded(child: required),
                  ],
                ),
              ] else
                Row(
                  children: [
                    Expanded(flex: 5, child: name),
                    const Gap(AppSpacing.x10),
                    Expanded(flex: 4, child: type),
                    const Gap(AppSpacing.x10),
                    Expanded(flex: 3, child: required),
                    remove,
                  ],
                ),
              if (col.sample.isNotEmpty)
                Padding(
                  padding: const EdgeInsets.only(top: AppSpacing.x4),
                  child: Text(
                    l.embassyTplSample(col.sample),
                    maxLines: 1,
                    overflow: TextOverflow.ellipsis,
                    style: context.type.small.copyWith(color: c.textM),
                  ),
                ),
              for (final n in col.notes)
                if (templateNote(l, n).isNotEmpty)
                  Padding(
                    padding: const EdgeInsets.only(top: AppSpacing.x4),
                    child: InlineNote(
                      templateNote(l, n),
                      tone: n == 'personal' ? NoteTone.warn : NoteTone.info,
                    ),
                  ),
            ],
          );
        },
      ),
    );
  }

  @override
  Widget build(BuildContext context) => Column(
        crossAxisAlignment: CrossAxisAlignment.stretch,
        children: [
          for (final col in columns)
            DecoratedBox(
              key: ObjectKey(col),
              decoration: BoxDecoration(
                border: Border(
                  bottom: BorderSide(color: context.colors.border),
                ),
              ),
              child: _row(context, col),
            ),
          const Gap(AppSpacing.x8),
          Align(
            alignment: Alignment.centerLeft,
            child: TextLinkButton(
              label: context.l10n.embassyTplAddColumn,
              icon: LineIconGlyph.plus,
              onPressed: onAdd,
            ),
          ),
        ],
      );
}

/// What was read from the file, and the two choices that change it.
class NodeTemplateFileSummary extends StatelessWidget {
  const NodeTemplateFileSummary({
    super.key,
    required this.draft,
    required this.filename,
    required this.onSheet,
    required this.onHeaderRow,
  });

  final NodeTemplateDraft draft;
  final String filename;
  final ValueChanged<String> onSheet;
  final ValueChanged<int> onHeaderRow;

  @override
  Widget build(BuildContext context) {
    final l = context.l10n;
    final sheet = AppDropdown<String>(
      label: l.embassyTplSheet,
      value: draft.sheet,
      items: [for (final s in draft.sheets) AppDropdownItem(s, s)],
      onChanged: (v) {
        if (v != null && v != draft.sheet) onSheet(v);
      },
    );
    final header = AppDropdown<int>(
      label: l.embassyTplHeaderRow,
      value: draft.headerRow,
      items: [
        for (final h in draft.headerChoices)
          AppDropdownItem(h.$1, '${h.$1}: ${h.$2}'),
      ],
      onChanged: (v) {
        if (v != null && v != draft.headerRow) onHeaderRow(v);
      },
    );
    final choices = [if (draft.sheets.length > 1) sheet, header];
    return Column(
      crossAxisAlignment: CrossAxisAlignment.stretch,
      children: [
        Text(
          l.embassyTplFileRead(filename, draft.columns.length, draft.rows),
          style: context.type.small,
        ),
        const Gap(AppSpacing.x10),
        LayoutBuilder(
          builder: (context, box) {
            final narrow = AppBreakpoints.isMobile(
              box.maxWidth / MediaQuery.textScalerOf(context).scale(1),
            );
            if (narrow) {
              return Column(
                crossAxisAlignment: CrossAxisAlignment.stretch,
                spacing: AppSpacing.x10,
                children: choices,
              );
            }
            return Row(
              spacing: AppSpacing.x12,
              children: [for (final w in choices) Expanded(child: w)],
            );
          },
        ),
        for (final n in draft.notes)
          if (templateNote(l, n).isNotEmpty)
            Padding(
              padding: const EdgeInsets.only(top: AppSpacing.x6),
              child: InlineNote(templateNote(l, n), tone: NoteTone.info),
            ),
      ],
    );
  }
}
