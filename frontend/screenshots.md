# xS-UI screenshots

These are Chromium captures of the production frontend. The sample server hostname is `panel.example`. Traffic readings and client records come from local fixtures. Your dashboard displays your server’s hostname.

To reproduce the images, build the frontend with `npm ci` and `npm run build` in this directory. With Python Playwright and its Chromium browser installed, run `python capture_screenshots.py`.

## Liquid Glass

![Liquid Glass dashboard](media/liquid-overview.png)

<img src="media/liquid-login.png" width="320" alt="Liquid Glass sign-in on mobile"> <img src="media/liquid-clients.png" width="320" alt="Liquid Glass client management on mobile">

## Classic desktop overview

![Desktop overview](media/overview.png)

## Per-client limits

![Client editor with IP and connection limits](media/client-limits.png)

## Persian mobile view

<img src="media/mobile.png" width="320" alt="Persian dashboard in dark mode">
