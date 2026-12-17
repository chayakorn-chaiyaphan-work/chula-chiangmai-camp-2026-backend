-- Refuse rollback until extra assignments have been explicitly moved.
CREATE UNIQUE INDEX one_camp_mentor ON camp_people(group_id) WHERE kind='staff' AND group_id IS NOT NULL;
DROP TRIGGER assign_mentor_slot ON camp_people;
DROP FUNCTION assign_mentor_slot();
ALTER TABLE camp_people DROP COLUMN mentor_slot;
