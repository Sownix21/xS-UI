# Moving an existing panel to xS-UI

The first release with the renamed packages uses the case-sensitive management command and service name `xS-UI`. For this upgrade, use the installer from the new release tag. Older in-panel updaters look for the previous archive names.

For the previous xS-SUI package, run the new tagged installer once. It reuses the existing installation directory and switches to the xS-UI service. The manual steps below cover the original upstream layout.

Panel backups made after migration include Telegram connection settings and credentials, the subscription dashboard preset, and client limits. The same backup includes the managed bot’s assignments, sales history, guides, and runtime preferences.

## Linux

1. Export a panel backup. Record your certificate paths, custom service environment, ports and URLs.
2. Stop and disable the previous service. For systemd run `systemctl disable --now s-ui`. For OpenRC run `rc-service s-ui stop` and `rc-update del s-ui default`.
3. With the service stopped, copy the **entire** database directory, including any SQLite sidecar files. For a default installation, run `install -d /usr/local/xS-UI/db` and `cp -a /usr/local/s-ui/db/. /usr/local/xS-UI/db/`. Preserve any certificate or external data paths referenced by your configuration. Copy custom systemd drop-ins to `/etc/systemd/system/xS-UI.service.d/` and review paths in them before installation.
4. Run the tagged installer from the [installation guide](README.md). Keep the current credentials and settings when prompted. Sign in again, verify the client list and run `xS-UI status`. Keep the stopped installation and its backup until you verify the new panel.

## Windows and containers

On Windows, stop and disable the old service, copy the stopped database directory to `C:\Program Files\xS-UI\db`, and keep any referenced certificate files accessible. Run the new Windows installer. The installer preserves settings and credentials when it finds the existing database.

For Compose, stop the previous stack with its original compose file before switching to the new one. Retain the database and certificate mounts, ports, and project directory. Start the new stack with `docker compose up -d`.

New databases use `xS-UI.db`. The panel opens an existing `s-ui.db` in place when the new filename is absent. Environment options now use `XSUI_` and take precedence over the previous `SUI_` options.
