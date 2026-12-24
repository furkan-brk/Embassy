// Pure-Dart helper for detecting inline '@' mention queries in text fields
// and filtering team member candidates without platform or DOM dependencies.
// Kept free of Flutter, package:web, and dart:js_interop so unit tests run
// without a browser or widget harness.

import 'package:agent_tale_core/dungeon_master/guild_suggestion_model.dart';

/// Range representing the character slice in the input text where the
/// '@query' token is located.
class MentionRange {
  /// Start index of the '@' character in the input string.
  final int start;

  /// End index immediately following the query text (or cursor position).
  final int end;

  const MentionRange(this.start, this.end);

  /// Total character length of the range (includes leading '@' + query).
  int get length => end - start;

  @override
  bool operator ==(Object other) =>
      identical(this, other) ||
      other is MentionRange &&
          runtimeType == other.runtimeType &&
          start == other.start &&
          end == other.end;

  @override
  int get hashCode => Object.hash(start, end);

  @override
  String toString() => 'MentionRange($start, $end)';
}

/// Result of evaluating text at a specific cursor position for an active
/// mention query.
class MentionMatch {
  /// Whether the cursor is currently placed immediately after an '@' token
  /// or an incomplete mention query word.
  final bool isMentioning;

  /// The extracted query string (excluding the leading '@').
  /// Empty string `""` when the cursor is immediately after '@'.
  final String query;

  /// The text range spanning from the leading '@' to the cursor position.
  /// Null when [isMentioning] is false.
  final MentionRange? replaceRange;

  const MentionMatch({
    required this.isMentioning,
    this.query = '',
    this.replaceRange,
  });

  /// Inactive match sentinel.
  static const none = MentionMatch(isMentioning: false);

  @override
  bool operator ==(Object other) =>
      identical(this, other) ||
      other is MentionMatch &&
          runtimeType == other.runtimeType &&
          isMentioning == other.isMentioning &&
          query == other.query &&
          replaceRange == other.replaceRange;

  @override
  int get hashCode => Object.hash(isMentioning, query, replaceRange);

  @override
  String toString() =>
      'MentionMatch(isMentioning: $isMentioning, query: "$query", replaceRange: $replaceRange)';
}

/// Autocomplete candidate representing either the whole team or a specific agent.
class MentionCandidate {
  /// Display title / name (e.g. "All Team", "Oracle of Q3", "Alpha Sentinel").
  final String title;

  /// Agent identifier. 0 or null for the team-wide "@All Team" broadcast.
  final int? agentId;

  /// Character archetype (e.g. "oracle", "guardian", "bard").
  final String? characterType;

  /// Whether this candidate addresses the whole squad.
  final bool isAllTeam;

  const MentionCandidate({
    required this.title,
    this.agentId,
    this.characterType,
    this.isAllTeam = false,
  });

  /// The standard special candidate for addressing all team members.
  static const allTeam = MentionCandidate(
    title: 'All Team',
    agentId: 0,
    isAllTeam: true,
  );

  /// Label with leading '@' sign.
  String get mentionText => '@$title';

  /// Text to insert into the input when selected (e.g. "@All Team ").
  String get insertText => '@$title ';

  @override
  bool operator ==(Object other) =>
      identical(this, other) ||
      other is MentionCandidate &&
          runtimeType == other.runtimeType &&
          title == other.title &&
          agentId == other.agentId &&
          characterType == other.characterType &&
          isAllTeam == other.isAllTeam;

  @override
  int get hashCode => Object.hash(title, agentId, characterType, isAllTeam);

  @override
  String toString() =>
      'MentionCandidate($title, agentId: $agentId, isAllTeam: $isAllTeam)';
}

/// Pure-Dart helper for detecting inline '@' mention queries in text fields
/// and filtering team member candidates without platform or DOM dependencies.
class MentionFilter {
  MentionFilter._();

  /// Regex pattern matching an '@' mention query anchored at the end of the
  /// text slice preceding the cursor:
  /// - `(?:^|[\s\(\[\{<"'])`: Preceded by start of text, whitespace, or opening punctuation.
  /// - `@`: The mention delimiter.
  /// - `([^\s@]*)`: The query capture group: zero or more non-whitespace, non-@ characters.
  /// - `$`: Anchored strictly to the cursor boundary.
  static final RegExp mentionRegex =
      RegExp(r'''(?:^|[\s\(\[\{<"'])@([^\s@]*)$''');

  /// Extracts the mention query immediately preceding [cursorPosition] in [text].
  ///
  /// Returns [MentionMatch.none] if:
  /// - [text] is empty or [cursorPosition] <= 0
  /// - The character immediately before the cursor is a space / newline
  /// - The '@' is part of an email address or preceded by alphanumeric characters
  /// - The '@' is immediately followed by a trailing space
  static MentionMatch extractMention(String text, int cursorPosition) {
    if (text.isEmpty || cursorPosition <= 0) {
      return MentionMatch.none;
    }

    final safeCursor =
        cursorPosition > text.length ? text.length : cursorPosition;
    final sub = text.substring(0, safeCursor);

    // If the substring ends with whitespace, active mention typing has ceased.
    if (sub.endsWith(' ') ||
        sub.endsWith('\t') ||
        sub.endsWith('\n') ||
        sub.endsWith('\r')) {
      return MentionMatch.none;
    }

    final match = mentionRegex.firstMatch(sub);
    if (match == null) {
      return MentionMatch.none;
    }

    final fullMatched = match[0]!;
    // If matched delimiter was a preceding char (space, paren, etc.), @ is at index 1 of the match.
    final atOffset = fullMatched.startsWith('@') ? 0 : 1;
    final startIndex = match.start + atOffset;
    final query = match.group(1) ?? '';

    return MentionMatch(
      isMentioning: true,
      query: query,
      replaceRange: MentionRange(startIndex, safeCursor),
    );
  }

  /// Converts a roster of [SuggestedMember]s into autocomplete candidates,
  /// prepending the "@All Team" broadcast candidate if [includeAllTeam] is true.
  static List<MentionCandidate> buildCandidates(
    List<SuggestedMember> team, {
    bool includeAllTeam = true,
  }) {
    final list = <MentionCandidate>[];
    if (includeAllTeam) {
      list.add(MentionCandidate.allTeam);
    }
    for (final m in team) {
      if (m.title.isNotEmpty) {
        list.add(
          MentionCandidate(
            title: m.title,
            agentId: m.agentId,
            characterType: m.characterType,
          ),
        );
      }
    }
    return list;
  }

  /// Filters and ranks [candidates] against [query].
  ///
  /// - Case-insensitive.
  /// - Leading '@' in query is stripped if present.
  /// - When [query] is empty, returns all candidates up to [limit].
  /// - When [query] is not empty:
  ///     - Matches candidates where [title] starts with query (Tier 1)
  ///     - Matches candidates where any word in [title] starts with query (Tier 2)
  ///     - Matches candidates where [title] contains query (Tier 3)
  /// - Preserves "@All Team" prioritization when relevant.
  static List<MentionCandidate> filterCandidates({
    required String query,
    required List<MentionCandidate> candidates,
    int limit = 10,
  }) {
    if (candidates.isEmpty) return const [];

    final cleanQuery = query.startsWith('@')
        ? query.substring(1).trim().toLowerCase()
        : query.trim().toLowerCase();

    if (cleanQuery.isEmpty) {
      return candidates.take(limit).toList();
    }

    final tier1 = <MentionCandidate>[]; // Title starts with query
    final tier2 = <MentionCandidate>[]; // Word in title starts with query
    final tier3 = <MentionCandidate>[]; // Substring contains query

    for (final c in candidates) {
      final t = c.title.toLowerCase();
      if (t.startsWith(cleanQuery)) {
        tier1.add(c);
      } else {
        final words = t.split(RegExp(r'\s+'));
        if (words.any((w) => w.startsWith(cleanQuery))) {
          tier2.add(c);
        } else if (t.contains(cleanQuery)) {
          tier3.add(c);
        }
      }
    }

    final result = [...tier1, ...tier2, ...tier3];
    return result.take(limit).toList();
  }

  /// Replaces the mention token within [range] with [candidate]'s insert text,
  /// returning the modified string and the new cursor position.
  static ({String text, int newCursorPosition}) applyCandidate({
    required String text,
    required MentionRange range,
    required MentionCandidate candidate,
  }) {
    final replacement = candidate.insertText;
    final safeStart = range.start.clamp(0, text.length);
    final safeEnd = range.end.clamp(safeStart, text.length);
    final newText = text.replaceRange(safeStart, safeEnd, replacement);
    final newCursor = safeStart + replacement.length;
    return (text: newText, newCursorPosition: newCursor);
  }
}
