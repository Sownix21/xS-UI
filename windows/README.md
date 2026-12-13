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
