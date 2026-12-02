-- German-speaking customers. Seed turns every tenth user German, on new and older databases alike.
ALTER TABLE users DROP CONSTRAINT users_language_check;
ALTER TABLE users ADD CONSTRAINT users_language_check CHECK (language IN ('tr', 'en', 'de'));
