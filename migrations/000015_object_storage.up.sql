ALTER TABLE evidence_images
 ALTER COLUMN content DROP NOT NULL,
 ADD COLUMN object_key text UNIQUE,
 ADD CONSTRAINT evidence_one_source CHECK ((content IS NULL) <> (object_key IS NULL));
