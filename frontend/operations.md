# Operating xS-UI 1.3.0

## Upgrade and sign-in

Back up the panel database before upgrading. Existing browser sessions need a fresh sign-in. Under **Admins → Account security**, enroll a time-based authenticator, confirm with your password and a fresh code, then store the ten recovery codes offline. Each recovery code works once. Keep the server clock synchronized. You can revoke other sessions here. After ten minutes, protected actions can request a new code. API v2 tokens operate separately.

## Distribution and maintenance

Use the [1.3.0 guide](../docs/en/README.md) for application imports, per-client format bits, webhook-independent Telegram alert preferences and the rule-set schedule. Panel backups include these settings. Cached SRS revisions under `geo-cache/` and the Telegram worker data directory are separate. Reinstall geographic files on a replacement server. Restore worker data only with its corresponding panel database.

## Clients and Pulse

- IP and connection limits still count simultaneous routed use. Speed limits in Mbps apply separately to aggregate upload and download across a client's routed TCP and UDP traffic. Zero means unlimited. Use Clients for individual or bulk edits.
- A device slot is registered when a subscription app sends `X-HWID`. Set a positive limit and test the app before enabling strict mode. Compatibility mode allows requests without an ID. Strict mode requires the header. Slots persist between downloads. Forget a device to free its slot. Lowering a cap does not evict already registered devices.
- The panel stores a per-client digest of the supplied ID. Apps control the ID. A saved configuration can still connect after its slot is freed. Rotate exposed credentials separately. Keep the IP and connection limits you need.
- With an API v2 token, use `GET /apiv2/plans`, `GET /apiv2/devices?id=42` and `POST /apiv2/forgetDevice` with JSON `{"Client":42,"Device":7}`. Client fields include `deviceLimit`, `deviceStrict`, `uploadMbps` and `downloadMbps`.
- **Pulse → Live** samples every 30 seconds. The last 24 hours of charts survive restarts. Compare reserved connections with tracked sessions. Five minutes of unchanged counters marks a session idle. Quiet sessions can be legitimate, so these signals never free a slot on their own.

Check **Devices** for last subscription fetch, fetch count and reported app, model and system. A changed model or OS family is a review signal. Missing IDs can indicate an incompatible app. These values come from the app and do not establish device ownership or whether the device is online.

### Pulse network history

1. Open **Pulse → Networks & map → Install DB-IP Lite**. This downloads [ASN Lite](https://db-ip.com/db/download/ip-to-asn-lite) and [City Lite](https://db-ip.com/db/download/ip-to-city-lite) to the server. Alternatively, place the decompressed files in `pulse/asn.mmdb` and `pulse/city.mmdb` under the database directory and restart. Monthly updates are optional.
2. Check **ISP health** after a full five-minute interval. The most concerning paths appear first. Use **Inspect** to filter by provider and inbound. Fewer than 20 closed sessions is too little for a rate warning. With enough sessions, no downloads or a spike in early exits gets priority. The watch threshold is 20% early exits. Peer rates compare the same inbound and protocol.
3. Wait for new routed sessions. Lookups use the source address seen by sing-box. Relays, VPNs and shared networks can hide the actual provider. Unknown locations stay in the table. The map uses approximate one-degree cells. Select a point to narrow the comparison or select it again to clear.
4. Choose **ISP × inbound** or **ISP × protocol** to compare early exits, downloads, average duration and transferred bytes. Counts represent sessions, not unique people or speed tests. A session that spans intervals contributes bytes as they move and duration when it closes. Administrative closes are excluded from failure counts.
5. Set retention from 1 to 90 days (default 14). Reducing it deletes older history when saved. Pulse stores aggregated history and its preferences in `pulse/history.db`, separately from panel backups. Restoring a panel backup leaves local Pulse history in place. Pulse does not store individual source IPs or client names in that database. Installing the lookup files later cannot identify earlier unknown sources.

A five-minute interval with at least 20 closures is flagged when half or more closed in under ten seconds with no download, or at least eight did so and the rate rose by 25 percentage points over the prior three busy intervals. A possible outage requires three consecutive intervals of at least ten opens each, then silence while another provider still reaches the same inbound and protocol at least ten times and the core appears available. Traffic that never reaches the core cannot be measured. A quiet period alone does not establish an outage.

Choose a provider or inspect a warning to view the historical chart for the selected period. Move the time slider to see individual readings. A monitored five-minute interval with at least ten closures, at least half receiving data and fewer than 20% early exits resolves an incident. The integrated Telegram admin receives incident and recovery notifications when the bot is configured. Time estimates use complete intervals.

Pulse uses `pulse/history.db` under the database directory. History defaults to 14 days. Choose 1–90 days. The history, IP lookup files and server schedule are separate from regular panel backups.

## Database backups

**Overview → Backup & Restore** downloads a SQLite database. Preview a file to check integrity, migration, resource counts, admin access and TLS paths on a temporary copy. Check missing certificate files before confirming. Put certificate files on the destination server separately. A database may look like binary text in a text editor. Use SQLite tools to inspect it.

For on-server snapshots set the interval to 1–168 hours and retention to 1–365 days. Zero hours disables scheduling. The task checks every five minutes and writes `scheduled/xs-auto-YYYYMMDD-HHMMSS.db` using UTC. Only matching expired snapshots are pruned after a successful write. These are plain databases containing secrets. Restrict access, monitor free space and keep an off-server copy.

[IP Geolocation by DB-IP](https://db-ip.com/) ([CC BY 4.0](https://creativecommons.org/licenses/by/4.0/)). The map uses simplified [Natural Earth](https://www.naturalearthdata.com/about/terms-of-use/) land outlines.

## Optional service settings

Set these in the service environment and restart xS-UI. Restrict access to secrets and keep them out of source control.

| Variable | Effect |
| --- | --- |
| `XS_DEVICE_ALERTS=1` | Set the initial device refusal preference. Saved Telegram notification preferences take priority. |
| `XS_SELF_DEVICES=1` | Let subscribers forget their own slots in the dashboard and linked bot via `/devices`. A dashboard link grants this ability. |
| `XS_WEBHOOK_URL` and `XS_WEBHOOK_SECRET` | Send events to a trusted HTTPS receiver with a secret of at least 32 characters. Events can include client names and login IPs. |
| `XS_BACKUP_DIR` and `XS_BACKUP_KEY` | Write daily encrypted database archives to an existing private absolute directory. Use a strong random key of at least 20 characters. |
| `XS_RATE_URL` | Read [xS-Pay exchange rates](payments.md) from your own trusted HTTPS feed. |

Verify the hex `X-XS-Signature` as HMAC-SHA256 of `X-XS-Time`, a literal dot and the exact request body. Reject old timestamps and deduplicate by event ID. Failed deliveries retry up to ten total attempts.

Keep a separate copy of the archive key. Arrange retention, disk monitoring and off-host copies separately. To test recovery, set the same `XS_BACKUP_KEY` in a private environment, then run `go run ./cmd/open-backup archive.db.enc recovered.db` from the source tree. The destination must be new. Restore the decrypted database through Backup & Restore. Protect this plaintext file like a live database. Downloading a normal backup still produces a regular database.
