// Unsaved changes on the node settings page.
import 'package:agent_tale_core/agent_tale_core.dart';
import 'package:flutter/widgets.dart';

import '../model/node/node_models.dart';
import '../model/node/node_settings_models.dart';
import '../service/node/node_api.dart';
import '../service/node/node_api_settings.dart';

/// Owns the draft for one open section. Changing sections discards the draft
/// only after the router has confirmed the transition.
class NodeSettingsDraft extends ChangeNotifier {
  NodeSettingsDraft(this.section, this.snapshot) {
    reset();
  }

  final SettingsSection section;
  NodeSettingsSnapshot snapshot;
  final url = TextEditingController();
  final model = TextEditingController();
  final ranges = <TextEditingController>[];
  late String provider, classification;
  late bool cloud;
  late NodeNotificationSettings notifications;
  bool saving = false, testing = false, _disposed = false;
  bool saved = false;
  NodeError? saveError;
  NodeResult<NodeLlmTestResult>? probe;
  String? urlError, modelError;
  bool validateNetworks = false;

  bool get locked => snapshot.llm.credentialLocked;
  bool get blocked =>
      !cloud &&
      isCloudLlmConfig(
        provider: provider,
        baseUrl: provider == 'stub' ? '' : url.text,
      );
  bool get busy => saving || testing;
  List<String> get networks =>
      ranges.map((c) => c.text.trim()).where((v) => v.isNotEmpty).toList();
  bool get dirty {
    final llm = snapshot.effectiveLlm;
    return switch (section) {
      SettingsSection.model => provider != llm.provider ||
          (provider != 'stub' && url.text.trim() != llm.baseUrl) ||
          model.text.trim() != llm.model ||
          cloud != llm.cloudEnabled,
      SettingsSection.data =>
        classification != snapshot.effectiveDefaultDataClass ||
            !sameNetworks(networks, snapshot.effectiveCidrs),
      SettingsSection.notifications =>
        notifications != snapshot.notifications,
      _ => false,
    };
  }

  void reset({bool afterSave = false}) {
    final llm = snapshot.effectiveLlm;
    provider = llm.provider;
    model.text = llm.model;
    url.text = llm.baseUrl;
    cloud = llm.cloudEnabled;
    classification = snapshot.effectiveDefaultDataClass;
    notifications = snapshot.notifications;
    for (final c in ranges) {
      c.dispose();
    }
    ranges
      ..clear()
      ..addAll(
        snapshot.effectiveCidrs.map((v) => TextEditingController(text: v)),
      );
    validateNetworks = false;
    changed(afterSave: afterSave);
  }

  void addRange() {
    ranges.add(TextEditingController());
    changed();
  }

  void removeRange(TextEditingController c) {
    ranges.remove(c);
    c.dispose();
    changed();
  }

  void selectProvider(String? next) {
    if (next == null || next == provider) return;
    if (url.text.trim().isEmpty ||
        url.text.trim() == nodeLlmDefaultBaseUrl(provider)) {
      url.text = nodeLlmDefaultBaseUrl(next);
    }
    if (model.text.trim().isEmpty ||
        model.text.trim() == nodeLlmDefaultModel(provider)) {
      model.text = nodeLlmDefaultModel(next);
    }
    provider = next;
    changed();
  }

  void changed({bool afterSave = false}) {
    saved = afterSave;
    probe = null;
    urlError = modelError = null;
    saveError = null;
    notifyListeners();
  }

  bool _valid(AppLocalizations l) {
    if (section == SettingsSection.data) {
      validateNetworks = true;
      notifyListeners();
      return networks.every(isValidCidrPrefix);
    }
    if (section != SettingsSection.model) return true;
    final address = url.text.trim();
    if (!locked && provider != 'stub') {
      if (address.isEmpty &&
          (provider == 'openai-compat' ||
              snapshot.effectiveLlm.baseUrl.isNotEmpty)) {
        urlError = l.embassySettingsBaseUrlRequired;
      } else if (address.isNotEmpty && !isValidLlmBaseUrl(address)) {
        urlError = l.embassySettingsBaseUrlInvalid;
      }
    }
    if (model.text.trim().isEmpty || model.text.trim().length > 200) {
      modelError = l.embassySettingsModelInvalid;
    }
    notifyListeners();
    return !blocked && urlError == null && modelError == null;
  }

  String? get _endpoint =>
      locked || provider == 'stub' || url.text.trim().isEmpty
          ? null
          : url.text.trim();

  Future<void> test(NodeApi api, AppLocalizations l) async {
    if (busy || !_valid(l)) return;
    testing = true;
    probe = null;
    notifyListeners();
    final result = await api.testLlmConnection(
      provider: locked ? null : provider,
      baseUrl: _endpoint,
      model: model.text.trim(),
      cloudEnabled: cloud,
    );
    if (_disposed) return;
    testing = false;
    probe = result;
    notifyListeners();
  }

  Future<bool> save(NodeApi api, AppLocalizations l) async {
    if (!dirty || busy || !_valid(l)) return false;
    saving = true;
    saveError = null;
    notifyListeners();
    final old = snapshot.effectiveLlm;
    final result = await switch (section) {
      SettingsSection.model => api.updateSettings(
          provider: locked || old.provider == provider ? null : provider,
          baseUrl: old.baseUrl == _endpoint ? null : _endpoint,
          model: old.model == model.text.trim() ? null : model.text.trim(),
          cloudEnabled: cloud == old.cloudEnabled ? null : cloud,
        ),
      SettingsSection.data => api.updateSettings(
          defaultDataClass: classification == snapshot.effectiveDefaultDataClass
              ? null
              : classification,
          cidrs: sameNetworks(networks, snapshot.effectiveCidrs)
              ? null
              : networks.toSet().toList(),
        ),
      SettingsSection.notifications => api.updateSettings(
          notifications: notifications,
        ),
      _ => throw StateError('No form for $section'),
    };
    if (_disposed) return false;
    saving = false;
    if (!result.ok || result.data == null) {
      saveError = result.error;
      notifyListeners();
      return false;
    }
    snapshot = result.data!;
    reset(afterSave: true);
    return true;
  }

  @override
  void dispose() {
    _disposed = true;
    url.dispose();
    model.dispose();
    for (final c in ranges) {
      c.dispose();
    }
    super.dispose();
  }
}
