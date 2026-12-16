ALTER TABLE camp_map DROP COLUMN singleton,
 ADD PRIMARY KEY (version),
 ADD COLUMN category text NOT NULL DEFAULT 'camp' CHECK (category IN ('camp','activity'));
