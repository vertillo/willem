DELETE FROM previews;
UPDATE drafts
SET status='', content=json_remove(content, '$.approvedRevision')
WHERE content->>'$.candidateId' IS NOT NULL;
UPDATE library_state SET generation=generation+1 WHERE slot=1 AND changes() > 0;
