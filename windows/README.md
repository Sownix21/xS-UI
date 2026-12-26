# Windows Files

This directory contains all Windows-specific files for xS-UI.

[View the Classic and Liquid Glass interfaces](../frontend/screenshots.md).

## Available Files:

- **xS-UI-windows.xml**: Windows Service configuration
- **install-windows.bat**: Installation script
- **xS-UI.bat**: Control panel
- **uninstall-windows.bat**: Uninstallation script
- **build-windows.bat**: Simple build script for CMD
- **build-windows.ps1**: Advanced build script for PowerShell

## Usage:

To install xS-UI on Windows:
1. Run `install-windows.bat` as Administrator
2. Follow the installation wizard
3. Use `xS-UI.bat` for management

To build from source:
- With CMD: `build-windows.bat`
- With PowerShell: `.\build-windows.ps1`

## Upgrading and checking the service

Before replacing the installation, download a database backup and save certificates and the Telegram worker directory separately. Keep the previous binary until the new version starts. Verify the service account can read the TLS files and write the database directory. Install Python 3.10 or later with venv for the integrated Telegram bot. Restart the service after changing its environment.

Open System Info and confirm the version. Test both the panel and subscription HTTPS addresses, including any reverse proxy path. In Rules, refresh saved geographic sets and restart the core once after the first successful download. Keep the database folder writable for subsequent automatic updates. On a new host reinstall the optional Pulse lookup files.

For recovery, use Backup & Restore to preview the SQLite file, inspect certificate paths and check access before confirming. On the restored installation verify a test client, an Application Center import, Telegram delivery and the configured payment callbacks before reopening sales.

After updating the panel and its bundled worker, check the [subscription formats](../docs/en/README.md#2-distribute-the-correct-link) and [Telegram checkout](../frontend/payments.md#offer-checkout-in-telegram). Explicit Hiddify profiles now use `?format=json`.

## xS-UI 1.3.6 guides

[English](../docs/en/README.md) · [فارسی](../docs/fa/README.md) · [Русский](../docs/ru/README.md) · [Tiếng Việt](../docs/vi/README.md) · [简体中文](../docs/zh-Hans/README.md) · [繁體中文](../docs/zh-Hant/README.md)
