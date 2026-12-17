-- Local metadata stays outside the immutable, signed template definition.
CREATE TABLE IF NOT EXISTS embassy_template_workspace (
 template_id TEXT NOT NULL,
 state TEXT NOT NULL CHECK (state IN ('draft','archived')),
 definition TEXT NOT NULL,
 PRIMARY KEY (template_id,state)
);
