-- Keep the previous LINE subject until unlink succeeds, even after account detachment.
CREATE TABLE line_rich_menu_state (
    subject text PRIMARY KEY,
    applied text,
    pilot boolean NOT NULL DEFAULT false,
    retry_at timestamptz NOT NULL DEFAULT '-infinity',
    revision bigint NOT NULL DEFAULT 0
);
