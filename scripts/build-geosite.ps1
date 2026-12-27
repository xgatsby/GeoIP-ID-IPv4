# Build GeoSite Indonesia Rule-Set
# Quick rebuild script for geosite-indonesia.srs

param(
    [switch]$Verbose
)

$ErrorActionPreference = "Stop"
$basePath = "d:\GeoIP ID IPv4"

Write-Host "`n========================================" -ForegroundColor Cyan
Write-Host "  GeoSite Indonesia Build Script" -ForegroundColor Cyan
Write-Host "========================================`n" -ForegroundColor Cyan

# Step 1: Extract domains from manual list
Write-Host "[1/4] Extracting domains from manual list..." -ForegroundColor Yellow

$rawContent = Get-Content "$basePath\data\geosite\sources\indonesia-domains-manual.txt"

$domains = $rawContent | Where-Object { 
    $_ -match '^\S+\.\S+$' -and 
    $_ -notmatch '^#' -and 
    $_.Trim() -ne ''
} | ForEach-Object { $_.Trim().ToLower() }

$uniqueDomains = $domains | Sort-Object -Unique

Write-Host "  ✓ Total entries: $($domains.Count)" -ForegroundColor Green
Write-Host "  ✓ Unique domains: $($uniqueDomains.Count)" -ForegroundColor Green

# Step 2: Save clean list
Write-Host "`n[2/4] Saving clean domain list..." -ForegroundColor Yellow

$uniqueDomains | Out-File "$basePath\data\geosite\compiled\indonesia-domains-clean.txt" -Encoding utf8

Write-Host "  ✓ Saved to: data\geosite\compiled\indonesia-domains-clean.txt" -ForegroundColor Green

# Step 3: Generate JSON
Write-Host "`n[3/4] Generating sing-box JSON rule-set..." -ForegroundColor Yellow

$ruleSet = @{
    version = 1
    rules = @(
        @{
            domain = $uniqueDomains
        }
    )
}

$jsonContent = $ruleSet | ConvertTo-Json -Depth 10

# Write without BOM
$Utf8NoBom = New-Object System.Text.UTF8Encoding $False
[System.IO.File]::WriteAllText("$basePath\output\sing-box\geosite-indonesia.json", $jsonContent, $Utf8NoBom)

$jsonFile = Get-Item "$basePath\output\sing-box\geosite-indonesia.json"
Write-Host "  ✓ Created: geosite-indonesia.json" -ForegroundColor Green
Write-Host "    Size: $([math]::Round($jsonFile.Length / 1KB, 2)) KB" -ForegroundColor Gray

# Step 4: Compile to .srs
Write-Host "`n[4/4] Compiling to .srs binary format..." -ForegroundColor Yellow

$singbox = Get-Command sing-box -ErrorAction SilentlyContinue

if ($singbox) {
    Write-Host "  ✓ Found sing-box: $($singbox.Source)" -ForegroundColor Gray
    
    & sing-box rule-set compile `
        --output "$basePath\output\sing-box\geosite-indonesia.srs" `
        "$basePath\output\sing-box\geosite-indonesia.json"
    
    if ($LASTEXITCODE -eq 0) {
        $srsFile = Get-Item "$basePath\output\sing-box\geosite-indonesia.srs"
        Write-Host "  ✓ Created: geosite-indonesia.srs" -ForegroundColor Green
        Write-Host "    Size: $([math]::Round($srsFile.Length / 1KB, 2)) KB" -ForegroundColor Gray
    } else {
        Write-Host "  ✗ Compilation failed!" -ForegroundColor Red
        exit 1
    }
} else {
    Write-Host "  ⚠ sing-box not found in PATH" -ForegroundColor Yellow
    Write-Host "    JSON created, but .srs compilation skipped" -ForegroundColor Yellow
    Write-Host "`n  To compile manually:" -ForegroundColor Cyan
    Write-Host "    sing-box rule-set compile --output output\sing-box\geosite-indonesia.srs output\sing-box\geosite-indonesia.json" -ForegroundColor Gray
}

# Summary
Write-Host "`n========================================" -ForegroundColor Cyan
Write-Host "  Build Complete!" -ForegroundColor Green
Write-Host "========================================" -ForegroundColor Cyan

Write-Host "`nOutput files:" -ForegroundColor Yellow
Write-Host "  • output\sing-box\geosite-indonesia.json" -ForegroundColor Gray
if (Test-Path "$basePath\output\sing-box\geosite-indonesia.srs") {
    Write-Host "  • output\sing-box\geosite-indonesia.srs" -ForegroundColor Gray
}

Write-Host "`nStatistics:" -ForegroundColor Yellow
Write-Host "  • Domains: $($uniqueDomains.Count)" -ForegroundColor Gray

$tldStats = $uniqueDomains | Group-Object { 
    if ($_ -match '\.([^.]+)$') { $matches[1] } 
} | Sort-Object Count -Descending | Select-Object -First 5

Write-Host "  • Top TLDs:" -ForegroundColor Gray
$tldStats | ForEach-Object {
    Write-Host "    - .$($_.Name): $($_.Count) domains" -ForegroundColor Gray
}

Write-Host "`nUsage:" -ForegroundColor Yellow
Write-Host "  Copy geosite-indonesia.srs to your sing-box config directory" -ForegroundColor Gray
Write-Host "  Reference: See GEOSITE_README.md for configuration examples" -ForegroundColor Gray

Write-Host ""
