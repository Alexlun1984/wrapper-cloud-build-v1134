# Loads root .env when present and runs the API from the backend module.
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

$machinePath = [System.Environment]::GetEnvironmentVariable('Path', 'Machine')
$userPath = [System.Environment]::GetEnvironmentVariable('Path', 'User')
$env:Path = "$machinePath;$userPath"

Set-Location $PSScriptRoot
go run ./cmd/api
