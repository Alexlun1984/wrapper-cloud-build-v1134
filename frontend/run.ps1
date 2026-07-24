# Starts Next.js on port 3000 without inheriting backend PORT=8080.
$env:PORT = "3000"
Set-Location $PSScriptRoot
npm run dev
