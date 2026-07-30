$ErrorActionPreference = "Stop"
$repositoryRoot = (Resolve-Path -LiteralPath (Join-Path $PSScriptRoot "..")).Path

$env:NEXT_PUBLIC_DATA_SOURCE = "api"
$env:NEXT_PUBLIC_AUTH_MODE = "demo"
$env:NEXT_PUBLIC_API_URL = "http://localhost:8080/api/v1"
$env:NEXT_PUBLIC_API_TOKEN = "local-master-02-token"
$env:NEXT_PUBLIC_HR_API_TOKEN = "local-hr-01-token"
$env:NEXT_PUBLIC_EMPLOYEE_API_TOKEN = "local-employee-02-token"
$env:NEXT_PUBLIC_ADMIN_API_TOKEN = "local-admin-01-token"
$env:NEXT_PUBLIC_STUDENT_API_TOKEN = "local-student-01-token"
$env:NEXT_PUBLIC_CURATOR_API_TOKEN = "local-curator-01-token"

Set-Location (Join-Path $repositoryRoot "frontend")
npm.cmd start
exit $LASTEXITCODE
