// User-facing text for API failures (v3.222). API helpers return the
// server's raw `error` string (or an English transport message such as
// "Could not reach the guild registry — try again."), and screens used to put
// that straight into a snackbar: English in a Turkish UI, sometimes internal
// wording. Screens now pass it through [apiErrorMessage].

import 'package:agent_tale_core/tokens/l10n.dart';
import 'package:flutter/widgets.dart';

/// What kind of failure a raw API error string describes.
enum ApiErrorKind {
  network,
  auth,
  forbidden,
  notFound,
  conflict,
  full,
  credits,
  unknown,
}

/// Classifies a raw API error (server `error` text or transport message).
/// Pure — unit-tested without a widget tree.
ApiErrorKind classifyApiError(String? raw) {
  final s = (raw ?? '').toLowerCase();
  if (s.isEmpty) return ApiErrorKind.unknown;
  bool has(String p) => s.contains(p);
  if (has('could not reach') ||
      has('timeout') ||
      has('timed out') ||
      has('socketexception') ||
      has('failed host lookup') ||
      has('xmlhttprequest') ||
      has('network')) {
    return ApiErrorKind.network;
  }
  if (has('insufficient credit') || has('not enough credit')) {
    return ApiErrorKind.credits;
  }
  if (has('is full') || has('guild_full')) return ApiErrorKind.full;
  if (has('unauthenticated') ||
      has('missing wallet') ||
      has('invalid token') ||
      has('token expired') ||
      has('sign in')) {
    return ApiErrorKind.auth;
  }
  if (has('forbidden') ||
      has('unauthorized') ||
      has('only the') ||
      has('not allowed') ||
      has('join the guild')) {
    return ApiErrorKind.forbidden;
  }
  if (has('not found')) return ApiErrorKind.notFound;
  if (has('conflict') || has('revision mismatch') || has('changed elsewhere')) {
    return ApiErrorKind.conflict;
  }
  return ApiErrorKind.unknown;
}

/// Localized message for [raw]. Unknown failures use [fallback] (else a
/// generic line). With [keepDetail], an unknown server message is appended
/// after the localized lead — for guidance worth reading, like a Tale's
/// validation error ("must have at least 1 end node").
String apiErrorMessage(
  BuildContext context,
  String? raw, {
  String? fallback,
  bool keepDetail = false,
}) {
  final l = context.l10n;
  return switch (classifyApiError(raw)) {
    ApiErrorKind.network => l.apiErrorNetwork,
    ApiErrorKind.auth => l.apiErrorAuth,
    ApiErrorKind.forbidden => l.apiErrorForbidden,
    ApiErrorKind.notFound => l.apiErrorNotFound,
    ApiErrorKind.conflict => l.apiErrorConflict,
    ApiErrorKind.full => l.apiErrorFull,
    ApiErrorKind.credits => l.apiErrorCredits,
    ApiErrorKind.unknown => keepDetail && (raw ?? '').trim().isNotEmpty
        ? '${fallback ?? l.apiErrorGeneric} ${raw!.trim()}'
        : (fallback ?? l.apiErrorGeneric),
  };
}
