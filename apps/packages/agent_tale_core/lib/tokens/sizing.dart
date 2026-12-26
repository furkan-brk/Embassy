// Fixed component dimensions (NOT spacing): sidebar widths, tap targets,
// insets. Single tunable source; router and screens read from here.

import 'shape.dart';

class AppSizing {
  /// Expanded shell sidebar (Kenar Notu `KSidebar`: 256px). Single source —
  /// router and shell read this.
  static const navSidebar = 256.0;

  /// Collapsed icon-rail width of the shell sidebar (`KSidebar`: 72px).
  static const navRail = 72.0;

  /// Expanded assistant column on the right of the shell (`KAssistant`).
  static const assistantPanel = 320.0;

  /// Collapsed assistant column — bell + open button only.
  static const assistantRail = 64.0;

  /// Vertical gap between the shell and the rounded page (top and bottom
  /// margin of the page frame).
  static const shellPageGap = 8.0;
  static const catSidebar = 200.0;
  static const filterSidebar = 260.0;
  static const cardRadius = AppRadius.lg;
  static const inputRadius = AppRadius.md;
  static const minTapTarget = 44.0;

  /// Round button floating over a page (Embassy's Dungeon Master).
  static const floatingAction = 56.0;

  /// Height of every control in the top bar — the search field, the credits
  /// chip and the three boxed icon buttons (header-v2 mock: 40px). One token
  /// so the row can never drift back into the mismatched 36/40/48 mix it had
  /// before (the un-boxed assistant IconButton silently contributed a 48px
  /// Material tap target and set the bar's height on its own).
  static const topBarControl = 40.0;

  /// Height of a one-line filter control ([FilterMenuButton]).
  static const filterControl = 36.0;

  /// Height of the app-chrome bars: the sidebar's brand row (Kenar Notu:
  /// 72px) and the narrow layout's top bar. Both read this one value so
  /// their bottom rules always form one line.
  static const shellBar = 72.0;

  /// Notifications slide-over panel max width (design: `min(380px, 100%)`).
  static const notifPanel = 380.0;

  /// Breathing room at the end of narrow (<768px) scroll content. The shell's
  /// bottom nav sits OUTSIDE the content area (Scaffold.bottomNavigationBar in
  /// _NarrowLayout), so content never slides under it — this is comfort
  /// padding so the last card isn't glued to the nav, not an overlap fix.
  static const mobileNavBarInset = 72.0;

  /// Max height of an inline, scrollable pick-list embedded in a form (the MCP
  /// import tool picker, the agent tool-grant sub-selection). Keeps the submit
  /// button reachable when a server exposes dozens of tools.
  static const inlinePickListMax = 240.0;

  /// Module page content caps (ModulePage). Every page shares the centred
  /// `pageMaxWide` frame and starts at its left edge; `pageMax` (detail /
  /// form pages) only trims the right side. Sidebar list pages (Discover,
  /// Collection, Guilds, Tales, Lore, …) use `pageMaxWide`.
  static const pageMax = 1160.0;
  static const pageMaxWide = 1340.0;

  /// Max width of a page lede / subtitle paragraph (redesign-2026-10 spec).
  static const ledeMax = 640.0;

  /// Left list column of a master-detail module page (Lore).
  static const masterListWidth = 240.0;

  /// Default width cap of a modal bottom sheet (`AppSheet.show`) — on a wide
  /// window the sheet stays a readable column instead of a full-width strip.
  static const sheetMax = 560.0;

  /// Reading column of a chat surface: the message list and the composer
  /// (agent chat, guild room) share this cap so they line up.
  static const chatColumnMax = 760.0;

  /// Height of a list page's toolbar control next to its search field
  /// (`AppSortButton` on Collection and Guilds).
  static const toolbarControl = 48.0;

  /// Width of a compact select in a list row's trailing slot (Settings →
  /// browser notifications per-category mode).
  static const rowSelect = 150.0;
}
