ALTER TABLE post_comments ADD COLUMN source_index integer;

WITH indexed_comments AS (
    SELECT id,
           row_number() OVER (
               PARTITION BY post_id
               ORDER BY comment_date NULLS LAST, id
           ) - 1 AS source_index
    FROM post_comments
)
UPDATE post_comments AS comments
SET source_index = indexed_comments.source_index
FROM indexed_comments
WHERE comments.id = indexed_comments.id;

ALTER TABLE post_comments ALTER COLUMN source_index SET NOT NULL;
ALTER TABLE post_comments
    ADD CONSTRAINT post_comments_source_index_nonnegative CHECK (source_index >= 0);
ALTER TABLE post_comments
    ADD CONSTRAINT post_comments_post_source_index_unique UNIQUE (post_id, source_index);
