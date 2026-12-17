// Node settings screen (F-UI-17, FR-W5):
// - Language model (provider, baseUrl, model, double-confirmed cloud flag, test connection)
// - Default data classification & allow-listed tool CIDRs
// - Notification channels (zero-data push + email status per scope)
// - Finalized Officer roles preview with direct link to F-UI-20 (/officers)
//
// Reuses Agent Tale Settings layout primitives (FormSection, SettingsRow,
// FormActionBar, ToggleSwitch, AppDropdown, AppTextField, AppDialog) from
// agent_tale_core with zero GetX / ApiService coupling.
import 'dart:async';

import 'package:agent_tale_core/agent_tale_core.dart';
import 'package:flutter/material.dart';

import '../../../model/node/node_models.dart';
import '../../../model/node/node_settings_models.dart';
import '../../../service/node/node_api_settings.dart';
import '../../node_routes.dart';
import '../../widget/node/embassy_error_note.dart';
import '../../widget/node/node_devices_widgets.dart';
import '../../widget/node/node_registry_settings.dart';
import '../../widget/node/node_scope.dart';
import '../../widget/node/node_settings_widgets.dart';

class NodeSettingsScreen extends StatefulWidget {
  const NodeSettingsScreen({super.key, this.onOpenOfficerManagement});

  /// Optional override for the F-UI-20 officer management link (defaults to
  /// navigating to [kNodeOfficersRoute]).
  final VoidCallback? onOpenOfficerManagement;

  @override
  State<NodeSettingsScreen> createState() => _NodeSettingsScreenState();
}

class _NodeSettingsScreenState extends State<NodeSettingsScreen> {
  final _baseUrl = TextEditingController();
  final _model = TextEditingController();
  final _cidrs = TextEditingController();

  NodeResult<NodeSettingsSnapshot>? _settings;
  NodeResult<List<NodeOfficerEntry>>? _officers;
  NodeResult<NodeIdentitySummary>? _identity;

  String _provider = 'ollama';
  bool _cloudEnabled = false;
  String _defaultDataClass = 'auto';
  bool _pushEnabled = true;

  StreamSubscription<NodeEvent>? _sub;
  StreamSubscription<void>? _reconnect;
  Future<void> _reloadIdentity() async {
    final result = await NodeScope.of(context).session.api.nodeIdentity();
    if (mounted) setState(() => _identity = result);
  }

  NodeSettingsGuard? _guard;
  Future<bool>? _dialog;

  Future<bool> _confirmExit() async {
    if (!mounted || !NodeScope.of(context).session.signedIn || !_isDirty) {
      return true;
    }
    if (_saving) return false;
    final l = context.l10n;
    return _dialog ??= showAppDialog<bool>(
      context: context,
      builder: (ctx) => AppDialog(
        title: l.embassyLeave,
        content: Text(l.embassySettingsUnsavedHint),
        actions: [
          DialogAction(
            label: l.embassyStay,
            onPressed: () => Navigator.pop(ctx, false),
          ),
          DialogAction(
            label: l.embassyDiscard,
            isDestructive: true,
            onPressed: () => Navigator.pop(ctx, true),
          ),
        ],
      ),
    ).then((value) => value ?? false).whenComplete(() => _dialog = null);
  }

  bool _loaded = false;
  bool _saving = false;
  bool _testing = false;
  NodeError? _saveError;
  NodeLlmTestResult? _testResult;
  NodeError? _testError;
  String? _baseUrlError;
  String? _modelError;
  String? _cidrsError;

  @override
  void didChangeDependencies() {
    super.didChangeDependencies();
    _guard =
        context.dependOnInheritedWidgetOfExactType<NodeSettingsScope>()?.guard;
    _guard?.confirm = _confirmExit;
    if (_loaded) return;
    _loaded = true;
    final stream = NodeScope.of(context).events;
    _sub = stream.events
        .where((e) => e.type == 'node.governance')
        .listen((_) => _reloadIdentity());
    _reconnect = stream.reconnected.listen((_) => _reloadIdentity());
    _loadAll();
  }

  @override
  void dispose() {
    if (_guard?.confirm == _confirmExit) _guard?.confirm = null;
    _sub?.cancel();
    _reconnect?.cancel();
    _baseUrl.dispose();
    _model.dispose();
    _cidrs.dispose();
    super.dispose();
  }

  bool get _canEdit =>
      NodeScope.of(context).session.roles.contains(NodeRole.operator);

  NodeSettingsSnapshot? get _snapshot => _settings?.data;

  bool get _credentialLocked => _snapshot?.llm.credentialLocked ?? false;

  bool get _busy => _saving || _testing;

  bool get _cloudConfigSelected =>
      isCloudLlmConfig(provider: _provider, baseUrl: _baseUrl.text);

  bool get _cloudPolicyBlocked => _cloudConfigSelected && !_cloudEnabled;

  bool get _isDirty {
    final s = _snapshot;
    if (s == null) return false;
    final llm = s.effectiveLlm;
    final currentCidrs = parseCidrsInput(_cidrs.text);
    final savedCidrs = s.effectiveCidrs;
    final cidrsChanged = currentCidrs.length != savedCidrs.length ||
        [
          for (var i = 0; i < currentCidrs.length; i++)
            currentCidrs[i] != savedCidrs[i],
        ].any((diff) => diff);
    return _provider != llm.provider ||
        _baseUrl.text.trim() != llm.baseUrl ||
        _model.text.trim() != llm.model ||
        _cloudEnabled != llm.cloudEnabled ||
        _defaultDataClass != s.effectiveDefaultDataClass ||
        _pushEnabled != s.effectivePushEnabled ||
        cidrsChanged;
  }

  Future<void> _loadAll() async {
    final api = NodeScope.of(context).session.api;
    final results = await Future.wait([
      api.settings(),
      api.officers(),
      api.nodeIdentity(),
    ]);
    if (!mounted) return;
    final settingsRes = results[0] as NodeResult<NodeSettingsSnapshot>;
    setState(() {
      _settings = settingsRes;
      _officers = results[1] as NodeResult<List<NodeOfficerEntry>>;
      _identity = results[2] as NodeResult<NodeIdentitySummary>;
      if (settingsRes.ok && settingsRes.data != null) {
        _seedForm(settingsRes.data!);
      }
    });
  }

  void _seedForm(NodeSettingsSnapshot snap) {
    final llm = snap.effectiveLlm;
    _provider =
        kNodeLlmProviders.contains(llm.provider) ? llm.provider : 'ollama';
    _baseUrl.text = llm.baseUrl;
    _model.text = llm.model;
    _cloudEnabled = llm.cloudEnabled;
    _defaultDataClass = snap.effectiveDefaultDataClass;
    _pushEnabled = snap.effectivePushEnabled;
    _cidrs.text = snap.effectiveCidrs.join(', ');
    _clearTransientFeedback();
  }

  void _clearTransientFeedback() {
    _saveError = null;
    _testResult = null;
    _testError = null;
    _baseUrlError = null;
    _modelError = null;
    _cidrsError = null;
  }

  void _onProviderChanged(String? next) {
    if (next == null || next == _provider) return;
    final prevDefaultUrl = nodeLlmDefaultBaseUrl(_provider);
    final prevDefaultModel = nodeLlmDefaultModel(_provider);
    setState(() {
      _provider = next;
      if (_baseUrl.text.trim().isEmpty ||
          _baseUrl.text.trim() == prevDefaultUrl) {
        _baseUrl.text = nodeLlmDefaultBaseUrl(next);
      }
      if (_model.text.trim().isEmpty ||
          _model.text.trim() == prevDefaultModel) {
        _model.text = nodeLlmDefaultModel(next);
      }
      _clearTransientFeedback();
    });
  }

  Future<void> _onCloudToggle(bool next) async {
    if (!_canEdit || _busy) return;
    if (!next) {
      setState(() {
        _cloudEnabled = false;
        _clearTransientFeedback();
      });
      return;
    }
    final confirmed = await showCloudLlmDoubleConfirmDialog(context);
    if (!mounted || !confirmed) return;
    setState(() {
      _cloudEnabled = true;
      _clearTransientFeedback();
    });
  }

  bool _validateLlmFields() {
    final l = context.l10n;
    final url = _baseUrl.text.trim();
    final model = _model.text.trim();
    String? urlErr;
    String? modelErr;

    if (!_credentialLocked && _provider != 'stub') {
      if (url.isNotEmpty && !isValidLlmBaseUrl(url)) {
        urlErr = l.embassySettingsBaseUrlInvalid;
      } else if (_provider == 'openai-compat' && url.isEmpty) {
        urlErr = l.embassySettingsBaseUrlRequired;
      }
    }
    if (model.isEmpty || model.length > 200) {
      modelErr = l.embassySettingsModelInvalid;
    }

    setState(() {
      _baseUrlError = urlErr;
      _modelError = modelErr;
    });
    return urlErr == null && modelErr == null && !_cloudPolicyBlocked;
  }

  bool _validateAll() {
    final llmOk = _validateLlmFields();
    final cidrs = parseCidrsInput(_cidrs.text);
    final badCidr = cidrs.where((c) => !isValidCidrPrefix(c)).toList();
    setState(() {
      _cidrsError = badCidr.isNotEmpty
          ? context.l10n.embassySettingsCidrsInvalid(badCidr.first)
          : null;
    });
    return llmOk && badCidr.isEmpty;
  }

  Future<void> _testConnection() async {
    if (!_canEdit || _busy || !_validateLlmFields()) return;
    setState(() {
      _testing = true;
      _testResult = null;
      _testError = null;
    });
    final api = NodeScope.of(context).session.api;
    final res = await api.testLlmConnection(
      provider: _credentialLocked ? null : _provider,
      baseUrl: _credentialLocked || _provider == 'stub'
          ? null
          : (_baseUrl.text.trim().isEmpty ? null : _baseUrl.text.trim()),
      model: _model.text.trim(),
      cloudEnabled: _cloudEnabled,
    );
    if (!mounted) return;
    setState(() {
      _testing = false;
      if (res.ok) {
        _testResult = res.data;
        _testError = null;
      } else {
        _testResult = null;
        _testError = res.error;
      }
    });
  }

  Future<void> _save() async {
    if (!_canEdit || _busy || !_validateAll()) return;
    setState(() {
      _saving = true;
      _saveError = null;
    });
    final api = NodeScope.of(context).session.api;
    final url = _baseUrl.text.trim();
    final res = await api.updateSettings(
      provider: _credentialLocked ? null : _provider,
      baseUrl:
          _credentialLocked || _provider == 'stub' || url.isEmpty ? null : url,
      model: _model.text.trim(),
      cloudEnabled: _cloudEnabled,
      defaultDataClass: _defaultDataClass,
      pushEnabled: _pushEnabled,
      cidrs: parseCidrsInput(_cidrs.text),
    );
    if (!mounted) return;
    if (res.ok && res.data != null) {
      setState(() {
        _saving = false;
        _settings = res;
        _seedForm(res.data!);
      });
      AppSnackBar.success(context, context.l10n.embassySettingsSavedBanner);
    } else {
      setState(() {
        _saving = false;
        _saveError = res.error;
      });
    }
  }

  void _reset() {
    final snap = _snapshot;
    if (snap == null) return;
    setState(() => _seedForm(snap));
  }

  void _openOfficers() {
    final cb = widget.onOpenOfficerManagement;
    if (cb != null) {
      cb();
      return;
    }
    context.goNode(kNodeOfficersRoute);
  }

  @override
  Widget build(BuildContext context) {
    final l = context.l10n;
    final res = _settings;
    return ModulePage(
      footer: _canEdit && res?.ok == true ? _actions(context) : null,
      child: Column(
        crossAxisAlignment: CrossAxisAlignment.stretch,
        children: [
          ModulePageHeader(
            eyebrow: l.embassyNodeAppTitle,
            title: l.embassySettingsTitle,
            subtitle: l.embassySettingsLede,
          ),
          if (res == null)
            ModuleStateView(
              kind: ModuleStateKind.loading,
              eyebrow: l.embassySettingsTitle,
              skeletonRows: 4,
            )
          else if (!res.ok)
            ModuleStateView(
              kind: ModuleStateKind.error,
              eyebrow: l.embassySettingsTitle,
              message: res.error?.message.isNotEmpty == true
                  ? res.error!.message
                  : l.embassySettingsLoadError,
              actionLabel: l.embassySettingsRetry,
              onAction: _loadAll,
            )
          else
            _body(context, res.data!),
        ],
      ),
    );
  }

  Widget _actions(BuildContext context) {
    final l = context.l10n;
    final c = context.colors;
    return FormActionBar(
      status: _isDirty
          ? Text(
              l.embassySettingsUnsavedHint,
              style: context.type.small.copyWith(color: c.warning),
            )
          : null,
      secondary: _isDirty
          ? TextLinkButton(
              label: l.embassySettingsReset,
              onPressed: _busy ? null : _reset,
            )
          : null,
      primary: PrimaryButton(
        label: l.embassySettingsSave,
        icon: LineIconGlyph.save,
        isLoading: _saving,
        onPressed: _busy || !_isDirty || _cloudPolicyBlocked ? null : _save,
      ),
    );
  }

  Widget _body(BuildContext context, NodeSettingsSnapshot snap) =>
      LayoutBuilder(
        builder: (context, constraints) {
          final l = context.l10n;
          final c = context.colors;
          final canEdit = _canEdit;
          final isNarrow = AppBreakpoints.isNarrow(constraints.maxWidth);
          final dropdownWidth =
              isNarrow ? double.infinity : AppSizing.rowSelect + 40;

          return Column(
            crossAxisAlignment: CrossAxisAlignment.stretch,
            children: [
              if (!canEdit)
                InlineNote(l.embassySettingsReadOnlyOwner, tone: NoteTone.info),
              if (snap.hasPendingRestart)
                InlineNote(l.embassySettingsRestartNotice, tone: NoteTone.warn),
              if (_saveError != null) EmbassyErrorNote(_saveError!),
              FormSection(
                label: l.embassySettingsSectionLlm,
                description: l.embassySettingsLlmDesc,
                child: Column(
                  crossAxisAlignment: CrossAxisAlignment.stretch,
                  children: [
                    if (_credentialLocked)
                      InlineNote(
                        l.embassySettingsCredentialLockedNote,
                        tone: NoteTone.info,
                      ),
                    SettingsRow(
                      icon: LineIcon(
                        LineIconGlyph.brain,
                        size: 16,
                        color: c.textM,
                      ),
                      label: l.embassySettingsProviderLabel,
                      description: l.embassySettingsProviderDesc,
                      controlBelow: isNarrow,
                      control: SizedBox(
                        width: dropdownWidth,
                        child: AppDropdown<String>(
                          value: _provider,
                          items: [
                            for (final p in kNodeLlmProviders)
                              AppDropdownItem(
                                p,
                                nodeLlmProviderLabel(context, p),
                              ),
                          ],
                          onChanged: (canEdit && !_credentialLocked && !_busy)
                              ? _onProviderChanged
                              : null,
                        ),
                      ),
                    ),
                    const Gap(AppSpacing.x12),
                    if (_provider != 'stub') ...[
                      AppTextField(
                        controller: _baseUrl,
                        label: l.embassySettingsBaseUrlLabel,
                        hint: nodeLlmDefaultBaseUrl(_provider),
                        helper: l.embassySettingsBaseUrlHelper,
                        errorText: _baseUrlError,
                        enabled: canEdit && !_credentialLocked && !_busy,
                        keyboardType: TextInputType.url,
                        autocorrect: false,
                        enableSuggestions: false,
                        style: context.type.monoSmall,
                        onChanged: (_) => setState(() {
                          _baseUrlError = null;
                          _testResult = null;
                          _testError = null;
                        }),
                      ),
                      const Gap(AppSpacing.x12),
                    ],
                    AppTextField(
                      controller: _model,
                      label: l.embassySettingsModelLabel,
                      hint: nodeLlmDefaultModel(_provider),
                      helper: l.embassySettingsModelHelper,
                      errorText: _modelError,
                      enabled: canEdit && !_busy,
                      autocorrect: false,
                      enableSuggestions: false,
                      style: context.type.monoSmall,
                      onChanged: (_) => setState(() {
                        _modelError = null;
                        _testResult = null;
                        _testError = null;
                      }),
                    ),
                    const Gap(AppSpacing.x12),
                    SettingsRow(
                      icon: LineIcon(
                        _cloudEnabled
                            ? LineIconGlyph.cloud
                            : LineIconGlyph.cloudOff,
                        size: 16,
                        color: _cloudEnabled ? c.warning : c.textM,
                      ),
                      label: l.embassySettingsCloudFlagLabel,
                      description: l.embassySettingsCloudFlagDesc,
                      control: ToggleSwitch(
                        value: _cloudEnabled,
                        semanticLabel: l.embassySettingsCloudFlagLabel,
                        onChanged: canEdit && !_busy ? _onCloudToggle : null,
                      ),
                    ),
                    if (_cloudEnabled)
                      InlineNote(
                        l.embassySettingsCloudActiveWarning,
                        tone: NoteTone.warn,
                      ),
                    if (_cloudPolicyBlocked)
                      InlineNote(
                        l.embassySettingsCloudRequiredWarning,
                        tone: NoteTone.error,
                      ),
                    const Gap(AppSpacing.x12),
                    Wrap(
                      spacing: AppSpacing.x12,
                      runSpacing: AppSpacing.x8,
                      crossAxisAlignment: WrapCrossAlignment.center,
                      children: [
                        SecondaryButton(
                          label: l.embassySettingsTestLlm,
                          icon: LineIconGlyph.plug,
                          size: AppButtonSize.compact,
                          isLoading: _testing,
                          onPressed: canEdit && !_busy && !_cloudPolicyBlocked
                              ? _testConnection
                              : null,
                        ),
                      ],
                    ),
                    if (_testResult != null || _testError != null) ...[
                      const Gap(AppSpacing.x8),
                      NodeSettingsLlmTestBanner(
                        result: _testResult,
                        error: _testError,
                      ),
                    ],
                  ],
                ),
              ),
              FormSection(
                label: l.embassySettingsSectionDataClass,
                description: l.embassySettingsDataClassDesc,
                child: Column(
                  crossAxisAlignment: CrossAxisAlignment.stretch,
                  children: [
                    SettingsRow(
                      icon: LineIcon(
                        LineIconGlyph.shield,
                        size: 16,
                        color: c.textM,
                      ),
                      label: l.embassySettingsDefaultClassLabel,
                      description: l.embassySettingsDefaultClassHint,
                      controlBelow: isNarrow,
                      control: SizedBox(
                        width: dropdownWidth,
                        child: AppDropdown<String>(
                          value: _defaultDataClass,
                          items: [
                            for (final dc in kNodeDefaultDataClasses)
                              AppDropdownItem(
                                dc,
                                nodeDefaultDataClassLabel(context, dc),
                              ),
                          ],
                          onChanged: canEdit && !_busy
                              ? (v) {
                                  if (v != null) {
                                    setState(() => _defaultDataClass = v);
                                  }
                                }
                              : null,
                        ),
                      ),
                    ),
                    const Gap(AppSpacing.x12),
                    AppTextField(
                      controller: _cidrs,
                      label: l.embassySettingsCidrsLabel,
                      hint: '172.20.0.0/16',
                      helper: l.embassySettingsCidrsHelper,
                      errorText: _cidrsError,
                      enabled: canEdit && !_busy,
                      autocorrect: false,
                      enableSuggestions: false,
                      style: context.type.monoSmall,
                      onChanged: (_) => setState(() => _cidrsError = null),
                    ),
                  ],
                ),
              ),
              FormSection(
                label: l.embassySettingsSectionNotifications,
                description: l.embassySettingsNotificationsDesc,
                child: Column(
                  crossAxisAlignment: CrossAxisAlignment.stretch,
                  children: [
                    SettingsRow(
                      icon: LineIcon(
                        LineIconGlyph.bell,
                        size: 16,
                        color: _pushEnabled ? c.primaryText : c.textM,
                      ),
                      label: l.embassySettingsPushLabel,
                      description: l.embassySettingsPushDesc,
                      control: ToggleSwitch(
                        value: _pushEnabled,
                        semanticLabel: l.embassySettingsPushLabel,
                        onChanged: canEdit && !_busy
                            ? (v) => setState(() => _pushEnabled = v)
                            : null,
                      ),
                    ),
                    SettingsRow(
                      icon: LineIcon(
                        LineIconGlyph.mailCheck,
                        size: 16,
                        color: c.textM,
                      ),
                      label: l.embassySettingsEmailLabel,
                      description: snap.notifications.emailSupported
                          ? l.embassySettingsEmailDescSupported
                          : l.embassySettingsEmailDescOutOfScope,
                      control: StatusPill(
                        label: snap.notifications.emailSupported
                            ? (snap.notifications.emailEnabled
                                ? l.embassySettingsEmailEnabled
                                : l.embassySettingsEmailDisabled)
                            : l.embassySettingsEmailOutOfScope,
                        color: snap.notifications.emailSupported &&
                                snap.notifications.emailEnabled
                            ? c.success
                            : c.textM,
                        showDot: snap.notifications.emailSupported,
                      ),
                    ),
                  ],
                ),
              ),
              if (canEdit && _identity?.data != null)
                NodeRegistrySettings(
                  identity: _identity!.data!,
                  onRefresh: _reloadIdentity,
                ),
              NodeOfficersPreviewSection(
                officers: _officers,
                identity: _identity,
                onManageOfficers: _openOfficers,
              ),
              NodePairedDevicesSection(
                api: NodeScope.of(context).session.api,
              ),
              const Gap(AppSpacing.x24),
            ],
          );
        },
      );
}
