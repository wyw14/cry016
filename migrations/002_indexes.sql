CREATE INDEX IF NOT EXISTS idx_logRecords_pipeline_status ON logRecords(pipeline_id,status) WHERE deleted_at IS NULL;
CREATE INDEX IF NOT EXISTS idx_logRecords_creator ON logRecords(creator_id,created_at DESC) WHERE deleted_at IS NULL;
CREATE INDEX IF NOT EXISTS idx_logRecords_tags ON logRecords USING gin(tags);
CREATE INDEX IF NOT EXISTS idx_comments_logRecord_time ON comments(logRecord_id,created_at);
CREATE INDEX IF NOT EXISTS idx_audit_pipeline_time ON audit_events(pipeline_id,created_at DESC);
CREATE INDEX IF NOT EXISTS idx_refresh_family ON refresh_tokens(family_id) WHERE revoked_at IS NULL;
