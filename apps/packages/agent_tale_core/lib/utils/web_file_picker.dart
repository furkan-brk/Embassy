// Picks the file picker for the platform.
export 'web_file_picker_stub.dart'
    if (dart.library.ui_web) 'web_file_picker_web.dart';
