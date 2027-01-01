-- What happened while an answer was made (roles called, thinking, reads), as a
-- JSON list. The events of a plan step are in the session's suggestion.
ALTER TABLE embassy_gm_messages ADD COLUMN events TEXT NOT NULL DEFAULT '';
