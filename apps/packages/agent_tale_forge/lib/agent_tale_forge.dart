/// Forge katmanlı karakter paketi: motor (lib/model, saf Dart), editör durumu
/// ([ForgeController]), katalog/görsel yükleme ve [ForgeAvatar].
///
/// Editör arayüzü bilerek bu pakette değil: uygulamanın kendi bileşenleriyle
/// (Agent Tale'de agent_tale_marketplace_ui) kurulur.
library agent_tale_forge;

// Controllers
export 'controller/forge_controller.dart';
// Models (motor — Flutter'a bağımlı OLMAMALI, `package:flutter` import etme)
export 'model/forge_agents.dart';
export 'model/forge_ai.dart';
export 'model/forge_engine.dart';
export 'model/forge_model.dart';
export 'model/forge_pack_agents.dart';
export 'model/forge_rig.dart';
export 'model/forge_role_characters.dart';
// Services
export 'service/forge_catalogs.dart';
export 'service/forge_images.dart';
// Widgets
export 'view/widget/forge_avatar.dart';
export 'view/widget/forge_png_avatar.dart';
export 'view/widget/forge_role_portrait.dart';
