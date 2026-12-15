# xS-UI frontend

![Liquid Glass overview](media/liquid-overview.png)

[Classic and Liquid Glass on desktop and mobile](screenshots.md)

This directory contains the Vue and Vuetify application served by the Go panel. Run these commands in this directory with Node 26.

```sh
npm ci
npm run dev
```

Open `/app/` on the development server. Vite proxies API requests to the local panel on port 2095. Use `npm test` for the component and model tests and `npm run build` for type checking and the production bundle. The [root build](../build.sh) embeds that bundle in the panel binary.

## Interface and deployment

Use the toolbar palette to switch Classic and Liquid Glass, pick an accent and reset it. Appearance and collapsed groups are browser preferences. Change language and brightness separately. The grouped drawer opens on hover on desktop and from the menu button on a touch screen.

The Application Center, delivery formats, alert preferences and geographic schedules are server settings. Configure them as an authenticated administrator. Use the Save button in each section. The subscription service renders all eight subscriber themes from the shared templates in `sub/`. Deploy the Go binary built with the matching Vue bundle to update both interfaces. Copying only the static files leaves the subscriber pages and access checks unchanged.

## Verification

Run `npm run lint -- --max-warnings=0`, `npm test` and `npm run build`. In the repository root run `go test ./...`. Check a private dashboard and its separate restricted page in a clean browser. Verify the selected language, QR actions, long labels at narrow widths and the Persian right-to-left view. Use a test account to verify imports in each supported app version before enabling Open app.

## xS-UI 1.3.0 guides

[English](../docs/en/README.md) · [فارسی](../docs/fa/README.md) · [Русский](../docs/ru/README.md) · [Tiếng Việt](../docs/vi/README.md) · [简体中文](../docs/zh-Hans/README.md) · [繁體中文](../docs/zh-Hant/README.md)
