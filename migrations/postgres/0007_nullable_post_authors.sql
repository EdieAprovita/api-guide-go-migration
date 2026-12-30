ALTER TABLE post_likes ADD COLUMN source_index integer;

WITH indexed_likes AS (
    SELECT post_id, user_id, row_number() OVER (PARTITION BY post_id ORDER BY user_id) - 1 AS source_index
    FROM post_likes
)
UPDATE post_likes AS likes
SET source_index = indexed_likes.source_index
FROM indexed_likes
WHERE likes.post_id = indexed_likes.post_id AND likes.user_id = indexed_likes.user_id;

ALTER TABLE post_likes ALTER COLUMN source_index SET NOT NULL;
ALTER TABLE post_likes ADD CONSTRAINT post_likes_source_index_nonnegative CHECK (source_index >= 0);
ALTER TABLE post_likes DROP CONSTRAINT post_likes_pkey;
ALTER TABLE post_likes ADD CONSTRAINT post_likes_post_source_index_unique UNIQUE (post_id, source_index);
ALTER TABLE post_likes ALTER COLUMN user_id DROP NOT NULL;
ALTER TABLE post_comments ALTER COLUMN user_id DROP NOT NULL;
