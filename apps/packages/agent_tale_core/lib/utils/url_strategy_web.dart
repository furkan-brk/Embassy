// Web side of the conditional import in main.dart. flutter_web_plugins pulls
// in dart:ui_web, which only compiles for web targets — hence the split.
export 'package:flutter_web_plugins/url_strategy.dart' show usePathUrlStrategy;
