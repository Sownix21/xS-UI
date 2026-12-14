# Operating xS-UI 1.2.5

## Upgrade and sign-in

Back up the panel database before upgrading. Existing browser sessions need a fresh sign-in. Under **Admins → Account security**, enroll a time-based authenticator, confirm with your password and a fresh code, then store the ten recovery codes offline. Each recovery code works once. Keep the server clock synchronized. You can revoke other sessions here. After ten minutes, protected actions can request a new code. API v2 tokens operate separately.

## Clients and Pulse

- IP and connection limits still count simultaneous routed use. Speed limits in Mbps apply separately to aggregate upload and download across a client's routed TCP and UDP traffic. Zero means unlimited. Use Clients for individual or bulk edits.
- A device slot is registered when a subscription app sends `X-HWID`. Set a positive limit and test the app before enabling strict mode. Compatibility mode allows requests without an ID. Strict mode requires the header. Slots persist between downloads. Forget a device to free its slot. Lowering a cap does not evict already registered devices.
- The panel stores a per-client digest of the supplied ID. Apps control the ID. A saved configuration can still connect after its slot is freed. Rotate exposed credentials separately. Keep the IP and connection limits you need.
- With an API v2 token, use `GET /apiv2/plans`, `GET /apiv2/devices?id=42` and `POST /apiv2/forgetDevice` with JSON `{"Client":42,"Device":7}`. Client fields include `deviceLimit`, `deviceStrict`, `uploadMbps` and `downloadMbps`.
- **Pulse** samples every 30 seconds and keeps up to 24 hours in memory. Compare reserved connections with tracked sessions. Five minutes of unchanged counters marks a session idle. An early exit means a short session with no download. Look for repeated discrepancies before intervening. Quiet sessions can be legitimate, so these signals never free a slot on their own. Restarting clears the charts.

## Optional service settings

Set these in the service environment and restart xS-UI. Restrict access to secrets and keep them out of source control.

| Variable | Effect |
| --- | --- |
| `XS_DEVICE_ALERTS=1` | Send refused device alerts to the configured Telegram admin. |
| `XS_SELF_DEVICES=1` | Let subscribers forget their own slots in the dashboard and linked bot via `/devices`. A dashboard link grants this ability. |
| `XS_WEBHOOK_URL` and `XS_WEBHOOK_SECRET` | Send events to a trusted HTTPS receiver with a secret of at least 32 characters. Events can include client names and login IPs. |
| `XS_BACKUP_DIR` and `XS_BACKUP_KEY` | Write daily encrypted database archives to an existing private absolute directory. Use a strong random key of at least 20 characters. |
| `XS_RATE_URL` | Read [xS-Pay exchange rates](payments.md) from your own trusted HTTPS feed. |

Verify the hex `X-XS-Signature` as HMAC-SHA256 of `X-XS-Time`, a literal dot and the exact request body. Reject old timestamps and deduplicate by event ID. Failed deliveries retry up to ten total attempts.

Keep a separate copy of the archive key. Arrange retention, disk monitoring and off-host copies separately. To test recovery, set the same `XS_BACKUP_KEY` in a private environment, then run `go run ./cmd/open-backup archive.db.enc recovered.db` from the source tree. The destination must be new. Restore the decrypted database through Backup & Restore. Protect this plaintext file like a live database. Downloading a normal backup still produces a regular database.
