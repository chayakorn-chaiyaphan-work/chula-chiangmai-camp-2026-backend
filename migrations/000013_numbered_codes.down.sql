DROP TABLE link_previews;
ALTER TABLE camp_people DROP CONSTRAINT camp_people_code_check;
UPDATE camp_people SET code=previous_code WHERE code IS NOT NULL;
ALTER TABLE camp_people DROP COLUMN previous_code;
ALTER TABLE camp_people ADD CONSTRAINT camp_people_code_check CHECK(code ~ '^(CC|ST)-[ABCDEFGHJKMNPQRSTUVWXYZ23456789]{5}$');
