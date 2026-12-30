DO $$
BEGIN
    IF EXISTS (
        SELECT 1
        FROM users
        WHERE reset_token_hash IS NOT NULL
        GROUP BY reset_token_hash
        HAVING count(*) > 1
    ) THEN
        RAISE EXCEPTION 'duplicate password reset token hashes must be resolved before migration 0008';
    END IF;
END;
$$;

CREATE UNIQUE INDEX users_reset_token_hash_unique
    ON users (reset_token_hash)
    WHERE reset_token_hash IS NOT NULL;
