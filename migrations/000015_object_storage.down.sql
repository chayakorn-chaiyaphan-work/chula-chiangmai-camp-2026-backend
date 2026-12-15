-- Fail rather than lose references to external objects.
ALTER TABLE evidence_images ALTER COLUMN content SET NOT NULL;
ALTER TABLE evidence_images DROP CONSTRAINT evidence_one_source, DROP COLUMN object_key;
