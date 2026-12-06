@echo off
setlocal enabledelayedexpansion

echo ========================================
echo xS-UI Windows Installer
echo ========================================

REM Check if running as Administrator
net session >nul 2>&1
if %errorLevel% neq 0 (
    echo Error: This script must be run as Administrator
    echo Right-click on this file and select "Run as administrator"
    pause
    exit /b 1
)

cd /d "%~dp0"
REM Set installation directory
set "INSTALL_DIR=C:\Program Files\xS-UI"
set "SERVICE_NAME=xS-UI"

echo Installing xS-UI to: %INSTALL_DIR%

REM Preserve the existing installation and absolute paths to its database and certificates.
set "PREVIOUS_DIR=C:\Program Files\xS-SUI"
if exist "%PREVIOUS_DIR%\" if not exist "%INSTALL_DIR%\" (
    mklink /J "%INSTALL_DIR%" "%PREVIOUS_DIR%" || exit /b 1
)
if exist "%INSTALL_DIR%\xS-SUI-service.exe" (
    sc query xS-SUI >nul 2>&1
    if not errorlevel 1 (
        powershell -NoProfile -Command "Stop-Service -Name xS-SUI -ErrorAction Stop; Set-Service -Name xS-SUI -StartupType Disabled" || exit /b 1
    )
)
sc query xS-UI >nul 2>&1
if not errorlevel 1 powershell -NoProfile -Command "Stop-Service -Name xS-UI -ErrorAction Stop" || exit /b 1

REM Create installation directory
if not exist "%INSTALL_DIR%" mkdir "%INSTALL_DIR%"
if not exist "%INSTALL_DIR%\db" mkdir "%INSTALL_DIR%\db"
if not exist "%INSTALL_DIR%\logs" mkdir "%INSTALL_DIR%\logs"
if not exist "%INSTALL_DIR%\cert" mkdir "%INSTALL_DIR%\cert"

REM Copy files
echo Copying files...
if exist "libcronet.dll" copy /Y "libcronet.dll" "%INSTALL_DIR%\" >nul
copy "xS-UI.exe" "%INSTALL_DIR%\" >nul
copy "xS-UI-windows.xml" "%INSTALL_DIR%\" >nul
copy "xS-UI.bat" "%INSTALL_DIR%\" >nul

REM Check if WinSW is available
set "WINSW_PATH=%INSTALL_DIR%\winsw.exe"
if not exist "%WINSW_PATH%" (
    echo Downloading WinSW...
    powershell -Command "& {Invoke-WebRequest -Uri 'https://github.com/winsw/winsw/releases/download/v2.12.0/WinSW-x64.exe' -OutFile '%WINSW_PATH%'}"
    if exist "%WINSW_PATH%" (
        echo WinSW downloaded successfully
    ) else (
        echo Warning: Failed to download WinSW. Service installation will be skipped.
        echo You can manually download WinSW from: https://github.com/winsw/winsw/releases
    )
)

REM Install Windows Service
if exist "%WINSW_PATH%" (
    echo Installing Windows Service...
    cd /d "%INSTALL_DIR%"
    copy "winsw.exe" "xS-UI-service.exe" >nul
    copy "xS-UI-windows.xml" "xS-UI-service.xml" >nul
        
    REM Install service
    xS-UI-service.exe install
    if %errorLevel% equ 0 (
        echo Service installed successfully
    ) else (
        echo Warning: Failed to install service. You can install it manually later.
    )
)

REM Preserve settings and credentials when upgrading an existing database.
set "DB_DIR=%XSUI_DB_FOLDER%"
if not defined XSUI_DB_FOLDER set "DB_DIR=%SUI_DB_FOLDER%"
if not defined DB_DIR set "DB_DIR=%INSTALL_DIR%\db"
set "EXISTING_DB="
if exist "%DB_DIR%\xS-UI.db" set "EXISTING_DB=1"
if exist "%DB_DIR%\xS-SUI.db" set "EXISTING_DB=1"
if exist "%DB_DIR%\s-ui.db" set "EXISTING_DB=1"

REM Run migration
echo Running database migration...
cd /d "%INSTALL_DIR%"
xS-UI.exe migrate
if %errorLevel% equ 0 (
    echo Migration completed successfully
) else (
    echo Warning: Migration failed or database is new
)

if defined EXISTING_DB goto start_service

REM Get network configuration
echo.
echo ========================================
echo Network Configuration
echo ========================================

REM Get local IP addresses
echo Available IP addresses:
for /f "tokens=2 delims=:" %%i in ('ipconfig ^| findstr /i "IPv4"') do (
    echo   %%i
)

REM Get panel configuration
echo.
set /p panel_port="Enter panel port (default: 2095): "
if "%panel_port%"=="" set "panel_port=2095"

set /p panel_path="Enter panel path (default: /app/): "
if "%panel_path%"=="" set "panel_path=/app/"

set /p sub_port="Enter subscription port (default: 2096): "
if "%sub_port%"=="" set "sub_port=2096"

set /p sub_path="Enter subscription path (default: /sub/): "
if "%sub_path%"=="" set "sub_path=/sub/"

REM Apply settings
echo.
echo Applying settings...
cd /d "%INSTALL_DIR%"
xS-UI.exe setting -port %panel_port% -path "%panel_path%" -subPort %sub_port% -subPath "%sub_path%"

REM Get admin credentials
echo.
echo ========================================
echo Admin Configuration
echo ========================================

xS-UI.exe admin -interactive
if errorlevel 1 exit /b 1

:start_service
REM Start service
echo Starting xS-UI service...
net start %SERVICE_NAME%
if %errorLevel% equ 0 (
    echo Service started successfully
) else (
    echo Warning: Failed to start service. You can start it manually later.
)

REM Create desktop shortcut
echo Creating desktop shortcut...
set "DESKTOP=%USERPROFILE%\Desktop"
if exist "%DESKTOP%" (
    powershell -Command "& {$WshShell = New-Object -comObject WScript.Shell; $Shortcut = $WshShell.CreateShortcut('%DESKTOP%\xS-UI.lnk'); $Shortcut.TargetPath = '%INSTALL_DIR%\xS-UI.bat'; $Shortcut.WorkingDirectory = '%INSTALL_DIR%'; $Shortcut.Description = 'xS-UI Control Panel'; $Shortcut.Save()}"
    echo Desktop shortcut created
)

REM Create Start Menu shortcut
echo Creating Start Menu shortcut...
set "START_MENU=%APPDATA%\Microsoft\Windows\Start Menu\Programs"
if exist "%START_MENU%" (
    if not exist "%START_MENU%\xS-UI" mkdir "%START_MENU%\xS-UI"
    powershell -Command "& {$WshShell = New-Object -comObject WScript.Shell; $Shortcut = $WshShell.CreateShortcut('%START_MENU%\xS-UI\xS-UI Control Panel.lnk'); $Shortcut.TargetPath = '%INSTALL_DIR%\xS-UI.bat'; $Shortcut.WorkingDirectory = '%INSTALL_DIR%'; $Shortcut.Description = 'xS-UI Control Panel'; $Shortcut.Save()}"
    echo Start Menu shortcut created
)

REM Set permissions
echo Setting permissions...
icacls "%INSTALL_DIR%" /grant "Users:(OI)(CI)RX" /T >nul
icacls "%INSTALL_DIR%\db" /grant "Users:(OI)(CI)F" /T >nul
icacls "%INSTALL_DIR%\logs" /grant "Users:(OI)(CI)F" /T >nul

REM Create environment variable
echo Setting environment variable...
setx XSUI_HOME "%INSTALL_DIR%" /M >nul

REM Show final configuration
echo.
echo ========================================
echo Installation completed successfully!
echo ========================================
echo.
echo xS-UI has been installed to: %INSTALL_DIR%
echo.
echo Configuration:
echo   Panel Port: %panel_port%
echo   Panel Path: %panel_path%
echo   Subscription Port: %sub_port%
echo   Subscription Path: %sub_path%
echo   Admin Username: %admin_username%
echo.
echo Access URLs:
for /f "tokens=2 delims=:" %%i in ('ipconfig ^| findstr /i "IPv4"') do (
    set "ip=%%i"
    set "ip=!ip: =!"
    echo   Panel: http://!ip!:%panel_port%%panel_path%
    echo   Subscription: http://!ip!:%sub_port%%sub_path%
)
echo.
echo Service name: %SERVICE_NAME%
echo.
echo Useful commands:
echo   net start %SERVICE_NAME%    - Start the service
echo   net stop %SERVICE_NAME%     - Stop the service
echo   sc query %SERVICE_NAME%     - Check service status
echo.
echo You can also use the desktop shortcut or Start Menu item.
echo.
pause
