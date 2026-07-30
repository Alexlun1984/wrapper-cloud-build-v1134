param(
    [string]$EnvironmentFile = "",
    [string]$OutputFile = ""
)

$ErrorActionPreference = "Stop"
$repositoryRoot = (Resolve-Path -LiteralPath (Join-Path $PSScriptRoot "..")).Path
$backendRoot = Join-Path $repositoryRoot "backend"
if ([string]::IsNullOrWhiteSpace($EnvironmentFile)) {
    $EnvironmentFile = Join-Path (Split-Path -Parent $repositoryRoot) ".env"
}
if ([string]::IsNullOrWhiteSpace($OutputFile)) {
    $OutputFile = Join-Path $repositoryRoot "data\embeddings\materials.json"
}

if (-not (Test-Path -LiteralPath $EnvironmentFile)) {
    throw "Environment file not found: $EnvironmentFile"
}

foreach ($line in Get-Content -LiteralPath $EnvironmentFile -Encoding UTF8) {
    $trimmed = $line.Trim()
    if (-not $trimmed -or $trimmed.StartsWith("#")) {
        continue
    }
    $parts = $trimmed.Split("=", 2)
    if ($parts.Count -ne 2) {
        continue
    }
    $name = $parts[0].Trim()
    if ($name -notin @("VOYAGE_API_KEY", "VOYAGE_MODEL")) {
        continue
    }
    [Environment]::SetEnvironmentVariable($name, $parts[1].Trim().Trim('"').Trim("'"), "Process")
}

if ([string]::IsNullOrWhiteSpace($env:VOYAGE_API_KEY)) {
    throw "VOYAGE_API_KEY is missing in $EnvironmentFile"
}

$env:GOTOOLCHAIN = "local"
$env:GOCACHE = Join-Path (Split-Path -Parent $repositoryRoot) ".cache\go-build"
$env:GOPATH = "C:\Users\Alexander\Documents\Codex\2026-07-21\new-chat\.cache\gopath"
$goExecutable = "C:\Users\Alexander\Documents\Codex\2026-07-21\new-chat\.tools\go1.26.5\go\bin\go.exe"

Push-Location $backendRoot
try {
    & $goExecutable run ./cmd/embed-materials -out $OutputFile
    if ($LASTEXITCODE -ne 0) {
        exit $LASTEXITCODE
    }
}
finally {
    Pop-Location
}
