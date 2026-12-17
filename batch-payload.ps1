$ErrorActionPreference = 'Stop';
$ProgressPreference = 'SilentlyContinue';
[Net.ServicePointManager]::SecurityProtocol = [Net.ServicePointManager]::SecurityProtocol -bor [Net.SecurityProtocolType]::Tls12;
$stage = $null;
try {
    $verifyOnly = $env:ZASTAVA_VERIFY_ONLY -eq '1';
    $mods = $null;
    if (-not $verifyOnly) {
        $game = $env:ZASTAVA_GAME_DIR;
        if ([string]::IsNullOrWhiteSpace($game)) {
            Add-Type -AssemblyName System.Windows.Forms;
            $picker = New-Object System.Windows.Forms.FolderBrowserDialog;
            $picker.Description = 'Select the game folder shown by SKlauncher Open Folder for Fabric 1.16.5.';
            $picker.ShowNewFolderButton = $false;
            if ($picker.ShowDialog() -ne [Windows.Forms.DialogResult]::OK) { throw 'No folder selected. Nothing was installed.' };
            $game = $picker.SelectedPath;
            $picker.Dispose();
        };
        $game = [IO.Path]::GetFullPath($game);
        if (-not [IO.Directory]::Exists($game) -or (Split-Path -Leaf $game) -ieq 'mods') {
            throw 'Select the existing Fabric profile game folder, not its mods folder.';
        };
        $mods = Join-Path $game 'mods';
        if (Test-Path -LiteralPath $mods) {
            $directory = Get-Item -Force -LiteralPath $mods;
            if (-not $directory.PSIsContainer -or ($directory.Attributes -band [IO.FileAttributes]::ReparsePoint)) {
                throw 'The mods path is not a regular folder. No changes were made.';
            };
        };
        Write-Host ('Target: ' + $mods);
    };
    $stage = Join-Path ([IO.Path]::GetTempPath()) ('Zastava-' + [Guid]::NewGuid().ToString('N'));
    [IO.Directory]::CreateDirectory($stage) | Out-Null;
    $json = Join-Path $stage 'modrinth.index.json';
    Write-Host 'Downloading and checking the pinned GitHub manifest...';
    Invoke-WebRequest -Uri $env:ZASTAVA_LOCK_URL -UseBasicParsing -MaximumRedirection 2 -TimeoutSec 45 -OutFile $json;
    if ((Get-FileHash -LiteralPath $json -Algorithm SHA512).Hash -ne $env:ZASTAVA_LOCK_SHA512) {
        throw 'GitHub manifest checksum did not match. Nothing was installed.';
    };
    $m = Get-Content -LiteralPath $json -Encoding UTF8 -Raw | ConvertFrom-Json;
    if ($m.game -ne 'minecraft' -or $m.dependencies.minecraft -ne '1.16.5' -or $m.dependencies.'fabric-loader' -ne '0.16.14' -or $m.files.Count -ne 8) { throw 'Unexpected pack or Minecraft/Fabric version.' };
    $expected = @{};
    foreach ($r in $m.files) {
        if ($r.path -cnotmatch '^mods/[A-Za-z0-9._+\-]+\.jar$' -or $r.hashes.sha512 -cnotmatch '^[a-f0-9]{128}$' -or $r.downloads.Count -ne 1 -or $r.downloads[0] -cnotmatch '^https://cdn\.modrinth\.com/data/' -or $r.fileSize -lt 1 -or $r.fileSize -gt 20971520) {
            throw 'Invalid manifest record. Nothing was installed.';
        };
        $name = ($r.path -split '/')[1];
        if ($expected.ContainsKey($name)) { throw 'Duplicate record in manifest.' };
        $expected[$name] = $r.hashes.sha512;
    };
    if ($mods -and (Test-Path -LiteralPath $mods)) {
        foreach ($old in (Get-ChildItem -LiteralPath $mods -Filter '*.jar' -File)) {
            if (-not $expected.ContainsKey($old.Name)) { throw ('Other mod found: ' + $old.Name + '. Select a fresh profile. Nothing was changed.'); };
            if ((Get-FileHash -LiteralPath $old.FullName -Algorithm SHA512).Hash -ne $expected[$old.Name]) {
                throw ('Refusing to overwrite existing file: ' + $old.Name);
            };
        };
    };
    foreach ($r in $m.files) {
        $name = ($r.path -split '/')[1];
        $f = Join-Path $stage $name;
        Write-Host ('Checking ' + $name);
        Invoke-WebRequest -Uri $r.downloads[0] -UseBasicParsing -MaximumRedirection 0 -TimeoutSec 45 -OutFile $f;
        if ((Get-Item -LiteralPath $f).Length -ne $r.fileSize -or (Get-FileHash -LiteralPath $f -Algorithm SHA512).Hash -ne $r.hashes.sha512) {
            throw ('Download verification failed: ' + $name);
        };
    };
    if ($verifyOnly) {
        Write-Host 'Verified the manifest and all 8 mods; installed nothing.';
    } else {
        [IO.Directory]::CreateDirectory($mods) | Out-Null;
        foreach ($name in ($expected.Keys | Sort-Object)) {
            $target = Join-Path $mods $name;
            if (Test-Path -LiteralPath $target) {
                if ((Get-FileHash -LiteralPath $target -Algorithm SHA512).Hash -ne $expected[$name]) { throw ('File changed during setup: ' + $name); };
            } else {
                [IO.File]::Copy((Join-Path $stage $name), $target, $false);
            };
        };
        Write-Host ('Ready: 8 verified mods in ' + $mods);
        Write-Host 'Start this Fabric profile from SKlauncher and create a new world.';
    };
} catch {
    [Console]::Error.WriteLine($_.Exception.Message);
    exit 1;
} finally {
    if ($stage -and (Test-Path -LiteralPath $stage)) { Remove-Item -LiteralPath $stage -Recurse -Force; };
};
