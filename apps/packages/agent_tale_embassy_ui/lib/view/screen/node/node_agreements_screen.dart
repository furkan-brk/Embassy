// Agreements page (F-UI-07..09, F-UI-18): the agreements this node is party to
// with a status filter and live SSE refresh, the partner nodes and the report
// templates. Officers propose from here.
import 'package:agent_tale_core/agent_tale_core.dart';
import 'package:flutter/material.dart';

import '../../../model/node/node_fed_models.dart';
import '../../../model/node/node_models.dart';
import '../../../service/node/node_api_fed.dart';
import '../../../service/node/node_event_stream.dart';
import '../../widget/node/embassy_error_note.dart';
import '../../widget/node/node_agreement_widgets.dart';
import '../../widget/node/node_partner_widgets.dart';
import '../../widget/node/node_scope.dart';
import 'node_agreement_detail_screen.dart';

class NodeAgreementsScreen extends StatefulWidget {
  const NodeAgreementsScreen({
    super.key,
    this.initialTab = 0,
    this.initialStatus = '',
  });
  final String initialStatus;
  final int initialTab;

  @override
  State<NodeAgreementsScreen> createState() => _NodeAgreementsScreenState();
}

class _NodeAgreementsScreenState extends State<NodeAgreementsScreen> {
  late int _tab = widget.initialTab;
  @override
  void didUpdateWidget(NodeAgreementsScreen oldWidget) {
    super.didUpdateWidget(oldWidget);
    if (widget.initialTab != oldWidget.initialTab) _tab = widget.initialTab;
    if (widget.initialStatus != oldWidget.initialStatus &&
        _status != _validStatus) {
      _status = _validStatus;
      _list = null;
      _load();
    }
  }

  String get _validStatus => kAgreementStatuses.contains(widget.initialStatus)
      ? widget.initialStatus
      : '';
  late String _status = _validStatus;
  List<NodeAgreement>? _list;
  NodeError? _error;
  NodeLiveRefresher? _live;

  @override
  void didChangeDependencies() {
    super.didChangeDependencies();
    if (_live == null) {
      _live = NodeLiveRefresher(
        stream: NodeScope.of(context).events,
        matches: (e) => e.type.startsWith('agreement'),
        onRefresh: _load,
      );
      _load();
    }
  }

  @override
  void dispose() {
    _live?.cancel();
    super.dispose();
  }

  Future<void> _load() async {
    final status = _status;
    final r =
        await NodeScope.of(context).session.api.agreements(status: _status);
    if (!mounted || status != _status) return;
    setState(() {
      _error = r.error;
      _list = r.data ?? _list ?? const [];
    });
  }

  Widget _agreementFilters(BuildContext context) {
    final l = context.l10n;
    final list = _list;
    return Column(
      crossAxisAlignment: CrossAxisAlignment.stretch,
      children: [
        const Gap(AppSpacing.x16),
        SizedBox(
          width: 240,
          child: AppDropdown<String>(
            label: l.embassyAgrFilterStatus,
            value: _status,
            items: [
              AppDropdownItem('', l.embassyAgrFilterAll),
              for (final s in kAgreementStatuses)
                AppDropdownItem(s, nodeAgreementStatusLabel(context, s)),
            ],
            onChanged: (v) {
              setState(() {
                _status = v ?? '';
                _list = null;
              });
              context.selectNodeList('/agreements', {'status': _status});
              _load();
            },
          ),
        ),
        if (_error != null) EmbassyErrorNote(_error!, onRetry: _load),
        const Gap(AppSpacing.x12),
        if (list == null && _error == null)
          const ModuleStateView(kind: ModuleStateKind.loading, eyebrow: '')
        else if (_error == null && list!.isEmpty)
          ModuleStateView(
            kind: ModuleStateKind.empty,
            eyebrow: l.embassyAgrTabAgreements,
            message: _status.isEmpty
                ? l.embassyAgrEmpty
                : l.embassyNodeFilteredEmpty,
          ),
      ],
    );
  }

  @override
  Widget build(BuildContext context) {
    final l = context.l10n;
    final roles = NodeScope.of(context).session.roles;
    final officer = roles.contains(NodeRole.officer);
    final list = _list;
    Widget page() => ModulePage(
          slivers: [
            if (_tab == 0 && list != null && list.isNotEmpty)
              SliverList.builder(
                itemCount: list.length,
                itemBuilder: (_, index) {
                  final a = list[index];
                  return NodeAgreementRow(
                    key: ValueKey(a.id),
                    agreement: a,
                    onTap: () => _wide
                        ? setState(() => _selected = a.id)
                        : context.pushNode(
                            context.nodeListPath(
                              '/agreements/${Uri.encodeComponent(a.id)}',
                              {'status': _status},
                            ),
                          ),
                  );
                },
              ),
          ],
          child: Column(
            crossAxisAlignment: CrossAxisAlignment.start,
            children: [
              ModulePageHeader(
                eyebrow: l.embassyNodeAppTitle,
                title: l.embassyNodeNavAgreements,
                actions: [
                  if (officer)
                    PrimaryButton(
                      label: l.embassyAgrPropose,
                      onPressed: () => context.pushNode('/agreements/new'),
                    ),
                ],
              ),
              AppTabs(
                revealSelected: true,
                tabs: [
                  AppTab(label: l.embassyAgrTabAgreements),
                  AppTab(label: l.embassyAgrTabPartners),
                  AppTab(label: l.embassyAgrTabTemplates),
                ],
                selected: _tab,
                onChanged: (i) {
                  setState(() => _tab = i);
                  context.selectNodeList('/agreements', {
                    'tab': const ['', 'partners', 'templates'][i],
                    'status': _status,
                  });
                },
              ),
              switch (_tab) {
                1 => NodePartnersPanel(
                    canManage: roles.contains(NodeRole.operator),
                  ),
                2 => NodeTemplatesPanel(canEdit: officer),
                _ => _agreementFilters(context),
              },
            ],
          ),
        );
    return LayoutBuilder(
      builder: (context, box) {
        _wide = AppBreakpoints.isDesktop(
          box.maxWidth / MediaQuery.textScalerOf(context).scale(1),
        );
        if (!_wide ||
            _tab != 0 ||
            _selected == null ||
            !(list?.any((a) => a.id == _selected) ?? false)) {
          return page();
        }
        return Row(
          children: [
            Expanded(child: page()),
            VerticalDivider(color: context.colors.hairline, width: 1),
            Expanded(
              child: NodeAgreementDetailScreen(
                key: ValueKey(_selected),
                id: _selected!,
                onClose: () => setState(() => _selected = null),
              ),
            ),
          ],
        );
      },
    );
  }

  bool _wide = false;
  String? _selected;
}
