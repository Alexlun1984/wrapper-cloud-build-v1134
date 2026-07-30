param(
    [string]$ApiExecutable = ""
)

$ErrorActionPreference = "Stop"
$repositoryRoot = (Resolve-Path -LiteralPath (Join-Path $PSScriptRoot "..")).Path
$environmentFile = Join-Path (Split-Path -Parent $repositoryRoot) ".env"
if ([string]::IsNullOrWhiteSpace($ApiExecutable)) {
    $ApiExecutable = Join-Path (Split-Path -Parent $repositoryRoot) ".cache\wrapper-api-glossary.exe"
}

if (Test-Path -LiteralPath $environmentFile) {
    foreach ($line in Get-Content -LiteralPath $environmentFile -Encoding UTF8) {
        $trimmed = $line.Trim()
        if (-not $trimmed -or $trimmed.StartsWith("#")) {
            continue
        }
        $parts = $trimmed.Split("=", 2)
        if ($parts.Count -eq 2) {
            [Environment]::SetEnvironmentVariable(
                $parts[0].Trim(),
                $parts[1].Trim().Trim('"').Trim("'"),
                "Process"
            )
        }
    }
}

$env:STORAGE_MODE = "fixture"
$env:MATERIAL_EMBEDDINGS_PATH = Join-Path $repositoryRoot "data\embeddings\materials.json"
Set-Location (Join-Path $repositoryRoot "backend")
& $ApiExecutable
exit $LASTEXITCODE
