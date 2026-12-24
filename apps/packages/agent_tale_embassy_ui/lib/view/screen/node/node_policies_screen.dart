// Per-peer job policies (F-UI-16): Operator manages per-peer/tool inbound job
// rules (`deny` / `approve`), refreshed live by `link.status` SSE events.
import 'dart:async';

import 'package:agent_tale_core/agent_tale_core.dart';
import 'package:flutter/material.dart';

import '../../../model/embassy_logic.dart';
import '../../../model/embassy_models.dart';
import '../../../model/node/node_links_jobs_models.dart';
import '../../../model/node/node_models.dart';
import '../../../service/node/node_api_links_jobs.dart';
import '../../widget/embassy/embassy_shared.dart';
import '../../widget/node/embassy_error_note.dart';
import '../../widget/node/node_scope.dart';

class NodePoliciesScreen extends StatefulWidget {
  const NodePoliciesScreen({super.key});

  @override
  State<NodePoliciesScreen> createState() => _NodePoliciesScreenState();
}

class _NodePoliciesScreenState extends State<NodePoliciesScreen> {
  final _policyPeer = TextEditingController();
  final _policyTool = TextEditingController();
  String _mode = 'approve';
  bool _writing = false;
  String? _policyNotice;
  List<EmbassyPolicy>? _policies;
  NodeError? _policyError;
  NodeError? _writeError;
  bool _loadingPolicies = false;
  int _policyRequest = 0;
  String? _policySuccess;

  StreamSubscription<NodeEvent>? _sub;
  StreamSubscription<void>? _reconnectSub;
  Timer? _debounce;

  @override
  void didChangeDependencies() {
    super.didChangeDependencies();
    if (_sub == null) {
      final stream = NodeScope.of(context).events;
      _sub = stream.events.listen((e) {
        if (!isLinkEvent(e)) return;
        _scheduleRefresh();
      });
      _reconnectSub = stream.reconnected.listen((_) => _scheduleRefresh());
      _loadPolicies();
    }
  }

  void _scheduleRefresh() {
    _debounce?.cancel();
    _debounce = Timer(const Duration(seconds: 1), () {
      if (mounted) _loadPolicies();
    });
  }

  @override
  void dispose() {
    _sub?.cancel();
    _reconnectSub?.cancel();
    _debounce?.cancel();
    _policyPeer.dispose();
    _policyTool.dispose();
    super.dispose();
  }

  Future<void> _loadPolicies() async {
    final session = NodeScope.of(context).session;
    if (!session.roles.contains(NodeRole.operator)) return;
    final request = ++_policyRequest;
    setState(() {
      _loadingPolicies = true;
      _policyError = null;
    });
    final result = await session.api.policies();
    if (mounted && request == _policyRequest) {
      setState(() {
        _loadingPolicies = false;
        _policyError = result.error;
        if (result.ok) _policies = result.data;
      });
    }
  }

  Future<void> _writePolicy([EmbassyPolicy? rule]) async {
    if (_writing) return;
    setState(() {
      _policySuccess = null;
      _writeError = null;
    });
    final peer = _policyPeer.text.trim(), tool = _policyTool.text.trim();
    final l = context.l10n;
    if (rule == null && (!isPolicyPeer(peer) || !isPolicyTool(tool))) {
      setState(
        () => _policyNotice = !isPolicyPeer(peer)
            ? l.embassyPolicyPeerInvalid
            : l.embassyPolicyToolInvalid,
      );
      return;
    }
    if (rule != null &&
        !await ConfirmDialog.show(
          context,
          title: l.embassyPolicyDeleteTitle,
          message: l.embassyPolicyDeleteBody(rule.peer, rule.tool),
          confirmLabel: l.commonDelete,
          cancelLabel: l.commonCancel,
          isDestructive: true,
        )) {
      return;
    }
    if (!mounted) return;
    setState(() {
      _writing = true;
      _policyNotice = null;
    });
    final api = NodeScope.of(context).session.api;
    final result = rule == null
        ? await api.putPolicy(peer, tool, _mode)
        : await api.deletePolicy(rule.id);
    if (!mounted) return;
    setState(() {
      _writing = false;
      _writeError = result.error;
      if (result.ok) {
        _policySuccess =
            rule == null ? l.embassyPolicySaved : l.embassyPolicyDeleted;
      }
    });
    if (result.ok) await _loadPolicies();
  }

  @override
  Widget build(BuildContext context) {
    final l = context.l10n;
    String modeLabel(String mode) =>
        mode == 'deny' ? l.embassyPolicyModeDeny : l.embassyPolicyModeApprove;

    return ModulePage(
      slivers: [
        SliverToBoxAdapter(
          child: ModuleSection(
            label: l.embassyPolicyAddTitle,
            child: Column(
              crossAxisAlignment: CrossAxisAlignment.stretch,
              children: [
                LayoutBuilder(
                  builder: (context, box) {
                    final mobile = AppBreakpoints.isMobile(
                      box.maxWidth / MediaQuery.textScalerOf(context).scale(1),
                    );
                    double cap(double preferred) => mobile
                        ? box.maxWidth
                        : preferred.clamp(0, box.maxWidth);
                    final fieldWidth = cap(220);
                    return Wrap(
                      spacing: AppSpacing.x12,
                      runSpacing: AppSpacing.x12,
                      crossAxisAlignment: WrapCrossAlignment.center,
                      children: [
                        SizedBox(
                          width: fieldWidth,
                          child: EmbassyField(
                            controller: _policyPeer,
                            label: l.embassyPolicyPeerLabel,
                            hint: l.embassyPolicyPeerHint,
                            enabled: !_writing,
                          ),
                        ),
                        SizedBox(
                          width: fieldWidth,
                          child: EmbassyField(
                            controller: _policyTool,
                            label: l.embassyPolicyToolLabel,
                            hint: l.embassyPolicyToolHint,
                            enabled: !_writing,
                          ),
                        ),
                        SizedBox(
                          width: fieldWidth,
                          child: EmbassyDropdown<String>(
                            label: l.embassyPolicyModeLabel,
                            value: _mode,
                            items: EmbassyPolicy.modes,
                            itemLabel: modeLabel,
                            onChanged: _writing
                                ? null
                                : (v) => setState(() => _mode = v ?? _mode),
                          ),
                        ),
                        PrimaryButton(
                          label: l.embassyPolicySave,
                          isLoading: _writing,
                          onPressed: _writing ? null : () => _writePolicy(),
                        ),
                      ],
                    );
                  },
                ),
                if (_writeError != null) ...[
                  const Gap(AppSpacing.x12),
                  EmbassyErrorNote(_writeError!),
                ],
                if (_policySuccess != null) ...[
                  const Gap(AppSpacing.x12),
                  Semantics(
                    liveRegion: true,
                    child: InlineNote(_policySuccess!, tone: NoteTone.ok),
                  ),
                ],
                if (_policyNotice != null) ...[
                  const Gap(AppSpacing.x12),
                  InlineNote(_policyNotice!, tone: NoteTone.error),
                ],
                const Gap(AppSpacing.x12),
                if (_loadingPolicies)
                  const ModuleStateView(
                    kind: ModuleStateKind.loading,
                    eyebrow: '',
                    skeletonRows: 2,
                  )
                else if (_policyError != null)
                  EmbassyErrorNote(_policyError!, onRetry: _loadPolicies)
                else if (_policies?.isEmpty == true)
                  InlineNote(l.embassyPoliciesEmpty, tone: NoteTone.info),
              ],
            ),
          ),
        ),
        SliverList.builder(
          itemCount: _policies?.length ?? 0,
          itemBuilder: (_, i) {
            final rule = _policies![i];
            return ListRow(
              adaptiveTrailing: true,
              key: ValueKey(rule.id),
              title: rule.tool,
              subtitle: '${rule.peer} · ${modeLabel(rule.mode)}',
              onTap: () {
                setState(() {
                  _policyPeer.text = rule.peer;
                  _policyTool.text = rule.tool;
                  _mode = rule.mode;
                });
              },
              trailing: TextLinkButton(
                label: l.commonDelete,
                onPressed: _writing ? null : () => _writePolicy(rule),
              ),
            );
          },
        ),
      ],
      child: ModulePageHeader(
        eyebrow: l.embassyNodeAppTitle,
        title: l.embassyTabPolicies,
        subtitle: l.embassyPoliciesBlurb,
        actions: [
          TextLinkButton(
            label: l.embassyAppRefresh,
            icon: LineIconGlyph.refresh,
            onPressed: _loadingPolicies || _writing ? null : _loadPolicies,
          ),
        ],
      ),
    );
  }
}
