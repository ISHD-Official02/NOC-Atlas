# Read-only process sampling. Writes a CSV only; no changes to NOC Atlas.
param(
  [ValidateRange(1,168)][int]$Hours = 24,
  [ValidateRange(5,600)][int]$IntervalSeconds = 60,
  [string]$Output = (Join-Path (Get-Location) ("NOCAtlas_RAM_" + (Get-Date -Format 'yyyyMMdd_HHmmss') + '.csv'))
)
$ErrorActionPreference = 'Stop'
$matches = @(Get-Process -Name NOCAtlas -ErrorAction SilentlyContinue)
if ($matches.Count -ne 1) { throw 'Avvia esattamente una istanza NOCAtlas.exe prima del test.' }
$targetPid = $matches[0].Id
$started = $matches[0].StartTime
$deadline = (Get-Date).AddHours($Hours)
if (Test-Path -LiteralPath $Output) { throw 'Il file CSV esiste gia. Scegli un altro percorso.' }
Write-Host "NOC Atlas PID $targetPid; osservazione $Hours ore; CSV: $Output"
do {
  $p = Get-Process -Id $targetPid -ErrorAction SilentlyContinue
  if (-not $p -or $p.StartTime -ne $started) { Write-Warning 'Processo arrestato o riavviato: fine del campionamento.'; break }
  $p.Refresh()
  $row = [pscustomobject]@{
    Timestamp = (Get-Date).ToString('o')
    PID = $targetPid
    ProcessStart = $started.ToString('o')
    UptimeSeconds = [math]::Round(((Get-Date)-$started).TotalSeconds,1)
    WorkingSetBytes = $p.WorkingSet64
    PrivateBytes = $p.PrivateMemorySize64
    PeakWorkingSetBytes = $p.PeakWorkingSet64
    Handles = $p.HandleCount
    Threads = $p.Threads.Count
    CPUSeconds = [math]::Round($p.TotalProcessorTime.TotalSeconds,3)
  }
  $row | Export-Csv -LiteralPath $Output -Append -NoTypeInformation -Encoding UTF8
  Write-Host ('{0}  WS {1:N1} MiB   Private {2:N1} MiB  Handle {3}' -f $row.Timestamp,($row.WorkingSetBytes/1MB),($row.PrivateBytes/1MB),$row.Handles)
  if ((Get-Date) -ge $deadline) { break }
  Start-Sleep -Seconds $IntervalSeconds
} while ($true)
Write-Host "CSV salvato: $Output"
