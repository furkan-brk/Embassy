ALTER TABLE lore
    ADD COLUMN embed_version text NOT NULL DEFAULT '',
    ADD COLUMN indexed_embedding text NOT NULL DEFAULT '',
    ADD COLUMN vector_index text NOT NULL DEFAULT '';

ALTER TABLE lore_chunks ADD COLUMN embedding_key text NOT NULL DEFAULT '';
ALTER TABLE lore_entities ADD COLUMN embedding_key text NOT NULL DEFAULT '';
ALTER TABLE lore_skills ADD COLUMN embedding_key text NOT NULL DEFAULT '';
ALTER TABLE lore_wiki_pages ADD COLUMN embedding_key text NOT NULL DEFAULT '';
