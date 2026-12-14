ALTER TABLE camp_people DROP CONSTRAINT camp_people_code_check;
ALTER TABLE camp_people ADD COLUMN previous_code text;
CREATE TABLE link_previews (
 account uuid PRIMARY KEY REFERENCES users(id) ON DELETE CASCADE,
 person uuid NOT NULL REFERENCES camp_people(id) ON DELETE CASCADE,
 code text NOT NULL,
 viewed_at timestamptz NOT NULL DEFAULT now()
);

DO $$
BEGIN
 IF EXISTS (SELECT kind FROM camp_people WHERE code IS NOT NULL GROUP BY kind HAVING count(*) > 999) THEN
  RAISE EXCEPTION 'Roster exceeds 999 numbered codes per kind';
 END IF;
END $$;

WITH numbered AS (
 SELECT id, row_number() OVER (PARTITION BY kind ORDER BY linked_at NULLS LAST,id) AS n
 FROM camp_people WHERE code IS NOT NULL
)
UPDATE camp_people p SET previous_code=p.code,
 code=CASE WHEN kind='staff' THEN 'P' ELSE 'N' END || lpad(n::text,3,'0')
FROM numbered WHERE numbered.id=p.id;

ALTER TABLE camp_people ADD CONSTRAINT camp_people_code_check CHECK (
 code IS NULL OR (right(code,3)<>'000' AND
 ((kind='staff' AND code ~ '^P[0-9]{3}$') OR (kind='participant' AND code ~ '^N[0-9]{3}$'))));
UPDATE camp_imports SET rows='[]',committed_at=now() WHERE committed_at IS NULL;
