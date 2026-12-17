# SPDX-License-Identifier: GPL-3.0-only
param([string]$GameDir)
if ([string]::IsNullOrWhiteSpace($GameDir)) { $GameDir = Read-Host 'Paste the game directory from SKlauncher Open Folder' }
if ([string]::IsNullOrWhiteSpace($GameDir)) { throw 'No game directory selected' }
[Net.ServicePointManager]::SecurityProtocol = [Net.ServicePointManager]::SecurityProtocol -bor [Net.SecurityProtocolType]::Tls12
$ErrorActionPreference = "Stop"
$m = Get-Content -Raw -Encoding UTF8 (Join-Path $PSScriptRoot "modrinth.index.json") | ConvertFrom-Json
if (-not $m.files) { throw "Manifest empty" }
$dest = Join-Path ([IO.Path]::GetFullPath($GameDir)) 'mods'
$stage = Join-Path ([IO.Path]::GetTempPath()) ([guid]::NewGuid().ToString())
New-Item -ItemType Directory -Path $stage | Out-Null
try {
 foreach ($r in $m.files) {
  if ($r.path -cnotmatch '^mods/[A-Za-z0-9._+\-]+\.jar$' -or $r.hashes.sha512 -cnotmatch '^[a-f0-9]{128}$' -or $r.downloads.Count -ne 1 -or $r.downloads[0] -cnotmatch '^https://cdn\.modrinth\.com/data/') { throw "Invalid manifest record" }
  $f = Join-Path $stage (($r.path -split '/')[1])
  Invoke-WebRequest -Uri $r.downloads[0] -MaximumRedirection 0 -UseBasicParsing -OutFile $f
  if ((Get-Item -LiteralPath $f).Length -ne $r.fileSize -or (Get-FileHash -Algorithm SHA512 -LiteralPath $f).Hash -ne $r.hashes.sha512) { throw "Validation failed: $f" }
 }
 New-Item -ItemType Directory -Force -Path $dest | Out-Null
 foreach ($f in (Get-ChildItem -File -LiteralPath $stage)) {
  $target = Join-Path $dest $f.Name
  if ((Test-Path -LiteralPath $target) -and (Get-FileHash -Algorithm SHA512 -LiteralPath $f.FullName).Hash -ne (Get-FileHash -Algorithm SHA512 -LiteralPath $target).Hash) { throw "Refusing to overwrite $target" }
 }
 foreach ($f in (Get-ChildItem -File -LiteralPath $stage)) {
  $target = Join-Path $dest $f.Name
  if (!(Test-Path -LiteralPath $target)) { Copy-Item -LiteralPath $f.FullName -Destination $target }
 }
 Write-Output "Installed to $dest"
} finally { Remove-Item -LiteralPath $stage -Recurse -Force }
