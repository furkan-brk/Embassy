// Language choice.
import 'package:agent_tale_core/agent_tale_core.dart';
import 'package:flutter/material.dart';
import 'package:get/get.dart';

class NodeLanguageMenu extends StatelessWidget {
  const NodeLanguageMenu({super.key});

  @override
  Widget build(BuildContext context) {
    if (!Get.isRegistered<LocaleController>()) return const SizedBox.shrink();
    final l = context.l10n;
    final code = Localizations.localeOf(context).languageCode;
    final languages = {'tr': l.embassyUiTurkish, 'en': l.embassyUiEnglish};
    return PopupMenuButton<String>(
      tooltip: l.embassyUiLanguage,
      initialValue: code,
      onSelected: LocaleController.to.select,
      itemBuilder: (_) => [
        for (final entry in languages.entries)
          CheckedPopupMenuItem(
            value: entry.key,
            checked: entry.key == code,
            child: Text(entry.value),
          ),
      ],
      child: Semantics(
        button: true,
        label: languages[code],
        child: SizedBox.square(
          dimension: kMinInteractiveDimension,
          child: Center(
            child: Text(code.toUpperCase(), style: context.type.label),
          ),
        ),
      ),
    );
  }
}
