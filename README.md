# xS-UI

xS-UI is a sing-box administration panel forked from [alireza0’s S-UI](https://github.com/alireza0/s-ui). It ships a Vue interface, live traffic charts, client subscriptions and per-client concurrency limits in one binary.

![xS-UI overview with sample telemetry](frontend/media/overview.png)

[Client editor and mobile screenshots](frontend/screenshots.md)

## Client limits

Open **Clients**, edit a client and set **Active IP limit** or **Connection limit**. Zero means unlimited. The API fields are `ipLimit` and `connectionLimit`. Existing clients default to zero.

One IP slot covers all active streams from the same source address across that client’s inbounds. Devices sharing a NAT address share a slot. A reverse proxy or CDN may make several clients appear under its address. The connection cap counts authenticated TCP streams and UDP associations routed by this panel. An IP slot becomes available when its last stream closes. Limits apply to new admissions immediately after saving. Existing streams can finish, or an admin can disconnect the client from the sessions view. Each panel instance maintains its own counts.

## Supported Platforms
| Platform | Architecture | Status |
|----------|--------------|---------|
| Linux    | amd64, arm64, armv7, armv6, armv5, 386, s390x | ✅ Supported |
| Windows  | amd64, arm64 | ✅ Supported |
| macOS    | amd64, arm64 | 🚧 Experimental |

## Documentation

Upstream documentation for shared features is available in the [S-UI wiki](https://github.com/alireza0/s-ui/wiki):

| Page | Contents |
|------|----------|
| [Subscription Service](https://github.com/alireza0/s-ui/wiki/Subscription-Service) | Subscription URLs, the three formats, response headers |
| [Subscription JSON Template](https://github.com/alireza0/s-ui/wiki/Subscription-JSON-Template) | Structure and supported keys of the sing-box subscription template |
| [Subscription Clash Template](https://github.com/alireza0/s-ui/wiki/Subscription-Clash-Template) | The Clash.Meta template, proxy groups and filters |
| [API Documentation](https://github.com/alireza0/s-ui/wiki/API-Documentation) | The token-authenticated REST API (`/apiv2`) |
| [Configuration Objects](https://github.com/alireza0/s-ui/wiki/Configuration-Objects) | Shape of the objects read and written through the API |
| [Settings Reference](https://github.com/alireza0/s-ui/wiki/Settings-Reference) | Every panel setting and its default |

## Default Installation Information
- Panel Port: 2095
- Panel Path: /app/
- Subscription Port: 2096
- Subscription Path: /sub/
- User/Password: admin

## Install or upgrade

The installer downloads the latest published xS-UI release and verifies its archive against SHA256SUMS. Publish a release with platform assets before distributing these commands.

### Linux
```sh
bash <(curl -fsSL https://raw.githubusercontent.com/Sownix21/xS-UI/main/install.sh)
```

#### Installer language

The installer is available in the same six languages as the panel: `en` (default), `fa`, `ru`, `vi`, `zhcn`, `zhtw`. Choose one with the `SUI_LANG` environment variable (when unset, your system `$LANG` is used as a hint):

```sh
SUI_LANG=fa bash <(curl -fsSL https://raw.githubusercontent.com/Sownix21/xS-UI/main/install.sh)
```

### Alpine Linux
Alpine uses `apk` and OpenRC instead of `apt`/systemd. The install script detects Alpine automatically and sets up an OpenRC service. Since Alpine has no `bash` by default, install it first:

```sh
apk add bash curl
bash -c 'bash <(curl -fsSL https://raw.githubusercontent.com/Sownix21/xS-UI/main/install.sh)'
```

Manage the service with OpenRC: `rc-service s-ui start|stop|restart` and `rc-update add s-ui default`.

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

Download the archive for your architecture and its `SHA256SUMS` file from the same [release](https://github.com/Sownix21/xS-UI/releases/latest). Verify the archive, extract its `s-ui/` directory into `/usr/local/`, then install the bundled service and command as root.

```sh
install -m 0755 /usr/local/s-ui/s-ui.sh /usr/bin/s-ui
install -m 0644 /usr/local/s-ui/s-ui.service /etc/systemd/system/s-ui.service
systemctl daemon-reload
systemctl enable --now s-ui
```

### Windows
1. Get the latest Windows version from GitHub: [https://github.com/Sownix21/xS-UI/releases/latest](https://github.com/Sownix21/xS-UI/releases/latest)
2. Download the appropriate Windows package (e.g., `s-ui-windows-amd64.zip`)
3. Extract the ZIP file to a directory of your choice
4. Run `install-windows.bat` as Administrator
5. Follow the installation wizard
6. Access the panel at http://localhost:2095/app

## Uninstall xS-UI

### systemd
```sh
sudo -i

systemctl disable s-ui  --now

rm -f /etc/systemd/system/s-ui.service
systemctl daemon-reload

rm -fr /usr/local/s-ui
rm /usr/bin/s-ui
```

### Alpine (OpenRC)
```sh
rc-service s-ui stop
rc-update del s-ui default
rm -f /etc/init.d/s-ui

rm -fr /usr/local/s-ui
rm /usr/bin/s-ui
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
mkdir s-ui && cd s-ui
wget -q https://raw.githubusercontent.com/Sownix21/xS-UI/main/docker-compose.yml
docker compose up -d
```

> Use docker

```shell
mkdir s-ui && cd s-ui
docker run -itd \
    -p 2095:2095 -p 2096:2096 -p 443:443 -p 80:80 \
    -v $PWD/db/:/app/db/ \
    -v $PWD/cert/:/app/cert/ \
    --name s-ui --restart=unless-stopped \
    ghcr.io/sownix21/xs-ui:latest
```

> Build your own image

```shell
git clone https://github.com/Sownix21/xS-UI
cd xS-UI
docker build -t s-ui .
```

</details>

## Build from source

Clone the repository and run the following from its root with Node 26, npm, the Go version in `go.mod` and a C compiler. The local build uses the portable protocol profile. Release builds also package platform-specific dependencies.

```sh
git clone https://github.com/Sownix21/xS-UI.git
cd xS-UI
bash build.sh
./sui
```

The [frontend](frontend/) and Go backend build from the same commit. Submit interface and API changes together. Existing installations retain the `s-ui` service, command, database filename and release archive names.

## Languages

- English
- Farsi
- Vietnamese
- Chinese (Simplified)
- Chinese (Traditional)
- Russian

## Features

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

## Environment Variables

<details>
  <summary>Click for details</summary>

### Usage

| Variable       |                      Type                      | Default       |
| -------------- | :--------------------------------------------: | :------------ |
| SUI_LOG_LEVEL  | `"debug"` \| `"info"` \| `"warn"` \| `"error"` | `"info"`      |
| SUI_DEBUG      |                   `boolean`                    | `false`       |
| SUI_BIN_FOLDER |                    `string`                    | `"bin"`       |
| SUI_DB_FOLDER  |                    `string`                    | `"db"`        |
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
