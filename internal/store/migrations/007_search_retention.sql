ALTER TABLE search_tracks ADD COLUMN searched_at INTEGER NOT NULL DEFAULT 0;
CREATE INDEX search_cache_age ON search_tracks(searched_at) WHERE results IS NOT NULL;
UPDATE drafts SET content=json_set(content,'$.candidateTags',json('{}'),'$.candidateDurationMs',0) WHERE provider='Spotify';
