@echo off
REM GAIA Personal AI Assistant — double-click starter (Windows)
REM Brand: https://donvitocodes.com
setlocal
cd /d "%~dp0"

title GAIA Personal AI Assistant Setup
echo ============================================
echo   GAIA Personal AI Assistant Setup
echo   donvitocodes.com
echo ============================================
echo.
echo Starting setup... your browser should open.
echo Keep this window open while you use setup.
echo.

set "BIN="
if exist "%~dp0gaia-setup-personal.exe" set "BIN=%~dp0gaia-setup-personal.exe"
if exist "%~dp0bin\gaia-setup-personal.exe" set "BIN=%~dp0bin\gaia-setup-personal.exe"
if exist "%~dp0gaia-setup-personal-windows-amd64.exe" set "BIN=%~dp0gaia-setup-personal-windows-amd64.exe"

if "%BIN%"=="" (
  echo ERROR: Could not find gaia-setup-personal.exe in this folder.
  echo Please re-download GAIA Personal Setup from donvitocodes.com
  echo.
  pause
  exit /b 1
)

where docker >nul 2>nul
if errorlevel 1 (
  echo NOTE: Docker Desktop is not detected yet.
  echo Install it from: https://www.docker.com/products/docker-desktop/
  echo You can still open setup, but Launch needs Docker running.
  echo.
)

"%BIN%" wizard
if errorlevel 1 (
  echo.
  echo Something went wrong. See the message above.
  pause
)
endlocal
