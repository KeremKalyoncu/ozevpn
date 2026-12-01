# OzeVPN Windows çalışma zamanı indirici
# - sing-box ve Tor Expert Bundle'ı resmi kaynaklardan indirir, arşivleri sabit SHA-256 ile doğrular
# - bin\ düzenini (bin\sing-box.exe, bin\tor\...) kurar; ardından build-single-exe.ps1 BINARY_CHECKSUMS.txt ile
#   her dosyayı tek tek yeniden doğrular
# Arşiv özetleri 2026-12-01'de şu şekilde sabitlendi:
#   - sing-box: GitHub release asset digest ile eşleşti
#   - Tor Expert Bundle: Tor Browser imza anahtarı EF6E286DDA85EA2A4BA7DE684E2C6E8793298290 ile GPG "Good signature"
#   - Çıkan ikililer depodaki BINARY_CHECKSUMS.txt ile bayt-bayt aynı
# Sürüm yükseltirken: yeni arşivi doğrula, aşağıdaki URL/SHA-256'yı ve BINARY_CHECKSUMS.txt'yi birlikte güncelle.
[CmdletBinding()]
param(
  [string]$Destination = (Join-Path (Split-Path -Parent $PSScriptRoot) 'bin'),
  [string]$CacheDir = (Join-Path (Split-Path -Parent $PSScriptRoot) '.runtime-cache')
)
$ErrorActionPreference = 'Stop'
$ProgressPreference = 'SilentlyContinue'

$archives = @(
  @{
    Name   = 'sing-box-1.14.4-windows-amd64.zip'
    Url    = 'https://github.com/SagerNet/sing-box/releases/download/v1.14.4/sing-box-1.14.4-windows-amd64.zip'
    Sha256 = '99185D75D314A07DBBA4A130C8AD986CBEB629A07927975636B341CA61F991DF'
  },
  @{
    Name   = 'tor-expert-bundle-windows-x86_64-16.0.3.tar.gz'
    Url    = 'https://archive.torproject.org/tor-package-archive/torbrowser/16.0.3/tor-expert-bundle-windows-x86_64-16.0.3.tar.gz'
    Sha256 = 'B70CABE2B93B5B1FD144466E42AFAABE7A1A470228912657B3B5776E9CB7A9F1'
  }
)

New-Item -ItemType Directory -Force -Path $CacheDir, $Destination | Out-Null

foreach ($a in $archives) {
  $file = Join-Path $CacheDir $a.Name
  if (-not (Test-Path $file)) {
    Write-Output "İndiriliyor: $($a.Name)"
    Invoke-WebRequest -Uri $a.Url -OutFile $file -UseBasicParsing
  }
  $actual = (Get-FileHash $file -Algorithm SHA256).Hash.ToUpper()
  if ($actual -ne $a.Sha256) {
    Remove-Item -Force $file
    throw "Arşiv SHA-256 uyuşmazlığı ($($a.Name)): beklenen=$($a.Sha256) gerçek=$actual"
  }
  Write-Output "ARCHIVE_SHA256_OK: $($a.Name)"
}

$work = Join-Path $CacheDir '_extract'
Remove-Item $work -Recurse -Force -ErrorAction SilentlyContinue
New-Item -ItemType Directory -Force -Path $work | Out-Null
try {
  # sing-box: zip içinde sing-box-<ver>-windows-amd64\sing-box.exe
  Expand-Archive -Path (Join-Path $CacheDir $archives[0].Name) -DestinationPath (Join-Path $work 'sb') -Force
  $sb = Get-ChildItem -Path (Join-Path $work 'sb') -Recurse -Filter 'sing-box.exe' | Select-Object -First 1
  if (-not $sb) { throw "sing-box.exe arşivde bulunamadı" }
  Copy-Item $sb.FullName (Join-Path $Destination 'sing-box.exe') -Force

  # Tor Expert Bundle: kökte data\, docs\, tor\ — olduğu gibi bin\tor altına
  $torOut = Join-Path $work 'tor'
  New-Item -ItemType Directory -Force -Path $torOut | Out-Null
  # Explicit bsdtar from System32: a GNU tar earlier on PATH (Git for Windows) misreads "C:\..." as a remote host.
  & (Join-Path $env:SystemRoot 'System32\tar.exe') -xzf (Join-Path $CacheDir $archives[1].Name) -C $torOut
  if ($LASTEXITCODE -ne 0) { throw "Tor arşivi açılamadı" }
  if (-not (Test-Path (Join-Path $torOut 'tor\tor.exe'))) { throw "tor\tor.exe arşivde bulunamadı" }
  $torDest = Join-Path $Destination 'tor'
  Remove-Item $torDest -Recurse -Force -ErrorAction SilentlyContinue
  Copy-Item $torOut $torDest -Recurse -Force
} finally {
  Remove-Item $work -Recurse -Force -ErrorAction SilentlyContinue
}

Write-Output "RUNTIME_READY: $Destination"
