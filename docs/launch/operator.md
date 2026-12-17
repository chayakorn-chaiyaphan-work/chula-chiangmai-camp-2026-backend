# LINE enrollment and administrator recovery

The database operator performs these steps in a private psql session with a named database account. Never grant a role based on an N or P code, a display name or a screenshot. Do not send LINE tokens to an operator.

1. Verify the approved roster and person's identity in person. Have the person sign in on their own device. Confirm the account UUID from the authenticated /api/me response, and independently check its LINE subject against the approved assignment in the private database session. Stop if the identity cannot be verified. Use an active, unlinked account.
2. Run psql with history disabled and a trusted database connection. Check the database and host with \conninfo. From the repository root load the temporary, session-scoped function using the commands below. Use \prompt to avoid placing identifiers in shell history.

~~~sql
\set ON_ERROR_STOP on
\i deploy/enroll.sql
\prompt 'Account UUID: ' uid
\prompt 'Verified LINE subject: ' subject
~~~

3. Choose exactly one operation. For staff, import the staff record first, then verify the roster UUID, departments, and assigned group. Public check-in codes are never arguments. The first admin can be created before the roster exists.

~~~sql
-- Staff enrollment outside REGISTRATION and CHAIR
\prompt 'Approved staff roster UUID: ' rid
SELECT pg_temp.camp_enroll('staff', :'uid', :'subject', :'rid');

-- For verified REGISTRATION use registration-admin. For CHAIR use chair-admin instead.
-- Supply rid from the approved staff roster UUID, never from a public code.
SELECT pg_temp.camp_enroll('registration-admin', :'uid', :'subject', :'rid');

-- First administrator only
SELECT pg_temp.camp_enroll('bootstrap', :'uid', :'subject');

-- Emergency replacement using a new, verified account
SELECT pg_temp.camp_enroll('recover', :'uid', :'subject');

-- After confirming the replacement can sign in, re-prompt for the OLD account
\prompt 'Old administrator UUID: ' old_uid
\prompt 'Old LINE subject: ' old_subject
SELECT pg_temp.camp_enroll('disable-admin', :'old_uid', :'old_subject');
~~~

4. Verify the operator entry in camp_audit. A repeat assignment returns unchanged. Sign in again to obtain a fresh session. For staff revocation use Admin account unlink, then confirm the old session is rejected. Recheck authorized identity before linking a replacement. Close psql to remove the temporary function.
