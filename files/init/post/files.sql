-- A sweep may remove the bytes of a due file, so a claim succeeds only before then.
-- It checks the time after the DELETE, which can wait for a sweep that removes the bytes and then fails.
CREATE OR REPLACE FUNCTION files_claim() RETURNS trigger LANGUAGE plpgsql AS $$
DECLARE
	expires timestamptz;
BEGIN
	DELETE FROM files_due WHERE id = NEW.id AND type = NEW.type RETURNING due INTO expires;
	IF expires > clock_timestamp() THEN
		RETURN NULL;
	END IF;
	RAISE EXCEPTION 'file % has no saved bytes to claim; insert the File that Save returned, unchanged and within a day', NEW.id
		USING ERRCODE = 'foreign_key_violation';
END
$$;

CREATE OR REPLACE FUNCTION files_release() RETURNS trigger LANGUAGE plpgsql AS $$
BEGIN
	INSERT INTO files_due (id, type) VALUES (OLD.id, OLD.type);
	RETURN NULL;
END
$$;

CREATE OR REPLACE FUNCTION files_keep() RETURNS trigger LANGUAGE plpgsql AS $$
BEGIN
	RAISE EXCEPTION 'file % cannot change its id, type, size or sha256; save the new bytes as a new File', OLD.id;
END
$$;

CREATE OR REPLACE TRIGGER files_claim AFTER INSERT ON files FOR EACH ROW EXECUTE FUNCTION files_claim();
CREATE OR REPLACE TRIGGER files_release AFTER DELETE ON files FOR EACH ROW EXECUTE FUNCTION files_release();
CREATE OR REPLACE TRIGGER files_keep BEFORE UPDATE ON files FOR EACH ROW
	WHEN ((OLD.id, OLD.type, OLD.size, OLD.sha256) IS DISTINCT FROM (NEW.id, NEW.type, NEW.size, NEW.sha256))
	EXECUTE FUNCTION files_keep();
