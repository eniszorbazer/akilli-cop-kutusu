# Servo açı bulucu: ok tuşlarıyla servoyu küçük adımlarla gezdirir, kapalı ve açık açıyı kaydeder.
# Çalıştırma: powershell -ExecutionPolicy Bypass -File firmware\servo_ayar.ps1
param(
  [string]$Port = 'COM5',
  [int]$Baslangic = 0,    # firmware'deki ANGLE_CLOSED; araç Boşluk ve Q ile buraya döner
  [int]$EnFazla = 75,     # açık konum 71; 117'ye doğru gitmek kolu zorluyor
  [string]$Kayit = "$PSScriptRoot\servo_acilari.txt"
)
$ErrorActionPreference = 'Stop'
[Console]::OutputEncoding = [Text.Encoding]::UTF8

$aci = $null; $kapali = $null; $acik = $null; $mesafe = $null

# Komutu yollar, kartın yanıtını bekler. Açıyı her zaman kartın söylediğinden alır.
function Send-Komut([string]$k) {
  if ($p.ReadExisting() -match ' hazir\.') { Write-Host "`n  Kart yeniden başlamış, servo $Baslangic dereceye döndü." -ForegroundColor Yellow }
  $p.Write("$k`n")
  $son = (Get-Date).AddSeconds(3)
  while ((Get-Date) -lt $son) {
    try { $l = $p.ReadLine().TrimEnd() } catch [TimeoutException] { continue }
    if ($l -match '^Servo (\d+) derece') { $script:aci = [int]$Matches[1]; return $true }
    if ($l -match 'Simdi (\d+) derece') { $script:aci = [int]$Matches[1]; return $false }
    if ($l -match '^Mesafe: (-?[\d.]+)') { $script:mesafe = $Matches[1]; return $true }
  }
  throw "Kart yanıt vermiyor. 5V adaptörü çek, USB kablosuna bak."
}

function Move-Servo([int]$fark) {
  $hedef = $aci + $fark
  if ($hedef -lt 0) { Write-Host "`n  Servonun sınırı 0 derece, daha ileri gidemez." -ForegroundColor Yellow; return }
  if ($hedef -gt $EnFazla) { Write-Host "`n  $EnFazla dereceden yukarısı kolu zorluyor, izin yok." -ForegroundColor Yellow; return }
  if (-not (Send-Komut "s$hedef")) { Write-Host "`n  Kart bu adımı kabul etmedi, servo $aci derecede." -ForegroundColor Yellow }
}

function Save-Sonuc {
  "kapali=$kapali", "acik=$acik", "mesafe=$mesafe" | Set-Content -Path $Kayit -Encoding utf8
}

function Show-Durum {
  $k = if ($null -eq $kapali) { '-' } else { $kapali }
  $a = if ($null -eq $acik) { '-' } else { $acik }
  Write-Host ("`r  Açı: {0,3}     kapalı: {1,-4} açık: {2,-4}" -f $aci, $k, $a).PadRight(60) -NoNewline -ForegroundColor Cyan
}

$p = New-Object System.IO.Ports.SerialPort $Port, 115200, None, 8, One
$p.DtrEnable = $false; $p.RtsEnable = $false   # port açılınca kart yeniden başlamasın
$p.ReadTimeout = 300; $p.Encoding = [Text.Encoding]::UTF8
try {
  if ([System.IO.Ports.SerialPort]::GetPortNames() -notcontains $Port) {
    Write-Host "`n  $Port bekleniyor: önce adaptör, sonra USB takılı olmalı..." -ForegroundColor Yellow
    while ([System.IO.Ports.SerialPort]::GetPortNames() -notcontains $Port) { Start-Sleep -Milliseconds 500 }
    Start-Sleep -Seconds 3   # kart yeniden başladıysa açılsın
  }
  $p.Open()
  [void](Send-Komut 's')   # geçersiz sayılır: servo oynamaz, hareket sensörü durur, kart açıyı söyler
  if ($aci -gt $EnFazla) {
    Write-Host "Kart servoyu $aci derecede tutuyor, kol burada zorlanır. 5V adaptörü TAKMA; önce yeni sürüm yüklenmeli." -ForegroundColor Red
    return
  }
  Write-Host @"

  SERVO AÇI BULUCU
  Yukarı ok : kapağı aç, 3 derece      Sağ ok : aç, 1 derece
  Aşağı ok  : kapağı kapat, 3 derece   Sol ok : kapat, 1 derece
  K : burası KAPALI                    A : burası AÇIK
  M : mesafeyi ölç                     Boşluk : hemen $Baslangic dereceye dön (kapak kapanır)
  Q : kaydet ve çık

  Servo vızıldar ya da kol gerilirse hemen Boşluk'a bas. Durmazsa 5V adaptörü çek.

"@
  Show-Durum
  while ($true) {
    $tus = [Console]::ReadKey($true).Key
    switch ($tus) {
      'UpArrow'    { Move-Servo 3 }
      'DownArrow'  { Move-Servo -3 }
      'RightArrow' { Move-Servo 1 }
      'LeftArrow'  { Move-Servo -1 }
      'Spacebar'   { [void](Send-Komut "s$Baslangic") }
      'K'          { $kapali = $aci; Save-Sonuc }
      'A'          { $acik = $aci; Save-Sonuc }
      'M'          { [void](Send-Komut 'd'); Save-Sonuc; Write-Host "`n  Mesafe: $mesafe cm" }
    }
    if ($tus -eq 'Q') { break }
    Show-Durum
    while ([Console]::KeyAvailable) { [void][Console]::ReadKey($true) }   # basılı tutulan tuş birikmesin
  }
  [void](Send-Komut "s$Baslangic")
  Save-Sonuc
  Write-Host "`n`n  Servo $aci derecede. Kaydedildi: kapalı=$kapali açık=$acik mesafe=$mesafe`n" -ForegroundColor Green
  if ($null -ne $kapali -and $null -ne $acik -and $acik -le $kapali) {
    Write-Host "  Dikkat: açık açı kapalıdan büyük olmalıydı, K ile A karışmış olabilir." -ForegroundColor Yellow
  }
} catch {
  Write-Host "`n  $($_.Exception.Message)" -ForegroundColor Red
} finally {
  if ($p.IsOpen) { $p.Close() }
}
