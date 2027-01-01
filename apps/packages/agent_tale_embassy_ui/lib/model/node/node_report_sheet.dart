/// A paper the PDF writer can print. Every text is ready to show.
sealed class NodePdfSheet {
  const NodePdfSheet();
  String get title;
  String get purpose;

  /// What kind of paper this is, in capitals.
  String get kicker;

  /// Version and format.
  String get version;

  /// Who, when and how often: label and value.
  List<(String, String)> get facts;
  String get fileName;
}

/// A delivered report with its values: a reading copy of the signed file.
class NodeReportContentSheet extends NodePdfSheet {
  const NodeReportContentSheet({
    required this.title,
    required this.kicker,
    required this.version,
    required this.facts,
    this.values = const [],
    this.columns = const [],
    this.rows = const [],
    this.text = '',
    required this.note,
    this.ids = const [],
    required this.fileName,
  });

  @override
  final String title;
  @override
  String get purpose => '';
  @override
  final String kicker;
  @override
  final String version;
  @override
  final List<(String, String)> facts;

  /// Single values of the report: label and value.
  final List<(String, String)> values;

  /// Its table, when it has one.
  final List<String> columns;
  final List<List<String>> rows;

  /// The report as it came, when it does not fit values and one table.
  final String text;

  /// Says which file is the signed one.
  final String note;

  /// What ties this copy to the signed file: label and value.
  final List<(String, String)> ids;
  @override
  final String fileName;
}

/// An agreed report in words, as the agreement page shows it and as its PDF
/// prints it.
class NodeReportSheet extends NodePdfSheet {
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

  @override
  final String title;
  @override
  final String purpose;
  @override
  final String kicker;
  @override
  final String version;
  @override
  final List<(String, String)> facts;

  /// Names of the field, type and required columns.
  final (String, String, String) columns;
  final List<NodeReportSheetField> fields;

  /// Said in place of [fields] when there are none.
  final String fieldsNote;
  final String conditionsLabel;
  final List<NodeReportSheetCondition> conditions;

  @override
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
