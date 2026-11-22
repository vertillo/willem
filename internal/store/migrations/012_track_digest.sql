ALTER TABLE tracks ADD COLUMN file_digest TEXT NOT NULL DEFAULT '';

UPDATE tracks SET file_digest = COALESCE((
  SELECT journal_extra->>'$.PublishedHash'
  FROM batch_items
  WHERE track_id=tracks.id AND stage='applied'
    AND content->>'$.before.revision'=tracks.revision-1
    AND content->>'$.after.root'=tracks.root
    AND content->>'$.after.relativePath'=tracks.relative_path
  LIMIT 1
), '')
WHERE EXISTS (SELECT 1 FROM batch_items WHERE track_id=tracks.id AND stage='applied');
