-- A short campaign name, proposed by Claude with the rule and editable by the marketer.
-- Campaigns from before it have '' and the UI falls back to the brief's first line.
ALTER TABLE campaigns ADD COLUMN name TEXT NOT NULL DEFAULT '';
