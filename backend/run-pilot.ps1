param(
    [string]$EnvFile = (Join-Path $PSScriptRoot '..\.env.pilot'),
    [switch]$CheckOnly
)

$resolvedEnvFile = [System.IO.Path]::GetFullPath($EnvFile)
if (-not (Test-Path -LiteralPath $resolvedEnvFile)) {
    throw "Pilot environment file was not found: $resolvedEnvFile. Copy .env.pilot.example to .env.pilot first."
}

Get-Content -LiteralPath $resolvedEnvFile -Encoding UTF8 | ForEach-Object {
    $line = $_.Trim()
    if ($line -and -not $line.StartsWith('#') -and $line.Contains('=')) {
        $parts = $line.Split('=', 2)
        [System.Environment]::SetEnvironmentVariable($parts[0].Trim(), $parts[1], 'Process')
    }
}

$required = @(
    'DATABASE_PATH',
    'UPLOAD_DIRECTORY',
    'TENANT_ID',
    'AUTH_SIGNING_SECRET',
    'BOOTSTRAP_ADMIN_ID',
    'BOOTSTRAP_ADMIN_EMAIL',
    'BOOTSTRAP_ADMIN_NAME',
    'BOOTSTRAP_ADMIN_PASSWORD'
)
foreach ($name in $required) {
    $value = [System.Environment]::GetEnvironmentVariable($name, 'Process')
    if ([string]::IsNullOrWhiteSpace($value) -or $value -match '^CHANGE_ME') {
        throw "Pilot configuration requires a real value for $name."
    }
}

$goExecutable = $env:GO_EXE
if (-not $goExecutable) {
    $goCommand = Get-Command go -ErrorAction SilentlyContinue
    if ($goCommand) {
        $goExecutable = $goCommand.Source
    }
}
if (-not $goExecutable -or -not (Test-Path -LiteralPath $goExecutable)) {
    throw 'Go 1.26+ was not found. Set GO_EXE or add go.exe to PATH.'
}

$env:GOTOOLCHAIN = 'local'
Set-Location $PSScriptRoot
& $goExecutable run ./cmd/config-check
if ($LASTEXITCODE -ne 0) {
    exit $LASTEXITCODE
}
if ($CheckOnly) {
    Write-Host 'Pilot configuration check passed. Secrets were not printed.'
    exit 0
}

$cgo = (& $goExecutable env CGO_ENABLED).Trim()
$compiler = Get-Command gcc -ErrorAction SilentlyContinue
if ($cgo -ne '1' -or -not $compiler) {
    throw 'DuckDB requires CGO_ENABLED=1 and gcc. Install a C/C++ toolchain before starting the pilot API.'
}

& $goExecutable run ./cmd/api
