# OzeVPN Tek Satır Kurulum Betiği (SHA-256 Doğrulamalı)
# Kullanım:
#   irm https://raw.githubusercontent.com/KeremKalyoncu/ozevpn/main/scripts/install.ps1 | iex
$ErrorActionPreference = 'Stop'

$repo = 'KeremKalyoncu/ozevpn'
$installDir = Join-Path $env:LOCALAPPDATA 'OzeVPN'
$exePath = Join-Path $installDir 'OzeVPN.exe'
$tmpExe = Join-Path $env:TEMP ("OzeVPN-download-" + [guid]::NewGuid().ToString('N') + ".exe")
$tmpSha = $tmpExe + '.sha256'

Write-Host "OzeVPN son sürüm bilgisi GitHub Releases üzerinden alınıyor..." -ForegroundColor Cyan
$release = Invoke-RestMethod -Uri "https://api.github.com/repos/$repo/releases/latest" -Headers @{ 'User-Agent' = 'OzeVPN-Installer' }
$exeAsset = $release.assets | Where-Object { $_.name -eq 'OzeVPN.exe' } | Select-Object -First 1
$shaAsset = $release.assets | Where-Object { $_.name -eq 'OzeVPN.exe.sha256' } | Select-Object -First 1

if (-not $exeAsset -or -not $shaAsset) {
  throw "Release ($($release.tag_name)) içinde OzeVPN.exe veya OzeVPN.exe.sha256 bulunamadı."
}

try {
  Write-Host "İndiriliyor: OzeVPN $($release.tag_name)..." -ForegroundColor Cyan
  Invoke-WebRequest -Uri $exeAsset.browser_download_url -OutFile $tmpExe -UseBasicParsing
  Invoke-WebRequest -Uri $shaAsset.browser_download_url -OutFile $tmpSha -UseBasicParsing

  $expected = ((Get-Content $tmpSha -Raw).Trim() -split '\s+')[0].ToUpper()
  $actual = (Get-FileHash $tmpExe -Algorithm SHA256).Hash.ToUpper()
  if ($actual -ne $expected) {
    throw "SHA-256 bütünlük doğrulaması BAŞARISIZ! Beklenen=$expected Gerçek=$actual"
  }
  Write-Host "SHA-256 doğrulandı: $actual" -ForegroundColor Green

  # Kriptografik yayıncı / tedarik zinciri doğrulaması:
  # Kanıtın bulunmaması ile kriptografik doğrulama başarısızlığı (bozuk/sahte imza) kesin olarak ayrılır.
  $sigAsset = $release.assets | Where-Object { $_.name -eq 'OzeVPN.exe.sigstore.json' } | Select-Object -First 1
  if ($sigAsset -and (Get-Command cosign -ErrorAction SilentlyContinue)) {
    $tmpSig = $tmpExe + '.sigstore.json'
    try {
      Invoke-WebRequest -Uri $sigAsset.browser_download_url -OutFile $tmpSig -UseBasicParsing
      $cosignOut = & cosign verify-blob --bundle $tmpSig --certificate-oidc-issuer "https://token.actions.githubusercontent.com" --certificate-identity-regexp "^https://github\.com/KeremKalyoncu/ozevpn/\.github/workflows/release\.yml@refs/tags/v[0-9]" $tmpExe 2>&1
      if ($LASTEXITCODE -ne 0) {
        throw "Sigstore Cosign kriptografik imza doğrulaması BAŞARISIZ! Kurulum durduruldu: $cosignOut"
      }
      Write-Host "Sigstore Cosign kriptografik imzası doğrulandı!" -ForegroundColor Green
    } finally {
      Remove-Item -Force -ErrorAction SilentlyContinue $tmpSig
    }
  } elseif ((Get-Command gh -ErrorAction SilentlyContinue)) {
    Write-Host "GitHub SLSA kriptografik derleme kanıtı kontrol ediliyor..." -ForegroundColor DarkCyan
    $ghOut = (& gh attestation verify $tmpExe -R $repo 2>&1 | Out-String).Trim()
    if ($LASTEXITCODE -eq 0) {
      Write-Host "SLSA Build Provenance kriptografik olarak doğrulandı!" -ForegroundColor Green
    } elseif ($ghOut -match 'no attestations found|404') {
      Write-Host "Uyarı: Bu tam paket için SLSA derleme kaydı bulunamadı (yalnızca SHA-256 doğrulandı; tam OzeVPN.exe için CI kanıtı v6.2.3 ve sonrasında yayımlanır)." -ForegroundColor DarkYellow
    } else {
      throw "SLSA kriptografik doğrulaması BAŞARISIZ! Kurulum güvenlik gereği durduruldu: $ghOut"
    }
  }

  New-Item -ItemType Directory -Force -Path $installDir | Out-Null
  Move-Item -Force $tmpExe $exePath

  # Masaüstü ve Başlat Menüsü kısayollarını yeni Anadolu Vaşağı ikonuyla oluştur
  $shell = New-Object -ComObject WScript.Shell
  $lnkPath = Join-Path ([Environment]::GetFolderPath('Desktop')) 'OzeVPN.lnk'
  $startLnk = Join-Path ([Environment]::GetFolderPath('Programs')) 'OzeVPN.lnk'
  foreach ($p in @($lnkPath, $startLnk)) {
    $sc = $shell.CreateShortcut($p)
    $sc.TargetPath = $exePath
    $sc.WorkingDirectory = $installDir
    $sc.IconLocation = "$exePath,0"
    $sc.Description = 'OzeVPN — Anadolu Vaşağı | Yerel Hibrit Masaüstü VPN'
    $sc.Save()
  }

  Write-Host "`nOzeVPN $($release.tag_name) başarıyla kuruldu!" -ForegroundColor Green
  Write-Host "Konum: $exePath"
  Write-Host "Kısayol: $lnkPath"
  Write-Host "Kaldırmak için: `"$exePath`" -uninstall" -ForegroundColor DarkGray
} finally {
  Remove-Item -Force -ErrorAction SilentlyContinue $tmpExe, $tmpSha
}
