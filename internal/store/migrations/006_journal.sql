ALTER TABLE batches ADD COLUMN reserved INTEGER NOT NULL DEFAULT 0;
CREATE INDEX batches_completion ON batches(completed_at);
ALTER TABLE batch_items ADD COLUMN journal_extra TEXT NOT NULL DEFAULT '{}';
