// Mobile Approver QR pairing screen (EPIC 9, F-MOB-01):
// - Scans the Embassy dashboard single-use QR code (or accepts pasted URI)
// - Validates node URL, 5-minute expiry, and TLS certificate SHA-256 pin
// - Displays node URL + pinned cert fingerprint for confirmation before
//   redeeming the single-use code over a certificate-pinned HTTP client.
import 'package:agent_tale_core/agent_tale_core.dart';
import 'package:agent_tale_core/embassy/embassy_error_catalogue.dart';
import 'package:flutter/material.dart';

import '../../../model/node/node_mobile_models.dart';
import '../../../model/node/node_models.dart';
import '../../node_mobile_app.dart';
import '../../widget/node/embassy_error_note.dart';
import '../../widget/node/embassy_qr_scanner.dart';
import '../../widget/node/node_devices_widgets.dart';

/// Optional test/platform override for the camera QR scanner widget.
typedef QrScannerBuilder = Widget Function(
  BuildContext context,
  ValueChanged<String> onCodeScanned,
);

class NodeMobilePairScreen extends StatefulWidget {
  const NodeMobilePairScreen({
    super.key,
    required this.controller,
    this.scannerBuilder,
  });

  final EmbassyMobileController controller;
  final QrScannerBuilder? scannerBuilder;

  @override
  State<NodeMobilePairScreen> createState() => _NodeMobilePairScreenState();
}

class _NodeMobilePairScreenState extends State<NodeMobilePairScreen> {
  final _manualController = TextEditingController();
  final _deviceNameController = TextEditingController();

  bool _scannerOpen = false;
  bool _pairing = false;
  EmbassyPairingPayload? _preview;
  String? _parseError;
  NodeError? _apiError;

  @override
  void dispose() {
    _manualController.dispose();
    _deviceNameController.dispose();
    super.dispose();
  }

  void _handleScannedOrPasted(String raw) {
    final l = context.l10n;
    final parsed = EmbassyPairingPayload.tryParse(raw);
    if (parsed == null) {
      setState(() {
        _preview = null;
        _apiError = null;
        _parseError = l.embassyMobErrInvalidQr;
      });
      return;
    }
    if (parsed.isExpired()) {
      setState(() {
        _preview = null;
        _apiError = null;
        _parseError = l.embassyMobErrExpiredQr;
      });
      return;
    }
    setState(() {
      _scannerOpen = false;
      _parseError = null;
      _apiError = null;
      _preview = parsed;
      _manualController.text = parsed.toQrUri();
    });
  }

  Future<void> _confirmPair() async {
    final payload = _preview;
    if (payload == null || _pairing) return;
    if (payload.isExpired()) {
      setState(() {
        _preview = null;
        _parseError = context.l10n.embassyMobErrExpiredQr;
      });
      return;
    }
    setState(() {
      _pairing = true;
      _apiError = null;
      _parseError = null;
    });
    final name = _deviceNameController.text.trim();
    final err = await widget.controller.pairWithPayload(
      payload,
      deviceName: name.isEmpty ? null : name,
    );
    if (!mounted) return;
    setState(() {
      _pairing = false;
      _apiError = err;
    });
  }

  String? _bannerMessage(BuildContext context) {
    final code = widget.controller.statusBannerCode;
    if (code == null || code.isEmpty) return null;
    final l = context.l10n;
    if (code.toUpperCase() == EmbassyErrorCatalogue.codeDeviceRevoked) {
      return l.embassyMobErrDeviceRevokedBanner;
    }
    return l.embassyMobErrSessionExpiredBanner;
  }

  @override
  Widget build(BuildContext context) {
    final l = context.l10n;
    final banner = _bannerMessage(context);
    final preview = _preview;

    return ModulePage(
      maxWidth: 560,
      child: Column(
        crossAxisAlignment: CrossAxisAlignment.stretch,
        children: [
          ModulePageHeader(
            eyebrow: l.embassyMobEyebrow,
            title: l.embassyMobPairTitle,
            subtitle: l.embassyMobPairLede,
          ),
          if (widget.controller.revocationConfirmed
              case final bool revoked) ...[
            Semantics(
              liveRegion: true,
              child: InlineNote(
                revoked ? l.embassyUnpaired : l.embassyLocalCleared,
                tone: revoked ? NoteTone.ok : NoteTone.warn,
              ),
            ),
            const Gap(AppSpacing.x12),
          ],
          if (banner != null) ...[
            InlineNote(banner, tone: NoteTone.error),
            const Gap(AppSpacing.x12),
          ],
          if (_apiError != null) ...[
            EmbassyErrorNote(_apiError!),
            const Gap(AppSpacing.x12),
          ],
          if (_parseError != null) ...[
            InlineNote(_parseError!, tone: NoteTone.error),
            const Gap(AppSpacing.x12),
          ],
          if (preview != null)
            NodeMobilePairPreviewCard(
              payload: preview,
              deviceNameController: _deviceNameController,
              pairing: _pairing,
              onConfirm: _confirmPair,
              onClear: () => setState(() {
                _manualController.clear();
                _deviceNameController.clear();
                _preview = null;
                _apiError = null;
                _parseError = null;
              }),
            )
          else ...[
            Wrap(
              spacing: AppSpacing.x8,
              runSpacing: AppSpacing.x8,
              children: [
                PrimaryButton(
                  label: _scannerOpen
                      ? l.embassyMobCloseScanner
                      : l.embassyMobScanQr,
                  icon:
                      _scannerOpen ? LineIconGlyph.close : LineIconGlyph.focus,
                  onPressed: () => setState(() {
                    _scannerOpen = !_scannerOpen;
                    _parseError = null;
                    _apiError = null;
                  }),
                ),
              ],
            ),
            if (_scannerOpen) ...[
              const Gap(AppSpacing.x12),
              if (widget.scannerBuilder != null)
                widget.scannerBuilder!(context, _handleScannedOrPasted)
              else
                EmbassyQrScannerView(onCodeScanned: _handleScannedOrPasted),
            ],
            const Gap(AppSpacing.x20),
            AppTextField(
              controller: _manualController,
              label: l.embassyMobManualLabel,
              hint: l.embassyMobManualHint,
              helper: l.embassyMobManualHelper,
              autocorrect: false,
              enableSuggestions: false,
              style: context.type.monoSmall,
              onChanged: (_) {
                if (_parseError != null) setState(() => _parseError = null);
              },
              onSubmitted: _handleScannedOrPasted,
            ),
            const Gap(AppSpacing.x12),
            Align(
              alignment: Alignment.centerLeft,
              child: SecondaryButton(
                label: l.embassyMobParseUri,
                icon: LineIconGlyph.shield,
                onPressed: () => _handleScannedOrPasted(_manualController.text),
              ),
            ),
          ],
          const Gap(AppSpacing.x20),
          InlineNote(l.embassyMobApprovalOnlyNote, tone: NoteTone.info),
        ],
      ),
    );
  }
}
