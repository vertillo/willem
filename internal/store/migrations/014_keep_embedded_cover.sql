UPDATE previews SET generation=-1
WHERE id IN (SELECT preview_id FROM preview_items WHERE json_extract(content, '$.edit.coverId')='')
  AND NOT EXISTS (SELECT 1 FROM batches WHERE preview_id=previews.id);

UPDATE drafts
SET content=json_set(json_remove(content, '$.catalogCover', '$.approvedRevision'),
                     '$.coverId', NULL, '$.keepOriginalCover', json('true'),
                     '$.version', COALESCE(json_extract(content, '$.version'), 0)+1),
    status=''
WHERE json_extract(content, '$.coverId')='';
