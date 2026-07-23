# Starts the HTTP API with in-memory fixtures and no third-party Go modules.
# This mode is for offline frontend/API acceptance only; it is not persistent.
$envFilePath = Join-Path $PSScriptRoot '..\.env'

if (Test-Path -LiteralPath $envFilePath) {
    Get-Content -LiteralPath $envFilePath -Encoding UTF8 | ForEach-Object {
        $line = $_.Trim()
        if ($line -and -not $line.StartsWith('#') -and $line.Contains('=')) {
            $parts = $line.Split('=', 2)
            [System.Environment]::SetEnvironmentVariable($parts[0].Trim(), $parts[1].Trim(), 'Process')
        }
    }
}

$env:STORAGE_MODE = 'fixture'

$goExecutable = $env:GO_EXE
if (-not $goExecutable) {
    $goCommand = Get-Command go -ErrorAction SilentlyContinue
    if ($goCommand) {
        $goExecutable = $goCommand.Source
    }
}

if (-not $goExecutable) {
    $portableGo = Join-Path $PSScriptRoot '..\..\..\.toolchains\go1.26.5-full\go\bin\go.exe'
    if (Test-Path -LiteralPath $portableGo) {
        $goExecutable = $portableGo
    }
}

if (-not $goExecutable -or -not (Test-Path -LiteralPath $goExecutable)) {
    throw 'Go 1.26+ was not found. Set GO_EXE or add go.exe to PATH.'
}

$workspaceCache = Join-Path $PSScriptRoot '..\..\..\.cache'
$env:GOCACHE = Join-Path $workspaceCache 'go-build'
$env:GOPATH = Join-Path $workspaceCache 'gopath'
$env:GOTOOLCHAIN = 'local'

Set-Location $PSScriptRoot
& $goExecutable run '-modfile=go.fixture.mod' ./cmd/api-fixture
