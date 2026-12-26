// lib/service/api/agent_api.dart — ApiService domain surface.
// Same library as api_service.dart (part of) so the private cache/token
// plumbing in _ApiBase stays accessible. Subset of
// apps/web/lib/service/api/agent_api.dart — only what the Discover/Store
// screen needs; bodies ported verbatim from there.

part of '../api_service.dart';

class ForkAgentResult {
  final AgentModel? agent;
  final int status;
  final String? message;
  final int? creditsRemaining;
  final int? forksRemaining;

  const ForkAgentResult({
    required this.agent,
    required this.status,
    this.message,
    this.creditsRemaining,
    this.forksRemaining,
  });

  bool get ok => agent != null;
}

mixin _AgentApi on _ApiBase {
  // ── Categories ──────────────────────────────────────────────────────────

  Future<List<Map<String, dynamic>>> getCategories() async {
    const cacheKey = 'categories';
    final cached = _getCache<List<Map<String, dynamic>>>(cacheKey);
    if (cached != null) return cached;

    try {
      final res = await _http
          .get(Uri.parse(ApiConstants.agentCategories), headers: _headers)
          .timeout(const Duration(seconds: 10));
      if (res.statusCode == 200) {
        final data = (jsonDecode(res.body) as List)
            .map((e) => e as Map<String, dynamic>)
            .toList();
        _setCache(cacheKey, data, ttl: const Duration(seconds: 120));
        return data;
      }
    } catch (e) {
      SnackBarService.log('getCategories: $e');
    }
    return [];
  }

  // ── Search status ───────────────────────────────────────────────────────

  /// Polled by Store/Discover to show a warning banner when OpenSearch has
  /// degraded to the SQL fallback path. Never throws — a fetch failure just
  /// means "don't know", so callers get [SearchStatus.unknown] (no banner)
  /// rather than a false alarm.
  Future<SearchStatus> getSearchStatus() async {
    try {
      final res = await _http
          .get(Uri.parse(ApiConstants.agentSearchStatus), headers: _headers)
          .timeout(const Duration(seconds: 10));
      if (res.statusCode == 200) {
        return SearchStatus.fromJson(
          jsonDecode(res.body) as Map<String, dynamic>,
        );
      }
    } catch (e) {
      SnackBarService.log('getSearchStatus: $e');
    }
    return SearchStatus.unknown;
  }

  // ── Agents ────────────────────────────────────────────────────────────────

  /// [similar]/[similarReason] carry the v3.45 fallback set: vector neighbours
  /// the backend attaches when a search didn't fill the page with genuine
  /// matches. They are a *separate* set — never merged into [agents], so a
  /// "close enough" card is never presented as a match. Empty when the query
  /// stood on its own (or when search is unavailable).
  Future<
      ({
        List<AgentModel> agents,
        int total,
        List<AgentModel> similar,
        String similarReason,
      })> listAgents({
    String? category,
    String? search,
    String sort = 'newest',
    int page = 1,
    int limit = 20,
    List<String>? tags,
    String? rarity,
  }) async {
    final cacheKey =
        'agents_${category ?? ''}_${rarity ?? ''}_${search ?? ''}_${sort}_${page}_${limit}_${tags?.join(',') ?? ''}';
    final cached = _getCache<
        ({
          List<AgentModel> agents,
          int total,
          List<AgentModel> similar,
          String similarReason,
        })>(cacheKey);
    if (cached != null) return cached;
    try {
      final uri = Uri.parse(ApiConstants.agents).replace(
        queryParameters: {
          if (category != null && category.isNotEmpty) 'category': category,
          if (rarity != null && rarity.isNotEmpty) 'rarity': rarity,
          if (search != null && search.isNotEmpty) 'search': search,
          'sort': sort,
          'page': '$page',
          'limit': '$limit',
          if (tags != null && tags.isNotEmpty) 'tags': tags.join(','),
        },
      );
      final res = await _http
          .get(uri, headers: _headers)
          .timeout(const Duration(seconds: 10));
      if (res.statusCode == 200) {
        final data = jsonDecode(res.body) as Map<String, dynamic>;
        final list = (data['agents'] as List<dynamic>)
            .map((e) => AgentModel.fromJson(e as Map<String, dynamic>))
            .toList();
        final fallback = parseSimilar(data, AgentModel.fromJson);
        final result = (
          agents: list,
          total: data['total'] as int? ?? 0,
          similar: fallback.similar,
          similarReason: fallback.similarReason,
        );
        _setCache(cacheKey, result);
        return result;
      }
    } catch (e) {
      SnackBarService.log('listAgents: $e');
    }
    return (
      agents: <AgentModel>[],
      total: 0,
      similar: <AgentModel>[],
      similarReason: '',
    );
  }

  Future<List<AgentModel>> getTrending() async {
    const cacheKey = 'trending';
    final cached = _getCache<List<AgentModel>>(cacheKey);
    if (cached != null) return cached;
    try {
      final res = await _http
          .get(Uri.parse('${ApiConstants.agents}/trending'), headers: _headers)
          .timeout(const Duration(seconds: 10));
      if (res.statusCode == 200) {
        final data = jsonDecode(res.body) as Map<String, dynamic>;
        final list = (data['agents'] as List<dynamic>)
            .map((e) => AgentModel.fromJson(e as Map<String, dynamic>))
            .toList();
        _setCache(cacheKey, list, ttl: const Duration(seconds: 120));
        return list;
      }
    } catch (e) {
      SnackBarService.log('getTrending: $e');
    }
    return [];
  }

  /// [fresh] bypasses the read-side cache (used by pending-image polls).
  /// Successful responses always overwrite the cache entry so polls keep the
  /// cached detail up to date.
  Future<AgentModel?> getAgent(int id, {bool fresh = false}) async {
    return getAgentRef('$id', fresh: fresh);
  }

  Future<AgentModel?> getAgentRef(String ref, {bool fresh = false}) async =>
      (await getAgentRefResult(ref, fresh: fresh)).agent;

  /// Same fetch as [getAgentRef], keeping the "did the request succeed?"
  /// signal: `ok: false` is a network/timeout/parse failure (retryable),
  /// while `ok: true` with a null agent means the backend answered 404 and
  /// the agent genuinely doesn't exist.
  Future<({AgentModel? agent, bool ok})> getAgentRefResult(
    String ref, {
    bool fresh = false,
  }) async {
    final cacheKey = 'agent_$ref';
    if (!fresh) {
      final cached = _getCache<AgentModel>(cacheKey);
      if (cached != null) return (agent: cached, ok: true);
    }
    try {
      final res = await _http
          .get(Uri.parse('${ApiConstants.agents}/$ref'), headers: _headers)
          .timeout(const Duration(seconds: 10));
      if (res.statusCode == 200) {
        final model = AgentModel.fromJson(
          jsonDecode(res.body) as Map<String, dynamic>,
        );
        _setCache(cacheKey, model);
        return (agent: model, ok: true);
      }
      if (res.statusCode == 404) return (agent: null, ok: true);
    } catch (e) {
      SnackBarService.log('getAgent: $e');
    }
    return (agent: null, ok: false);
  }

  /// Returns up to [limit] agents sharing the source agent's character_type,
  /// ranked by save_count DESC (source excluded server-side). Empty on any
  /// failure — the UI shows its "no similar agents" line.
  Future<List<AgentModel>> getSimilarAgents(int id, {int limit = 5}) async {
    final cacheKey = 'similar_${id}_$limit';
    final cached = _getCache<List<AgentModel>>(cacheKey);
    if (cached != null) return cached;
    try {
      final uri = Uri.parse('${ApiConstants.agents}/$id/similar')
          .replace(queryParameters: {'limit': '$limit'});
      final res = await _http
          .get(uri, headers: _headers)
          .timeout(const Duration(seconds: 8));
      if (res.statusCode == 200) {
        final data = jsonDecode(res.body) as Map<String, dynamic>;
        final list = (data['agents'] as List<dynamic>? ?? const <dynamic>[])
            .map((e) => AgentModel.fromJson(e as Map<String, dynamic>))
            .toList();
        _setCache(cacheKey, list, ttl: const Duration(seconds: 120));
        return list;
      }
    } catch (e) {
      SnackBarService.log('getSimilarAgents: $e');
    }
    return const [];
  }

  /// GET /agents/:id/ratings → {ratings:[{wallet,rating,comment,created_at,…}],
  /// average, count, user_rating}.
  Future<Map<String, dynamic>?> getRatings(int id) async {
    try {
      final res = await _http
          .get(
            Uri.parse('${ApiConstants.agents}/$id/ratings'),
            headers: _headers,
          )
          .timeout(const Duration(seconds: 8));
      if (res.statusCode == 200) {
        return jsonDecode(res.body) as Map<String, dynamic>;
      }
    } catch (e) {
      SnackBarService.log('getRatings: $e');
    }
    return null;
  }

  Future<bool> rateAgent(int id, int rating, String comment) async {
    try {
      final res = await _http.post(
        Uri.parse('${ApiConstants.agents}/$id/rate'),
        headers: _headers,
        body: jsonEncode({'rating': rating, 'comment': comment}),
      );
      return res.statusCode == 200;
    } catch (e) {
      SnackBarService.log('rateAgent: $e');
      return false;
    }
  }

  Future<List<({int id, int revision})>> listAgentInstances(int agentId) async {
    final response = await getJson<Map<String, dynamic>>(
      '${ApiConstants.apiV1}/user/agent-instances?agent_id=$agentId',
    );
    final rows = (response['instances'] as List).cast<Map<String, dynamic>>();
    return [
      for (final row in rows)
        (id: row['id'] as int, revision: row['original_revision'] as int),
    ];
  }

  Future<int> createAgentInstance(int agentId, int revision) async {
    final response = await postJson<Map<String, dynamic>>(
      '${ApiConstants.apiV1}/user/agent-instances',
      body: {'agent_id': agentId, 'revision': revision},
    );
    return response['id'] as int;
  }

  Future<Map<String, dynamic>> previewAgentInstanceUpgrade(int id) {
    return getJson<Map<String, dynamic>>(
      '${ApiConstants.apiV1}/user/agent-instances/$id/upgrade',
    );
  }

  Future<int> copyAgentInstance(
    int id, {
    required int instanceRevision,
    required int targetRevision,
  }) async {
    final response = await postJson<Map<String, dynamic>>(
      '${ApiConstants.apiV1}/user/agent-instances/$id/upgrade',
      body: {
        'instance_revision': instanceRevision,
        'target_revision': targetRevision,
      },
    );
    return response['id'] as int;
  }

  /// POST /agents/:id/chat. Returns the reply plus the HTTP status so the
  /// screen can distinguish "purchase required" (403) and "model provider
  /// unavailable" (502) from transport errors (status 0).
  ///
  /// [history] is the prior conversation (oldest first, the current
  /// [message] excluded — see `buildChatHistory`); [sessionId] groups the
  /// turns in agent memory. Both are optional, so the single-shot call shape
  /// keeps working. [tools] is the tool-call trace of this reply (empty when
  /// the agent used none or the backend predates the field). [model] is an
  /// optional per-message model override (≤128 chars) the backend honours
  /// only when the reply runs on the caller's own provider; [source] reports
  /// whose credentials served the reply (`user`/`admin`/`env`/`pipeline`).
  Future<
      ({
        String? reply,
        int status,
        List<AgentToolCall> tools,
        String provider,
        String model,
        String source,
      })> chatWithAgent(
    int id,
    String message, {
    List<ChatTurn> history = const [],
    String? sessionId,
    String? model,
    int? instanceId,
  }) async {
    final requestScope = _requestScope;
    final modelOverride = normalizeModelOverride(model);
    try {
      final res = await _http
          .post(
            Uri.parse('${ApiConstants.agents}/$id/chat'),
            headers: _headers,
            body: jsonEncode({
              'message': message,
              if (instanceId != null) 'instance_id': instanceId,
              if (history.isNotEmpty)
                'history': [for (final t in history) t.toJson()],
              if (sessionId != null && sessionId.isNotEmpty)
                'session_id': sessionId,
              if (modelOverride != null) 'model': modelOverride,
            }),
          )
          // A tool-using turn runs several model round-trips server-side.
          .timeout(const Duration(seconds: 120));
      _requireCurrentScope(requestScope);
      if (res.statusCode == 200) {
        invalidateCache('credits'); // chat usage may deduct credits
        final data = jsonDecode(res.body) as Map<String, dynamic>;
        return (
          reply: data['reply'] as String?,
          status: 200,
          tools: AgentToolCall.listFromJson(data['tools']),
          provider: (data['provider'] as String?) ?? '',
          model: (data['model'] as String?) ?? '',
          source: (data['source'] as String?) ?? '',
        );
      }
      SnackBarService.log(
        'chatWithAgent: HTTP ${res.statusCode}',
        detail: res.body,
      );
      return (
        reply: null,
        status: res.statusCode,
        tools: const <AgentToolCall>[],
        provider: '',
        model: '',
        source: '',
      );
    } catch (e) {
      SnackBarService.log('chatWithAgent: $e');
      return (
        reply: null,
        status: 0,
        tools: const <AgentToolCall>[],
        provider: '',
        model: '',
        source: '',
      );
    }
  }

  Future<AgentModel?> createAgent({
    required String title,
    required String description,
    required String prompt,
    String framework = 'prompt',
    List<String> tools = const [],
    String llmModel = '',
    String chainType = '',
    String? chainConfig,
    String deckId = 'sigil',
  }) async {
    try {
      final body = <String, dynamic>{
        'title': title,
        'description': description,
        'prompt': prompt,
        if (framework != 'prompt') 'framework': framework,
        if (tools.isNotEmpty) 'tools': tools,
        if (llmModel.isNotEmpty) 'llm_model': llmModel,
        if (chainType.isNotEmpty) 'chain_type': chainType,
        if (chainConfig != null) 'chain_config': chainConfig,
        if (deckId.isNotEmpty && deckId != 'sigil') 'deck_id': deckId,
      };
      // Image generation can take up to 60s — give 120s total timeout
      final res = await _http
          .post(
            Uri.parse(ApiConstants.agents),
            headers: _headers,
            body: jsonEncode(body),
          )
          .timeout(const Duration(seconds: 120));
      if (res.statusCode == 201) {
        invalidateCache('agents');
        invalidateCache('trending');
        invalidateCache('credits'); // creation deducts credits
        return AgentModel.fromJson(
          jsonDecode(res.body) as Map<String, dynamic>,
        );
      }
      SnackBarService.log(
        'createAgent: HTTP ${res.statusCode}',
        detail: res.body,
      );
    } catch (e) {
      SnackBarService.log('createAgent: $e');
    }
    return null;
  }

  /// PUT /agents/:id with If-Match optimistic concurrency. On 409 the backend
  /// returns the current server copy in the body — surfaced via `conflict` so
  /// the editor can offer a reload.
  Future<({AgentModel? agent, AgentModel? conflict})> updateAgent(
    int id,
    Map<String, dynamic> fields, {
    int? revisionId,
  }) async {
    try {
      final res = await _http
          .put(
            Uri.parse('${ApiConstants.agents}/$id'),
            headers: {
              ..._headers,
              if (revisionId != null) 'If-Match': '$revisionId',
            },
            body: jsonEncode(fields),
          )
          .timeout(const Duration(seconds: 15));
      if (res.statusCode == 200) {
        // `agent_` (not `agent_$id`): detail is cached under the route ref,
        // which may be a display id like "12-3".
        invalidateCache('agent_');
        invalidateCache('agents');
        invalidateCache('library');
        return (
          agent: AgentModel.fromJson(
            jsonDecode(res.body) as Map<String, dynamic>,
          ),
          conflict: null,
        );
      }
      if (res.statusCode == 409) {
        return (
          agent: null,
          conflict: AgentModel.fromJson(
            jsonDecode(res.body) as Map<String, dynamic>,
          ),
        );
      }
      SnackBarService.log(
        'updateAgent: HTTP ${res.statusCode}',
        detail: res.body,
      );
    } catch (e) {
      SnackBarService.log('updateAgent: $e');
    }
    return (agent: null, conflict: null);
  }

  Future<ForkAgentResult> forkAgent(int id) async {
    try {
      final res = await _http
          .post(Uri.parse('${ApiConstants.agents}/$id/fork'), headers: _headers)
          .timeout(const Duration(seconds: 120));
      if (res.statusCode == 201) {
        invalidateCache('agents');
        invalidateCache('library');
        invalidateCache('agent_'); // source's save count changed
        invalidateCache('credits'); // forking deducts credits
        final decoded = jsonDecode(res.body) as Map<String, dynamic>;
        final agentJson = decoded['agent'] is Map<String, dynamic>
            ? decoded['agent'] as Map<String, dynamic>
            : decoded;
        return ForkAgentResult(
          agent: AgentModel.fromJson(agentJson),
          status: res.statusCode,
          creditsRemaining: (decoded['credits_remaining'] as num?)?.toInt(),
          forksRemaining: (decoded['forks_remaining'] as num?)?.toInt(),
        );
      }
      SnackBarService.log(
        'forkAgent: HTTP ${res.statusCode}',
        detail: res.body,
      );
      return ForkAgentResult(
        agent: null,
        status: res.statusCode,
        message: _apiErrorMessage(res.body),
      );
    } catch (e) {
      SnackBarService.log('forkAgent: $e');
      return ForkAgentResult(agent: null, status: 0, message: '$e');
    }
  }

  String? _apiErrorMessage(String body) {
    try {
      final decoded = jsonDecode(body);
      if (decoded is Map<String, dynamic>) {
        final error = decoded['error'] ?? decoded['message'];
        if (error is String && error.trim().isNotEmpty) return error.trim();
      }
    } catch (_) {
      // Fall through to a short raw body if the server did not return JSON.
    }
    final trimmed = body.trim();
    return trimmed.isEmpty ? null : trimmed;
  }

  /// POST /agents/forge/suggest — Forge karakteri için modelin ham JSON
  /// yanıtı. Doğrulama çağıranda (agent_tale_forge/lib/model `forgeParseLlmResponse`). Sunucuda
  /// model yapılandırılmamışsa (503) ya da istek başarısızsa null döner;
  /// çağıran kural tabanlı öneriyle devam eder.
  Future<String?> suggestForgeCharacter({
    required String request,
    required String agentName,
    required String agentDescription,
    required Map<String, dynamic> current,
    required String catalogDigest,
  }) async {
    try {
      final res = await _http
          .post(
            Uri.parse('${ApiConstants.agents}/forge/suggest'),
            headers: _headers,
            body: jsonEncode({
              'request': request,
              'agent_name': agentName,
              'agent_description': agentDescription,
              'current': current,
              'catalog_digest': catalogDigest,
            }),
          )
          .timeout(const Duration(seconds: 35));
      if (res.statusCode == 200) {
        final reply = (jsonDecode(res.body) as Map<String, dynamic>)['reply'];
        if (reply is String && reply.trim().isNotEmpty) return reply;
      } else {
        SnackBarService.log('suggestForgeCharacter: HTTP ${res.statusCode}');
      }
    } catch (e) {
      SnackBarService.log('suggestForgeCharacter: $e');
    }
    return null;
  }

  Future<bool> regenerateImage(int id) async {
    try {
      final res = await _http
          .post(
            Uri.parse('${ApiConstants.agents}/$id/regenerate-image'),
            headers: _headers,
          )
          .timeout(const Duration(seconds: 120));
      if (res.statusCode == 200) {
        invalidateCache('agent_$id');
        return true;
      }
      SnackBarService.log(
        'regenerateImage: HTTP ${res.statusCode}',
        detail: res.body,
      );
    } catch (e) {
      SnackBarService.log('regenerateImage: $e');
    }
    return false;
  }

  // ── Credits ───────────────────────────────────────────────────────────────

  Future<int> getCredits() async {
    const cacheKey = 'credits';
    final cached = _getCache<int>(cacheKey);
    if (cached != null) return cached;
    try {
      final res = await _http.get(
        Uri.parse(ApiConstants.userCredits),
        headers: _headers,
      );
      if (res.statusCode == 200) {
        final credits =
            (jsonDecode(res.body) as Map<String, dynamic>)['credits'] as int? ??
                0;
        _setCache(cacheKey, credits, ttl: const Duration(seconds: 30));
        return credits;
      }
    } catch (e) {
      SnackBarService.log('getCredits: $e');
    }
    return 0;
  }
}
