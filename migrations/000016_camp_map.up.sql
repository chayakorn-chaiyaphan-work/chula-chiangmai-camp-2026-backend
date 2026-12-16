CREATE TABLE camp_map (
 singleton boolean PRIMARY KEY DEFAULT true CHECK(singleton),
 version uuid NOT NULL DEFAULT gen_random_uuid(),
 mime text NOT NULL CHECK(mime IN ('image/jpeg','image/png')),
 content bytea NOT NULL CHECK(octet_length(content) BETWEEN 1 AND 8388608),
 updated_at timestamptz NOT NULL DEFAULT now()
);
