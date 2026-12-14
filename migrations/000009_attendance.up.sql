CREATE TABLE rounds(id uuid PRIMARY KEY DEFAULT gen_random_uuid(),camp_day int NOT NULL,label text NOT NULL,starts_at timestamptz NOT NULL);
CREATE TABLE checkins(id uuid PRIMARY KEY DEFAULT gen_random_uuid(),round_id uuid REFERENCES rounds(id) NOT NULL,person uuid REFERENCES camp_people(id) NOT NULL,actor uuid REFERENCES users(id),created_at timestamptz DEFAULT now(),cancelled_at timestamptz,cancelled_by uuid REFERENCES users(id));
CREATE UNIQUE INDEX active_checkin ON checkins(round_id, person) WHERE cancelled_at IS NULL;
CREATE TABLE presence_events(id bigserial PRIMARY KEY,person uuid REFERENCES camp_people(id) NOT NULL,actor uuid REFERENCES users(id),status text NOT NULL,note text,created_at timestamptz DEFAULT clock_timestamp(),checkin uuid REFERENCES checkins(id));
CREATE INDEX presence_latest ON presence_events(person,id DESC);
CREATE VIEW people_status AS SELECT p.*,g.name group_name,coalesce(u.picture_url,'') picture,
 concat_ws(' ',p.profile->>'firstName',p.profile->>'lastName') full_name,
 coalesce(e.status,CASE WHEN p.kind='participant' THEN 'not_arrived' END) presence,e.note,e.created_at presence_time,e.checkin,who.display_name updated_by
 FROM camp_people p LEFT JOIN groups g ON g.id=p.group_id LEFT JOIN users u ON u.id=p.user_id
 LEFT JOIN LATERAL (SELECT pe.* FROM presence_events pe LEFT JOIN checkins ch ON pe.checkin=ch.id WHERE pe.person=p.id AND ch.cancelled_at IS NULL ORDER BY pe.id DESC LIMIT 1) e ON true
 LEFT JOIN users who ON who.id=e.actor;
