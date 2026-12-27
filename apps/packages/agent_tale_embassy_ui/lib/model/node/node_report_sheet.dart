/// An agreed report in words, as the agreement page shows it and as its PDF
/// prints it. Every text is ready to show.
class NodeReportSheet {
  const NodeReportSheet({
    required this.title,
    this.purpose = '',
    required this.kicker,
    required this.version,
    required this.facts,
    required this.columns,
    required this.fields,
    this.fieldsNote = '',
    required this.conditionsLabel,
    required this.conditions,
    required this.fileName,
  });

  final String title;
  final String purpose;

  /// What kind of paper this is, in capitals.
  final String kicker;

  /// Version and format.
  final String version;

  /// Who, when and how often: label and value.
  final List<(String, String)> facts;

  /// Names of the field, type and required columns.
  final (String, String, String) columns;
  final List<NodeReportSheetField> fields;

  /// Said in place of [fields] when there are none.
  final String fieldsNote;
  final String conditionsLabel;
  final List<NodeReportSheetCondition> conditions;

  /// Of the PDF.
  final String fileName;
}

class NodeReportSheetField {
  const NodeReportSheetField({
    required this.label,
    required this.name,
    this.description = '',
    required this.type,
    required this.required,
    required this.requirement,
    this.depth = 0,
    this.isGroup = false,
  });
  final String label;

  /// As the signed report spells it.
  final String name;
  final String description;
  final String type;
  final bool required;

  /// [required] in words.
  final String requirement;
  final int depth;

  /// The fields after it are nested in it.
  final bool isGroup;
}

class NodeReportSheetCondition {
  const NodeReportSheetCondition(this.text, {this.protects = true});
  final String text;

  /// False when the agreement leaves this open instead of guarding it.
  final bool protects;
}
