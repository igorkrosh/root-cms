# Adds Caddy's local CA to LocalMachine\Root (Windows).
# Run as administrator; the caddy container must be running.
$ErrorActionPreference = 'Stop'

Set-Location (Join-Path $PSScriptRoot '..\..\..')

$service = 'caddy'
$remoteCert = '/data/caddy/pki/authorities/local/root.crt'
$tmpCert = Join-Path $env:TEMP 'root-cms-caddy-ca.crt'

if (-not (docker compose ps --status running --format '{{.Name}}' $service)) {
    throw "Service $service is not running: docker compose up -d $service"
}

docker compose cp "${service}:${remoteCert}" $tmpCert
Import-Certificate -FilePath $tmpCert -CertStoreLocation Cert:\LocalMachine\Root | Out-Null
Remove-Item -LiteralPath $tmpCert -Force

Write-Host 'CA added to LocalMachine\Root.'
