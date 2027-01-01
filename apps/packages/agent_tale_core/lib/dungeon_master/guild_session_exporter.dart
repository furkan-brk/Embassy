// Exports a Dungeon Master session as text.
import 'package:agent_tale_core/dungeon_master/guild_session_model.dart';
import 'package:agent_tale_core/dungeon_master/guild_suggestion_model.dart';

/// Pure-Dart session exporter that compiles goal, team, plan, risks, criteria,
/// reflections, and conversation history into a structured Markdown document.
class GuildSessionExporter {
  static String generateMarkdown({
    required String title,
    required int sessionId,
    String? projectName,
    String? goal,
    GuildSuggestionModel? suggestion,
    List<GuildSessionReflection> reflections = const [],
    List<GuildSessionMessage> messages = const [],
  }) {
    final b = StringBuffer();
    b.writeln('# Dungeon Master Session: $title\n');
    b.writeln('- **Session ID**: #$sessionId');
    if (projectName != null && projectName.trim().isNotEmpty) {
      b.writeln('- **Project**: ${projectName.trim()}');
    }
    b.writeln(
      '- **Exported**: ${DateTime.now().toUtc().toIso8601String().split('T').first}\n',
    );
    b.writeln('---\n');

    if (goal != null && goal.trim().isNotEmpty) {
      b.writeln('## 🎯 Goal\n');
      b.writeln('${goal.trim()}\n');
      b.writeln('---\n');
    }

    if (suggestion != null) {
      if (suggestion.team.isNotEmpty) {
        b.writeln('## 👥 Proposed Agent Team\n');
        for (var i = 0; i < suggestion.team.length; i++) {
          final m = suggestion.team[i];
          b.writeln('### ${i + 1}. ${m.title} (`${m.characterType}`)');
          if (m.role.isNotEmpty) b.writeln('- **Role**: ${m.role}');
          if (m.reason.isNotEmpty) b.writeln('- **Reason**: ${m.reason}');
          if (m.confidence > 0) {
            b.writeln(
              '- **Confidence**: ${(m.confidence * 100).toInt()}%',
            );
          }
          b.writeln(
            '- **Agent ID**: ${m.hasAgent ? "#${m.agentId}" : "Archetype Slot"}\n',
          );
        }
        b.writeln('---\n');
      }

      if (suggestion.plan.isNotEmpty) {
        b.writeln('## 📋 Action Plan & Execution Steps\n');
        for (final p in suggestion.plan) {
          final descPart = p.description.isNotEmpty ? ': ${p.description}' : '';
          final owner = suggestion.team
              .where((m) => p.owner.isNotEmpty && m.characterType == p.owner)
              .firstOrNull;
          final ownerPart = owner == null ? '' : ' _(${owner.title})_';
          b.writeln('${p.step}. **${p.title}**$ownerPart$descPart');
          if (p.result.isNotEmpty) {
            b.writeln('\n   ${p.result.replaceAll('\n', '\n   ')}\n');
          }
        }
        b.writeln('\n---\n');
      }

      if (suggestion.risks.isNotEmpty) {
        b.writeln('## 🛡️ Key Risks & Mitigations\n');
        for (final r in suggestion.risks) {
          b.writeln('- ⚠️ $r');
        }
        b.writeln('\n---\n');
      }

      if (suggestion.successCriteria.isNotEmpty) {
        b.writeln('## ✅ Success Criteria\n');
        for (final sc in suggestion.successCriteria) {
          b.writeln('- [ ] $sc');
        }
        b.writeln('\n---\n');
      }
    }

    if (reflections.isNotEmpty) {
      b.writeln('## 🪞 Post-Execution Reflections\n');
      for (final r in reflections) {
        b.writeln('- **Execution #${r.executionId}**: ${r.summary}');
      }
      b.writeln('\n---\n');
    }

    if (messages.isNotEmpty) {
      b.writeln('## 💬 Conversation Transcript\n');
      for (final m in messages) {
        final author = m.role == 'user'
            ? 'User'
            : (m.agentTitle.isNotEmpty ? m.agentTitle : 'Dungeon Master');
        b.writeln('### **$author**');
        b.writeln('${m.content}\n');
      }
    }

    return b.toString();
  }
}
