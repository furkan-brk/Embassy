// Design-system barrel — THE single import for all UI tokens:
//
//   import 'package:agent_tale_core/tokens/ui.dart';
//
// Team decision (v3.36): no hardcoded strings (l10n), colors, or spacing
// anywhere in lib/view/ — changing a token here changes the whole app.
// Enforced by tool/check_conventions.sh gates; rules in FRONTEND_RULES.md.

export 'app_theme.dart';
export 'breakpoints.dart';
export 'colors.dart';
export 'finter.dart';
export 'l10n.dart';
export 'motion/app_transitions.dart';
export 'shape.dart';
export 'sizing.dart';
export 'spacing.dart';
export 'typography.dart';
