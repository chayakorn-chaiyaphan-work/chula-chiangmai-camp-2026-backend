CREATE UNIQUE INDEX one_camp_mentor ON camp_people(group_id) WHERE kind='staff' AND group_id IS NOT NULL;
ALTER TABLE camp_people ADD COLUMN account_role text CHECK(account_role IN ('staff','admin'));
UPDATE camp_people p SET account_role=u.role FROM users u WHERE p.user_id=u.id AND p.kind='staff';
