import 'dart:convert';

import 'package:agent_tale_core/agent_tale_core.dart';
import 'package:flutter/material.dart';

import '../../../model/embassy_models.dart';
import '../../../model/node/node_fed_models.dart';
import '../../../model/node/node_models.dart';
import '../../../model/node/node_ops_models.dart';
import '../../../service/node/node_api.dart';
import '../../../service/node/node_api_approvals.dart';
import '../../../service/node/node_api_delivery.dart';
import '../../../service/node/node_api_devices.dart';
import '../../../service/node/node_api_fed.dart';
import '../../../service/node/node_api_links_jobs.dart';
import '../../../service/node/node_api_officers.dart';
import '../../../service/node/node_api_ops.dart';
import '../../../service/node/node_api_runs.dart';
import '../../../service/node/node_api_settings.dart';
import 'node_agreement_widgets.dart';
import 'node_approval_widgets.dart';
import 'node_delivery_widgets.dart';
import 'node_design.dart';
import 'node_devices_widgets.dart';
import 'node_link_terms.dart';
import 'node_links_jobs_widgets.dart';
import 'node_officers_widgets.dart';
import 'node_registry_settings.dart';
import 'node_scope.dart';
import 'node_settings_widgets.dart';
import 'sign_summary_sheet.dart';

const nodeActionLabels = {
  'exportAudit': ('Denetimi dışa aktar', 'Export Audit'),
  'download': ('Raporu indir', 'Download'),
  'pairPeer': ('Kurumla eşleş', 'Pair Peer'),
  'confirmPeer': ('Eşleşme kararı', 'Confirm Peer'),
  'revokePeer': ('Eşleşmeyi kaldır', 'Revoke Peer'),
  'saveTemplate': ('Şablonu yayınla', 'Save Template'),
  'editTemplate': ('Şablon taslağını işle', 'Edit Template'),
  'archiveTemplate': ('Şablonu arşivle', 'Archive template'),
  'restoreTemplate': ('Şablonu geri yükle', 'Restore template'),
  'proposeAgreement': ('Anlaşma öner', 'Propose Agreement'),
  'decideAgreement': ('Anlaşma kararı', 'Decide Agreement'),
  'agreementLore': ('Anlaşmanın Lore iznini değiştir', 'Agreement Lore'),
  'bindAgent': ('Ajan bağla', 'Bind Agent'),
  'trigger': ('Atamayı çalıştır', 'Trigger'),
  'decideReport': ('Rapor kararı', 'Decide Report'),
  'retryDelivery': ('Teslimatı yeniden dene', 'Retry Delivery'),
  'dispute': ('Rapora itiraz et', 'Dispute'),
  'addLore': ('Raporu Lore’a ekle', 'Add Lore'),
  'removeLore': ('Raporu Lore’dan kaldır', 'Remove Lore'),
  'createLink': ('Bağlantı öner', 'Create Link'),
  'decideLink': ('Bağlantı kararı', 'Decide Link'),
  'grantLink': ('Araç izni ver', 'Grant Link'),
  'revokeLink': ('Bağlantıyı kaldır', 'Revoke Link'),
  'attachScope': ('Kapsam bağla', 'Attach Scope'),
  'createJob': ('Uzak iş oluştur', 'Create Job'),
  'cancelJob': ('İşi iptal et', 'Cancel Job'),
  'decideJob': ('İş kararı', 'Decide Job'),
  'savePolicy': ('Politikayı kaydet', 'Save Policy'),
  'deletePolicy': ('Politikayı sil', 'Delete Policy'),
  'discover': ('Servis keşfet', 'Discover'),
  'importSpec': ('OpenAPI önizle', 'Import Spec'),
  'confirmImport': ('İçe aktarmayı onayla', 'Confirm Import'),
  'approveResync': ('Değişiklikleri uygula', 'Approve Resync'),
  'resyncService': ('Servisi eşitle', 'Resync service'),
  'serviceAuth': (
    'Servis kimlik doğrulamasını değiştir',
    'Change service authentication'
  ),
  'updateTool': ('Aracı güncelle', 'Update Tool'),
  'testTool': ('Aracı test et', 'Test Tool'),
  'updateSettings': ('Ayarları güncelle', 'Update Settings'),
  'testModel': ('Model bağlantısını sına', 'Test Model'),
  'changeOfficer': ('Yetkili rolünü değiştir', 'Change Officer'),
  'cancelOfficer': ('Yetkili önerisini iptal et', 'Cancel Officer'),
  'freeze': ('Düğümü dondur', 'Freeze'),
  'updateNode': ('Düğüm kaydını güncelle', 'Update Node'),
  'rotateKey': ('Anahtarı yenile', 'Rotate Key'),
  'deregister': ('Düğüm kaydını sil', 'Deregister'),
  'pairDevice': ('Cihaz eşleştir', 'Pair Device'),
  'revokeDevice': ('Cihazı kaldır', 'Revoke Device'),
  'testPush': ('Test bildirimi gönder', 'Test Push'),
};

class NodeChatAction {
  const NodeChatAction(this.name, this.args);
  final String name;
  final Map<String, dynamic> args;
  String title(BuildContext context) {
    final labels = nodeActionLabels[name]!;
    return embassyText(context, labels.$1, labels.$2);
  }

  Map<String, dynamic> toJson() => {'name': name, 'args': args};
}

T _require<T>(NodeResult<T> r) {
  if (!r.ok) throw r.error!;
  return r.data as T;
}

// Only the review button calls this dispatcher. Neither an assistant message
// nor a model-supplied URL can select an HTTP endpoint.
Future<String> executeNodeAction(
  BuildContext context,
  NodeChatAction action,
) async {
  final s = NodeScope.of(context).session;
  final api = s.api;
  final wallet = s.address;
  final generation = s.chatGeneration;
  void check() {
    if (!context.mounted ||
        !s.signedIn ||
        wallet != s.address ||
        generation != s.chatGeneration) {
      throw const NodeError(status: 401, code: 'SESSION_CHANGED');
    }
  }

  check();
  final a = action.args;
  String str(String k) => a[k] as String? ?? '';
  List<String> list(String k) => (a[k] as List? ?? const []).cast<String>();
  final id = str('id'), peer = str('peer'), decision = str('decision');
  final tools = list('tools');
  final reason = str('reason');
  final terms = LinkTerms.parse(a['terms']);
  if (a['terms'] != null &&
      (terms == null || terms.expired || terms.callsPerHour <= 0)) {
    throw const FormatException();
  }
  final cancelled = NodeError(
    status: 0,
    code: 'SIGN_CANCELLED',
    message: embassyText(context, 'İptal edildi', 'Cancelled'),
  );
  final pending =
      embassyText(context, 'Onay bekliyor', 'Awaiting confirmation');
  void fail(NodeError e) => throw e;
  String link(NodeResult<EmbassyLinkOpResult> r) {
    final data = _require(r);
    return [if (data.pending) pending, data.txHash].join(' ');
  }

  switch (action.name) {
    case 'pairPeer':
      _require(await api.pairPeer(str('wallet'), endpoint: str('endpoint')));
      return pending;
    case 'confirmPeer':
      _require(
        await api.confirmPeer(str('wallet'), accept: a['accept'] as bool),
      );
      break;
    case 'revokePeer':
      _require(await api.revokePeer(str('wallet')));
      break;
    case 'saveTemplate':
      return _require(await api.saveTemplate(a)).templateHash;
    case 'editTemplate':
      return jsonEncode(_require(await api.templateWorkspace(a)));
    case 'archiveTemplate':
    case 'restoreTemplate':
      _require(
        await api.templateWorkspace({
          ...a,
          'operation':
              action.name == 'archiveTemplate' ? 'archived' : 'restore',
        }),
      );
      break;
    case 'createLink':
      return link(await api.createLink(peer: peer, tools: tools, terms: terms));
    case 'decideLink':
      return link(
        await api.decideLink(
          peer: peer,
          decision: decision,
          terms: terms,
          tools: tools,
          direction: str('direction'),
        ),
      );
    case 'grantLink':
      return link(await api.grantLink(peer: peer, tools: tools));
    case 'revokeLink':
      return link(
        await api.revokeLink(peer: peer, direction: str('direction')),
      );
    case 'attachScope':
      return link(
        await api.attachScope(
          EmbassyLink(peer: peer, direction: str('direction')),
          str('kind'),
          tools,
        ),
      );
    case 'createJob':
      final job = _require(
        await api.createJob(
          peer: peer,
          tool: str('tool'),
          args: NodeApi.map(a['args'] ?? {}),
        ),
      );
      return '${job.jobId} · ${job.status}';
    case 'cancelJob':
      return _require(await api.cancelJob(int.parse(id)));
    case 'savePolicy':
      if (!_require(await api.putPolicy(peer, str('tool'), str('mode')))) {
        throw const FormatException();
      }
      break;
    case 'deletePolicy':
      if (!_require(await api.deletePolicy(int.parse(id)))) {
        throw const FormatException();
      }
      break;
    case 'retryDelivery':
      return _require(await api.retryOutbox(id));
    case 'addLore':
      _require(await api.addInboundLore(id));
      break;
    case 'removeLore':
      _require(await api.removeInboundLore(id));
      break;
    case 'agreementLore':
      _require(await api.setAgreementLore(id, enabled: a['enabled'] as bool));
      break;
    case 'bindAgent':
      final bound = _require(
        await api.bindAgent(
          id,
          allowList: tools,
          maxTurns: a['maxTurns'] as int? ?? 5,
          cron: str('cron'),
          title: str('title'),
        ),
      );
      final result = _require(
        await api.dryRunVerdict(bound, keepGoing: () => context.mounted),
      );
      if (result.dryRun?.failed == true) {
        throw const NodeError(status: 422, code: 'DRY_RUN_FAILED');
      }
      return '#${result.assignmentId} · ${result.dryRun?.state ?? ''}';
    case 'trigger':
      final started = await api.triggerAssignment(
        int.parse(id),
        dryRun: a['dryRun'] == true,
      );
      if (!started.ok) throw started.error!;
      final dry = started.data;
      if (dry == null) return pending;
      final result = _require(
        await api.dryRunVerdict(dry, keepGoing: () => context.mounted),
      );
      if (result.dryRun?.failed == true) {
        throw const NodeError(status: 422, code: 'DRY_RUN_FAILED');
      }
      return result.dryRun?.state ?? pending;
    case 'download':
      final dl = _require(await api.downloadInbound(id));
      check();
      downloadTextFile(dl.suggestedFilename, dl.formattedText, dl.mimeType);
      return dl.suggestedFilename;
    case 'exportAudit':
      final file = _require(
        await api.exportAudit(
          format: a['format'] as String? ?? 'jsonl',
          type: str('type'),
          actor: str('actor'),
          agreement: str('agreement'),
          from: str('from'),
          to: str('to'),
        ),
      );
      check();
      downloadTextFile(
        file.suggestedFilename,
        file.downloadText,
        file.mimeType,
      );
      return file.suggestedFilename;
    case 'decideJob':
      final job = _require(await api.job(int.parse(id)));
      if (!context.mounted) throw cancelled;
      check();
      if (await runNodeJobDecision(
            context,
            job: job,
            approve: a['approve'] as bool,
            reasonCode: a['reasonCode'] as int? ?? 0,
            note: str('note'),
            onError: fail,
          ) ==
          null) {
        throw cancelled;
      }
      break;
    case 'dispute':
      final report = _require(await api.inboundReport(id));
      if (!context.mounted) throw cancelled;
      check();
      if (await runNodeManualDispute(
            context,
            report: report,
            reason: reason,
            onError: fail,
          ) ==
          null) {
        throw cancelled;
      }
      break;
    case 'decideReport':
      final report = _require(await api.approval(id));
      if (!context.mounted) throw cancelled;
      check();
      if (!report.pendingApproval) {
        throw const NodeError(status: 409, code: 'NOT_PENDING');
      }
      if (await runNodeApprovalDecision(
            context,
            report: report,
            decision: decision == 'reject_rerun' ? 'reject' : decision,
            rerun: decision == 'reject_rerun',
            reason: reason,
            onError: fail,
          ) ==
          null) {
        throw cancelled;
      }
      break;
    case 'decideAgreement':
      final agreement = _require(await api.agreement(id));
      if (!context.mounted) throw cancelled;
      check();
      final allowed = switch (decision) {
        'accept' => agreement.canAccept,
        'reject' => agreement.canReject,
        'change_request' => agreement.canChangeRequest,
        'withdraw' => agreement.canWithdraw,
        'request_cancellation' => agreement.canRequestCancel,
        _ => false
      };
      if (!allowed) throw const NodeError(status: 409, code: 'AGREEMENT_STATE');
      final result = await runNodeDecision(
        context,
        agreement: agreement,
        decision: decision,
        reason: reason,
        change: a['change'] as Map<String, dynamic>?,
        onError: fail,
      );
      if (result == null) throw cancelled;
      return result.effectiveStatus;
    case 'proposeAgreement':
      final templateHash = str('templateHash');
      final templates = _require(await api.templates());
      check();
      if (!templates
          .any((t) => t.templateHash == templateHash && t.hashVerified)) {
        throw const NodeError(status: 409, code: 'TEMPLATE_MISMATCH');
      }
      final request = NodeDraftRequest(
        provider: str('provider'),
        templateHash: templateHash,
        validUntil: a['validUntil'] as int,
        maxRuns: a['maxRuns'] as int,
        schedule: str('schedule'),
        conditions: NodeConditions.fromJson({
          ...const NodeConditions().toJson(),
          ...NodeApi.map(a['conditions'] ?? {}),
        }),
      );
      final d = _require(await api.draftAgreement(request));
      if (!context.mounted) throw cancelled;
      check();
      final checks = checkDraft(d, request);
      if (checks.isEmpty || !checks.every((c) => c.ok) || d.typedData == null) {
        throw const NodeError(status: 409, code: 'DIGEST_MISMATCH');
      }
      final l = context.l10n;
      final sig = await signNodeTypedData(
        context,
        data: d.typedData!,
        wallet: s.wallet,
        signer: wallet,
        what: l.embassyProposeModalTitle,
        summary: [
          (l.embassyAgrSignProvider, request.provider),
          (l.embassyAgrTemplate, templateHash),
          (l.embassyAgrSignMaxRuns, '${request.maxRuns}'),
          (
            l.embassyAgrSignValidUntil,
            DateTime.fromMillisecondsSinceEpoch(
              request.validUntil * 1000,
              isUtc: true,
            ).toIso8601String()
          ),
        ],
      );
      if (sig == null) throw cancelled;
      check();
      return _require(await api.proposeAgreement(request, d, sig)).id;
    case 'discover':
      final found = _require(
        await api.discoverServices(
          cidrs: list('cidrs'),
          useDocker: a['useDocker'] == true,
        ),
      );
      return found
          .map((x) => '${x.title} · ${x.baseUri} · ${x.specUrl}')
          .join('\n');
    case 'importSpec':
      final preview = _require(
        await api.importSpec(
          specUrl: str('specUrl'),
          spec: str('spec'),
          baseUri: str('baseUri'),
          serviceId: str('serviceId'),
        ),
      );
      return jsonEncode({
        'previewId': preview.previewId,
        'serviceId': preview.serviceId,
        'diffId': preview.pending?.id,
        'classes': {
          for (final op in preview.operations) op.name: op.suggestedClass,
        },
        'warnings': preview.warnings,
        'skipped': preview.skipped,
      });
    case 'confirmImport':
      _require(
        await api.confirmImport(
          previewId: str('previewId'),
          operations: list('operations'),
          classes: Map<String, String>.from(a['classes'] as Map),
        ),
      );
      break;
    case 'resyncService':
      final result = _require(await api.resyncNodeService(id));
      return jsonEncode({
        'serviceId': id,
        'diffId': NodePendingDiff.fromJson(result['pending'])?.id,
      });
    case 'serviceAuth':
      final kind = str('kind');
      var value = '';
      if (kind != 'none') {
        final entered = await showNodeModalDialog<String>(
          context,
          title: '${action.title(context)} · $id',
          builder: (inner) => Column(
            crossAxisAlignment: CrossAxisAlignment.stretch,
            children: [
              AppTextField(
                label: kind == 'basic' ? 'user:password' : kind,
                obscureText: true,
                onChanged: (v) => value = v,
              ),
              const Gap(AppSpacing.x12),
              PrimaryButton(
                label: embassyText(
                  inner,
                  'Doğrudan düğüme gönder',
                  'Send directly to node',
                ),
                onPressed: () => Navigator.pop(inner, value),
              ),
            ],
          ),
        );
        if (entered == null || entered.isEmpty) throw cancelled;
        check();
        value = entered;
      }
      _require(await api.setNodeServiceAuth(id, kind, str('header'), value));
      break;
    case 'approveResync':
      _require(
        await api.approveResync(
          NodePendingDiff(id: str('diffId'), service: str('serviceId')),
        ),
      );
      break;
    case 'updateTool':
      _require(
        await api.updateTool(
          id,
          dataClass: a['dataClass'] as String?,
          agentEnabled: a['agentEnabled'] as bool?,
        ),
      );
      break;
    case 'testTool':
      final catalog = _require(await api.tools());
      final tool = catalog.tools.firstWhere((t) => t.id == id);
      if (!context.mounted) throw cancelled;
      check();
      if (tool.confidential &&
          await ConfirmDialog.show(
                context,
                title: action.title(context),
                message: 'Confidential · ${tool.name}',
                confirmLabel: action.title(context),
              ) !=
              true) {
        throw cancelled;
      }
      check();
      final result = _require(
        await api.testTool(
          id,
          NodeApi.map(a['args'] ?? {}),
          confirmConfidential: tool.confidential,
        ),
      );
      if (!result.ok) {
        throw NodeError(
          status: result.status,
          code: 'TEST_FAILED',
          message: result.error,
        );
      }
      return '${result.status} · ${result.latencyMs} ms';
    case 'testModel':
      final result = _require(
        await api.testLlmConnection(
          provider: str('provider'),
          baseUrl: str('baseUrl'),
          model: str('model'),
          cloudEnabled: a['cloudEnabled'] as bool?,
        ),
      );
      if (!result.ok) {
        throw NodeError(
          status: result.httpStatus,
          code: result.code,
          message: result.status,
        );
      }
      return '${result.model} · ${result.latencyMs} ms';
    case 'updateSettings':
      if (a['cloudEnabled'] == true &&
          !await showCloudLlmDoubleConfirmDialog(context)) {
        throw cancelled;
      }
      check();
      _require(
        await api.updateSettings(
          provider: str('provider'),
          baseUrl: str('baseUrl'),
          model: str('model'),
          cloudEnabled: a['cloudEnabled'] as bool?,
          defaultDataClass: str('defaultDataClass'),
          pushEnabled: a['pushEnabled'] as bool?,
          cidrs: a.containsKey('cidrs') ? list('cidrs') : null,
        ),
      );
      break;
    case 'pairDevice':
      await NodePairDeviceDialog.show(context, api: api);
      return pending;
    case 'revokeDevice':
      _require(await api.revokeDevice(id));
      break;
    case 'testPush':
      _require(await api.sendTestPush(id));
      break;
    case 'updateNode':
      return _require(await api.registryWrite('update', a));
    case 'rotateKey':
      final compromised = await reviewNodeRotation(context);
      if (compromised == null) throw cancelled;
      check();
      return _require(
        await api.registryWrite('rotate-key', {'compromised': compromised}),
      );
    case 'deregister':
      final identity = _require(await api.nodeIdentity());
      if (!context.mounted) throw cancelled;
      check();
      final confirm =
          await reviewNodeDeregistration(context, identity.operatorAddr);
      if (confirm == null) throw cancelled;
      check();
      return _require(
        await api.registryWrite('deregister', {'confirm': confirm}),
      );
    case 'cancelOfficer':
      _require(
        await api.cancelOfficerProposal(
          officer: str('officer'),
          active: a['active'] as bool,
        ),
      );
      break;
    case 'freeze':
    case 'changeOfficer':
      final freeze = action.name == 'freeze';
      final officer = str('officer');
      final active = a['active'] == true;
      if (freeze && !await showEmergencyFreezeConfirmDialog(context)) {
        throw cancelled;
      }
      check();
      final data = _require(
        freeze
            ? await api.requestFreezeChallenge()
            : await api.proposeOfficerChange(officer: officer, active: active),
      );
      if (!s.has(NodeRole.owner)) return pending;
      final td = data.typedData;
      if (td == null || !context.mounted) throw const FormatException();
      check();
      final l = context.l10n;
      final sig = await signNodeTypedData(
        context,
        data: td,
        wallet: s.wallet,
        signer: wallet,
        who: wallet ?? '',
        node: s.nodeAddress ?? '',
        what: freeze
            ? l.embassySignActionFreezeNode
            : active
                ? l.embassySignActionAddOfficer(officer)
                : l.embassySignActionRemoveOfficer(officer),
      );
      if (sig == null) throw cancelled;
      check();
      final deadline = '${td.message['deadline']}';
      _require(
        freeze
            ? await api.submitFreezeNode(deadline: deadline, ownerSig: sig)
            : await api.submitOfficerChange(
                officer: officer,
                active: active,
                deadline: deadline,
                ownerSig: sig,
              ),
      );
      break;
    default:
      throw const FormatException();
  }
  return '';
}
