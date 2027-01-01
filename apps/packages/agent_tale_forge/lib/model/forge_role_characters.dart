// One fixed character per agent type, for team members that are plain roles
// instead of store agents (Dungeon Master). A Merchant has the same face in
// every conversation, so nothing here is random.
import 'package:agent_tale_forge/model/forge_engine.dart';
import 'package:agent_tale_forge/model/forge_model.dart';

/// A pack preset and what the role wears or carries differently.
class _Role {
  final String preset;
  final Map<String, String?> slots;
  final Map<String, String> palette;
  const _Role(this.preset, [this.slots = const {}, this.palette = const {}]);
}

const _roles = {
  'wizard': _Role('wizard'),
  'strategist': _Role('swordmaster', {
    'outfit': 'flat_outfit_doublet_01',
    'held': 'flat_held_spyglass_01',
    'offhand': 'flat_offhand_map_01',
  }),
  'oracle': _Role(
    'mystic',
    {'held': 'flat_held_orb_01', 'offhand': null},
    {'primary': 'plum'},
  ),
  'guardian': _Role('knight'),
  'artisan': _Role(
    'wanderer',
    {
      'outfit': 'flat_outfit_apron_01',
      'cape': null,
      'held': 'flat_held_smithhammer_01',
      'offhand': null,
      'backdrop': 'flat_backdrop_forge_01',
    },
    {'primary': 'linen'},
  ),
  'bard': _Role('bard_f', {'held': 'flat_held_lute_01'}),
  'scholar': _Role('scholar'),
  'merchant': _Role('merchant'),
};

/// Types that have a fixed character.
Iterable<String> get forgeRoleTypes => _roles.keys;

/// The fixed character of [type] ("merchant"); null for an unknown type or a
/// catalogue without these presets.
ForgeSpec? forgeRoleCharacter(String type, ForgeCatalog catalog) {
  final role = _roles[type.trim().toLowerCase()];
  if (role == null) return null;
  for (final preset in catalog.presets) {
    if (preset.id != role.preset) continue;
    final base =
        forgeApplyPreset(forgeEmptySpec(catalog, 'role-$type'), preset);
    return forgeNormalize(
      base.copyWith(
        slots: {...base.slots, ...role.slots},
        palette: {...base.palette, ...role.palette},
      ),
      catalog,
    );
  }
  return null;
}
