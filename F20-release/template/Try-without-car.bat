@echo off
rem Starts the F20 Tools installer with a pretend car in memory. Nothing is sent to a real car.
cd /d "%~dp0"
if /i "%PROCESSOR_ARCHITECTURE%"=="ARM64" (arm64\F20ToolsInstaller.exe --simulate) else (x64\F20ToolsInstaller.exe --simulate)
