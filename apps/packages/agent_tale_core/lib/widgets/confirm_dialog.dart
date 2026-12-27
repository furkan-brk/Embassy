// Dialog that asks before an action.
import 'package:agent_tale_core/tokens/ui.dart';
import 'package:agent_tale_core/widgets/app_dialogs.dart';
import 'package:agent_tale_core/widgets/line_icon.dart';
import 'package:flutter/material.dart';

class ConfirmDialog {
  static Future<bool> show(
    BuildContext context, {
    required String title,
    required String message,
    String confirmLabel = 'Confirm',
    String? cancelLabel,
    bool isDestructive = false,
    LineIconGlyph? icon,
  }) async {
    final c = context.colors;
    final result = await showAppDialog<bool>(
      context: context,
      builder: (ctx) => AppDialog(
        title: title,
        icon: icon,
        iconColor: isDestructive ? c.error : c.gold,
        content: Text(message),
        actions: [
          DialogAction(
            label: cancelLabel ?? context.l10n.commonCancel,
            onPressed: () => Navigator.pop(ctx, false),
          ),
          DialogAction(
            label: confirmLabel,
            isPrimary: true,
            isDestructive: isDestructive,
            onPressed: () => Navigator.pop(ctx, true),
          ),
        ],
      ),
    );
    return result ?? false;
  }
}
