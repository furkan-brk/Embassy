import 'dart:async';

import 'package:agent_tale_core/agent_tale_core.dart';
import 'package:flutter/material.dart';
import 'package:go_router/go_router.dart';

import '../../../controller/node_settings_draft.dart';
import '../../../model/node/node_models.dart';
import '../../../model/node/node_settings_models.dart';
import '../../../service/node/node_api_settings.dart';
import '../../node_routes.dart';
import '../../widget/node/embassy_error_note.dart';
import '../../widget/node/node_devices_widgets.dart';
import '../../widget/node/node_registry_settings.dart';
import '../../widget/node/node_role_labels.dart';
import '../../widget/node/node_scope.dart';
import '../../widget/node/node_settings_forms.dart';
import '../../widget/node/node_settings_widgets.dart';

class NodeSettingsScreen extends StatefulWidget {
  const NodeSettingsScreen({super.key, this.tab, this.onOpenOfficerManagement});
  final String? tab;
  final VoidCallback? onOpenOfficerManagement;
  @override
  State<NodeSettingsScreen> createState() => _NodeSettingsScreenState();
}

class _NodeSettingsScreenState extends State<NodeSettingsScreen> {
  late SettingsSection? _selected = SettingsSection.parse(widget.tab);
  SettingsSection get _section => _selected ?? SettingsSection.model;
  NodeSettingsDraft? _draft;
  NodeResult<NodeSettingsSnapshot>? _settings;
  NodeResult<NodeIdentitySummary>? _identity;
  NodeResult<List<NodeOfficerEntry>>? _officers;
  StreamSubscription<NodeEvent>? _events;
  StreamSubscription<void>? _reconnect;
  NodeSettingsGuard? _guard;
  Future<bool>? _dialog;
  int _identityRequest = 0, _officerRequest = 0;
  final _scroll = ScrollController();

  bool get _canEdit =>
      NodeScope.of(context).session.roles.contains(NodeRole.operator);

  @override
  void didChangeDependencies() {
    super.didChangeDependencies();
    _guard =
        context.dependOnInheritedWidgetOfExactType<NodeSettingsScope>()?.guard;
    _guard?.confirm = _confirmExit;
    _guard?.changeTab = _guardTab;
    if (_events != null) return;
    final stream = NodeScope.of(context).events;
    _events = stream.events
        .where((e) => e.type == 'node.governance')
        .listen((_) => _refreshGovernance());
    _reconnect = stream.reconnected.listen((_) => _refreshGovernance());
    _loadIdentity();
    _openSection();
  }

  @override
  void didUpdateWidget(NodeSettingsScreen oldWidget) {
    super.didUpdateWidget(oldWidget);
    if (widget.tab != oldWidget.tab) _change(SettingsSection.parse(widget.tab));
  }

  @override
  void dispose() {
    if (_guard?.confirm == _confirmExit) {
      _guard?.confirm = null;
      _guard?.changeTab = null;
    }
    _events?.cancel();
    _reconnect?.cancel();
    _scroll.dispose();
    _draft?.dispose();
    super.dispose();
  }

  Future<bool> _confirmExit() async {
    if (!mounted || !NodeScope.of(context).session.signedIn) return true;
    if (_draft?.saving == true) return false;
    if (_draft?.dirty != true || !_canEdit) return true;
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

  // Query changes don't trigger GoRoute.onExit. Guard browser Back and
  // deep links as well as clicks on the section list.
  Future<String?> _guardTab(String? tab) async {
    if (SettingsSection.parse(tab) == _selected) return null;
    final current = NodeScope.of(context).routePrefix + _path(_selected);
    return await _confirmExit() ? null : current;
  }

  String _path(SettingsSection? tab) =>
      tab == null ? '/settings' : '/settings?tab=${tab.name}';

  Future<void> _select(SettingsSection? next) async {
    if (_selected == next) {
      if (next == null && await _confirmExit() && mounted) _draft?.reset();
      return;
    }
    if (GoRouter.maybeOf(context) != null && _guard != null) {
      context.goNode(_path(next));
    } else if (await _confirmExit() && mounted) {
      setState(() => _change(next));
    }
  }

  void _change(SettingsSection? next) {
    if (next == _selected) return;
    _selected = next;
    _draft?.dispose();
    _draft = null;
    _openSection();
    WidgetsBinding.instance.addPostFrameCallback((_) {
      if (mounted && _scroll.hasClients) _scroll.jumpTo(0);
    });
  }

  void _openSection() {
    switch (_section) {
      case SettingsSection.model:
      case SettingsSection.data:
      case SettingsSection.notifications:
        final snapshot = _settings?.data;
        if (snapshot == null) {
          _loadSettings();
        } else {
          _draft = NodeSettingsDraft(_section, snapshot);
        }
      case SettingsSection.roles:
        _loadOfficers();
      case SettingsSection.identity:
      case SettingsSection.devices:
        break;
    }
  }

  bool _loading = false;
  Future<void> _loadSettings() async {
    if (_loading) return;
    _loading = true;
    final result = await NodeScope.of(context).session.api.settings();
    if (!mounted) return;
    setState(() {
      _loading = false;
      _settings = result;
      if (result.ok && result.data != null && _section.usesSettings) {
        _draft = NodeSettingsDraft(_section, result.data!);
      }
    });
  }

  void _refreshGovernance() {
    _loadIdentity();
    if (_section == SettingsSection.roles) _loadOfficers();
  }

  Future<void> _loadIdentity() async {
    final id = ++_identityRequest;
    final result = await NodeScope.of(context).session.api.nodeIdentity();
    if (mounted && id == _identityRequest) setState(() => _identity = result);
  }

  Future<void> _loadOfficers() async {
    final id = ++_officerRequest;
    final result = await NodeScope.of(context).session.api.officers();
    if (mounted && id == _officerRequest) setState(() => _officers = result);
  }

  Future<void> _save(NodeSettingsDraft d) async {
    if (!_canEdit) return;
    final ok = await d.save(NodeScope.of(context).session.api, context.l10n);
    if (!mounted || _draft != d) return;
    if (ok) {
      setState(() => _settings = NodeResult.ok(d.snapshot));
      if (_scroll.hasClients) _scroll.jumpTo(0);
    } else if (d.saveError != null && _scroll.hasClients) {
      _scroll.jumpTo(0);
    }
  }

  String _label(SettingsSection tab) {
    final l = context.l10n;
    return switch (tab) {
      SettingsSection.model => l.embassySettingsSectionLlm,
      SettingsSection.data => l.embassySettingsSectionDataClass,
      SettingsSection.notifications => l.embassySettingsSectionNotifications,
      SettingsSection.identity => l.embassySettingsIdentity,
      SettingsSection.roles => l.embassySettingsSectionOfficers,
      SettingsSection.devices => l.embassySettingsDevices,
    };
  }

  Widget _menu(bool split) {
    final c = context.colors;
    return Column(
      crossAxisAlignment: CrossAxisAlignment.stretch,
      children: [
        for (final tab in SettingsSection.values) ...[
          if (tab == SettingsSection.identity) const Gap(AppSpacing.x24),
          ListRow(
            key: ValueKey('settings-${tab.name}'),
            selected: split && tab == _section,
            padding: const EdgeInsets.symmetric(
              horizontal: AppSpacing.x12,
              vertical: AppSpacing.x16,
            ),
            onTap: () {
              if (!split || tab != _section) _select(tab);
            },
            trailing: !split || tab == _section
                ? LineIcon(LineIconGlyph.chevronRight, size: 16, color: c.textM)
                : null,
            child: Column(
              crossAxisAlignment: CrossAxisAlignment.start,
              children: [
                Text(
                  _label(tab),
                  style: context.type.body.copyWith(
                    color: split && tab == _section ? c.primaryText : c.textH,
                    fontWeight: split && tab == _section
                        ? FontWeight.w700
                        : FontWeight.w500,
                  ),
                ),
                if (_settings?.data?.pending(tab) == true)
                  Text(
                    context.l10n.embassySettingsWaiting,
                    style: context.type.small.copyWith(color: c.warning),
                  ),
              ],
            ),
          ),
        ],
      ],
    );
  }

  Widget _state(NodeError? error, VoidCallback retry) {
    final l = context.l10n;
    return ModuleStateView(
      kind: error == null ? ModuleStateKind.loading : ModuleStateKind.error,
      eyebrow: _label(_section),
      message: error?.message ?? '',
      actionLabel: error == null ? null : l.embassySettingsRetry,
      onAction: error == null ? null : retry,
    );
  }

  Widget _detail(NodeSettingsDraft? d) {
    final scope = NodeScope.of(context);
    final l = context.l10n;
    switch (_section) {
      case SettingsSection.devices:
        return NodePairedDevicesSection(api: scope.session.api);
      case SettingsSection.identity:
        final identity = _identity?.data;
        if (identity == null) return _state(_identity?.error, _loadIdentity);
        return NodeRegistrySettings(
          identity: identity,
          canEdit: _canEdit,
          onRefresh: _loadIdentity,
        );
      case SettingsSection.roles:
        return Column(
          crossAxisAlignment: CrossAxisAlignment.stretch,
          children: [
            if (_identity?.error case final e?) EmbassyErrorNote(e),
            NodeOfficersPreviewSection(
              officers: _officers,
              identity: _identity,
              onManageOfficers: widget.onOpenOfficerManagement ??
                  () => context.goNode(kNodeOfficersRoute),
            ),
            if (_identity?.error != null || _officers?.error != null)
              TextLinkButton(
                label: l.embassySettingsRetry,
                onPressed: _refreshGovernance,
              ),
          ],
        );
      default:
        if (d == null) return _state(_settings?.error, _loadSettings);
        return Column(
          crossAxisAlignment: CrossAxisAlignment.stretch,
          children: [
            if (!_canEdit)
              InlineNote(l.embassySettingsReadOnlyOwner, tone: NoteTone.info),
            NodeSettingsChanges(draft: d),
            if (_section == SettingsSection.model)
              ModelSettingsForm(
                draft: d,
                enabled: _canEdit,
                onTest: () => d.test(scope.session.api, l),
              )
            else if (_section == SettingsSection.data)
              NetworkSettingsForm(draft: d, enabled: _canEdit)
            else
              NotificationSettingsForm(draft: d, enabled: _canEdit),
          ],
        );
    }
  }

  Widget _actions(NodeSettingsDraft d) {
    final l = context.l10n;
    return FormActionBar(
      secondary: TextLinkButton(
        label: l.embassySettingsReset,
        onPressed: d.busy ? null : d.reset,
      ),
      primary: PrimaryButton(
        label: l.embassySettingsSave,
        icon: LineIconGlyph.save,
        isLoading: d.saving,
        onPressed: d.busy || (d.section == SettingsSection.model && d.blocked)
            ? null
            : () => _save(d),
      ),
    );
  }

  @override
  Widget build(BuildContext context) {
    final d = _draft;
    final l = context.l10n;
    return LayoutBuilder(
      builder: (context, box) {
        final split = !AppBreakpoints.isNarrow(box.maxWidth);
        final name = _identity?.data?.displayName ?? '';
        return ListenableBuilder(
          listenable: Listenable.merge([d]),
          builder: (context, _) {
            final showDetail = split || _selected != null || d?.dirty == true;
            final back = !split && showDetail;
            return ModulePage(
              controller: _scroll,
              // Keep the scroll subtree mounted when a keystroke reveals the footer.
              footer: (_canEdit && d != null && d.dirty)
                  ? _actions(d)
                  : const SizedBox.shrink(),
              child: Column(
                crossAxisAlignment: CrossAxisAlignment.stretch,
                children: [
                  ModulePageHeader(
                    eyebrow: [
                      name.isEmpty ? l.embassyNodeAppTitle : name,
                      nodeRolesLabel(
                        context,
                        NodeScope.of(context).session.roles,
                      ),
                    ].join('  ·  '),
                    title: l.embassySettingsTitle,
                    backLabel: back ? l.embassySettingsBackToSettings : null,
                    onBack: back ? () => _select(null) : null,
                  ),
                  const Gap(AppSpacing.x24),
                  if (split)
                    Row(
                      crossAxisAlignment: CrossAxisAlignment.start,
                      children: [
                        SizedBox(width: 220, child: _menu(true)),
                        const Gap(AppSpacing.x32),
                        Expanded(child: _detail(d)),
                      ],
                    )
                  else if (showDetail)
                    _detail(d)
                  else
                    _menu(false),
                ],
              ),
            );
          },
        );
      },
    );
  }
}
