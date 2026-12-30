CREATE EXTENSION postgis;

CREATE TABLE users (
    id text PRIMARY KEY CHECK (id ~ '^[0-9a-f]{24}$'),
    username text NOT NULL,
    first_name text,
    last_name text,
    email text NOT NULL,
    password_hash text NOT NULL,
    role text NOT NULL,
    is_admin boolean NOT NULL DEFAULT false,
    is_active boolean NOT NULL DEFAULT true,
    is_deleted boolean NOT NULL DEFAULT false,
    photo text,
    reset_token_hash text,
    reset_token_expires_at timestamptz,
    created_at timestamptz NOT NULL,
    updated_at timestamptz NOT NULL,
    CONSTRAINT users_email_normalized CHECK (email = lower(btrim(email)))
);

CREATE UNIQUE INDEX users_email_unique ON users (email);
CREATE UNIQUE INDEX users_username_unique ON users (username);

CREATE TABLE catalog_items (
    id text PRIMARY KEY CHECK (id ~ '^[0-9a-f]{24}$'),
    kind text NOT NULL CHECK (kind IN ('Restaurant', 'Business', 'Doctor', 'Market', 'Profession', 'Recipe', 'Sanctuary')),
    author_id text NOT NULL REFERENCES users(id),
    location geography(Point, 4326),
    rating numeric(4, 2) NOT NULL DEFAULT 0 CHECK (rating BETWEEN 0 AND 5),
    num_reviews integer NOT NULL DEFAULT 0 CHECK (num_reviews >= 0),
    created_at timestamptz NOT NULL,
    updated_at timestamptz NOT NULL,
    UNIQUE (id, kind)
);

CREATE INDEX catalog_items_location_gist ON catalog_items USING gist (location);

CREATE TABLE restaurants (
    item_id text PRIMARY KEY,
    item_kind text NOT NULL DEFAULT 'Restaurant' CHECK (item_kind = 'Restaurant'),
    restaurant_name text NOT NULL,
    budget text,
    address text NOT NULL,
    contact jsonb NOT NULL DEFAULT '[]'::jsonb CHECK (jsonb_typeof(contact) = 'array'),
    cuisine text[] NOT NULL DEFAULT '{}',
    FOREIGN KEY (item_id, item_kind) REFERENCES catalog_items(id, kind)
);

CREATE TABLE businesses (
    item_id text PRIMARY KEY,
    item_kind text NOT NULL DEFAULT 'Business' CHECK (item_kind = 'Business'),
    name_place text NOT NULL,
    address text NOT NULL,
    image text,
    budget numeric,
    type_business text NOT NULL,
    contact jsonb NOT NULL DEFAULT '[]'::jsonb CHECK (jsonb_typeof(contact) = 'array'),
    hours jsonb NOT NULL DEFAULT '[]'::jsonb CHECK (jsonb_typeof(hours) = 'array'),
    FOREIGN KEY (item_id, item_kind) REFERENCES catalog_items(id, kind)
);

CREATE TABLE doctors (
    item_id text PRIMARY KEY,
    item_kind text NOT NULL DEFAULT 'Doctor' CHECK (item_kind = 'Doctor'),
    doctor_name text NOT NULL,
    address text NOT NULL,
    specialty text NOT NULL,
    contact jsonb NOT NULL DEFAULT '[]'::jsonb CHECK (jsonb_typeof(contact) = 'array'),
    FOREIGN KEY (item_id, item_kind) REFERENCES catalog_items(id, kind)
);

CREATE TABLE markets (
    item_id text PRIMARY KEY,
    item_kind text NOT NULL DEFAULT 'Market' CHECK (item_kind = 'Market'),
    market_name text NOT NULL,
    address text NOT NULL,
    type_market text NOT NULL,
    FOREIGN KEY (item_id, item_kind) REFERENCES catalog_items(id, kind)
);

CREATE TABLE professions (
    item_id text PRIMARY KEY,
    item_kind text NOT NULL DEFAULT 'Profession' CHECK (item_kind = 'Profession'),
    profession_name text NOT NULL,
    address text NOT NULL,
    specialty text NOT NULL,
    contact jsonb NOT NULL DEFAULT '[]'::jsonb CHECK (jsonb_typeof(contact) = 'array'),
    FOREIGN KEY (item_id, item_kind) REFERENCES catalog_items(id, kind)
);

CREATE TABLE recipes (
    item_id text PRIMARY KEY,
    item_kind text NOT NULL DEFAULT 'Recipe' CHECK (item_kind = 'Recipe'),
    title text NOT NULL,
    description text NOT NULL,
    instructions text NOT NULL,
    ingredients text[] NOT NULL DEFAULT '{}',
    type_dish text,
    image text,
    cooking_time integer NOT NULL CHECK (cooking_time >= 0),
    difficulty text,
    budget text,
    FOREIGN KEY (item_id, item_kind) REFERENCES catalog_items(id, kind)
);

CREATE TABLE sanctuaries (
    item_id text PRIMARY KEY,
    item_kind text NOT NULL DEFAULT 'Sanctuary' CHECK (item_kind = 'Sanctuary'),
    sanctuary_name text NOT NULL,
    address text,
    image text NOT NULL,
    type_of_sanctuary text NOT NULL,
    animals jsonb NOT NULL DEFAULT '[]'::jsonb CHECK (jsonb_typeof(animals) = 'array'),
    FOREIGN KEY (item_id, item_kind) REFERENCES catalog_items(id, kind)
);

CREATE TABLE catalog_review_entity_types (
    item_id text NOT NULL,
    catalog_kind text NOT NULL,
    entity_type text NOT NULL,
    PRIMARY KEY (item_id, entity_type),
    FOREIGN KEY (item_id, catalog_kind) REFERENCES catalog_items(id, kind),
    CHECK ((catalog_kind, entity_type) IN (
        ('Restaurant', 'Restaurant'),
        ('Business', 'Business'),
        ('Doctor', 'Doctor'),
        ('Market', 'Market'),
        ('Profession', 'Business'),
        ('Recipe', 'Recipe'),
        ('Sanctuary', 'Sanctuary')
    ))
);

CREATE TABLE reviews (
    id text PRIMARY KEY CHECK (id ~ '^[0-9a-f]{24}$'),
    author_id text NOT NULL REFERENCES users(id),
    entity_id text NOT NULL,
    entity_type text NOT NULL,
    legacy_restaurant_id text CHECK (legacy_restaurant_id IS NULL OR legacy_restaurant_id ~ '^[0-9a-f]{24}$'),
    rating smallint NOT NULL CHECK (rating BETWEEN 1 AND 5),
    title text NOT NULL,
    content text NOT NULL,
    visit_date timestamptz,
    recommended_dishes text[] NOT NULL DEFAULT '{}',
    tags text[] NOT NULL DEFAULT '{}',
    created_at timestamptz NOT NULL,
    updated_at timestamptz NOT NULL,
    FOREIGN KEY (entity_id, entity_type) REFERENCES catalog_review_entity_types(item_id, entity_type),
    UNIQUE (author_id, entity_id, entity_type)
);

CREATE INDEX reviews_entity_created_idx ON reviews (entity_id, entity_type, created_at DESC, id DESC);

CREATE TABLE review_helpful_votes (
    review_id text NOT NULL REFERENCES reviews(id),
    user_id text NOT NULL REFERENCES users(id),
    created_at timestamptz NOT NULL,
    PRIMARY KEY (review_id, user_id)
);

CREATE TABLE saved_items (
    user_id text NOT NULL REFERENCES users(id),
    item_id text NOT NULL,
    item_kind text NOT NULL CHECK (item_kind IN ('Restaurant', 'Recipe')),
    created_at timestamptz NOT NULL,
    PRIMARY KEY (user_id, item_id),
    FOREIGN KEY (item_id, item_kind) REFERENCES catalog_items(id, kind)
);

CREATE INDEX saved_items_page_idx ON saved_items (user_id, created_at DESC, item_id DESC);

CREATE TABLE posts (
    id text PRIMARY KEY CHECK (id ~ '^[0-9a-f]{24}$'),
    user_id text REFERENCES users(id),
    text text NOT NULL,
    name_snapshot text,
    avatar_snapshot text,
    post_date timestamptz,
    created_at timestamptz NOT NULL,
    updated_at timestamptz NOT NULL
);

CREATE TABLE post_likes (
    post_id text NOT NULL REFERENCES posts(id),
    user_id text NOT NULL REFERENCES users(id),
    PRIMARY KEY (post_id, user_id)
);

CREATE TABLE post_comments (
    id text PRIMARY KEY CHECK (id ~ '^[0-9a-f]{24}$'),
    post_id text NOT NULL REFERENCES posts(id),
    user_id text NOT NULL REFERENCES users(id),
    text text NOT NULL,
    name_snapshot text,
    avatar_snapshot text,
    comment_date timestamptz
);

CREATE TABLE review_reports (
    id text PRIMARY KEY CHECK (id ~ '^[0-9a-f]{24}$'),
    review_id text NOT NULL REFERENCES reviews(id),
    reporter_id text NOT NULL REFERENCES users(id),
    reason text NOT NULL,
    status text NOT NULL,
    created_at timestamptz NOT NULL,
    updated_at timestamptz NOT NULL,
    UNIQUE (review_id, reporter_id)
);

CREATE TABLE review_report_history (
    id bigint GENERATED ALWAYS AS IDENTITY PRIMARY KEY,
    report_id text NOT NULL REFERENCES review_reports(id),
    actor_id text NOT NULL REFERENCES users(id),
    status text NOT NULL,
    note text NOT NULL DEFAULT '',
    created_at timestamptz NOT NULL
);

CREATE TABLE professional_profiles (
    user_id text PRIMARY KEY REFERENCES users(id),
    contact jsonb NOT NULL DEFAULT '[]'::jsonb CHECK (jsonb_typeof(contact) = 'array'),
    skills jsonb NOT NULL DEFAULT '[]'::jsonb CHECK (jsonb_typeof(skills) = 'array'),
    experience jsonb NOT NULL DEFAULT '[]'::jsonb CHECK (jsonb_typeof(experience) = 'array'),
    education jsonb NOT NULL DEFAULT '[]'::jsonb CHECK (jsonb_typeof(education) = 'array'),
    youtube text,
    linkedin text,
    created_at timestamptz NOT NULL,
    updated_at timestamptz NOT NULL
);
