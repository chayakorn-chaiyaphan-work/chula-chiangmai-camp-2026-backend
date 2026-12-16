DO $$ BEGIN
 IF (SELECT count(*) FROM camp_map) > 1 OR EXISTS (SELECT FROM camp_map WHERE category='activity') THEN
  RAISE EXCEPTION 'Back up and remove additional maps and activity diagrams before rollback';
 END IF;
END $$;
ALTER TABLE camp_map DROP CONSTRAINT camp_map_pkey, DROP COLUMN category,
 ADD COLUMN singleton boolean PRIMARY KEY DEFAULT true CHECK(singleton);
