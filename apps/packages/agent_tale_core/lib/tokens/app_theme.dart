// ThemeData builders (midnight / light / dark) assembled from the token files.
// Colours come only from [AppColors]; views read them via `context.colors`.

import 'package:agent_tale_core/utils/animations.dart';
import 'package:flutter/material.dart';
import 'package:google_fonts/google_fonts.dart';

import 'colors.dart';
import 'motion/app_transitions.dart';
import 'shape.dart';
import 'spacing.dart';

class AppTheme {
  /// Midnight shell + Bone content — the default look (light brightness).
  static ThemeData get midnightTheme => _build(AppColors.midnight);

  /// Parchment shell + Bone content (light brightness).
  static ThemeData get lightTheme => _build(AppColors.light);

  /// Derived dark content (dark brightness).
  static ThemeData get darkTheme => _build(AppColors.dark);

  /// A full theme for an arbitrary palette — used for shell-scoped subtrees
  /// (`AppColors.shellScoped`) so text styles and Material defaults follow
  /// the shell's colours, not only `context.colors`.
  static ThemeData forColors(AppColors c, {String? fontFamily}) =>
      _build(c, fontFamily: fontFamily);

  static ThemeData _build(AppColors c, {String? fontFamily}) {
    final isDark = c.isDark;
    final colorScheme = ColorScheme(
      brightness: c.brightness,
      primary: c.primary,
      onPrimary: c.onPrimary,
      // `gold` and `olive` sit on the same ink/Steel axis as `primary`, so the
      // on-primary colour clears 4.5:1 on both (see the contrast test).
      secondary: c.gold,
      onSecondary: c.onPrimary,
      tertiary: c.olive,
      onTertiary: c.onPrimary,
      surface: c.card,
      onSurface: c.textH,
      surfaceContainerHighest: c.card2,
      surfaceContainerHigh: c.card,
      surfaceContainer: c.surface,
      surfaceContainerLow: c.surface,
      surfaceContainerLowest: c.bg,
      outline: c.border,
      outlineVariant: c.hairline,
      error: c.error,
      onError: c.onPrimary,
      shadow: c.shadow,
    );

    return ThemeData(
      useMaterial3: true,
      pageTransitionsTheme: PageTransitionsTheme(
        builders: {
          for (final p in TargetPlatform.values)
            p: const AppPageTransitionsBuilder(),
        },
      ),
      brightness: c.brightness,
      scaffoldBackgroundColor: c.bg,
      canvasColor: c.bg,
      fontFamily: fontFamily ?? GoogleFonts.inter().fontFamily,
      colorScheme: colorScheme,
      extensions: [c],
      splashFactory: InkSparkle.splashFactory,
      focusColor: c.focusRing.withValues(alpha: 0.16),
      appBarTheme: AppBarTheme(
        backgroundColor: c.surface,
        surfaceTintColor: Colors.transparent,
        elevation: 0,
        scrolledUnderElevation: 0,
        centerTitle: false,
        titleTextStyle: TextStyle(
          color: c.textH,
          fontSize: 18,
          fontWeight: FontWeight.w600,
          letterSpacing: -0.2,
        ),
        iconTheme: IconThemeData(color: c.textB),
      ),
      cardTheme: CardThemeData(
        color: c.card,
        surfaceTintColor: Colors.transparent,
        elevation: 0,
        shadowColor: c.shadow,
        shape: RoundedRectangleBorder(
          borderRadius: BorderRadius.circular(AppRadius.lg),
          side: BorderSide(color: c.hairline),
        ),
      ),
      inputDecorationTheme: InputDecorationTheme(
        filled: true,
        fillColor: isDark ? c.surface : c.card,
        contentPadding: const EdgeInsets.symmetric(
          horizontal: AppSpacing.md,
          vertical: AppSpacing.md,
        ),
        // Control outlines use borderStrong (3:1, WCAG 1.4.11); keyboard
        // focus is the shared focus-ring colour (AppFocusRing).
        border: OutlineInputBorder(
          borderRadius: BorderRadius.circular(AppRadius.md),
          borderSide: BorderSide(color: c.borderStrong),
        ),
        enabledBorder: OutlineInputBorder(
          borderRadius: BorderRadius.circular(AppRadius.md),
          borderSide: BorderSide(color: c.borderStrong),
        ),
        focusedBorder: OutlineInputBorder(
          borderRadius: BorderRadius.circular(AppRadius.md),
          borderSide: BorderSide(color: c.focusRing, width: 2),
        ),
        errorBorder: OutlineInputBorder(
          borderRadius: BorderRadius.circular(AppRadius.md),
          borderSide: BorderSide(color: c.error),
        ),
        focusedErrorBorder: OutlineInputBorder(
          borderRadius: BorderRadius.circular(AppRadius.md),
          borderSide: BorderSide(color: c.error, width: 1.5),
        ),
        labelStyle: TextStyle(color: c.textM),
        hintStyle: TextStyle(color: c.textM),
        errorStyle: TextStyle(color: c.error, fontSize: 12),
        prefixIconColor: c.textM,
        suffixIconColor: c.textM,
      ),
      elevatedButtonTheme: ElevatedButtonThemeData(
        style: ElevatedButton.styleFrom(
          backgroundColor: c.primary,
          foregroundColor: c.onPrimary,
          disabledBackgroundColor: c.card2,
          disabledForegroundColor: c.textM,
          padding: const EdgeInsets.symmetric(
            horizontal: AppSpacing.xl,
            vertical: AppSpacing.x14,
          ),
          shape: RoundedRectangleBorder(
            borderRadius: BorderRadius.circular(AppRadius.md),
          ),
          textStyle: const TextStyle(fontSize: 14, fontWeight: FontWeight.w500),
          elevation: 0,
        ).copyWith(
          backgroundColor: WidgetStateProperty.resolveWith((s) {
            if (s.contains(WidgetState.disabled)) return c.card2;
            if (s.contains(WidgetState.hovered)) return c.primaryHover;
            return c.primary;
          }),
        ),
      ),
      outlinedButtonTheme: OutlinedButtonThemeData(
        style: OutlinedButton.styleFrom(
          foregroundColor: c.textH,
          side: BorderSide(color: c.border2),
          padding: const EdgeInsets.symmetric(
            horizontal: AppSpacing.xl,
            vertical: AppSpacing.x14,
          ),
          shape: RoundedRectangleBorder(
            borderRadius: BorderRadius.circular(AppRadius.md),
          ),
          textStyle: const TextStyle(fontSize: 14, fontWeight: FontWeight.w500),
        ),
      ),
      textButtonTheme: TextButtonThemeData(
        style: TextButton.styleFrom(
          foregroundColor: c.primaryText,
          textStyle: const TextStyle(fontSize: 14, fontWeight: FontWeight.w500),
        ),
      ),
      iconTheme: IconThemeData(color: c.textB, size: 20),
      tabBarTheme: TabBarThemeData(
        labelColor: c.textH,
        unselectedLabelColor: c.textM,
        dividerColor: c.hairline,
        indicatorColor: c.primary,
        indicatorSize: TabBarIndicatorSize.label,
        labelStyle: const TextStyle(fontSize: 14, fontWeight: FontWeight.w500),
        unselectedLabelStyle:
            const TextStyle(fontSize: 14, fontWeight: FontWeight.w500),
      ),
      dividerTheme: DividerThemeData(color: c.hairline, thickness: 1, space: 1),
      textTheme: fontFamily == null
          ? GoogleFonts.interTextTheme(_textTheme(c))
          : _textTheme(c).apply(fontFamily: fontFamily),
      chipTheme: ChipThemeData(
        backgroundColor: c.card2,
        selectedColor: c.primary.withValues(alpha: 0.12),
        side: BorderSide(color: c.hairline),
        labelStyle: TextStyle(
          color: c.textB,
          fontSize: 11,
          fontWeight: FontWeight.w500,
        ),
        shape: RoundedRectangleBorder(
          borderRadius: BorderRadius.circular(AppRadius.sm),
        ),
        padding: const EdgeInsets.symmetric(
          horizontal: AppSpacing.x10,
          vertical: AppSpacing.x4,
        ),
      ),
      // Floating surfaces: hairline edge + the single shadow-float (soft
      // elevation tinted by `shadow`), never a heavy drop shadow.
      popupMenuTheme: PopupMenuThemeData(
        color: c.elevated,
        surfaceTintColor: Colors.transparent,
        elevation: 6,
        shadowColor: c.shadow,
        shape: RoundedRectangleBorder(
          borderRadius: BorderRadius.circular(AppRadius.md),
          side: BorderSide(color: c.hairline),
        ),
        textStyle: TextStyle(color: c.textB, fontSize: 14),
      ),
      snackBarTheme: SnackBarThemeData(
        backgroundColor: c.elevated,
        contentTextStyle: TextStyle(color: c.textH),
        actionTextColor: c.primaryText,
        shape: RoundedRectangleBorder(
          borderRadius: BorderRadius.circular(AppRadius.md),
          side: BorderSide(color: c.hairline),
        ),
        behavior: SnackBarBehavior.floating,
        elevation: 6,
      ),
      tooltipTheme: TooltipThemeData(
        decoration: BoxDecoration(
          color: c.elevated,
          borderRadius: BorderRadius.circular(AppRadius.sm),
          border: Border.all(color: c.hairline),
        ),
        textStyle: TextStyle(color: c.textH, fontSize: 12),
        waitDuration: AppAnimations.tooltipWait,
      ),
      dialogTheme: DialogThemeData(
        backgroundColor: c.elevated,
        surfaceTintColor: Colors.transparent,
        elevation: 6,
        shadowColor: c.shadow,
        shape: RoundedRectangleBorder(
          borderRadius: BorderRadius.circular(AppRadius.lg),
          side: BorderSide(color: c.hairline),
        ),
        titleTextStyle: TextStyle(
          color: c.textH,
          fontSize: 20,
          fontWeight: FontWeight.w600,
          letterSpacing: -0.5,
        ),
        contentTextStyle: TextStyle(color: c.textB, fontSize: 14, height: 1.5),
      ),
      bottomSheetTheme: BottomSheetThemeData(
        backgroundColor: c.surface,
        surfaceTintColor: Colors.transparent,
        elevation: 6,
        shadowColor: c.shadow,
        shape: RoundedRectangleBorder(
          borderRadius:
              const BorderRadius.vertical(top: Radius.circular(AppRadius.xl)),
          side: BorderSide(color: c.hairline),
        ),
      ),
      progressIndicatorTheme: ProgressIndicatorThemeData(
        color: c.primary,
        linearTrackColor: c.card2,
      ),
      switchTheme: SwitchThemeData(
        thumbColor: WidgetStateProperty.resolveWith(
          (s) => s.contains(WidgetState.selected) ? c.onPrimary : c.textM,
        ),
        trackColor: WidgetStateProperty.resolveWith(
          (s) => s.contains(WidgetState.selected) ? c.primary : c.card2,
        ),
        trackOutlineColor: WidgetStateProperty.all(c.borderStrong),
      ),
      scrollbarTheme: ScrollbarThemeData(
        thumbColor: WidgetStateProperty.resolveWith((states) {
          if (states.contains(WidgetState.hovered) ||
              states.contains(WidgetState.dragged)) {
            return c.border2;
          }
          return c.border;
        }),
        trackColor: WidgetStateProperty.all(Colors.transparent),
        thickness: WidgetStateProperty.resolveWith((states) {
          if (states.contains(WidgetState.hovered)) return 8.0;
          return 4.0;
        }),
        radius: const Radius.circular(AppRadius.xxs),
        thumbVisibility: WidgetStateProperty.all(false),
        interactive: true,
      ),
    );
  }

  /// Tail & Tale type scale (Inter). Editorial roles map onto Material slots:
  /// h1 → displayLarge, h2 → headlineLarge, h3 → headlineSmall,
  /// lead → titleLarge size, body → bodyLarge, body-sm → bodyMedium,
  /// ui → labelLarge. Slots with no Tail & Tale counterpart (displayMedium,
  /// headlineMedium, titleMedium/Small, labelMedium/Small, bodySmall) keep
  /// their previous size so dense components don't reflow.
  static TextTheme _textTheme(AppColors c) => TextTheme(
        // h1 — 40 / 700 / -1px / 1.1
        displayLarge: TextStyle(
          color: c.textH,
          fontSize: 40,
          fontWeight: FontWeight.w700,
          height: 1.1,
          letterSpacing: -1,
        ),
        displayMedium: TextStyle(
          color: c.textH,
          fontSize: 32,
          fontWeight: FontWeight.w700,
          height: 1.1,
          letterSpacing: -0.8,
        ),
        // h2 — 28 / 600 / -0.7px / 1.2
        headlineLarge: TextStyle(
          color: c.textH,
          fontSize: 28,
          fontWeight: FontWeight.w600,
          height: 1.2,
          letterSpacing: -0.7,
        ),
        headlineMedium: TextStyle(
          color: c.textH,
          fontSize: 24,
          fontWeight: FontWeight.w600,
          height: 1.2,
          letterSpacing: -0.6,
        ),
        // h3 — 20 / 600 / -0.5px / 1.3
        headlineSmall: TextStyle(
          color: c.textH,
          fontSize: 20,
          fontWeight: FontWeight.w600,
          height: 1.3,
          letterSpacing: -0.5,
        ),
        titleLarge: TextStyle(
          color: c.textH,
          fontSize: 18,
          fontWeight: FontWeight.w600,
          height: 1.3,
          letterSpacing: -0.3,
        ),
        titleMedium: TextStyle(
          color: c.textH,
          fontSize: 15,
          fontWeight: FontWeight.w600,
          height: 1.35,
        ),
        titleSmall: TextStyle(
          color: c.textB,
          fontSize: 13,
          fontWeight: FontWeight.w600,
          height: 1.35,
        ),
        // ui — 14 / 500 / 1.2
        labelLarge: TextStyle(
          color: c.textH,
          fontSize: 14,
          fontWeight: FontWeight.w500,
          height: 1.2,
        ),
        labelMedium: TextStyle(
          color: c.textB,
          fontSize: 12,
          fontWeight: FontWeight.w500,
          letterSpacing: 0.2,
        ),
        labelSmall: TextStyle(
          color: c.textM,
          fontSize: 10.5,
          fontWeight: FontWeight.w600,
          letterSpacing: 0.6,
        ),
        // body — 16 / 400 / 1.6
        bodyLarge: TextStyle(color: c.textB, fontSize: 16, height: 1.6),
        // body-sm — 14 / 400. This is the default `Text` style, so it keeps a
        // UI line height (1.45); reading copy gets 1.6 via `context.type.body`.
        bodyMedium: TextStyle(color: c.textB, fontSize: 14, height: 1.45),
        bodySmall: TextStyle(color: c.textM, fontSize: 12, height: 1.4),
      );
}
