// How Dungeon Master draws its members. This package may not import Forge, so
// the host app hands in a builder; without one the plain fallback is shown.
import 'package:flutter/widgets.dart';

/// Which part of the character is shown: the face beside a message or a plan
/// step, or the whole figure on a member card.
enum GmPortraitCrop { bust, full }

/// Draws the member with store agent [agentId] (0 for a plain role) and
/// character type [type]; [fallback] is the picture without Forge.
typedef GmPortraitBuilder = Widget Function(
  BuildContext context, {
  required int agentId,
  required String type,
  required Size size,
  required GmPortraitCrop crop,
  required Widget fallback,
});

class GmPortraits extends InheritedWidget {
  final GmPortraitBuilder? builder;
  const GmPortraits({super.key, required this.builder, required super.child});

  static GmPortraitBuilder? of(BuildContext context) =>
      context.dependOnInheritedWidgetOfExactType<GmPortraits>()?.builder;

  @override
  bool updateShouldNotify(GmPortraits old) => builder != old.builder;
}
