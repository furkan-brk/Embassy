// GetX controller that owns the active look ([AppThemeVariant]: light /
// midnight / dark / system). Persists the choice in localStorage so the
// user's preference survives a refresh. Default is midnight — the Kenar Notu
// design's main look.

import 'package:agent_tale_core/storage/local_kv_store.dart';
import 'package:agent_tale_core/tokens/app_theme.dart';
import 'package:agent_tale_core/utils/theme_mode_codec.dart';
import 'package:flutter/material.dart';
import 'package:get/get.dart';

class ThemeController extends GetxController {
  static const _kStorageKey = 'theme_mode_v1';

  static const AppThemeVariant defaultVariant = AppThemeVariant.midnight;

  static ThemeController get to => Get.find();

  final variant = defaultVariant.obs;

  /// `MaterialApp.theme` for the current variant (Midnight or parchment).
  ThemeData get lightSlotTheme => variant.value.usesParchmentShell
      ? AppTheme.lightTheme
      : AppTheme.midnightTheme;

  /// `MaterialApp.themeMode` for the current variant.
  ThemeMode get materialMode => variant.value.materialMode;

  @override
  void onInit() {
    super.onInit();
    _restore();
  }

  Future<void> _restore() async {
    final raw = await LocalKvStore.instance.getString(_kStorageKey);
    if (raw == null || raw.isEmpty) return;
    final restored = parseThemeVariant(raw);
    if (restored != null) variant.value = restored;
  }

  Future<void> setVariant(AppThemeVariant v) async {
    variant.value = v;
    await LocalKvStore.instance
        .setString(_kStorageKey, serializeThemeVariant(v));
  }

  /// One-tap chrome toggle: steps through the three concrete looks
  /// (see [AppThemeVariantX.nextInCycle]).
  Future<void> cycleVariant(Brightness platform) =>
      setVariant(variant.value.nextInCycle(platform));
}
