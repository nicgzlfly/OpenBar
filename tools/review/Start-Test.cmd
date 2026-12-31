@echo off
setlocal
cd /d "%~dp0"
set "APPDATA=%~dp0Profile\Roaming"
set "LOCALAPPDATA=%~dp0Profile\Local"
if not exist "%APPDATA%" mkdir "%APPDATA%"
if not exist "%LOCALAPPDATA%" mkdir "%LOCALAPPDATA%"
start "" "%~dp0OpenBar.exe"
