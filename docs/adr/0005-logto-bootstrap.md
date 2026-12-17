# ADR 0005 — Logto: Google login only, bootstrap limits

Status: accepted (Phase 0; job lands in Phase 1) · Date: 2026-12-17

## Decision
- Logto OSS is the identity provider; the only sign-in method is Google.
- A `logto-bootstrap` job (Phase 1) configures what the Management API allows,
  idempotently: API resource (`LOGTO_API_RESOURCE`), roles/scopes, the web and
  mobile applications, and the Google connector *once its client ID/secret
  exist*.

## Steps that cannot be automated
The job checks for each and, if missing, exits non-zero with this checklist
instead of guessing:

1. Open the Logto admin console (`LOGTO_ADMIN_ENDPOINT`) and create the first
   admin account.
2. Create a machine-to-machine app with the Management API role; put its ID and
   secret in `LOGTO_M2M_APP_ID` / `LOGTO_M2M_APP_SECRET`. (OSS has no API to
   mint the first M2M credential.)
3. In Google Cloud Console, create an OAuth client (Web), redirect URI
   `${LOGTO_ENDPOINT}/callback/<connector-id>`, and give the job its client ID
   and secret. Google offers no API for this.

## Super admin
`BOOTSTRAP_SUPERADMIN_EMAIL` is applied only while no super admin exists and
only for an account with a verified email; afterwards it is ignored with a
warning. `user-svc grant-superadmin --email` grants it later, with an audit
log entry.
