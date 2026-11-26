-- Folded city for Turkish-aware matching; filled by the app with audience.FoldTR.
ALTER TABLE users ADD COLUMN city_fold TEXT NOT NULL DEFAULT '';
CREATE INDEX users_city_fold ON users (city_fold);
