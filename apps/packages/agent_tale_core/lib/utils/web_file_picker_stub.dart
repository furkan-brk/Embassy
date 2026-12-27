// File picker outside the browser: none.
import 'dart:typed_data';

/// A file the user picked or dropped. [content] holds the text form (empty for
/// binary picks); [bytes] holds the raw bytes (null for text-only picks).
class PickedFile {
  final String name;
  final int size;
  final String content;
  final Uint8List? bytes;

  const PickedFile({
    required this.name,
    required this.size,
    this.content = '',
    this.bytes,
  });
}

/// Fallback stub for non-web environments (returns null).
Future<PickedFile?> pickBinaryFile({
  String accept = '.pdf,.txt,.md,.csv,.json',
}) async =>
    null;

/// Fallback stub for non-web environments (returns null).
Future<PickedFile?> pickTextFile({
  String accept = '.json,application/json',
}) async =>
    null;

/// Fallback stub for non-web environments (no-op).
void downloadTextFile(String filename, String content, String mimeType) {}

/// Fallback stub for non-web environments (no-op).
void downloadBinaryFile(String filename, Uint8List bytes, String mimeType) {}

/// Fallback stub for non-web environments (no-op).
class FileDropListener {
  final void Function(PickedFile file) onFile;
  final void Function(bool isOver) onDragStateChanged;

  FileDropListener({required this.onFile, required this.onDragStateChanged});

  void start() {}
  void stop() {}
}
