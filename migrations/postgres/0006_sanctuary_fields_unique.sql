ALTER TABLE sanctuaries ALTER COLUMN address DROP NOT NULL;
ALTER TABLE sanctuaries ADD COLUMN capacity integer NOT NULL CHECK (capacity >= 0);
ALTER TABLE sanctuaries ADD COLUMN caretakers text[] NOT NULL DEFAULT '{}';
ALTER TABLE sanctuaries ADD COLUMN contact jsonb NOT NULL DEFAULT '[]'::jsonb CHECK (jsonb_typeof(contact) = 'array');
CREATE UNIQUE INDEX sanctuaries_name_unique ON sanctuaries (sanctuary_name);
