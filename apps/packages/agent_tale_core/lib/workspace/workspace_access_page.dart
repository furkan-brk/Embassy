// Page to choose a workspace, or to see why access is missing.
import 'package:agent_tale_core/tokens/ui.dart';
import 'package:agent_tale_core/widgets/app_buttons.dart';
import 'package:agent_tale_core/widgets/app_dialogs.dart';
import 'package:agent_tale_core/widgets/app_form_fields.dart';
import 'package:agent_tale_core/widgets/app_spinner.dart';
import 'package:flutter/material.dart';
import 'package:get/get.dart';

import 'workspace_access.dart';

class WorkspaceAccessPage extends StatelessWidget {
  const WorkspaceAccessPage({
    super.key,
    required this.controller,
    required this.onChosen,
    required this.onSignOut,
  });

  final WorkspaceAccessController controller;
  final ValueChanged<WorkspaceChoice> onChosen;
  final VoidCallback onSignOut;

  @override
  Widget build(BuildContext context) {
    final l10n = AppLocalizations.of(context);
    return Scaffold(
      appBar: AppBar(
        title: Text(l10n.workspaceAccessTitle),
        actions: [
          TextLinkButton(
            label: l10n.workspaceAccessSignOut,
            onPressed: onSignOut,
          ),
          const SizedBox(width: AppSpacing.x16),
        ],
      ),
      body: Center(
        child: ConstrainedBox(
          constraints: const BoxConstraints(maxWidth: 520),
          child: Obx(() {
            final status = controller.status.value;
            if (status == WorkspaceAccessStatus.loading) {
              return const Center(child: AppSpinner(size: AppSpinnerSize.xl));
            }
            if (status == WorkspaceAccessStatus.failed) {
              return Column(
                mainAxisSize: MainAxisSize.min,
                spacing: AppSpacing.x12,
                children: [
                  Text(l10n.workspaceAccessUnavailable),
                  TextLinkButton(
                    label: l10n.workspaceAccessRetry,
                    onPressed: controller.refresh,
                  ),
                ],
              );
            }
            final working = controller.working.value;
            return ListView(
              shrinkWrap: true,
              padding: const EdgeInsets.all(24),
              children: [
                for (final membership in controller.memberships)
                  Card(
                    child: Padding(
                      padding: const EdgeInsets.all(16),
                      child: Column(
                        crossAxisAlignment: CrossAxisAlignment.start,
                        spacing: 8,
                        children: [
                          Text(
                            membership.name,
                            style: Theme.of(context).textTheme.titleMedium,
                          ),
                          if (controller.products(membership).isEmpty)
                            Text(l10n.workspaceAccessNoProduct),
                          Wrap(
                            spacing: 8,
                            runSpacing: 8,
                            children: [
                              for (final product in controller.products(
                                membership,
                              ))
                                OutlinedButton(
                                  onPressed: working
                                      ? null
                                      : () {
                                          final option = (
                                            workspace: membership.id,
                                            product: product,
                                          );
                                          controller.choose(option);
                                          onChosen(option);
                                        },
                                  child: Text(product.label),
                                ),
                            ],
                          ),
                        ],
                      ),
                    ),
                  ),
                const SizedBox(height: AppSpacing.x16),
                if (controller.actionFailed.value) ...[
                  Text(l10n.workspaceAccessActionFailed),
                  const SizedBox(height: AppSpacing.x8),
                ],
                if (working) ...[
                  const LinearProgressIndicator(),
                  const SizedBox(height: AppSpacing.x8),
                ],
                if (controller.nodeProducts.contains(
                  WorkspaceProduct.agentTale,
                ))
                  TextLinkButton(
                    label: l10n.workspaceAccessPersonal,
                    onPressed: working ? null : controller.createPersonal,
                  ),
                const SizedBox(height: AppSpacing.x8),
                TextLinkButton(
                  label: l10n.workspaceAccessOrganization,
                  onPressed:
                      working ? null : () => _createOrganization(context),
                ),
                const SizedBox(height: AppSpacing.x8),
                TextLinkButton(
                  label: l10n.workspaceAccessInvite,
                  onPressed: working
                      ? null
                      : () => _ask(
                            context,
                            l10n.workspaceAccessToken,
                            43,
                            controller.acceptInvite,
                          ),
                ),
              ],
            );
          }),
        ),
      ),
    );
  }

  Future<void> _createOrganization(BuildContext context) async {
    final l10n = AppLocalizations.of(context);
    final products = controller.nodeProducts.toList();
    WorkspaceProduct? selected = products.firstOrNull;
    String name = '';
    final submitted = await showAppDialog<bool>(
      context: context,
      builder: (context) => AppDialog(
        title: l10n.workspaceAccessOrganization,
        content: Column(
          mainAxisSize: MainAxisSize.min,
          children: [
            AppTextField(
              autofocus: true,
              maxLength: 120,
              label: l10n.workspaceAccessName,
              onChanged: (value) => name = value.trim(),
            ),
            if (products.length > 1)
              StatefulBuilder(
                builder: (_, change) => AppDropdown<WorkspaceProduct>(
                  value: selected,
                  label: l10n.workspaceAccessInitialProduct,
                  items: [
                    for (final product in products)
                      AppDropdownItem(product, product.label),
                  ],
                  onChanged: (product) => change(() => selected = product),
                ),
              ),
          ],
        ),
        actions: [
          DialogAction(
            label: l10n.workspaceAccessCancel,
            onPressed: () => Navigator.of(context).pop(false),
          ),
          DialogAction(
            label: l10n.workspaceAccessContinue,
            isPrimary: true,
            onPressed: () => Navigator.of(context).pop(true),
          ),
        ],
      ),
    );
    if (context.mounted && submitted == true && name.isNotEmpty) {
      await controller.createOrganization(name, product: selected);
    }
  }

  Future<void> _ask(
    BuildContext context,
    String label,
    int limit,
    Future<void> Function(String) submit,
  ) async {
    final l10n = AppLocalizations.of(context);
    final value = await showAppDialog<String>(
      context: context,
      builder: (context) {
        String input = '';
        return AppDialog(
          title: label,
          content: AppTextField(
            autofocus: true,
            maxLength: limit,
            label: label,
            onChanged: (text) => input = text.trim(),
            onSubmitted: (_) => Navigator.of(context).pop(input),
          ),
          actions: [
            DialogAction(
              label: l10n.workspaceAccessCancel,
              onPressed: () => Navigator.of(context).pop(),
            ),
            DialogAction(
              label: l10n.workspaceAccessContinue,
              isPrimary: true,
              onPressed: () => Navigator.of(context).pop(input),
            ),
          ],
        );
      },
    );
    if (!context.mounted || value == null || value.isEmpty) return;
    await submit(value);
  }
}
