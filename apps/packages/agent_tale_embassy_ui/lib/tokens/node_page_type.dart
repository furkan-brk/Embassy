// Text styles of the External MCP pages, in the sizes of their design.
import 'package:agent_tale_core/agent_tale_core.dart';
import 'package:flutter/material.dart';

extension NodePageTypeX on BuildContext {
  NodePageType get pageType => NodePageType._(this);
}

class NodePageType {
  const NodePageType._(this._context);
  final BuildContext _context;

  AppColors get _c => _context.colors;

  TextStyle _text(
    double size,
    FontWeight weight,
    double height,
    Color color, [
    double spacing = 0,
  ]) =>
      _context.type.body.copyWith(
        fontSize: size,
        fontWeight: weight,
        height: height,
        color: color,
        letterSpacing: spacing,
      );

  TextStyle _mono(
    double size,
    FontWeight weight,
    double height,
    Color color, [
    double spacing = 0,
  ]) =>
      _context.type.mono.copyWith(
        fontSize: size,
        fontWeight: weight,
        height: height,
        color: color,
        letterSpacing: spacing,
      );

  TextStyle get title => _text(28, FontWeight.w700, 1.2, _c.textH, -.7);
  TextStyle get back => _text(13, FontWeight.w600, 1.55, _c.textM);
  TextStyle get section => _text(11, FontWeight.w700, 1.55, _c.textM, 1.4);
  TextStyle get state => _text(20, FontWeight.w700, 1.3, _c.textH);
  TextStyle get name => _text(16, FontWeight.w700, 1.55, _c.textH);
  TextStyle get body => _text(14, FontWeight.w400, 1.55, _c.textB);
  TextStyle get strong => _text(14, FontWeight.w700, 1.55, _c.textH);
  TextStyle get menu => _text(14, FontWeight.w600, 1.55, _c.textH);
  TextStyle get tag => _text(14, FontWeight.w500, 1.55, _c.success);
  TextStyle get meta => _text(13, FontWeight.w400, 1.55, _c.textM);
  TextStyle get step => _mono(13, FontWeight.w400, 22 / 13, _c.textM);
  TextStyle get id => _mono(12, FontWeight.w400, 1.55, _c.textM);
  TextStyle get code => _mono(12, FontWeight.w400, 1.65, _c.onShell);
  TextStyle get pairCode => _mono(36, FontWeight.w600, 1.2, _c.textH, 2);
}
