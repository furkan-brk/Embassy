// The fixed character of an agent type, as a face or a standing figure.
import 'package:agent_tale_forge/model/forge_model.dart';
import 'package:agent_tale_forge/model/forge_role_characters.dart';
import 'package:agent_tale_forge/service/forge_catalogs.dart';
import 'package:agent_tale_forge/view/widget/forge_avatar.dart';
import 'package:flutter/widgets.dart';

/// Head and shoulders of a pack figure on the 512 canvas.
const Rect _kBust = Rect.fromLTWH(186, 14, 140, 140);

/// Draws [forgeRoleCharacter] of [type] filling [size]: the face when [bust],
/// else the whole figure at full height with its sides cut. [fallback] shows
/// while the catalogue loads and for an unknown type.
class ForgeRolePortrait extends StatelessWidget {
  final String type;
  final Size size;
  final bool bust;
  final Widget fallback;

  const ForgeRolePortrait({
    super.key,
    required this.type,
    required this.size,
    this.bust = false,
    required this.fallback,
  });

  @override
  Widget build(BuildContext context) => FutureBuilder<ForgeCatalog>(
        future: ForgeCatalogs.main(),
        builder: (context, snap) {
          final catalog = snap.data;
          final spec =
              catalog == null ? null : forgeRoleCharacter(type, catalog);
          if (catalog == null || spec == null) return fallback;
          final side = size.longestSide;
          return SizedBox.fromSize(
            size: size,
            child: ClipRect(
              child: OverflowBox(
                maxWidth: side,
                maxHeight: side,
                child: ForgeAvatar(
                  spec: spec,
                  catalog: catalog,
                  size: side,
                  focus: bust ? _kBust : null,
                ),
              ),
            ),
          );
        },
      );
}
