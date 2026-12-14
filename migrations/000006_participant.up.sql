CREATE VIEW camp_rank AS
SELECT g.id, sum(coalesce(e.points,0)) total, dense_rank() OVER(ORDER BY sum(coalesce(e.points,0)) DESC) AS rank
FROM groups g LEFT JOIN score_events e ON e.group_id=g.id GROUP BY g.id;
CREATE TABLE camp_posts (
 id uuid PRIMARY KEY DEFAULT gen_random_uuid(), content jsonb NOT NULL,
 author uuid REFERENCES users(id), published_at timestamptz, created_at timestamptz DEFAULT now(),
 delivery text NOT NULL DEFAULT 'none', recipient_count int NOT NULL DEFAULT 0
);
INSERT INTO camp_posts(id,content,author,published_at,created_at,delivery)
SELECT id,jsonb_build_object('title',title,'message',message,'status',CASE WHEN published_at IS NULL THEN 'draft' ELSE 'published' END,
'audience',CASE WHEN audience='group' THEN 'groups' ELSE audience END,'audienceGroupIds',jsonb_build_array(target_group_id),'sendLine',true,'pinned',false),
created_by,published_at,created_at,delivery_status FROM announcements;
