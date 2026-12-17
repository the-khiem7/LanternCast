param([string]$OutDir = (Join-Path $env:TEMP ("lanterncast-" + [guid]::NewGuid().ToString("N").Substring(0, 8))))
$ErrorActionPreference = "Stop"
$root = Split-Path -Parent $PSScriptRoot
New-Item -ItemType Directory -Force -Path $OutDir | Out-Null
Push-Location $root
try {
    go build -trimpath -o (Join-Path $OutDir "spike.exe") ./spike
    if ($LASTEXITCODE -ne 0) { throw "go build failed" }
} finally { Pop-Location }
Write-Output (Join-Path $OutDir "spike.exe")