import 'package:agent_tale_core/agent_tale_core.dart';
import 'package:flutter/material.dart';

/// Web/non-IO builds do not mount the native Android/iOS camera QR scanner.
bool get supportsCameraQrScanner => false;

class EmbassyQrScannerView extends StatelessWidget {
  const EmbassyQrScannerView({super.key, required this.onCodeScanned});

  final ValueChanged<String> onCodeScanned;

  @override
  Widget build(BuildContext context) => InlineNote(
        context.l10n.embassyMobScannerUnavailable,
        tone: NoteTone.info,
      );
}
