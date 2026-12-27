// Browser file access for the Legend import modal: a click-to-browse dialog
// and document-level drag-and-drop. Built on `package:web` + `dart:js_interop`
// (already a dependency via wallet_service) rather than pulling in a
// file-picker package.
//
// Flutter Web paints into a canvas, so a widget cannot receive HTML drag
// events itself — the drop listeners are attached to `document` for as long as
// the modal is mounted and torn down in dispose. Validation of what comes back
// lives in the pure-Dart `view/screen/legend/import_file_validation.dart` so it
// stays unit-testable; this file only does the I/O.

import 'dart:async';
import 'dart:js_interop';

import 'package:agent_tale_core/utils/snack_bar_service.dart';
import 'package:flutter/foundation.dart';
import 'package:web/web.dart' as web;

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

/// Like [pickTextFile] but reads the chosen file as raw bytes — used for
/// binary formats such as PDF where a text read would corrupt the content.
Future<PickedFile?> pickBinaryFile({
  String accept = '.pdf,.txt,.md,.csv,.json',
}) {
  final completer = Completer<PickedFile?>();
  final input = web.HTMLInputElement()
    ..type = 'file'
    ..accept = accept;

  void finish(PickedFile? file) {
    if (!completer.isCompleted) completer.complete(file);
  }

  input.addEventListener(
    'change',
    ((web.Event _) {
      final file = input.files?.item(0);
      if (file == null) {
        finish(null);
        return;
      }
      _readBytes(file).then(
        finish,
        onError: (Object e) {
          SnackBarService.log('pickBinaryFile: read failed — $e');
          finish(null);
        },
      );
    }).toJS,
  );
  input.addEventListener('cancel', ((web.Event _) => finish(null)).toJS);
  input.click();
  return completer.future;
}

Future<PickedFile> _readBytes(web.File file) async {
  final buf = (await file.arrayBuffer().toDart).toDart;
  return PickedFile(
    name: file.name,
    size: file.size,
    bytes: buf.asUint8List(),
  );
}

/// Opens the browser's file dialog and resolves with the chosen file's
/// contents. Resolves with null when the user dismisses the dialog.
///
/// [accept] is the input's `accept` attribute — a hint to the dialog, never a
/// guarantee: a user can still force-pick anything, which is why the caller
/// must run [validateImportFile] on the result.
Future<PickedFile?> pickTextFile({String accept = '.json,application/json'}) {
  final completer = Completer<PickedFile?>();
  final input = web.HTMLInputElement()
    ..type = 'file'
    ..accept = accept;

  void finish(PickedFile? file) {
    if (!completer.isCompleted) completer.complete(file);
  }

  input.addEventListener(
    'change',
    ((web.Event _) {
      final file = input.files?.item(0);
      if (file == null) {
        finish(null);
        return;
      }
      _readFile(file).then(
        finish,
        onError: (Object e) {
          SnackBarService.log('pickTextFile: read failed — $e');
          finish(null);
        },
      );
    }).toJS,
  );

  // Fired when the dialog is dismissed without a selection. Without this the
  // returned Future would never settle and the caller's "reading" state would
  // hang forever.
  input.addEventListener('cancel', ((web.Event _) => finish(null)).toJS);

  input.click();
  return completer.future;
}

Future<PickedFile> _readFile(web.File file) async {
  final text = (await file.text().toDart).toDart;
  return PickedFile(name: file.name, size: file.size, content: text);
}

/// Document-level drag-and-drop for a single file.
///
/// The browser navigates away from the page on an unhandled drop, so
/// `dragover` must always be default-prevented while this is active — that is
/// true even over parts of the page that are not the drop zone.
class FileDropListener {
  final void Function(PickedFile file) onFile;
  final void Function(bool isOver) onDragStateChanged;

  FileDropListener({required this.onFile, required this.onDragStateChanged});

  JSFunction? _overCb;
  JSFunction? _enterCb;
  JSFunction? _leaveCb;
  JSFunction? _dropCb;

  /// dragenter/dragleave fire for every child element the pointer crosses, so
  /// a plain boolean flickers. Counting enters and leaves keeps the highlight
  /// stable for the whole drag.
  int _depth = 0;

  void start() {
    if (_overCb != null) return; // already listening

    _overCb = ((web.Event e) => e.preventDefault()).toJS;
    _enterCb = ((web.Event e) {
      e.preventDefault();
      _depth++;
      if (_depth == 1) onDragStateChanged(true);
    }).toJS;
    _leaveCb = ((web.Event e) {
      e.preventDefault();
      if (_depth > 0) _depth--;
      if (_depth == 0) onDragStateChanged(false);
    }).toJS;
    _dropCb = ((web.Event e) {
      e.preventDefault();
      _depth = 0;
      onDragStateChanged(false);
      final file = (e as web.DragEvent).dataTransfer?.files.item(0);
      if (file == null) return;
      _readFile(file).then(
        onFile,
        onError: (Object err) {
          SnackBarService.log('FileDropListener: read failed — $err');
        },
      );
    }).toJS;

    web.document.addEventListener('dragover', _overCb);
    web.document.addEventListener('dragenter', _enterCb);
    web.document.addEventListener('dragleave', _leaveCb);
    web.document.addEventListener('drop', _dropCb);
  }

  void stop() {
    if (_overCb == null) return;
    web.document.removeEventListener('dragover', _overCb);
    web.document.removeEventListener('dragenter', _enterCb);
    web.document.removeEventListener('dragleave', _leaveCb);
    web.document.removeEventListener('drop', _dropCb);
    _overCb = _enterCb = _leaveCb = _dropCb = null;
    _depth = 0;
  }
}

/// Triggers a real browser download of [content] as a file named [filename]
/// (standard Blob + object-URL + synthetic-click pattern — Flutter Web has
/// no other way to save a file to the user's disk).
void downloadTextFile(String filename, String content, String mimeType) =>
    _download(filename, content.toJS, mimeType);

/// [downloadTextFile] for binary content.
void downloadBinaryFile(String filename, Uint8List bytes, String mimeType) =>
    _download(filename, bytes.toJS, mimeType);

void _download(String filename, web.BlobPart content, String mimeType) {
  final blob = web.Blob([content].toJS, web.BlobPropertyBag(type: mimeType));
  final url = web.URL.createObjectURL(blob);
  final anchor = web.document.createElement('a') as web.HTMLAnchorElement
    ..href = url
    ..download = filename
    ..style.display = 'none';
  web.document.body!.appendChild(anchor);
  anchor.click();
  anchor.remove();
  web.URL.revokeObjectURL(url);
}
