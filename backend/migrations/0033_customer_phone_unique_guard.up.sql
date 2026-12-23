CREATE OR REPLACE FUNCTION prevent_duplicate_customer_phone() RETURNS trigger AS $$
DECLARE normalized_phone text;
BEGIN
    IF NEW.account_type <> 'customer' OR NEW.phone IS NULL OR btrim(NEW.phone) = '' THEN RETURN NEW; END IF;
    normalized_phone := regexp_replace(NEW.phone, '[^0-9]', '', 'g');
    IF length(normalized_phone) = 12 AND left(normalized_phone, 2) = '91' THEN normalized_phone := right(normalized_phone, 10); END IF;
    IF length(normalized_phone) <> 10 OR left(normalized_phone, 1) NOT IN ('6','7','8','9') THEN
        RAISE EXCEPTION 'invalid customer mobile number' USING ERRCODE = '22023';
    END IF;
    -- Serialize writes for the same normalized phone to close the concurrent
    -- INSERT/UPDATE race that a trigger-side EXISTS check alone cannot prevent.
    PERFORM pg_advisory_xact_lock(7319, hashtext(normalized_phone));
    IF EXISTS (SELECT 1 FROM users u WHERE u.account_type='customer' AND u.id <> NEW.id
      AND regexp_replace(coalesce(u.phone,''), '[^0-9]', '', 'g') IN (normalized_phone, '91'||normalized_phone)) THEN
        RAISE EXCEPTION 'customer phone already registered' USING ERRCODE = '23505', CONSTRAINT = 'ux_customer_phone_normalized';
    END IF;
    NEW.phone := normalized_phone;
    RETURN NEW;
END;
$$ LANGUAGE plpgsql;
DROP TRIGGER IF EXISTS trg_prevent_duplicate_customer_phone ON users;
CREATE TRIGGER trg_prevent_duplicate_customer_phone BEFORE INSERT OR UPDATE OF phone, account_type ON users
FOR EACH ROW EXECUTE FUNCTION prevent_duplicate_customer_phone();
