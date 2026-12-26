-- 0024_dungeon_master_tables: Guild Master is now Dungeon Master (2026-12-23).
-- Renames in place: no rows are copied and ids keep counting. guild.Migrate
-- runs this same file before AutoMigrate, so every statement must be a no-op
-- the second time. If the old and the new table both exist it fails and
-- changes nothing; someone has to look at the rows first.

-- @postgres
ALTER TABLE IF EXISTS public.guild_master_projects RENAME TO dungeon_master_projects;
ALTER TABLE IF EXISTS public.guild_master_sessions RENAME TO dungeon_master_sessions;
ALTER TABLE IF EXISTS public.guild_master_reflections RENAME TO dungeon_master_reflections;
ALTER SEQUENCE IF EXISTS public.guild_master_projects_id_seq RENAME TO dungeon_master_projects_id_seq;
ALTER SEQUENCE IF EXISTS public.guild_master_sessions_id_seq RENAME TO dungeon_master_sessions_id_seq;
ALTER SEQUENCE IF EXISTS public.guild_master_reflections_id_seq RENAME TO dungeon_master_reflections_id_seq;
ALTER INDEX IF EXISTS public.guild_master_projects_pkey RENAME TO dungeon_master_projects_pkey;
ALTER INDEX IF EXISTS public.guild_master_sessions_pkey RENAME TO dungeon_master_sessions_pkey;
ALTER INDEX IF EXISTS public.guild_master_reflections_pkey RENAME TO dungeon_master_reflections_pkey;
ALTER INDEX IF EXISTS public.idx_guild_master_projects_lore_id RENAME TO idx_dungeon_master_projects_lore_id;
ALTER INDEX IF EXISTS public.idx_guild_master_reflections_execution_id RENAME TO idx_dungeon_master_reflections_execution_id;
ALTER INDEX IF EXISTS public.idx_guild_master_sessions_pinned RENAME TO idx_dungeon_master_sessions_pinned;
ALTER INDEX IF EXISTS public.idx_guild_master_sessions_project_id RENAME TO idx_dungeon_master_sessions_project_id;
ALTER INDEX IF EXISTS public.idx_guild_master_sessions_wallet RENAME TO idx_dungeon_master_sessions_wallet;
-- @end
