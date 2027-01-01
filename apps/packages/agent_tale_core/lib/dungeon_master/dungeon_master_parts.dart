// Dungeon Master's presentational pieces. Deliberately outside
// screen/guild/dungeon_master_screen.dart: that file reaches ApiService →
// package:web and cannot be loaded in a widget test, while everything here is
// data + callbacks and therefore testable.
//
// Design: docs/urun/tasarim/redesign-2026-07/dungeon-master.html — a 248px session
// rail, a 60px title bar, and one scrolling body that swaps between the input,
// thinking and result phases.

import 'dart:async';
import 'dart:math' show max;

import 'package:agent_tale_core/agent_tale_core.dart';
import 'package:agent_tale_core/dungeon_master/gm_portraits.dart';
import 'package:agent_tale_core/dungeon_master/guild_markdown_parser.dart';
import 'package:agent_tale_core/dungeon_master/guild_session_model.dart';
import 'package:agent_tale_core/dungeon_master/guild_suggestion_model.dart';
import 'package:agent_tale_core/dungeon_master/mention_filter.dart';
import 'package:agent_tale_core/widgets/app_pressable.dart';
import 'package:flutter/material.dart';
import 'package:flutter/services.dart';

export 'package:agent_tale_core/dungeon_master/gm_portraits.dart';

part 'parts/gm_composer.dart';
part 'parts/gm_empty_chat.dart';
part 'parts/gm_find_team.dart';
part 'parts/gm_guild_block.dart';
part 'parts/gm_messages.dart';
part 'parts/gm_plan_block.dart';
part 'parts/gm_reflections.dart';
part 'parts/gm_session_rail.dart';
part 'parts/gm_title_bar.dart';
part 'parts/gm_work_steps.dart';
part 'parts/gm_work_view.dart';

/// Session rail width from the spec.
const double kGmRailWidth = 248;

/// Shared container width for Phase 1's example-chip grid and pinned goal
/// composer, so the two sit flush with the same left/right edges instead of
/// the composer reading narrower and off-center underneath the wider chips.
const double kGmInputContainerWidth = 820;

/// Reading column of the conversation, avatar included. The transcript and
/// the message field share it, so their edges line up.
const double kGmChatColumn = 792;

/// From this width the team and the plan's lists use two columns.
const double _kGmTwoColumns = 520;

/// Side padding that centres [kGmChatColumn] in a transcript [width] wide.
double gmChatPadding(double width) =>
    max(AppSpacing.screenH(width), (width - kGmChatColumn) / 2);

Color _accentFor(String characterType) =>
    characterTypeFromString(characterType).accentColor;

String _archetypeLabel(String characterType) =>
    characterTypeFromString(characterType).displayName.toUpperCase();

// ═══════════════════════ SHELL & MODES ═══════════════════════
