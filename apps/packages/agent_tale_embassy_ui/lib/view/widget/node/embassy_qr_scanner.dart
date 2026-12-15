// Conditional QR camera scanner for Android/iOS mobile builds (EPIC 9,
// F-MOB-01). Web and desktop/headless environments fall back cleanly to the
// manual pairing URI input without pulling native camera runtime code.
export 'embassy_qr_scanner_stub.dart'
    if (dart.library.io) 'embassy_qr_scanner_mobile.dart';
