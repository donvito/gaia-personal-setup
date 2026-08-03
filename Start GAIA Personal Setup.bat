@echo off
REM Convenience launcher at repo root (Windows Explorer double-click)
cd /d "%~dp0"
if not exist "bin\gaia-setup-personal.exe" (
  echo This Windows launcher needs bin\gaia-setup-personal.exe
  echo Build with: scripts\build.sh  or  go build -o bin\gaia-setup-personal.exe .\cmd\gaia-setup-personal
  pause
  exit /b 1
)

title GAIA Personal AI Assistant Setup
echo ============================================
echo   GAIA Personal AI Assistant Setup
echo   donvitocodes.com
echo ============================================
echo.
echo Starting setup... your browser should open.
echo Keep this window open while you use setup.
echo.

set "BIN=%~dp0bin\gaia-setup-personal.exe"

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
