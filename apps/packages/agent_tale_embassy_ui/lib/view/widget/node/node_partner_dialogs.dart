// Dialogs of the Partners tab: pairing with a node (address, endpoint and the
// key fingerprint check) and revoking a partner.
import 'package:agent_tale_core/agent_tale_core.dart';
import 'package:flutter/material.dart';

import '../../../model/node/node_fed_models.dart';
import 'node_link_terms.dart';
import 'node_role_labels.dart';

typedef NodePairRequest = ({String wallet, String endpoint});

/// Opens the pairing dialog. Without a [wallet] the operator types the
/// address; [incoming] answers a request the peer sent. Null when dismissed.
Future<NodePairRequest?> showNodePairDialog(
  BuildContext context, {
  required NodeDirectory? directory,
  String? wallet,
  NodePairRequest draft = (wallet: '', endpoint: ''),
  bool incoming = false,
}) =>
    showAppDialog<NodePairRequest>(
      context: context,
      builder: (_) => NodePairDialog(
        directory: directory,
        wallet: wallet,
        draft: draft,
        incoming: incoming,
      ),
    );

class NodePairDialog extends StatefulWidget {
  const NodePairDialog({
    super.key,
    required this.directory,
    this.wallet,
    this.draft = (wallet: '', endpoint: ''),
    this.incoming = false,
  });
  final NodeDirectory? directory;

  /// Fixed address; null shows the address field.
  final String? wallet;

  /// Starting values, e.g. after a pairing that failed.
  final NodePairRequest draft;
  final bool incoming;

  @override
  State<NodePairDialog> createState() => _NodePairDialogState();
}

class _NodePairDialogState extends State<NodePairDialog> {
  static final _address = RegExp(r'^0x[0-9a-fA-F]{40}$');

  late final _walletCtrl = TextEditingController(text: widget.draft.wallet);
  late final _endpointCtrl = TextEditingController(text: widget.draft.endpoint);
  bool _compared = false;

  String get _wallet => widget.wallet ?? _walletCtrl.text.trim();

  // The Registry only carries the blob endpoint: an outbound pair needs the
  // peer's own federation endpoint (the node answers 400 without it).
  bool get _endpointOk {
    final u = Uri.tryParse(_endpointCtrl.text.trim());
    return u != null &&
        (u.scheme == 'https' || u.scheme == 'http') &&
        u.host.isNotEmpty;
  }

  @override
  void dispose() {
    _walletCtrl.dispose();
    _endpointCtrl.dispose();
    super.dispose();
  }

  /// What the Registry says about the node: its key, or why there is none.
  List<Widget> _keyCheck(
    BuildContext context,
    NodeDirectoryEntry? entry, {
    required bool blocked,
  }) {
    final dir = widget.directory;
    String t(String tr, String en) => embassyText(context, tr, en);
    if (blocked) {
      return [
        InlineNote(
          t(
            'Bu düğümle eşleşme yapılamıyor.',
            'This node is unavailable for pairing.',
          ),
          tone: NoteTone.error,
        ),
      ];
    }
    final fingerprint = entry?.fingerprint;
    if (fingerprint == null) {
      return [
        InlineNote(
          t(
            'Dizinden anahtar okunamadı. Cüzdan adresini karşı tarafla doğrulayın.',
            'Directory key unavailable. Verify the wallet address with the peer.',
          ),
          tone: NoteTone.warn,
        ),
      ];
    }
    final keyLabel = 'SHA-256 · v${entry!.keyVersion}\n$fingerprint';
    return [
      Text(
        t(
          'Monad dizinindeki şifreleme anahtarı',
          'Encryption key from the Monad directory',
        ),
        style: context.type.label,
      ),
      SelectableText(keyLabel, style: context.type.monoSmall),
      if (dir != null && dir.stale)
        InlineNote(
          context.l10n.embassyPeerDirectoryStale(dir.ageSeconds),
          tone: NoteTone.warn,
        ),
      CheckboxListTile(
        contentPadding: EdgeInsets.zero,
        value: _compared,
        onChanged: (value) => setState(() => _compared = value == true),
        title: Text(
          t(
            'Anahtar parmak izini karşı tarafla başka bir kanaldan doğruladım.',
            'I verified the key fingerprint with the peer over a separate channel.',
          ),
        ),
      ),
    ];
  }

  @override
  Widget build(BuildContext context) {
    final l = context.l10n;
    final incoming = widget.incoming;
    final wallet = _wallet;
    final typed = widget.wallet == null;
    final walletOk = !typed || _address.hasMatch(wallet);
    final entry = widget.directory?.nodes
        .where((n) => sameHex(n.node, wallet))
        .firstOrNull;
    final blocked =
        entry != null && (entry.self || entry.frozen || entry.compromised);
    final ready = walletOk &&
        !blocked &&
        (entry?.fingerprint == null || _compared) &&
        (incoming || _endpointOk);
    return AppDialog(
      title: incoming ? l.embassyPeerConfirm : l.embassyPeerAdd,
      maxWidth: 540,
      // A dialog shrinks to its fields; a 42-character address needs the room.
      content: SizedBox(
        width: AppBreakpoints.dialogWidth(context, max: 540),
        child: Column(
          mainAxisSize: MainAxisSize.min,
          crossAxisAlignment: CrossAxisAlignment.stretch,
          children: [
            if (typed) ...[
              AppTextField(
                controller: _walletCtrl,
                label: l.embassyPeerWallet,
                errorText: wallet.isEmpty || walletOk
                    ? null
                    : l.embassyPeerWalletInvalid,
                dense: true,
                autofocus: true,
                autocorrect: false,
                // The check belongs to one key: another address starts it over.
                onChanged: (_) => setState(() => _compared = false),
              ),
              if (entry != null) ...[
                const Gap(AppSpacing.x8),
                Text(entry.label, style: context.type.h3),
              ],
            ] else ...[
              if (entry != null) Text(entry.label, style: context.type.h3),
              SelectableText(wallet, style: context.type.monoSmall),
            ],
            if (incoming && widget.draft.endpoint.isNotEmpty)
              SelectableText(widget.draft.endpoint),
            if (!incoming && !blocked) ...[
              const Gap(AppSpacing.x12),
              AppTextField(
                controller: _endpointCtrl,
                label: l.embassyPeerEndpoint,
                helper: embassyText(
                  context,
                  'Karşı düğümün eş (federasyon) adresi; ondan alın.',
                  "The peer's federation endpoint; ask the peer for it.",
                ),
                dense: true,
                keyboardType: TextInputType.url,
                autocorrect: false,
                onChanged: (_) => setState(() {}),
              ),
            ],
            if (walletOk) ...[
              const Gap(AppSpacing.x12),
              ..._keyCheck(context, entry, blocked: blocked),
            ],
          ],
        ),
      ),
      actions: [
        DialogAction(
          label: l.commonCancel,
          onPressed: () => Navigator.pop(context),
        ),
        DialogAction(
          label: incoming ? l.embassyPeerConfirm : l.embassyPeerPairThis,
          isPrimary: true,
          onPressed: ready
              ? () => Navigator.pop(
                    context,
                    (wallet: wallet, endpoint: _endpointCtrl.text.trim()),
                  )
              : null,
        ),
      ],
    );
  }
}

/// Asks before a partner is revoked. [open] is the number of agreements the
/// node will suspend; null when it could not be read.
Future<bool> confirmNodePeerRevoke(
  BuildContext context, {
  required NodePeer peer,
  required int? open,
}) async {
  final l = context.l10n;
  final confirmed = await showAppDialog<bool>(
    context: context,
    builder: (ctx) => AppDialog(
      title: l.embassyPeerRevokeTitle(
        peer.displayName.isNotEmpty
            ? peer.displayName
            : shortAddress(peer.wallet),
      ),
      maxWidth: 440,
      content: Text(
        [
          open == null
              ? l.embassyPeerRevokeSuspendsUnknown
              : l.embassyPeerRevokeSuspends(open),
          if (open != 0) l.embassyPeerRevokeFinal,
        ].join(' '),
        style: ctx.type.body,
      ),
      actions: [
        DialogAction(
          label: l.commonCancel,
          onPressed: () => Navigator.pop(ctx, false),
        ),
        DialogAction(
          label: l.embassyPeerRevoke,
          isPrimary: true,
          isDestructive: true,
          onPressed: () => Navigator.pop(ctx, true),
        ),
      ],
    ),
  );
  return confirmed == true;
}
