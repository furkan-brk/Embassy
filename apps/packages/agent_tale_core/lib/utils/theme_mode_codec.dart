// Pure-Dart theme-variant model + string codec, kept apart from
// ThemeController so it stays unit-testable on the VM (ThemeController pulls
// local_kv_store → package:web). The string values are the persisted
// localStorage format — changing them would orphan saved preferences.

import 'package:flutter/material.dart' show Brightness, ThemeMode;

/// The app's selectable looks.
///
///  - [light]: parchment shell + Bone content.
///  - [midnight]: Midnight shell + Bone content (the default).
///  - [dark]: derived dark content.
///  - [system]: follows the OS — light → [midnight], dark → [dark].
enum AppThemeVariant { light, midnight, dark, system }

extension AppThemeVariantX on AppThemeVariant {
  /// The concrete variant actually rendered for an OS [platform] brightness
  /// ([system] resolves; the others are themselves).
  AppThemeVariant resolve(Brightness platform) => switch (this) {
        AppThemeVariant.system => platform == Brightness.dark
            ? AppThemeVariant.dark
            : AppThemeVariant.midnight,
        _ => this,
      };

  /// `MaterialApp.themeMode` for this variant. Both light-content variants
  /// render through the `theme:` slot; [system] lets Flutter pick.
  ThemeMode get materialMode => switch (this) {
        AppThemeVariant.dark => ThemeMode.dark,
        AppThemeVariant.system => ThemeMode.system,
        _ => ThemeMode.light,
      };

  /// True when the light `theme:` slot should carry the parchment palette
  /// instead of the Midnight one.
  bool get usesParchmentShell => this == AppThemeVariant.light;

  /// The next look in the one-tap chrome cycle (light → midnight → dark →
  /// light). [system] is resolved against [platform] first so the tap always
  /// changes what is on screen.
  AppThemeVariant nextInCycle(Brightness platform) =>
      switch (resolve(platform)) {
        AppThemeVariant.light => AppThemeVariant.midnight,
        AppThemeVariant.midnight => AppThemeVariant.dark,
        _ => AppThemeVariant.light,
      };
}

String serializeThemeVariant(AppThemeVariant v) => v.name;

/// Returns null for unknown values — the controller falls back to its default
/// ([AppThemeVariant.midnight]) in that case. Legacy `ThemeMode` strings
/// (`light` / `dark` / `system`) share the same spelling, so preferences
/// saved before the variants existed keep their meaning.
AppThemeVariant? parseThemeVariant(String raw) {
  for (final v in AppThemeVariant.values) {
    if (v.name == raw) return v;
  }
  return null;
}
