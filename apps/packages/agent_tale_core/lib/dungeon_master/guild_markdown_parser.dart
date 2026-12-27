// Splits a Dungeon Master answer into headings, lists, code and text.
import 'package:flutter/foundation.dart';

enum GmMarkdownNodeType {
  heading,
  paragraph,
  unorderedList,
  orderedList,
  codeBlock,
}

@immutable
sealed class GmMarkdownNode {
  final GmMarkdownNodeType type;
  const GmMarkdownNode(this.type);
}

class GmHeadingNode extends GmMarkdownNode {
  final int level; // 1, 2, 3
  final String text;

  const GmHeadingNode({required this.level, required this.text})
      : super(GmMarkdownNodeType.heading);

  @override
  bool operator ==(Object other) =>
      identical(this, other) ||
      other is GmHeadingNode &&
          runtimeType == other.runtimeType &&
          level == other.level &&
          text == other.text;

  @override
  int get hashCode => level.hashCode ^ text.hashCode;
}

class GmCodeBlockNode extends GmMarkdownNode {
  final String language;
  final String code;

  const GmCodeBlockNode({required this.language, required this.code})
      : super(GmMarkdownNodeType.codeBlock);

  @override
  bool operator ==(Object other) =>
      identical(this, other) ||
      other is GmCodeBlockNode &&
          runtimeType == other.runtimeType &&
          language == other.language &&
          code == other.code;

  @override
  int get hashCode => language.hashCode ^ code.hashCode;
}

class GmListNode extends GmMarkdownNode {
  final bool isOrdered;
  final List<String> items;

  const GmListNode({required this.isOrdered, required this.items})
      : super(
          isOrdered
              ? GmMarkdownNodeType.orderedList
              : GmMarkdownNodeType.unorderedList,
        );

  @override
  bool operator ==(Object other) =>
      identical(this, other) ||
      other is GmListNode &&
          runtimeType == other.runtimeType &&
          isOrdered == other.isOrdered &&
          listEquals(items, other.items);

  @override
  int get hashCode => isOrdered.hashCode ^ items.hashCode;
}

class GmParagraphNode extends GmMarkdownNode {
  final String text;

  const GmParagraphNode(this.text) : super(GmMarkdownNodeType.paragraph);

  @override
  bool operator ==(Object other) =>
      identical(this, other) ||
      other is GmParagraphNode &&
          runtimeType == other.runtimeType &&
          text == other.text;

  @override
  int get hashCode => text.hashCode;
}

enum GmInlineType { text, bold, italic, code }

@immutable
class GmInlineSpan {
  final GmInlineType type;
  final String text;

  const GmInlineSpan(this.type, this.text);

  @override
  bool operator ==(Object other) =>
      identical(this, other) ||
      other is GmInlineSpan &&
          runtimeType == other.runtimeType &&
          type == other.type &&
          text == other.text;

  @override
  int get hashCode => type.hashCode ^ text.hashCode;
}

/// Pure-Dart markdown block and inline parser for Dungeon Master chat and reports.
class GuildMarkdownParser {
  static final RegExp _orderedListRegex = RegExp(r'^(\d+)\.\s+(.*)$');
  static final RegExp _headingRegex = RegExp(r'^(#{1,3})\s+(.*)$');
  static final RegExp _inlineTokenRegex = RegExp(
    r'(`(?<code>[^`\n]+)`)|(\*\*(?<bold>[^*]+)\*\*)|(__([^_]+)__)|(\*(?<italic>[^*]+)\*)|(_([^_]+)_)',
  );

  /// Parses block-level markdown structures from [markdown].
  static List<GmMarkdownNode> parse(String markdown) {
    if (markdown.isEmpty) return const [];

    final normalized = markdown.replaceAll('\r\n', '\n').replaceAll('\r', '\n');
    final rawLines = normalized.split('\n');

    final nodes = <GmMarkdownNode>[];

    bool inCodeBlock = false;
    String codeLanguage = '';
    final codeLines = <String>[];

    bool? currentListIsOrdered;
    final currentListItems = <String>[];

    final currentParagraphLines = <String>[];

    void flushParagraph() {
      if (currentParagraphLines.isNotEmpty) {
        final text = currentParagraphLines.join('\n').trim();
        if (text.isNotEmpty) {
          nodes.add(GmParagraphNode(text));
        }
        currentParagraphLines.clear();
      }
    }

    void flushList() {
      if (currentListItems.isNotEmpty && currentListIsOrdered != null) {
        nodes.add(
          GmListNode(
            isOrdered: currentListIsOrdered!,
            items: List.unmodifiable(currentListItems),
          ),
        );
        currentListItems.clear();
        currentListIsOrdered = null;
      }
    }

    for (final line in rawLines) {
      final trimmed = line.trim();

      if (trimmed.startsWith('```')) {
        if (!inCodeBlock) {
          flushParagraph();
          flushList();
          inCodeBlock = true;
          codeLanguage = trimmed.substring(3).trim();
          codeLines.clear();
        } else {
          inCodeBlock = false;
          nodes.add(
            GmCodeBlockNode(
              language: codeLanguage,
              code: codeLines.join('\n'),
            ),
          );
          codeLines.clear();
          codeLanguage = '';
        }
        continue;
      }

      if (inCodeBlock) {
        codeLines.add(line);
        continue;
      }

      if (trimmed.isEmpty) {
        flushParagraph();
        flushList();
        continue;
      }

      final headingMatch = _headingRegex.firstMatch(trimmed);
      if (headingMatch != null) {
        flushParagraph();
        flushList();
        final level = headingMatch.group(1)!.length;
        final headingText = headingMatch.group(2)!.trim();
        nodes.add(GmHeadingNode(level: level, text: headingText));
        continue;
      }

      // Check unordered list item: "- " or "* "
      if (trimmed.startsWith('- ') || trimmed.startsWith('* ')) {
        flushParagraph();
        if (currentListIsOrdered == true) {
          flushList();
        }
        currentListIsOrdered = false;
        currentListItems.add(trimmed.substring(2).trim());
        continue;
      }

      // Check ordered list item: "1. "
      final orderedMatch = _orderedListRegex.firstMatch(trimmed);
      if (orderedMatch != null) {
        flushParagraph();
        if (currentListIsOrdered == false) {
          flushList();
        }
        currentListIsOrdered = true;
        currentListItems.add(orderedMatch.group(2)!.trim());
        continue;
      }

      // Regular paragraph line
      flushList();
      currentParagraphLines.add(line);
    }

    if (inCodeBlock) {
      nodes.add(
        GmCodeBlockNode(
          language: codeLanguage,
          code: codeLines.join('\n'),
        ),
      );
    }
    flushParagraph();
    flushList();

    return List.unmodifiable(nodes);
  }

  /// Tokenizes inline formatting (bold, italic, inline code, plain text).
  static List<GmInlineSpan> parseInline(String text) {
    if (text.isEmpty) return const [];

    final spans = <GmInlineSpan>[];
    int cursor = 0;

    for (final match in _inlineTokenRegex.allMatches(text)) {
      if (match.start > cursor) {
        spans.add(
          GmInlineSpan(
            GmInlineType.text,
            text.substring(cursor, match.start),
          ),
        );
      }

      final codeContent = match.namedGroup('code');
      final boldContent = match.namedGroup('bold') ?? match.group(5);
      final italicContent = match.namedGroup('italic') ?? match.group(7);

      if (codeContent != null) {
        spans.add(GmInlineSpan(GmInlineType.code, codeContent));
      } else if (boldContent != null) {
        spans.add(GmInlineSpan(GmInlineType.bold, boldContent));
      } else if (italicContent != null) {
        spans.add(GmInlineSpan(GmInlineType.italic, italicContent));
      } else {
        spans.add(GmInlineSpan(GmInlineType.text, match.group(0)!));
      }

      cursor = match.end;
    }

    if (cursor < text.length) {
      spans.add(
        GmInlineSpan(
          GmInlineType.text,
          text.substring(cursor),
        ),
      );
    }

    return List.unmodifiable(spans);
  }
}
