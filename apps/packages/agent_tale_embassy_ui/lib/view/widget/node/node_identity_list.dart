import 'package:agent_tale_core/agent_tale_core.dart';
import 'package:flutter/material.dart';
import 'package:flutter/services.dart';

import '../../../model/node/node_models.dart';
import 'node_design.dart';
import 'node_link_terms.dart';

/// Masks a sensitive wallet address for default display while keeping copy intact.
String maskNodeAddress(String value) {
  if (value.trim().isEmpty) return '—';
  return '••••••••••••••••••••';
}

/// Compact node registration details with masked sensitive wallet addresses.
class NodeIdentityList extends StatefulWidget {
  const NodeIdentityList({super.key, required this.setup, required this.stack});

  static ValueKey<String> revealToggleKey(String field) =>
      ValueKey<String>('identity-reveal-$field');

  static ValueKey<String> copyKey(String field) =>
      ValueKey<String>('identity-copy-$field');

  final SetupStatus setup;
  final bool stack;

  @override
  State<NodeIdentityList> createState() => _NodeIdentityListState();
}

class _NodeIdentityListState extends State<NodeIdentityList> {
  final Set<String> _revealed = <String>{};

  void _toggleReveal(String field) {
    setState(() {
      if (!_revealed.remove(field)) {
        _revealed.add(field);
      }
    });
  }

  Future<void> _copy(BuildContext context, String value) async {
    try {
      await Clipboard.setData(ClipboardData(text: value));
      if (context.mounted) {
        AppSnackBar.success(context, context.l10n.embassyCopied);
      }
    } on Exception {
      if (context.mounted) {
        AppSnackBar.error(context, context.l10n.embassyCopyError);
      }
    }
  }

  (String, Color, LineIconGlyph?) _stateVisual(
    AppLocalizations l,
    AppColors c,
  ) =>
      switch (widget.setup.state) {
        SetupState.uninitialized => (l.embassyDashUninitialized, c.textM, null),
        SetupState.locked => (l.embassyDashLocked, c.error, LineIconGlyph.lock),
        SetupState.keysReady => (
            l.embassyDashKeysReady,
            c.warning,
            LineIconGlyph.clock,
          ),
        SetupState.registering => (
            l.embassyDashRegistering,
            c.warning,
            LineIconGlyph.clock,
          ),
        SetupState.registered => (
            l.embassyRegistered,
            c.success,
            LineIconGlyph.checkCircle,
          ),
      };

  Widget _walletTile(
    BuildContext context, {
    required String fieldKey,
    required String label,
    required String value,
  }) {
    final c = context.colors;
    final l = context.l10n;
    final hasValue = value.trim().isNotEmpty;
    final revealed = _revealed.contains(fieldKey);
    return Container(
      padding: const EdgeInsets.symmetric(
        horizontal: AppSpacing.x12,
        vertical: AppSpacing.x10,
      ),
      decoration: BoxDecoration(
        color: c.bg,
        borderRadius: BorderRadius.circular(AppRadius.md),
        border: Border.all(color: c.hairline),
      ),
      child: Row(
        children: [
          Expanded(
            child: Column(
              crossAxisAlignment: CrossAxisAlignment.start,
              mainAxisSize: MainAxisSize.min,
              children: [
                Text(
                  label,
                  maxLines: 1,
                  overflow: TextOverflow.ellipsis,
                  style: context.type.small,
                ),
                const Gap(AppSpacing.x4),
                if (revealed && hasValue)
                  SelectableText(value, style: context.type.mono)
                else
                  Text(
                    maskNodeAddress(value),
                    maxLines: 1,
                    overflow: TextOverflow.ellipsis,
                    style: context.type.mono.copyWith(color: c.textM),
                  ),
              ],
            ),
          ),
          if (hasValue) ...[
            const Gap(AppSpacing.x8),
            AppIconButton(
              key: NodeIdentityList.revealToggleKey(fieldKey),
              icon: revealed ? LineIconGlyph.eyeOff : LineIconGlyph.eye,
              tooltip: revealed
                  ? embassyText(
                      context,
                      '$label bilgisini gizle',
                      'Hide $label',
                    )
                  : embassyText(
                      context,
                      '$label bilgisini göster',
                      'Show $label',
                    ),
              size: AppIconButtonSize.sm,
              onPressed: () => _toggleReveal(fieldKey),
            ),
            const Gap(AppSpacing.x2),
            AppIconButton(
              key: NodeIdentityList.copyKey(fieldKey),
              icon: LineIconGlyph.copy,
              tooltip: l.embassyCopyValue(label),
              size: AppIconButtonSize.sm,
              onPressed: () => _copy(context, value),
            ),
          ],
        ],
      ),
    );
  }

  Widget _endpointTile(BuildContext context, String endpoint) {
    final c = context.colors;
    final l = context.l10n;
    return Container(
      padding: const EdgeInsets.symmetric(
        horizontal: AppSpacing.x12,
        vertical: AppSpacing.x10,
      ),
      decoration: BoxDecoration(
        color: c.bg,
        borderRadius: BorderRadius.circular(AppRadius.md),
        border: Border.all(color: c.hairline),
      ),
      child: Row(
        children: [
          Expanded(
            child: Column(
              crossAxisAlignment: CrossAxisAlignment.start,
              mainAxisSize: MainAxisSize.min,
              children: [
                Text(
                  l.embassySetupBlobEndpoint,
                  maxLines: 1,
                  overflow: TextOverflow.ellipsis,
                  style: context.type.small,
                ),
                const Gap(AppSpacing.x4),
                SelectableText(endpoint, style: context.type.mono),
              ],
            ),
          ),
          const Gap(AppSpacing.x8),
          AppIconButton(
            key: NodeIdentityList.copyKey('blobEndpoint'),
            icon: LineIconGlyph.copy,
            tooltip: l.embassyCopyValue(l.embassySetupBlobEndpoint),
            size: AppIconButtonSize.sm,
            onPressed: () => _copy(context, endpoint),
          ),
        ],
      ),
    );
  }

  @override
  Widget build(BuildContext context) {
    final c = context.colors;
    final l = context.l10n;
    final (stateLabel, stateColor, stateIcon) = _stateVisual(l, c);
    final wallets = <(String, String, String)>[
      ('operator', l.embassySetupOperator, widget.setup.operatorAddr),
      if (widget.setup.ownerAddr.isNotEmpty)
        ('owner', l.embassySetupOwner, widget.setup.ownerAddr),
    ];

    return Column(
      crossAxisAlignment: CrossAxisAlignment.stretch,
      children: [
        Container(
          padding: const EdgeInsets.symmetric(
            horizontal: AppSpacing.x12,
            vertical: AppSpacing.x8,
          ),
          decoration: BoxDecoration(
            color: c.bg,
            borderRadius: BorderRadius.circular(AppRadius.md),
            border: Border.all(color: c.hairline),
          ),
          child: Wrap(
            spacing: AppSpacing.x20,
            runSpacing: AppSpacing.x6,
            crossAxisAlignment: WrapCrossAlignment.center,
            children: [
              Row(
                mainAxisSize: MainAxisSize.min,
                children: [
                  Flexible(
                    child: Text(l.embassyDashState, style: context.type.small),
                  ),
                  const Gap(AppSpacing.x8),
                  Flexible(
                    child: NodeStatusLabel(
                      label: stateLabel,
                      color: stateColor,
                      icon: stateIcon,
                    ),
                  ),
                ],
              ),
              if (widget.setup.keyVersion > 0)
                Row(
                  mainAxisSize: MainAxisSize.min,
                  children: [
                    Flexible(
                      child: Text(l.embassySetupKeyVersion,
                          style: context.type.small),
                    ),
                    const Gap(AppSpacing.x8),
                    Text(
                      widget.setup.keyVersion.toString(),
                      style: context.text.bodySmall!.copyWith(
                        color: c.textH,
                        fontWeight: FontWeight.w600,
                      ),
                    ),
                  ],
                ),
            ],
          ),
        ),
        const Gap(AppSpacing.x8),
        LayoutBuilder(
          builder: (context, constraints) {
            const gap = AppSpacing.x10;
            final cols = widget.stack || wallets.length <= 1 ? 1 : 2;
            final itemWidth = cols == 1
                ? constraints.maxWidth
                : (constraints.maxWidth - gap) / 2;
            return Wrap(
              spacing: gap,
              runSpacing: gap,
              children: [
                for (final (fieldKey, label, value) in wallets)
                  SizedBox(
                    width: itemWidth,
                    child: _walletTile(
                      context,
                      fieldKey: fieldKey,
                      label: label,
                      value: value,
                    ),
                  ),
              ],
            );
          },
        ),
        if (widget.setup.blobEndpoint.isNotEmpty) ...[
          const Gap(AppSpacing.x8),
          _endpointTile(context, widget.setup.blobEndpoint),
        ],
      ],
    );
  }
}
