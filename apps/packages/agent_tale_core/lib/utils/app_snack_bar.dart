// Shows a snackbar from a widget.
import 'package:agent_tale_core/utils/snack_bar_service.dart';
import 'package:agent_tale_core/widgets/line_icon.dart';
import 'package:flutter/material.dart';

/// [SnackBarService] for code that has a [BuildContext].
class AppSnackBar {
  AppSnackBar._();

  static void show(
    BuildContext context, {
    required String message,
    SnackBarKind kind = SnackBarKind.info,
    LineIconGlyph? icon,
    Duration? duration,
    SnackBarAction? action,
  }) =>
      SnackBarService.show(
        message,
        context: context,
        kind: kind,
        icon: icon,
        duration: duration,
        action: action,
      );

  static void success(
    BuildContext context,
    String message, {
    SnackBarAction? action,
  }) =>
      show(
        context,
        message: message,
        kind: SnackBarKind.success,
        action: action,
      );

  static void error(
    BuildContext context,
    String message, {
    SnackBarAction? action,
  }) =>
      show(context, message: message, kind: SnackBarKind.error, action: action);

  static void warning(
    BuildContext context,
    String message, {
    SnackBarAction? action,
  }) =>
      show(
        context,
        message: message,
        kind: SnackBarKind.warning,
        action: action,
      );

  static void info(
    BuildContext context,
    String message, {
    SnackBarAction? action,
  }) =>
      show(context, message: message, action: action);
}
