# xS-UI

**1.3.8 · Administrator and subscriber guides** · [Changes and upgrade notes](docs/1.3.8.md)

[English](docs/en/README.md) · [فارسی](docs/fa/README.md) · [Русский](docs/ru/README.md) · [Tiếng Việt](docs/vi/README.md) · [简体中文](docs/zh-Hans/README.md) · [繁體中文](docs/zh-Hant/README.md)

xS-UI is a sing-box administration panel forked from [alireza0’s original panel](https://github.com/alireza0/s-ui). It ships a Vue interface, live traffic charts, client subscriptions and per-client concurrency limits in one binary.

![xS-UI overview with sample telemetry](frontend/media/overview.png)

![Liquid Glass overview with sample telemetry](frontend/media/liquid-overview.png)

[Classic and Liquid Glass screenshots](frontend/screenshots.md)

Set Tailscale exit-node advertisement separately from subnet routes. For DNS, configure optimistic caching with caching enabled. Manage DNS servers and routing rules in their own tabs. Startup logs identify embedded lists that would be ignored.

**Clients → IP indicator.** Hover, focus or tap the dot to see active IPs and the last 16 distinct IPs refused by the IP limit in the past five minutes. The list refreshes every five seconds while open. IPv6 addresses within one /64 share a slot. The history is held in memory and clears when the core restarts.

## Original panel features

| Features                               |      Enable?       |
| -------------------------------------- | :----------------: |
| Multi-Protocol                         | :heavy_check_mark: |
| Multi-Language                         | :heavy_check_mark: |
| Multi-Client/Inbound                   | :heavy_check_mark: |
| Advanced Traffic Routing Interface     | :heavy_check_mark: |
| Client & Traffic & System Status       | :heavy_check_mark: |
| Subscription Link (link/json/clash + info)| :heavy_check_mark: |
| Dark/Light Theme                       | :heavy_check_mark: |
| API Interface                          | :heavy_check_mark: |

- Supported protocols:
  - General:  Mixed, SOCKS, HTTP, HTTPS, Direct, Redirect, TProxy
  - V2Ray based: VLESS, VMess, Trojan, Shadowsocks
  - Other protocols: ShadowTLS, Hysteria, Hysteria2, Naive, TUIC
- Supports XTLS protocols
- An advanced interface for routing traffic, incorporating PROXY Protocol, External, and Transparent Proxy, SSL Certificate, and Port
- An advanced interface for inbound and outbound configuration
- Clients’ traffic cap and expiration date
- Displays online clients, inbounds and outbounds with traffic statistics, and system status monitoring
- Subscription service with ability to add external links and subscription
- HTTPS for secure access to the web panel and subscription service (self-provided domain + SSL certificate)
- Dark/Light theme

## Added in xS-UI

| Feature | Supported |
| --- | :---: |
| [Expired account archive](docs/en/README.md#expired-accounts) with a halfway warning, exclusions, preview and recovery | :heavy_check_mark: |
| [SSH forwarding and Telegram MTProxy](docs/en/README.md#ssh-and-mtproxy) with individual credentials and live revocation | :heavy_check_mark: |
| [XHTTP transport for VLESS, VMess and Trojan](docs/en/README.md#xhttp-transport), with trusted proxy controls and compatible subscription exports | :heavy_check_mark: |
| Application Center with per-system downloads, protocol filters, installation guides and import actions | :heavy_check_mark: |
| Global and per-client subscription formats, app detection and a restricted browser page | :heavy_check_mark: |
| Route and DNS rule switches, condition summaries and drag or arrow reordering | :heavy_check_mark: |
| Mixed JSON and SRS rule-set imports, geographic rule-set validation, scheduled refresh and rollback | :heavy_check_mark: |
| Localized help on hover, focus or tap | :heavy_check_mark: |
| Telegram administrator alerts by category | :heavy_check_mark: |
| Responsive glass interface with traffic history and live speed charts | :heavy_check_mark: |
| Per-client IP and connection limits with an indicator for recent IP rejections | :heavy_check_mark: |
| Integrated Telegram subscription, sales and administration bot | :heavy_check_mark: |
| Fourteen subscriber dashboard themes with usage, expiry, import links and QR codes | :heavy_check_mark: |
| [Pulse, per-client speed and device limits, account security and encrypted backups](frontend/operations.md) | :heavy_check_mark: |
| [xS-Pay](frontend/payments.md) with configurable checkout, wallets, receipt review and Telegram Stars | :heavy_check_mark: |
| Rotatable subscription links with individual migration for existing clients | :heavy_check_mark: |
| Monthly traffic resets on a configurable billing day | :heavy_check_mark: |
| Automatic rollback of unconfirmed panel listener changes | :heavy_check_mark: |

Configure the bot in **Settings → Bot & Sub Dashboard** with a BotFather token and your numeric Telegram user ID. Manual installations need Python 3.10 or later with venv support.

## Supported Platforms
| Platform | Architecture | Status |
|----------|--------------|---------|
| Linux    | amd64, arm64, armv7, armv6, armv5, 386, s390x | ✅ Supported |
| Windows  | amd64, arm64 | ✅ Supported |
| macOS    | amd64, arm64 | 🚧 Experimental |

## Documentation

Start with the [full xS-UI guide](docs/en/README.md). Each translation above covers server setup, subscriber workflows, access limits, Pulse, payments and recovery.

### Configure a new installation

**DNS → Add DNS Server.** Search for a preset, select a transport under **Type**, review the tag and save. HTTPS is the default from a new form. Choosing another provider or transport reloads its fields. Clear the preset for manual editing. HaGeZi filters run through Control D. Choose the saved tag in a DNS rule or as the final resolver to use it. HTTPS presets dial the listed IP to avoid a bootstrap lookup. The TLS server name identifies the provider for certificate checks and the HTTPS request.

**VPS settings reset.** `xS-UI setting -reset` restores panel and subscription preferences, including ports, paths, domains and certificate paths. It cancels pending listener changes and preserves the core configuration, DNS servers, DNS rules and routing rules. A reset cannot recover rows already removed by older versions. Restore a backup made before the loss if needed.

**First-Use activation** starts the configured client period on first traffic.

1. Install for your platform below. Change the default password, enable an authenticator in **Admins**, store recovery codes offline and verify a backup before inviting users. In **Settings**, configure separate panel and subscription listeners. Use a hostname in Domain and a local interface in the listen field. Confirm changed panel addresses before the rollback deadline.
2. Create a TLS template and inbound, then assign it to a test client. Configure IP, connection, device and speed limits separately. Test the application's device ID before enabling strict mode. Follow the [operating guide](frontend/operations.md) to set up Pulse history, ISP comparisons, geographic lookups and backup schedules.
3. In **Settings → Application Center**, choose allowed formats, official download URLs, protocol filters and import actions. Save. In **Clients → QR** preview a local export, try it on the actual app version and only then enable direct opening. Client-level and bulk restrictions can further narrow the global choices.
4. Give the subscriber a configuration URL or a restricted Application Center link. Share the private dashboard only with its owner. The dashboard can authorize wallet spending and device removal. Use the [format table and migration procedure](docs/en/README.md#2-distribute-the-correct-link) before retiring legacy links.
5. In **Rules**, save a catalog rule set and reference its tag in routing or DNS. Refresh it under Geographic rule sets, then restart the core once to load the validated file. Set the update interval and check the last success time. Rollback pauses automatic updates.
6. Save the Telegram bot credentials, start a private chat and test selected notifications. For sales configure [plans, gateways, the Mini App, recovery and refunds](frontend/payments.md). Check a complete purchase and delivery before publishing offers.

### Using a subscription

Choose your operating system in Application Center. Install the recommended client and use its Open button, paste a copied URL into Add subscription or scan a QR from a second screen. Refresh the profile, select a node and connect. When a profile cannot refresh, check expiration, remaining traffic, allowed formats and device slots. Never post a subscription link in a public support request.

| Subscriber choice | Compatible apps and behavior |
| --- | --- |
| Plain links | Use the base URL in v2rayNG or Streisand. Explicit `?format=links` forces a list of links. |
| JSON | Hiddify, HiddifyNext and sing-box use `?format=json`. The sing-box shortcut starts in scan-only mode. |
| Clash | Clash Meta and Mihomo use YAML. |
| Happ | Links with SOCKS normalization and HTTP proxies omitted. |
| GhostLane | Link data with a dedicated import shortcut. |

The bot and dashboard list compatible apps under the same format. The dashboard filters downloads by operating system. App-specific QR codes, installation notes and protocol filters remain available. **Upgrading Hiddify profiles** — replace the retired `?format=hiddify` with `?format=json`, keeping the same token and any `&app=…` filter. A bare URL already detects Hiddify.

### Panel help

Hover over a control or focus it with the keyboard. For touch, select **?** or press **F1**, then select a control to read its explanation without activating it. Choose **Exit help** or press **Escape** before making changes. Detailed help icons in forms remain available.

### Subscription delivery and Pulse diagnostics

Use **Settings → Subscription** to preview node names by client, group and inbound or enable ISP health ordering. Pulse needs a local ASN database and recent traffic. In **Pulse → Networks & map → Diagnostics**, compare replies, short sessions, TLS handshakes and available Linux TCP measurements. Recognized sing-box versions receive compatible JSON adjustments on the same URL. See [setup, version limits and scoring](docs/en/README.md#subscription-order-compatibility-and-names).

### Sales and invoices

Under **Settings → xS-Pay**, enable the gateway, then allow **Telegram** and **Subscriber dashboard** on the offer. Include Kartik in its allowed methods or leave the list empty for all eligible methods. Subscribers choose the provider in the bot. Kartik opens its hosted payment page, while manual transfers use the configured proof instructions. See the [payment guide](frontend/payments.md).

The private dashboard keeps invoice history collapsed. In **Clients → Edit → Telegram · xS-Pay → Clear dashboard history**, an administrator can hide that client's past invoices while preserving balances, open orders and the payment ledger.

### Shared upstream references

For concepts shared with s-ui, see the original [English guide](https://docs.alireza0.dev/docs/s-ui/) or [راهنمای فارسی](https://docs.alireza0.dev/fa/docs/s-ui/). Use the xS-UI guides above for installation, subscription formats, paths and settings specific to this fork.

| Page | Contents |
|------|----------|
| [Subscription Service](https://github.com/alireza0/s-ui/wiki/Subscription-Service) | Subscription URLs, the original formats, response headers |
| [Subscription JSON Template](https://github.com/alireza0/s-ui/wiki/Subscription-JSON-Template) | Structure and supported keys of the sing-box subscription template |
| [Subscription Clash Template](https://github.com/alireza0/s-ui/wiki/Subscription-Clash-Template) | The Clash.Meta template, proxy groups and filters |
| [API Documentation](https://github.com/alireza0/s-ui/wiki/API-Documentation) | The token-authenticated REST API (`/apiv2`) |
| [Configuration Objects](https://github.com/alireza0/s-ui/wiki/Configuration-Objects) | Shape of the objects read and written through the API |
| [Settings Reference](https://github.com/alireza0/s-ui/wiki/Settings-Reference) | Shared settings and defaults |

## Default Installation Information
- Panel Port: 2095
- Panel Path: /app/
- Subscription Port: 2096
- Subscription Path: /sub/
- User/Password: admin

## Install or upgrade

The installer verifies signed release checksums against the xS-UI release workflow. Earlier releases through v1.2.5 use pinned checksum manifests. On platforms without a bundled Cosign download, install Cosign 3 first.

### Linux
```sh
bash <(curl -fsSL https://raw.githubusercontent.com/Sownix21/xS-UI/main/install.sh)
```

For installations using the former service name, run the installer once to migrate the service and retain the existing database.

#### Installer language

The installer is available in the same six languages as the panel: `en` (default), `fa`, `ru`, `vi`, `zhcn`, `zhtw`. Choose one with the `XSUI_LANG` environment variable (when unset, your system `$LANG` is used as a hint):

```sh
XSUI_LANG=fa bash <(curl -fsSL https://raw.githubusercontent.com/Sownix21/xS-UI/main/install.sh)
```

### Alpine Linux
Alpine uses `apk` and OpenRC instead of `apt`/systemd. The install script detects Alpine automatically and sets up an OpenRC service. Since Alpine has no `bash` by default, install it first:

```sh
apk add bash curl
bash -c 'bash <(curl -fsSL https://raw.githubusercontent.com/Sownix21/xS-UI/main/install.sh)'
```

Manage the service with OpenRC: `rc-service xS-UI start|stop|restart` and `rc-update add xS-UI default`.

### Windows
1. Download the latest Windows release from [GitHub Releases](https://github.com/Sownix21/xS-UI/releases/latest)
2. Extract the ZIP file
3. Run `install-windows.bat` as Administrator
4. Follow the installation wizard

## Install a specific release

Set `VERSION` to a published numeric xS-UI release tag, then run the installer from that tag.

```sh
bash <(curl -fsSL "https://raw.githubusercontent.com/Sownix21/xS-UI/$VERSION/install.sh") "$VERSION"
```

## Manual installation

### Linux

Download the archive for your architecture and its `SHA256SUMS` file from the same [release](https://github.com/Sownix21/xS-UI/releases/latest). Verify the archive, extract its `xS-UI/` directory into `/usr/local/`, then install the bundled service and command as root.

```sh
install -m 0755 /usr/local/xS-UI/xS-UI.sh /usr/bin/xS-UI
install -m 0644 /usr/local/xS-UI/xS-UI.service /etc/systemd/system/xS-UI.service
systemctl daemon-reload
systemctl enable --now xS-UI
```

### Windows
1. Get the latest Windows version from GitHub: [https://github.com/Sownix21/xS-UI/releases/latest](https://github.com/Sownix21/xS-UI/releases/latest)
2. Download the appropriate Windows package (e.g., `xS-UI-windows-amd64.zip`)
3. Extract the ZIP file to a directory of your choice
4. Run `install-windows.bat` as Administrator
5. Follow the installation wizard
6. Access the panel at http://localhost:2095/app

## Uninstall xS-UI

### systemd
```sh
sudo -i

systemctl disable xS-UI  --now

rm -f /etc/systemd/system/xS-UI.service
systemctl daemon-reload

rm -fr /usr/local/xS-UI
rm /usr/bin/xS-UI
```

### Alpine (OpenRC)
```sh
rc-service xS-UI stop
rc-update del xS-UI default
rm -f /etc/init.d/xS-UI

rm -fr /usr/local/xS-UI
rm /usr/bin/xS-UI
```

## Install using Docker

<details>
   <summary>Click for details</summary>

### Usage

**Step 1:** Install Docker

```shell
curl -fsSL https://get.docker.com | sh
```

**Step 2:** Install xS-UI

> Docker compose method

```shell
mkdir xS-UI && cd xS-UI
wget -q https://raw.githubusercontent.com/Sownix21/xS-UI/main/docker-compose.yml
docker compose up -d
```

> Use docker

```shell
mkdir xS-UI && cd xS-UI
docker run -itd \
    -p 2095:2095 -p 2096:2096 -p 443:443 -p 80:80 \
    -v $PWD/db/:/app/db/ \
    -v $PWD/cert/:/app/cert/ \
    --name xS-UI --restart=unless-stopped \
    ghcr.io/sownix21/xs-ui:latest
```

> Build your own image

```shell
git clone https://github.com/Sownix21/xS-UI
cd xS-UI
docker build -t xs-ui .
```

</details>

## Build from source

Clone the repository and run the following from its root with Node 26, npm, the Go version in `go.mod` and a C compiler. The local build uses the portable protocol profile. Release builds also package platform-specific dependencies.

```sh
git clone https://github.com/Sownix21/xS-UI.git
cd xS-UI
bash build.sh
./xS-UI
```

The [frontend](frontend/) and Go backend build from the same commit. Submit interface and API changes together. The installed management command and service are both named `xS-UI`. See [migration from an earlier installation](MIGRATION.md) before upgrading.

## Languages

- English
- Farsi
- Vietnamese
- Chinese (Simplified)
- Chinese (Traditional)
- Russian

## Environment Variables

<details>
  <summary>Click for details</summary>

### Usage

| Variable       |                      Type                      | Default       |
| -------------- | :--------------------------------------------: | :------------ |
| XSUI_LOG_LEVEL  | `"debug"` \| `"info"` \| `"warn"` \| `"error"` | `"info"`      |
| XSUI_DEBUG      |                   `boolean`                    | `false`       |
| XSUI_BIN_FOLDER |                    `string`                    | `"bin"`       |
| XSUI_DB_FOLDER  |                    `string`                    | `"db"`        |
| SINGBOX_API    |                    `string`                    | -             |

</details>

## SSL Certificate

<details>
  <summary>Click for details</summary>

### Certbot

```bash
snap install core; snap refresh core
snap install --classic certbot
ln -s /snap/bin/certbot /usr/bin/certbot

certbot certonly --standalone --register-unsafely-without-email --non-interactive --agree-tos -d <Your Domain Name>
```

</details>

## License

Distributed under the [GNU GPL v3](LICENSE). Upstream copyright and license notices are retained.
