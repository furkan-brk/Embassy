// Agreements page (F-UI-07..09): the agreements this node is party to with
// a status filter and live refresh, the partner nodes and the report
// templates. Officers propose from here.
import 'dart:async';

import 'package:agent_tale_core/agent_tale_core.dart';
import 'package:flutter/material.dart';
import 'package:go_router/go_router.dart';

import '../../../model/node/node_fed_models.dart';
import '../../../model/node/node_models.dart';
import '../../../service/node/node_api_fed.dart';
import '../../widget/node/embassy_error_note.dart';
import '../../widget/node/node_agreement_widgets.dart';
import '../../widget/node/node_partner_widgets.dart';
import '../../widget/node/node_scope.dart';

class NodeAgreementsScreen extends StatefulWidget {
  const NodeAgreementsScreen({super.key});

  @override
  State<NodeAgreementsScreen> createState() => _NodeAgreementsScreenState();
}

class _NodeAgreementsScreenState extends State<NodeAgreementsScreen> {
  int _tab = 0;
  String _status = '';
  List<NodeAgreement>? _list;
  NodeError? _error;
  StreamSubscription<NodeEvent>? _sub;
  Timer? _debounce;

  @override
  void didChangeDependencies() {
    super.didChangeDependencies();
    if (_sub == null) {
      _sub = NodeScope.of(context).events.events.listen((e) {
        if (!e.type.startsWith('agreement')) return;
        _debounce?.cancel();
        _debounce = Timer(const Duration(seconds: 1), _load);
      });
      _load();
    }
  }

  @override
  void dispose() {
    _sub?.cancel();
    _debounce?.cancel();
    super.dispose();
  }

  Future<void> _load() async {
    final r =
        await NodeScope.of(context).session.api.agreements(status: _status);
    if (!mounted) return;
    setState(() {
      _error = r.error;
      _list = r.data ?? _list ?? const [];
    });
  }

  Widget _agreements(BuildContext context) {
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
              _load();
            },
          ),
        ),
        if (_error != null) EmbassyErrorNote(_error!),
        const Gap(AppSpacing.x12),
        if (list == null)
          const ModuleStateView(kind: ModuleStateKind.loading, eyebrow: '')
        else if (list.isEmpty)
          ModuleStateView(
            kind: ModuleStateKind.empty,
            eyebrow: l.embassyAgrTabAgreements,
            message: l.embassyAgrEmpty,
          )
        else
          for (final a in list)
            NodeAgreementRow(
              agreement: a,
              onTap: () =>
                  context.push('/agreements/${Uri.encodeComponent(a.id)}'),
            ),
      ],
    );
  }

  @override
  Widget build(BuildContext context) {
    final l = context.l10n;
    final roles = NodeScope.of(context).session.roles;
    final officer = roles.contains(NodeRole.officer);
    return ModulePage(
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
                  onPressed: () => context.push('/agreements/new'),
                ),
            ],
          ),
          AppTabs(
            tabs: [
              AppTab(label: l.embassyAgrTabAgreements),
              AppTab(label: l.embassyAgrTabPartners),
              AppTab(label: l.embassyAgrTabTemplates),
            ],
            selected: _tab,
            onChanged: (i) => setState(() => _tab = i),
          ),
          switch (_tab) {
            1 => NodePartnersPanel(
                canManage: roles.contains(NodeRole.operator),
              ),
            2 => NodeTemplatesPanel(canEdit: officer),
            _ => _agreements(context),
          },
        ],
      ),
    );
  }
}
