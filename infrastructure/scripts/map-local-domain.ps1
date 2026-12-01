# Maps dev hosts to 127.0.0.1 in the hosts file (Windows). Idempotent.
# Run as administrator. Default hosts: APP_DOMAIN and admin.APP_DOMAIN;
# extra hosts come as arguments:
#   .\map-local-domain.ps1 site-a.localhost
$ErrorActionPreference = 'Stop'

$domain = if ($env:APP_DOMAIN) { $env:APP_DOMAIN } else { 'root-cms.localhost' }
$hostsFile = if ($env:HOSTS_FILE) { $env:HOSTS_FILE } else { Join-Path $env:SystemRoot 'System32\drivers\etc\hosts' }

$hosts = @($domain, "admin.$domain") + $args
$added = 0

foreach ($hostName in $hosts) {
    $pattern = "(^|\s)$([regex]::Escape($hostName))(\s|$)"
    $present = Get-Content -LiteralPath $hostsFile |
        Where-Object { $_ -notmatch '^\s*#' -and $_ -match $pattern }

    if ($present) {
        continue
    }

    Add-Content -LiteralPath $hostsFile -Value "127.0.0.1 $hostName"
    Write-Host "added to ${hostsFile}: 127.0.0.1 $hostName"
    $added++
}

if ($added -eq 0) {
    Write-Host "hosts already mapped: $($hosts -join ', ')"
}
