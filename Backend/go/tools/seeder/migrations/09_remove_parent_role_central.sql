-- Central database.
-- Remove the parent role. Parents and guardians no longer sign in: their
-- details are stored with the student record in the province database.

-- Accounts that only held the parent role can no longer use the system.
UPDATE core.accounts account
SET status = 'disabled', updated_at = NOW()
WHERE account.status <> 'disabled'
  AND EXISTS (
      SELECT 1 FROM core.account_roles role
      WHERE role.account_id = account.id AND role.role_code = 'parent'
  )
  AND NOT EXISTS (
      SELECT 1 FROM core.account_roles role
      WHERE role.account_id = account.id AND role.role_code <> 'parent'
  );

UPDATE core.sessions
SET revoked_at = NOW()
WHERE revoked_at IS NULL
  AND account_id IN (SELECT id FROM core.accounts WHERE status = 'disabled');

DELETE FROM core.account_roles WHERE role_code = 'parent';
-- core.role_permissions rows of the role are removed by ON DELETE CASCADE.
DELETE FROM core.roles WHERE role_code = 'parent';
