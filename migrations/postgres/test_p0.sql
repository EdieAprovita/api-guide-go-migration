\set ON_ERROR_STOP on

INSERT INTO users (id, username, email, password_hash, role, created_at, updated_at)
VALUES ('000000000000000000000001', 'p0-user', 'p0@example.invalid', 'synthetic-hash', 'user', now(), now());
INSERT INTO users (id, username, email, password_hash, role, created_at, updated_at)
VALUES ('000000000000000000000008', 'p0-user-2', 'p0-2@example.invalid', 'synthetic-hash', 'user', now(), now());

DO $$
BEGIN
    INSERT INTO users (id, username, email, password_hash, role, created_at, updated_at)
    VALUES ('000000000000000000000002', 'other-user', ' p0@example.invalid ', 'synthetic-hash', 'user', now(), now());
    RAISE EXCEPTION 'expected non-canonical email to fail';
EXCEPTION WHEN check_violation THEN NULL;
END;
$$;

DO $$
BEGIN
    INSERT INTO users (id, username, email, password_hash, role, created_at, updated_at)
    VALUES ('000000000000000000000002', 'other-user', 'p0@example.invalid', 'synthetic-hash', 'user', now(), now());
    RAISE EXCEPTION 'expected normalized duplicate email to fail';
EXCEPTION WHEN unique_violation THEN NULL;
END;
$$;

INSERT INTO catalog_items (id, kind, author_id, location, created_at, updated_at)
VALUES ('000000000000000000000003', 'Restaurant', '000000000000000000000001', ST_SetSRID(ST_MakePoint(-99.1332, 19.4326), 4326)::geography, now(), now());
INSERT INTO restaurants (item_id, restaurant_name, address, cuisine)
VALUES ('000000000000000000000003', 'Synthetic Café', 'Test address', ARRAY['vegan']);
INSERT INTO catalog_review_entity_types (item_id, catalog_kind, entity_type)
VALUES ('000000000000000000000003', 'Restaurant', 'Restaurant');
INSERT INTO catalog_items (id, kind, author_id, created_at, updated_at)
VALUES ('000000000000000000000006', 'Profession', '000000000000000000000001', now(), now());
INSERT INTO professions (item_id, profession_name, address, specialty)
VALUES ('000000000000000000000006', 'Synthetic profession', 'Test address', 'Test');
INSERT INTO catalog_review_entity_types (item_id, catalog_kind, entity_type)
VALUES ('000000000000000000000006', 'Profession', 'Business');

DO $$
BEGIN
    IF ST_SRID((SELECT location::geometry FROM catalog_items WHERE id = '000000000000000000000003')) <> 4326 THEN
        RAISE EXCEPTION 'unexpected location SRID';
    END IF;
    IF ST_X((SELECT location::geometry FROM catalog_items WHERE id = '000000000000000000000003')) <> -99.1332
       OR ST_Y((SELECT location::geometry FROM catalog_items WHERE id = '000000000000000000000003')) <> 19.4326 THEN
        RAISE EXCEPTION 'longitude/latitude order changed';
    END IF;
    IF NOT ST_DWithin(
        (SELECT location FROM catalog_items WHERE id = '000000000000000000000003'),
        ST_SetSRID(ST_MakePoint(-99.1331, 19.4326), 4326)::geography,
        12
    ) THEN
        RAISE EXCEPTION 'nearby point was outside expected 12m radius';
    END IF;
    IF ST_DWithin(
        (SELECT location FROM catalog_items WHERE id = '000000000000000000000003'),
        ST_SetSRID(ST_MakePoint(-99.1331, 19.4326), 4326)::geography,
        1
    ) THEN
        RAISE EXCEPTION 'nearby point unexpectedly fell inside 1m radius';
    END IF;
END;
$$;

DO $$
BEGIN
    INSERT INTO catalog_review_entity_types (item_id, catalog_kind, entity_type)
    VALUES ('000000000000000000000003', 'Restaurant', 'Recipe');
    RAISE EXCEPTION 'expected invalid kind/entityType mapping to fail';
EXCEPTION WHEN check_violation THEN NULL;
END;
$$;

INSERT INTO reviews (id, author_id, entity_id, entity_type, legacy_restaurant_id, rating, title, content, created_at, updated_at)
VALUES ('000000000000000000000004', '000000000000000000000001', '000000000000000000000003', 'Restaurant', '000000000000000000000003', 5, 'Synthetic', 'Fixture only', now(), now());
DO $$
BEGIN
    IF (SELECT legacy_restaurant_id FROM reviews WHERE id = '000000000000000000000004') <> '000000000000000000000003' THEN
        RAISE EXCEPTION 'legacy restaurant identifier was not preserved';
    END IF;
END;
$$;
INSERT INTO reviews (id, author_id, entity_id, entity_type, rating, title, content, created_at, updated_at)
VALUES ('000000000000000000000007', '000000000000000000000001', '000000000000000000000006', 'Business', 4, 'Synthetic alias', 'Fixture only', now(), now());

DO $$
BEGIN
    INSERT INTO reviews (id, author_id, entity_id, entity_type, rating, title, content, created_at, updated_at)
    VALUES ('000000000000000000000005', '000000000000000000000001', '000000000000000000000003', 'Recipe', 4, 'Wrong type', 'Fixture only', now(), now());
    RAISE EXCEPTION 'expected review entity type FK to fail';
EXCEPTION WHEN foreign_key_violation THEN NULL;
END;
$$;

INSERT INTO review_helpful_votes (review_id, user_id, created_at)
VALUES ('000000000000000000000004', '000000000000000000000001', now());
DO $$
BEGIN
    INSERT INTO review_helpful_votes (review_id, user_id, created_at)
    VALUES ('000000000000000000000004', '000000000000000000000001', now());
    RAISE EXCEPTION 'expected duplicate helpful vote to fail';
EXCEPTION WHEN unique_violation THEN NULL;
END;
$$;

INSERT INTO saved_items (user_id, item_id, item_kind, created_at)
VALUES ('000000000000000000000001', '000000000000000000000003', 'Restaurant', now());
DO $$
BEGIN
    INSERT INTO saved_items (user_id, item_id, item_kind, created_at)
    VALUES ('000000000000000000000008', '000000000000000000000003', 'Recipe', now());
    RAISE EXCEPTION 'expected saved item type FK to fail';
EXCEPTION WHEN foreign_key_violation THEN NULL;
END;
$$;
DO $$
BEGIN
    INSERT INTO saved_items (user_id, item_id, item_kind, created_at)
    VALUES ('000000000000000000000001', '000000000000000000000003', 'Restaurant', now());
    RAISE EXCEPTION 'expected duplicate saved item to fail';
EXCEPTION WHEN unique_violation THEN NULL;
END;
$$;

SELECT 'P0 PostgreSQL/PostGIS constraints passed' AS result;
