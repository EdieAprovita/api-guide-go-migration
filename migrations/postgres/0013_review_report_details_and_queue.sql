ALTER TABLE review_reports ADD COLUMN details text NOT NULL DEFAULT '';
CREATE INDEX review_reports_queue_idx ON review_reports (status, created_at DESC, id DESC);
