-- A slot unique per group protects the cap even under concurrent writes.
ALTER TABLE camp_people ADD COLUMN mentor_slot smallint;
UPDATE camp_people SET mentor_slot=1 WHERE kind='staff' AND group_id IS NOT NULL;
DROP INDEX one_camp_mentor;
ALTER TABLE camp_people ADD CONSTRAINT valid_mentor_slot CHECK (
 CASE WHEN kind='staff' AND group_id IS NOT NULL
 THEN mentor_slot IS NOT NULL AND mentor_slot BETWEEN 1 AND 3
 ELSE mentor_slot IS NULL END
), ADD CONSTRAINT unique_mentor_slot UNIQUE(group_id, mentor_slot);

CREATE FUNCTION assign_mentor_slot() RETURNS trigger LANGUAGE plpgsql AS $$
BEGIN
 NEW.mentor_slot := NULL;
 IF NEW.kind='staff' AND NEW.group_id IS NOT NULL THEN
  PERFORM 1 FROM groups WHERE id=NEW.group_id FOR UPDATE;
  SELECT slot INTO NEW.mentor_slot FROM generate_series(1,3) slot
  WHERE NOT EXISTS (SELECT FROM camp_people p WHERE p.group_id=NEW.group_id
   AND p.id<>NEW.id AND p.mentor_slot=slot)
  ORDER BY slot LIMIT 1;
  IF NEW.mentor_slot IS NULL THEN
   RAISE EXCEPTION 'mentor capacity exceeded' USING ERRCODE='23505';
  END IF;
 END IF;
 RETURN NEW;
END;
$$;
CREATE TRIGGER assign_mentor_slot BEFORE INSERT OR UPDATE OF kind,group_id,mentor_slot ON camp_people
FOR EACH ROW EXECUTE FUNCTION assign_mentor_slot();
