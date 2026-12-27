// Type scale of report PDFs, in points: the screen's px sizes at 3/4. Only
// for the deferred PDF writer, which brings `package:pdf`.
import 'package:pdf/pdf.dart';
import 'package:pdf/widgets.dart' as pw;

enum ReportPdfType {
  title(17),
  body(9.75),
  small(8.5);

  const ReportPdfType(this.size);
  final double size;

  pw.TextStyle style({required PdfColor color, bool bold = false}) =>
      pw.TextStyle(
        fontSize: size,
        fontWeight: bold ? pw.FontWeight.bold : null,
        color: color,
        lineSpacing: 2,
      );
}
