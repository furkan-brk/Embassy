import 'package:web/web.dart' as web;

void setDocumentLocale(String language, String? description) {
  final document = web.document;
  document.documentElement?.setAttribute('lang', language);
  if (description != null) {
    document
        .querySelector('meta[name="description"]')
        ?.setAttribute('content', description);
  }
}
