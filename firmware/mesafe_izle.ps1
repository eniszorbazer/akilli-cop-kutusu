# Mesafe sensörünü anlık gösterir. Servoya komut yollamaz. Çıkış: Ctrl+C
param([string]$Port = 'COM5')
[Console]::OutputEncoding = [Text.Encoding]::UTF8

function Show-Satir([string]$m, [string]$renk) {
  Write-Host ("`r  {0:HH:mm:ss}   {1}" -f (Get-Date), $m).PadRight(75) -NoNewline -ForegroundColor $renk
}

Write-Host "`n  MESAFE SENSÖRÜ (anlık)     çıkmak için Ctrl+C`n"
while ($true) {
  $p = New-Object System.IO.Ports.SerialPort $Port, 115200, None, 8, One
  $p.DtrEnable = $false; $p.RtsEnable = $false; $p.ReadTimeout = 300
  try {
    $p.Open()
    while ($true) {
      $p.DiscardInBuffer(); $p.Write("d`n")
      $son = (Get-Date).AddSeconds(2); $durum = 'Kart yanıt vermiyor'
      while ((Get-Date) -lt $son) {
        try { $l = $p.ReadLine().TrimEnd() } catch [TimeoutException] { continue }
        if ($l -match 'Brownout') { $durum = 'Besleme düşük: 5V adaptörü tak' }
        if ($l -match '^Mesafe: (-?[\d.]+)') { $durum = $null; $cm = [double]$Matches[1]; break }
      }
      if ($durum) { Show-Satir $durum 'Yellow' }
      elseif ($cm -lt 0) { Show-Satir '-1        sensör yanıt vermiyor' 'Red' }
      else { Show-Satir ("{0,6:N1} cm  {1}" -f $cm, ('#' * [math]::Min(40, [int]$cm))) 'Green' }
      Start-Sleep -Milliseconds 200
    }
  } catch { Show-Satir 'USB bekleniyor...' 'Yellow'; Start-Sleep -Milliseconds 700 }
  finally { try { $p.Close() } catch {} }
}
