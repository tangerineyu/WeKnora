-- Migration: 000065_knowledge_folders (rollback)
DO $$ BEGIN RAISE NOTICE '[Migration 000065 rollback] Dropping knowledge folders...'; END $$;

DROP INDEX IF EXISTS idx_knowledges_folder_id;
ALTER TABLE knowledges DROP COLUMN IF EXISTS folder_id;

DROP INDEX IF EXISTS idx_knowledge_folders_parent_name;
DROP INDEX IF EXISTS idx_knowledge_folders_parent;
DROP INDEX IF EXISTS idx_knowledge_folders_kb;
DROP TABLE IF EXISTS knowledge_folders;

DO $$ BEGIN RAISE NOTICE '[Migration 000065 rollback] knowledge folders removed'; END $$;
