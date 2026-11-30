@echo off
REM Windows CMD build for Pomra (no PowerShell required).
cd /d "%~dp0\.."
if not exist bin mkdir bin
go build -o bin\pomra.exe .\cmd\pomra
if errorlevel 1 exit /b 1
echo wrote bin\pomra.exe
echo Try: bin\pomra.exe explain
echo      bin\pomra.exe wow
echo      bin\pomra.exe doctor
