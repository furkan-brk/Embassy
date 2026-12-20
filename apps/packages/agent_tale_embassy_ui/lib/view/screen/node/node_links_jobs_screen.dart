// Node Links & Jobs screen (F-UI-16, F-FED-12..15, K-14):
// Aligns tool links, remote job dispatch, and Officer EIP-712 inbound job
// approvals into the standalone Embassy node dashboard with live SSE updates
// (`link.status`, `job.status`) and zero GetX / platform dependencies.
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
import '../../widget/node/node_expandable_section.dart';
import '../../widget/node/node_link_terms.dart';
import '../../widget/node/node_links_jobs_widgets.dart';
import '../../widget/node/node_scope.dart';
import '../../widget/node/node_shell.dart';

class NodeLinksJobsScreen extends StatefulWidget {
  const NodeLinksJobsScreen({super.key, this.initialTab = 0});

  /// `0` = Tool links, `1` = Remote jobs, `2` = Job approvals (Officer K-14).
  final int initialTab;

  @override
  State<NodeLinksJobsScreen> createState() => _NodeLinksJobsScreenState();
}

class _JobFeed {
  List<EmbassyJob>? rows;
  NodeError? error;
  int? before;
  int request = 0;
  int pages = 0;
  bool loading = false;
  bool legacy = false;
}

class _NodeLinksJobsScreenState extends State<NodeLinksJobsScreen> {
  late int _tab = widget.initialTab.clamp(0, 3);

  // Links state
  EmbassyLinks? _links;
  NodeError? _linksError;
  final _termsKey = GlobalKey<LinkTermsEditorState>();
  String _checkedPeer = '';
  Map<String, dynamic>? _capabilities;
  bool _checking = false;
  Future<void> _checkPeer() async {
    final peer = _proposePeer.text.trim();
    if (!isPeerAddress(peer)) {
      setState(() => _peerError = context.l10n.embassyAddressInvalid);
      return;
    }
    setState(() {
      _checking = true;
      _peerError = null;
    });
    final result =
        await NodeScope.of(context).session.api.linkCapabilities(peer);
    if (mounted) {
      setState(() {
        _checking = false;
        _checkedPeer = peer;
        _capabilities = result.data;
      });
    }
  }

  final _proposePeer = TextEditingController();
  final _proposeTools = TextEditingController();
  String? _peerError;
  String? _toolsError;
  bool _proposing = false;
  String _busyLinkKey = '';
  String _linksNotice = '';

  // Jobs state
  final _outbox = _JobFeed();
  final _inbox = _JobFeed();
  NodeError? _decisionError;
  String? _selectedPeer;
  String? _selectedTool;
  final _manualTool = TextEditingController();
  final _args = TextEditingController();
  String? _jobToolError;
  String? _jobArgsError;
  bool _submittingJob = false;
  String _jobsNotice = '';
  int? _expandedJobId;

  // Officer inbox approval state (K-14)
  int? _decidingJobId;
  String _inboxNotice = '';

  StreamSubscription<NodeEvent>? _sub;
  StreamSubscription<void>? _reconnectSub;
  Timer? _debounce;
  bool _dirtyLinks = false;
  bool _dirtyJobs = false;

  @override
  void didUpdateWidget(covariant NodeLinksJobsScreen oldWidget) {
    super.didUpdateWidget(oldWidget);
    if (oldWidget.initialTab != widget.initialTab) {
      final previous = _tab;
      _tab = widget.initialTab.clamp(0, 3);
      if (_tab != previous) _loadActiveJobs();
      if (_tab == 3 && previous != 3) _loadPolicies();
    }
  }

  void _scheduleRefresh({bool links = false, bool jobs = false}) {
    _dirtyLinks = _dirtyLinks || links;
    _dirtyJobs = _dirtyJobs || jobs;
    _debounce?.cancel();
    _debounce = Timer(const Duration(seconds: 1), () {
      final doLinks = _dirtyLinks;
      final doJobs = _dirtyJobs;
      _dirtyLinks = false;
      _dirtyJobs = false;
      if (doLinks) {
        _loadLinks();
        if (_tab == 3) _loadPolicies();
      }
      if (doJobs) _loadActiveJobs();
    });
  }

  @override
  void didChangeDependencies() {
    super.didChangeDependencies();
    if (_sub == null) {
      final stream = NodeScope.of(context).events;
      _sub = stream.events.listen((e) {
        final links = isLinkEvent(e);
        final jobs = isJobEvent(e);
        if (!links && !jobs) return;
        _scheduleRefresh(links: links, jobs: jobs);
      });
      _reconnectSub = stream.reconnected.listen(
        (_) => _scheduleRefresh(links: true, jobs: true),
      );
      _loadLinks();
      _loadActiveJobs();
      if (_tab == 3) {
        _loadPolicies();
      }
    }
  }

  @override
  void dispose() {
    _sub?.cancel();
    _reconnectSub?.cancel();
    _debounce?.cancel();
    _proposePeer.dispose();
    _proposeTools.dispose();
    _manualTool.dispose();
    _args.dispose();
    _policyPeer.dispose();
    _policyTool.dispose();
    super.dispose();
  }

  Future<void> _loadLinks() async {
    final res = await NodeScope.of(context).session.api.links();
    if (!mounted) return;
    setState(() {
      _linksError = res.error;
      if (res.ok) _links = res.data ?? const EmbassyLinks();
    });
  }

  EmbassyJob? _detail;

  void _loadActiveJobs() {
    if (_tab == 1) _loadJobs();
    if (_tab == 2 ||
        (_tab == 3 &&
            !NodeScope.of(context).session.roles.contains(NodeRole.operator))) {
      _loadJobs(inbox: true);
    }
  }

  int? _loadingDetail;
  int? _cancelling;

  Future<void> _loadJobs({bool more = false, bool inbox = false}) async {
    final feed = inbox ? _inbox : _outbox;
    if (more && (feed.loading || feed.before == null)) return;
    final seq = ++feed.request;
    final session = NodeScope.of(context).session;
    final read = inbox ? session.beginPendingRead() : null;
    final api = session.api;
    setState(() => feed.loading = true);
    // Rebuild the loaded window on refresh so removed decisions disappear
    // without throwing the user back to page one.
    final depth = more || feed.pages == 0 ? 1 : feed.pages;
    var cursor = more ? feed.before : null;
    final rows = {
      if (more)
        for (final row in feed.rows ?? const <EmbassyJob>[]) row.id: row,
    };
    for (var i = 1; i <= depth; i++) {
      final res = inbox
          ? await api.pendingJobs(before: cursor)
          : await api.jobPage(direction: 'out', before: cursor);
      if (!mounted || seq != feed.request) return;
      if (read != null && i == 1) {
        session.finishPendingRead(read, res.data?.pendingCount);
      }
      if (!res.ok) {
        setState(() {
          feed.loading = false;
          feed.error = res.error;
        });
        return;
      }
      final page = res.data!;
      for (final row in page.jobs) {
        if (inbox ? row.needsOfficerDecision : row.direction == 'out') {
          rows[row.id] = row;
        }
      }
      final next = page.nextBefore;
      cursor = next != null && (cursor == null || next < cursor) ? next : null;
      if (cursor == null || i == depth) {
        setState(() {
          feed.loading = false;
          feed.error = null;
          feed.legacy = inbox && page.pendingCount == null;
          feed.before = cursor;
          feed.pages = more ? feed.pages + 1 : i;
          feed.rows = rows.values.toList(growable: false);
          if (!inbox && !rows.containsKey(_expandedJobId)) {
            _expandedJobId = null;
            _detail = null;
          }
        });
        break;
      }
    }
    if (!inbox && !more && _expandedJobId != null) {
      await _fetchJob(_expandedJobId!);
    }
  }

  Future<void> _fetchJob(int id) async {
    setState(() {
      _loadingDetail = id;
      _detail = null;
      _outbox.error = null;
    });
    final res = await NodeScope.of(context).session.api.job(id);
    if (!mounted || _expandedJobId != id) return;
    setState(() {
      _loadingDetail = null;
      _detail = res.data;
      _outbox.error = res.error;
    });
  }

  Future<void> _cancelJob(EmbassyJob job) async {
    final l = context.l10n;
    final ok = await ConfirmDialog.show(
      context,
      title: l.embassyCancelJob,
      message: '${job.tool} · ${job.peer}',
      confirmLabel: l.embassyCancelJob,
      cancelLabel: l.commonCancel,
      isDestructive: true,
    );
    if (!mounted || !ok) return;
    setState(() {
      _cancelling = job.id;
      _jobsNotice = '';
    });
    final result = await NodeScope.of(context).session.api.cancelJob(job.id);
    if (!mounted) return;
    setState(() {
      _cancelling = null;
      _outbox.error = result.error;
      if (result.ok) {
        _jobsNotice = result.data == 'cancelled'
            ? l.embassyJobCancelled
            : l.embassyPendingOnChain;
      }
    });
    if (result.ok) await _loadJobs();
  }

  Widget _more(_JobFeed feed) => SliverToBoxAdapter(
        child: Align(
          alignment: Alignment.centerLeft,
          child: SecondaryButton(
            label: context.l10n.embassyLoadMore,
            onPressed: feed.loading
                ? null
                : () => _loadJobs(more: true, inbox: feed == _inbox),
          ),
        ),
      );
  Future<void> _proposeLink() async {
    final l = context.l10n;
    final peer = _proposePeer.text.trim();
    final scope = parseScopeList(_proposeTools.text);
    setState(() {
      _peerError = isPeerAddress(peer) ? null : l.embassyAddressInvalid;
      _toolsError = scopeIssueText(context, scope);
      _linksError = null;
      _linksNotice = '';
    });
    if (_peerError != null || _toolsError != null) return;
    final editor = _termsKey.currentState;
    if (editor != null && !editor.validate()) return;
    final terms = editor?.terms;
    if (terms != null && peer != _checkedPeer) return;
    setState(() => _proposing = true);
    final res = await NodeScope.of(context)
        .session
        .api
        .createLink(peer: peer, tools: scope.tools, terms: terms);
    if (!mounted) return;
    setState(() {
      _proposing = false;
      _linksError = res.error;
      if (res.ok) {
        _checkedPeer = '';
        _capabilities = null;
        _proposePeer.clear();
        _proposeTools.clear();
        _linksNotice = (res.data?.pending ?? false)
            ? l.embassyPendingOnChain
            : l.embassyLinkSent;
      }
    });
    if (res.ok) await _loadLinks();
  }

  Future<void> _actOnLink(EmbassyLink link, LinkAction action) async {
    final l = context.l10n;
    final api = NodeScope.of(context).session.api;
    final key = '${link.peer}/${link.direction}';

    if (action == LinkAction.reject || action == LinkAction.revoke) {
      final ok = await ConfirmDialog.show(
        context,
        title: action == LinkAction.reject
            ? l.embassyLinkRejectTitle
            : l.embassyLinkRevokeTitle,
        message: action == LinkAction.reject
            ? l.embassyLinkRejectBody(link.peer)
            : l.embassyLinkRevokeBody(link.peer),
        confirmLabel: action == LinkAction.reject
            ? l.embassyLinkReject
            : l.embassyLinkRevoke,
        cancelLabel: l.commonCancel,
        isDestructive: true,
      );
      if (!ok || !mounted) return;
      setState(() {
        _busyLinkKey = key;
        _linksError = null;
        _linksNotice = '';
      });
      final res = action == LinkAction.reject
          ? await api.decideLink(
              peer: link.peer,
              decision: 'reject',
              direction: link.direction,
            )
          : await api.revokeLink(peer: link.peer, direction: link.direction);
      if (!mounted) return;
      setState(() {
        _busyLinkKey = '';
        _linksError = res.error;
        if (res.ok) {
          _linksNotice = (res.data?.pending ?? false)
              ? l.embassyPendingOnChain
              : l.embassyLinkSent;
        }
      });
      if (res.ok) await _loadLinks();
      return;
    }

    final choice = await showAppDialog<
        ({List<String> tools, String kind, LinkTerms? terms})>(
      context: context,
      builder: (_) => NodeLinkScopeDialog(link: link, action: action),
    );
    if (choice == null || !mounted) return;
    final tools = choice.tools;
    setState(() {
      _busyLinkKey = key;
      _linksError = null;
      _linksNotice = '';
    });
    final res = action == LinkAction.attachScope
        ? await api.attachScope(link, choice.kind, tools)
        : action == LinkAction.grant
            ? await api.grantLink(peer: link.peer, tools: tools)
            : await api.decideLink(
                peer: link.peer,
                terms: choice.terms,
                decision: linkDecisionWire(action),
                tools: tools,
                direction: link.direction,
              );
    if (!mounted) return;
    setState(() {
      _busyLinkKey = '';
      _linksError = res.error;
      if (res.ok) {
        _linksNotice = (res.data?.pending ?? false)
            ? l.embassyPendingOnChain
            : l.embassyLinkSent;
      }
    });
    if (res.ok) await _loadLinks();
  }

  Future<void> _submitJob(List<EmbassyLink> sendable) async {
    final l = context.l10n;
    EmbassyLink? link;
    for (final item in sendable) {
      if (item.peer == _selectedPeer) {
        link = item;
        break;
      }
    }
    link ??= sendable.isNotEmpty ? sendable.first : null;
    if (link == null) return;
    final scoped = link.effectiveTools ?? const <String>[];
    final tool = scoped.isNotEmpty
        ? (_selectedTool ?? scoped.first)
        : _manualTool.text.trim();
    final parsed = parseJobArgs(_args.text);
    setState(() {
      _outbox.error = null;
      _jobsNotice = '';
      _jobToolError = isToolRef(tool) ? null : l.embassyToolInvalid;
      _jobArgsError = switch (parsed.issue) {
        null => null,
        ArgsIssue.notJson => l.embassyArgsNotJson,
        ArgsIssue.notObject => l.embassyArgsNotObject,
      };
    });
    if (_jobToolError != null || parsed.args == null) return;
    setState(() => _submittingJob = true);
    final res = await NodeScope.of(context).session.api.createJob(
          peer: link.peer,
          tool: tool,
          args: parsed.args!,
        );
    if (!mounted) return;
    setState(() {
      _submittingJob = false;
      _outbox.error = res.error;
      if (res.ok) {
        _args.clear();
        _jobsNotice = l.embassyJobSubmitted;
      }
    });
    if (res.ok) await _loadJobs();
  }

  Future<void> _decideInboundJob(
    EmbassyJob job, {
    required bool approve,
  }) async {
    if (_decidingJobId != null) return;
    final choice = await showAppDialog<({int reasonCode, String note})>(
      context: context,
      builder: (_) => NodeJobDecisionDialog(job: job, approve: approve),
    );
    if (choice == null || !mounted) return;
    setState(() {
      _decidingJobId = job.id;
      _decisionError = null;
      _inboxNotice = '';
    });
    final done = await runNodeJobDecision(
      context,
      job: job,
      approve: approve,
      reasonCode: choice.reasonCode,
      note: choice.note,
      onError: (e) => _decisionError = e,
    );
    if (!mounted) return;
    setState(() {
      _decidingJobId = null;
      if (done != null) {
        final statusLabel = done.status.isNotEmpty
            ? jobStateLabel(context, done.status)
            : (approve
                ? context.l10n.embassyJobStateAccepted
                : context.l10n.embassyJobStateRejected);
        _inboxNotice = done.status == 'waiting_approval'
            ? context.l10n.embassyPendingOnChain
            : context.l10n.embassyLjDecisionApplied(statusLabel);
      }
    });
    if (done != null || _decisionError?.status == 409) {
      setState(
        () => _inbox.rows =
            _inbox.rows?.where((row) => row.id != job.id).toList(),
      );
      await _loadJobs(inbox: true);
    }
  }

  List<Widget> _buildLinksTab(BuildContext context, bool isOperator) {
    final l = context.l10n;
    final view = _links;
    final list = view?.links;
    final self = view?.self ?? '';

    final controls = Column(
      crossAxisAlignment: CrossAxisAlignment.stretch,
      children: [
        const Gap(AppSpacing.x12),
        if (!isOperator)
          InlineNote(l.embassyLjOperatorOnlyWrite, tone: NoteTone.info),
        if (_linksNotice.isNotEmpty)
          InlineNote(_linksNotice, tone: NoteTone.ok),
        if (_linksError != null) EmbassyErrorNote(_linksError!),
        Align(
          alignment: Alignment.centerLeft,
          child: SecondaryButton(
            label: l.embassyAppRefresh,
            icon: LineIconGlyph.refresh,
            onPressed: _loadLinks,
          ),
        ),
        const Gap(AppSpacing.x12),
        if (list == null && _linksError == null)
          const ModuleStateView(kind: ModuleStateKind.loading, eyebrow: '')
        else if (_linksError == null && list != null && list.isEmpty)
          ModuleStateView(
            kind: ModuleStateKind.empty,
            eyebrow: l.embassyLjTabLinks,
            message: l.embassyLinksEmpty,
            showMark: false,
          ),
      ],
    );
    return [
      SliverToBoxAdapter(child: controls),
      if (list != null && list.isNotEmpty)
        SliverList.builder(
          itemCount: list.length,
          itemBuilder: (_, index) {
            final link = list[index];
            final id = '${link.peer}/${link.direction}';
            return NodeLinkRow(
              key: ValueKey(id),
              link: link,
              actions: isOperator ? linkActions(link, self) : const {},
              busy: _busyLinkKey == id,
              onAction: isOperator ? (a) => _actOnLink(link, a) : null,
            );
          },
        ),
      if (isOperator) SliverToBoxAdapter(child: _proposeSection(context)),
    ];
  }

  Widget _proposeSection(BuildContext context) {
    final l = context.l10n;
    return NodeExpandableSection(
      label: l.embassyProposeTitle,
      child: Column(
        crossAxisAlignment: CrossAxisAlignment.stretch,
        children: [
          EmbassyField(
            controller: _proposePeer,
            label: l.embassyPeerAddressLabel,
            errorText: _peerError,
            enabled: !_proposing,
          ),
          const Gap(AppSpacing.x12),
          ValueListenableBuilder<TextEditingValue>(
            valueListenable: _proposePeer,
            builder: (context, value, _) {
              final peer = value.text.trim();
              final checked = peer.isNotEmpty && peer == _checkedPeer;
              return Column(
                crossAxisAlignment: CrossAxisAlignment.start,
                children: [
                  TextLinkButton(
                    label: embassyText(
                      context,
                      'Paylaşılabilir araçları ve kota desteğini kontrol et',
                      'Check available tools and quota support',
                    ),
                    onPressed: _checking || _proposing ? null : _checkPeer,
                  ),
                  if (checked && _capabilities?['link_scope_v2'] == true) ...[
                    Wrap(
                      spacing: AppSpacing.x8,
                      children: [
                        for (final tool
                            in (_capabilities?['tools'] as List? ?? [])
                                .whereType<String>())
                          ActionChip(
                            label: Text(tool),
                            onPressed: () {
                              final list =
                                  parseScopeList(_proposeTools.text).tools;
                              _proposeTools.text = {...list, tool}.join('\n');
                            },
                          ),
                      ],
                    ),
                    LinkTermsEditor(key: _termsKey),
                  ] else if (checked)
                    InlineNote(
                      embassyText(
                        context,
                        'Koşullu bağlantı desteği doğrulanamadı. Yalnızca araç listesi gönderilebilir.',
                        'Could not verify support for conditions. Only a tool list can be sent.',
                      ),
                    ),
                ],
              );
            },
          ),
          EmbassyScopeField(
            controller: _proposeTools,
            errorText: _toolsError,
            enabled: !_proposing,
          ),
          const Gap(AppSpacing.x12),
          Align(
            alignment: Alignment.centerLeft,
            child: PrimaryButton(
              label: l.embassyPropose,
              isLoading: _proposing,
              onPressed: _proposing ? null : _proposeLink,
            ),
          ),
        ],
      ),
    );
  }

  List<Widget> _buildJobsTab(BuildContext context, bool isOperator) {
    final l = context.l10n;
    final jobs = _outbox.rows;
    final sendable = sendableLinks(_links?.links ?? const <EmbassyLink>[]);
    EmbassyLink? activeLink;
    for (final item in sendable) {
      if (item.peer == _selectedPeer) {
        activeLink = item;
        break;
      }
    }
    activeLink ??= sendable.isNotEmpty ? sendable.first : null;
    final scopedTools = activeLink?.effectiveTools ?? const <String>[];
    final pickedTool = scopedTools.contains(_selectedTool)
        ? _selectedTool
        : (scopedTools.isNotEmpty ? scopedTools.first : null);

    final controls = Column(
      crossAxisAlignment: CrossAxisAlignment.stretch,
      children: [
        const Gap(AppSpacing.x12),
        if (_jobsNotice.isNotEmpty) InlineNote(_jobsNotice, tone: NoteTone.ok),
        if (_outbox.error != null) EmbassyErrorNote(_outbox.error!),
        if (isOperator)
          NodeExpandableSection(
            label: l.embassySendTitle,
            child: _linksError != null
                ? EmbassyErrorNote(_linksError!, onRetry: _loadLinks)
                : _links == null
                    ? const AppSpinner()
                    : sendable.isEmpty
                        ? InlineNote(
                            l.embassyNoSendablePeers,
                            tone: NoteTone.info,
                          )
                        : Column(
                            crossAxisAlignment: CrossAxisAlignment.stretch,
                            children: [
                              EmbassyDropdown<String>(
                                label: l.embassyPeerLabel,
                                value: activeLink?.peer,
                                items: [for (final s in sendable) s.peer],
                                itemLabel: (addr) {
                                  final match = sendable.firstWhere(
                                    (e) => e.peer == addr,
                                    orElse: () => EmbassyLink(peer: addr),
                                  );
                                  return peerLabel(match.peerName, match.peer);
                                },
                                onChanged: (v) => setState(() {
                                  _selectedPeer = v;
                                  _selectedTool = null;
                                }),
                              ),
                              const Gap(AppSpacing.x12),
                              if (scopedTools.isNotEmpty)
                                EmbassyDropdown<String>(
                                  label: l.embassyToolLabel,
                                  value: pickedTool,
                                  items: scopedTools,
                                  itemLabel: (t) => t,
                                  mono: true,
                                  onChanged: (v) =>
                                      setState(() => _selectedTool = v),
                                )
                              else
                                EmbassyField(
                                  controller: _manualTool,
                                  label: l.embassyToolLabel,
                                  errorText: _jobToolError,
                                  enabled: !_submittingJob,
                                ),
                              const Gap(AppSpacing.x12),
                              EmbassyField(
                                controller: _args,
                                label: l.embassyArgsLabel,
                                errorText: _jobArgsError,
                                maxLines: 3,
                                enabled: !_submittingJob,
                              ),
                              const Gap(AppSpacing.x12),
                              Align(
                                alignment: Alignment.centerLeft,
                                child: PrimaryButton(
                                  label: l.embassySendAction,
                                  icon: LineIconGlyph.send,
                                  isLoading: _submittingJob,
                                  onPressed: _submittingJob
                                      ? null
                                      : () => _submitJob(sendable),
                                ),
                              ),
                            ],
                          ),
          )
        else
          InlineNote(l.embassyLjOperatorOnlyWrite, tone: NoteTone.info),
        ModuleSection(
          label: l.embassyHistoryTitle,
          trailing: TextLinkButton(
            label: l.embassyAppRefresh,
            onPressed: _loadJobs,
          ),
          child: jobs == null && _outbox.error == null
              ? const ModuleStateView(
                  kind: ModuleStateKind.loading,
                  eyebrow: '',
                )
              : (_outbox.error == null && jobs != null && jobs.isEmpty)
                  ? ModuleStateView(
                      kind: ModuleStateKind.empty,
                      eyebrow: l.embassyLjTabJobs,
                      message: l.embassyLjNoJobs,
                      showMark: false,
                    )
                  : const SizedBox.shrink(),
        ),
      ],
    );
    return [
      SliverToBoxAdapter(child: controls),
      if (jobs != null && jobs.isNotEmpty)
        SliverList.builder(
          itemCount: jobs.length,
          itemBuilder: (_, index) {
            final j = jobs[index];
            return NodeJobRow(
              key: ValueKey('job-${j.id}'),
              job: _detail?.id == j.id ? _detail! : j,
              expanded: _expandedJobId == j.id,
              loading: _loadingDetail == j.id,
              detailLoaded: _detail?.id == j.id,
              onCancel: isOperator &&
                      _cancelling == null &&
                      _detail?.id == j.id &&
                      _detail!.canCancel
                  ? () => _cancelJob(_detail!)
                  : null,
              onToggle: () {
                setState(() {
                  _expandedJobId = _expandedJobId == j.id ? null : j.id;
                  _detail = null;
                  _loadingDetail = null;
                });
                if (_expandedJobId != null) _fetchJob(j.id);
              },
            );
          },
        ),
      if (_outbox.before != null) _more(_outbox),
    ];
  }

  List<Widget> _buildInboxTab(BuildContext context, bool isOfficer) {
    final l = context.l10n;
    final pending = _inbox.rows;
    final controls = Column(
      crossAxisAlignment: CrossAxisAlignment.stretch,
      children: [
        const Gap(AppSpacing.x12),
        if (!isOfficer)
          InlineNote(l.embassyLjOfficerOnlyDecide, tone: NoteTone.info),
        if (_inboxNotice.isNotEmpty)
          InlineNote(_inboxNotice, tone: NoteTone.ok),
        if (_decisionError != null) EmbassyErrorNote(_decisionError!),
        if (_inbox.legacy && _inbox.before != null)
          InlineNote(l.embassyJobsLegacy),
        if (_inbox.error != null) EmbassyErrorNote(_inbox.error!),
        Align(
          alignment: Alignment.centerLeft,
          child: SecondaryButton(
            label: l.embassyAppRefresh,
            icon: LineIconGlyph.refresh,
            onPressed: () => _loadJobs(inbox: true),
          ),
        ),
        const Gap(AppSpacing.x12),
        if (pending == null && _inbox.error == null)
          const ModuleStateView(kind: ModuleStateKind.loading, eyebrow: '')
        else if (_inbox.error == null &&
            pending != null &&
            pending.isEmpty &&
            _inbox.before == null)
          ModuleStateView(
            kind: ModuleStateKind.empty,
            eyebrow: l.embassyLjTabInbox,
            message: l.embassyInboxEmpty,
            showMark: false,
          ),
      ],
    );
    return [
      SliverToBoxAdapter(child: controls),
      if (pending != null && pending.isNotEmpty)
        SliverList.builder(
          itemCount: pending.length,
          itemBuilder: (_, index) {
            final job = pending[index];
            return NodeJobInboxRow(
              key: ValueKey('inbox-${job.id}'),
              job: job,
              isOfficer: isOfficer,
              busy: _decidingJobId != null,
              onApprove: () => _decideInboundJob(job, approve: true),
              onReject: () => _decideInboundJob(job, approve: false),
            );
          },
        ),
      if (_inbox.before != null) _more(_inbox),
    ];
  }

  final _policyPeer = TextEditingController();
  final _policyTool = TextEditingController();
  String _mode = 'approve';
  bool _writing = false;
  String? _policyNotice;
  List<EmbassyPolicy>? _policies;
  NodeError? _policyError;
  Future<void> _loadPolicies() async {
    final session = NodeScope.of(context).session;
    if (!session.roles.contains(NodeRole.operator)) return;
    final result = await session.api.policies();
    if (mounted) {
      setState(() {
        _policyError = result.error;
        if (result.ok) _policies = result.data;
      });
    }
  }

  Future<void> _writePolicy([EmbassyPolicy? rule]) async {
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
      _policyError = result.error;
    });
    if (result.ok) await _loadPolicies();
  }

  List<Widget> _policySlivers(BuildContext context) {
    final l = context.l10n;
    String label(String mode) =>
        mode == 'deny' ? l.embassyPolicyModeDeny : l.embassyPolicyModeApprove;
    return [
      SliverToBoxAdapter(
        child: ModuleSection(
          label: l.embassyPolicyAddTitle,
          trailing: TextLinkButton(
            label: l.embassyAppRefresh,
            onPressed: _loadPolicies,
          ),
          child: Column(
            crossAxisAlignment: CrossAxisAlignment.stretch,
            children: [
              Text(l.embassyPoliciesBlurb),
              const Gap(AppSpacing.x12),
              EmbassyField(
                controller: _policyPeer,
                label: l.embassyPolicyPeerLabel,
                hint: l.embassyPolicyPeerHint,
                enabled: !_writing,
              ),
              const Gap(AppSpacing.x12),
              EmbassyField(
                controller: _policyTool,
                label: l.embassyPolicyToolLabel,
                hint: l.embassyPolicyToolHint,
                enabled: !_writing,
              ),
              const Gap(AppSpacing.x12),
              EmbassyDropdown<String>(
                label: l.embassyPolicyModeLabel,
                value: _mode,
                items: EmbassyPolicy.modes,
                itemLabel: label,
                onChanged:
                    _writing ? null : (v) => setState(() => _mode = v ?? _mode),
              ),
              if (_policyError != null) EmbassyErrorNote(_policyError!),
              if (_policyNotice != null)
                InlineNote(_policyNotice!, tone: NoteTone.error),
              const Gap(AppSpacing.x12),
              Align(
                alignment: Alignment.centerLeft,
                child: PrimaryButton(
                  label: l.embassyPolicySave,
                  isLoading: _writing,
                  onPressed: _writing ? null : () => _writePolicy(),
                ),
              ),
              if (_policyError == null && _policies?.isEmpty == true)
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
            subtitle: '${rule.peer} · ${label(rule.mode)}',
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
    ];
  }

  @override
  Widget build(BuildContext context) {
    final l = context.l10n;
    final roles = NodeScope.of(context).session.roles;
    final isOperator = roles.contains(NodeRole.operator);
    final isOfficer = roles.contains(NodeRole.officer);

    final activeTab = _tab == 3 && !isOperator ? 2 : _tab;
    final tabSubtitle = switch (activeTab) {
      0 => l.embassyLjSubtitleLinks,
      1 => l.embassyLjSubtitleJobs,
      3 => l.embassyLjSubtitlePolicies,
      _ => l.embassyLjSubtitleInbox,
    };

    return ModulePage(
      slivers: switch (_tab) {
        0 => _buildLinksTab(context, isOperator),
        1 => _buildJobsTab(context, isOperator),
        3 when isOperator => _policySlivers(context),
        _ => _buildInboxTab(context, isOfficer),
      },
      child: Column(
        crossAxisAlignment: CrossAxisAlignment.stretch,
        children: [
          ModulePageHeader(
            eyebrow: l.embassyNodeAppTitle,
            title: l.embassyNodeNavLinksJobs,
            subtitle: tabSubtitle,
          ),
          ValueListenableBuilder<int?>(
            valueListenable: NodeScope.of(context).session.pendingJobCount,
            builder: (context, count, _) => AppTabs(
              revealSelected: true,
              tabs: [
                AppTab(label: l.embassyLjTabLinks),
                AppTab(label: l.embassyLjTabJobs),
                AppTab(
                  label: l.embassyLjTabInbox,
                  countLabel: pendingJobLabel(count),
                ),
                if (isOperator) AppTab(label: l.embassyTabPolicies),
              ],
              selected: activeTab,
              onChanged: (i) {
                setState(() => _tab = i);
                _loadActiveJobs();
                context.selectNodeTab(
                  '/links-jobs',
                  const ['', 'jobs', 'inbox', 'policies'][i],
                );
                if (i == 3) _loadPolicies();
              },
            ),
          ),
        ],
      ),
    );
  }
}
