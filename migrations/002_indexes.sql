CREATE INDEX IF NOT EXISTS idx_illnessCases_archive_status ON illnessCases(archive_id,status) WHERE deleted_at IS NULL;
CREATE INDEX IF NOT EXISTS idx_illnessCases_creator ON illnessCases(creator_id,created_at DESC) WHERE deleted_at IS NULL;
CREATE INDEX IF NOT EXISTS idx_illnessCases_tags ON illnessCases USING gin(tags);
CREATE INDEX IF NOT EXISTS idx_comments_illnessCase_time ON comments(illnessCase_id,created_at);
CREATE INDEX IF NOT EXISTS idx_audit_archive_time ON audit_events(archive_id,created_at DESC);
CREATE INDEX IF NOT EXISTS idx_refresh_family ON refresh_tokens(family_id) WHERE revoked_at IS NULL;
