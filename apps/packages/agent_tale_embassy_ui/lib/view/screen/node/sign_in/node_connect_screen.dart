// Address selection is needed only when the panel isn't served by the node.
import 'package:agent_tale_core/agent_tale_core.dart';
import 'package:flutter/material.dart';

import '../../../../service/node/node_api.dart';
import '../../../widget/node/shell/node_language_menu.dart';

class NodeConnectScreen extends StatefulWidget {
  const NodeConnectScreen({
    super.key,
    required this.onConnect,
    this.initialAddress = '',
    this.invalidConfiguration = false,
  });

  final ValueChanged<String> onConnect;
  final String initialAddress;
  final bool invalidConfiguration;

  @override
  State<NodeConnectScreen> createState() => _NodeConnectScreenState();
}

class _NodeConnectScreenState extends State<NodeConnectScreen> {
  late final _address = TextEditingController(text: widget.initialAddress);
  bool _invalid = false;

  @override
  void dispose() {
    _address.dispose();
    super.dispose();
  }

  void _submit() {
    final origin = nodeOrigin(_address.text);
    if (origin == null) {
      setState(() => _invalid = true);
      return;
    }
    widget.onConnect(origin);
  }

  @override
  Widget build(BuildContext context) {
    final l = context.l10n;
    return AuthPageFrame(
      maxWidth: 480,
      child: AuthCardFrame(
        contentAlignment: CrossAxisAlignment.start,
        children: [
          const Align(
            alignment: Alignment.centerRight,
            child: NodeLanguageMenu(),
          ),
          const BrandWordmark(
            product: BrandProduct.embassy,
            showMark: true,
          ),
          const Gap(AppSpacing.x24),
          Text(l.embassyNodeAppTitle, style: context.type.eyebrow),
          const Gap(AppSpacing.x8),
          Text(l.embassyConnectTitle, style: context.type.h2),
          const Gap(AppSpacing.x12),
          if (widget.invalidConfiguration)
            InlineNote(l.embassyInvalidConfig, tone: NoteTone.error)
          else ...[
            Text(l.embassyConnectDescription, style: context.type.lede),
            const Gap(AppSpacing.x20),
            AppTextField(
              controller: _address,
              label: l.embassyNodeAddressLabel,
              hint: l.embassyConnectHint,
              keyboardType: TextInputType.url,
              textInputAction: TextInputAction.done,
              errorText: _invalid ? l.embassyInvalidAddress : null,
              onChanged: (_) {
                if (_invalid) setState(() => _invalid = false);
              },
              onSubmitted: (_) => _submit(),
            ),
            const Gap(AppSpacing.x16),
            PrimaryButton(
              label: l.embassyConnectAction,
              expand: true,
              onPressed: _submit,
            ),
          ],
        ],
      ),
    );
  }
}
