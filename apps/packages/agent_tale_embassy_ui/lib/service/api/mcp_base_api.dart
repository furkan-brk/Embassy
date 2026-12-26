// lib/service/api/mcp_base_api.dart — ApiService domain surface for MCP
// Bases ("elçilik" registry). Part of api_service.dart so the shared
// cache/token plumbing in _ApiBase is accessible. Covers list, create,
// delete, the /check liveness probe, assignments, reports, the server-side
// tool proxy and the /case-runs cross-base comparison surface.

import 'dart:async';
import 'dart:convert';

import 'package:agent_tale_core/agent_tale_core.dart';

import '../../model/base_assignment_model.dart';
import '../../model/base_report_model.dart';
import '../../model/case_run_model.dart';
import '../../model/mcp_base_model.dart';
import '../../model/mcp_call_result_model.dart';
import '../../model/mcp_tool_model.dart';

Future<T> _mock<T>(ApiService api, Invocation inv) =>
    ((api as dynamic).noSuchMethod(inv) as Future<T>?) ?? Completer<T>().future;

extension McpBaseApi on ApiService {
  static const String _basesUrl = '${ApiConstants.apiV1}/mcp-bases';

  /// GET /mcp-bases → the wallet's registered bases. JWT required.
  /// Returns null on error (so the screen can show ErrorState instead of
  /// silently rendering an empty list).
  Future<List<McpBaseModel>?> listMcpBases() async {
    if (isMock) {
      return _mock(this, Invocation.method(#listMcpBases, []));
    }
    try {
      final res = await httpClient
          .get(Uri.parse(_basesUrl), headers: authHeaders)
          .timeout(const Duration(seconds: 10));
      if (res.statusCode == 200) {
        return McpBaseModel.listFromJson(
          jsonDecode(res.body) as Map<String, dynamic>,
        );
      }
      SnackBarService.log('listMcpBases: HTTP ${res.statusCode}');
    } catch (e) {
      SnackBarService.log('listMcpBases: $e');
    }
    return null;
  }

  /// POST /mcp-bases → registers a new base. [authHeader]/[authToken] are an
  /// optional credential the platform presents when calling the base
  /// (encrypted at rest server-side); [baseUrl] is the plain-HTTP OpenAPI
  /// fallback. Returns the created base or null on error.
  Future<McpBaseModel?> createMcpBase({
    required String name,
    required String mcpUrl,
    String authHeader = '',
    String authToken = '',
    String baseUrl = '',
  }) async {
    if (isMock) {
      return _mock(
        this,
        Invocation.method(#createMcpBase, [], {
          #name: name,
          #mcpUrl: mcpUrl,
          #authHeader: authHeader,
          #authToken: authToken,
          #baseUrl: baseUrl,
        }),
      );
    }
    try {
      final res = await httpClient
          .post(
            Uri.parse(_basesUrl),
            headers: authHeaders,
            body: jsonEncode({
              'name': name,
              'mcp_url': mcpUrl,
              if (authHeader.isNotEmpty) 'auth_header': authHeader,
              if (authToken.isNotEmpty) 'auth_token': authToken,
              if (baseUrl.isNotEmpty) 'base_url': baseUrl,
            }),
          )
          .timeout(const Duration(seconds: 10));
      if (res.statusCode == 201 || res.statusCode == 200) {
        return McpBaseModel.fromJson(
          jsonDecode(res.body) as Map<String, dynamic>,
        );
      }
      SnackBarService.log(
        'createMcpBase: HTTP ${res.statusCode}',
        detail: res.body,
      );
    } catch (e) {
      SnackBarService.log('createMcpBase: $e');
    }
    return null;
  }

  /// PUT /mcp-bases/:id → updates an owned base. Server-side: an EMPTY
  /// auth_token keeps the stored encrypted token unchanged (only a non-empty
  /// value re-encrypts). name+mcp_url are required by the backend binding.
  Future<McpBaseModel?> updateMcpBase(
    int id, {
    required String name,
    required String mcpUrl,
    String authHeader = '',
    String authToken = '',
    String baseUrl = '',
  }) async {
    if (isMock) {
      return _mock(
        this,
        Invocation.method(#updateMcpBase, [
          id,
        ], {
          #name: name,
          #mcpUrl: mcpUrl,
          #authHeader: authHeader,
          #authToken: authToken,
          #baseUrl: baseUrl,
        }),
      );
    }
    try {
      final res = await httpClient
          .put(
            Uri.parse('$_basesUrl/$id'),
            headers: authHeaders,
            body: jsonEncode({
              'name': name,
              'mcp_url': mcpUrl,
              'auth_header': authHeader,
              if (authToken.isNotEmpty) 'auth_token': authToken,
              'base_url': baseUrl,
            }),
          )
          .timeout(const Duration(seconds: 10));
      if (res.statusCode == 200) {
        return McpBaseModel.fromJson(
          jsonDecode(res.body) as Map<String, dynamic>,
        );
      }
      SnackBarService.log(
        'updateMcpBase: HTTP ${res.statusCode}',
        detail: res.body,
      );
    } catch (e) {
      SnackBarService.log('updateMcpBase: $e');
    }
    return null;
  }

  /// DELETE /mcp-bases/:id → true on success.
  Future<bool> deleteMcpBase(int id) async {
    if (isMock) {
      return _mock(this, Invocation.method(#deleteMcpBase, [id]));
    }
    try {
      final res = await httpClient
          .delete(Uri.parse('$_basesUrl/$id'), headers: authHeaders)
          .timeout(const Duration(seconds: 10));
      if (res.statusCode == 200 || res.statusCode == 204) return true;
      SnackBarService.log('deleteMcpBase: HTTP ${res.statusCode}');
    } catch (e) {
      SnackBarService.log('deleteMcpBase: $e');
    }
    return false;
  }

  /// POST /mcp-bases/:id/check → liveness probe; returns the refreshed base
  /// (BaseDetail embeds McpBase, so the same parser applies) or null.
  Future<McpBaseModel?> checkMcpBase(int id) async {
    if (isMock) {
      return _mock(this, Invocation.method(#checkMcpBase, [id]));
    }
    try {
      final res = await httpClient
          .post(Uri.parse('$_basesUrl/$id/check'), headers: authHeaders)
          .timeout(const Duration(seconds: 20));
      if (res.statusCode == 200) {
        return McpBaseModel.fromJson(
          jsonDecode(res.body) as Map<String, dynamic>,
        );
      }
      SnackBarService.log(
        'checkMcpBase: HTTP ${res.statusCode}',
        detail: res.body,
      );
    } catch (e) {
      SnackBarService.log('checkMcpBase: $e');
    }
    return null;
  }

  // ---------------------------------------------------------------------
  // Assignments — agents bound to a base, pulled by the operator's runner.
  // ---------------------------------------------------------------------

  /// GET /mcp-bases/:id/assignments → null on error.
  Future<List<BaseAssignmentModel>?> listBaseAssignments(int baseId) async {
    if (isMock) {
      return _mock(this, Invocation.method(#listBaseAssignments, [baseId]));
    }
    try {
      final res = await httpClient
          .get(
            Uri.parse('$_basesUrl/$baseId/assignments'),
            headers: authHeaders,
          )
          .timeout(const Duration(seconds: 10));
      if (res.statusCode == 200) {
        return BaseAssignmentModel.listFromJson(
          jsonDecode(res.body) as Map<String, dynamic>,
        );
      }
      SnackBarService.log('listBaseAssignments: HTTP ${res.statusCode}');
    } catch (e) {
      SnackBarService.log('listBaseAssignments: $e');
    }
    return null;
  }

  /// The backend answers a rejected write with `{"error": "..."}`
  /// (see services/mcpbase-service/mcpbase/handler.go `writeErr`). An invalid
  /// cron `schedule` lands here as a 400, and the message is specific enough to
  /// show the operator verbatim — so pull it out instead of swallowing it.
  static String? _errorMessage(String body) {
    try {
      final decoded = jsonDecode(body);
      if (decoded is Map<String, dynamic>) {
        final msg = decoded['error'];
        if (msg is String && msg.isNotEmpty) return msg;
      }
    } catch (_) {
      // Non-JSON body (proxy/gateway error page) — fall back to the caller's
      // generic message.
    }
    return null;
  }

  /// POST /mcp-bases/:id/assignments → binds an owned agent to the base.
  /// `error` carries the backend's rejection message when `model` is null; both
  /// null means a transport failure the caller should report generically.
  Future<({BaseAssignmentModel? model, String? error})> createBaseAssignment(
    int baseId,
    int agentId, {
    int? maxTurns,
    String? schedule,
  }) async {
    if (isMock) {
      return _mock(
        this,
        Invocation.method(#createBaseAssignment, [
          baseId,
          agentId,
        ], {
          #maxTurns: maxTurns,
          #schedule: schedule,
        }),
      );
    }
    try {
      final res = await httpClient
          .post(
            Uri.parse('$_basesUrl/$baseId/assignments'),
            headers: authHeaders,
            body: jsonEncode({
              'agent_id': agentId,
              if (maxTurns != null) 'max_turns': maxTurns,
              if (schedule != null && schedule.isNotEmpty) 'schedule': schedule,
            }),
          )
          .timeout(const Duration(seconds: 10));
      if (res.statusCode == 201 || res.statusCode == 200) {
        return (
          model: BaseAssignmentModel.fromJson(
            jsonDecode(res.body) as Map<String, dynamic>,
          ),
          error: null,
        );
      }
      SnackBarService.log(
        'createBaseAssignment: HTTP ${res.statusCode}',
        detail: res.body,
      );
      return (model: null, error: _errorMessage(res.body));
    } catch (e) {
      SnackBarService.log('createBaseAssignment: $e');
    }
    return (model: null, error: null);
  }

  /// PUT /mcp-bases/:id/assignments/:aid. [resyncPrompt] re-pulls the agent's
  /// current prompt into the assignment (bumping prompt_version server-side).
  /// An empty [schedule] clears it back to manual-trigger-only; null leaves the
  /// stored value untouched. Same result shape as [createBaseAssignment].
  Future<({BaseAssignmentModel? model, String? error})> updateBaseAssignment(
    int baseId,
    int assignmentId, {
    bool? enabled,
    int? maxTurns,
    String? schedule,
    bool resyncPrompt = false,
  }) async {
    if (isMock) {
      return _mock(
        this,
        Invocation.method(#updateBaseAssignment, [
          baseId,
          assignmentId,
        ], {
          #enabled: enabled,
          #maxTurns: maxTurns,
          #schedule: schedule,
          #resyncPrompt: resyncPrompt,
        }),
      );
    }
    try {
      final res = await httpClient
          .put(
            Uri.parse('$_basesUrl/$baseId/assignments/$assignmentId'),
            headers: authHeaders,
            body: jsonEncode({
              if (enabled != null) 'enabled': enabled,
              if (maxTurns != null) 'max_turns': maxTurns,
              if (schedule != null) 'schedule': schedule,
              'resync_prompt': resyncPrompt,
            }),
          )
          .timeout(const Duration(seconds: 10));
      if (res.statusCode == 200) {
        return (
          model: BaseAssignmentModel.fromJson(
            jsonDecode(res.body) as Map<String, dynamic>,
          ),
          error: null,
        );
      }
      SnackBarService.log(
        'updateBaseAssignment: HTTP ${res.statusCode}',
        detail: res.body,
      );
      return (model: null, error: _errorMessage(res.body));
    } catch (e) {
      SnackBarService.log('updateBaseAssignment: $e');
    }
    return (model: null, error: null);
  }

  /// DELETE /mcp-bases/:id/assignments/:aid → true on success.
  Future<bool> deleteBaseAssignment(int baseId, int assignmentId) async {
    if (isMock) {
      return _mock(
        this,
        Invocation.method(#deleteBaseAssignment, [baseId, assignmentId]),
      );
    }
    try {
      final res = await httpClient
          .delete(
            Uri.parse('$_basesUrl/$baseId/assignments/$assignmentId'),
            headers: authHeaders,
          )
          .timeout(const Duration(seconds: 10));
      if (res.statusCode == 200 || res.statusCode == 204) return true;
      SnackBarService.log('deleteBaseAssignment: HTTP ${res.statusCode}');
    } catch (e) {
      SnackBarService.log('deleteBaseAssignment: $e');
    }
    return false;
  }

  // ---------------------------------------------------------------------
  // Reports — READ-ONLY. Approval happens in the operator's TUI, never here.
  // ---------------------------------------------------------------------

  /// GET /mcp-bases/:id/reports → rows without output_json/tool_calls, plus
  /// the unpaged total. [status] is '', 'success' or 'failed'.
  Future<({List<BaseReportModel> reports, int total})?> listBaseReports(
    int baseId, {
    String? status,
    int limit = 50,
    int offset = 0,
  }) async {
    if (isMock) {
      return _mock(
        this,
        Invocation.method(#listBaseReports, [
          baseId,
        ], {
          #status: status,
          #limit: limit,
          #offset: offset,
        }),
      );
    }
    try {
      final uri = Uri.parse('$_basesUrl/$baseId/reports').replace(
        queryParameters: {
          if (status != null && status.isNotEmpty) 'status': status,
          'limit': '$limit',
          'offset': '$offset',
        },
      );
      final res = await httpClient
          .get(uri, headers: authHeaders)
          .timeout(const Duration(seconds: 10));
      if (res.statusCode == 200) {
        return BaseReportModel.listFromJson(
          jsonDecode(res.body) as Map<String, dynamic>,
        );
      }
      SnackBarService.log('listBaseReports: HTTP ${res.statusCode}');
    } catch (e) {
      SnackBarService.log('listBaseReports: $e');
    }
    return null;
  }

  /// GET /mcp-bases/:id/reports/:reportId → the full report with tool_calls
  /// expanded into a real array.
  Future<BaseReportModel?> getBaseReport(int baseId, int reportId) async {
    if (isMock) {
      return _mock(this, Invocation.method(#getBaseReport, [baseId, reportId]));
    }
    try {
      final res = await httpClient
          .get(
            Uri.parse('$_basesUrl/$baseId/reports/$reportId'),
            headers: authHeaders,
          )
          .timeout(const Duration(seconds: 10));
      if (res.statusCode == 200) {
        return BaseReportModel.fromJson(
          jsonDecode(res.body) as Map<String, dynamic>,
        );
      }
      SnackBarService.log('getBaseReport: HTTP ${res.statusCode}');
    } catch (e) {
      SnackBarService.log('getBaseReport: $e');
    }
    return null;
  }

  // ---------------------------------------------------------------------
  // Server-side MCP proxy — browse and invoke an owned base's tools without
  // its auth_token ever reaching this client. The platform decrypts the
  // stored credential, presents it upstream, and returns only the tool list
  // or the call result; see services/mcpbase-service/mcpbase/proxy.go.
  // Arguments are built client-side from each tool's JSON Schema by
  // view/widget/general/mcp_tool_call_form.dart.
  // ---------------------------------------------------------------------

  /// GET /mcp-bases/:id/tools → null on error.
  Future<List<McpToolInfo>?> listBaseTools(int baseId) async {
    if (isMock) {
      return _mock(this, Invocation.method(#listBaseTools, [baseId]));
    }
    try {
      final res = await httpClient
          .get(Uri.parse('$_basesUrl/$baseId/tools'), headers: authHeaders)
          .timeout(const Duration(seconds: 15));
      if (res.statusCode == 200) {
        return McpToolInfo.listFromJson(
          jsonDecode(res.body) as Map<String, dynamic>,
        );
      }
      SnackBarService.log(
        'listBaseTools: HTTP ${res.statusCode}',
        detail: res.body,
      );
    } catch (e) {
      SnackBarService.log('listBaseTools: $e');
    }
    return null;
  }

  /// POST /mcp-bases/:id/tools/:name/call → invokes one tool server-side.
  /// Returns the raw mcp.CallResult (an `isError: true` result is still a
  /// successful HTTP call), or null on transport/HTTP failure.
  Future<McpCallResult?> callBaseTool(
    int baseId,
    String toolName,
    Map<String, dynamic> arguments,
  ) async {
    if (isMock) {
      return _mock(
        this,
        Invocation.method(#callBaseTool, [baseId, toolName, arguments]),
      );
    }
    try {
      final res = await httpClient
          .post(
            Uri.parse(
              '$_basesUrl/$baseId/tools/${Uri.encodeComponent(toolName)}/call',
            ),
            headers: authHeaders,
            body: jsonEncode({'arguments': arguments}),
          )
          // Longer than the list timeout: this fans out to the customer's own
          // base, which may do real work upstream.
          .timeout(const Duration(seconds: 30));
      if (res.statusCode == 200) {
        return McpCallResult.fromJson(
          jsonDecode(res.body) as Map<String, dynamic>,
        );
      }
      SnackBarService.log(
        'callBaseTool: HTTP ${res.statusCode}',
        detail: res.body,
      );
    } catch (e) {
      SnackBarService.log('callBaseTool: $e');
    }
    return null;
  }

  // ---------------------------------------------------------------------
  // Case Runs — cross-base comparisons computed asynchronously server-side.
  // POST returns a `pending` row (202); the caller polls getCaseRun until the
  // status is success/failed.
  // ---------------------------------------------------------------------

  static const String _runsUrl = '${ApiConstants.apiV1}/case-runs';

  /// POST /case-runs → the created (pending) run, or the backend's rejection
  /// message. An empty [inputJson] makes the server auto-derive the input by
  /// introspecting the selected bases (mcpbase `buildInputFromBases`), which
  /// is the normal path; a non-empty value overrides it.
  ///
  /// `error` carries the backend message when `run` is null (insufficient
  /// credits, bad base count, introspection unavailable); both null means a
  /// transport failure the caller should report generically.
  Future<({CaseRunModel? run, String? error})> createCaseRun({
    required int caseNo,
    required List<int> baseIds,
    String? inputJson,
  }) async {
    if (isMock) {
      return _mock(
        this,
        Invocation.method(#createCaseRun, [], {
          #caseNo: caseNo,
          #baseIds: baseIds,
          #inputJson: inputJson,
        }),
      );
    }
    try {
      final res = await httpClient
          .post(
            Uri.parse(_runsUrl),
            headers: authHeaders,
            body: jsonEncode({
              'case_no': caseNo,
              'base_ids': baseIds,
              'input_json': inputJson ?? '',
            }),
          )
          // Introspection of every selected base happens inline before the
          // 202, so this is slower than a plain create.
          .timeout(const Duration(seconds: 45));
      if (res.statusCode == 202 ||
          res.statusCode == 201 ||
          res.statusCode == 200) {
        return (
          run: CaseRunModel.fromJson(
            jsonDecode(res.body) as Map<String, dynamic>,
          ),
          error: null,
        );
      }
      SnackBarService.log(
        'createCaseRun: HTTP ${res.statusCode}',
        detail: res.body,
      );
      return (run: null, error: _errorMessage(res.body));
    } catch (e) {
      SnackBarService.log('createCaseRun: $e');
    }
    return (run: null, error: null);
  }

  /// GET /case-runs[?case_no=] → the wallet's runs, newest first. Returns null
  /// on error so the caller can show ErrorState instead of an empty history.
  Future<List<CaseRunModel>?> listCaseRuns({int? caseNo}) async {
    if (isMock) {
      return _mock(
        this,
        Invocation.method(#listCaseRuns, [], {
          #caseNo: caseNo,
        }),
      );
    }
    try {
      final uri = Uri.parse(_runsUrl).replace(
        queryParameters: {
          if (caseNo != null && caseNo > 0) 'case_no': '$caseNo',
        },
      );
      final res = await httpClient
          .get(uri, headers: authHeaders)
          .timeout(const Duration(seconds: 10));
      if (res.statusCode == 200) {
        return CaseRunModel.listFromJson(
          jsonDecode(res.body) as Map<String, dynamic>,
        );
      }
      SnackBarService.log('listCaseRuns: HTTP ${res.statusCode}');
    } catch (e) {
      SnackBarService.log('listCaseRuns: $e');
    }
    return null;
  }

  /// GET /case-runs/:id → the run row, or null on error. Polled while the run
  /// is pending/running.
  Future<CaseRunModel?> getCaseRun(int id) async {
    if (isMock) {
      return _mock(this, Invocation.method(#getCaseRun, [id]));
    }
    try {
      final res = await httpClient
          .get(Uri.parse('$_runsUrl/$id'), headers: authHeaders)
          .timeout(const Duration(seconds: 10));
      if (res.statusCode == 200) {
        return CaseRunModel.fromJson(
          jsonDecode(res.body) as Map<String, dynamic>,
        );
      }
      SnackBarService.log('getCaseRun: HTTP ${res.statusCode}');
    } catch (e) {
      SnackBarService.log('getCaseRun: $e');
    }
    return null;
  }

  /// POST /case-runs/:id/attest → the updated run with attest_hash/attest_tx
  /// filled in.
  ///
  /// `notConfigured` is true for the backend's 501 (`ErrChainDisabled`): the
  /// deployment simply has no chain wired, which is an expected, non-alarming
  /// outcome the UI reports calmly rather than as a failure. A real rejection
  /// (e.g. 400 "only a successful run can be attested") arrives in `error`.
  Future<({CaseRunModel? run, bool notConfigured, String? error})>
      attestCaseRun(int id) async {
    if (isMock) {
      return _mock(this, Invocation.method(#attestCaseRun, [id]));
    }
    try {
      final res = await httpClient
          .post(Uri.parse('$_runsUrl/$id/attest'), headers: authHeaders)
          .timeout(const Duration(seconds: 30));
      if (res.statusCode == 200) {
        return (
          run: CaseRunModel.fromJson(
            jsonDecode(res.body) as Map<String, dynamic>,
          ),
          notConfigured: false,
          error: null,
        );
      }
      if (res.statusCode == 501) {
        return (run: null, notConfigured: true, error: null);
      }
      SnackBarService.log(
        'attestCaseRun: HTTP ${res.statusCode}',
        detail: res.body,
      );
      return (
        run: null,
        notConfigured: false,
        error: _errorMessage(res.body),
      );
    } catch (e) {
      SnackBarService.log('attestCaseRun: $e');
    }
    return (run: null, notConfigured: false, error: null);
  }
}
