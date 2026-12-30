ALTER TABLE professional_profiles ADD COLUMN id text;
UPDATE professional_profiles SET id = user_id WHERE id IS NULL;
ALTER TABLE professional_profiles ALTER COLUMN id SET NOT NULL;
ALTER TABLE professional_profiles ADD CONSTRAINT professional_profiles_id_check CHECK (id ~ '^[0-9a-f]{24}$');
ALTER TABLE professional_profiles DROP CONSTRAINT professional_profiles_pkey;
ALTER TABLE professional_profiles ADD CONSTRAINT professional_profiles_pkey PRIMARY KEY (id);

ALTER TABLE professional_profiles ADD COLUMN social jsonb;
UPDATE professional_profiles
SET social = CASE
    WHEN NULLIF(btrim(youtube), '') IS NULL AND NULLIF(btrim(linkedin), '') IS NULL THEN '[]'::jsonb
    ELSE jsonb_build_array(jsonb_strip_nulls(jsonb_build_object(
        'youtube', NULLIF(btrim(youtube), ''),
        'linkedin', NULLIF(btrim(linkedin), '')
    )))
END;
ALTER TABLE professional_profiles ALTER COLUMN social SET DEFAULT '[]'::jsonb;
ALTER TABLE professional_profiles ALTER COLUMN social SET NOT NULL;
ALTER TABLE professional_profiles ADD CONSTRAINT professional_profiles_social_array_check CHECK (jsonb_typeof(social) = 'array');

ALTER TABLE professional_profiles ADD COLUMN profile_date timestamptz;
UPDATE professional_profiles SET profile_date = created_at WHERE profile_date IS NULL;
ALTER TABLE professional_profiles ALTER COLUMN profile_date SET DEFAULT now();
ALTER TABLE professional_profiles ALTER COLUMN profile_date SET NOT NULL;

ALTER TABLE professional_profiles ADD COLUMN reviews text[] NOT NULL DEFAULT '{}';
ALTER TABLE professional_profiles ADD COLUMN rating numeric(4,2) NOT NULL DEFAULT 0 CHECK (rating >= 0 AND rating <= 5);
ALTER TABLE professional_profiles ADD COLUMN num_reviews integer NOT NULL DEFAULT 0 CHECK (num_reviews >= 0);
