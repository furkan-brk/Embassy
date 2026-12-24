// Dungeon Master's small dialogs on the node: rename, project, move.
import 'package:agent_tale_core/agent_tale_core.dart';
import 'package:agent_tale_core/dungeon_master/guild_session_model.dart';
import 'package:flutter/material.dart';
import 'package:flutter/services.dart';

/// Longest title or project name, and longest instructions, the node stores.
const _titleMax = 120;
const _instructionsMax = 1000;

/// The new title, or null when cancelled, empty or unchanged.
Future<String?> askGuildSessionTitle(BuildContext context, String title) async {
  final l = context.l10n;
  final fields = await _askFields(
    context,
    title: l.dungeonMasterSessionsRenameTitle,
    icon: LineIconGlyph.pencil,
    fields: [(l.dungeonMasterSessionsRenameTitle, '', title, _titleMax)],
  );
  return fields == null || fields.first == title ? null : fields.first;
}

/// A new project, or changes to [project]; null when cancelled or unnamed.
Future<({String name, String instructions})?> askGuildProject(
  BuildContext context,
  DungeonMasterProject? project,
) async {
  final l = context.l10n;
  final fields = await _askFields(
    context,
    title: project == null ? l.gmProjectNewTitle : l.gmEditProject,
    icon: LineIconGlyph.folder,
    fields: [
      (
        l.gmProjectNameLabel,
        l.gmProjectNameHint,
        project?.name ?? '',
        _titleMax,
      ),
      (
        l.gmProjectInstructionsLabel,
        l.gmProjectInstructionsHint,
        project?.description ?? '',
        _instructionsMax,
      ),
    ],
  );
  return fields == null ? null : (name: fields[0], instructions: fields[1]);
}

/// The chosen project id, 0 for "no project", null when cancelled.
Future<int?> pickGuildProject(
  BuildContext context,
  List<DungeonMasterProject> projects,
  int? current,
) =>
    showAppDialog<int>(
      context: context,
      builder: (ctx) => AppDialog(
        title: current == null
            ? ctx.l10n.gmMoveToProject
            : ctx.l10n.gmChangeProject,
        icon: LineIconGlyph.folder,
        content: SizedBox(
          width: AppSizing.sheetMax,
          child: SingleChildScrollView(
            child: Column(
              mainAxisSize: MainAxisSize.min,
              crossAxisAlignment: CrossAxisAlignment.stretch,
              children: [
                if (projects.isEmpty) Text(ctx.l10n.gmProjectsEmpty),
                for (final p in projects)
                  ListTile(
                    leading: const LineIcon(LineIconGlyph.folder, size: 16),
                    title: Text(p.name),
                    selected: p.id == current,
                    onTap: () => Navigator.pop(ctx, p.id),
                  ),
                if (current != null)
                  ListTile(
                    leading: const LineIcon(LineIconGlyph.close, size: 16),
                    title: Text(ctx.l10n.gmRemoveFromProject),
                    onTap: () => Navigator.pop(ctx, 0),
                  ),
              ],
            ),
          ),
        ),
        actions: [
          DialogAction(
            label: ctx.l10n.commonCancel,
            onPressed: () => Navigator.pop(ctx),
          ),
        ],
      ),
    );

/// Text fields as (label, hint, value, limit); the first one is required and
/// the rest are multi-line. Returns the trimmed values.
Future<List<String>?> _askFields(
  BuildContext context, {
  required String title,
  required LineIconGlyph icon,
  required List<(String, String, String, int)> fields,
}) async {
  final values = [for (final f in fields) f.$3];
  final saved = await showAppDialog<bool>(
    context: context,
    builder: (ctx) => AppDialog(
      title: title,
      icon: icon,
      content: SingleChildScrollView(
        child: Column(
          mainAxisSize: MainAxisSize.min,
          crossAxisAlignment: CrossAxisAlignment.stretch,
          children: [
            for (final (i, (label, hint, value, limit)) in fields.indexed) ...[
              if (i > 0) const Gap(AppSpacing.x12),
              Semantics(
                textField: true,
                label: label,
                child: AppTextField(
                  initialValue: value,
                  autofocus: i == 0,
                  maxLines: i == 0 ? 1 : 4,
                  hint: hint,
                  inputFormatters: [LengthLimitingTextInputFormatter(limit)],
                  onChanged: (v) => values[i] = v,
                ),
              ),
            ],
          ],
        ),
      ),
      actions: [
        DialogAction(
          label: ctx.l10n.commonCancel,
          onPressed: () => Navigator.pop(ctx, false),
        ),
        DialogAction(
          label: ctx.l10n.commonSave,
          isPrimary: true,
          onPressed: () => Navigator.pop(ctx, true),
        ),
      ],
    ),
  );
  final out = [for (final v in values) v.trim()];
  return saved != true || out.first.isEmpty ? null : out;
}
