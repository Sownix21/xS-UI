# xS-UI frontend

![Liquid Glass overview](media/liquid-overview.png)

[Classic and Liquid Glass on desktop and mobile](screenshots.md)

This directory contains the Vue and Vuetify application served by the Go panel. Run these commands in this directory with Node 26.

```sh
npm ci
npm run dev
```

Open `/app/` on the development server. Vite proxies API requests to the local panel on port 2095. Use `npm test` for the component and model tests and `npm run build` for type checking and the production bundle. The [root build](../build.sh) embeds that bundle in the panel binary.
