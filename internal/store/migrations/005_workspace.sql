-- Workspace: saved segments (audience rules), brief templates and one settings row.
-- Campaigns snapshot the sender at approve, so later settings edits never touch a send.
CREATE TABLE segments (
  id BIGSERIAL PRIMARY KEY,
  name TEXT NOT NULL CHECK (length(name) BETWEEN 1 AND 60),
  rule JSONB NOT NULL,
  created_at TIMESTAMPTZ NOT NULL DEFAULT now(),
  updated_at TIMESTAMPTZ NOT NULL DEFAULT now()
);
CREATE UNIQUE INDEX segments_name_lower ON segments (lower(name));

CREATE TABLE templates (
  id BIGSERIAL PRIMARY KEY,
  name TEXT NOT NULL CHECK (length(name) BETWEEN 1 AND 60),
  brief TEXT NOT NULL CHECK (length(brief) BETWEEN 1 AND 2000),
  created_at TIMESTAMPTZ NOT NULL DEFAULT now(),
  updated_at TIMESTAMPTZ NOT NULL DEFAULT now()
);

CREATE TABLE settings (
  id BOOLEAN PRIMARY KEY DEFAULT true CHECK (id),
  workspace_name TEXT NOT NULL,
  sms_sender TEXT NOT NULL,
  email_from_name TEXT NOT NULL,
  email_from_address TEXT NOT NULL,
  updated_at TIMESTAMPTZ NOT NULL DEFAULT now()
);
INSERT INTO settings (workspace_name, sms_sender, email_from_name, email_from_address)
VALUES ('Smart Campaign Composer', 'SHOP', 'Shop', 'news@shop.example.com');

INSERT INTO templates (name, brief) VALUES
  ('Cart reminder', 'Son 30 günde sepetine ürün ekleyip alışveriş yapmayan İstanbul''daki kullanıcılara %30 indirim hatırlatması gönder. Samimi ama kısa olsun.'),
  ('Win back', 'Son 90 günde alışveriş yapmayan kullanıcılara geri dönmeleri için %15 indirim gönder. Sıcak bir dil kullan.'),
  ('New in town', 'Ankara ve İzmir''deki 25 yaş altı kullanıcılara yeni koleksiyonu duyur. Enerjik ve kısa olsun.'),
  ('English speakers', 'Send our English-speaking customers a friendly note about free shipping this weekend.');

INSERT INTO segments (name, rule) VALUES
  ('İstanbul cart abandoners', '{"conditions":[{"field":"city","op":"eq","value":"İstanbul"},{"event":"cart_add","op":"did","within_days":30}],"channels":["sms","email"],"unsupported":[]}'),
  ('Young English speakers', '{"conditions":[{"field":"age","op":"between","value":[18,30]},{"field":"language","op":"eq","value":"en"}],"channels":["email"],"unsupported":[]}');

ALTER TABLE campaigns ADD COLUMN sender JSONB;
UPDATE campaigns SET sender = (SELECT jsonb_build_object('sms_sender', sms_sender, 'email_from_name', email_from_name, 'email_from_address', email_from_address) FROM settings) WHERE status <> 'draft' AND sender IS NULL;
