# Windows PowerShell build for Pomra (no Make required).
$ErrorActionPreference = "Stop"
Set-Location (Split-Path $PSScriptRoot -Parent)
New-Item -ItemType Directory -Force -Path bin | Out-Null
go build -o bin/pomra.exe ./cmd/pomra
Write-Host "wrote bin/pomra.exe"
Write-Host "Try: .\bin\pomra.exe explain"
Write-Host "     .\bin\pomra.exe wow"
Write-Host "     .\bin\pomra.exe doctor"
