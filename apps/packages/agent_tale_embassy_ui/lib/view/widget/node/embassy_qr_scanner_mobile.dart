import 'dart:io';

import 'package:agent_tale_core/agent_tale_core.dart';
import 'package:flutter/foundation.dart';
import 'package:flutter/material.dart';
import 'package:mobile_scanner/mobile_scanner.dart';

/// True on Android and iOS where the native CameraX / AVFoundation QR scanner
/// can be mounted directly.
bool get supportsCameraQrScanner =>
    !kIsWeb && (Platform.isAndroid || Platform.isIOS);

/// Live camera QR code viewfinder used by [NodeMobilePairScreen] on Android.
/// Calls [onCodeScanned] once with the first non-empty QR string detected.
class EmbassyQrScannerView extends StatefulWidget {
  const EmbassyQrScannerView({super.key, required this.onCodeScanned});

  final ValueChanged<String> onCodeScanned;

  @override
  State<EmbassyQrScannerView> createState() => _EmbassyQrScannerViewState();
}

class _EmbassyQrScannerViewState extends State<EmbassyQrScannerView> {
  MobileScannerController? _controller;
  bool _handled = false;

  @override
  void initState() {
    super.initState();
    if (supportsCameraQrScanner) {
      _controller = MobileScannerController(
        formats: const [BarcodeFormat.qrCode],
        detectionSpeed: DetectionSpeed.noDuplicates,
      );
    }
  }

  @override
  void dispose() {
    _controller?.dispose();
    super.dispose();
  }

  void _onDetect(BarcodeCapture capture) {
    if (_handled) return;
    for (final barcode in capture.barcodes) {
      final value = barcode.rawValue?.trim();
      if (value != null && value.isNotEmpty) {
        _handled = true;
        widget.onCodeScanned(value);
        return;
      }
    }
  }

  @override
  Widget build(BuildContext context) {
    final l = context.l10n;
    final c = context.colors;
    final controller = _controller;
    if (controller == null) {
      return InlineNote(l.embassyMobScannerUnavailable, tone: NoteTone.info);
    }
    return ClipRRect(
      borderRadius: BorderRadius.circular(AppRadius.md),
      child: DecoratedBox(
        decoration: BoxDecoration(
          border: Border.all(color: c.borderStrong),
          borderRadius: BorderRadius.circular(AppRadius.md),
        ),
        child: AspectRatio(
          aspectRatio: 1,
          child: Stack(
            fit: StackFit.expand,
            children: [
              MobileScanner(controller: controller, onDetect: _onDetect),
              Align(
                alignment: Alignment.bottomCenter,
                child: Container(
                  width: double.infinity,
                  color: AppColors.scrim,
                  padding: const EdgeInsets.all(AppSpacing.x12),
                  child: Text(
                    l.embassyMobScannerHint,
                    textAlign: TextAlign.center,
                    style: context.type.small.copyWith(color: c.onShell),
                  ),
                ),
              ),
            ],
          ),
        ),
      ),
    );
  }
}
