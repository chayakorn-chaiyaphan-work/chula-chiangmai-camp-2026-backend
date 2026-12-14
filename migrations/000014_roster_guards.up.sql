CREATE TABLE retired_roster_codes (code text PRIMARY KEY);

CREATE FUNCTION guard_roster_identity() RETURNS trigger LANGUAGE plpgsql AS $$
BEGIN
 IF TG_OP = 'UPDATE' THEN
  DELETE FROM link_previews WHERE person = OLD.id;
  IF OLD.code IS NOT NULL AND OLD.code IS DISTINCT FROM NEW.code THEN
   INSERT INTO retired_roster_codes(code) VALUES(OLD.code);
  END IF;
 END IF;
 IF EXISTS(SELECT FROM retired_roster_codes WHERE code=NEW.code) THEN
  RAISE EXCEPTION 'retired roster code' USING ERRCODE='23505';
 END IF;
 RETURN NEW;
END;
$$;
CREATE TRIGGER guard_roster_identity BEFORE INSERT OR UPDATE ON camp_people
FOR EACH ROW EXECUTE FUNCTION guard_roster_identity();

-- Old previews lack a roster version. Require a fresh preview.
UPDATE camp_imports SET rows='[]',committed_at=now() WHERE committed_at IS NULL;
DELETE FROM link_previews;
