// Reusable QR pairing and paired mobile device management widgets (EPIC 9,
// F-MOB-01):
// - NodePairDeviceDialog: Officer QR pairing dialog (5-min single-use code,
//   TLS cert SHA-256 fingerprint, copyable URI, and device revocation list)
// - NodePairedDevicesSection: Paired device list + revoke action for both
//   Officer dialog and Owner/Operator Settings screen
// - NodeMobilePairPreviewCard: Mobile confirmation card before redeeming QR
// - NodeMobileHeaderBar & NodeMobileDeviceInfoDialog: Approval-only mobile bar
import 'dart:async';
import 'dart:math' as math;

import 'package:agent_tale_core/agent_tale_core.dart';
import 'package:flutter/material.dart';
import 'package:flutter/services.dart';
import 'package:qr_flutter/qr_flutter.dart';

import '../../../model/node/node_mobile_models.dart';
import '../../../model/node/node_models.dart';
import '../../../model/node/node_push_models.dart';
import '../../../service/node/node_api.dart';
import '../../../service/node/node_api_devices.dart';
import 'embassy_error_note.dart';
import 'node_agreement_widgets.dart';
import 'node_design.dart';
import 'node_feedback.dart';
import 'node_live_status.dart';
import 'node_role_labels.dart';
import 'node_scope.dart';
import 'node_settings_rows.dart';

/// Displays a scannable QR code on a high-contrast light paper plate in both
/// light and dark themes.
class NodeQrCodePlate extends StatelessWidget {
  const NodeQrCodePlate({super.key, required this.data, this.size = 200});

  final String data;
  final double size;

  @override
  Widget build(BuildContext context) {
    final c = context.colors;
    return Container(
      padding: const EdgeInsets.all(AppSpacing.x12),
      decoration: BoxDecoration(
        color: AppColors.midnight.surface,
        borderRadius: BorderRadius.circular(AppRadius.md),
        border: Border.all(color: c.borderStrong),
      ),
      child: SizedBox(
        width: size,
        height: size,
        child: QrImageView(
          data: data,
          size: size,
          backgroundColor: AppColors.midnight.surface,
          eyeStyle: QrEyeStyle(
            eyeShape: QrEyeShape.square,
            color: AppColors.midnight.textH,
          ),
          dataModuleStyle: QrDataModuleStyle(
            dataModuleShape: QrDataModuleShape.square,
            color: AppColors.midnight.textH,
          ),
        ),
      ),
    );
  }
}

/// Key/value metadata row used in pairing previews and device details.
class NodeMobileMetaRow extends StatelessWidget {
  const NodeMobileMetaRow({
    super.key,
    required this.label,
    required this.value,
    this.mono = false,
  });

  final String label;
  final String value;
  final bool mono;

  @override
  Widget build(BuildContext context) => Padding(
        padding: const EdgeInsets.only(bottom: AppSpacing.x8),
        child: Column(
          crossAxisAlignment: CrossAxisAlignment.start,
          children: [
            Text(label, style: context.type.small),
            const Gap(AppSpacing.x2),
            SelectableText(
              value,
              style: mono ? context.type.monoSmall : context.type.body,
            ),
          ],
        ),
      );
}

/// Paired mobile device row with Active/Revoked status pill, optional zero-data
/// test push trigger (F-MOB-02), and Revoke action (F-MOB-01).
class NodePairedDeviceRow extends StatelessWidget {
  const NodePairedDeviceRow({
    super.key,
    required this.device,
    this.revoking = false,
    this.testingPush = false,
    this.onTestPush,
    this.onRevoke,
  });

  final NodePairedDevice device;
  final bool revoking;
  final bool testingPush;
  final VoidCallback? onTestPush;
  final VoidCallback? onRevoke;

  @override
  Widget build(BuildContext context) {
    final l = context.l10n;
    final c = context.colors;
    final title = device.name.isNotEmpty ? device.name : device.deviceId;
    final meta = [
      device.deviceId,
      device.platform.toUpperCase(),
      if (device.wallet.isNotEmpty) shortAddress(device.wallet),
      nodeDate(context, device.pairedAt),
    ].join(' · ');

    return ListRow(
      adaptiveTrailing: true,
      title: title,
      subtitle: meta,
      trailing: Wrap(
        spacing: AppSpacing.x20,
        runSpacing: AppSpacing.x4,
        crossAxisAlignment: WrapCrossAlignment.center,
        children: [
          NodeStatusLabel(
            label: device.revoked
                ? l.embassyDevicesStatusRevoked
                : l.embassyDevicesStatusActive,
            color: device.revoked ? c.textM : c.success,
          ),
          if (!device.revoked && onTestPush != null)
            NodeSettingAction(
              label: l.embassyDevicesTestPushAction,
              semanticLabel: '$title: ${l.embassyDevicesTestPushAction}',
              busy: testingPush,
              onPressed: revoking ? null : onTestPush,
            ),
          if (!device.revoked && onRevoke != null)
            NodeSettingAction(
              label: l.embassyDevicesRevokeAction,
              semanticLabel: '$title: ${l.embassyDevicesRevokeAction}',
              color: c.error,
              busy: revoking,
              onPressed: testingPush ? null : onRevoke,
            ),
        ],
      ),
    );
  }
}

/// Self-loading section listing paired mobile approver devices with one-click
/// confirmed revocation (`GET /api/v1/devices` + `DELETE /api/v1/devices/{id}`).
class NodePairedDevicesSection extends StatefulWidget {
  const NodePairedDevicesSection({
    super.key,
    required this.api,
    this.compact = false,
  });

  final NodeApi api;
  final bool compact;

  @override
  State<NodePairedDevicesSection> createState() =>
      _NodePairedDevicesSectionState();
}

class _NodePairedDevicesSectionState extends State<NodePairedDevicesSection> {
  NodeDeviceListPage? _page;
  NodeError? _error;
  bool _loading = false;
  String? _revokingId;
  String? _testingPushId;

  @override
  void initState() {
    super.initState();
    _load();
  }

  Future<void> _load() async {
    setState(() => _loading = true);
    final res = await widget.api.listDevices();
    if (!mounted) return;
    final previous = _error;
    setState(() {
      _loading = false;
      if (res.ok) {
        _error = null;
        _page = res.data;
      } else if (res.error?.status == 404) {
        _error = null;
        _page = const NodeDeviceListPage(
          devices: [],
          activeCount: 0,
          revokedCount: 0,
        );
      } else {
        _error = res.error;
      }
    });
    if (_page != null) {
      showEmbassyRefreshError(context, _error, previous: previous);
    }
  }

  Future<void> _sendTestPush(NodePairedDevice device) async {
    setState(() {
      _testingPushId = device.deviceId;
    });
    final res = await widget.api.sendTestPush(device.deviceId);
    if (!mounted) return;
    if (!res.ok) {
      setState(() => _testingPushId = null);
      showEmbassyError(context, res.error!);
      return;
    }
    setState(() => _testingPushId = null);
    AppSnackBar.success(context, context.l10n.embassyDevicesTestPushSent(1));
  }

  Future<void> _confirmAndRevoke(NodePairedDevice device) async {
    final l = context.l10n;
    final confirmed = await showAppDialog<bool>(
      context: context,
      builder: (dialogCtx) => AppDialog(
        title: l.embassyDevicesRevokeConfirmTitle,
        maxWidth: 440,
        content: Text(
          l.embassyDevicesRevokeConfirmBody(device.deviceId),
          style: dialogCtx.type.body,
        ),
        actions: [
          DialogAction(
            label: l.commonCancel,
            onPressed: () => Navigator.of(dialogCtx).pop(false),
          ),
          DialogAction(
            label: l.embassyDevicesRevokeAction,
            isPrimary: true,
            isDestructive: true,
            onPressed: () => Navigator.of(dialogCtx).pop(true),
          ),
        ],
      ),
    );
    if (confirmed != true || !mounted) return;

    setState(() {
      _revokingId = device.deviceId;
    });
    final res = await widget.api.revokeDevice(device.deviceId);
    if (!mounted) return;
    if (!res.ok) {
      setState(() => _revokingId = null);
      showEmbassyError(context, res.error!);
      return;
    }
    setState(() => _revokingId = null);
    AppSnackBar.success(context, l.embassyDevicesRevokedSuccess);
    await _load();
  }

  @override
  Widget build(BuildContext context) {
    final l = context.l10n;
    final c = context.colors;
    final page = _page;

    final content = Column(
      crossAxisAlignment: CrossAxisAlignment.stretch,
      children: [
        Wrap(
          spacing: AppSpacing.x8,
          runSpacing: AppSpacing.x8,
          alignment: WrapAlignment.spaceBetween,
          crossAxisAlignment: WrapCrossAlignment.center,
          children: [
            if (page != null)
              NodeStatusLabel(
                label: l.embassyDevicesActiveCount(page.activeCount),
                color: page.activeCount > 0 ? c.success : c.textM,
              ),
            NodeSettingAction(
              label: l.embassyAppRefresh,
              color: c.textB,
              busy: _loading && page != null,
              onPressed: _loading
                  ? null
                  : () {
                      // Asked for by hand: a repeated failure shows again.
                      _error = null;
                      _load();
                    },
            ),
          ],
        ),
        const Gap(AppSpacing.x4),
        if (_error != null && page == null) ...[
          EmbassyErrorNote(_error!, onRetry: _load),
          const Gap(AppSpacing.x8),
        ],
        if (_loading && page == null)
          const ModuleStateView(kind: ModuleStateKind.loading, eyebrow: '')
        else if (page != null && page.devices.isEmpty)
          ModuleStateView.inline(
            kind: ModuleStateKind.empty,
            message: l.embassyDevicesEmpty,
          )
        else if (page != null)
          NodeSettingGroup(
            children: [
              for (final device in page.devices)
                NodePairedDeviceRow(
                  device: device,
                  revoking: _revokingId == device.deviceId,
                  testingPush: _testingPushId == device.deviceId,
                  onTestPush: () => _sendTestPush(device),
                  onRevoke: () => _confirmAndRevoke(device),
                ),
            ],
          ),
      ],
    );

    if (widget.compact) {
      return Column(
        crossAxisAlignment: CrossAxisAlignment.stretch,
        children: [
          Text(l.embassyDevicesSectionTitle, style: context.type.h3),
          const Gap(AppSpacing.x8),
          content,
        ],
      );
    }

    return Column(
      crossAxisAlignment: CrossAxisAlignment.stretch,
      children: [
        Text(l.embassyDevicesSectionDesc, style: context.type.body),
        const Gap(AppSpacing.x16),
        content,
      ],
    );
  }
}

/// Officer dialog launched from the Web dashboard (`/approvals`) to generate a
/// 5-minute single-use QR pairing code (with pinned TLS fingerprint) and manage
/// existing paired mobile devices (F-MOB-01).
class NodePairDeviceDialog extends StatefulWidget {
  const NodePairDeviceDialog({super.key, required this.api});

  final NodeApi api;

  static Future<void> show(BuildContext context, {required NodeApi api}) =>
      showAppDialog<void>(
        context: context,
        builder: (_) => NodePairDeviceDialog(api: api),
      );

  @override
  State<NodePairDeviceDialog> createState() => _NodePairDeviceDialogState();
}

class _NodePairDeviceDialogState extends State<NodePairDeviceDialog> {
  NodePairingCodeBundle? _bundle;
  NodeError? _error;
  bool _loading = false;
  bool _copied = false;
  Timer? _countdown;
  int _seconds = 0;
  int _initialSeconds = 0;

  @override
  void dispose() {
    _countdown?.cancel();
    super.dispose();
  }

  int _remaining() {
    final ms = _bundle!.expiresAt.difference(DateTime.now()).inMilliseconds;
    return ms <= 0 ? 0 : (ms + 999) ~/ 1000;
  }

  void _tick(Timer timer) {
    // Wall time handles a suspended tab, ticks also bound the lifetime if
    // the system clock moves backwards.
    final left = math.min(
      _remaining(),
      math.max(0, _initialSeconds - timer.tick),
    );
    if (left == 0) timer.cancel();
    if (left != _seconds) setState(() => _seconds = left);
  }

  @override
  void initState() {
    super.initState();
    _generate();
  }

  Future<void> _generate() async {
    if (_loading) return;
    _countdown?.cancel();
    _bundle = null;
    setState(() {
      _loading = true;
      _error = null;
      _copied = false;
    });
    final res = await widget.api.createDevicePairCode();
    if (!mounted) return;
    setState(() {
      _loading = false;
      _error = res.error;
      if (res.ok) {
        _bundle = res.data;
        _initialSeconds = _seconds = _remaining();
        if (_seconds > 0) {
          _countdown = Timer.periodic(const Duration(seconds: 1), _tick);
        }
      }
    });
  }

  Future<void> _copyUri(String uri) async {
    if (_bundle == null || _seconds == 0 || _remaining() == 0) return;
    await Clipboard.setData(ClipboardData(text: uri));
    if (!mounted) return;
    setState(() => _copied = true);
  }

  @override
  Widget build(BuildContext context) {
    final l = context.l10n;
    final c = context.colors;
    final bundle = _bundle;
    final remaining =
        '${_seconds ~/ 60}:${(_seconds % 60).toString().padLeft(2, '0')}';

    Widget qrPane({required double qrSize}) => Column(
          crossAxisAlignment: CrossAxisAlignment.stretch,
          mainAxisSize: MainAxisSize.min,
          children: [
            if (_error != null) ...[
              EmbassyErrorNote(_error!, onRetry: _generate),
              const Gap(AppSpacing.x12),
            ],
            if (_loading && bundle == null)
              const ModuleStateView(kind: ModuleStateKind.loading, eyebrow: '')
            else if (bundle != null && _seconds == 0) ...[
              Semantics(
                liveRegion: true,
                child: InlineNote(l.embassyQrExpired, tone: NoteTone.warn),
              ),
              SecondaryButton(
                label: l.embassyDevicesGenerateNew,
                onPressed: _generate,
              ),
            ] else if (bundle != null) ...[
              Center(
                child: NodeQrCodePlate(data: bundle.qrUri, size: qrSize),
              ),
              const Gap(AppSpacing.x10),
              Wrap(
                spacing: AppSpacing.x12,
                runSpacing: AppSpacing.x6,
                alignment: WrapAlignment.center,
                crossAxisAlignment: WrapCrossAlignment.center,
                children: [
                  NodeStatusLabel(
                    label: l.embassyQrRemaining(remaining),
                    color: c.warning,
                    icon: LineIconGlyph.clock,
                  ),
                  NodeStatusLabel(
                    label: bundle.certSha256.isNotEmpty
                        ? l.embassyMobCertPinned
                        : l.embassyMobCertUnpinned,
                    color: bundle.certSha256.isNotEmpty ? c.success : c.textM,
                    icon: bundle.certSha256.isNotEmpty
                        ? LineIconGlyph.shield
                        : null,
                  ),
                ],
              ),
              const Gap(AppSpacing.x12),
              Wrap(
                spacing: AppSpacing.x8,
                runSpacing: AppSpacing.x8,
                alignment: WrapAlignment.center,
                children: [
                  SecondaryButton(
                    label: _copied
                        ? l.embassyDevicesCopied
                        : l.embassyDevicesCopyUri,
                    icon: _copied ? LineIconGlyph.check : LineIconGlyph.copy,
                    size: AppButtonSize.compact,
                    onPressed: () => _copyUri(bundle.qrUri),
                  ),
                  SecondaryButton(
                    label: l.embassyDevicesGenerateNew,
                    icon: LineIconGlyph.refresh,
                    size: AppButtonSize.compact,
                    isLoading: _loading,
                    onPressed: _loading ? null : _generate,
                  ),
                ],
              ),
            ],
          ],
        );

    Widget detailsPane({required bool boxed}) {
      final body = Column(
        crossAxisAlignment: CrossAxisAlignment.stretch,
        mainAxisSize: MainAxisSize.min,
        children: [
          if (bundle != null && bundle.nodeUrl.isNotEmpty)
            NodeMobileMetaRow(
              label: l.embassyMobNodeUrlLabel,
              value: bundle.nodeUrl,
              mono: true,
            ),
          if (bundle != null && bundle.certSha256.isNotEmpty)
            NodeMobileMetaRow(
              label: l.embassyMobCertPinLabel,
              value: formatCertSha256Preview(bundle.certSha256),
              mono: true,
            ),
          if (bundle != null &&
              (bundle.nodeUrl.isNotEmpty || bundle.certSha256.isNotEmpty)) ...[
            const Gap(AppSpacing.x4),
            Divider(color: c.hairline, height: 1),
            const Gap(AppSpacing.x12),
          ],
          ConstrainedBox(
            constraints: const BoxConstraints(maxHeight: 240),
            child: SingleChildScrollView(
              child: NodePairedDevicesSection(api: widget.api, compact: true),
            ),
          ),
        ],
      );
      if (!boxed) return body;
      return Container(
        padding: const EdgeInsets.all(AppSpacing.x14),
        decoration: BoxDecoration(
          color: c.bg,
          borderRadius: BorderRadius.circular(AppRadius.md),
          border: Border.all(color: c.hairline),
        ),
        child: body,
      );
    }

    return AppDialog(
      title: l.embassyDevicesDialogTitle,
      maxWidth: 780,
      content: SizedBox(
        width: AppBreakpoints.dialogWidth(context, max: 740),
        child: LayoutBuilder(
          builder: (context, box) {
            final narrow = AppBreakpoints.isMobile(box.maxWidth);
            if (narrow) {
              return SingleChildScrollView(
                child: Column(
                  crossAxisAlignment: CrossAxisAlignment.stretch,
                  mainAxisSize: MainAxisSize.min,
                  children: [
                    Text(l.embassyDevicesDialogLede, style: context.type.small),
                    const Gap(AppSpacing.x12),
                    qrPane(qrSize: 156),
                    const Gap(AppSpacing.x14),
                    Divider(color: c.hairline, height: 1),
                    const Gap(AppSpacing.x12),
                    detailsPane(boxed: false),
                  ],
                ),
              );
            }
            return Column(
              crossAxisAlignment: CrossAxisAlignment.stretch,
              mainAxisSize: MainAxisSize.min,
              children: [
                Text(l.embassyDevicesDialogLede, style: context.type.small),
                const Gap(AppSpacing.x14),
                Row(
                  crossAxisAlignment: CrossAxisAlignment.start,
                  children: [
                    Expanded(flex: 5, child: qrPane(qrSize: 164)),
                    const Gap(AppSpacing.x20),
                    Expanded(flex: 6, child: detailsPane(boxed: true)),
                  ],
                ),
              ],
            );
          },
        ),
      ),
      actions: [
        DialogAction(
          label: l.commonClose,
          isPrimary: true,
          onPressed: () => Navigator.of(context).pop(),
        ),
      ],
    );
  }
}

/// Confirmation card displayed on Android after scanning or pasting a QR
/// payload so the Officer verifies the node URL and TLS certificate SHA-256
/// fingerprint before redeeming the single-use code.
class NodeMobilePairPreviewCard extends StatelessWidget {
  const NodeMobilePairPreviewCard({
    super.key,
    required this.payload,
    required this.deviceNameController,
    required this.pairing,
    required this.onConfirm,
    required this.onClear,
  });

  final EmbassyPairingPayload payload;
  final TextEditingController deviceNameController;
  final bool pairing;
  final VoidCallback onConfirm;
  final VoidCallback onClear;

  @override
  Widget build(BuildContext context) {
    final l = context.l10n;
    final c = context.colors;

    return Container(
      padding: const EdgeInsets.all(AppSpacing.x16),
      decoration: BoxDecoration(
        color: c.card,
        borderRadius: BorderRadius.circular(AppRadius.md),
        border: Border.all(color: c.borderStrong),
      ),
      child: Column(
        crossAxisAlignment: CrossAxisAlignment.stretch,
        children: [
          Wrap(
            spacing: AppSpacing.x8,
            runSpacing: AppSpacing.x8,
            alignment: WrapAlignment.spaceBetween,
            crossAxisAlignment: WrapCrossAlignment.center,
            children: [
              Text(l.embassyMobPreviewTitle, style: context.type.h3),
              NodeStatusLabel(
                label: payload.hasCertPin
                    ? l.embassyMobCertPinned
                    : l.embassyMobCertUnpinned,
                color: payload.hasCertPin ? c.success : c.warning,
                icon: payload.hasCertPin
                    ? LineIconGlyph.shield
                    : LineIconGlyph.alertCircle,
              ),
            ],
          ),
          const Gap(AppSpacing.x12),
          NodeMobileMetaRow(
            label: l.embassyMobNodeUrlLabel,
            value: payload.nodeUrl,
            mono: true,
          ),
          if (payload.nodeAddress.isNotEmpty)
            NodeMobileMetaRow(
              label: l.embassyMobNodeAddrLabel,
              value: shortAddress(payload.nodeAddress),
              mono: true,
            ),
          if (payload.hasCertPin)
            NodeMobileMetaRow(
              label: l.embassyMobCertPinLabel,
              value: formatCertSha256Preview(payload.certSha256),
              mono: true,
            ),
          if (payload.expiresAt != null) ...[
            Text(
              l.embassyMobCodeExpires(nodeDate(context, payload.expiresAt!)),
              style: context.type.small,
            ),
            const Gap(AppSpacing.x12),
          ],
          AppTextField(
            controller: deviceNameController,
            label: l.embassyMobDeviceNameLabel,
            hint: l.embassyMobDeviceNameHint,
            enabled: !pairing,
          ),
          const Gap(AppSpacing.x16),
          Wrap(
            spacing: AppSpacing.x8,
            runSpacing: AppSpacing.x8,
            alignment: WrapAlignment.end,
            children: [
              SecondaryButton(
                label: l.embassyMobClearPreview,
                onPressed: pairing ? null : onClear,
              ),
              PrimaryButton(
                label: pairing ? l.embassyMobPairing : l.embassyMobPairAction,
                icon: LineIconGlyph.link,
                isLoading: pairing,
                onPressed: pairing ? null : onConfirm,
              ),
            ],
          ),
        ],
      ),
    );
  }
}

/// Compact approval-only header shell for the Android Mobile Approver app
/// (`main_mobile.dart`). Deliberately exposes NO navigation to desktop screens
/// (Dashboard, Tools, Agreements, Audit, Settings).
class NodeMobileShell extends StatelessWidget {
  const NodeMobileShell({
    super.key,
    required this.binding,
    required this.onRevokeAndUnpair,
    required this.onLocalSignOut,
    required this.child,
    this.pushStatus = const MobilePushStatus(
      state: MobilePushTransportState.unsupportedPlatform,
    ),
    this.onLockNow,
  });

  final NodeMobileBinding binding;
  final Future<NodeError?> Function() onRevokeAndUnpair;
  final Future<void> Function() onLocalSignOut;
  final Widget child;
  final MobilePushStatus pushStatus;
  final VoidCallback? onLockNow;

  String _pushStatusLabel(BuildContext context) {
    final l = context.l10n;
    return switch (pushStatus.state) {
      MobilePushTransportState.activeFcm => l.embassyMobPushActiveFcm,
      MobilePushTransportState.unavailableNoPlayServices =>
        l.embassyMobPushNoPlayServices,
      MobilePushTransportState.permissionDenied =>
        l.embassyMobPushPermissionDenied,
      MobilePushTransportState.notConfigured ||
      MobilePushTransportState.initializing ||
      MobilePushTransportState.unsupportedPlatform =>
        l.embassyMobPushNotConfigured,
    };
  }

  Future<void> _openDeviceInfo(BuildContext context) async {
    final l = context.l10n;
    final action = await showAppDialog<String>(
      context: context,
      builder: (dialogCtx) => AppDialog(
        title: l.embassyMobDeviceInfoTitle,
        maxWidth: 460,
        content: Column(
          crossAxisAlignment: CrossAxisAlignment.stretch,
          mainAxisSize: MainAxisSize.min,
          children: [
            NodeMobileMetaRow(
              label: l.embassyMobDeviceIdLabel,
              value: binding.deviceId,
              mono: true,
            ),
            NodeMobileMetaRow(
              label: l.embassyMobOfficerWalletLabel,
              value: shortAddress(binding.wallet),
              mono: true,
            ),
            NodeMobileMetaRow(
              label: l.embassyMobNodeUrlLabel,
              value: binding.nodeUrl,
              mono: true,
            ),
            if (binding.certSha256.isNotEmpty)
              NodeMobileMetaRow(
                label: l.embassyMobCertPinLabel,
                value: formatCertSha256Preview(binding.certSha256),
                mono: true,
              ),
            NodeMobileMetaRow(
              label: l.embassyMobPushStatusLabel,
              value: _pushStatusLabel(dialogCtx),
            ),
            const Gap(AppSpacing.x8),
            InlineNote(l.embassyMobApprovalOnlyNote, tone: NoteTone.info),
          ],
        ),
        actions: [
          if (onLockNow != null)
            DialogAction(
              label: l.embassyMobLockNowAction,
              onPressed: () => Navigator.of(dialogCtx).pop('lock'),
            ),
          DialogAction(
            label: l.commonClose,
            onPressed: () => Navigator.of(dialogCtx).pop(),
          ),
          DialogAction(
            label: l.embassyMobUnpairAction,
            isPrimary: true,
            isDestructive: true,
            onPressed: () => Navigator.of(dialogCtx).pop('revoke'),
          ),
        ],
      ),
    );
    if (!context.mounted) return;
    if (action == 'lock') {
      onLockNow?.call();
      return;
    }
    if (action != 'revoke') return;

    final confirmed = await showAppDialog<bool>(
      context: context,
      builder: (confirmCtx) => AppDialog(
        title: l.embassyMobUnpairConfirmTitle,
        maxWidth: 440,
        content: Text(
          l.embassyMobUnpairConfirmBody(binding.deviceId),
          style: confirmCtx.type.body,
        ),
        actions: [
          DialogAction(
            label: l.commonCancel,
            onPressed: () => Navigator.of(confirmCtx).pop(false),
          ),
          DialogAction(
            label: l.embassyMobUnpairAction,
            isPrimary: true,
            isDestructive: true,
            onPressed: () => Navigator.of(confirmCtx).pop(true),
          ),
        ],
      ),
    );
    if (confirmed != true) return;
    while (context.mounted) {
      final error = await onRevokeAndUnpair();
      if (!context.mounted || error == null) return;
      final retry = await showAppDialog<bool>(
        context: context,
        builder: (ctx) => AppDialog(
          title: l.embassyMobUnpairConfirmTitle,
          content: Text(l.embassyRevokeFailed),
          actions: [
            DialogAction(
              label: l.commonCancel,
              onPressed: () => Navigator.of(ctx).pop(),
            ),
            DialogAction(
              label: l.embassyLocalOnly,
              isDestructive: true,
              onPressed: () => Navigator.of(ctx).pop(false),
            ),
            DialogAction(
              label: l.commonRetry,
              isPrimary: true,
              onPressed: () => Navigator.of(ctx).pop(true),
            ),
          ],
        ),
      );
      if (retry == null || !context.mounted) return;
      if (!retry) {
        await onLocalSignOut();
        return;
      }
    }
  }

  @override
  Widget build(BuildContext context) {
    final l = context.l10n;
    final c = context.colors;
    final events = NodeScope.of(context).events;

    return Column(
      crossAxisAlignment: CrossAxisAlignment.stretch,
      children: [
        Container(
          padding: const EdgeInsets.symmetric(
            horizontal: AppSpacing.x12,
            vertical: AppSpacing.x12,
          ),
          decoration: BoxDecoration(
            color: c.shellBg,
            border: Border(bottom: BorderSide(color: c.shellHairline)),
          ),
          child: Row(
            children: [
              LineIcon(LineIconGlyph.shield, size: 18, color: c.shellAccent),
              const Gap(AppSpacing.x8),
              Expanded(
                child: Column(
                  crossAxisAlignment: CrossAxisAlignment.start,
                  mainAxisSize: MainAxisSize.min,
                  children: [
                    Text(
                      l.embassyMobAppTitle,
                      maxLines: 1,
                      overflow: TextOverflow.ellipsis,
                      style: context.type.body.copyWith(
                        color: c.onShell,
                        fontWeight: FontWeight.w600,
                      ),
                    ),
                    Text(
                      binding.deviceId,
                      maxLines: 1,
                      overflow: TextOverflow.ellipsis,
                      style: context.type.monoMicro.copyWith(
                        color: c.onShellMuted,
                      ),
                    ),
                  ],
                ),
              ),
              const Gap(AppSpacing.x8),
              ConstrainedBox(
                constraints: const BoxConstraints(maxWidth: 120),
                child: FittedBox(
                  fit: BoxFit.scaleDown,
                  alignment: Alignment.centerRight,
                  child: NodeLiveStatus(stream: events),
                ),
              ),
              const Gap(AppSpacing.x8),
              AppIconButton(
                icon: LineIconGlyph.key,
                tooltip: l.embassyMobDeviceInfoTitle,
                framed: true,
                onPressed: () => _openDeviceInfo(context),
              ),
            ],
          ),
        ),
        if (pushStatus.isGmsFallback)
          Padding(
            padding: const EdgeInsets.fromLTRB(
              AppSpacing.x12,
              AppSpacing.x8,
              AppSpacing.x12,
              0,
            ),
            child: InlineNote(l.embassyMobPushNoGmsBanner, tone: NoteTone.info),
          ),
        Expanded(child: child),
      ],
    );
  }
}
