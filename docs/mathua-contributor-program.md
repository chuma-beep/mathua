# Mathua contributor program

Status: implemented entitlement and admin API, proposed policy. The product
owner must approve the qualification policy before the program opens.

## What a contributor gets

An approved contributor receives every current and future Mathua Plus
capability without a subscription, trial, payment method or provider customer
record. The grant is computed at entitlement-read time from the contributor
registry. It is not a fake subscription and a billing webhook cannot overwrite
it.

Capabilities today: Reasoning Lab, Readiness and Retention, Course Mapper and Integrations.
Capabilities added later are included automatically because the grant is built
from the same capability declaration the resolver uses.

## Qualification

A qualifying contribution is meaningful work accepted into the project:

- A merged pull request with a code, documentation or test change.
- An accepted mathematical correction.
- A security fix.
- A verified bug fix with a regression test.
- Substantial testing or review that changed the result.
- A substantial non-code contribution accepted by the maintainers.

The following do not qualify on their own:

- Creating a GitHub account.
- Starring or following the repository.
- Opening an issue.
- Submitting an unmerged pull request.
- A trivial, spam or automated contribution.

The model is one-time: once approved, access remains without continuous
contribution. Revocation needs an explicit authorized action with a recorded
reason. Inactivity alone is not a revocation reason.

GitHub activity is evidence for a human decision. It is never an automatic
grant. No bot, webhook or OAuth login may create an approved record by itself.

## Identity model

The identity key is GitHub's immutable numeric account id, stored as
`contributors.github_id`. The username is display data and may change. A
username change updates the display field and writes an audit row; it does not
create a new record.

An approved record may be linked to one Mathua account. The link is established
only after a successful GitHub OAuth login with a verified profile:

1. The user completes GitHub OAuth with state and CSRF validation.
2. The server exchanges the code and reads `/user`, including the numeric id.
3. The server links an empty record slot, refreshes the username of the same
   linked account, or refuses a different account.
4. The entitlement resolver reads the approved record on the next request.

The GitHub access token is used server-side for the exchange and is not sent to
the frontend or stored in the contributor registry. The OAuth scope is
`read:user user:email`, the minimum used by the existing login.

## Linking safeguards

- A record already linked to account A is never transferred to account B by a
  later login.
- A link conflict is audited and does not fail the ordinary login.
- Disconnecting GitHub does not move contributor access to another account.
- Account deletion detaches the record, sets it to revoked and writes an
  `account_deletion` audit row. The record is kept as evidence but cannot be
  auto-linked.
- A revoked record is not linked automatically. An administrator may restore
  it after review.
- A student id has a partial unique index, so two records cannot claim one
  Mathua account.
- The same GitHub numeric id has a unique constraint, so two records cannot
  claim one identity.

## Administration

Permissions:

- `contributors.read`: list and inspect records and audit history.
- `contributors.manage`: approve, revoke and restore.

Both are held by owner and admin, not moderator. Every route is behind
`requirePermission`, which reads the role from the database on each request.

The admin screen is `/admin/plus-contributors`. It lists, searches, approves, revokes and restores records and shows the audit trail. API:

- `GET /api/admin/contributors?q=&status=&limit=&offset=`
- `POST /api/admin/contributors` with `github_id`, optional
  `github_username`, optional `student_id` and `reason`.
- `GET /api/admin/contributors/{id}`
- `GET /api/admin/contributors/{id}/audit`
- `POST /api/admin/contributors/{id}/revoke` with `reason`.
- `POST /api/admin/contributors/{id}/restore` with `reason`.

Self-approval is refused by Mathua account id and by a GitHub identity already
linked to the approving administrator. The handler also refuses to change the
administrator's own record. This is not a second-approver rule; a compromised
admin can still grant access, and the audit trail is the control.

The registry is never public. A learner-facing API returns only the resolved
`contributor` and `access_source` fields, not the record, the evidence or the
approver.

## Revocation and paid access

Revocation removes the contributor grant. It does not cancel or modify a paid
subscription. The resolver then reads the entitlement row; a valid paid state
continues until its paid-through date. If there is no paid state, the account
falls back to Free learning.

## Account deletion and recovery

- Account deletion detaches the contributor record and revokes it.
- Recovery of a deleted Mathua account is a new account from the registry's
  point of view. It does not automatically inherit contributor access.
- An administrator may restore and re-link after verifying the person.
- Losing access to GitHub does not by itself revoke an already linked Mathua
  account, because the grant is attached to the Mathua account after linking.
  The person can still sign in with another method. If they lose the Mathua
  account too, support must verify identity before a manual restore.

## Unresolved policy decisions

- The exact evidence required for each contribution category.
- Whether a second approver is required for contributor grants.
- Whether a contributor may request removal of their record after account
  deletion, and how that interacts with audit retention.
- The contributor agreement and IP terms. Existing MIT contributions remain
  under MIT; a new agreement cannot retroactively change them.
- Whether private repository access is part of contributor status. It is not
  granted by this entitlement.
