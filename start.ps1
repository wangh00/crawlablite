param([int]$Workers = 1, [switch]$Build, [switch]$Lite)
$ErrorActionPreference = 'Stop'
Set-Location -LiteralPath $PSScriptRoot
if ($Workers -lt 0 -or $Workers -gt 64) { throw 'Workers must be 0..64.' }
if (-not (Get-Command docker -ErrorAction SilentlyContinue)) { throw 'Docker CLI was not found.' }
& docker compose version
if ($LASTEXITCODE -ne 0) { throw 'Docker Compose v2 is required.' }
$envPath = Join-Path $PSScriptRoot '.env'
$marker = Join-Path $PSScriptRoot '.crawlablite-portable'
$data = Join-Path $PSScriptRoot 'data'
$mongo = Join-Path $data 'mongo/WiredTiger'
$identity = Join-Path $data 'metadata/config.json'
if (-not (Test-Path -LiteralPath $envPath)) {
  if ((Test-Path -LiteralPath $marker) -or ((Test-Path -LiteralPath $data) -and (Get-ChildItem -LiteralPath $data -File -Recurse -Force | Select-Object -First 1))) {
    throw 'Existing portable state: restore the original .env; do not regenerate passwords.'
  }
}
& docker volume inspect crawlablite_mongo_data *> $null
if ($LASTEXITCODE -eq 0 -and -not (Test-Path -LiteralPath $mongo)) { throw 'Migrate the legacy named volume first; see docs/PORTABLE.md.' }
if (Test-Path -LiteralPath $marker) {
  $archLine = Get-Content -LiteralPath $marker | Where-Object { $_ -like 'architecture=*' } | Select-Object -First 1
  $arch = switch ($env:PROCESSOR_ARCHITECTURE) { 'AMD64' { 'x86_64' } 'ARM64' { 'aarch64' } default { $env:PROCESSOR_ARCHITECTURE } }
  if ($archLine -and $archLine.Substring(13) -ne $arch) { throw 'Physical Mongo data came from another CPU architecture; use logical migration.' }
  if (-not (Test-Path -LiteralPath $mongo) -or -not (Test-Path -LiteralPath $identity)) { throw 'Portable MongoDB/identity files missing; restore data/ first.' }
  if ((Get-Content -LiteralPath $marker) -contains 'result_sink_key_required=1') {
    if (-not (Test-Path -LiteralPath (Join-Path $data 'metadata/result-sink.key'))) { throw 'Missing original result-sink.key.' }
  }
}
if ((Test-Path -LiteralPath $marker) -and ((Get-Content -LiteralPath $marker) -contains 'api_jwt_key_required=1') -and -not (Test-Path -LiteralPath (Join-Path $data 'metadata/api-jwt.key'))) { throw 'Missing original api-jwt.key.' }
foreach ($dir in @('mongo','mongo-config','metadata','files','workspace','logs')) {
  [IO.Directory]::CreateDirectory((Join-Path $data $dir)) | Out-Null
}
$utf8 = New-Object System.Text.UTF8Encoding($false)
if (-not (Test-Path -LiteralPath $envPath)) {
  $text = [IO.File]::ReadAllText((Join-Path $PSScriptRoot '.env.example'))
  foreach ($token in @('replace-with-a-random-secret','replace-with-random-mongo-admin-password','replace-with-random-mongo-app-password')) {
    $bytes = New-Object byte[] 32; $rng = [Security.Cryptography.RandomNumberGenerator]::Create()
    $rng.GetBytes($bytes); $rng.Dispose()
    $text = $text.Replace($token,[BitConverter]::ToString($bytes).Replace('-','').ToLowerInvariant())
  }
  [IO.File]::WriteAllText($envPath,$text,$utf8)
}
if ([IO.File]::ReadAllText($envPath).Contains('replace-with')) { throw 'Replace credential placeholders first.' }
$lines = @('services:')
if ($Workers -eq 0) { $lines = @('services: {}') }
for ($i=1; $i -le $Workers; $i++) {
  foreach ($part in @('metadata','workspace')) { [IO.Directory]::CreateDirectory((Join-Path $data "workers/worker-$i/$part")) | Out-Null }
  $lines += @("  worker-${i}:",'    extends:','      file: docker-compose.worker-template.yml','      service: worker','    environment:',"      CRAWLABLITE_NODE_NAME: worker-$i",'    volumes:',"      - {type: bind, source: ./data/workers/worker-$i/metadata, target: /root/.crawlablite, bind: {create_host_path: false}}","      - {type: bind, source: ./data/workers/worker-$i/workspace, target: /workspace, bind: {create_host_path: false}}")
}
$generated = Join-Path $PSScriptRoot 'docker-compose.workers.generated.yml'
[IO.File]::WriteAllText($generated,($lines -join "`n")+"`n",$utf8)
$argsCompose = @('compose','-f','docker-compose.yml','-f','docker-compose.workers.generated.yml')
if ($Lite) { $argsCompose += @('-f','docker-compose.lite.yml') }
$bundle = Join-Path $PSScriptRoot 'images/crawlablite-images.tar'
if (Test-Path -LiteralPath $bundle) {
  $expected = [IO.File]::ReadAllText((Join-Path $PSScriptRoot 'VERSION')).Trim()
  $current = & docker image inspect --format '{{index .Config.Labels "org.opencontainers.image.version"}}' crawlablite:local 2>$null
  & docker image inspect crawlablite:local crawlablite-mongo:4.2 *> $null
  if ($LASTEXITCODE -ne 0 -or "$current".Trim() -ne $expected) {
    & docker image load -i $bundle; if ($LASTEXITCODE -ne 0) { throw 'Image bundle import failed' }
    $imported = & docker image inspect --format '{{index .Config.Labels "org.opencontainers.image.version"}}' crawlablite:local
    if ("$imported".Trim() -ne $expected) { throw 'Offline bundle does not match VERSION; rebuild/export it first.' }
  }
}
if ($Build) { & docker @argsCompose build master mongo; if ($LASTEXITCODE -ne 0) { throw 'Build failed' } }
& docker @argsCompose up -d --remove-orphans --wait --wait-timeout 180
if ($LASTEXITCODE -ne 0) { throw 'Docker deployment failed; inspect docker compose logs.' }
$arch = switch ($env:PROCESSOR_ARCHITECTURE) { 'AMD64' { 'x86_64' } 'ARM64' { 'aarch64' } default { $env:PROCESSOR_ARCHITECTURE } }
$content = "layout=1`nrole=master`narchitecture=$arch`n"
if (Test-Path -LiteralPath (Join-Path $data 'metadata/result-sink.key')) { $content += "result_sink_key_required=1`n" }
if (Test-Path -LiteralPath (Join-Path $data 'metadata/api-jwt.key')) { $content += "api_jwt_key_required=1`n" }
[IO.File]::WriteAllText($marker,$content,$utf8)
Write-Host 'Started; persistent state is under ./data. Stop before migrating.'
