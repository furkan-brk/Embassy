// lib/model/agent_chat_models.dart — pure-Dart wire shapes + helpers for the
// agent chat (`POST /agents/:id/chat`). Kept free of Flutter/`package:web` so
// the history trimming and tool-trace parsing are unit-testable on the VM.
//
// Contract (frozen):
//   request  {"message", "history":[{"role":"user"|"assistant","content"}],
//             "session_id"}
//   response {"reply", "agent_id", "tools":[{"name":"<slug>__<tool>",
//             "is_error"}], "provider", "model"}

import 'dart:convert';

/// Who authored one prior turn sent as `history`.
enum ChatTurnRole { user, assistant }

/// One prior conversation turn. The message being sent now is never a
/// [ChatTurn] — it travels as `message`.
class ChatTurn {
  final ChatTurnRole role;
  final String content;
  const ChatTurn(this.role, this.content);

  Map<String, String> toJson() => {
        'role': role == ChatTurnRole.user ? 'user' : 'assistant',
        'content': content,
      };
}

/// What kind of bubble an on-screen chat entry is. Only [user] and [reply]
/// are real conversation turns; [notice] covers the synthetic opener and the
/// locked / error / provider-unavailable bubbles, which never reach history.
enum ChatEntryKind { user, reply, notice }

/// Backend limits on `history`.
const int kChatHistoryMaxTurns = 40;
const int kChatHistoryMaxChars = 4000;

/// Builds the `history` payload from the screen's entries (oldest first), the
/// current message NOT included.
///
/// - Notices are dropped.
/// - A user turn is kept only when the agent actually answered it (the next
///   entry is a [ChatEntryKind.reply]); a message whose request failed would
///   otherwise reappear next to its retry as two consecutive user turns.
/// - Only the last [maxTurns] turns survive, each capped at [maxChars].
List<ChatTurn> buildChatHistory(
  List<({ChatEntryKind kind, String text})> entries, {
  int maxTurns = kChatHistoryMaxTurns,
  int maxChars = kChatHistoryMaxChars,
}) {
  final turns = <ChatTurn>[];
  for (var i = 0; i < entries.length; i++) {
    final e = entries[i];
    switch (e.kind) {
      case ChatEntryKind.notice:
        continue;
      case ChatEntryKind.reply:
        turns.add(ChatTurn(ChatTurnRole.assistant, e.text));
      case ChatEntryKind.user:
        final answered = i + 1 < entries.length &&
            entries[i + 1].kind == ChatEntryKind.reply;
        if (answered) turns.add(ChatTurn(ChatTurnRole.user, e.text));
    }
  }
  final start = turns.length > maxTurns ? turns.length - maxTurns : 0;
  return [
    for (final t in turns.skip(start))
      ChatTurn(t.role, truncateUtf8(t.content, maxChars)),
  ];
}

/// Caps [s] so its UTF-8 encoding is at most [maxBytes], cutting on a rune
/// boundary. Bytes are the strictest reading of "≤ N chars" (a Go `len()`
/// check), so the result also satisfies a rune- or UTF-16-based limit.
String truncateUtf8(String s, int maxBytes) {
  if (s.length * 3 <= maxBytes) return s; // fast path: can't exceed
  if (utf8.encode(s).length <= maxBytes) return s;
  final out = StringBuffer();
  var used = 0;
  for (final rune in s.runes) {
    final ch = String.fromCharCode(rune);
    final n = utf8.encode(ch).length;
    if (used + n > maxBytes) break;
    out.write(ch);
    used += n;
  }
  return out.toString();
}

/// One tool call the agent made while producing a reply.
class AgentToolCall {
  /// Fully qualified `<toolset-slug>__<tool>` name.
  final String name;
  final bool isError;
  const AgentToolCall({required this.name, this.isError = false});

  /// The part after the first `__` (the bare tool name); the full name when
  /// there is no separator.
  String get label {
    final i = name.indexOf('__');
    if (i < 0 || i + 2 >= name.length) return name;
    return name.substring(i + 2);
  }

  /// Tolerant parse of the response's `tools` array — anything malformed is
  /// skipped rather than failing the whole reply.
  static List<AgentToolCall> listFromJson(Object? raw) {
    if (raw is! List) return const [];
    final out = <AgentToolCall>[];
    for (final e in raw) {
      if (e is! Map) continue;
      final name = e['name'];
      if (name is! String || name.trim().isEmpty) continue;
      out.add(AgentToolCall(name: name, isError: e['is_error'] == true));
    }
    return out;
  }
}

/// Stable per-mount session id so lore memory groups one conversation.
String newChatSessionId(int agentId, {DateTime? now}) =>
    'chat-$agentId-${(now ?? DateTime.now()).microsecondsSinceEpoch}';
