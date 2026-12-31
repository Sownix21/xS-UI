# xS-UI 1.3.8 · Operator and subscriber guide

[Changes and upgrade notes](../1.3.8.md) · Use **Options** to show optional fields. Save general DNS and routing settings below each form. Restoring a backup removes Hysteria2 file masquerades. Review the directory before enabling file sharing again.

**Routing in 1.3.4.** Back up the database before upgrading. Route rules, DNS rules and DNS servers now save individually. Reordering takes effect immediately. Use the page Save button for general settings and rule sets. Compatible edits reload without restarting the core. API clients should use `rules`, `dnsrules` and `dnsservers` separately from `config`.

[English](../en/README.md) · [فارسی](../fa/README.md) · [Русский](../ru/README.md) · [Tiếng Việt](../vi/README.md) · [简体中文](../zh-Hans/README.md) · [繁體中文](../zh-Hant/README.md)

Hover over a control or focus it with the keyboard. For touch, select **?** or press **F1**, then select a control to read its explanation without activating it. Choose **Exit help** or press **Escape** before making changes. Detailed help icons in forms remain available.

Set Tailscale exit-node advertisement separately from subnet routes. For DNS, configure optimistic caching with caching enabled. Manage DNS servers and routing rules in their own tabs. Startup logs identify embedded lists that would be ignored.

**Clients → IP indicator.** Hover, focus or tap the dot to see active IPs and the last 16 distinct IPs refused by the IP limit in the past five minutes. The list refreshes every five seconds while open. IPv6 addresses within one /64 share a slot. The history is held in memory and clears when the core restarts.

## 1. Upgrade and protect access

1. Download a database in **Overview → Backup & Restore**, keep a separate copy of the TLS files and make sure you have console access. Upgrade with the [platform instructions](../../README.md#install-or-upgrade). Sign in again. Verify the version in System Info.
2. Replace default credentials. In **Admins → Account security**, enroll an authenticator, confirm the password and code, save the one-time recovery codes offline and revoke unfamiliar sessions. Keep the server clock accurate. API v2 tokens have a separate lifecycle.
3. Set the panel and subscription listeners separately. The listen address must belong to a local interface. Behind NAT, leave the listen field empty if all interfaces should accept connections. Set the public hostname in Domain and specify a matching key and certificate. Use the full public HTTPS subscription URI, including port and base path, behind a proxy. Forward the entire path, query string and device headers. Confirm panel address changes from the new URL before the rollback deadline.
4. Create or select a TLS template, add a compatible inbound and assign it to a test client. Use the server-side fields for listening and client-side addresses for what the apps receive. Check custom address overrides after changing domains. Verify a real connection and quota accounting before wider rollout.

## 2. Distribute the correct link

**Clients → QR** gives an administrator three different choices.

- **Subscription** is a bearer link for configuration. New clients have random tokens. Migrate existing accounts individually, refresh one device using the new address, then disable legacy access after every device moves. Rotation invalidates the replaced URL. Already downloaded credentials may still work. Change the corresponding proxy credentials separately if exposed.
- **Application Center** uses the same subscription credential with `?format=page`. It shows status, usage, remaining quota, expiration and eligible imports. It cannot authorize purchases or device removal. A legacy-name page continues to use the legacy address.
- **Private dashboard** under `/p/` uses a different secret. Give this only to the owner. Depending on configuration, it can spend a wallet balance, show receipts, renew service and forget devices. Choose its visual preset under **Settings → Bot & Sub Dashboard**. Never post either kind of link in logs or public channels.

**Settings → Application Center** controls distribution. Save here separately from the listener settings. Browser detection recognizes an HTML navigation and shows the restricted page. With detection off an ordinary request downloads the configuration. The profile switch advertises the restricted address in `Profile-Web-Page-Url`. Explicit format selection takes priority. Disabling browser detection or the header leaves the direct restricted page available.

| Query | Output | API disable bit |
| --- | --- | --- |
| `?format=links` | Universal links, using the subscription encoding setting · v2rayNG, Streisand | 1 |
| `?format=json` | Native sing-box JSON · Hiddify, HiddifyNext | 2 |
| `?format=clash` | Clash Meta / Mihomo YAML | 4 |
| `?format=happ` | Happ links with SOCKS normalization and HTTP proxies excluded | 16 |
| `?format=ghostlane` | Universal link data used by GhostLane | 32 |

Without a query the service inspects the product token. An unknown app gets ordinary links. Hiddify now selects JSON. If an old profile needs plain links, append `?format=links`. A global format block wins over a client's switches. **Clients → Edit → Subscription formats** narrows the selection. In bulk edit select the connection limits action and check **Replace format settings** only if every selected account should receive the same mask. The API v2 client field `disabledFormats` is the sum of the bits, e.g. 20 disables Clash and Happ. Zero follows the panel. Omitting it on an edit preserves the previous value. The `setLimits` payload accepts `{"ids":[12,17],"disabledFormats":20}`. Global and client rules apply to GET and HEAD.

## 3. Set up and test applications

The bot and dashboard list compatible apps together and offer one copy link per shared format. Use the base URL for v2rayNG and Streisand. Hiddify and sing-box share JSON. An app can still have its own QR code or launch action. Protocol filters create separate links.

**Upgrading** — Replace `?format=hiddify` with `?format=json`. Keep the token and any `&app=…` filter. Bare URLs already detect Hiddify. Bit 8 is retired. Bit 2 blocks JSON for all apps. Hiding an app only removes its shortcut.

Expand a row, enable it and select Copy, QR or Open app independently. Enable Recommended to pin it above ordinary choices, then order each group by ascending rank. Set official HTTPS downloads for Android, iOS, Windows, macOS and Linux as appropriate. With at least one download URL, the entry appears on the systems listed. With none it can serve as a universal import. Minimum version and installation notes are guidance. Mark device ID support only after verifying a refresh in **Clients → Devices**.

Leave protocols empty to accept the normal exporter. With a list, an enabled matching inbound is required and the app-specific URL filters its export. Check **Clients → QR → Preview** for disabled inbounds, protocol mismatches and missing local configurations. Remote subscriptions are excluded from this preview. Clash omits unsupported types and realm entries. Inspect the actual client app after refresh because protocol options and client builds vary.

Happ, sing-box and GhostLane start with QR only. Hiddify, v2rayNG, Streisand and Clash support dedicated import actions. Open is opt-in. Test each target version with a test account before enabling it. Copy delivers a subscription URL. The Open action and app QR use the app's scheme. Hiding an app controls presentation. Equivalent data may be readable by another application using an allowed format. To revoke service, disable the account.

**Subscribers** can open the restricted page, the private dashboard, the subscription links menu in Telegram or a linked account in the Mini App. Select the operating system, install the recommended app, then use Open, paste the URL into Add subscription or scan the QR from a second screen. Refresh once, select a node and connect. If the list is empty, ask the administrator to check the format, active inbounds, compatibility and expiry. A strict device rejection requires a supported app or a free device slot.

### Expired accounts

Open **Clients → Tools → Expired accounts**. Automatic archiving starts off. Choose 1–3650 days from actual expiration (default 30), exclude clients or groups, select **Preview**, then save. Review older accounts carefully. An unlinked customer already past the deadline can be archived at the next hourly check.

With 30 days selected, each linked Telegram user gets a warning and a renewal button at the first check on or after day 15. This account warning works independently of optional reminders. Late delivery extends the deadline to allow a full 15 days after Telegram accepts the message. A failed delivery holds archiving. A renewal cancels the old deadline.

Only automatically disabled, expired accounts qualify. First-use, unlimited time or data, manual suspension, pending payments, refunds, automatic renewal and wallet balances are protected. Archiving hides the client and blocks access. Payment and audit records stay intact. **Restore disabled** brings the client back without granting access or archiving again for the same expiry. Renew to resume service. To delete permanently, restore and use the separate client deletion action.

### SSH and MTProxy

In **Inbounds → Add**, pick a free TCP port, set the public address clients will reach and assign clients. Manage credentials under **Clients → Edit → Config**. Each forwarded connection goes through the panel’s routing, accounting and client limits.

**SSH** supports TCP forwarding only. Shells, commands, file transfer and remote port forwarding are disabled. Leave the host key blank to generate Ed25519 on creation or keep the existing key on edit. You can import a dedicated unencrypted host key. Reopen the inbound to verify its fingerprint and refresh profiles after replacing it. Set 1–10 authentication attempts per connection (default 3). Use a password, a single OpenSSH public key or both. For key-only access clear the password and configure the corresponding private key locally. Automatic sing-box JSON and Mihomo YAML profiles require a password and include the public host key.

**MTProxy** is for Telegram. Enter a bare DNS hostname in the TLS field, without a scheme or path. The public address tells Telegram where to connect. Keep clocks within two minutes. Idle timeout defaults to 300 seconds (range 30–86400). The outbound route needs IPv4 access to Telegram. Optional hourly updates fetch the CDN endpoint from `core.telegram.org`. Standard data centers use built-in addresses.

Each client has a different Telegram link per inbound. Rotating their MTProxy secret invalidates all their previous Telegram links. Share links through the private dashboard, the bot or the client's QR dialog. They stay separate from VPN subscriptions. Enable Plain links and allow Copy for direct links or QR for scanning. Strict device limits with a positive cap hide these links because Telegram does not supply a device ID.

### XHTTP transport

1. In **Inbounds** or **Outbounds**, choose VLESS, VMess or Trojan. Enable **Transport → XHTTP**, set the same Host and Path on both sides, and use a valid TLS certificate for the server name. Leave VLESS Flow empty. Start with `auto`. Choose `packet-up` for separate upload requests, `stream-up` for two simultaneous streams or `stream-one` for one full-duplex request. A reverse proxy must pass the complete path and query and allow streaming without buffering. Use only `h3` in ALPN for HTTP/3 and open the UDP port.
2. Keep the advanced defaults for the first test. If behind a proxy, enter only the CIDRs of proxies you control that sanitize forwarding headers. The panel otherwise uses the socket IP. When trusted, it reads `X-Forwarded-For` from the right, stopping at the first untrusted hop. Check the IP indicator in Clients before enforcing a limit.
3. Share **Plain links** with an XHTTP-capable app. VLESS also exports to compatible Mihomo versions. Stock sing-box JSON skips XHTTP. A JSON refresh with no compatible nodes fails instead of producing an unusable TCP profile. Keep a supported alternative for those subscribers.

When a listener is replaced, existing sessions that survive the transport restart can continue for unchanged logins. Changing a credential or removing a client revokes the old access, even if the name is reused. One half of a TCP connection may finish while the other is still transferring data. The slot is released on full close.

## 4. Limits, traffic and Pulse

**First-Use activation** starts the configured client period on first traffic.

- A concurrent IP limit counts source addresses. Several devices behind a router can share one IP. The red indicator records a recent refusal. Connection limits count routed sessions. Upload and download limits in Mbps apply across each client's routed traffic. Zero means unlimited. **Stats** switches between historical volume and measured live speed. Each IPv4 counts once. IPv6 addresses on the same `/64` share one slot. A final close frees it immediately. When full, a new network can replace a group with no routed traffic for ten minutes. IPv4 and IPv6 still count separately.
- A positive device cap registers a per-client digest of `X-HWID` on refresh. Compatibility mode allows missing IDs. Strict mode rejects them. Use Devices to inspect the last fetch and remove an old slot. Lowering the cap preserves existing registrations. Forgetting a device cannot invalidate an offline configuration. Select quota, first-use activation or recurring reset as appropriate.
- **Pulse → Live** compares reservations with sessions every 30 seconds. Idle sessions can be legitimate. **Networks & map → Install DB-IP Lite** installs local ASN and City data. Choose retention from 1–90 days and optionally enable monthly downloads. Compare providers by inbound and protocol. Read session counts and early exits alongside the history and approximate map. Sparse data, relays and shared IPs can distort the result. See [thresholds and recovery](../../frontend/operations.md).

### Subscription order, compatibility and names

1. **Pulse → Networks & map**. Install the local ASN database and allow history to accumulate. In **Settings → Subscription** enable **Order by ISP health** and save. On the next refresh the request IP selects an ASN. Behind a reverse proxy, configure only trusted forwarding peers and restart the listeners. This may identify a VPN exit if the app downloads through a tunnel.
2. **Ordering** is off by default. Over the last six completed hours, each candidate needs 20 closed sessions in at least two five-minute buckets, with activity in the last hour. A ten-point improvement moves a node ahead. External entries and unmeasured nodes keep their slots. Missing ASN data, a detected outage or a busy Pulse store leaves the original order. Apps can still choose their own active server.
3. **JSON** uses the same URL. Recognized sing-box clients announcing 1.15 or later receive named TLS fragmentation methods. Earlier clients use boolean fields. Before 1.14, compatible HTTP download settings become download detours. Unsupported nodes such as Hysteria2 Realm or Gecko are skipped. If no compatible node remains or required HTTP options cannot be preserved, update the app. Hiddify and unidentified versions keep the panel’s standard JSON. Custom templates still need compatible fields.
4. **Subscription node names**. Select a client and inbound to preview the first node, then enter a template such as `{USERNAME} · {INBOUND} · {PROTOCOL}`. An inbound override takes priority over a group override, then the default. Blank restores the usual name. Save and refresh. Templates change local display names only. `{GROUP}` and `{REMARK}` may reveal internal labels. `{INDEX}` starts at 1 per inbound. `{REMAINING}` uses GiB and `{EXPIRY}` uses UTC. Changing names may reset saved selections.
5. **Pulse → Networks & map → Diagnostics**. Select a time range, filter on an ISP and group by inbound or protocol. A score needs 20 closed sessions and weights replies at 60% and avoiding early exits at 40%. A disconnect in under ten seconds with no download is an early exit. The selected window may differ from the ranking window. Linux reports TCP round-trip time and retransmissions on measurable sockets. Direct TLS timings cover VLESS, VMess, Trojan, AnyTLS and HTTP. Explicit login rejections are counted for those protocols except VMess. A dash means no recorded measurement or rejection. Treat signals as leads. Pulse history stays separate from panel backups.

## 5. Routing maintenance

**DNS → Add DNS Server.** Search for a preset, select a transport under **Type**, review the tag and save. HTTPS is the default from a new form. Choosing another provider or transport reloads its fields. Clear the preset for manual editing. HaGeZi filters run through Control D. Choose the saved tag in a DNS rule or as the final resolver to use it. HTTPS presets dial the listed IP to avoid a bootstrap lookup. The TLS server name identifies the provider for certificate checks and the HTTPS request.

In **Rules** or **DNS**, turn off a rule to skip it without deleting it. It keeps its position and still protects referenced outbounds and DNS servers from deletion. Drag the handle or use the arrows to change priority. Each change saves immediately. Re-enabling validates the rule first. Existing rules stay enabled on upgrade. API edits can send `enable: false` or `enable: true`. Omitting `enable` preserves the current state on edit and enables a new rule.

For a bulk rule-set import, paste one HTTP or HTTPS URL per line or upload a text file. The panel detects binary `.srs` and source `.json` by filename. The fallback format applies to other URLs. Check the preview before saving. For matching tags, the first new entry wins. Remove it to use the next one.

In **Rules**, add an existing catalog preset, reference its tag in a route or DNS rule and save. Expand Geographic rule sets, reload status and check the reference counts. Refresh now downloads and validates a bounded binary file. After the first successful refresh restart the core once to load the local file. Later replacements use the core's local file watcher. Monitor size, last success and error. Automatic scheduling takes an interval of 1–720 hours. Saving a schedule and refreshing are separate actions.

Only recognized catalog sources without a custom transport are eligible. Rules sharing one URL use the same cache. A failed download preserves the current file. Roll back restores the previous valid version and pauses automatic refreshes. A paused schedule keeps the installed file. After moving servers refresh again. The saved route and exported configuration retain their portable remote source.

## 6. Telegram and xS-Pay

1. Create a bot with BotFather, start a private conversation with it and save its token and the administrator's numeric ID in **Bot & Sub Dashboard**. Enable the worker. Manual installations need Python 3.10+ and venv. Select Telegram admin notifications, save the master and category switches, then send a test. Test messages are explicit. Login, security, Pulse, IP, device, receipt, payment, failure, gateway, renewal, quota, backup, system and rule-set alerts can be selected individually. Required approvals and buyer messages continue.
2. In **Settings → xS-Pay → Subscriber offers**, configure a priced offer in toman, days, quota and enabled inbounds. New creates credentials, Renew resets usage and Add-on preserves it. Set plan limits before saving. Existing invoices retain the policy at purchase. Configure only the payment methods you accept. Test one purchase, delivery and refresh on a disposable account.
3. Use the [payment guide](../../frontend/payments.md) to set gateway credentials, exchange rates, callbacks, wallet credit and renewal. For manual transfers verify the actual bank deposit and unique reference. Similar-image and [Android Relay](../../android/relay/README.md) matches assist review. A match alone never establishes payment. Check **Invoices** for pending delivery before retrying. Record a refund reason and verify external payouts independently. Review issued access separately.
4. In **Settings → xS-Pay → Public sales**, enable web, Mini App and Telegram bot sales independently. Configure bot transfer plans, pricing and delivery there. Review receipts in Telegram. Set an HTTPS subscription base for the web store and Mini App. For `https://example.org/sub/` use `/sub/store/` for web checkout and `/sub/store/mini` for the Telegram Mini App. Enable Stars, link a client to the Telegram user and open `/pay` in the bot. Select the linked account to see eligible offers and Application Center. Reopen after ten minutes if launch verification expires. For a shorter BotFather URL use `https://example.org/m/` on the subscription host. Forward both `/m/` and `/m/stars` if using a reverse proxy. Keep the full URL if only the subscription path is forwarded. Kartik creates a separate public `/p/` URL per invoice. Configure the private website key in xS-Pay and send only the individual payment URL to the buyer.

Allow Telegram and Subscriber dashboard on the offer and include Kartik in its allowed payment methods. In the bot, Kartik opens the gateway and manual payment requests proof. The private dashboard keeps invoice history collapsed. **Clients → Edit → Telegram · xS-Pay → Clear dashboard history** hides previous invoices from that subscriber. Open orders, wallet balances, new invoices and admin records remain available.

## 7. Appearance and recovery

**VPS settings reset.** `xS-UI setting -reset` restores panel and subscription preferences, including ports, paths, domains and certificate paths. It cancels pending listener changes and preserves the core configuration, DNS servers, DNS rules and routing rules. A reset cannot recover rows already removed by older versions. Restore a backup made before the loss if needed.

Use the palette menu to select Classic or Liquid Glass. Hover over, focus or tap a question mark for help. In Clients → QR, select a code to copy its subscription URL. Scan-only codes cannot be copied.

Normal backups are SQLite databases containing sensitive settings, client credentials, format preferences, notification preferences and rule-set schedules. Preview the restore, verify admin access and certificate paths, then confirm. Keep separate copies of TLS files, Telegram worker data and any required Pulse history. Local rule files can be fetched again. Scheduled snapshots are plain databases. Optional encrypted archives use a separate key. See [backup settings and recovery](../../frontend/operations.md#database-backups).
