# Integrations incident runbook

Status: draft for the Phase 7 gate. These steps stop and restore external access.
They also cover a key rotation and a key loss. A drill at the end proves the
pause control works.

## Stop external access

The kill switch is a file. A provider route checks it on every request, so a
pause needs no restart and no deployment.

1. Choose the path in `MATHUA_INTEGRATIONS_KILL_SWITCH_FILE`.
2. Run `touch <path>`.
3. Open `/settings/integrations`.
4. Check that the page reports a paused connection surface.
5. Check the audit log for one `integration.pause` event.

`MATHUA_INTEGRATIONS_KILL=1` engages the same switch at startup. Use it when the
host is not reachable and a file cannot be created.

## Confirm the pause

A pause must refuse every provider action and keep the stored grants.

1. Request `/api/integrations` and check the `paused` field.
2. Request a provider start and check for status 503.
3. Request a browse and check for status 503.
4. Request an import and check for status 503.
5. Ask the document assistant and check for status 503.
6. Open `/approvals` and check for status 503.

A paused callback keeps its one-time state. The learner can retry inside the ten
minute window after the pause ends.

## Revoke one grant

1. Open `/settings/integrations`.
2. Press **Disconnect** on the account.
3. Press **Confirm disconnect**.
4. Check that the account leaves the list.

The stored token is deleted at once. Imported documents remain in the library
until the learner deletes them. Revoke the grant in the provider console as
well when the token leaked.

## Rotate a credential key

The vault stores a key version beside each record. Old versions stay readable
while their key file exists.

1. Create the next key file in the key directory.
2. Run `head -c 32 /dev/urandom > v2.key`.
3. Run `chmod 600 v2.key`.
4. Set `MATHUA_CREDENTIAL_KEY_VERSION=2`.
5. Restart the server.
6. Re-seal each record with the rotation path in `internal/credentials`.
7. Keep `v1.key` until every record carries version 2.

A rotation pass is not automated yet. `Vault.Rotate` re-seals one record and is
safe to retry. The Phase 7 matrix records this gap.

## Recover from a key loss

1. Restore the key directory from its own backup.
2. Restart the server.
3. Open `/settings/integrations`.
4. Ask each learner to reconnect the account when the token does not open.

A database backup alone cannot decrypt a token. Keep the key directory outside
the database backup and test this recovery on a copy.

## Suspect a token leak

1. Pause external access with the kill switch.
2. Revoke the grant in the provider console.
3. Delete the stored record through the disconnect route.
4. Rotate the credential key.
5. Read the audit trail for `integration.start`, `integration.connect` and
   `integration.refresh` events.
6. Resume external access.

## Resume external access

1. Run `rm <path>`.
2. Confirm that `/api/integrations` reports an active surface.
3. Ask one learner to browse a file.

## Drill

Run the drill before the Phase 7 gate and after any change to the switch.

1. Run `go test ./internal/integrations -run TestKillSwitch -count=1`.
2. Run `go test ./internal/server -run 'TestKillSwitch|TestPausedCallback' -count=1`.
3. Record the output in `docs/integrations-phase-7-gate.md`.

The integration tests prove the switch follows the file, fails closed on a
filesystem error, honours the force setting and stays off when absent. The
server tests prove a paused browse, import and callback refuse access, keep the
state and record one audit event.
