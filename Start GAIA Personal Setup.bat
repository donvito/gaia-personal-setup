@echo off
REM Convenience launcher at repo root (Windows Explorer double-click)
cd /d "%~dp0"
if not exist "bin\gaia-setup-personal.exe" (
  if exist "bin\gaia-setup-personal" (
    echo This Windows launcher needs bin\gaia-setup-personal.exe
    echo Build with: scripts\build.sh  or  go build -o bin\gaia-setup-personal.exe .\cmd\gaia-setup-personal
    pause
    exit /b 1
  )
)
call "%~dp0packaging\windows\Start GAIA Personal Setup.bat"
