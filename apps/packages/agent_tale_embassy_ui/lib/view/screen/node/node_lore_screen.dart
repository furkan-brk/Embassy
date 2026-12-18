import 'package:agent_tale_core/agent_tale_core.dart';
import 'package:flutter/material.dart';

import '../../../model/node/node_delivery_models.dart';
import '../../../model/node/node_models.dart';
import '../../../service/node/node_api_delivery.dart';
import '../../widget/node/embassy_error_note.dart';
import '../../widget/node/node_design.dart';
import '../../widget/node/node_link_terms.dart';
import '../../widget/node/node_scope.dart';

class NodeLoreScreen extends StatefulWidget {
  const NodeLoreScreen({super.key});
  @override
  State<NodeLoreScreen> createState() => _Lore();
}

class _Lore extends State<NodeLoreScreen> {
  final query = TextEditingController();
  List<NodeInboundReport>? reports;
  List<NodeLoreChunk> hits = [];
  NodeError? error;
  String? busy;
  bool init = false;
  int sequence = 0;
  @override
  void didChangeDependencies() {
    super.didChangeDependencies();
    if (!init) {
      init = true;
      _load();
    }
  }

  @override
  void dispose() {
    query.dispose();
    super.dispose();
  }

  Future<void> _load() async {
    final id = ++sequence;
    final api = NodeScope.of(context).session.api;
    final text = query.text.trim();
    final res = await api.inboundReports();
    if (!mounted || id != sequence) return;
    final list = res.data
            ?.where(
              (r) =>
                  r.isVerified && r.hashesMatch != false && !r.hasManualDispute,
            )
            .toList() ??
        [];
    final result = text.isEmpty ? null : await api.searchInboundLore(text);
    if (!mounted || id != sequence) return;
    final indexed = list.where((r) => r.inLore).map((r) => r.reportId).toSet();
    setState(() {
      error = res.error ?? result?.error;
      reports = list;
      hits =
          result?.data?.where((h) => indexed.contains(h.reportId)).toList() ??
              [];
    });
  }

  Future<void> _toggle(NodeInboundReport r) async {
    final api = NodeScope.of(context).session.api;
    setState(() => busy = r.reportId);
    final res = r.inLore
        ? await api.removeInboundLore(r.reportId)
        : await api.addInboundLore(r.reportId);
    if (!mounted) return;
    setState(() {
      busy = null;
      error = res.error;
    });
    if (res.ok) await _load();
  }

  @override
  Widget build(BuildContext context) {
    String t(String tr, String en) => embassyText(context, tr, en);
    final l = context.l10n;
    return ModulePage(
      child: Column(
        crossAxisAlignment: CrossAxisAlignment.stretch,
        children: [
          ModulePageHeader(
            eyebrow: l.embassyNodeAppTitle,
            title: 'Lore',
            subtitle: l.embassyInbLoreDataStaysNote,
            actions: [
              SecondaryButton(label: l.embassyAppRefresh, onPressed: _load),
            ],
          ),
          AppTextField(
            controller: query,
            label: t('Yerel raporlarda ara', 'Search local reports'),
            onSubmitted: (_) => _load(),
          ),
          Align(
            alignment: Alignment.centerRight,
            child: TextLinkButton(label: t('Ara', 'Search'), onPressed: _load),
          ),
          if (error != null) EmbassyErrorNote(error!, onRetry: _load),
          if (reports == null)
            const LinearProgressIndicator()
          else
            LayoutBuilder(
              builder: (context, b) {
                final docs = NodePanel(
                  child: Column(
                    crossAxisAlignment: CrossAxisAlignment.stretch,
                    children: [
                      Text(
                        t('Doğrulanmış raporlar', 'Verified reports'),
                        style: context.type.h3,
                      ),
                      if (reports!.isEmpty)
                        InlineNote(l.embassyNodeFilteredEmpty),
                      for (final r in reports!)
                        ListRow(
                          adaptiveTrailing: true,
                          title: r.reportId,
                          subtitle: r.agreementId,
                          onTap: () => context.pushNode(
                            '/delivery/inbound/${Uri.encodeComponent(r.reportId)}',
                          ),
                          trailing: TextLinkButton(
                            label: r.inLore
                                ? t('Dizinden çıkar', 'Remove from index')
                                : t('Dizine ekle', 'Index'),
                            onPressed: busy == null ? () => _toggle(r) : null,
                          ),
                        ),
                    ],
                  ),
                );
                final results = NodePanel(
                  child: Column(
                    crossAxisAlignment: CrossAxisAlignment.stretch,
                    children: [
                      Text(
                        t('Belge parçaları', 'Document chunks'),
                        style: context.type.h3,
                      ),
                      if (hits.isEmpty)
                        InlineNote(
                          query.text.trim().isEmpty
                              ? l.embassyInbLoreSearchSection
                              : l.embassyNodeFilteredEmpty,
                        ),
                      for (final h in hits) ...[
                        const Divider(),
                        Text(
                          [h.reportId, '#${h.chunkNo}'].join(' · '),
                          style: context.type.monoSmall,
                        ),
                        SelectableText(h.content),
                        if (h.contentHash.isNotEmpty)
                          SelectableText(
                            h.contentHash,
                            style: context.type.monoSmall,
                          ),
                        TextLinkButton(
                          label: t('Kaynak raporu aç', 'Open source report'),
                          onPressed: () => context.pushNode(
                            '/delivery/inbound/${Uri.encodeComponent(h.reportId)}',
                          ),
                        ),
                      ],
                    ],
                  ),
                );
                if (AppBreakpoints.isMedium(
                  b.maxWidth / MediaQuery.textScalerOf(context).scale(1),
                )) {
                  return Column(
                    children: [results, const Gap(AppSpacing.x16), docs],
                  );
                }
                return Row(
                  crossAxisAlignment: CrossAxisAlignment.start,
                  children: [
                    Expanded(child: docs),
                    const Gap(AppSpacing.x20),
                    Expanded(child: results),
                  ],
                );
              },
            ),
        ],
      ),
    );
  }
}
