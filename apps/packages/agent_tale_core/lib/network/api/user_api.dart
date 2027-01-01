// lib/service/api/user_api.dart — ApiService domain surface.
// Same library as api_service.dart (part of) so the private cache/token
// plumbing in _ApiBase stays accessible. Library/credits bodies ported from
// apps/web (git history); profile/api-key/notification surfaces added for
// the v2 wiring pass.

part of '../api_service.dart';

mixin _UserApi on _ApiBase {
  // ── Library ───────────────────────────────────────────────────────────────

  /// The library, or `[]` when it could not be loaded. Use [getLibraryResult]
  /// where "failed" and "empty" must look different.
  Future<List<AgentModel>> getLibrary() async =>
      (await getLibraryResult()).agents;

  /// Same fetch as [getLibrary], keeping whether it succeeded: `ok: false`
  /// is a network/HTTP failure (retryable), not an empty Collection.
  Future<({List<AgentModel> agents, bool ok})> getLibraryResult() async {
    const cacheKey = 'library';
    final cached = _getCache<List<AgentModel>>(cacheKey);
    if (cached != null) return (agents: cached, ok: true);
    try {
      final res = await _http
          .get(Uri.parse(ApiConstants.userLibrary), headers: _headers)
          .timeout(const Duration(seconds: 10));
      if (res.statusCode == 200) {
        final body = jsonDecode(res.body) as Map<String, dynamic>;
        // Be tolerant of `null` (legacy backend used to return {"entries":null}
        // for empty libraries) and of entries whose embedded `agent` field
        // got dropped due to a deleted FK row.
        final raw = (body['entries'] as List<dynamic>?) ?? const <dynamic>[];
        final result = <AgentModel>[];
        for (final e in raw) {
          if (e is! Map<String, dynamic>) continue;
          final agent = e['agent'];
          if (agent is! Map<String, dynamic>) continue;
          final id = (agent['id'] as num?)?.toInt() ?? 0;
          if (id == 0) continue; // dangling FK — skip
          result.add(AgentModel.fromJson(agent));
        }
        _setCache(cacheKey, result);
        return (agents: result, ok: true);
      }
      SnackBarService.log(
        'getLibrary: HTTP ${res.statusCode}',
        detail: res.body,
      );
    } catch (e) {
      SnackBarService.log('getLibrary: $e');
    }
    return (agents: <AgentModel>[], ok: false);
  }

  Future<bool> addToLibrary(int id) async {
    try {
      final res = await _http.post(
        Uri.parse('${ApiConstants.userLibrary}/$id'),
        headers: _headers,
      );
      if (res.statusCode == 200) {
        _invalidateLibraryDependents();
        return true;
      }
      return false;
    } catch (e) {
      SnackBarService.log('addToLibrary: $e');
      return false;
    }
  }

  Future<bool> removeFromLibrary(int id) async {
    try {
      final res = await _http.delete(
        Uri.parse('${ApiConstants.userLibrary}/$id'),
        headers: _headers,
      );
      if (res.statusCode == 200) {
        _invalidateLibraryDependents();
        return true;
      }
      return false;
    } catch (e) {
      SnackBarService.log('removeFromLibrary: $e');
      return false;
    }
  }

  /// Library mutations also shift agent save counts (store lists) and the
  /// for-you recommendations — mirror the backend's agents| cache bust.
  void _invalidateLibraryDependents() {
    invalidateCache('library');
    invalidateCache('agents');
    invalidateCache('trending');
    // Cached detail pages (`agent_<ref>`) carry in_library + save_count.
    invalidateCache('agent_');
  }

  // ── Credits ───────────────────────────────────────────────────────────────

  /// GET /user/credits/history — returns the full response map so the screen
  /// can read both the ledger `entries` and the current `balance`.
  Future<Map<String, dynamic>?> getCreditHistory({
    int page = 1,
    int limit = 50,
  }) async {
    try {
      final uri = Uri.parse(ApiConstants.userCreditHistory)
          .replace(queryParameters: {'page': '$page', 'limit': '$limit'});
      final res = await _http
          .get(uri, headers: _headers)
          .timeout(const Duration(seconds: 10));
      if (res.statusCode == 200) {
        return jsonDecode(res.body) as Map<String, dynamic>;
      }
      SnackBarService.log('getCreditHistory: HTTP ${res.statusCode}');
    } catch (e) {
      SnackBarService.log('getCreditHistory: $e');
    }
    return null;
  }

  /// POST /user/credits/topup — reports an on-chain MON transfer so the
  /// backend can verify it and credit the balance. Returns the response map
  /// ({message, new_balance}) or null on failure.
  Future<Map<String, dynamic>?> topUpCredits(
    String txHash,
    double amountMon,
  ) async {
    try {
      final res = await _http
          .post(
            Uri.parse(ApiConstants.userCreditsTopup),
            headers: _headers,
            body: jsonEncode({'tx_hash': txHash, 'amount_mon': amountMon}),
          )
          .timeout(const Duration(seconds: 30));
      if (res.statusCode == 200) {
        invalidateCache('credits');
        return jsonDecode(res.body) as Map<String, dynamic>;
      }
      SnackBarService.log(
        'topUpCredits: HTTP ${res.statusCode}',
        detail: res.body,
      );
    } catch (e) {
      SnackBarService.log('topUpCredits: $e');
    }
    return null;
  }

  // ── Profile ───────────────────────────────────────────────────────────────

  Future<Map<String, dynamic>?> getUserProfile() async {
    try {
      final res = await _http.get(
        Uri.parse(ApiConstants.userProfile),
        headers: _headers,
      );
      if (res.statusCode == 200) {
        return jsonDecode(res.body) as Map<String, dynamic>;
      }
    } catch (e) {
      SnackBarService.log('getUserProfile: $e');
    }
    return null;
  }

  /// PATCH /user/profile — update the signed-in user's username/bio.
  /// Returns null on success, or a human-readable error message on failure
  /// (e.g. 409 username taken, 422 reserved/malformed). Only the provided
  /// fields are sent.
  Future<String?> updateProfile({String? username, String? bio}) async {
    try {
      final res = await _http
          .patch(
            Uri.parse(ApiConstants.userProfile),
            headers: _headers,
            body: jsonEncode({
              if (username != null) 'username': username,
              if (bio != null) 'bio': bio,
            }),
          )
          .timeout(const Duration(seconds: 10));
      if (res.statusCode == 200) return null;
      try {
        final body = jsonDecode(res.body) as Map<String, dynamic>;
        final msg = body['error'];
        if (msg is String && msg.isNotEmpty) return msg;
      } catch (_) {/* fall through to generic message */}
      return 'Update failed (${res.statusCode}).';
    } catch (e) {
      SnackBarService.log('updateProfile: $e');
      return 'Network error. Please try again.';
    }
  }

  /// GET /users/:wallet — public profile: {wallet, username, bio,
  /// created_agents:[Agent], total_saves, total_agents}.
  Future<Map<String, dynamic>?> getPublicProfile(String wallet) async {
    final cacheKey = 'pubprofile_$wallet';
    final cached = _getCache<Map<String, dynamic>>(cacheKey);
    if (cached != null) return cached;
    try {
      final res = await _http
          .get(Uri.parse('${ApiConstants.users}/$wallet'), headers: _headers)
          .timeout(const Duration(seconds: 10));
      if (res.statusCode == 200) {
        final data = jsonDecode(res.body) as Map<String, dynamic>;
        _setCache(cacheKey, data);
        return data;
      }
    } catch (e) {
      SnackBarService.log('getPublicProfile: $e');
    }
    return null;
  }

  /// POST /users/:wallet/follow. 409 (already following) also counts as
  /// success — the end state is what the caller wanted.
  Future<bool> followUser(String wallet) async {
    try {
      final res = await _http
          .post(
            Uri.parse('${ApiConstants.users}/$wallet/follow'),
            headers: _headers,
          )
          .timeout(const Duration(seconds: 10));
      if (res.statusCode == 200 || res.statusCode == 409) {
        invalidateCache('pubprofile_$wallet');
        return true;
      }
      SnackBarService.log(
        'followUser: HTTP ${res.statusCode}',
        detail: res.body,
      );
    } catch (e) {
      SnackBarService.log('followUser: $e');
    }
    return false;
  }

  /// DELETE /users/:wallet/follow. 404 (not following) also counts as success.
  Future<bool> unfollowUser(String wallet) async {
    try {
      final res = await _http
          .delete(
            Uri.parse('${ApiConstants.users}/$wallet/follow'),
            headers: _headers,
          )
          .timeout(const Duration(seconds: 10));
      if (res.statusCode == 200 || res.statusCode == 404) {
        invalidateCache('pubprofile_$wallet');
        return true;
      }
      SnackBarService.log(
        'unfollowUser: HTTP ${res.statusCode}',
        detail: res.body,
      );
    } catch (e) {
      SnackBarService.log('unfollowUser: $e');
    }
    return false;
  }

  /// GET /users/:wallet/follow-status (JWT) →
  /// {is_following, followers, following}.
  Future<Map<String, dynamic>?> getFollowStatus(String wallet) async {
    try {
      final res = await _http
          .get(
            Uri.parse('${ApiConstants.users}/$wallet/follow-status'),
            headers: _headers,
          )
          .timeout(const Duration(seconds: 10));
      if (res.statusCode == 200) {
        return jsonDecode(res.body) as Map<String, dynamic>;
      }
    } catch (e) {
      SnackBarService.log('getFollowStatus: $e');
    }
    return null;
  }

  // ── API keys ──────────────────────────────────────────────────────────────

  Future<List<Map<String, dynamic>>> getApiKeys() async {
    try {
      final res = await _http.get(
        Uri.parse(ApiConstants.userApiKeys),
        headers: _headers,
      );
      if (res.statusCode == 200) {
        final body = jsonDecode(res.body) as Map<String, dynamic>;
        return ((body['keys'] as List<dynamic>?) ?? const [])
            .whereType<Map<String, dynamic>>()
            .toList();
      }
    } catch (e) {
      SnackBarService.log('getApiKeys: $e');
    }
    return [];
  }

  /// POST /user/api-keys — returns the created key map; the plaintext `key`
  /// field is only ever present in this one response (show-once).
  Future<Map<String, dynamic>?> createApiKey(
    String name,
    List<String> scopes,
  ) async {
    try {
      final res = await _http.post(
        Uri.parse(ApiConstants.userApiKeys),
        headers: _headers,
        body: jsonEncode({'name': name, 'scopes': scopes}),
      );
      if (res.statusCode == 201 || res.statusCode == 200) {
        return jsonDecode(res.body) as Map<String, dynamic>;
      }
      SnackBarService.log(
        'createApiKey: HTTP ${res.statusCode}',
        detail: res.body,
      );
    } catch (e) {
      SnackBarService.log('createApiKey: $e');
    }
    return null;
  }

  Future<bool> revokeApiKey(int id) async {
    try {
      final res = await _http.delete(
        Uri.parse('${ApiConstants.userApiKeys}/$id'),
        headers: _headers,
      );
      return res.statusCode == 200;
    } catch (e) {
      SnackBarService.log('revokeApiKey: $e');
      return false;
    }
  }

  // ── Notification prefs ────────────────────────────────────────────────────

  /// GET /user/notifications/prefs → {prefs:[{channel,type,enabled}]}
  Future<List<Map<String, dynamic>>> getNotificationPrefs() async {
    try {
      final res = await _http.get(
        Uri.parse(ApiConstants.userNotifPrefs),
        headers: _headers,
      );
      if (res.statusCode == 200) {
        final body = jsonDecode(res.body) as Map<String, dynamic>;
        return ((body['prefs'] as List<dynamic>?) ?? const [])
            .whereType<Map<String, dynamic>>()
            .toList();
      }
    } catch (e) {
      SnackBarService.log('getNotificationPrefs: $e');
    }
    return [];
  }

  /// PATCH /user/notifications/prefs {"reset":true}: removes the row so the
  /// server default applies again (push channel only: "urgent only").
  Future<bool> resetNotificationPref(String channel, String type) async {
    try {
      final res = await _http.patch(
        Uri.parse(ApiConstants.userNotifPrefs),
        headers: _headers,
        body: jsonEncode({'channel': channel, 'type': type, 'reset': true}),
      );
      return res.statusCode == 200;
    } catch (e) {
      SnackBarService.log('resetNotificationPref: $e');
      return false;
    }
  }

  // ── Browser push (v3.183) ─────────────────────────────────────────────────

  /// GET /user/notifications/push/vapid-public-key → the key, '' when the
  /// deployment has push off, null when the request failed.
  Future<String?> getPushVapidKey() async {
    try {
      final res = await _http.get(
        Uri.parse(ApiConstants.userNotifPushKey),
        headers: _headers,
      );
      if (res.statusCode != 200) return null;
      final body = jsonDecode(res.body) as Map<String, dynamic>;
      if (body['enabled'] != true) return '';
      return (body['public_key'] as String?) ?? '';
    } catch (e) {
      SnackBarService.log('getPushVapidKey: $e');
      return null;
    }
  }

  /// POST /user/notifications/push/subscriptions with
  /// PushSubscription.toJSON().
  Future<bool> savePushSubscription(Map<String, dynamic> subscription) async {
    try {
      final res = await _http.post(
        Uri.parse(ApiConstants.userNotifPushSubs),
        headers: _headers,
        body: jsonEncode(subscription),
      );
      return res.statusCode == 200;
    } catch (e) {
      SnackBarService.log('savePushSubscription: $e');
      return false;
    }
  }

  /// DELETE /user/notifications/push/subscriptions {endpoint}.
  Future<bool> deletePushSubscription(String endpoint) async {
    try {
      final res = await _http.delete(
        Uri.parse(ApiConstants.userNotifPushSubs),
        headers: _headers,
        body: jsonEncode({'endpoint': endpoint}),
      );
      return res.statusCode == 200;
    } catch (e) {
      SnackBarService.log('deletePushSubscription: $e');
      return false;
    }
  }

  /// POST /user/notifications/push/subscriptions/status {endpoint} → whether
  /// this browser's subscription is stored for the signed-in wallet.
  Future<bool> isPushSubscriptionStored(String endpoint) async {
    try {
      final res = await _http.post(
        Uri.parse('${ApiConstants.userNotifPushSubs}/status'),
        headers: _headers,
        body: jsonEncode({'endpoint': endpoint}),
      );
      if (res.statusCode != 200) return false;
      final body = jsonDecode(res.body) as Map<String, dynamic>;
      return body['subscribed'] == true;
    } catch (e) {
      SnackBarService.log('isPushSubscriptionStored: $e');
      return false;
    }
  }

  Future<bool> updateNotificationPref(
    String channel,
    String type,
    bool enabled,
  ) async {
    try {
      final res = await _http.patch(
        Uri.parse(ApiConstants.userNotifPrefs),
        headers: _headers,
        body:
            jsonEncode({'channel': channel, 'type': type, 'enabled': enabled}),
      );
      return res.statusCode == 200;
    } catch (e) {
      SnackBarService.log('updateNotificationPref: $e');
      return false;
    }
  }

  // ── Notification inbox ────────────────────────────────────────────────────

  /// GET /user/notifications/inbox → {events:[NotificationEvent], count,
  /// next_cursor}. Event fields: id, type, title, body, link?, read_at?,
  /// created_at. [before] is the cursor for older pages.
  Future<List<Map<String, dynamic>>> getNotificationInbox({
    int? before,
    int limit = 20,
  }) async {
    try {
      final uri = Uri.parse(ApiConstants.userNotifInbox).replace(
        queryParameters: {
          if (before != null) 'before': '$before',
          'limit': '$limit',
        },
      );
      final res = await _http
          .get(uri, headers: _headers)
          .timeout(const Duration(seconds: 10));
      if (res.statusCode == 200) {
        final body = jsonDecode(res.body) as Map<String, dynamic>;
        return ((body['events'] as List<dynamic>?) ?? const [])
            .whereType<Map<String, dynamic>>()
            .toList();
      }
      SnackBarService.log('getNotificationInbox: HTTP ${res.statusCode}');
    } catch (e) {
      SnackBarService.log('getNotificationInbox: $e');
    }
    return [];
  }

  /// GET /user/notifications/unread-count → {count, by_category}. Returns
  /// the total unread count, or null when it could not be read (the bell then
  /// keeps whatever it showed rather than dropping to zero).
  Future<int?> getNotificationUnreadCount() async {
    try {
      final res = await _http
          .get(Uri.parse(ApiConstants.userNotifUnreadCount), headers: _headers)
          .timeout(const Duration(seconds: 10));
      if (res.statusCode == 200) {
        final count = (jsonDecode(res.body) as Map<String, dynamic>)['count'];
        if (count is num) return count.toInt();
      }
      SnackBarService.log('getNotificationUnreadCount: HTTP ${res.statusCode}');
    } catch (e) {
      SnackBarService.log('getNotificationUnreadCount: $e');
    }
    return null;
  }

  Future<bool> markNotificationRead(int id) async {
    try {
      final res = await _http.post(
        Uri.parse('${ApiConstants.userNotifInbox}/$id/read'),
        headers: _headers,
      );
      return res.statusCode == 200;
    } catch (e) {
      SnackBarService.log('markNotificationRead: $e');
      return false;
    }
  }

  /// DELETE /user/notifications/inbox/:id — clears one notification.
  Future<bool> dismissNotification(int id) => _dismissNotifications('/$id');

  /// DELETE /user/notifications/inbox?through=:id — clears every notification
  /// up to [through].
  Future<bool> dismissNotificationsThrough(int through) =>
      _dismissNotifications('?through=$through');

  Future<bool> _dismissNotifications(String target) async {
    try {
      final res = await _http.delete(
        Uri.parse('${ApiConstants.userNotifInbox}$target'),
        headers: _headers,
      );
      return res.statusCode == 200;
    } catch (e) {
      SnackBarService.log('dismissNotification: $e');
      return false;
    }
  }

  /// POST /user/notifications/inbox/:id/actions/:action — act on a
  /// notification from the panel (approve/reject a Legend gate). The server
  /// re-checks everything; see [NotificationActionOutcome].
  Future<NotificationActionOutcome> performNotificationAction(
    int id,
    String action,
  ) async {
    try {
      final res = await _http
          .post(
            Uri.parse(
              '${ApiConstants.userNotifInbox}/$id/actions/${Uri.encodeComponent(action)}',
            ),
            headers: _headers,
          )
          // An approval that falls back to the in-process engine runs the
          // rest of the workflow before answering.
          .timeout(const Duration(minutes: 6));
      Map<String, dynamic> body = const {};
      try {
        final decoded = jsonDecode(res.body);
        if (decoded is Map<String, dynamic>) body = decoded;
      } catch (_) {}
      return NotificationActionOutcome.fromResponse(res.statusCode, body);
    } catch (e) {
      SnackBarService.log('performNotificationAction: $e');
      return const NotificationActionOutcome(
        kind: NotificationActionOutcomeKind.failed,
      );
    }
  }

  Future<bool> markAllNotificationsRead() async {
    try {
      final res = await _http.post(
        Uri.parse('${ApiConstants.userNotifInbox}/mark-all-read'),
        headers: _headers,
      );
      return res.statusCode == 200;
    } catch (e) {
      SnackBarService.log('markAllNotificationsRead: $e');
      return false;
    }
  }
}
