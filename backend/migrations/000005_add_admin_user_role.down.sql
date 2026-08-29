BEGIN;

UPDATE users
SET role = 'owner', updated_at = NOW()
WHERE role = 'admin';

ALTER TABLE users
    DROP CONSTRAINT IF EXISTS users_role_check;

ALTER TABLE users
    ADD CONSTRAINT users_role_check
    CHECK (role IN ('owner', 'cashier'));

COMMIT;
